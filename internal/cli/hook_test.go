package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runHookCmd(t *testing.T, stdin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := NewRootCmd()
	var out, errBuf bytes.Buffer
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	cmd.SetErr(&errBuf)
	cmd.SetArgs(append([]string{"hook"}, args...))
	code := exitStatus(&errBuf, cmd.Execute())
	return out.String(), errBuf.String(), code
}

func TestHookCheckCleanTDDSilentAndCircuitBreaker(t *testing.T) {
	project := t.TempDir()
	stateFile := filepath.Join(t.TempDir(), "state.json")

	// 1. Clean TDD flow (piped pytest Red -> prod edit -> full pytest Green -> stop): 0 blocks!
	redPayload := `{"session_id":"s1","cwd":` + jsonQuote(project) + `,"tool_name":"Bash","tool_input":{"command":".venv/bin/pytest -q tests/test_parse.py 2>&1 | tail -40"},"tool_response":{"stdout":"5 failed, 219 passed in 0.92s\n","exit_code":0}}`
	out, _, code := runHookCmd(t, redPayload, "check", "--event", "post-tool", "--state", stateFile, "--project", project, "--json")
	if code != 0 || !strings.Contains(out, `"decision":"allow"`) {
		t.Fatalf("post-tool Red failed: code=%d out=%s", code, out)
	}

	preProd := `{"session_id":"s1","cwd":` + jsonQuote(project) + `,"tool_name":"Edit","tool_input":{"file_path":` + jsonQuote(filepath.Join(project, "scripts/parse.py")) + `}}`
	out, _, code = runHookCmd(t, preProd, "check", "--event", "pre-tool", "--state", stateFile, "--project", project, "--json")
	if code != 0 || !strings.Contains(out, `"decision":"allow"`) {
		t.Fatalf("compliant pre-tool after Red must be silent allow: code=%d out=%s", code, out)
	}

	postProd := `{"session_id":"s1","cwd":` + jsonQuote(project) + `,"tool_name":"Edit","tool_input":{"file_path":` + jsonQuote(filepath.Join(project, "scripts/parse.py")) + `},"tool_response":{"exit_code":0}}`
	_, _, code = runHookCmd(t, postProd, "check", "--event", "post-tool", "--state", stateFile, "--project", project, "--json")
	if code != 0 {
		t.Fatalf("post-tool edit expected code 0, got %d", code)
	}

	// Stop before post-edit test -> blocked (stale_after_edit).
	stopPayload := `{"session_id":"s1","cwd":` + jsonQuote(project) + `}`
	out, _, code = runHookCmd(t, stopPayload, "check", "--event", "stop", "--state", stateFile, "--project", project, "--json")
	if code != 2 || !strings.Contains(out, `"rule":"stale_after_edit"`) {
		t.Fatalf("expected stale_after_edit block on stop, got code=%d out=%s", code, out)
	}

	// Targeted test only -> stop blocked (incomplete_suite).
	tgtPayload := `{"session_id":"s1","cwd":` + jsonQuote(project) + `,"tool_name":"Bash","tool_input":{"command":".venv/bin/pytest -q tests/test_parse.py"},"tool_response":{"stdout":"10 passed in 0.1s\n","exit_code":0}}`
	_, _, _ = runHookCmd(t, tgtPayload, "check", "--event", "post-tool", "--state", stateFile, "--project", project, "--json")
	out, _, code = runHookCmd(t, stopPayload, "check", "--event", "stop", "--state", stateFile, "--project", project, "--json")
	if code != 2 || !strings.Contains(out, `"rule":"incomplete_suite"`) {
		t.Fatalf("expected incomplete_suite block on stop, got code=%d out=%s", code, out)
	}

	// Full suite green -> stop silent allow!
	fullPayload := `{"session_id":"s1","cwd":` + jsonQuote(project) + `,"tool_name":"Bash","tool_input":{"command":".venv/bin/pytest -q 2>&1 | tail -40"},"tool_response":{"stdout":"224 passed in 1.1s\n","exit_code":0}}`
	_, _, _ = runHookCmd(t, fullPayload, "check", "--event", "post-tool", "--state", stateFile, "--project", project, "--json")
	out, _, code = runHookCmd(t, stopPayload, "check", "--event", "stop", "--state", stateFile, "--project", project, "--json")
	if code != 0 || !strings.Contains(out, `"decision":"allow"`) {
		t.Fatalf("compliant stop after full green must allow: code=%d out=%s", code, out)
	}

	// 2. Fresh session: D4 circuit breaker blocks twice on red_before_prod_edit, then trips on 3rd attempt.
	state2 := filepath.Join(t.TempDir(), "state2.json")
	// Test file & config file edits must NEVER be blocked.
	for _, nonProd := range []string{"scripts/test-helper.mjs", "frontend/vite.config.ts", "README.md"} {
		p := `{"session_id":"s2","cwd":` + jsonQuote(project) + `,"tool_name":"Write","tool_input":{"file_path":` + jsonQuote(filepath.Join(project, nonProd)) + `}}`
		if out, _, code := runHookCmd(t, p, "check", "--event", "pre-tool", "--state", state2, "--project", project, "--json"); code != 0 {
			t.Fatalf("non-prod file %s must never be blocked: code=%d out=%s", nonProd, code, out)
		}
	}
	// Prod edit via Codex apply_patch without prior Red: blocks 1 & 2, trips breaker on 3.
	codexPatch := `{"session_id":"s2","cwd":` + jsonQuote(project) + `,"tool_name":"apply_patch","tool_input":{"input":"*** Begin Patch\n*** Update File: pkg/core.go\n@@\n*** End Patch"}}`
	for attempt := 1; attempt <= 2; attempt++ {
		out, _, code := runHookCmd(t, codexPatch, "check", "--event", "pre-tool", "--state", state2, "--project", project, "--max-blocks", "2", "--json")
		if code != 2 || !strings.Contains(out, `"rule":"red_before_prod_edit"`) {
			t.Fatalf("attempt %d expected red_before_prod_edit block, got code=%d out=%s", attempt, code, out)
		}
	}
	out, _, code = runHookCmd(t, codexPatch, "check", "--event", "pre-tool", "--state", state2, "--project", project, "--max-blocks", "2", "--json")
	if code != 0 || !strings.Contains(out, `"circuit_breaker_tripped":true`) || !strings.Contains(out, `"decision":"allow"`) {
		t.Fatalf("3rd attempt must trip D4 circuit breaker and allow: code=%d out=%s", code, out)
	}

	// 3. stop_hook_active=true must always allow to prevent recursive stop loops.
	_, _, _ = runHookCmd(t, codexPatch, "check", "--event", "post-tool", "--state", state2, "--project", project, "--json")
	activeStop := `{"session_id":"s2","cwd":` + jsonQuote(project) + `,"stop_hook_active":true}`
	out, _, code = runHookCmd(t, activeStop, "check", "--event", "stop", "--state", state2, "--project", project, "--json")
	if code != 0 || !strings.Contains(out, `"decision":"allow"`) {
		t.Fatalf("stop_hook_active=true must always allow: code=%d out=%s", code, out)
	}
}

func TestHookExportTargets(t *testing.T) {
	outDir := t.TempDir()
	for _, tc := range []struct {
		target   string
		file     string
		wantJSON bool
		needle   string
	}{
		{"claude-code", "claude-code-hooks.json", true, "PreToolUse"},
		{"codex", "codex-hooks.json", true, "apply_patch"},
		{"omp", "assay-d4-hook.mjs", false, "runAssayHook"},
	} {
		out, _, code := runHookCmd(t, "", "export", "--target", tc.target, "--out", outDir, "--binary", "/usr/local/bin/assay", "--max-blocks", "2")
		if code != 0 || !strings.Contains(out, tc.file) {
			t.Fatalf("export %s failed: code=%d out=%s", tc.target, code, out)
		}
		raw, err := os.ReadFile(filepath.Join(outDir, tc.file))
		if err != nil {
			t.Fatalf("read exported %s: %v", tc.file, err)
		}
		if tc.wantJSON && !json.Valid(raw) {
			t.Fatalf("exported %s is invalid JSON:\n%s", tc.file, string(raw))
		}
		if !strings.Contains(string(raw), tc.needle) || !strings.Contains(string(raw), "/usr/local/bin/assay") {
			t.Fatalf("exported %s missing expected content:\n%s", tc.file, string(raw))
		}
	}
	if _, _, code := runHookCmd(t, "", "export", "--target", "unknown"); code != 2 {
		t.Fatalf("invalid target expected exit 2, got %d", code)
	}
}

func TestTraceAuditCodexRolloutIntegration(t *testing.T) {
	project := t.TempDir()
	// 1. Clean TDD Codex rollout (apply_patch + exec_command + context_compacted epoch 2).
	codexLog := strings.Join([]string{
		`{"timestamp":"2026-12-17T01:00:00Z","type":"session_meta","payload":{"id":"codex-demo-1","cwd":"/demo"}}`,
		`{"timestamp":"2026-12-17T01:00:01Z","type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Fix parser bug"}]}}`,
		`{"timestamp":"2026-12-17T01:00:02Z","type":"response_item","payload":{"type":"function_call","name":"exec_command","call_id":"c1","arguments":"{\"cmd\":\"go test ./...\"}"}}`,
		`{"timestamp":"2026-12-17T01:00:03Z","type":"response_item","payload":{"type":"function_call_output","call_id":"c1","output":"Process exited with code 1\n--- FAIL: TestParse (0.00s)\nFAIL\n"}}`,
		`{"timestamp":"2026-12-17T01:00:04Z","type":"response_item","payload":{"type":"custom_tool_call","name":"apply_patch","call_id":"p1","input":"*** Begin Patch\n*** Update File: /demo/parse.go\n@@\n*** End Patch"}}`,
		`{"timestamp":"2026-12-17T01:00:05Z","type":"response_item","payload":{"type":"custom_tool_call_output","call_id":"p1","output":"Exit code: 0\nSuccess. Updated the following files:\nM /demo/parse.go"}}`,
		`{"timestamp":"2026-12-17T01:00:06Z","type":"response_item","payload":{"type":"function_call","name":"exec_command","call_id":"c2","arguments":"{\"cmd\":\"go test ./...\"}"}}`,
		`{"timestamp":"2026-12-17T01:00:07Z","type":"response_item","payload":{"type":"function_call_output","call_id":"c2","output":"Process exited with code 0\nok  \texample.com/demo\t0.01s\n"}}`,
		`{"timestamp":"2026-12-17T01:00:08Z","type":"event_msg","payload":{"type":"context_compacted"}}`,
		`{"timestamp":"2026-12-17T01:00:09Z","type":"response_item","payload":{"type":"custom_tool_call","name":"apply_patch","call_id":"p2","input":"*** Begin Patch\n*** Update File: /demo/other.go\n@@\n*** End Patch"}}`,
		`{"timestamp":"2026-12-17T01:00:10Z","type":"response_item","payload":{"type":"custom_tool_call_output","call_id":"p2","output":"Exit code: 0\nSuccess."}}`,
	}, "\n")
	codexFile := loopInput(t, observationForProject(t, codexLog, project))
	out, diag, err := run(t, "loop", "observe", "--source", "codex", "--project", project, "--trace-audit", "--json", codexFile)
	if err != nil || diag != "" {
		t.Fatalf("codex trace-audit failed: %v %s %s", err, diag, out)
	}
	var rep observationReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil || rep.TraceAudit == nil {
		t.Fatalf("decode codex report failed: %v %s", err, out)
	}
	s := rep.TraceAudit.Summary
	if s.Epochs != 2 || s.ScopedProdEdits != 2 || s.TestRuns != 2 || s.Violations != 0 || s.Unknowns != 1 || s.ByUnknownReason["compaction_boundary"] != 1 || s.VerifiedProdEpochs != 1 || s.UnverifiedProdEpochs != 1 {
		t.Fatalf("unexpected codex trace_audit summary: %+v (findings=%+v)", s, rep.TraceAudit.Findings)
	}

	// 2. Out-of-scope Codex cwd must be strictly refused with exit code 2.
	outScope := loopInput(t, strings.Replace(codexLog, `"/demo"`, `"/other-project"`, 1))
	_, _, err = run(t, "loop", "observe", "--source", "codex", "--project", project, "--trace-audit", "--json", outScope)
	if err == nil {
		t.Fatal("expected out-of-scope codex session to be refused")
	}
}
