package cli

import (
	strict "encoding/json/v2"
	"time"

	"github.com/spf13/cobra"
)

type verifyOptions struct {
	enabled               bool
	observations, project string
	logs                  []string
}

func (o *verifyOptions) flags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.BoolVar(&o.enabled, "verify", false, "Compare a recorded practice with later tasks offline, or preview a fictional example")
	f.StringVar(&o.observations, "observations", "", "Explicit follow-up JSON tied to the original track, review and event")
	f.StringArrayVar(&o.logs, "log", nil, "Explicit test-first session log in observation order (repeatable)")
	f.StringVar(&o.project, "project", "", "Exact absolute project directory for the supplied logs")
}

func (o verifyOptions) run(cmd *cobra.Command, opts learnOptions, c learnChanges, args []string) *practiceResult {
	changed := cmd.Flags().Changed
	if !o.enabled || changed("timeline") || changed("history") || c.decision != "" || c.feedback != "" || changed("project") != (len(o.logs) > 0) || len(o.logs) > 64 {
		return nil
	}
	if len(args) == 0 {
		if c.track != "" || changed("observations") || len(o.logs) > 0 {
			return nil
		}
		return verifyExample()
	}
	if c.track == "" || o.observations == "" || o.observations == "-" || opts.evidence == "" {
		return nil
	}
	if len(o.logs) > 0 && (!isCrossCleanAbs(o.project) || isCrossRoot(o.project)) {
		return nil
	}
	var sheet practiceSheet
	if strict.Unmarshal(readObservation(o.observations, 1<<20), &sheet, strict.RejectUnknownMembers(true)) != nil {
		return nil
	}
	home, err := resolveHome(cmd)
	if err != nil {
		return nil
	}
	now := time.Now().UTC()
	history := (learnChanges{track: c.track, history: true}).record(home, &learnReport{}, now)
	if history == nil || sheet.Track != history.ID || sheet.AsOf.After(now) {
		return nil
	}
	report := opts.run(args)
	if report == nil || report.Review == nil || snapshotFor(report).Version != sheet.Review {
		return nil
	}
	return o.compare(report, sheet, history.History)
}

type practiceSheet struct {
	Version string         `json:"version"`
	Track   string         `json:"track_id"`
	Review  string         `json:"review_version"`
	Event   int            `json:"event"`
	Start   time.Time      `json:"started_at"`
	AsOf    time.Time      `json:"as_of"`
	Tasks   []practiceTask `json:"tasks"`
}

type practiceTask struct {
	ID          string          `json:"id"`
	At          time.Time       `json:"at"`
	Eligibility string          `json:"eligibility"`
	Shown       string          `json:"shown,omitempty"`
	Minutes     *uint32         `json:"extra_minutes,omitempty"`
	Rework      string          `json:"rework,omitempty"`
	Submitted   *time.Time      `json:"submitted_at,omitempty"`
	Source      string          `json:"source,omitempty"`
	Digest      string          `json:"log_sha256,omitempty"`
	Entries     []manualReceipt `json:"entries,omitempty"`
	Context     *fitQuestion    `json:"context,omitempty"`
	CheckedAt   *int            `json:"checked_position,omitempty"`
	Complete    bool            `json:"complete,omitempty"`
}
