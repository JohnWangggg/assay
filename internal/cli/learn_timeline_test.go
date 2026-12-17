package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestTimelineAttribution(t *testing.T) {
	t.Setenv("ASSAY_HOME", t.TempDir())
	args := trackedArgs()
	v := trackingRun(t, args...).Tracking
	submit := func(ok bool, more ...string) {
		t.Helper()
		cmd := append(append(args, "--expect", v.Expect), more...)
		if !ok {
			trackingRefuse(t, cmd...)
			return
		}
		v = trackingRun(t, cmd...).Tracking
	}
	trial := func() { submit(true, "--decision", "try", "--reason", "test", "--days", "4") }
	trial()
	submit(true, "--feedback", "counterexample", "--case", "first", "--minutes", "6")
	for _, k := range []string{"0", "-1", "1", "3"} {
		submit(false, "--decision", "modify", "--reason", "cost", "--because", k)
	}
	submit(false, "--decision", "keep", "--reason", "cost", "--adjustment", "lower-cost")
	submit(false, "--decision", "modify", "--reason", "cost", "--adjustment", "private-invalid")
	submit(true, "--decision", "modify", "--reason", "cost", "--because", "2", "--adjustment", "lower-cost")
	submit(true, "--decision", "undo", "--reason", "withdraw")
	trial()
	submit(true, "--feedback", "unknown", "--case", "second", "--minutes", "0")
	submit(false, "--decision", "keep", "--reason", "outcome", "--because", "2")
	submit(true, "--decision", "keep", "--reason", "outcome")
	checkTimelineTrials(t, timelineRead(t, "--track", "private-clarification").Timeline)
}

func checkTimelineTrials(t *testing.T, x learnTimeline) {
	t.Helper()
	s := x.Stages
	if len(s) != 5 || x.State != "keep" || x.Versions != 1 || s[1].Because != 2 || s[1].Adjustment != "lower-cost" || s[2].Action != "undo" || s[4].Because != 0 {
		t.Fatal("incorrect attribution")
	}
	if x.Totals.Minutes != 6 || x.Totals.OverBudget != 1 || x.Totals.Count != 2 || s[0].Totals.Outcomes["counterexample"] != 1 || s[3].Totals.Outcomes["unknown"] != 1 || s[3].Totals.Minutes != 0 || s[3].Feedback[0].Number != 6 {
		t.Fatal("mixed trials")
	}
}

func TestTimelineVersionReturn(t *testing.T) {
	events := fictionalTimeline()
	before := events[0].Snapshot
	after := before
	after.Evidence, after.Version = learnHash("reformatted"), learnHash("v2")
	if !slices.Equal(timelineChanges(before, after), []string{"evidence_changed"}) {
		t.Fatal("format change counted as a finding")
	}
	after.Findings = learnHash("corrected result")
	if !slices.Equal(timelineChanges(before, after), []string{"evidence_changed", "findings_changed"}) {
		t.Fatal("missed changed result")
	}
	last := events[len(events)-1]
	j := learnJournal{Events: events, Head: learnHash(last)}
	if !j.push(learnEvent{Action: "keep", Reason: "cost", Previous: j.Head, At: last.At, Snapshot: before}) {
		t.Fatal("return to first review refused")
	}
	v := buildTimeline(j.Events, true).Timeline
	if v.Versions != 2 || v.Stages[2].Revision != 2 || v.Stages[3].Revision != 1 || v.Stages[3].Number != 6 {
		t.Fatal("incorrect stable revision numbers")
	}
}

func TestTimelineDemo(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	x := timelineRead(t)
	v := x.Timeline
	if !x.Demo || v.Practice != "clarify" || v.Versions != 2 || v.State != "defer" || len(v.Stages) != 3 || v.Stages[1].Because != 3 || v.Stages[1].Adjustment != "narrow-scope" || v.Stages[0].Feedback[1].Outcome != "counterexample" || v.Totals.OverBudget != 1 || v.Totals.Minutes != 8 {
		t.Fatal("demo replay")
	}
	if !slices.Equal(v.Stages[2].Changes, []string{"source_changed", "instruction_changed", "plan_changed"}) || !reflect.DeepEqual(x, timelineRead(t, "--lang", "zh")) {
		t.Fatal("unstable comparison")
	}
	for _, lang := range []string{"zh", "en"} {
		want := []string{"fictional demo", "Cited feedback #3", "Narrow the scope", "Read-only"}
		if lang == "zh" {
			want = []string{"虚构示例", "明确引用反馈 #3", "缩小适用范围", "只读"}
		}
		out, diag, err := runCLI(t, "learn", "--timeline", "--lang", lang, "--details")
		if err != nil || diag != "" || strings.Contains(out, "%!") || !strings.Contains(out, v.Stages[0].Snapshot.Evidence) {
			t.Fatal("missing evidence")
		}
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Fatal(w)
			}
		}
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("demo wrote state")
	}
}
