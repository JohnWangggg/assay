package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/paths"
)

func returnRun(t *testing.T, guide, path, project string, extra ...string) string {
	t.Helper()
	seq := []string{"p", "1", guide, "guide", "", "1", path, project, "READ"}
	return runGuided(t, append(seq, extra...)...)
}

func TestLearnReturnQuiet(t *testing.T) {
	home := filepath.Join(t.TempDir(), "empty")
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	log := loopInput(t, body)
	out := returnRun(t, learnGuide, log, project, "n", "", "q")
	if !strings.Contains(out, "First comparison") {
		t.Error("missing change preview")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("implicit save")
	}
	first := returnRun(t, learnGuide, log, project, "n", "SAVE", "q")
	again := returnRun(t, learnGuide, log, project, "q")
	if strings.Count(first, "Recurring difference for review") != 1 || strings.Count(again, "Recurring difference for review") != 0 || !strings.Contains(again, "No material changes") || strings.Contains(again, "[t] Assess") {
		t.Fatal("same findings prompted twice")
	}
	if !strings.Contains(returnRun(t, learnGuide, log, project, "i", "q"), "2/3 tasks differed") {
		t.Fatal("full report unavailable")
	}
}

func TestLearnReturnJournal(t *testing.T) {
	for _, tc := range []struct {
		action []string
		want   string
	}{{[]string{"4", "6", "SAVE"}, "Prior decision retained · Reject · Cost"}, {[]string{"1", "8", "7", "SAVE"}, "Benefit remains unproven"}} {
		home := t.TempDir()
		t.Setenv("ASSAY_HOME", home)
		project, body := discoveryInput(t)
		path := loopInput(t, body)
		seq := []string{"3", "private-study", learnGuide, "demo-1", "17", "1", "1", "1", "2", "5", "2", "10", "7", "2", "2025-12-01", "2025-12-15", "eligible no yes yes", "eligible no no no", ""}
		runGuided(t, append(append(seq, tc.action...), "q")...)
		run := func(extra ...string) string { return returnRun(t, learnGuide, path, project, extra...) }
		if !strings.Contains(run("n", "LINK", "private-study", "SAVE", "q"), "Summary saved") {
			t.Fatal("link failed")
		}
		quiet := run("q")
		if !strings.Contains(quiet, tc.want) || strings.Contains(quiet, "[t] Assess") {
			t.Fatal("prior choice missing", quiet)
		}
		if tc.action[0] == "1" {
			runGuided(t, "3", "private-study", learnGuide, "demo-1", "17", "1", "1", "1", "2", "5", "2", "10", "7", "2", "2025-12-01", "2025-12-15", "eligible no yes yes", "eligible no no no", "", "", "5", "1", "0", "v", "SAVE", "q")
			if s := run("q"); !strings.Contains(s, "Latest check") || !strings.Contains(s, "Eligible 0") {
				t.Error("saved outcome was not explained")
			}
			for i, id := range []string{"private-one", "private-two"} {
				runGuided(t, "4", "private-study", "4", id, "7", "SAVE", "q")
				out := run("q")
				if !strings.Contains(out, "New counterexamples") || !strings.Contains(out, "Budget exceeded") || strings.Contains(out, "No material changes") {
					t.Errorf("feedback %d lost: %s", i, out)
				}
				run("n", "SAVE", "q")
				if s := run("q"); strings.Contains(s, "New counterexamples") || !strings.Contains(s, "No material changes") {
					t.Fatal("duplicate negative")
				}
			}
			if radarRun(t).Pending != 1 {
				t.Fatal("checkpoint acknowledged radar")
			}
		}
	}
}

func TestLearnReturnSource(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	src := "Record a failing test before editing the source file.\n"
	file := loopInput(t, src)
	returnRun(t, file, path, project, "n", "SAVE", "q")
	for _, tc := range []struct{ text, want string }{{"\n" + src, "recognized advice unchanged"}, {"## Only for migrations\n" + src, "conditional 0 → 1"}, {"# Test policy\n" + src, "Advice or context changed"}, {"# Nothing here", "Support 1 → 0"}} {
		if err := paths.WriteSecretFile(file, []byte(tc.text)); err != nil {
			t.Fatal(err)
		}
		out := returnRun(t, file, path, project, "q")
		if !strings.Contains(out, tc.want) || strings.Contains(out, "[t] Assess") {
			t.Error(tc.want, out)
		}
	}
	if s := returnRun(t, learnGuide, path, project, "q"); !strings.Contains(s, "Recurring difference") {
		t.Error("wrong guide suppressed")
	}
}

func TestLearnReturnUnknown(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	returnRun(t, learnGuide, path, project, "n", "SAVE", "q")
	files, _ := filepath.Glob(filepath.Join(home, "state", "learn", "*.checkpoint.json"))
	if len(files) != 1 {
		t.Fatal("checkpoint missing")
	}
	if err := paths.WriteSecretFile(files[0], []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if s := returnRun(t, learnGuide, path, project, "q"); !strings.Contains(s, "Findings remain visible") || !strings.Contains(s, "Recurring difference") {
		t.Fatal("corrupt checkpoint hid findings")
	}
	if s := runGuided(t, "h", "d", "n", "SAVE", "q"); strings.Contains(s, "Summary saved") {
		t.Fatal("demo wrote state")
	}
}

func TestLearnReturnSessionAndEvidence(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	run := func(extra ...string) string { return returnRun(t, learnGuide, path, project, extra...) }
	run("n", "SAVE", "q")
	replace := func(text string) {
		if err := paths.WriteSecretFile(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	replace(strings.ReplaceAll(body, `"sessionId":"demo"`, `"sessionId":"other"`))
	if s := run("q"); !strings.Contains(s, "Recurring difference") || strings.Contains(s, "No material changes") {
		t.Error("cross-session suppression")
	}
	replace(body)
	files, _ := filepath.Glob(filepath.Join(home, "state", "learn", "*.checkpoint.json"))
	if len(files) != 1 {
		t.Fatal("checkpoint count")
	}
	data, _, ok := readCheckpoint(home, strings.TrimSuffix(filepath.Base(files[0]), ".checkpoint.json"))
	if !ok || strings.Contains(string(data), project) || strings.Contains(string(data), "parse") || strings.Contains(string(data), "observability-guide") {
		t.Error("private input persisted")
	}
	lines := strings.Split(strings.TrimSpace(body), "\n")
	replace(strings.Join(lines[:6], "\n"))
	run("n", "SAVE", "q")
	replace(body)
	if s := run("q"); !strings.Contains(s, "New question") || !strings.Contains(s, "differences 1 → 2") {
		t.Error("new review candidate not surfaced")
	}
}

func TestLearnReturnReplacement(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	returnRun(t, learnGuide, path, project, "n", "SAVE", "q")
	if err := paths.WriteSecretFile(path, []byte(strings.Replace(body, "Fix the parse bug", "Fix the decode bug", 1))); err != nil {
		t.Fatal(err)
	}
	out := returnRun(t, learnGuide, path, project, "q")
	if strings.Contains(out, "No material changes") || !strings.Contains(out, "evidence") {
		t.Error("same counters masked a replaced repair")
	}
}

func TestLearnReturnMissingAdvice(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	project := t.TempDir()
	log := loopInput(t, almaInput(t, receiptFixture(), project))
	guide := loopInput(t, "Run a successful check before announcing completion.")
	run := func(extra ...string) string {
		return runGuided(t, append([]string{"h", "1", log, project, "private-X", "READ", "2", guide}, extra...)...)
	}
	run("n", "SAVE", "q")
	if err := paths.WriteSecretFile(guide, []byte("# No longer a recommendation")); err != nil {
		t.Fatal(err)
	}
	if out := run("q"); !strings.Contains(out, "Support 1 → 0") {
		t.Error("removed advice disappeared from home")
	}
}

func TestLearnReturnChangedDecision(t *testing.T) {
	a := returnPoint{Track: "x", Decision: "try", Journal: "a", Feedback: 2, Negative: 1, Overruns: 1, Minutes: 10}
	b := a
	b.Journal = "b"
	b.Feedback = 1
	b.Minutes = 7
	b.Due = true
	out := returnText(a, b, false)
	if !strings.Contains(out, "Review due") || !strings.Contains(out, "New counterexamples") || !strings.Contains(out, "Budget exceeded") || strings.Contains(out, "10 → 7") {
		t.Error("cross-trial counters compared", out)
	}
}

func TestLearnReturnPreviewScope(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	out := runGuided(t, "2", "1", path, project, "n", "SAVE", "q")
	if strings.Contains(out, "Summary saved") {
		t.Error("saved a comparison without usable guide or receipt report")
	}
	out = returnRun(t, learnGuide, path, project, "n", "LINK", "absent", "SAVE", "q")
	if !strings.Contains(out, "mismatch") || strings.Contains(out, "Summary saved") {
		t.Error("unverified track linked")
	}
}

func TestLearnReturnGuideConditions(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	file := loopInput(t, "Record a failing test before editing the source file.")
	returnRun(t, file, path, project, "n", "SAVE", "q")
	if err := paths.WriteSecretFile(file, []byte("## Only for migrations\nRecord a failing test before editing the source file.")); err != nil {
		t.Fatal(err)
	}
	out := returnRun(t, file, path, project, "q")
	if !strings.Contains(out, "#1 L2") || !strings.Contains(out, "Check scope before applying") {
		t.Error("missing change explanation")
	}
}

func TestLearnReturnWindowShift(t *testing.T) {
	a := returnPoint{Excluded: 137, Passed: 10, Blocked: 5}
	b := returnPoint{Excluded: 168, Passed: 2, Blocked: 2, Failed: 1}
	out := returnText(a, b, false)
	if strings.Contains(out, "10 → 2") || strings.Contains(out, "5 → 2") || !strings.Contains(out, "137 → 168") || !strings.Contains(out, "unresolved or failed") {
		t.Fatal("cross-window trend", out)
	}
}

func TestLearnReturnScopeReset(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	returnRun(t, learnGuide, path, project, "n", "SAVE", "q")
	out := returnRun(t, learnGuide, path, project, "n", "RESET", "", "q")
	if !strings.Contains(out, "Confirm reset") || !strings.Contains(returnRun(t, learnGuide, path, project, "q"), "No material changes") {
		t.Fatal("reset needs confirmation")
	}
	returnRun(t, learnGuide, path, project, "n", "RESET", "SAVE", "q")
	if !strings.Contains(returnRun(t, learnGuide, path, project, "q"), "Recurring difference") {
		t.Fatal("cannot leave changes-only view")
	}
}

func TestLearnReturnBinding(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	runGuided(t, append(guidedBaseline(), "", "4", "6", "SAVE", "q")...)
	if out := returnRun(t, learnGuide, path, project, "n", "LINK", "private-track", "SAVE", "q"); !strings.Contains(out, "mismatch") || strings.Contains(out, "Summary saved") {
		t.Error("unrelated practice linked")
	}
	key := learnHash("test-revision")
	if !writeCheckpoint(home, key, "", []byte(`{"version":1}`)) || resetCheckpoint(home, key, learnHash("other")) {
		t.Fatal("stale reset")
	}
}

func TestLearnReturnNoDuplicateInvitation(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	project := t.TempDir()
	path := loopInput(t, almaInput(t, receiptFixture(), project))
	run := func(extra ...string) string {
		return runGuided(t, append([]string{"h", "1", path, project, "private-X", "READ"}, extra...)...)
	}
	first := run("n", "SAVE", "q")
	repeat := run("q")
	if !strings.Contains(first, "Next · Choose 2") || strings.Contains(repeat, "Next · Choose 2") || !strings.Contains(repeat, "No material changes") {
		t.Fatal("same guide invitation repeated")
	}
}

func TestLearnReturnCurrentTrack(t *testing.T) {
	a := returnPoint{Decision: "try", Track: "x", Feedback: 2, Minutes: 12, Overruns: 1, Negative: 1}
	out := returnText(a, a, false)
	if !strings.Contains(out, "2 reports") || !strings.Contains(out, "12 extra minutes") || !strings.Contains(out, "1 negative") || strings.Contains(out, "New counterexamples") {
		t.Fatal("cost context hidden on a quiet return")
	}
}

func TestLearnReturnSameAlert(t *testing.T) {
	p := returnPoint{Failed: 1, Due: true, Decision: "try", Track: "x", Negative: 1, Overruns: 1, Feedback: 2, Minutes: 10}
	out := returnText(p, p, false)
	if !strings.Contains(out, "unresolved or failed") || strings.Contains(out, "New counterexamples") || strings.Contains(out, "Budget exceeded") || strings.Contains(out, "Review due") {
		t.Error("repeated alert", out)
	}
}

func TestLearnReturnPartial(t *testing.T) {
	p := returnPoint{Truncated: true, Failed: 1}
	if s := returnText(p, p, false); strings.Contains(s, "No material changes") || !strings.Contains(s, "capped") || !strings.Contains(s, "unresolved or failed") {
		t.Error("hidden risk", s)
	}
}

func TestLearnReturnReceipt(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	project := t.TempDir()
	run := func(raw string, extra ...string) string {
		return runGuided(t, append([]string{"h", "1", loopInput(t, almaInput(t, raw, project)), project, "private-X", "READ"}, extra...)...)
	}
	run(receiptFixture(), "n", "SAVE", "q")
	if out := run(receiptFixture(), "q"); !strings.Contains(out, "No material changes") || strings.Contains(out, "Checks passed") {
		t.Fatal("receipt repeated")
	}
	bad := strings.Replace(receiptFixture(), `"exitCode":0`, `"exitCode":1`, 1)
	if out := run(bad, "q"); !strings.Contains(out, "Failed 0 → 1") {
		t.Fatal("missed new failure")
	}
}
