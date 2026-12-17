package cli

// Keep the source reading distinct from any future observation. These are
// requirements for checking a task, never receipts inferred from a document.
type factReview struct {
	factReport
	Joint         string    `json:"joint"`
	Missing       []string  `json:"missing_checks,omitempty"`
	Uncited       []int     `json:"uncited_qualifier_ids,omitempty"`
	TaskEvidence  [2]string `json:"required_task_evidence"`
	Disagreements []string  `json:"mismatched_checks,omitempty"`
}

func assembleReview(r methodRule, c passageCandidate, report factReport) *factReview {
	out := &factReview{factReport: report, Joint: "uncertain", TaskEvidence: [2]string{taskEvidence(r.Before), taskEvidence(r.After)}}
	answers := make(map[string]string, len(report.Checks))
	cited := make(map[int]bool)
	for _, check := range report.Checks {
		answers[check.Dimension] = check.Answer
		if check.Dimension == "scope" || check.Dimension == "exception" {
			cited[check.EvidenceID] = true
		}
	}
	// A matching final label does not imply that the model found a caveat.
	for _, ids := range [][]int{c.Conditions, c.Exceptions} {
		for _, id := range ids {
			if !cited[id] {
				out.Uncited = append(out.Uncited, id)
			}
		}
	}
	for _, q := range factQuestions {
		switch answers[q.dimension] {
		case "":
			out.Missing = append(out.Missing, q.dimension)
		case expectedFact(q, r):
		default:
			out.Disagreements = append(out.Disagreements, q.dimension)
		}
	}
	switch {
	case report.Status == "invalid" || report.Status == "unavailable" || len(out.Missing) != 0:
		out.Joint = "unavailable"
	case c.Conflict:
		out.Joint = "conflict"
	case c.Semantics.Status == "supported" && report.Status == "supported" && len(out.Disagreements) == 0 && len(c.Conditions)+len(c.Exceptions) == 0:
		out.Joint = "both_supported"
	case c.Semantics.Status == "contradicted" && report.Status == "contradicted":
		out.Joint = "both_contradicted"
	case c.Semantics.Status == "supported" && report.Status == "contradicted", c.Semantics.Status == "contradicted" && report.Status == "supported":
		out.Joint = "conflict"
	}
	return out
}

func taskEvidence(event string) string {
	switch event {
	case "change":
		return "project_edit_receipt"
	case "go_test_edit":
		return "go_test_file_receipt"
	case "go_non_test_edit":
		return "other_go_file_receipt"
	case "check_failed":
		return "failed_project_check"
	case "check_passed":
		return "passing_project_check"
	case "completion":
		return "assistant_completion_claim"
	case "correction":
		return "user_correction"
	default:
		return "unknown"
	}
}
