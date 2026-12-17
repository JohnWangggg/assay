package cli

import (
	strict "encoding/json/v2"
	"slices"
	"strconv"
	"time"
)

type practiceResult struct {
	Status            string        `json:"status"`
	Action            string        `json:"action"`
	Interrupted       bool          `json:"interrupted"`
	Demo              bool          `json:"demo"`
	Practice          string        `json:"practice"`
	Review            string        `json:"review_version"`
	Event             int           `json:"event"`
	Start             time.Time     `json:"started_at"`
	End               *time.Time    `json:"until,omitempty"`
	AsOf              time.Time     `json:"as_of"`
	Basis             string        `json:"basis"`
	Baseline          fitCounts     `json:"baseline"`
	Later             fitCounts     `json:"later"`
	Outside           int           `json:"outside_window"`
	Undated           int           `json:"undated"`
	Exposed           int           `json:"shown"`
	Timed             int           `json:"timed"`
	Minutes           uint64        `json:"minutes"`
	Over              int           `json:"over_budget"`
	Mature            int           `json:"mature"`
	Rework            int           `json:"rework"`
	Worst             *int          `json:"worst_case_rework,omitempty"`
	Counterexamples   int           `json:"negative_feedback"`
	FeedbackOver      int           `json:"over_budget_feedback"`
	Adjustment        string        `json:"adjustment,omitempty"`
	AdjustmentMatched int           `json:"adjustment_matched"`
	AdjustmentMissed  int           `json:"adjustment_missed"`
	Behavior          string        `json:"behavior"`
	Benefit           string        `json:"benefit"`
	Reduction         *float64      `json:"observed_reduction_pp,omitempty"`
	Next              string        `json:"next"`
	Limits            []string      `json:"limitations"`
	Rows              []practiceRow `json:"rows"`
}

func (o verifyOptions) compare(report *learnReport, in practiceSheet, events []learnEvent) *practiceResult {
	if in.Version != "v1" || in.Event < 1 || in.Event > len(events) || in.Tasks == nil || len(in.Tasks) > 1024 || !in.AsOf.After(in.Start) {
		return nil
	}
	e := events[in.Event-1]
	f := report.Review
	if !e.At.Equal(in.Start) || e.Snapshot.Version != in.Review || (e.Action != "try" && e.Action != "modify") || f.Trial != nil {
		return nil
	}
	v := &practiceResult{Status: "verification", Action: e.Action, Practice: f.Plan.Practice, Review: in.Review, Event: in.Event, Start: e.At, AsOf: in.AsOf, Baseline: f.Baseline, Adjustment: e.Adjustment, Rows: []practiceRow{}, Behavior: "insufficient_evidence", Benefit: "insufficient_evidence", Next: "observe_more", Limits: []string{"manual_eligibility_and_exposure", "no_causality_inferred", "implementation_unverified", "coverage_not_verified"}}
	if e.Action == "try" {
		end := e.At.AddDate(0, 0, e.Days)
		v.End = &end
	}
	for _, next := range events[in.Event:] {
		if next.At.After(in.AsOf) {
			break
		}
		if next.Action != "feedback" {
			if v.End == nil || next.At.Before(*v.End) {
				v.End = &next.At
				v.Interrupted = e.Action == "try"
			}
			break
		}
		if next.Reason == "counterexample" || next.Reason == "harm" {
			v.Counterexamples++
		}
		if f.Budget != nil && *next.Minutes > *f.Budget {
			v.FeedbackOver++
		}
	}
	return o.collect(v, report, in.Tasks)
}

func (o verifyOptions) collect(v *practiceResult, r *learnReport, tasks []practiceTask) *practiceResult {
	seen := map[string]bool{}
	var base *loopReport
	if v.Practice == "test_first" {
		var b loopRecord
		if strict.Unmarshal(r.baselineData, &b) != nil || b.Baseline.End >= v.Start.UTC().Format(time.DateOnly) {
			return nil
		}
		var err error
		base, err = scoreLoopRecord(r.baselineData)
		if err != nil || b.Trial != (loopWindow{}) {
			return nil
		}
		for _, row := range b.Tasks {
			seen[row.ID] = true
		}
		v.Basis = "tool_order"
	} else if r.Review.Plan.Mode == "manual_order" {
		var b receiptIndex
		if strict.Unmarshal(r.baselineData, &b) != nil {
			return nil
		}
		for _, row := range b.Cases {
			seen[strconv.Itoa(row.Task)] = true
		}
		v.Basis = "manual_order"
	} else {
		return nil
	}
	logs := verifyLogs{project: o.project, paths: o.logs, remaining: 32 << 20, seen: map[string]bool{}}
	for i, t := range tasks {
		if !methodCommunity.MatchString(t.ID) || seen[t.ID] || !slices.Contains([]string{"eligible", "excluded", "unknown"}, t.Eligibility) {
			return nil
		}
		seen[t.ID] = true
		row := practiceRow{Number: i + 1}
		if !v.checkTask(t, &row, r.Review, &logs) {
			return nil
		}
		v.Rows = append(v.Rows, row)
	}
	if len(logs.paths) != 0 {
		return nil
	}
	v.conclude(r.Review, base)
	return v
}

// Report direction only for fully observed and exposed cohorts. The outcome
// comparison is descriptive and needs its own mature follow-up and costs.
func (v *practiceResult) conclude(f *fitReport, base *loopReport) {
	a, b := v.Baseline, v.Later
	if base != nil && b.Eligible > 0 {
		v.Worst = new(v.Rework + b.Eligible - v.Mature)
	}
	if v.Interrupted {
		v.Next = "review_stopped"
	}
	if v.Over > 0 || v.Counterexamples > 0 || v.AdjustmentMissed > 0 || v.FeedbackOver > 0 {
		v.Next = "review_counterexamples"
	}
	if v.Interrupted || f.Minimum < 2 || a.Known < f.Minimum || b.Known < f.Minimum || a.Known != a.Eligible || b.Known != b.Eligible || a.Uncertain+b.Uncertain+v.Undated != 0 || v.Exposed != b.Eligible {
		return
	}
	if base != nil && (base.Baseline.ShownKnown != a.Eligible || base.Baseline.Shown != 0) {
		return
	}
	delta := int64(b.Matched)*int64(a.Eligible) - int64(a.Matched)*int64(b.Eligible)
	switch {
	case delta > 0:
		v.Behavior = "more_matches"
	case delta < 0:
		v.Behavior = "fewer_matches"
	default:
		v.Behavior = "same_rate"
	}
	if v.Action != "try" || base == nil || v.End == nil || v.AsOf.Before(*v.End) || v.Mature != b.Eligible || base.Baseline.Mature != a.Eligible || v.Timed != b.Eligible || f.Reduction <= 0 || f.Budget == nil || f.FollowUp <= 0 {
		return
	}
	pp := 100 * (float64(base.Baseline.Rework)/float64(a.Eligible) - float64(v.Rework)/float64(b.Eligible))
	v.Reduction = &pp
	v.Benefit = "criteria_not_met"
	if delta > 0 && pp+1e-9 >= float64(f.Reduction) && v.Next != "review_counterexamples" {
		v.Benefit = "observed_threshold"
		v.Next = "human_decision"
	} else {
		v.Next = "review_counterexamples"
	}
}

type practiceRow struct {
	Number     int    `json:"number"`
	Status     string `json:"status"`
	Adjustment string `json:"adjustment,omitempty"`
}
