package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/paths"
)

func trackedArgs() []string {
	return []string{"learn", "--json", learnGuide, "--line", "5", "--revision", "demo-1", "--profile", "../../docs/examples/learn-trial-profile.json", "--evidence", "../../docs/examples/learn-trial-receipts.json", "--track", "private-clarification"}
}

func trackingRun(t *testing.T, args ...string) learnReport {
	t.Helper()
	out, diag, err := runCLI(t, args...)
	var r learnReport
	if err != nil || diag != "" || json.Unmarshal([]byte(out), &r) != nil || r.Tracking == nil || !learnDigest.MatchString(r.Tracking.Expect) {
		t.Fatal("tracking failed")
	}
	for _, raw := range []string{"private-clarification", "private-task", "observability-guide.md", "If the requirement"} {
		if strings.Contains(out, raw) {
			t.Fatal("private input echoed")
		}
	}
	return r
}

func trackingRefuse(t *testing.T, args ...string) {
	t.Helper()
	out, diag, err := runCLI(t, args...)
	if err == nil || exitStatus(io.Discard, err) != 2 || strings.TrimSpace(out) != `{"status":"invalid"}` || strings.Contains(diag, "private-") {
		t.Fatal("invalid tracking request did not fail closed")
	}
}

func TestTrackingPublic(t *testing.T) {
	docs := pinnedDocuments(t)
	t.Setenv("ASSAY_HOME", t.TempDir())
	args := []string{"learn", "--json", "--track", "public-replay"}
	for _, d := range docs {
		args = append(args, filepath.Join(os.Getenv("ASSAY_METHOD_CORPUS"), d.pack, d.skill, "SKILL.md"), "--community", d.pack)
	}
	args = append(args, "--focus", "34", "--line", "10", "--revision", "22f0b463e7a5", "--profile", "../../docs/experiments/2026-12-15-applicability-preflight.json", "--evidence", "../../docs/experiments/2026-12-14-test-first.json")
	p := trackingRun(t, args...)
	if p.Review == nil || p.Review.Decision != "insufficient_evidence" || p.Review.Baseline.Unknown != 4 {
		t.Fatal("unexpected historical assessment")
	}
	trackingRefuse(t, append(args, "--decision", "try", "--days", "7", "--reason", "test", "--expect", p.Tracking.Expect)...)
	trackingRun(t, append(args, "--decision", "defer", "--days", "7", "--reason", "timing", "--expect", p.Tracking.Expect)...)
	q := trackingRun(t, args...)
	if q.Tracking.Prompt || q.Review != nil || q.Tracking.Count != 1 {
		t.Fatal("historical deferral did not hold")
	}
	t.Logf("documents=%d known=%d unknown=%d deferred_reviews=0", len(docs), p.Review.Baseline.Known, p.Review.Baseline.Unknown)
}

func TestTrackingCorrectedEvidence(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	args := trackedArgs()
	p := trackingRun(t, args...)
	trackingRun(t, append(args, "--decision", "reject", "--reason", "wrong-evidence", "--expect", p.Tracking.Expect)...)
	profile := string(readObservation(args[8], methodLimit))
	data := string(readObservation(args[10], methodLimit))
	check := func(body string) learnReport {
		t.Helper()
		updated := trackedArgs()
		updated[8] = loopInput(t, strings.Replace(profile, p.EvidenceSHA, methodHash([]byte(body)), 1))
		updated[10] = loopInput(t, body)
		return trackingRun(t, updated...)
	}
	if r := check("\n" + data); r.Tracking.Prompt || r.Review != nil || r.Tracking.Version == p.Tracking.Version {
		t.Fatal("format-only change should renew the version and stay muted")
	}
	r := check(strings.Replace(data, `"position": 8`, `"position": 1`, 1))
	if !r.Tracking.Prompt || r.Tracking.Trigger != "changed_findings" || r.Review == nil || r.Review.Baseline.Known != p.Review.Baseline.Known || r.Review.Baseline.Matched == p.Review.Baseline.Matched {
		t.Fatal("corrected order did not reopen review at fixed sample size")
	}
}

func TestTrackingPreviouslyDismissed(t *testing.T) {
	j := learnJournal{ID: "test", Head: "test"}
	at := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	s := learnSnapshot{Practice: "clarify", Cue: "first", Version: "v1", Findings: "same"}
	for _, action := range []string{"reject", "modify", "keep"} {
		if !j.push(learnEvent{Action: action, At: at, Previous: j.Head, Snapshot: s, Reason: "local-fit"}) {
			t.Fatal("decision refused")
		}
		s.Cue, s.Version = action, action
	}
	s.Cue = "first"
	if j.view(s, at).Prompt {
		t.Fatal("returning to a rejected version caused a new recommendation")
	}
}

func TestTrackingTriggers(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	j := learnJournal{ID: "test", Head: "test"}
	s := learnSnapshot{Practice: "clarify", Cue: "same", Evidence: "old", Known: 2, Version: "first"}
	if !j.push(learnEvent{At: now, Action: "defer", Reason: "timing", Days: 7, Snapshot: s, Previous: j.Head}) {
		t.Fatal("deferral refused")
	}
	if j.view(s, now.Add(167*time.Hour)).Prompt || j.view(s, now.Add(168*time.Hour)).Trigger != "review_due" {
		t.Fatal("expiry boundary")
	}
	s.Version, s.Evidence = "new", "format-only"
	if j.view(s, now).Prompt {
		t.Fatal("formatting caused a prompt")
	}
	s.Known++
	if j.view(s, now).Trigger != "new_observations" {
		t.Fatal("missed new evidence")
	}
	s.Cue = "changed"
	if j.view(s, now).Trigger != "changed_instruction" {
		t.Fatal("missed updated recommendation")
	}
	s.Practice = "test_first"
	if j.view(s, now) != nil {
		t.Fatal("practice crossed tracks")
	}
}

func TestTrackingLife(t *testing.T) {
	home := filepath.Join(t.TempDir(), "unused")
	t.Setenv("ASSAY_HOME", home)
	args := trackedArgs()
	v := trackingRun(t, args...)
	if v.Review == nil || v.Review.Decision != "experiment" || !v.Tracking.Prompt || v.Tracking.Recorded {
		t.Fatal("bad preview")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("preview wrote files")
	}
	start := append(args, "--expect", v.Tracking.Expect, "--decision", "try", "--reason", "test", "--days", "7")
	a := trackingRun(t, start...)
	if !a.Tracking.Recorded || a.Tracking.Prompt || a.Review != nil || a.Tracking.State != "try" {
		t.Fatal("trial not muted")
	}
	trackingRefuse(t, start...)
	feedback := []string{"--feedback", "helpful", "--minutes", "2", "--case", "private-task", "--expect", a.Tracking.Expect}
	b := trackingRun(t, append(args, feedback...)...)
	if b.Tracking.Feedback != 1 || b.Tracking.Minutes != 2 || b.Tracking.Prompt {
		t.Fatal("feedback totals")
	}
	feedback[7] = b.Tracking.Expect
	trackingRefuse(t, append(args, feedback...)...)
	feedback[1], feedback[3], feedback[5] = "counterexample", "6", "private-task-two"
	c := trackingRun(t, append(args, feedback...)...)
	if c.Review != nil || !c.Tracking.OverBudget || !c.Tracking.Prompt || c.Tracking.Counterexamples != 1 || c.Tracking.Minutes != 8 || c.Tracking.Trigger != "negative_feedback" {
		t.Fatal("missed contrary evidence")
	}
	history := []string{"learn", "--json", "--history", "--track", "private-clarification"}
	h := trackingRun(t, history...)
	if len(h.Tracking.History) != 3 || h.Tracking.Expect != c.Tracking.Expect || h.Review != nil || h.Demo {
		t.Fatal("history replay failed")
	}
	u := trackingRun(t, append(history, "--decision", "undo", "--reason", "withdraw", "--expect", h.Tracking.Expect)...)
	if u.Tracking.Count != 4 || u.Tracking.State != "undo" || !u.Tracking.Prompt || len(u.Tracking.History) != 4 {
		t.Fatal("withdrawal erased history")
	}
	feedback[7] = u.Tracking.Expect
	trackingRefuse(t, append(args, feedback...)...)
	file := filepath.Join(home, "state", "learn", v.Tracking.ID+".json")
	data, err := os.ReadFile(file)
	if err != nil || strings.Contains(string(data), "private-") || strings.Contains(string(data), "clarifying_question") {
		t.Fatal("invalid local storage")
	}
	if st, err := os.Stat(file); err != nil || runtime.GOOS != "windows" && st.Mode().Perm() != 0600 {
		t.Fatal("unexpected mode")
	}
	if paths.WriteSecretFile(file, []byte(strings.Replace(string(data), `"helpful"`, `"neutral"`, 1))) != nil {
		t.Fatal("fixture mutation failed")
	}
	trackingRefuse(t, history...)
}
