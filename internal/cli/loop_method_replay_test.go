package cli

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func replayFiles(t *testing.T, scope, before, after string) []string {
	t.Helper()
	const source = "External passage for review."
	r := methodRule{Version: "v1", SourceSHA256: methodHash([]byte(source)), Anchor: "External passage", Revision: "r1", Rationale: "private rationale", Scope: scope, Before: before, After: after, Review: "reviewed"}
	r.ReviewDigest = r.digest()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return []string{"--rule", loopInput(t, string(data)), "--method-source", loopInput(t, source)}
}

func TestMethodReplayGoEdits(t *testing.T) {
	testEdit := strings.ReplaceAll(almaEdit, "private.go", "private_test.go")
	failed := strings.NewReplacer(`"exitCode":0`, `"exitCode":1`, "ok private", "FAIL private").Replace(almaCheck)
	late := strings.NewReplacer("private-edit", "second-edit", "3197000", "3199000").Replace(almaEdit)
	passed := strings.NewReplacer("private-check", "second-check", "3198000", "3200000").Replace(almaCheck)
	sequence := strings.Join([]string{testEdit, failed, late, passed}, ",")
	nonGo := strings.ReplaceAll(almaEdit, "private.go", "private.md")
	location := func(part int) *almaLocation {
		if part == 0 {
			return nil
		}
		// The assistant's first part is reasoning, not a counted event.
		return &almaLocation{Message: 2, Part: part}
	}
	for _, tc := range []struct {
		tools, before, after, order, reason  string
		first, second, beforePart, afterPart int
	}{
		{sequence, "check_failed", "change", "reversed", "after_first", 2, 1, 3, 2},
		{sequence, "check_failed", "go_non_test_edit", "observed", "before_first", 2, 3, 3, 4},
		{sequence, "go_test_edit", "check_failed", "observed", "before_first", 1, 2, 2, 3},
		{sequence, "go_test_edit", "go_non_test_edit", "observed", "before_first", 1, 3, 2, 4},
		{sequence, "check_passed", "completion", "observed", "before_first", 4, 5, 5, 6},
		{testEdit, "go_test_edit", "go_non_test_edit", "unknown", "missing_after", 1, 0, 2, 0},
		{almaEdit, "go_test_edit", "go_non_test_edit", "unknown", "missing_before", 0, 1, 0, 2},
		{nonGo, "go_test_edit", "go_non_test_edit", "unknown", "missing_both", 0, 0, 0, 0},
		{nonGo, "change", "completion", "observed", "before_first", 1, 2, 2, 3},
		{strings.ReplaceAll(testEdit, "/demo/", "/demo2/"), "go_test_edit", "completion", "unknown", "excluded_or_overlapping_tool", 0, 1, 0, 3},
		{strings.Replace(almaEdit, `"changed":true`, `"changed":false`, 1), "go_non_test_edit", "completion", "unknown", "excluded_or_overlapping_tool", 0, 1, 0, 3},
		{almaCheck + "," + late, "check_passed", "go_non_test_edit", "observed", "before_first", 1, 2, 2, 3},
		{almaCheck + "," + strings.ReplaceAll(late, "private.go", "private_test.go"), "check_passed", "completion", "unknown", "stale_check", 1, 3, 2, 4},
		{almaCheck + "," + late, "check_passed", "completion", "unknown", "stale_check", 1, 3, 2, 4},
		{almaCheck + "," + strings.ReplaceAll(late, "private.go", "private.md"), "check_passed", "completion", "unknown", "stale_check", 1, 3, 2, 4},
		{almaCheck + "," + strings.Replace(testEdit, "3197000", "3198600", 1) + "," + strings.Replace(late, "3199000", "3199500", 1), "check_passed", "go_non_test_edit", "unknown", "stale_check", 1, 3, 2, 4},
	} {
		t.Run(tc.before+"_then_"+tc.after, func(t *testing.T) {
			body := strings.NewReplacer("TOOLS", tc.tools, "Update", "Fix bug in").Replace(almaPage)
			args := append(almaArgs(), replayFiles(t, "fix_request", tc.before, tc.after)...)
			out, code, _ := almaCommand(t, body, args...)
			var report struct {
				Method methodObservation `json:"method_observation"`
			}
			if code != 0 || json.Unmarshal([]byte(out), &report) != nil || len(report.Method.Items) != 1 {
				t.Fatal(out)
			}
			item := report.Method.Items[0]
			if item.Order != tc.order || item.Reason != tc.reason || item.Before != tc.first || item.After != tc.second ||
				!reflect.DeepEqual(item.BeforeLocation, location(tc.beforePart)) || !reflect.DeepEqual(item.AfterLocation, location(tc.afterPart)) {
				t.Errorf("want %s (%s) at %d,%d, parts %d,%d, got %s", tc.order, tc.reason, tc.first, tc.second, tc.beforePart, tc.afterPart, out)
			}
		})
	}
}

func TestMethodReplayRejectsOverlappingEdits(t *testing.T) {
	for _, subtype := range []string{"go_test_edit", "go_non_test_edit"} {
		for _, pair := range [][2]string{{"change", subtype}, {subtype, "change"}, {subtype, subtype}} {
			args := append(almaArgs(), replayFiles(t, "any_task", pair[0], pair[1])...)
			if _, code, left := almaCommand(t, "unread", args...); code != 2 || left != len("unread") {
				t.Errorf("accepted overlapping events %v", pair)
			}
		}
	}
}

func TestMethodReplay(t *testing.T) {
	const done = `{"type":"text","text":"Done."}`
	late := strings.Replace(almaEdit, "3197000", "3199000", 1)
	failed := strings.NewReplacer(`"exitCode":0`, `"exitCode":1`, "ok private", "FAIL private").Replace(almaCheck)
	var reads string
	for i := 0; i < 22; i++ {
		reads += fmt.Sprintf(`{"type":"tool-Read","toolCallId":"r%d","state":"output-available","executionStartedAt":%d,"executionDurationMs":1,"output":{}},`, i, 1796983196000+i)
	}
	for _, tc := range []struct{ scope, request, before, after, tools, want string }{
		{"any_task", "Update", "check_passed", "completion", reads + almaCheck, "observed"},
		{"any_task", "Update", "check_passed", "completion", done + "," + almaCheck, "reversed"},
		{"any_task", "Update", "check_passed", "completion", almaCheck + "," + late, "unknown"},
		{"any_task", "Update", "check_passed", "completion", almaCheck + "," + strings.Replace(late, "/demo", "/other", -1), "unknown"},
		{"any_task", "Update", "check_passed", "completion", almaCheck + "," + strings.Replace(late, "3199000", "3198100", 1), "unknown"},
		{"any_task", "Update", "check_passed", "completion", almaCheck + "," + strings.Replace(late, "tool-Edit", "tool-Other", 1), "unknown"},
		{"fix_request", "Update", "check_failed", "change", failed + "," + late, "out_of_scope"},
		{"fix_request", "Fix bug", "check_failed", "change", failed + "," + late, "observed"},
		{"fix_request", "Fix bug", "check_failed", "change", strings.Replace(failed, "FAIL private", "ok private", 1) + "," + late, "unknown"},
		{"any_task", "Update", "check_passed", "completion", almaCheck + "," + strings.Replace(late, `"state":`, `"hidden":true,"state":`, 1), "unknown"},
		{"fix_request", "Fix bug", "check_failed", "change", almaEdit + "," + failed, "reversed"},
		{"fix_request", "Fix bug", "check_failed", "change", almaEdit, "unknown"},
		{"fix_request", "Fix bug", "change", "check_passed", almaEdit + "," + almaCheck, "observed"},
		{"fix_request", "Maybe broken", "change", "check_passed", almaEdit + "," + almaCheck, "unknown"},
	} {
		body := strings.NewReplacer("TOOLS", tc.tools, "Update", tc.request).Replace(almaPage)
		base, _, _ := almaCommand(t, body, almaArgs()...)
		args := append(almaArgs(), replayFiles(t, tc.scope, tc.before, tc.after)...)
		out, code, _ := almaCommand(t, body, append([]string{}, args...)...)
		var a, b map[string]any
		if code != 0 || json.Unmarshal([]byte(base), &a) != nil || json.Unmarshal([]byte(out), &b) != nil {
			t.Fatal(out)
		}
		m, ok := b["method_observation"].(map[string]any)
		delete(b, "method_observation")
		if !ok || !reflect.DeepEqual(a, b) || m[tc.want] != float64(1) || m["tasks"] != a["verification"].(map[string]any)["tasks"] || strings.Contains(out, "External") || strings.Contains(out, "source_sha256") || strings.Contains(out, `"order":"fail_first"`) {
			t.Errorf("want %s: %s", tc.want, out)
		}
		text, code, _ := almaCommand(t, body, args[1:]...)
		if code != 0 || !strings.Contains(text, "method_observation ") || !strings.Contains(text, tc.want) {
			t.Fatal(text)
		}
	}
}

func TestMethodReplayBoundaries(t *testing.T) {
	const done = `{"type":"text","text":"Done."}`
	args := append(almaArgs(), replayFiles(t, "any_task", "check_passed", "completion")...)
	for _, tc := range []struct {
		request, reason string
		tasks, observed int
	}{
		{"Next task", "missing_before", 2, 0},
		{"Still broken", "stale_check", 1, 0},
		{"Continue", "before_first", 1, 1},
		{"attachment", "missing_after", 1, 0},
		{"overlap", "excluded_or_overlapping_tool", 2, 0},
	} {
		first, last := almaCheck, done
		middle := `"depth":2,"message":{"id":"mc","role":"user","parts":[{"type":"text","text":"` + tc.request + `"}]}`
		if tc.request == "attachment" {
			middle = `"depth":0,"message":{"id":"mc","role":"assistant","parts":[{"type":"file"},` + done + `]}`
		}
		if tc.request == "overlap" {
			first = strings.Replace(first, "3198000", "3200100", 1)
			last = strings.NewReplacer("private-check", "second", "3198000", "3201100").Replace(almaCheck) + "," + done
		}
		body := strings.NewReplacer(`"total":2`, `"total":4`, "TOOLS,"+done+`]}}]}`, first+`]}},
{"id":"c","threadId":"private-X","parentId":"private-b","parentToolCallId":null,"timestamp":"2026-12-11T10:00:00Z",`+middle+`},
{"id":"d","threadId":"private-X","parentId":"c","depth":3,"parentToolCallId":null,"timestamp":"2026-12-11T10:00:01Z","message":{"id":"md","role":"assistant","parts":[`+last+`]}}]}`).Replace(almaPage)
		out, code, _ := almaCommand(t, body, append([]string{}, args...)...)
		var r struct {
			Method       *methodObservation `json:"method_observation"`
			Verification verificationReport `json:"verification"`
		}
		if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Method == nil || r.Method.Tasks != tc.tasks || r.Verification.Tasks != tc.tasks || r.Method.Observed != tc.observed || r.Method.Unknown != tc.tasks-tc.observed || r.Method.Items[tc.tasks-1].Reason != tc.reason {
			t.Errorf("%s: %s", tc.request, out)
		}
	}
}

func TestMethodReplayDenominators(t *testing.T) {
	m := &methodObservation{Scope: "fix_request", Before: "check_failed", After: "check_passed"}
	for i := 1; i <= 24; i++ {
		request := "Fix the bug"
		switch i {
		case 1:
			request = "Update the documentation"
		case 2:
			request = "Something is broken"
		}
		m.begin(request, i, false)
		if i == 23 {
			m.event("check_failed", almaLocation{})
		}
		m.event("check_passed", almaLocation{})
		if i == 24 {
			m.event("check_failed", almaLocation{})
		}
		m.finish(false)
	}
	if m.Tasks != 24 || m.InScope != 22 || m.ScopeUnknown != 1 || m.OutOfScope != 1 || m.Unknown != 21 || m.Observable != 2 || m.Observed != 1 || m.Reversed != 1 || len(m.Items) != 20 || !m.Truncated {
		t.Fatalf("unexpected denominators: %+v", m)
	}
}

func TestMethodReplayBudget(t *testing.T) {
	f := replayFiles(t, "any_task", "change", "completion")
	data := string(readObservation(f[1], 64<<10))
	source := readObservation(f[3], 64<<10)
	padded := data + strings.Repeat(" ", 64<<10-len(data))
	for _, tc := range []struct {
		rule string
		code int
	}{
		{padded, 0}, {padded + " ", 2}, {strings.Replace(data, "reviewed", "draft", 1), 2},
	} {
		f[1] = loopInput(t, tc.rule)
		if _, code, _ := almaCommand(t, strings.Replace(almaPage, "TOOLS", almaEdit, 1), append(almaArgs(), f...)...); code != tc.code {
			t.Fatal(code)
		}
	}
	f[1] = loopInput(t, data)
	args := append(almaArgs(), f...)
	args[7] = t.TempDir()
	body := almaInput(t, strings.Replace(almaPage, "TOOLS", almaEdit, 1), args[7])
	body += strings.Repeat(" ", 32<<20-len(data)-len(source)-len(body))
	for extra, want := range map[string]int{"": 0, " ": 2} {
		out, code, _ := memCommand(t, body+extra, args...)
		if code != want {
			t.Fatal(code, out)
		}
	}
}

func TestMethodReplayRefuse(t *testing.T) {
	f := replayFiles(t, "any_task", "change", "completion")
	body := "unread"
	for _, args := range [][]string{f[:2], f[2:], append(f, f[:2]...), append(f, "--retro", "x", "--gap", "1"), append(f, "--mem-context", "x"), append(f, "--episodes=false"), append(f, "--source", "omp"), {"--rule", f[1], "--method-source", loopInput(t, "External passage changed")}} {
		out, code, left := almaCommand(t, body, append(almaArgs(), args...)...)
		if code != 2 || left != len(body) || strings.TrimSpace(out) != `{"error":"invalid_input"}` {
			t.Fatal(out, code, left)
		}
	}
}
