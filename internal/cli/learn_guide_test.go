package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func runGuided(t *testing.T, lines ...string) string {
	t.Helper()
	var b, diag bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetIn(strings.NewReader(strings.Join(lines, "\n") + "\n"))
	cmd.SetOut(&b)
	cmd.SetErr(&diag)
	cmd.SetArgs([]string{"learn", "--lang", "en", "--guide"})
	if err := cmd.Execute(); err != nil || diag.Len() != 0 {
		t.Fatal("guide failed", err)
	}
	out := b.String()
	for _, raw := range []string{"private-", "observability-guide.md", "%!", "TestParse", "Fix the parser bug"} {
		if strings.Contains(out, raw) {
			t.Fatal("guide echoed input")
		}
	}
	return out
}

func checkReopenedGuide(t *testing.T, file string, data []byte, v *learnTracking) {
	at := v.History[0].At.Add(time.Nanosecond).Format(time.RFC3339Nano)
	out := runGuided(t, "3", "private-track", learnGuide, "demo-1", "5", "3", "", "5", "1", "1", "later", "eligible", at, "yes", "3", "1 2 3", "q")
	if !strings.Contains(out, "Later · Eligible 1 · Matched 1") || strings.Contains(out, "Not completed") {
		t.Fatal(out)
	}
	out = runGuided(t, append(guidedBaseline(), "SAVE", "q")...)
	after, err := os.ReadFile(file)
	if !strings.Contains(out, "Existing files are preserved") || err != nil || !bytes.Equal(data, after) {
		t.Fatal("overwrote inputs")
	}
	runGuided(t, "4", "private-track", "1", "private-case", "2", "SAVE", "q")
	if trackingRun(t, "learn", "--track", "private-track", "--history", "--json").Tracking.Count != 2 {
		t.Fatal("duplicated case")
	}
}

type guideModel struct{ reply, payload string }

func (m *guideModel) Call(_ context.Context, _, payload, _ string) (json.RawMessage, error) {
	m.payload = payload
	return []byte(m.reply), nil
}
func TestLearnGuideSummary(t *testing.T) {
	v := verifyExample()
	v.Review = "private-review"
	before := learnHash(v)
	m := &guideModel{reply: `{"codes":["unknown_order"]}`}
	if rankGuideFacts(t.Context(), m, true, v) == "" || strings.Contains(m.payload, "private-") || strings.Contains(m.payload, "2026-") {
		t.Fatal("summary boundary")
	}
	for _, s := range []string{`{"codes":["unknown_order","unknown_order"]}`, `{"codes":["counterexamples"]}`, `{"codes":["eligible"],"text":"private-note"}`, `{}`} {
		m.reply = s
		if rankGuideFacts(t.Context(), m, false, v) != "" || learnHash(v) != before {
			t.Fatal("unverified interpretation")
		}
	}
}

func TestLearnGuideReadOnly(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	for _, bad := range [][]string{{"--verify"}, {"--timeline"}, {"--track", "private-track"}, {"--decision", "try"}, {"--details"}, {learnGuide}} {
		trackingRefuse(t, append([]string{"learn", "--guide", "--json"}, bad...)...)
	}
	for _, extra := range [][]string{nil, {"q"}, {"", "1", "8", "7", "no"}, {"", "1", "8", "7"}} {
		runGuided(t, append(guidedBaseline(), extra...)...)
	}
	out := runGuided(t, "1", learnGuide, "guide", learnTeam, "team", "", "d", "7", "absent", "q")
	if !strings.Contains(out, "Local explanation unavailable") || !strings.Contains(out, "Fictional demo") || !strings.Contains(out, "Sources ·") {
		t.Fatal(out)
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("unconfirmed writes")
	}
	out, _, err := runCLI(t, "learn")
	if err != nil || strings.Contains(out, "[1] Explore") {
		t.Fatal("pipe prompted")
	}
}

func TestLearnGuideTestFirst(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	out := runGuided(t, "3", "private-trial", learnGuide, "demo-1", "17", "1", "1", "1", "2", "5", "2", "20", "7", "2", "2025-12-01", "2025-12-15", "eligible no yes yes", "eligible no no no", "SAVE", "1", "8", "7", "SAVE", "5", "1", "0", "q")
	if !strings.Contains(out, "Active trials 1") || !strings.Contains(out, "Later · Eligible 0") || strings.Contains(out, "Not completed") {
		t.Fatal(out)
	}
}

func TestLearnGuideSources(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	project := t.TempDir()
	examples := "../../docs/examples/"
	for _, tc := range []struct {
		lines []string
		count string
	}{
		{[]string{"2", "1", loopInput(t, observationForProject(t, observeDemo, project)), project}, "Failure first 1"},
		{[]string{"2", "2", loopInput(t, observationForProject(t, sourceOMP, project)), project}, "Failure first 1"},
		{[]string{"2", "3", examples + "loop-after.mem.json", "demo", "SPACE"}, "Unknown 1"},
		{[]string{"2", "4", loopInput(t, observationForProject(t, string(readObservation(examples+"loop-alma.json", methodLimit)), project)), filepath.Join(project, "app"), "example"}, "Candidates 0"},
	} {
		out := runGuided(t, append(tc.lines, "q")...)
		if !strings.Contains(out, tc.count) || !strings.Contains(out, "Screening only") {
			t.Fatal(out)
		}
	}
	out := runGuided(t, "2", "3", examples+"loop-after.mem.json", "different", "SPACE", "q")
	if strings.Contains(out, "Screening only") {
		t.Fatal("cross-space read")
	}
}

func guidedBaseline() []string {
	return []string{"3", "private-track", learnGuide, "demo-1", "5", "1", "1", "1", "2", "5", "2", "10", "7", "2", "2 5 8", "1 3 2"}
}

func TestLearnGuideLife(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	out := runGuided(t, append(guidedBaseline(), "SAVE", "1", "8", "7", "SAVE", "4", "private-track", "4", "private-case", "6", "SAVE", "6", "private-track", "q")...)
	for _, want := range []string{"Inputs saved", "Active trials 1", "Negative reports 1", "Practice timeline", "Over budget 1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s in %s", want, out)
		}
	}
	v := trackingRun(t, "learn", "--track", "private-track", "--history", "--json").Tracking
	if v.Count != 2 || v.Counterexamples != 1 || v.Minutes != 6 || !v.OverBudget {
		t.Fatal("trial feedback not retained")
	}
	files, _ := filepath.Glob(filepath.Join(home, "state", "learn", "*.inputs.json"))
	if len(files) != 1 {
		t.Fatal("inputs not found")
	}
	data, err := os.ReadFile(files[0])
	if err != nil || bytes.Contains(data, []byte("private-")) || bytes.Contains(data, []byte(learnGuide)) {
		t.Fatal("inputs leaked")
	}
	checkReopenedGuide(t, files[0], data, v)
}
