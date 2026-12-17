package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"slices"

	"github.com/spf13/cobra"
)

// Only structured, explicit local inputs. No task text, user preference file
// or session discovery. Both the source plan and local record are pinned.
type fitInput struct {
	Version  string `json:"version"`
	Plan     string `json:"plan_sha256"`
	Evidence string `json:"evidence_sha256"`
	// These fields apply only to a pinned test-first comparison.
	SourceRef     string       `json:"source_ref,omitempty"`
	Reviewed      bool         `json:"comparison_reviewed,omitempty"`
	Relevance     string       `json:"relevance"`
	Compatibility string       `json:"compatibility"`
	Minimum       int          `json:"minimum_tasks"`
	Budget        *uint32      `json:"max_extra_minutes"`
	Estimate      *uint32      `json:"expected_extra_minutes"`
	Metric        string       `json:"metric"`
	Reduction     int          `json:"min_reduction_pp"`
	FollowUp      int          `json:"follow_up_days"`
	Question      *fitQuestion `json:"question,omitempty"`
}

type fitQuestion struct {
	Material   string `json:"material"`
	Answer     string `json:"answer"`
	Permission string `json:"permission"`
}

// Permission is a separate question. Resolving the user's intent does not
// grant authorization and this preview never initiates an action.
func clarificationActionFor(q fitQuestion) string {
	if !slices.Contains([]string{"yes", "no", "unknown"}, q.Material) ||
		!slices.Contains([]string{"provided", "prior_decision", "local_source", "user_only", "unknown"}, q.Answer) ||
		!slices.Contains([]string{"not_needed", "granted", "required", "unknown"}, q.Permission) {
		return ""
	}
	switch {
	case q.Permission == "required":
		return "confirm"
	case q.Permission == "unknown":
		return "unknown"
	case q.Answer == "provided":
		return "proceed"
	case q.Answer == "prior_decision":
		return "reuse"
	case q.Material == "no":
		return "proceed"
	case q.Answer == "local_source":
		return "inspect"
	case q.Material == "yes" && q.Answer == "user_only":
		return "ask"
	default:
		return "unknown"
	}
}

type fitDimensions struct {
	Relevance      string `json:"relevance"`
	Novelty        string `json:"novelty"`
	Compatibility  string `json:"compatibility"`
	Evidence       string `json:"evidence"`
	Cost           string `json:"cost"`
	Falsifiability string `json:"falsifiability"`
}

type fitCounts struct {
	Eligible  int `json:"eligible"`
	Known     int `json:"known"`
	Matched   int `json:"matched"`
	Unknown   int `json:"unknown"`
	Excluded  int `json:"excluded"`
	Uncertain int `json:"eligibility_unknown"`
}

func newApplicabilityCmd() *cobra.Command {
	var revision, profile, evidence, practice string
	var line int
	cmd := &cobra.Command{Use: "applicability <source-file>", Short: "Review a proposed practice against one local evidence set offline", RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 || line <= 0 || profile == "" || cmd.Flags().Changed("practice") && practice == "" || cmd.Flags().Changed("evidence") && evidence == "" {
			return invalidMethod(cmd)
		}
		plans := planPractice(readObservation(args[0], methodLimit), revision, line, practice)
		if plans == nil || plans.Plans[0].Practice == "unknown" {
			return invalidMethod(cmd)
		}
		var in fitInput
		if strict.Unmarshal(readObservation(profile, methodLimit), &in, strict.RejectUnknownMembers(true)) != nil {
			return invalidMethod(cmd)
		}
		var data []byte
		if evidence != "" {
			data = readObservation(evidence, 4<<20)
			if len(data) == 0 {
				return invalidMethod(cmd)
			}
		}
		r := assessFit(plans.Plans[0], revision, in, data)
		if r == nil {
			return invalidMethod(cmd)
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(r)
	}}
	cmd.Flags().StringVar(&revision, "revision", "", "Source revision used for the observation plan")
	cmd.Flags().IntVar(&line, "line", 0, "Physical source line (1-based)")
	cmd.Flags().StringVar(&practice, "practice", "", "Same optional manual hypothesis as observability")
	cmd.Flags().StringVar(&profile, "profile", "", "Explicit local assessment criteria JSON")
	cmd.Flags().StringVar(&evidence, "evidence", "", "Optional local receipt index or test-first sheet pinned by the profile")
	return cmd
}

type fitReport struct {
	Status         string        `json:"status"`
	Decision       string        `json:"decision"`
	Reason         string        `json:"reason"`
	Next           string        `json:"next"`
	Plan           practicePlan  `json:"plan"`
	Dimensions     fitDimensions `json:"dimensions"`
	Baseline       fitCounts     `json:"baseline"`
	Question       string        `json:"clarification_action,omitempty"`
	Trial          *fitCounts    `json:"trial,omitempty"`
	Metric         string        `json:"metric"`
	Reduction      int           `json:"min_reduction_pp"`
	Budget         *uint32       `json:"max_extra_minutes"`
	Estimate       *uint32       `json:"expected_extra_minutes"`
	Minimum        int           `json:"minimum_tasks"`
	FollowUp       int           `json:"follow_up_days"`
	ObservedDelta  *float64      `json:"observed_reduction_pp,omitempty"`
	Comparison     string        `json:"comparison"`
	Reviewed       bool          `json:"comparison_reviewed"`
	BaselineMature int           `json:"baseline_mature"`
	TrialMature    int           `json:"trial_mature"`
	Limitations    []string      `json:"limitations"`
}
