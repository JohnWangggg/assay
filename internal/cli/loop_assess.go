package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/spf13/cobra"
)

func newAssessCmd() *cobra.Command {
	var rulePath, sourcePath string
	var asJSON bool
	refuse := func(cmd *cobra.Command, reason string) error {
		if asJSON {
			if err := json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{"error": "invalid_input"}); err != nil {
				return err
			}
		}
		return withCode(2, "loop assess: %s", reason)
	}
	cmd := &cobra.Command{
		Use:          "assess <sheet.json> --rule <reviewed-rule.json> --method-source <source>",
		Short:        "Compare manual observations for one reviewed rule and show the user's decision",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if len(args) != 1 || args[0] == "-" || rulePath == "" || sourcePath == "" || rulePath == "-" || sourcePath == "-" {
				return refuse(cmd, "expected a sheet, --rule and --method-source")
			}
			rule, ok := checkedMethodRule(readObservation(rulePath, methodLimit), readObservation(sourcePath, methodLimit))
			if !ok {
				return refuse(cmd, "invalid reviewed rule or source")
			}
			report, err := assessSheet(readObservation(args[0], 4<<20), rule.ReviewDigest)
			if err != nil {
				return refuse(cmd, err.Error())
			}
			if asJSON {
				return json.NewEncoder(out).Encode(report)
			}
			_, err = fmt.Fprintln(out, report.text())
			return err
		},
	}
	cmd.Flags().StringVar(&rulePath, "rule", "", "Reviewed rule JSON")
	cmd.Flags().StringVar(&sourcePath, "method-source", "", "Original method document")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print one JSON document")
	cmd.SetFlagErrorFunc(func(cmd *cobra.Command, _ error) error {
		return refuse(cmd, "invalid arguments")
	})
	return cmd
}

// Keep the input schema separate so a legacy behavior field cannot override observed.
type assessTask struct {
	ID          string  `json:"id"`
	Phase       string  `json:"phase"`
	Eligibility string  `json:"eligibility"`
	Reason      *string `json:"reason"`
	Shown       *string `json:"shown"`
	Observed    *string `json:"observed"`
	Rework      *string `json:"rework"`
	Corrections *uint32 `json:"corrections"`
	Minutes     *uint32 `json:"extra_minutes"`
}

func (a assessTask) task() (loopTask, bool) {
	t := loopTask{ID: a.ID, Phase: a.Phase, Eligibility: a.Eligibility, Reason: a.Reason,
		Shown: a.Shown, Rework: a.Rework, Corrections: a.Corrections, Minutes: a.Minutes}
	if a.Observed != nil {
		switch *a.Observed {
		case "observed":
			t.Failure = new("yes")
		case "reversed":
			t.Failure = new("no")
		case "unknown":
			t.Failure = a.Observed
		default:
			return loopTask{}, false
		}
	}
	return t, t.valid()
}

type assessReport struct {
	loopReport
	FollowUp int      `json:"follow_up_days"`
	Decision string   `json:"user_decision"`
	Delta    *float64 `json:"rework_rate_trial_minus_baseline"`
}

func assessSheet(data []byte, digest string) (*assessReport, error) {
	var sheet struct {
		Digest   string       `json:"review_digest"`
		Project  string       `json:"project"`
		ChangeID string       `json:"change_id"`
		Baseline loopWindow   `json:"baseline"`
		Trial    loopWindow   `json:"trial"`
		FollowUp int          `json:"follow_up_days"`
		Decision string       `json:"decision"`
		Reason   string       `json:"decision_reason"`
		Tasks    []assessTask `json:"tasks"`
	}
	sheet.Decision = "pending"
	if strict.Unmarshal(data, &sheet, strict.RejectUnknownMembers(true)) != nil {
		return nil, errors.New("invalid sheet or unexpected field")
	}
	if digest == "" || sheet.Digest != digest || strings.TrimSpace(sheet.Project) == "" || strings.TrimSpace(sheet.ChangeID) == "" {
		return nil, errors.New("invalid rule binding, project or change")
	}
	if !sheet.Baseline.valid() || !sheet.Trial.valid() || sheet.Baseline.End >= sheet.Trial.Start || sheet.FollowUp <= 0 || len(sheet.Tasks) == 0 {
		return nil, errors.New("invalid windows, follow-up or empty sample")
	}
	switch sheet.Decision {
	case "pending":
	case "keep", "adapt", "retire":
		if strings.TrimSpace(sheet.Reason) == "" {
			return nil, errors.New("human review reason required")
		}
	default:
		return nil, errors.New("invalid user decision")
	}
	r := &assessReport{FollowUp: sheet.FollowUp, Decision: sheet.Decision}
	seen := make(map[string]loopTask)
	for i, row := range sheet.Tasks {
		t, valid := row.task()
		if !valid {
			return nil, fmt.Errorf("invalid task at row %d", i+1)
		}
		phase := &r.Baseline
		if t.Phase == "trial" {
			phase = &r.Trial
		}
		if old, ok := seen[t.ID]; ok {
			if !reflect.DeepEqual(old, t) {
				return nil, fmt.Errorf("conflicting task at row %d", i+1)
			}
			phase.Duplicates++
			continue
		}
		seen[t.ID] = t
		phase.add(t)
	}
	r.Baseline.finish()
	r.Trial.finish()
	if r.Baseline.ReworkRate != nil && r.Trial.ReworkRate != nil {
		r.Delta = new(*r.Trial.ReworkRate - *r.Baseline.ReworkRate)
	}
	return r, nil
}

func (r assessReport) text() string {
	delta := "unknown"
	if r.Delta != nil {
		delta = fmt.Sprintf("%+.1f percentage points", 100*(*r.Delta))
	}
	return fmt.Sprintf(`Manual observations only. No benefit inferred. User-reported decision: %s
Follow-up: %d days. Correct means observed in the reviewed order.
baseline
%s
trial
%s
Rework rate (trial minus baseline): %s`, r.Decision, r.FollowUp, r.Baseline.text(), r.Trial.text(), delta)
}
