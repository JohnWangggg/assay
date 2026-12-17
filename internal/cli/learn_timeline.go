package cli

import (
	"slices"
	"time"

	"github.com/spf13/cobra"
)

type timelineReport struct {
	Status   string        `json:"status"`
	Demo     bool          `json:"demo"`
	Timeline learnTimeline `json:"timeline"`
}

type learnTimeline struct {
	Practice    string          `json:"practice"`
	Versions    int             `json:"versions"`
	State       string          `json:"state"`
	Stages      []timelineStage `json:"stages"`
	Totals      timelineTotals  `json:"totals"`
	Limitations []string        `json:"limitations"`
}

type timelineStage struct {
	Revision   int                `json:"revision"`
	Number     int                `json:"number"`
	At         time.Time          `json:"at"`
	Action     string             `json:"action"`
	Reason     string             `json:"reason"`
	Because    int                `json:"because,omitempty"`
	Adjustment string             `json:"adjustment,omitempty"`
	Until      *time.Time         `json:"until,omitempty"`
	Snapshot   learnSnapshot      `json:"snapshot"`
	Changes    []string           `json:"changes,omitempty"`
	Feedback   []timelineFeedback `json:"feedback,omitempty"`
	Totals     *timelineTotals    `json:"totals,omitempty"`
}

type timelineFeedback struct {
	Number     int       `json:"number"`
	At         time.Time `json:"at"`
	Outcome    string    `json:"outcome"`
	Minutes    uint32    `json:"minutes"`
	OverBudget bool      `json:"over_budget"`
}

type timelineTotals struct {
	Outcomes   map[string]int `json:"outcomes"`
	Count      int            `json:"count"`
	Minutes    uint64         `json:"minutes"`
	OverBudget int            `json:"over_budget"`
}

func (c learnChanges) readTimeline(cmd *cobra.Command) *timelineReport {
	if c.track == "" {
		return buildTimeline(fictionalTimeline(), true)
	}
	home, err := resolveHome(cmd)
	if err != nil {
		return nil
	}
	// Do not forward any write options, even if command validation changes.
	v := (learnChanges{track: c.track, history: true}).record(home, &learnReport{}, time.Now().UTC())
	if v == nil {
		return nil
	}
	return buildTimeline(v.History, false)
}

// Events have already passed journal replay. Keep the original 1-based IDs.
func buildTimeline(events []learnEvent, demo bool) *timelineReport {
	if len(events) == 0 {
		return nil
	}
	r := &timelineReport{Status: "timeline", Demo: demo}
	t := &r.Timeline
	t.Limitations = []string{"self_reported", "no_causality_inferred", "implementation_unverified"}
	seen := map[string]int{}
	for i, e := range events {
		s := e.Snapshot
		if e.Action == "feedback" {
			stage := &t.Stages[len(t.Stages)-1]
			f := timelineFeedback{Number: i + 1, At: e.At, Outcome: e.Reason, Minutes: *e.Minutes}
			f.OverBudget = stage.Snapshot.Budget != nil && f.Minutes > *stage.Snapshot.Budget
			stage.Feedback = append(stage.Feedback, f)
			stage.Totals.add(f)
			t.Totals.add(f)
			continue
		}
		if _, ok := practiceRoutes[s.Practice]; !ok || !slices.Contains([]string{"experiment", "adapt_candidate", "adopt_candidate", "conflict", "already_practiced", "defer", "insufficient_evidence"}, s.Assessment) {
			return nil
		}
		t.Practice, t.State = s.Practice, e.Action
		if seen[s.Version] == 0 {
			seen[s.Version] = len(seen) + 1
		}
		stage := timelineStage{Revision: seen[s.Version], Number: i + 1, At: e.At, Action: e.Action, Reason: e.Reason, Snapshot: s, Because: e.Because, Adjustment: e.Adjustment}
		if e.Days > 0 {
			until := e.At.AddDate(0, 0, e.Days)
			stage.Until = &until
		}
		if e.Action == "try" {
			stage.Totals = &timelineTotals{}
		}
		if n := len(t.Stages); n > 0 {
			stage.Changes = timelineChanges(t.Stages[n-1].Snapshot, s)
		}
		t.Stages = append(t.Stages, stage)
	}
	t.Versions = len(seen)
	return r
}

func fictionalTimeline() []learnEvent {
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	j := learnJournal{ID: learnHash("fictional-track")}
	j.Head = j.ID
	s := learnSnapshot{Practice: "clarify", Assessment: "experiment", Budget: new(uint32(5)), Known: 2,
		Source: learnHash("demo source"), Plan: learnHash("demo plan"), Cue: learnHash("demo cue"), Evidence: learnHash("demo receipts"), Findings: learnHash("demo counts"), Version: learnHash("first demo review")}
	for i, e := range []learnEvent{
		{Action: "try", Reason: "test", Days: 7},
		{Action: "feedback", Reason: "helpful", Case: learnHash("one"), Minutes: new(uint32(2))},
		{Action: "feedback", Reason: "counterexample", Case: learnHash("two"), Minutes: new(uint32(6))},
		{Action: "modify", Reason: "too-broad", Because: 3, Adjustment: "narrow-scope"},
		{Action: "defer", Reason: "timing", Days: 14},
	} {
		if e.Action == "defer" {
			s.Source, s.Plan, s.Cue, s.Version = learnHash("new demo source"), learnHash("new demo plan"), learnHash("revised cue"), learnHash("second demo review")
		}
		e.At, e.Snapshot, e.Previous = at.AddDate(0, 0, i), s, j.Head
		if !j.push(e) {
			return nil
		}
	}
	return j.Events
}

func timelineChanges(a, b learnSnapshot) []string {
	var out []string
	for _, check := range []struct {
		key     string
		changed bool
	}{
		{"source_changed", a.Source != b.Source}, {"instruction_changed", a.Cue != b.Cue},
		{"plan_changed", a.Plan != b.Plan}, {"evidence_changed", a.Evidence != b.Evidence},
		{"findings_changed", a.Findings != b.Findings}, {"assessment_changed", a.Assessment != b.Assessment},
		{"budget_changed", (a.Budget == nil) != (b.Budget == nil) || a.Budget != nil && b.Budget != nil && *a.Budget != *b.Budget},
	} {
		if check.changed {
			out = append(out, check.key)
		}
	}
	if len(out) == 0 && a.Version != b.Version {
		return []string{"version_changed"}
	}
	return out
}

func (t *timelineTotals) add(f timelineFeedback) {
	if t.Outcomes == nil {
		t.Outcomes = make(map[string]int)
	}
	t.Outcomes[f.Outcome]++
	t.Minutes += uint64(f.Minutes)
	t.Count++
	if f.OverBudget {
		t.OverBudget++
	}
}
