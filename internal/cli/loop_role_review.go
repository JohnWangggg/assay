package cli

import "strings"

// A reading of the anchor is never evidence of an action in a user's task.
type anchorReview struct {
	Role          string    `json:"role"`
	EventMentions [2]string `json:"event_mentions"`
	Review        string    `json:"review"`
	Receipts      [2]string `json:"required_task_evidence"`
}

func mentionInAnchor(event, text string) string {
	rx := semanticActions[event]
	if rx == nil {
		return "unknown"
	}
	seen := false
	for _, match := range rx.FindAllString(text, -1) {
		if event == "go_non_test_edit" {
			lower := strings.ToLower(match)
			if strings.Contains(lower, "_test.go") && !strings.Contains(lower, "other than") && !strings.Contains(lower, "does not end") {
				continue
			}
		}
		if seen {
			return "multiple"
		}
		seen = true
	}
	if seen {
		return "single"
	}
	return "not_matched"
}

func reviewRoleAnchor(c passageCandidate, anchor string, roles []documentRole) anchorReview {
	a := anchorReview{
		Role: "unknown", Review: "role_uncertain",
		EventMentions: [2]string{mentionInAnchor(c.Before, anchor), mentionInAnchor(c.After, anchor)},
		Receipts:      [2]string{taskEvidence(c.Before), taskEvidence(c.After)},
	}
	for _, part := range roles {
		if part.UnitID == c.EvidenceID && c.AnchorLine >= part.Start && c.AnchorLine <= part.End {
			a.Role = part.Role
			break
		}
	}
	switch a.Role {
	case "example", "counterexample", "rationale", "metadata", "trigger", "heading":
		a.Review = "context_only"
	case "condition", "exception":
		a.Review = "check_applicability"
	case "step", "principle":
		switch {
		case a.EventMentions != [2]string{"single", "single"}:
			a.Review = "check_event_pair"
		case c.Conflict || c.Semantics.Status != "supported":
			a.Review = "check_order_or_scope"
		default:
			a.Review = "inspect_task_evidence"
		}
	}
	return a
}
