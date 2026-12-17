package cli

import (
	"encoding/json"
	"slices"
	"time"
)

// Each track is a caller-selected project/practice alias. Retain digests,
// controlled choices and costs only. No documents or free-text notes.
type learnSnapshot struct {
	Practice   string  `json:"practice"`
	Version    string  `json:"version"`
	Plan       string  `json:"plan_sha256"`
	Source     string  `json:"source_sha256"`
	Cue        string  `json:"cue_sha256"`
	Evidence   string  `json:"evidence_sha256,omitempty"`
	Assessment string  `json:"assessment"`
	Findings   string  `json:"findings_sha256"`
	Known      int     `json:"known"`
	Mature     int     `json:"mature"`
	Budget     *uint32 `json:"budget,omitempty"`
}

type learnEvent struct {
	At       time.Time     `json:"at"`
	Action   string        `json:"action"`
	Reason   string        `json:"reason"`
	Snapshot learnSnapshot `json:"snapshot"`
	Days     int           `json:"days,omitempty"`
	Case     string        `json:"case_sha256,omitempty"`
	Minutes  *uint32       `json:"minutes,omitempty"`
	Previous string        `json:"previous"`
	// Omit absent fields so existing journals replay with their original hashes.
	Because    int    `json:"because,omitempty"`
	Adjustment string `json:"adjustment,omitempty"`
}

type learnJournal struct {
	ID     string       `json:"id"`
	Events []learnEvent `json:"events"`
	Head   string       `json:"head"`
}

type learnTracking struct {
	ID              string       `json:"id"`
	Version         string       `json:"version"`
	Expect          string       `json:"expect"`
	State           string       `json:"state"`
	DecisionVersion string       `json:"decision_version,omitempty"`
	Reason          string       `json:"reason,omitempty"`
	Prompt          bool         `json:"prompt"`
	Trigger         string       `json:"trigger"`
	Recorded        bool         `json:"recorded"`
	Count           int          `json:"count"`
	Until           *time.Time   `json:"until,omitempty"`
	Feedback        int          `json:"feedback"`
	Minutes         uint64       `json:"minutes"`
	Counterexamples int          `json:"counterexamples"`
	OverBudget      bool         `json:"over_budget"`
	History         []learnEvent `json:"history,omitempty"`
}

func (j learnJournal) current() int {
	for i := len(j.Events) - 1; i >= 0; i-- {
		if j.Events[i].Action != "feedback" {
			return i
		}
	}
	return -1
}

func (j learnJournal) view(s learnSnapshot, now time.Time) *learnTracking {
	v := &learnTracking{ID: j.ID, Version: s.Version, Count: len(j.Events), State: "open", Prompt: true, Trigger: "first_review"}
	v.Expect = learnHash([]string{j.ID, j.Head, s.Version})
	i := j.current()
	if i < 0 {
		return v
	}
	last := j.Events[i]
	if last.Snapshot.Practice != s.Practice {
		return nil
	}
	v.State, v.Reason, v.DecisionVersion = last.Action, last.Reason, last.Snapshot.Version
	if last.Action == "undo" {
		v.Trigger = "withdrawn"
		return v
	}
	v.Prompt, v.Trigger = false, "unchanged"
	if last.Days > 0 {
		until := last.At.AddDate(0, 0, last.Days)
		v.Until = &until
		if !now.Before(until) {
			v.Prompt, v.Trigger = true, "review_due"
		}
	}
	for _, e := range j.Events[i+1:] {
		v.Feedback++
		v.Minutes += uint64(*e.Minutes)
		if e.Reason == "counterexample" || e.Reason == "harm" {
			v.Counterexamples++
		}
		if last.Snapshot.Budget != nil && *e.Minutes > *last.Snapshot.Budget {
			v.Prompt, v.Trigger, v.OverBudget = true, "cost_exceeded", true
		}
	}
	if v.Counterexamples > 0 {
		v.Prompt, v.Trigger = true, "negative_feedback"
	}
	if v.OverBudget || v.Counterexamples > 0 {
		return v
	}
	old := last.Snapshot
	if s.Evidence != "" && old.Evidence != s.Evidence {
		switch {
		case s.Known > old.Known || s.Mature > old.Mature:
			v.Prompt, v.Trigger = true, "new_observations"
		case s.Findings != old.Findings && (s.Known > 0 || s.Mature > 0):
			v.Prompt, v.Trigger = true, "changed_findings"
		}
	}
	if s.Cue != old.Cue {
		v.Prompt, v.Trigger = true, "changed_instruction"
	}
	// Revisiting an older, already dismissed snapshot is not new evidence.
	if v.Trigger == "changed_instruction" || v.Trigger == "new_observations" || v.Trigger == "changed_findings" {
		for k := i - 1; k >= 0; k-- {
			prior := j.Events[k]
			if prior.Action == "undo" {
				break
			}
			if (prior.Action == "reject" || prior.Action == "keep") && prior.Snapshot.Cue == s.Cue && prior.Snapshot.Findings == s.Findings {
				v.Prompt, v.Trigger = false, "unchanged"
				break
			}
		}
	}
	return v
}

var learnReasons = []string{"wrong-evidence", "already-covered", "too-broad", "too-narrow", "disagree", "cost", "timing", "test", "local-fit", "withdraw", "outcome"}

// Apply the same transition rules to new events and on-disk replay.
func (j *learnJournal) push(e learnEvent) bool {
	v := j.view(e.Snapshot, e.At)
	if v == nil || e.Previous != j.Head || e.At.IsZero() || len(j.Events) >= 1024 || len(j.Events) > 0 && e.At.Before(j.Events[len(j.Events)-1].At) {
		return false
	}
	// A cited event must be feedback in this track's most recent trial.
	// Sequence numbers are stable even when several events share a timestamp.
	if e.Because != 0 {
		i := e.Because - 1
		if e.Action == "feedback" || v.State != "try" || e.Because < 1 || i >= len(j.Events) || i <= j.current() || j.Events[i].Action != "feedback" {
			return false
		}
	}
	if e.Adjustment != "" && (e.Action != "modify" || !slices.Contains([]string{"narrow-scope", "add-exception", "change-order", "lower-cost"}, e.Adjustment)) {
		return false
	}
	// Reserve the last slot for withdrawal even after a very long history.
	if len(j.Events) == 1023 && e.Action != "undo" {
		return false
	}
	if e.Action == "feedback" {
		if v.State != "try" || v.Until == nil || !e.At.Before(*v.Until) || e.Snapshot.Version != j.Events[j.current()].Snapshot.Version || e.Minutes == nil || e.Days != 0 || len(e.Case) != 64 || !slices.Contains([]string{"helpful", "neutral", "harm", "counterexample", "unknown"}, e.Reason) {
			return false
		}
		for _, old := range j.Events {
			if old.Case == e.Case {
				return false
			}
		}
	} else {
		if !slices.Contains(learnReasons, e.Reason) || e.Minutes != nil || e.Case != "" {
			return false
		}
		if e.Action == "defer" || e.Action == "try" {
			if e.Days < 1 || e.Days > 365 {
				return false
			}
		} else if e.Days != 0 {
			return false
		}
		switch e.Action {
		case "undo":
			if v.State == "open" || v.State == "undo" {
				return false
			}
		case "try":
			if !v.Prompt || e.Snapshot.Assessment != "experiment" && e.Snapshot.Assessment != "adapt_candidate" || v.State == "try" {
				return false
			}
		case "adopt":
			if !v.Prompt || e.Snapshot.Assessment != "adopt_candidate" || v.Counterexamples > 0 || v.OverBudget {
				return false
			}
		case "reject", "keep", "modify", "defer":
		default:
			return false
		}
		if e.Action == v.State && !v.Prompt {
			return false
		}
	}
	j.Events = append(j.Events, e)
	j.Head = learnHash(e)
	return true
}

func learnHash(v any) string {
	b, _ := json.Marshal(v)
	return methodHash(b)
}

func snapshotFor(r *learnReport) learnSnapshot {
	f := r.Review
	s := learnSnapshot{Practice: f.Plan.Practice, Plan: f.Plan.Digest, Source: r.Comparison.Sources[r.SourceIndex-1].SHA, Evidence: r.EvidenceSHA, Assessment: f.Decision, Known: f.Baseline.Known, Mature: f.BaselineMature + f.TrialMature, Budget: f.Budget}
	if f.Trial != nil {
		s.Known += f.Trial.Known
	}
	s.Cue = r.cueDigest
	// Summarize measured findings independently of sheet formatting, row
	// order, declared preferences and the assessor's interpretation.
	var trialKnown, trialMatched int
	if f.Trial != nil {
		trialKnown, trialMatched = f.Trial.Known, f.Trial.Matched
	}
	s.Findings = learnHash([]any{f.Baseline.Known, f.Baseline.Matched, trialKnown, trialMatched, f.BaselineMature, f.TrialMature, f.ObservedDelta})
	s.Version = learnHash([]any{"learn-v1", s, r.profileDigest, f, r.Comparison})
	return s
}
