package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/paths"
)

func TestTrackingVersionAndLock(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	args := trackedArgs()
	v := trackingRun(t, args...).Tracking
	decision := []string{"--decision", "reject", "--reason", "cost", "--expect", v.Expect}
	lock, err := paths.Acquire(home, 0)
	if err != nil {
		t.Fatal(err)
	}
	trackingRefuse(t, append(args, decision...)...)
	if err := lock.Release(); err != nil {
		t.Fatal(err)
	}
	changed := append([]string{}, args...)
	profile := string(readObservation(args[8], methodLimit))
	changed[8] = loopInput(t, strings.Replace(profile, `"expected_extra_minutes": 2`, `"expected_extra_minutes": 3`, 1))
	trackingRefuse(t, append(changed, decision...)...)
	r := trackingRun(t, append(args, decision...)...)
	if r.Tracking.Prompt || r.Review != nil {
		t.Fatal("rejection still promoted")
	}
	if s := trackingRun(t, changed...).Tracking; s.Prompt || s.Version == v.Version {
		t.Fatal("cost change confused with a new observation")
	}
	other := append([]string{}, args...)
	other[len(other)-1] = "other-project"
	if z := trackingRun(t, other...).Tracking; !z.Prompt || z.ID == v.ID {
		t.Fatal("scope leak")
	}
	trackingRefuse(t, append(args, decision...)...)
}

func TestTrackingTrialLimits(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	j := learnJournal{ID: "track", Head: "track"}
	s := learnSnapshot{Practice: "test_first", Version: "v1", Assessment: "experiment", Budget: new(uint32(5))}
	if !j.push(learnEvent{At: now, Snapshot: s, Action: "try", Reason: "test", Days: 1, Previous: j.Head}) {
		t.Fatal("cannot record trial")
	}
	e := learnEvent{At: now.Add(time.Hour), Snapshot: s, Action: "feedback", Case: methodHash([]byte("one")), Minutes: new(uint32(6)), Reason: "neutral", Previous: j.Head}
	e.Snapshot.Version = "v2"
	if j.push(e) {
		t.Fatal("feedback drift")
	}
	e.Snapshot = s
	e.At = now.Add(24 * time.Hour)
	if j.push(e) {
		t.Fatal("late feedback accepted")
	}
	e.At = now.Add(time.Hour)
	if !j.push(e) || j.view(s, e.At).Trigger != "cost_exceeded" {
		t.Fatal("trial budget missed")
	}
}

func TestTrackingGuard(t *testing.T) {
	home := filepath.Join(t.TempDir(), "unused")
	t.Setenv("ASSAY_HOME", home)
	args := trackedArgs()
	first := trackingRun(t, args...).Tracking
	for _, bad := range [][]string{
		{"learn", "--json", "--track", "no-demo"},
		{"learn", "--json", "--history"},
		{"learn", "--json", learnGuide, "--track", "no-profile"},
		{"learn", "--json", "--decision", "reject", "--reason", "cost"},
		append(args, "--decision", "try", "--reason", "test", "--days", "3"),
		append(args, "--track", "../elsewhere"),
		append(args, "--feedback", "helpful", "--expect", first.Expect),
		append(args, "--unknown"),
	} {
		trackingRefuse(t, bad...)
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("unrequested state created")
	}
	for _, extra := range [][]string{
		{"--decision", "undo", "--reason", "withdraw"},
		{"--decision", "adopt", "--reason", "outcome"},
		{"--decision", "reject", "--reason", "free-text"},
		{"--decision", "try", "--days", "0", "--reason", "test"},
		{"--decision", "defer", "--days", "366", "--reason", "timing"},
		{"--feedback", "neutral", "--minutes", "0", "--case", "one"},
	} {
		trackingRefuse(t, append(append(args, "--expect", first.Expect), extra...)...)
	}
	if trackingRun(t, args...).Tracking.Count != 0 {
		t.Fatal("invalid requests changed history")
	}
}
