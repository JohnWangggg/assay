package cli

import (
	"slices"
	"strings"
	"testing"
	"time"
)

const sourceRequestTime = "2026-01-02T03:04:05Z"

func refuseSource(t *testing.T, body, source, project, space string) {
	t.Helper()
	id, c, when := screenSource([]byte(body), source, project, space)
	if id != "" || c.Candidate || !when.IsZero() {
		t.Fatalf("accepted invalid %s scope or structure: %+v", source, c)
	}
}

func TestScreenSourceClaude(t *testing.T) {
	const body = `{"type":"system","sessionId":"demo","cwd":"/demo","timestamp":"2026-01-01T00:00:00Z"}
{"type":"user","sessionId":"demo","cwd":"/demo","timestamp":"2026-01-02T03:04:05Z","message":{"role":"user","content":"Fix the parser bug"}}`
	id, c, at := screenSource([]byte(body), "claude-code", "/demo", "")
	if id != "demo" || !c.Candidate || c.Request != 2 || at.Format(time.RFC3339) != sourceRequestTime {
		t.Fatal(id, c, at)
	}
	missing := strings.Replace(body, `"timestamp":"`+sourceRequestTime+`",`, "", 1)
	if _, c, at := screenSource([]byte(missing), "claude-code", "/demo", ""); !c.Candidate || !at.IsZero() {
		t.Fatal(c, at)
	}
	refuseSource(t, body, "claude-code", "", "")
	refuseSource(t, body, "claude-code", "/demo", "default")
	refuseSource(t, body, "other", "/demo", "")
}

// Same event shapes as internal/trace/omp_test.go. Row 4 was rewound.
const sourceOMP = `{"type":"session","id":"demo","cwd":"/demo","timestamp":"2026-01-01T00:00:00Z"}
{"type":"title","title":"example"}
{"type":"message","id":"u","parentId":null,"timestamp":"2026-01-02T03:04:05Z","message":{"role":"user","content":[{"type":"text","text":"Fix the parser bug"}]}}
{"type":"message","id":"abandoned","parentId":"u","message":{"role":"user","content":[{"type":"text","text":"Fix another bug"}]}}
{"type":"message","id":"a","parentId":"u","timestamp":"2026-01-02T03:04:06Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"red","name":"bash","arguments":{"command":"go test -v -run TestParse"}}]}}
{"type":"message","id":"b","parentId":"a","timestamp":"2026-01-02T03:04:07Z","message":{"role":"toolResult","toolName":"bash","toolCallId":"red","isError":true,"content":[{"type":"text","text":"=== RUN   TestParse\n    parse_test.go:3: got 1, want 2\n--- FAIL: TestParse (0.00s)\nFAIL"}]}}
{"type":"message","id":"c","parentId":"b","timestamp":"2026-01-02T03:04:08Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"change","name":"edit","arguments":{"path":"parse.go","oldText":"1","newText":"2"}}]}}
{"type":"message","id":"d","parentId":"c","timestamp":"2026-01-02T03:04:09Z","message":{"role":"toolResult","toolName":"edit","toolCallId":"change","isError":false,"content":[{"type":"text","text":"Successfully edited parse.go"}]}}
{"type":"message","id":"e","parentId":"d","timestamp":"2026-01-02T03:04:10Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"green","name":"bash","arguments":{"command":"go test -v -run TestParse"}}]}}
{"type":"message","id":"f","parentId":"e","timestamp":"2026-01-02T03:04:11Z","message":{"role":"toolResult","toolName":"bash","toolCallId":"green","isError":false,"content":[{"type":"text","text":"--- PASS: TestParse (0.00s)\nPASS"}]}}`

func TestScreenSourceOMP(t *testing.T) {
	project := t.TempDir()
	sourceOMP := observationForProject(t, sourceOMP, project)
	id, c, at := screenSource([]byte(sourceOMP), "omp", project, "")
	if id != "demo" || !c.Candidate || c.Request != 3 || c.Order != "fail_first" || !slices.Equal(c.Evidence, []int{5, 6, 7, 8, 9, 10}) || at.Format(time.RFC3339) != sourceRequestTime {
		t.Fatal(id, c, at)
	}
	lines := strings.Split(sourceOMP, "\n")
	lines[6] = strings.Replace(lines[6], `"parentId":"b"`, `"parentId":"u"`, 1)
	if _, c, _ := screenSource([]byte(strings.Join(lines, "\n")), "omp", project, ""); c.Order != "edit_first" || !slices.Equal(c.Evidence, []int{7, 8, 9, 10}) {
		t.Fatal(c)
	}
	refuseSource(t, sourceOMP, "omp", "/other", "")
	refuseSource(t, sourceOMP, "omp", "", "")
	refuseSource(t, sourceOMP, "omp", project, "default")
	for _, change := range [][2]string{
		{`"parentId":"e"`, `"parentId":"missing"`},
		{`"parentId":"e"`, `"parentId":"f"`},
		{`"parentId":"e"`, `"parentId":null`},
		{`"id":"f"`, `"id":"b"`},
		{`"id":"f"`, `"id":"f","cwd":"/other"`},
		{`"id":"f"`, `"id":"f","sessionId":"other"`},
		{`"parse.go"`, `"../parse.go"`},
		{`"parse.go"`, `"/demo-other/parse.go"`},
	} {
		t.Run(change[1], func(t *testing.T) {
			refuseSource(t, strings.Replace(sourceOMP, change[0], change[1], 1), "omp", project, "")
		})
	}
}

func TestScreenSourceOMPTitlePreamble(t *testing.T) {
	project := t.TempDir()
	header, rest, _ := strings.Cut(observationForProject(t, sourceOMP, project), "\n")
	_, messages, _ := strings.Cut(rest, "\n")
	const title = `{"type":"title","pad":"  ","title":"Fix another bug","updatedAt":123,"v":1}`
	body := header + "\n" + messages
	for _, prefix := range []string{title, strings.TrimSuffix(title, "}") + `,"source":"auto"}`} {
		id, c, at := screenSource([]byte(prefix+"\n"+body), "omp", project, "")
		if id != "demo" || !c.Candidate || c.Request != 3 || c.Order != "fail_first" || !slices.Equal(c.Evidence, []int{5, 6, 7, 8, 9, 10}) || at.Format(time.RFC3339) != sourceRequestTime {
			t.Error(id, c, at)
		}
	}
	for _, field := range []string{`"message":{}`, `"role":"user"`, `"content":[]`, `"id":"demo"`, `"parentId":"u"`, `"sessionId":"other"`, `"cwd":"/other"`, `"type":"session"`} {
		t.Run(field, func(t *testing.T) {
			refuseSource(t, strings.TrimSuffix(title, "}")+","+field+"}\n"+body, "omp", project, "")
		})
	}
	for name, invalid := range map[string]string{
		"missing session":   messages,
		"duplicate session": header + "\n" + body,
		"second title":      title + "\n" + body,
		"no messages":       header,
		"wrong cwd":         `{"type":"session","id":"demo","cwd":"/other"}` + "\n" + messages,
		"wrong session":     strings.Replace(body, `"id":"demo"`, `"id":"demo","sessionId":"other"`, 1),
		"broken chain":      strings.Replace(body, `"parentId":"e"`, `"parentId":"missing"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			refuseSource(t, title+"\n"+invalid, "omp", project, "")
		})
	}
}

func TestScreenSourceOMPThin(t *testing.T) {
	project := t.TempDir()
	sourceOMP := observationForProject(t, sourceOMP, project)
	for _, change := range [][2]string{
		{`"toolCallId":"green"`, `"toolCallId":"red"`},
		{`"toolName":"edit"`, `"toolName":"bash"`},
		{`"isError":false,`, ""},
		{`"isError":false`, `"isError":true`},
		{`"isError":true`, `"isError":false`},
		{`"newText":"2"`, `"newText":"1"`},
		{`,"newText":"2"`, ""},
		{`"id":"green"`, `"id":"red"`},
		{`"name":"edit"`, `"name":"patch"`},
		{"Successfully edited parse.go", "done"},
		{"Successfully edited parse.go", "Successfully edited other.go"},
		{"got 1, want 2", "build failed"},
		{"PASS: TestParse", "PASS: TestOther"},
		{"03:04:10Z", "03:04:09Z"},
		{sourceRequestTime, ""},
	} {
		body := strings.Replace(sourceOMP, change[0], change[1], 1)
		id, c, at := screenSource([]byte(body), "omp", project, "")
		if id == "" || !c.Candidate || c.Order != "unknown" || len(c.Evidence) != 0 || at.IsZero() != (change[0] == sourceRequestTime) {
			t.Errorf("%v: %q %+v %v", change, id, c, at)
		}
	}
}

func TestScreenSourceMemPages(t *testing.T) {
	const body = `{"id":"topic","space_id":"lab","message_count":2,"total_messages":2,"messages":[{"index":0,"role":"user","content":"Fix the parser bug"},{"index":1,"role":"assistant","content":"Fixed."}]}`
	if id, c, _ := screenSource([]byte(body), "mem", "", "lab"); id == "" || !c.Candidate {
		t.Fatal("complete export rejected")
	}
	for _, change := range [][2]string{
		{`"total_messages":2`, `"total_messages":18`},
		{`"message_count":2`, `"message_count":1`},
		{`"id":"topic"`, `"id":"topic","has_more":true`},
		{`"id":"topic"`, `"id":"topic","offset":2`},
		{`"index":1`, `"index":4`},
		{`"index":1,`, ""},
	} {
		refuseSource(t, strings.Replace(body, change[0], change[1], 1), "mem", "", "lab")
	}
}

func TestScreenSourceMem(t *testing.T) {
	const body = `{"id":"topic","space_id":"lab","title":"/demo","created_at":"2026-01-01T00:00:00Z","messages":[
{"index":0,"role":"user","content":"Fix the parser bug","timestamp":"2026-01-02T03:04:05Z"},
{"index":1,"role":"assistant","content":"[Tool: bash] go test -v -run TestParse"},
{"index":2,"role":"tool","content":"--- PASS: TestParse"},
{"index":3,"role":"assistant","content":"Fixed."},
{"index":4,"role":"user","content":"Still broken"}]}`
	mcp := strings.NewReplacer(`"id":`, `"project_hint":"/demo","thread_id":`, `"index":`, `"order_index":`).Replace(body)
	project := t.TempDir()
	mcp = observationForProject(t, mcp, project)
	for _, tc := range [][2]string{{body, ""}, {mcp, project}} {
		id, c, at := screenSource([]byte(tc[0]), "mem", tc[1], "lab")
		if id != "topic" || !c.Candidate || !c.Rework || !slices.Equal(c.Corrections, []int{5}) || c.Order != "unknown" || len(c.Evidence) != 0 || at.Format(time.RFC3339) != sourceRequestTime {
			t.Fatal(id, c, at)
		}
	}
	missing := strings.Replace(body, sourceRequestTime, "", 1)
	if _, c, at := screenSource([]byte(missing), "mem", "", "lab"); !c.Candidate || !at.IsZero() {
		t.Fatal(c, at)
	}
	refuseSource(t, body, "mem", "", "")
	refuseSource(t, body, "mem", "", "Lab")
	refuseSource(t, body, "mem", "/demo", "lab")
	refuseSource(t, mcp, "mem", "/other", "lab")
	for _, change := range [][2]string{
		{`"id":"topic",`, ""}, {`"space_id":"lab",`, ""},
		{`"title":`, `"thread_id":"other","title":`},
		{`"index":2`, `"space_id":"other","index":2`},
		{`"index":2`, `"thread_id":"other","index":2`},
		{`"index":2`, `"index":1`},
		{`"space_id":"lab"`, `"space_id":"lab","space_id":"lab"`},
	} {
		refuseSource(t, strings.Replace(body, change[0], change[1], 1), "mem", "", "lab")
	}
}
