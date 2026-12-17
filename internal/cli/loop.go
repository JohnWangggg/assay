package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const loopTemplate = `{
  "change_id": "demo-red-v1",
  "source": "example/test-first",
  "revision": "demo-1",
  "method": "Observe the intended regression failure before editing the fix",
  "local_difference": "Tests sometimes run only after edits",
  "scope": "Demo parser: reproducible logic bugs with a test harness",
  "baseline": {"start":"2026-01-01","end":"2026-01-14"},
  "trial": {"start":"2026-01-15","end":"2026-01-28"},
  "follow_up_days": 7,
  "tasks": [
    {"id":"a","phase":"baseline","eligibility":"eligible","shown":"no","pre_fix_failure":"unknown","rework":"no"},
    {"id":"b","phase":"baseline","eligibility":"excluded","reason":"Planned label change"},
    {"id":"c","phase":"trial","eligibility":"eligible","shown":"yes","pre_fix_failure":"yes","rework":"pending","corrections":0,"extra_minutes":6},
    {"id":"d","phase":"trial","eligibility":"unknown","reason":"Reproducibility unclear"}
  ]
}`

func newLoopCmd() *cobra.Command {
	loop := &cobra.Command{Use: "loop", Short: "Review manual field notes offline"}
	template := &cobra.Command{Use: "template", Short: "Print a fictional JSON example", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), loopTemplate)
		return err
	}}
	var asJSON bool
	score := &cobra.Command{Use: "score <file>", Short: "Summarize one manual comparison without deciding benefit", RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		report, err := readLoop(args)
		if err != nil {
			if asJSON {
				if e := json.NewEncoder(out).Encode(map[string]string{"error": "invalid_input"}); e != nil {
					return e
				}
			}
			return withCode(2, "loop score: %s", err)
		}
		if asJSON {
			return json.NewEncoder(out).Encode(report)
		}
		_, err = fmt.Fprintf(out, "Manual observations only; no benefit inferred.\nbaseline\n%s\ntrial\n%s\n", report.Baseline.text(), report.Trial.text())
		return err
	}}
	score.Flags().BoolVar(&asJSON, "json", false, "Print one JSON document")
	loop.AddCommand(template, score, newObserveCmd(), newMethodCmd(), newAssessCmd())
	return loop
}

type loopWindow struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

func (w loopWindow) valid() bool {
	_, a := time.Parse(time.DateOnly, w.Start)
	_, b := time.Parse(time.DateOnly, w.End)
	return a == nil && b == nil && w.Start <= w.End
}

type loopRecord struct {
	ChangeID   string     `json:"change_id"`
	Source     string     `json:"source"`
	Revision   string     `json:"revision"`
	Method     string     `json:"method"`
	Difference string     `json:"local_difference"`
	Scope      string     `json:"scope"`
	Baseline   loopWindow `json:"baseline"`
	Trial      loopWindow `json:"trial"`
	FollowUp   int        `json:"follow_up_days"`
	Tasks      []loopTask `json:"tasks"`
}
type loopTask struct {
	ID          string  `json:"id"`
	Phase       string  `json:"phase"`
	Eligibility string  `json:"eligibility"`
	Reason      *string `json:"reason"`
	Shown       *string `json:"shown"`
	Failure     *string `json:"pre_fix_failure"`
	Rework      *string `json:"rework"`
	Corrections *uint32 `json:"corrections"`
	Minutes     *uint32 `json:"extra_minutes"`
}

func (t loopTask) valid() bool {
	if t.ID == "" || strings.TrimSpace(t.ID) != t.ID || (t.Phase != "baseline" && t.Phase != "trial") {
		return false
	}
	if t.Reason != nil && strings.TrimSpace(*t.Reason) == "" {
		return false
	}
	switch t.Eligibility {
	case "excluded", "unknown":
		return t.Reason != nil && t.Shown == nil && t.Failure == nil && t.Rework == nil && t.Corrections == nil && t.Minutes == nil
	case "eligible":
		observed := func(s *string) bool { return s != nil && (*s == "yes" || *s == "no" || *s == "unknown") }
		return observed(t.Shown) && observed(t.Failure) && t.Rework != nil && slices.Contains([]string{"yes", "no", "pending", "missing"}, *t.Rework)
	}
	return false
}

type loopReport struct {
	Baseline loopStats `json:"baseline"`
	Trial    loopStats `json:"trial"`
}

// Return only controlled diagnostics: paths, decoder errors and IDs may all be private.
func readLoop(args []string) (*loopReport, error) {
	const limit = 4 << 20
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" || args[0] == "-" {
		return nil, errors.New("expected one file")
	}
	info, err := os.Lstat(args[0])
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("file not found")
	}
	if err != nil {
		return nil, errors.New("cannot inspect file")
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("expected a regular file up to 4 MiB")
	}
	f, err := os.Open(args[0])
	if err != nil {
		return nil, errors.New("cannot open file")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return nil, errors.New("cannot read bounded input")
	}
	return scoreLoopRecord(data)
}

// Score the exact bytes whose digest was checked by an offline caller.
func scoreLoopRecord(data []byte) (*loopReport, error) {
	var r loopRecord
	// v2 rejects duplicate names, invalid UTF-8 and case variants by default.
	if strict.Unmarshal(data, &r, strict.RejectUnknownMembers(true)) != nil {
		return nil, errors.New("invalid JSON or unexpected field/type; see loop template")
	}
	for _, s := range []string{r.ChangeID, r.Source, r.Revision, r.Method, r.Difference, r.Scope} {
		if strings.TrimSpace(s) == "" {
			return nil, errors.New("missing change, provenance, contrast or scope")
		}
	}
	// Collect ordinary work without inventing an intervention window.
	baselineOnly := r.Trial == (loopWindow{})
	if !r.Baseline.valid() || !baselineOnly && (!r.Trial.valid() || r.Baseline.End >= r.Trial.Start) || r.FollowUp <= 0 {
		return nil, errors.New("invalid windows or follow-up")
	}
	if len(r.Tasks) == 0 {
		return nil, errors.New("no tasks")
	}
	var result loopReport
	seen := map[string]loopTask{}
	for i, t := range r.Tasks {
		if !t.valid() || baselineOnly && t.Phase != "baseline" {
			return nil, fmt.Errorf("invalid task at row %d", i+1)
		}
		phase := &result.Baseline
		if t.Phase == "trial" {
			phase = &result.Trial
		}
		if old, ok := seen[t.ID]; ok {
			if !reflect.DeepEqual(old, t) {
				return nil, fmt.Errorf("conflicting duplicate at row %d", i+1)
			}
			phase.Duplicates++
			continue
		}
		seen[t.ID] = t
		phase.add(t)
	}
	result.Baseline.finish()
	result.Trial.finish()
	return &result, nil
}

type loopStats struct {
	Screened         int      `json:"screened"`
	Duplicates       int      `json:"duplicates"`
	Eligible         int      `json:"eligible"`
	Excluded         int      `json:"excluded"`
	Unknown          int      `json:"unknown_eligibility"`
	Shown            int      `json:"shown"`
	ShownKnown       int      `json:"shown_known"`
	Observable       int      `json:"observable"`
	Correct          int      `json:"correct"`
	Mature           int      `json:"mature"`
	Rework           int      `json:"rework"`
	Pending          int      `json:"pending"`
	Missing          int      `json:"missing"`
	Worst            int      `json:"worst_case_rework"`
	Corrections      *uint64  `json:"corrections"`
	Observed         int      `json:"corrections_observed"`
	Timed            int      `json:"timed"`
	Median           *float64 `json:"median_extra_minutes"`
	EligibleRate     *float64 `json:"eligible_rate"`
	ExposureCoverage *float64 `json:"exposure_coverage"`
	ShownRate        *float64 `json:"shown_rate"`
	OrderCoverage    *float64 `json:"order_coverage"`
	CorrectRate      *float64 `json:"correct_rate"`
	OutcomeCoverage  *float64 `json:"outcome_coverage"`
	ReworkRate       *float64 `json:"rework_rate"`
	IncompleteRate   *float64 `json:"incomplete_rate"`
	WorstRate        *float64 `json:"worst_case_rate"`
	minutes          []float64
}

func (s *loopStats) add(t loopTask) {
	s.Screened++
	switch t.Eligibility {
	case "excluded":
		s.Excluded++
		return
	case "unknown":
		s.Unknown++
		return
	}
	s.Eligible++
	if *t.Shown != "unknown" {
		s.ShownKnown++
	}
	if *t.Shown == "yes" {
		s.Shown++
	}
	if *t.Failure != "unknown" {
		s.Observable++
	}
	if *t.Failure == "yes" {
		s.Correct++
	}
	// Follow up every eligible task, even with no observable order or exposure.
	switch *t.Rework {
	case "pending":
		s.Pending++
	case "missing":
		s.Missing++
	case "yes":
		s.Rework++
		s.Mature++
	case "no":
		s.Mature++
	}
	if t.Corrections != nil {
		if s.Corrections == nil {
			s.Corrections = new(uint64)
		}
		*s.Corrections += uint64(*t.Corrections)
		s.Observed++
	}
	if t.Minutes != nil {
		s.minutes = append(s.minutes, float64(*t.Minutes))
	}
}
func loopRate(n, d int) *float64 {
	if d == 0 {
		return nil
	}
	v := float64(n) / float64(d)
	return &v
}
func (s *loopStats) finish() {
	s.Worst = s.Rework + s.Pending + s.Missing
	s.EligibleRate = loopRate(s.Eligible, s.Screened)
	s.ExposureCoverage = loopRate(s.ShownKnown, s.Eligible)
	s.ShownRate = loopRate(s.Shown, s.ShownKnown)
	s.OrderCoverage = loopRate(s.Observable, s.Eligible)
	s.CorrectRate = loopRate(s.Correct, s.Observable)
	s.OutcomeCoverage = loopRate(s.Mature, s.Eligible)
	s.ReworkRate = loopRate(s.Rework, s.Mature)
	s.IncompleteRate = loopRate(s.Pending+s.Missing, s.Eligible)
	s.WorstRate = loopRate(s.Worst, s.Eligible)
	s.Timed = len(s.minutes)
	if n := s.Timed; n > 0 {
		slices.Sort(s.minutes)
		v := (s.minutes[(n-1)/2] + s.minutes[n/2]) / 2
		s.Median = &v
	}
}
func (s loopStats) text() string {
	ratio := func(n, d int) string {
		if d == 0 {
			return "unknown (0/0)"
		}
		return fmt.Sprintf("%d/%d (%.1f%%)", n, d, 100*float64(n)/float64(d))
	}
	corrections, median := "unknown", "unknown"
	if s.Corrections != nil {
		corrections = fmt.Sprint(*s.Corrections)
	}
	if s.Median != nil {
		median = fmt.Sprint(*s.Median)
	}
	return fmt.Sprintf(`  eligible/screened %s; excluded %d; unknown eligibility %d; duplicates skipped %d
  shown/known %s; exposure coverage %s
  observable/eligible %s; correct/observable %s
  mature/eligible %s; rework/mature %s
  pending %d; missing %d; incomplete/eligible %s; worst case/eligible %s
  human corrections %s across %d tasks; median extra minutes %s (%d timed)`, ratio(s.Eligible, s.Screened), s.Excluded, s.Unknown, s.Duplicates, ratio(s.Shown, s.ShownKnown), ratio(s.ShownKnown, s.Eligible), ratio(s.Observable, s.Eligible), ratio(s.Correct, s.Observable), ratio(s.Mature, s.Eligible), ratio(s.Rework, s.Mature), s.Pending, s.Missing, ratio(s.Pending+s.Missing, s.Eligible), ratio(s.Worst, s.Eligible), corrections, s.Observed, median, s.Timed)
}
