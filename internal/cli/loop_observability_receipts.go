package cli

import (
	strict "encoding/json/v2"
	"slices"
)

// The reviewer supplies opaque positive ordinals, not transcript text.
// A subject is the file, decision, question or interface within one task.
type receiptIndex struct {
	Version string        `json:"version"`
	Digest  string        `json:"plan_sha256"`
	Cases   []receiptCase `json:"cases"`
}

type receiptCase struct {
	Task    int             `json:"task"`
	Subject int             `json:"subject"`
	Entries []manualReceipt `json:"entries"`
}

type manualReceipt struct {
	Kind     string `json:"kind"`
	Position int    `json:"position"`
}

type receiptResult struct {
	Index   int      `json:"index"`
	Status  string   `json:"status"`
	Reason  string   `json:"reason"`
	Missing []string `json:"missing,omitempty"`
}

type receiptCoverage struct {
	Groups     int             `json:"groups"`
	Ordered    int             `json:"ordered"`
	Reversed   int             `json:"reversed"`
	Reviewable int             `json:"reviewable"`
	Unknown    int             `json:"unknown"`
	Results    []receiptResult `json:"results"`
}

// Do not substitute handwritten receipts for observed tool events, mature
// cohorts or capabilities without a reliable proxy. A complete artifact
// checklist merely permits inspection. It makes no judgment of its quality.
func reviewReceipts(plan practicePlan, data []byte) *receiptCoverage {
	if plan.Mode != "manual_order" && plan.Mode != "artifact_review" {
		return nil
	}
	var in receiptIndex
	if len(data) > methodLimit || strict.Unmarshal(data, &in, strict.RejectUnknownMembers(true)) != nil ||
		in.Version != "v1" || in.Digest != plan.Digest || len(in.Cases) == 0 || len(in.Cases) > 128 {
		return nil
	}
	out := &receiptCoverage{Groups: len(in.Cases)}
	seen := make(map[[2]int]bool)
	for i, c := range in.Cases {
		key := [2]int{c.Task, c.Subject}
		if c.Task <= 0 || c.Subject <= 0 || seen[key] || c.Entries == nil || len(c.Entries) > 64 {
			return nil
		}
		seen[key] = true
		result := receiptResult{Index: i + 1, Status: "unknown"}
		positions := map[string]int{}
		used := map[int]bool{}
		ambiguous := false
		for _, e := range c.Entries {
			if !slices.Contains(plan.Required, e.Kind) || e.Position <= 0 {
				return nil
			}
			if positions[e.Kind] > 0 || used[e.Position] {
				ambiguous = true
			}
			positions[e.Kind], used[e.Position] = e.Position, true
		}
		last, reversed := 0, false
		for _, kind := range plan.Required {
			pos := positions[kind]
			if pos == 0 {
				result.Missing = append(result.Missing, kind)
			}
			if last > pos {
				reversed = true
			}
			last = pos
		}
		switch {
		case len(result.Missing) > 0:
			out.Unknown++
			result.Reason = "missing_receipts"
		case ambiguous:
			out.Unknown++
			result.Reason = "ambiguous_receipts"
		case plan.Mode == "artifact_review":
			out.Reviewable++
			result.Status, result.Reason = "reviewable", "human_judgment_required"
		case reversed:
			out.Reversed++
			result.Status, result.Reason = "reversed", "reported_order_differs"
		default:
			out.Ordered++
			result.Status, result.Reason = "ordered", "reported_order_matches"
		}
		out.Results = append(out.Results, result)
	}
	return out
}
