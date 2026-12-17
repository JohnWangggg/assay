package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFitDecisions(t *testing.T) {
	src := readObservation("../../docs/examples/observability-guide.md", methodLimit)
	p := observability(src, "demo-1", 17).Plans[0]
	var sheet loopRecord
	if json.Unmarshal([]byte(loopTemplate), &sheet) != nil {
		t.Fatal("invalid template")
	}
	mk := func(id, phase, shown, order, rework string) loopTask {
		return loopTask{ID: id, Phase: phase, Eligibility: "eligible", Shown: &shown, Failure: &order, Rework: &rework, Minutes: new(uint32(2))}
	}
	b1, b2 := mk("a", "baseline", "no", "no", "yes"), mk("b", "baseline", "no", "yes", "no")
	t1, t2 := mk("c", "trial", "yes", "yes", "no"), mk("d", "trial", "yes", "yes", "no")
	for _, tc := range []struct{ name, want string }{
		{"complete", "adopt_candidate"}, {"manual", "insufficient_evidence"}, {"review_pending", "insufficient_evidence"}, {"insufficient", "insufficient_evidence"},
		{"pending", "insufficient_evidence"}, {"not_shown", "insufficient_evidence"}, {"missing_time", "insufficient_evidence"}, {"control_exposed", "insufficient_evidence"},
		{"unchanged_order", "defer"}, {"harm", "defer"}, {"actual_overrun", "defer"}, {"estimate_overrun", "defer"}, {"irrelevant", "defer"}, {"blocked", "conflict"},
		{"baseline", "experiment"}, {"adapt", "adapt_candidate"}, {"routine", "already_practiced"}, {"no_budget", "insufficient_evidence"}, {"no_threshold", "insufficient_evidence"},
		{"duplicate", "adopt_candidate"}, {"unknown_eligibility", "insufficient_evidence"}, {"too_few", "insufficient_evidence"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := p
			in := fitInput{Version: "v1", Plan: p.Digest, SourceRef: sheet.Source, Reviewed: true, Relevance: "relevant", Compatibility: "compatible", Minimum: 2, Budget: new(uint32(5)), Estimate: new(uint32(2)), Metric: "same_defect_rework", Reduction: 50, FollowUp: sheet.FollowUp}
			rows := []loopTask{b1, b2, t1, t2}
			switch tc.name {
			case "manual":
				plan.Reason = "manual_hypothesis"
			case "review_pending":
				in.Reviewed = false
			case "insufficient":
				rows[0].Failure = new("unknown")
			case "pending":
				rows[2].Rework = new("pending")
			case "not_shown":
				rows[3].Shown = new("no")
			case "control_exposed":
				rows[0].Shown = new("yes")
			case "missing_time":
				rows[3].Minutes = nil
			case "unchanged_order":
				rows[2].Failure = new("no")
			case "harm":
				rows[2].Rework = new("yes")
				rows[3].Rework = new("yes")
			case "actual_overrun":
				rows[3].Minutes = new(uint32(6))
			case "estimate_overrun":
				in.Estimate = new(uint32(6))
			case "irrelevant":
				in.Relevance = "irrelevant"
			case "blocked":
				in.Compatibility = "blocked"
			case "baseline", "adapt", "routine":
				rows = rows[:2]
				in.Reviewed = false
				if tc.name == "adapt" {
					in.Compatibility = "adapt"
				}
				if tc.name == "routine" {
					rows[0].Failure = new("yes")
				}
			case "no_budget":
				in.Budget = nil
			case "no_threshold":
				in.Reduction = 0
			case "duplicate":
				rows = append(rows, t1)
			case "unknown_eligibility":
				rows = append(rows, loopTask{ID: "other", Phase: "trial", Eligibility: "unknown", Reason: new("unclear")})
			case "too_few":
				in.Minimum = 3
			}
			sheet.Tasks = rows
			data, _ := json.Marshal(sheet)
			in.Evidence = methodHash(data)
			r := assessFit(plan, sheet.Revision, in, data)
			if r == nil || r.Decision != tc.want || r.Reason == "" || r.Next == "" {
				t.Fatalf("wanted %s got %+v", tc.want, r)
			}
			if tc.want == "adopt_candidate" && (r.ObservedDelta == nil || *r.ObservedDelta != 50 || r.Trial.Eligible != 2 || r.Dimensions.Cost != "within_measured") {
				t.Fatal("bad count or reduction")
			}
			if assessFit(plan, "different", in, data) != nil || assessFit(plan, sheet.Revision, in, append(data, ' ')) != nil {
				t.Fatal("stale input accepted")
			}
			if bytes, _ := json.Marshal(r); strings.Contains(string(bytes), sheet.Scope) {
				t.Fatal("scope leaked")
			}
		})
	}
}
