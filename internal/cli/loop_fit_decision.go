package cli

import (
	strict "encoding/json/v2"
	"slices"
)

func countsFromStats(s loopStats) fitCounts {
	return fitCounts{s.Eligible, s.Observable, s.Correct, s.Eligible - s.Observable, s.Excluded, s.Unknown}
}

// The existing index is per subject. Count each task at most once. Mixed,
// repeated or incomplete subject histories do not establish a task order.
func fitManual(p practicePlan, data []byte) (fitCounts, bool) {
	var index receiptIndex
	coverage := reviewReceipts(p, data)
	if coverage == nil || strict.Unmarshal(data, &index, strict.RejectUnknownMembers(true)) != nil {
		return fitCounts{}, false
	}
	states := map[int]string{}
	for i, c := range index.Cases {
		state := coverage.Results[i].Status
		if prev, ok := states[c.Task]; ok && prev != state {
			state = "unknown"
		}
		states[c.Task] = state
	}
	out := fitCounts{Eligible: len(states)}
	for _, state := range states {
		switch state {
		case "ordered":
			out.Matched++
			out.Known++
		case "reversed":
			out.Known++
		default:
			out.Unknown++
		}
	}
	return out, true
}

func (r *fitReport) readEvidence(data []byte, revision string, in fitInput) bool {
	if r.Plan.Practice != "test_first" {
		var ok bool
		r.Baseline, ok = fitManual(r.Plan, data)
		return ok
	}
	var sheet loopRecord
	if strict.Unmarshal(data, &sheet, strict.RejectUnknownMembers(true)) != nil || sheet.Revision != revision || sheet.Source != in.SourceRef || sheet.FollowUp != in.FollowUp || in.Metric != "same_defect_rework" {
		return false
	}
	scores, err := scoreLoopRecord(data)
	if err != nil {
		return false
	}
	b, t := scores.Baseline, scores.Trial
	r.Baseline = countsFromStats(b)
	r.BaselineMature, r.TrialMature = b.Mature, t.Mature
	if t.Screened == 0 {
		return !in.Reviewed
	}
	trial := countsFromStats(t)
	r.Trial, r.Reviewed, r.Comparison = &trial, in.Reviewed, "incomplete"
	// A single excessive cost matters even during incomplete follow-up.
	for _, task := range sheet.Tasks {
		if task.Phase == "trial" && task.Minutes != nil && in.Budget != nil && *task.Minutes > *in.Budget {
			r.Dimensions.Cost = "over_budget"
		}
	}
	if t.Eligible < in.Minimum || b.Eligible < in.Minimum || t.Unknown+b.Unknown > 0 ||
		t.Mature != t.Eligible || b.Mature != b.Eligible || t.Observable != t.Eligible || b.Observable != b.Eligible ||
		t.Shown != t.Eligible || b.ShownKnown != b.Eligible || b.Shown != 0 || t.Timed != t.Eligible || in.Reduction == 0 {
		return true
	}
	if r.Dimensions.Cost != "over_budget" && in.Budget != nil {
		r.Dimensions.Cost = "within_measured"
	}
	r.ObservedDelta = new(100 * (*b.ReworkRate - *t.ReworkRate))
	r.Comparison = "below_threshold"
	if t.Correct > 0 && int64(t.Correct)*int64(b.Eligible) > int64(b.Correct)*int64(t.Eligible) && *r.ObservedDelta+1e-9 >= float64(in.Reduction) {
		r.Comparison = "threshold_met"
	}
	return true
}

func (r *fitReport) decide() {
	d, b := &r.Dimensions, r.Baseline
	switch {
	case r.Plan.Mode == "not_observable":
		d.Evidence = "no_reliable_proxy"
	case r.Plan.Mode == "artifact_review":
		d.Evidence = "human_judgment_required"
	case b.Unknown > 0 || b.Uncertain > 0:
		d.Evidence = "incomplete"
	case b.Eligible > 0 && b.Known < r.Minimum:
		d.Evidence = "too_few_tasks"
	case b.Known >= r.Minimum:
		d.Evidence = "baseline_ready"
	}
	if d.Evidence == "baseline_ready" {
		switch b.Matched {
		case 0:
			d.Novelty = "observed_gap"
		case b.Known:
			d.Novelty = "observed_routine"
		default:
			d.Novelty = "partial_practice"
		}
	}
	r.Decision, r.Next = "insufficient_evidence", "review_inputs"
	switch {
	case d.Compatibility == "blocked":
		r.Decision, r.Reason, r.Next = "conflict", "local_constraint", "resolve_constraint"
	case d.Relevance == "irrelevant":
		r.Decision, r.Reason, r.Next = "defer", "outside_task", "revisit_scope"
	case d.Cost == "over_budget":
		r.Decision, r.Reason, r.Next = "defer", "cost_limit", "review_cost"
	case d.Relevance == "unknown" || d.Compatibility == "unknown":
		r.Reason = "context_unknown"
	case d.Evidence != "baseline_ready":
		r.Reason, r.Next = d.Evidence, "review_evidence"
	case r.Plan.Reason == "manual_hypothesis":
		r.Reason = "unconfirmed_interpretation"
	case d.Novelty == "observed_routine":
		r.Decision, r.Reason, r.Next = "already_practiced", "baseline_matches", "retain_local_method"
	default:
		r.reviewChange()
	}
}

// A proposed change is distinct from the immediate action on a question.
func (r *fitReport) reviewChange() {
	switch {
	case r.Dimensions.Cost == "unknown":
		r.Reason = "cost_unknown"
	case r.Dimensions.Falsifiability != "threshold_set":
		r.Reason = "stop_rule_missing"
	case r.Comparison == "incomplete":
		r.Reason, r.Next = "incomplete_comparison", "review_follow_up"
	case r.Comparison == "below_threshold":
		r.Decision, r.Reason, r.Next = "defer", "criteria_not_met", "review_counterexamples"
	case r.Dimensions.Compatibility == "adapt":
		r.Decision, r.Reason, r.Next = "adapt_candidate", "local_adjustment", "review_narrower_variant"
	case r.Comparison == "threshold_met" && r.Reviewed:
		r.Decision, r.Reason, r.Next = "adopt_candidate", "reviewed_comparison", "human_decision"
	case r.Comparison == "threshold_met":
		r.Reason, r.Next = "review_pending", "human_decision"
	default:
		r.Decision, r.Reason, r.Next = "experiment", "benefit_unmeasured", "agree_trial_scope"
	}
}

func assessFit(p practicePlan, revision string, in fitInput, data []byte) *fitReport {
	if in.Version != "v1" || p.Digest == "" || in.Plan != p.Digest || in.Minimum < 2 || in.Minimum > 10000 ||
		!slices.Contains([]string{"relevant", "irrelevant", "unknown"}, in.Relevance) ||
		!slices.Contains([]string{"compatible", "adapt", "blocked", "unknown"}, in.Compatibility) ||
		!slices.Contains([]string{"same_defect_rework", "misunderstanding", "unnecessary_questions", "unknown"}, in.Metric) ||
		in.Reduction < 0 || in.Reduction > 100 || in.FollowUp < 0 || in.FollowUp > 3650 ||
		(len(data) == 0 && in.Evidence != "") || (len(data) != 0 && in.Evidence != methodHash(data)) {
		return nil
	}
	r := &fitReport{Status: "review_only", Plan: p, Metric: in.Metric, Reduction: in.Reduction, Minimum: in.Minimum, Budget: in.Budget, Estimate: in.Estimate, FollowUp: in.FollowUp,
		Dimensions:  fitDimensions{in.Relevance, "unknown", in.Compatibility, "missing", "unknown", "undefined"},
		Limitations: []string{"manual_inputs", "no_causality_inferred", "no_authorization_or_installation"}}
	if in.Question != nil {
		r.Question = clarificationActionFor(*in.Question)
		if p.Practice != "clarify" || r.Question == "" {
			return nil
		}
	}
	d := &r.Dimensions
	if in.Budget != nil && in.Estimate != nil {
		d.Cost = "within_estimate"
		if *in.Estimate > *in.Budget {
			d.Cost = "over_budget"
		}
	}
	if in.Metric != "unknown" && in.Reduction > 0 && in.FollowUp > 0 {
		d.Falsifiability = "threshold_set"
	}
	r.Comparison = "not_measured"
	if in.Reviewed || in.SourceRef != "" {
		if p.Practice != "test_first" || len(data) == 0 {
			return nil
		}
	}
	if len(data) > 0 && !r.readEvidence(data, revision, in) {
		return nil
	}
	r.decide()
	return r
}
