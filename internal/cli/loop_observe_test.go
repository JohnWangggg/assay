package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

const observeDemo = `{"sessionId":"demo","cwd":"/demo","type":"user","message":{"role":"user","content":"Fix the parser bug"}}
{"sessionId":"demo","cwd":"/demo","type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","id":"a","name":"Bash","input":{"command":"go test -v -run TestParse"}}]}}
{"sessionId":"demo","cwd":"/demo","type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"a","is_error":true,"content":"Exit code 1\n--- FAIL: TestParse (0.00s)\n    parse_test.go:9: got 1, want 2\nFAIL"}]}}
{"sessionId":"demo","cwd":"/demo","type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","id":"b","name":"Edit","input":{"file_path":"/demo/parse.go","old_string":"1","new_string":"2"}}]}}
{"sessionId":"demo","cwd":"/demo","type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"b","content":"The file /demo/parse.go has been updated successfully."}]}}
{"sessionId":"demo","cwd":"/demo","type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","id":"c","name":"Bash","input":{"command":"go test -v -run TestParse"}}]}}
{"sessionId":"demo","cwd":"/demo","type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"c","content":"--- PASS: TestParse (0.00s)\nPASS"}]}}
{"sessionId":"demo","cwd":"/demo","type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"Fixed."}]}}
{"sessionId":"demo","cwd":"/demo","type":"user","message":{"role":"user","content":"Still broken"}}`

func observationForProject(t *testing.T, body, project string) string {
	t.Helper()
	q, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(body, "/demo", string(q[1:len(q)-1]))
}

func TestLoopObserve(t *testing.T) {
	project := t.TempDir()
	lines := strings.Split(observeDemo, "\n")
	for _, tc := range []struct {
		body, order         string
		candidates, signals int
	}{
		{observeDemo, "fail_first", 1, 1},
		{strings.Join(append([]string{lines[0]}, lines[3:5]...), "\n"), "unknown", 1, 0},
		{strings.Replace(observeDemo, "The file /demo/parse.go", "The file /demo/other.go", 1), "unknown", 1, 1},
		{strings.Replace(observeDemo, "--- PASS: TestParse", "=== RUN   TestOther\\n--- PASS: TestParse", 1), "unknown", 1, 1},
		{strings.Replace(observeDemo, `--- FAIL: TestParse (0.00s)\n    parse_test.go:9: got 1, want 2`, `=== RUN   TestParse\n    parse_test.go:9: got 1, want 2\n--- FAIL: TestParse (0.00s)`, 1), "fail_first", 1, 1},
		{strings.Replace(observeDemo, `Exit code 1`, `Exit code 127`, 1), "unknown", 1, 1},
		{strings.Replace(observeDemo, `go test -v`, `echo ; go test -v`, 1), "unknown", 1, 1},
		{strings.Replace(observeDemo, `Still broken`, `另外修复一个错误`, 1), "unknown", 0, 0},
		{strings.NewReplacer("Fix the parser bug", "请修复解析错误", "Fixed.", "已修复", "Still broken", "还是没修好").Replace(observeDemo), "fail_first", 1, 1},
		{strings.Join(append([]string{lines[0]}, lines[3:7]...), "\n"), "edit_first", 1, 0},
		{strings.Replace(observeDemo, "got 1, want 2", "undefined: Test", 1), "unknown", 1, 1},
		{strings.Replace(observeDemo, "PASS: TestParse", "PASS: TestOther", 1), "unknown", 1, 1},
		{strings.Replace(observeDemo, "updated successfully", "failed", 1), "unknown", 1, 1},
		{strings.Replace(observeDemo, `"tool_use_id":"b"`, `"tool_use_id":"d"`, 1), "unknown", 1, 1},
		{strings.Replace(observeDemo, "Still broken", "Fix another bug", 1), "unknown", 0, 0},
		{strings.Replace(observeDemo, "Fix the parser bug", "解释一下这个错误", 1), "unknown", 0, 0},
		{strings.Join(lines[:1], "") + "\n" + lines[7], "unknown", 1, 0},
	} {
		tc.body = observationForProject(t, tc.body, project)
		out, diag, err := run(t, "loop", "observe", loopInput(t, tc.body), loopInput(t, tc.body), "--project", project, "--json")
		var r struct {
			Candidates int
			Stats      loopStats
			Cases      []struct {
				Order       string
				Rework      bool `json:"rework_candidate"`
				Corrections []int
			}
		}
		if err != nil || diag != "" || strings.Contains(out, "private") || strings.Contains(out, "demo") || strings.Contains(out, "Parse") || json.Unmarshal([]byte(out), &r) != nil || len(r.Cases) != 1 || r.Stats.Duplicates != 1 || r.Stats.Screened != 1 || r.Candidates != tc.candidates || r.Cases[0].Order != tc.order || len(r.Cases[0].Corrections) != tc.signals || r.Cases[0].Rework != (tc.signals > 0) || r.Stats.Mature != 0 || r.Stats.ReworkRate != nil || r.Stats.Missing != tc.candidates {
			t.Fatalf("want %+v: %s %s %v", tc, out, diag, err)
		}
	}
}

func TestLoopObserveEvidence(t *testing.T) {
	for _, lang := range []string{"en", "zh"} {
		doc, err := os.ReadFile("../../docs/reference." + lang + ".md")
		if err != nil || !strings.Contains(string(doc), "```jsonl\n"+observeDemo+"\n```") {
			t.Fatal("example drift", lang)
		}
	}
	project := t.TempDir()
	p := loopInput(t, observationForProject(t, observeDemo, project))
	out, diag, err := run(t, "loop", "observe", p, "--project", project, "--json")
	for _, want := range []string{`"tool_lines":[2,3,4,5,6,7]`, `"corrections":[9]`, `"correct":1`, `"claim_line":8`, `"rework_candidates":1`, `"rework_rate":null`} {
		if err != nil || diag != "" || !strings.Contains(out, want) {
			t.Fatal(out, diag, err)
		}
	}
	out, diag, err = run(t, "loop", "observe", p, "--project", project)
	if err != nil || diag != "" || !strings.Contains(out, "fail_first") || strings.Contains(out, "demo") || strings.Contains(out, "Parse") {
		t.Fatal(out, diag, err)
	}
}

func TestLoopObserveRefuses(t *testing.T) {
	project := t.TempDir()
	observeDemo := observationForProject(t, observeDemo, project)
	good := loopInput(t, observeDemo)
	link := good + "link"
	if err := os.Symlink(good, link); err != nil {
		t.Log("symlink unavailable; checking other refusals")
	}
	for _, p := range []string{link, t.TempDir(), good + "missing", loopInput(t, "{}"), loopInput(t, strings.Replace(observeDemo, `"cwd":"`, `"cwd":"other`, 1)), loopInput(t, strings.Replace(observeDemo, `"sessionId":"demo",`, "", 1)), loopInput(t, strings.Replace(observeDemo, "demo", "other", 1)), loopInput(t, observeDemo+"\n{}"), loopInput(t, observeDemo+" "), loopInput(t, strings.Repeat(" ", 2<<20)+observeDemo)} {
		out, diag, err := run(t, "loop", "observe", good, p, "--project", project, "--json")
		if exitStatus(io.Discard, err) != 2 || !json.Valid([]byte(out)) || strings.Contains(fmt.Sprint(out, diag, err), "private") || strings.Contains(fmt.Sprint(out, diag, err), "demo") {
			t.Fatalf("%s %s %v", out, diag, err)
		}
	}
}
