package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const pairMem = `{"source":"omp","thread_id":"omp-demo","space_id":"private-space","project":"/demo","total_messages":3,"messages":[{"role":"user","content":"Fix the parser bug"},{"role":"assistant","content":"Fixed."},{"role":"user","content":"Still broken"}]}`

func TestLoopPair(t *testing.T) {
	project := t.TempDir()
	file := func(body string) string { return loopInput(t, observationForProject(t, body, project)) }
	log := file(sourceOMP)
	mem := observationForProject(t, pairMem, project)
	args := []string{"--json", "--episodes", "--source", "omp", "--project", project, "--space", "private-space", "--mem-context", "-", log}
	refuse := func(body string, flags ...string) {
		t.Helper()
		out, code, _ := memCommand(t, body, flags...)
		if code != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` {
			t.Fatal(code, out)
		}
	}
	for _, bad := range [][2]string{
		{`"source":"omp",`, ""}, {`"omp"`, `"alma"`}, {`"omp"`, `"claude-code"`},
		{"omp-demo", "claude-code-demo"}, {"omp-demo", "demo/other"}, {"omp-demo", "dem"}, {"omp-demo", "DEMO"},
		{"private-space", "other"}, {`"project"`, `"title"`}, {`"project"`, `"cwd":"/other","project"`},
		{`"role"`, `"source":"alma","role"`}, {`"role"`, `"session_id":"other","role"`},
		{`"total_messages":3`, `"total_messages":4`}, {`"messages"`, `"has_more":true,"messages"`},
	} {
		refuse(strings.Replace(mem, bad[0], bad[1], 1), args...)
	}
	refuse(mem+mem, args...)
	refuse("", args...)
	refuse(mem, append(args, log)...)
	refuse(mem, append(args, "--episodes=false")...)
	refuse(mem, append(args, "--space=")...)
	refuse(mem, append(args, "--source=mem")...)
	refuse(mem, append(args, "--mem-context=-")...)
	report := followFixture()
	report.SpaceID = "other"
	refuse(mem, append(args, "--retro", followFile(t, report), "--gap", "1")...)
	check := func(body, want string, flags ...string) {
		t.Helper()
		out, code, _ := memCommand(t, body, flags...)
		if code != 0 || flags[0] == "--json" && !json.Valid([]byte(out)) || !strings.Contains(out, want) {
			t.Fatal(code, out)
		}
	}
	out, code, _ := memCommand(t, mem, append(args, "--retro", followFile(t, followFixture()), "--gap", "1")...)
	var r struct {
		Sessions, Candidates, Episodes int
		Follow                         *followReport `json:"follow_up"`
		ReworkCandidates               int           `json:"rework_candidates"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Sessions != 1 || r.Candidates != 1 || r.Episodes != 1 || r.Follow == nil || r.Follow.Later != 1 || r.Follow.FailFirst != 1 || r.Follow.ReworkCandidates != 0 || r.ReworkCandidates != 0 || !strings.Contains(out, `"mem_rework_candidate":true`) || !strings.Contains(out, `"native_request_line":3,"mem_request_line":1`) {
		t.Fatal(code, out)
	}
	report = followFixture()
	report.MaturePrinciples[0].LocalCitations[0].ID = "omp-demo"
	check(mem, `"discovery":1`, append(args, "--retro", followFile(t, report), "--gap", "1")...)
	check(strings.Replace(mem, "parser", "lexer", 1), `"aligned":0`, args...)
	check(strings.Replace(mem, "Still broken", "Fix the parser bug", 1), `"ambiguous"`, args...)
	check(strings.Replace(mem, `"role"`, `"timestamp":"2026-02-01T00:00:00Z","role"`, 1), `"conflict"`, args...)
	check(strings.Replace(mem, `"assistant","content":"Fixed."`, `"user","content":"Fix a crash"`, 1), `"mem_corrections":0`, args...)
	refuse(mem, args[:10]...)
	refuse(mem, append(args[:2:2], args[4:]...)...)
	refuse(mem, append(args[:4:4], args[6:]...)...)
	refuse(mem, append(args[:6:6], args[8:]...)...)
	refuse(mem, append(args[:10:10], "-")...)
	// Valid JSON padded with whitespace fits alone, not alongside the log.
	args[9] = file(pairMem + strings.Repeat(" ", (32<<20)-len(mem)))
	info, err := os.Stat(args[9])
	if err != nil || info.Size() != 32<<20 {
		t.Fatal(err, info)
	}
	refuse("", args...)
	args[9] = file(pairMem)
	check("", `"aligned":1`, args...)
	check("", "paired_context", args[1:]...)
}

func TestLoopPairClaude(t *testing.T) {
	const uuid = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	const user = `{"type":"user","sessionId":"` + uuid + `","cwd":"/demo","message":{"role":"user","content":"Fix the parser bug"}}`
	project := t.TempDir()
	mem := strings.ReplaceAll(pairMem, "omp", "claude-code")
	mem = strings.Replace(mem, "claude-code-demo", "claude-code:"+strings.ToUpper(uuid), 1)
	mem = strings.Replace(mem, `"role"`, `"timestamp":"2026-02-01T00:00:00Z","role"`, 1)
	mem = observationForProject(t, mem, project)
	args := []string{"--json", "--episodes", "--source", "claude-code", "--project", project, "--space", "private-space", "--mem-context", "-", "--retro", followFile(t, followFixture()), "--gap", "1"}
	for _, tc := range []struct{ log, body, want string }{
		{user, mem, `"unknown_time":1,"later":0`},
		{user + "\n" + strings.Replace(user, "Fix the parser bug", "Still broken", 1), mem, `"native_corrections":1,"mem_corrections":1`},
		{user + "\n" + user, mem, `"native_requests":2,"mem_requests":1,"aligned":0`},
		{user, strings.Replace(mem, "parser", "parser ", 1), `"unmatched"`},
		{user, strings.Replace(mem, "2026-02-01T00:00:00Z", "invalid", 1), `"conflict"`},
		{user, strings.Replace(mem, "Still broken", "Fix a crash", 1), `"mem_corrections":0`},
		{strings.Replace(user, "Fix the parser bug", "Fix a crash", 1) + "\n" + user, strings.Replace(mem, "Still broken", "Fix a crash", 1), `"aligned":0`},
		{user, strings.Replace(mem, "claude-code:", "alma-", 1), ""},
		{user, strings.Replace(mem, "claude-code:", "untrusted-", 1), ""},
		{user, strings.Replace(mem, "claude-code:", uuid+"-", 1), ""},
		{user, strings.Replace(mem, "claude-code:", "", 1) + "{}", ""},
	} {
		path := loopInput(t, observationForProject(t, tc.log, project))
		out, code, _ := memCommand(t, tc.body, append(args, path)...)
		if tc.want == "" {
			if code != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` {
				t.Fatal(code, out)
			}
			continue
		}
		if code != 0 || !strings.Contains(out, tc.want) || strings.Contains(strings.ToLower(out), uuid) || strings.Contains(out, project) || strings.Contains(out, "Still broken") || strings.Contains(out, `"aligned":0`) && strings.Contains(out, `"mem_corrections"`) {
			t.Fatal(code, out)
		}
	}
}
