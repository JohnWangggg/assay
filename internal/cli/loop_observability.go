package cli

import (
	"encoding/json"
	"strings"

	"github.com/spf13/cobra"
)

// A plan describes what evidence a reviewer would need, never a finding
// about a person's skills. Only the first two routes have a v1 adapter.
type evidenceRoute struct {
	Mode     string   `json:"mode"`
	Required []string `json:"required"`
	Limit    string   `json:"limit"`
}

var practiceRoutes = map[string]evidenceRoute{
	"test_first":            {"event_order", []string{"check_failed", "change"}, "defect_identity_unverified"},
	"verify_before_done":    {"event_order", []string{"check_passed", "completion"}, "coverage_unverified"},
	"read_before_edit":      {"manual_order", []string{"file_read", "file_edit"}, "comprehension_unverified"},
	"clarify":               {"manual_order", []string{"clarifying_question", "user_answer", "implementation"}, "question_relevance_unverified"},
	"compatibility":         {"manual_order", []string{"impact_analysis", "interface_change"}, "compatibility_unverified"},
	"single_responsibility": {"artifact_review", []string{"change_diff", "responsibility_review"}, "quality_requires_judgment"},
	"counterevidence":       {"artifact_review", []string{"opposing_evidence", "decision_rationale"}, "weighing_requires_judgment"},
	"rework":                {"longitudinal", []string{"baseline_cohort", "trial_cohort", "mature_follow_up"}, "benefit_requires_comparison"},
	"unobservable":          {"not_observable", []string{}, "no_reliable_proxy"},
	"unknown":               {"undetermined", []string{}, "interpretation_required"},
}

type practicePlan struct {
	Line     int    `json:"line"`
	UnitID   int    `json:"unit_id"`
	Role     string `json:"role"`
	Practice string `json:"practice"`
	Reason   string `json:"reason"`
	Digest   string `json:"plan_sha256"`
	evidenceRoute
}

type observabilityReport struct {
	Status     string           `json:"status"`
	Source     string           `json:"source_sha256"`
	Classified int              `json:"classified"`
	Unresolved int              `json:"unresolved"`
	Context    int              `json:"context_only"`
	Plans      []practicePlan   `json:"plans"`
	Coverage   *receiptCoverage `json:"coverage,omitempty"`
}

func observability(src []byte, revision string, line int) *observabilityReport {
	return planPractice(src, revision, line, "")
}

func planPractice(src []byte, revision string, line int, suggested string) *observabilityReport {
	if !methodRevision.MatchString(revision) || !methodText(revision, false) || !safeMethodDocument(src) || line < 0 {
		return nil
	}
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	report := &observabilityReport{Status: "plan_only", Source: methodHash(src), Plans: []practicePlan{}}
	for _, row := range documentRoles(src, indexPassages(src)) {
		if line != 0 && row.Start != line {
			continue
		}
		practice, why := "unknown", "context_only"
		if row.UnitID != 0 && row.Region == "body" {
			practice, why = classifyPractice(lines[row.Start-1], row.Role)
		}
		if suggested != "" {
			if line == 0 || why != "no_signal" || practice != "unknown" || suggested == "unknown" {
				return nil
			}
			practice, why = suggested, "manual_hypothesis"
		}
		switch {
		case why == "context_only":
			report.Context++
		case practice == "unknown":
			report.Unresolved++
		default:
			report.Classified++
		}
		if line == 0 && practice == "unknown" {
			continue
		}
		route, ok := practiceRoutes[practice]
		if !ok {
			return nil
		}
		p := practicePlan{Line: row.Start, UnitID: row.UnitID, Role: row.Role, Practice: practice, Reason: why, evidenceRoute: route}
		identity, _ := json.Marshal([]any{"observability-v1", report.Source, revision, p})
		p.Digest = methodHash(identity)
		report.Plans = append(report.Plans, p)
	}
	if line != 0 && len(report.Plans) != 1 {
		return nil
	}
	return report
}

func newObservabilityCmd() *cobra.Command {
	var revision, evidence, practice string
	var line int
	cmd := &cobra.Command{Use: "observability <source-file>", Short: "Plan how a practice could be observed and check receipt coverage offline", RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 || cmd.Flags().Changed("line") && line <= 0 || cmd.Flags().Changed("evidence") && (line <= 0 || strings.TrimSpace(evidence) == "") {
			return invalidMethod(cmd)
		}
		if cmd.Flags().Changed("practice") && (practice == "" || line <= 0) {
			return invalidMethod(cmd)
		}
		r := planPractice(readObservation(args[0], methodLimit), revision, line, practice)
		if r == nil {
			return invalidMethod(cmd)
		}
		if evidence != "" {
			r.Coverage = reviewReceipts(r.Plans[0], observationInput(evidence, methodLimit, cmd.InOrStdin()))
			if r.Coverage == nil {
				return invalidMethod(cmd)
			}
			r.Status = "manual_coverage"
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(r)
	}}
	cmd.Flags().StringVar(&revision, "revision", "", "Source revision identifier")
	cmd.Flags().IntVar(&line, "line", 0, "Inspect one nonblank physical line (1-based)")
	cmd.Flags().StringVar(&practice, "practice", "", "Suggest a known practice for one unclassified body line (requires --line)")
	cmd.Flags().StringVar(&evidence, "evidence", "", "Optional plan-bound manual receipt index or - for stdin (requires --line)")
	return cmd
}
