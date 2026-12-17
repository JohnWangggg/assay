package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/johnwangggg/assay/internal/paths"
)

const learnFileLimit = 2 << 20

var learnDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)

func loadLearnJournal(path, id string) *learnJournal {
	j := &learnJournal{ID: id, Head: id}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return j
	}
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	var saved learnJournal
	if strict.Unmarshal(readObservation(path, learnFileLimit), &saved, strict.RejectUnknownMembers(true)) != nil || saved.ID != id || len(saved.Events) == 0 {
		return nil
	}
	for _, e := range saved.Events {
		s := e.Snapshot
		for _, digest := range []string{s.Version, s.Source, s.Plan, s.Cue, s.Findings} {
			if !learnDigest.MatchString(digest) {
				return nil
			}
		}
		if s.Evidence != "" && !learnDigest.MatchString(s.Evidence) || e.Case != "" && !learnDigest.MatchString(e.Case) || !j.push(e) {
			return nil
		}
	}
	if j.Head != saved.Head {
		return nil
	}
	return j
}

func learnStateSafe(home string) bool {
	for _, dir := range []string{home, filepath.Join(home, "state"), filepath.Join(home, "state", "learn")} {
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.IsDir() {
			return false
		}
	}
	return true
}

func learnTrackID(track string) string {
	// Numbered selection from a validated journal. Aliases cannot contain a colon.
	if len(track) == 65 && track[0] == ':' && learnDigest.MatchString(track[1:]) {
		return track[1:]
	}
	return learnHash([]string{"learn-history-v1", track})
}

func (o learnChanges) record(home string, r *learnReport, now time.Time) *learnTracking {
	return o.recordReview(home, r, now, false)
}

// A guided feedback confirmation explicitly selects the stored trial version.
// It still requires a fresh head, the original case checks and an open trial.
func (o learnChanges) recordReview(home string, r *learnReport, now time.Time, guidedFeedback bool) *learnTracking {
	if !learnStateSafe(home) {
		return nil
	}
	id := learnTrackID(o.track)
	file := filepath.Join(home, "state", "learn", id+".json")
	write := o.decision != "" || o.feedback != ""
	j := loadLearnJournal(file, id)
	if j == nil {
		return nil
	}
	var s learnSnapshot
	if r.Review != nil {
		s = snapshotFor(r)
	} else {
		if j.current() < 0 || !o.history || write && o.decision != "undo" && !(guidedFeedback && o.feedback != "" && o.decision == "") {
			return nil
		}
		s = j.Events[j.current()].Snapshot
	}
	v := j.view(s, now)
	if v == nil {
		return nil
	}
	if write {
		if v.Expect != o.expect {
			return nil
		}
		e := learnEvent{At: now, Action: o.decision, Reason: o.reason, Days: o.days, Snapshot: s, Previous: j.Head}
		e.Because, e.Adjustment = o.because, o.adjustment
		if o.feedback != "" {
			e.Action, e.Reason, e.Minutes = "feedback", o.feedback, &o.minutes
			e.Case = learnHash([]string{id, o.task})
		}
		if !j.push(e) {
			return nil
		}
		// Validate before creating any directories. Re-read the head under
		// the shared writer lock so two confirmations cannot both succeed.
		lock, err := paths.Acquire(home, 0)
		if err != nil {
			return nil
		}
		defer lock.Release()
		if !learnStateSafe(home) {
			return nil
		}
		current := loadLearnJournal(file, id)
		if current == nil || current.Head != e.Previous {
			return nil
		}
		data, err := json.Marshal(j)
		if err != nil || len(data) > learnFileLimit || paths.WriteSecretFile(file, data) != nil {
			return nil
		}
		v = j.view(s, now)
		v.Recorded = true
	}
	if o.history {
		v.History = j.Events
	}
	return v
}
