package cli

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

const almaPage = `{"scope":"active-path","total":2,"missingMessageIds":[],"offset":0,"limit":100,"hasMore":false,"nextOffset":null,"contentMode":"original","sourceTextTruncated":false,"coverageNote":"private","messages":[
{"id":"private-a","threadId":"private-X","parentId":null,"depth":0,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:55.000Z","message":{"id":"private-i","role":"user","parts":[{"type":"text","text":"Update private parser"}]}},
{"id":"private-b","threadId":"private-X","parentId":"private-a","depth":1,"parentToolCallId":null,"timestamp":"2026-12-11T09:59:56.000Z","message":{"id":"private-j","role":"assistant","parts":[{"type":"reasoning","text":"Done.","nested":{"type":"tool-Bash"}},TOOLS,{"type":"text","text":"Done."}]}}]}`

const almaCheck = `{"type":"tool-Bash","toolCallId":"private-check","state":"output-available","executionStartedAt":1796983198000,"executionDurationMs":500,"input":{"command":"go test ./...","run_in_background":false},"output":{"stdout":"ok private","stderr":"","stdoutComplete":true,"stderrComplete":true,"exitCode":0,"timedOut":false,"durationMs":400,"cwd":"/demo","background":false}}`
const almaEdit = `{"type":"tool-Edit","toolCallId":"private-edit","state":"output-available","executionStartedAt":1796983197000,"executionDurationMs":500,"input":{"file_path":"/demo/private.go","old_string":"a","new_string":"b"},"output":{"file_path":"/demo/private.go","replacements":1,"changed":true}}`

func almaInput(t *testing.T, body, project string) string {
	t.Helper()
	for _, prefix := range []string{"/demo", "/demo2"} {
		body = strings.ReplaceAll(body, prefix+"/", prefix+observationForProject(t, "/demo", string(filepath.Separator)))
	}
	return observationForProject(t, body, project)
}

func almaCommand(t *testing.T, body string, args ...string) (string, int, int) {
	t.Helper()
	project := filepath.Join(t.TempDir(), "private-project")
	for i, arg := range args {
		if arg == "/demo" {
			args[i] = project
		}
	}
	return memCommand(t, almaInput(t, body, project), args...)
}

func almaArgs() []string {
	return []string{"--json", "--episodes", "--source", "alma", "--thread", "private-X", "--project", "/demo", "-"}
}

func TestLoopAlmaVerification(t *testing.T) {
	body := strings.Replace(almaPage, "TOOLS", almaEdit+","+almaCheck, 1)
	for _, tc := range []struct{ from, to, order string }{
		{"", "", "verified_before_claim"},
		{"go test ./...", "make check", "verified_before_claim"},
		{"go test ./...", "go test ./... || true", "unknown"},
		{"go test ./...", "go test ./...\u005cntrue", "unknown"},
		{`"exitCode":0`, `"exitCode":1`, "unknown"},
		{`"cwd":"/demo"`, `"cwd":"/demo2"`, "unknown"},
		{`"cwd":"/demo"`, `"title":"/demo"`, "unknown"},
		{"3197000", "3197900", "unknown"},
		{`"background":false`, `"background":true`, "unknown"},
		{`"stdoutComplete":true`, `"stdoutComplete":false`, "unknown"},
		{`"timedOut":false`, `"timedOut":true`, "unknown"},
		{`"output-available","executionStartedAt":1796983198`, `"output-error","executionStartedAt":1796983198`, "unknown"},
		{almaEdit + "," + almaCheck, almaCheck + "," + strings.Replace(almaEdit, "3197000", "3199000", 1), "unknown"},
		{almaCheck, `{"type":"text","text":"go test passed"}`, "unknown"},
		{`"Done."}]`, `"Not done."}]`, "unclaimed"},
	} {
		out, code, _ := almaCommand(t, strings.Replace(body, tc.from, tc.to, 1), almaArgs()...)
		if code != 0 || !strings.Contains(out, `"candidates":0`) || !strings.Contains(out, `"order":"`+tc.order+`"`) || !strings.Contains(out, `"verification"`) {
			t.Errorf("%s: %s", tc.to, out)
		}
		if tc.order == "verified_before_claim" && (!strings.Contains(out, `"verified":1`) || !strings.Contains(out, `"message":2,"part":3`) || !strings.Contains(out, `"message":2,"part":4`)) {
			t.Error(out)
		}
	}
}

func TestLoopAlmaRefuse(t *testing.T) {
	body := strings.Replace(almaPage, "TOOLS", almaCheck, 1)
	for _, pair := range [][2]string{
		{"private-X", "private-x"}, {"private-i", "private-a"}, {"private-b", "private-a"}, {"private-j", "private-i"}, {`"parentId":"private-a"`, `"parentId":"private-i"`},
		{`"total":2`, `"total":3`}, {`"offset":0,`, ""}, {`"limit":100`, `"limit":10`}, {`"hasMore":false`, `"hasMore":true`},
		{`"nextOffset":null,`, ""}, {"active-path", "all"}, {"original", "summary"}, {"[]", `["private"]`}, {"Truncated\":false", "Truncated\":true"},
		{almaCheck, almaCheck + "," + almaCheck}, {`"total":2`, `"total":2,"total":2`},
	} {
		out, code, _ := almaCommand(t, strings.Replace(body, pair[0], pair[1], 1), almaArgs()...)
		if code != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` {
			t.Fatal(pair, out)
		}
	}
	for _, args := range []string{"--json --source alma --episodes --project /demo -", "--json --source alma --thread private-X --project /demo -", "--json --source alma --episodes --thread private-X --project demo -", "--json --source alma --episodes --thread private-X --project /demo - -", "--json --source alma --episodes --thread private-X --project /demo --space private --mem-context private -"} {
		if _, code, left := almaCommand(t, "unused", strings.Fields(args)...); code != 2 || left != len("unused") {
			t.Fatal(args)
		}
	}
}

func TestLoopAlmaWriteAndScope(t *testing.T) {
	write := strings.NewReplacer("tool-Edit", "tool-Write", `"old_string":"a","new_string":"b"`, `"content":"abc"`, `"replacements":1,"changed":true`, `"bytes_written":3`).Replace(almaEdit)
	body := strings.Replace(almaPage, "TOOLS", write+","+almaCheck, 1)
	for _, tc := range []struct{ from, to, want string }{
		{"", "", `"verified":1`},
		{`"bytes_written":3`, `"bytes_written":2`, `"verified":0`},
		{`"cwd":"/demo"`, `"cwd":"/demo2"`, `"status":"outside_project"`},
		{`"run_in_background":false`, `"run_in_background":true`, `"verified":0`},
		{`"executionDurationMs":500`, `"executionDurationMs":0`, `"verified":0`},
		{`"stdoutComplete":true`, `"stdoutComplete":true,"stderrTruncated":true`, `"verified":0`},
	} {
		out, code, _ := almaCommand(t, strings.Replace(body, tc.from, tc.to, 1), almaArgs()...)
		if code != 0 || !strings.Contains(out, tc.want) {
			t.Error(tc.want, out)
		}
	}
	if out, code, _ := almaCommand(t, body, almaArgs()[1:]...); code != 0 || !strings.Contains(out, "verification_before_completion") {
		t.Error(out)
	}
}

func TestLoopAlmaBoundaries(t *testing.T) {
	const done = `{"type":"text","text":"Done."}`
	body := strings.Replace(almaPage, "TOOLS", almaCheck, 1)
	cross := strings.NewReplacer(`"total":2`, `"total":4`, ","+done+`]}}]}`, `]}},
{"id":"private-c","threadId":"private-X","parentId":"private-b","depth":2,"parentToolCallId":null,"timestamp":"2026-12-11T10:00:00Z","message":{"id":"private-k","role":"user","parts":[{"type":"text","text":"Next task"}]}},
{"id":"private-d","threadId":"private-X","parentId":"private-c","depth":3,"parentToolCallId":null,"timestamp":"2026-12-11T10:00:01Z","message":{"id":"private-l","role":"assistant","parts":[`+done+`]}}]}`).Replace(body)
	for _, input := range []string{
		cross,
		strings.Replace(body, almaCheck, almaCheck+","+done+","+strings.Replace(almaEdit, "3197000", "3198200", 1), 1),
		strings.Replace(body, almaCheck, almaCheck+","+strings.NewReplacer("private-check", "private-fail", "3198000", "3199000", `"exitCode":0`, `"exitCode":1`).Replace(almaCheck), 1),
		strings.Replace(body, almaCheck, done+","+almaCheck, 1),
		strings.Replace(body, almaCheck, `{"type":"reasoning","parts":[`+almaCheck+`]}`, 1),
		strings.Replace(body, `"exitCode":0`, `"truncated":true,"exitCode":0`, 1),
		strings.Replace(body, `"exitCode":0`, `"exitCode":null`, 1),
		strings.Replace(body, "output-available", "input-available", 1),
		strings.Replace(body, "go test ./...", "go test -run 'TestParse", 1),
		strings.Replace(body, "ok private", "[output truncated]", 1),
		strings.Replace(body, almaCheck, almaCheck+","+strings.NewReplacer("private-check", "private-next", "3198000", "3199000", "/demo", "/elsewhere").Replace(almaCheck), 1),
	} {
		out, code, _ := almaCommand(t, input, almaArgs()...)
		if code != 0 || !strings.Contains(out, `"verified":0`) || !strings.Contains(out, `"unknown":1`) || input == cross && !strings.Contains(out, `"unclaimed":1`) {
			t.Error(out)
		}
	}
	for _, input := range []string{body + "{}", strings.Replace(body, "ok private", strings.Repeat("x", 1<<20), 1), body + strings.Repeat(" ", 32<<20)} {
		if _, code, _ := almaCommand(t, input, almaArgs()...); code != 2 {
			t.Error("accepted oversized or trailing input")
		}
	}
}

func TestLoopAlmaAttachment(t *testing.T) {
	const file = `{"type":"file","url":"private"}`
	const done = `{"type":"text","text":"Done."}`
	body := strings.Replace(almaPage, "TOOLS,"+done, almaCheck, 1)
	body = strings.Replace(body, `"total":2`, `"total":38`, 1)
	body = strings.TrimSuffix(body, `]}`)
	parent := "private-b"
	for i := 2; i < 38; i++ {
		depth, parts := i, `{"type":"reasoning"}`
		if i == 4 {
			depth, parts = 0, file+","+done
		}
		if i == 5 {
			parts = done
		}
		body += fmt.Sprintf(`,{"id":"r%d","threadId":"private-X","parentId":"%s","depth":%d,"parentToolCallId":null,"timestamp":"2026-12-11T10:00:%02dZ","message":{"id":"m%d","role":"assistant","parts":[%s]}}`, i, parent, depth, i, i, parts)
		parent = fmt.Sprintf("r%d", i)
	}
	body += `]}`
	for _, input := range []string{body, strings.Replace(body, file+","+done, file, 1)} {
		out, code, _ := almaCommand(t, input, almaArgs()...)
		if code != 0 || !strings.Contains(out, `"skipped_attachments":1`) || !strings.Contains(out, `"claims":0`) || !strings.Contains(out, `"visible_text":2`) || !strings.Contains(out, `"unclaimed":1`) {
			t.Error(out)
		}
	}
	for _, pair := range [][2]string{{file, done}, {file, file + "," + almaEdit}, {file, file + `,{"type":"tool-private","hidden":true}`}, {file, file + `,{"type":"reasoning"}`}, {file, `{"type":"file","toolCallId":"private"}`}, {`"m4","role":"assistant"`, `"m4","role":"user"`}, {`"r3","depth":0`, `"r3","depth":2`}, {`"r3","depth":0`, `"r2","depth":0`}, {`"depth":5`, `"depth":1`}, {`"m4"`, `"m3"`}, {`"r4","threadId":"private-X"`, `"r4","threadId":"private-Y"`}} {
		out, code, _ := almaCommand(t, strings.Replace(body, pair[0], pair[1], 1), almaArgs()...)
		if code != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` {
			t.Error("accepted invalid attachment")
		}
	}
}

func TestLoopAlmaExcludedReasons(t *testing.T) {
	for _, tc := range []struct{ from, to, status string }{
		{"output-available", "private-state", "unavailable"},
		{`"stdoutComplete":true`, `"stdoutComplete":false`, "incomplete"},
		{`"background":false`, `"background":true`, "background"},
		{`"timedOut":false`, `"timedOut":true`, "timeout"},
		{`"executionDurationMs":500`, `"executionDurationMs":"private"`, "unknown_time"},
		{"go test ./...", "private-command", "unrecognized"},
		{"/demo", "/demo2", "outside_project"},
		{"tool-Bash", "tool-Read", "read_only"},
	} {
		body := strings.Replace(almaPage, "TOOLS", strings.Replace(almaCheck, tc.from, tc.to, 1), 1)
		out, code, _ := almaCommand(t, body, almaArgs()...)
		if code != 0 || !strings.Contains(out, `"tool_status_counts":{"`+tc.status+`":1}`) || !strings.Contains(out, `"excluded_tools":1`) || !strings.Contains(out, `"verified":0`) {
			t.Error(tc.status)
		}
	}
}

func TestLoopAlmaToolCounts(t *testing.T) {
	var parts []string
	for i := 0; i < 22; i++ {
		parts = append(parts, strings.NewReplacer("tool-Bash", "tool-private", "private-check", fmt.Sprintf("call%d", i), "1796983198000", fmt.Sprint(1796983198000+int64(i)*1000)).Replace(almaCheck))
	}
	parts = append(parts, almaCheck, strings.NewReplacer("/demo/", "/demo2/", "3197000", "3221000").Replace(almaEdit))
	out, code, _ := almaCommand(t, strings.Replace(almaPage, "TOOLS", strings.Join(parts, ","), 1), almaArgs()...)
	var r struct {
		Coverage struct {
			Counts   map[string]int `json:"tool_status_counts"`
			Tools    int
			Excluded int `json:"excluded_tools"`
			Events   []any
		} `json:"alma_coverage"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil {
		t.Fatal(out)
	}
	c := r.Coverage
	if c.Tools != 24 || c.Excluded != 24 || len(c.Events) != 20 || len(c.Counts) != 3 || c.Counts["unrecognized"] != 22 || c.Counts["overlap"] != 1 || c.Counts["outside_project"] != 1 {
		t.Error("wrong tool totals", c.Counts)
	}
	for _, value := range []string{"", `"executionStartedAt":null,`, `"executionStartedAt":"private",`, `"executionStartedAt":true,`} {
		input := strings.Replace(almaPage, "TOOLS", strings.Replace(almaCheck, `"executionStartedAt":1796983198000,`, value, 1), 1)
		out, code, _ := almaCommand(t, input, almaArgs()...)
		if code != 0 || !strings.Contains(out, `"unknown_time":1`) || !strings.Contains(out, `"verified":0`) {
			t.Error("missing or invalid timing mishandled", code)
		}
	}
}

func TestLoopAlmaFollow(t *testing.T) {
	green := strings.NewReplacer("go test ./...", "go test -run TestParse", "ok private", "--- PASS: TestParse").Replace(almaCheck)
	red := strings.NewReplacer("3198000", "3196000", "private-check", "private-red", "--- PASS: TestParse", `--- FAIL: TestParse\nprivate_test.go:2: got 1 want 2`, `"exitCode":0`, `"exitCode":1`).Replace(green)
	body := strings.NewReplacer("TOOLS", red+","+almaEdit+","+green, "Update private parser", "Fix private parser bug").Replace(almaPage)
	args := append(almaArgs()[:8], "--retro", followFile(t, followFixture()), "--gap", "1")
	args[7] = filepath.Join(t.TempDir(), "private-project")
	for _, bad := range []string{"", "3196900", "output-error", "/demo2", "changed", "private-other"} {
		input := body
		switch bad {
		case "3196900":
			input = strings.Replace(input, "3196000", bad, 1)
		case "output-error":
			input = strings.Replace(input, "output-available", bad, 1)
		case "/demo2":
			input = strings.Replace(input, "/demo", bad, 1)
		case "changed":
			input = strings.Replace(input, `"changed":true`, `"changed":false`, 1)
		case "private-other":
			input = strings.Replace(input, "private.go", "private-other.go", 1)
		}
		out, code, _ := memCommand(t, "", append(args, loopInput(t, almaInput(t, input, args[7])))...)
		var r episodePreview
		if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Candidates != 1 || r.Follow == nil || r.Follow.Later != 1 || strings.Contains(out, "change_id") || (bad == "") != (r.Follow.FailFirst == 1) {
			t.Fatal(bad, out)
		}
	}
}
