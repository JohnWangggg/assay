package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func verifyRun(t *testing.T, args ...string) practiceResult {
	t.Helper()
	out, diag, err := runCLI(t, args...)
	var v practiceResult
	if err != nil || diag != "" || json.Unmarshal([]byte(out), &v) != nil || v.Status != "verification" {
		t.Fatal("verification failed")
	}
	for _, raw := range []string{"private-", "observability-guide.md", "TestParse", "\"expect\"", "/demo"} {
		if strings.Contains(out, raw) {
			t.Fatal("input echoed")
		}
	}
	return v
}

func TestLearnVerifyBinding(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	args := trackedArgs()
	p := trackingRun(t, args...).Tracking
	v := trackingRun(t, append(args, "--decision", "modify", "--reason", "cost", "--adjustment", "change-order", "--history", "--expect", p.Expect)...).Tracking
	start := v.History[0].At
	task := practiceTask{ID: "private-item", Eligibility: "eligible", At: start.Add(time.Nanosecond), Shown: "yes", Entries: []manualReceipt{{"implementation", 2}}, Context: &fitQuestion{Material: "yes", Answer: "local_source", Permission: "not_needed"}, CheckedAt: new(1), Complete: true}
	sheet := practiceSheet{Version: "v1", Track: v.ID, Review: v.Version, Start: start, Event: 1, AsOf: time.Now().UTC(), Tasks: []practiceTask{task}}
	command := func(s practiceSheet) []string {
		b, _ := json.Marshal(s)
		return append(trackedArgs(), "--verify", "--observations", loopInput(t, string(b)))
	}
	path := filepath.Join(home, "state", "learn", v.ID+".json")
	before := readObservation(path, learnFileLimit)
	result := verifyRun(t, command(sheet)...)
	if result.Demo || result.AdjustmentMatched != 1 || result.Later.Unknown != 1 || result.Benefit != "insufficient_evidence" {
		t.Fatal("adjustment confused with original order")
	}
	verifyBadSheet(t, sheet, command)
	if len(before) == 0 || !bytes.Equal(before, readObservation(path, learnFileLimit)) {
		t.Fatal("journal changed")
	}
}

func verifyBadSheet(t *testing.T, s practiceSheet, cmd func(practiceSheet) []string) {
	t.Helper()
	for _, field := range []string{"version", "event", "track", "start", "future", "repeat", "baseline", "unknown-key", "write"} {
		q := s
		q.Tasks = append([]practiceTask{}, s.Tasks...)
		switch field {
		case "version":
			q.Review = learnHash("other")
		case "event":
			q.Event++
		case "track":
			q.Track = learnHash("other")
		case "start":
			q.Start = q.Start.Add(-time.Hour)
		case "future":
			q.AsOf = q.AsOf.Add(time.Hour)
		case "repeat":
			q.Tasks = append(q.Tasks, q.Tasks[0])
		case "baseline":
			q.Tasks[0].ID = "1"
		case "unknown-key":
			b, _ := json.Marshal(s)
			trackingRefuse(t, append(trackedArgs(), "--verify", "--observations", loopInput(t, `{"unsafe":1,`+string(b[1:])))...)
			continue
		case "write":
			p := trackingRun(t, trackedArgs()...).Tracking
			trackingRefuse(t, append(cmd(q), "--decision", "keep", "--reason", "cost", "--expect", p.Expect)...)
			continue
		}
		trackingRefuse(t, cmd(q)...)
	}
}

func TestLearnVerifyWindow(t *testing.T) {
	start := sourceTime(sourceRequestTime)
	end := start.Add(time.Hour)
	v := practiceResult{Start: start, End: &end, AsOf: end.Add(time.Hour), Practice: "clarify"}
	f := fitReport{Plan: practicePlan{Practice: "clarify", Digest: learnHash("x"), evidenceRoute: practiceRoutes["clarify"]}}
	for i, at := range []time.Time{{}, start.Add(-time.Hour), start, start.Add(time.Minute), end, end.Add(time.Hour)} {
		task := practiceTask{Eligibility: "eligible", At: at, Minutes: new(uint32(3)), Entries: []manualReceipt{{"implementation", 1}, {"clarifying_question", 2}, {"user_answer", 3}}}
		if !v.checkTask(task, &practiceRow{}, &f, nil) {
			t.Fatal(i)
		}
	}
	if v.Undated != 1 || v.Outside != 4 || v.Later.Known != 1 || v.Later.Matched != 0 || v.Later.Eligible != 1 || v.Minutes != 3 {
		t.Fatal("window leaked")
	}
}

func TestLearnVerifyDemo(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	v := verifyRun(t, "learn", "--verify", "--json")
	if !v.Demo || v.Later.Eligible != 3 || v.Later.Matched != 2 || v.Later.Unknown != 1 || v.AdjustmentMatched != 1 || v.AdjustmentMissed != 1 || v.Behavior != "insufficient_evidence" || v.Reduction != nil || v.Timed != 2 || v.Minutes != 8 || v.Over != 1 {
		t.Fatal("demo score")
	}
	for _, lang := range []string{"zh", "en"} {
		out, diag, err := runCLI(t, "learn", "--verify", "--lang", lang, "--details")
		if err != nil || diag != "" || !strings.Contains(out, "#3") || !strings.Contains(out, learnLanguage(lang == "zh").label("insufficient_evidence")) || strings.Contains(out, "%!") {
			t.Fatal("broken text")
		}
	}
	for _, extra := range [][]string{{"--timeline"}, {"--history"}, {"--project", "/demo"}, {"--log", "-"}, {"--track", "private-track"}, {"--observations", "-"}, {"--decision", "try"}, {"--verify=false"}} {
		trackingRefuse(t, append([]string{"learn", "--json", "--verify"}, extra...)...)
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("created state")
	}
}
