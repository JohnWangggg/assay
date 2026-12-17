package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

const memExport = `{"id":"private-topic","space_id":"private-space","title":"/demo","project_path":"/demo","message_count":2,
"created_at":"2026-02-01T00:00:00Z","updated_at":"2026-02-01T00:00:00Z","timestamp":"2026-02-01T00:00:00Z","messages":[
{"index":0,"role":"user","content":"Fix the private parser bug","timestamp":"2026-01-02T00:00:00Z"},
{"index":1,"role":"assistant","content":"Fixed.","timestamp":"2026-01-03T00:00:00Z"}]}`

func memCommand(t *testing.T, body string, args ...string) (string, int, int) {
	t.Helper()
	cmd := newObserveCmd()
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	in := strings.NewReader(body)
	var out, diag strings.Builder
	cmd.SetIn(in)
	cmd.SetOut(&out)
	cmd.SetErr(&diag)
	cmd.SetArgs(args)
	err := cmd.Execute()
	for _, marker := range []string{"private", "/demo", "2026-", "parser"} {
		if strings.Contains(out.String()+diag.String(), marker) {
			t.Fatal("leaked source data")
		}
	}
	if err != nil {
		return out.String(), exitCode(err), in.Len()
	}
	return out.String(), 0, in.Len()
}

func TestLoopMemProvenance(t *testing.T) {
	report := followFile(t, followFixture())
	for _, tc := range []struct{ from, to, status, window string }{
		{"", "", "message_timestamp", "later"},
		{`,"timestamp":"2026-01-02T00:00:00Z"`, "", "missing", "unknown_time"},
		{"2026-01-02", "private", "invalid", "unknown_time"},
		{`"2026-01-02T00:00:00Z"`, "42", "invalid", "unknown_time"},
		{"2026-01-03", "2026-01-01", "invalid", "unknown_time"},
	} {
		body := observationForProject(t, strings.Replace(memExport, tc.from, tc.to, 1), t.TempDir())
		out, code, left := memCommand(t, "unused", "--source", "mem", "--space", "private-space", "--json", "--retro", report, "--gap", "1", loopInput(t, body))
		var r struct{ Cases []map[string]any }
		if code != 0 || left != 6 || json.Unmarshal([]byte(out), &r) != nil || len(r.Cases) != 1 {
			t.Error(tc, code, left)
			continue
		}
		c := r.Cases[0]
		if c["time_source"] != tc.status || c["project_match"] != "space_only" || c["window"] != tc.window {
			t.Error(tc, c)
		}
	}
}

func TestLoopMemStdin(t *testing.T) {
	project := t.TempDir()
	body := observationForProject(t, memExport, project)
	args := []string{"--source", "mem", "--space", "private-space", "--project", project, "-"}
	out, code, left := memCommand(t, body, args...)
	if code != 0 || left != 0 || strings.Contains(out, project) || !strings.Contains(out, "project_path") || !strings.Contains(out, "message_timestamp") {
		t.Error(out, code, left)
	}
	out, code, _ = memCommand(t, body, append(args, "--json")...)
	if code != 0 || !json.Valid([]byte(out)) || !strings.Contains(out, `"project_match":"project_path"`) || strings.Contains(out, project) {
		t.Error(out, code)
	}
	refuse := func(input string, unread bool, args ...string) {
		t.Helper()
		out, code, left := memCommand(t, input, append([]string{"--json"}, args...)...)
		if code != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` || unread && left != len(input) {
			t.Error(out, code, left)
		}
	}
	refuse(body, true, args[:len(args)-1]...)
	refuse(body, true, append(args, "-")...)
	refuse(body, true, append(args, "file")...)
	refuse(body, true, "--source", "omp", "--project", project, "-")
	refuse(body, true, "--source", "mem", "-")
	for _, bad := range []string{"", "{", body + body, strings.Replace(body, "project_path", "label", 1), strings.Replace(body, `"message_count":2`, `"message_count":3`, 1), strings.Replace(body, `"index":1`, `"index":2`, 1)} {
		refuse(bad, false, args...)
	}
	padded := body + strings.Repeat(" ", (32<<20)-len(body))
	refuse(padded, false, append(args, "--retro", followFile(t, followFixture()), "--gap", "1")...)
}
