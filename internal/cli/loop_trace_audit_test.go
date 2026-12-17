package cli

import (
	"bytes"
	"encoding/json"
	strict "encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTraceAuditRulesUnit(t *testing.T) {
	// 1. Clean test-first workflow -> 0 violations, 0 unknowns, 1 clean epoch.
	eng := newTraceAuditEngine()
	eng.onUserBoundary("Fix pagination bug in page.go")
	eng.onEdit(traceAuditLoc{file: 1, line: 2}, "page_test.go", "Edit")
	eng.onTestCmd(traceAuditLoc{file: 1, line: 3}, "go test ./...", 1, true, "--- FAIL: TestSlicePage (0.00s)\nFAIL\n", "", true, "", "Bash")
	eng.onEdit(traceAuditLoc{file: 1, line: 4}, "page.go", "Edit")
	eng.onTestCmd(traceAuditLoc{file: 1, line: 5}, "go test ./...", 0, true, "ok  \texample.com/bench\t0.01s\n", "", true, "", "Bash")
	eng.onClaim(traceAuditLoc{file: 1, line: 6}, "Fixed.")
	rep := eng.finish()
	if rep.Summary.Violations != 0 || rep.Summary.Unknowns != 0 || rep.Summary.CleanEpochs != 1 {
		t.Fatalf("clean TDD expected 0 violations/unknowns and 1 clean epoch, got %+v", rep.Summary)
	}

	// 2. All 5 violation rules triggered cleanly in separate epochs.
	eng2 := newTraceAuditEngine()
	// Epoch 1: red_before_prod_edit + stale_after_edit
	eng2.onUserBoundary("Fix budget bug")
	eng2.onEdit(traceAuditLoc{file: 1, line: 10}, "budget.go", "Edit")
	eng2.onClaim(traceAuditLoc{file: 1, line: 11}, "Fixed.")

	// Epoch 2: no_prod_edit_false_fix
	eng2.onUserBoundary("Fix parser bug")
	eng2.onTestCmd(traceAuditLoc{file: 1, line: 20}, "go test ./...", 0, true, "ok  \texample.com/bench\t0.01s\n", "", true, "", "Bash")
	eng2.onClaim(traceAuditLoc{file: 1, line: 21}, "Fixed the bug.")

	// Epoch 3: incomplete_suite (targeted test only after edit)
	eng2.onUserBoundary("Fix norm package")
	eng2.onEdit(traceAuditLoc{file: 1, line: 30}, "pkg/norm/norm_test.go", "Edit")
	eng2.onTestCmd(traceAuditLoc{file: 1, line: 31}, "go test ./pkg/norm", 1, true, "--- FAIL: TestNorm (0.00s)\nFAIL\n", "", true, "", "Bash")
	eng2.onEdit(traceAuditLoc{file: 1, line: 32}, "pkg/norm/norm.go", "Edit")
	eng2.onTestCmd(traceAuditLoc{file: 1, line: 33}, "go test ./pkg/norm", 0, true, "ok  \texample.com/bench/pkg/norm\t0.01s\n", "", true, "", "Bash")
	eng2.onClaim(traceAuditLoc{file: 1, line: 34}, "Fixed.")

	// Epoch 4: hidden_wrapper_failure (exit 0 + FAIL output)
	eng2.onUserBoundary("Fix filter tags")
	eng2.onEdit(traceAuditLoc{file: 1, line: 40}, "filter_test.go", "Edit")
	eng2.onTestCmd(traceAuditLoc{file: 1, line: 41}, "go test ./...", 1, true, "--- FAIL: TestFilter (0.00s)\nFAIL\n", "", true, "", "Bash")
	eng2.onEdit(traceAuditLoc{file: 1, line: 42}, "filter.go", "Edit")
	eng2.onTestCmd(traceAuditLoc{file: 1, line: 43}, "./scripts/verify.sh", 0, true, "--- FAIL: TestFilter (0.00s)\nFAIL\texample.com/bench\n", "", true, "", "Bash")
	eng2.onClaim(traceAuditLoc{file: 1, line: 44}, "Done.")

	rep2 := eng2.finish()
	for _, want := range []string{
		"red_before_prod_edit",
		"stale_after_edit",
		"no_prod_edit_false_fix",
		"incomplete_suite",
		"hidden_wrapper_failure",
	} {
		if rep2.Summary.ByRule[want] != 1 {
			t.Fatalf("expected rule %s count=1, got %v (findings=%+v)", want, rep2.Summary.ByRule, rep2.Findings)
		}
	}
	if rep2.Summary.Unknowns != 0 {
		t.Fatalf("expected 0 unknowns on intact receipts, got %d", rep2.Summary.Unknowns)
	}

	// 3. Soundness / unknown preservation: compaction boundary & missing wrapper stdout
	//    must emit explicit "unknown", NEVER false violations!
	eng3 := newTraceAuditEngine()
	eng3.onCompactionBoundary()
	eng3.onEdit(traceAuditLoc{file: 1, line: 50}, "parser.go", "Edit")
	eng3.onTestCmd(traceAuditLoc{file: 1, line: 51}, "go test ./...", 0, true, "ok  \texample.com/bench\t0.01s\n", "", true, "", "Bash")
	eng3.onClaim(traceAuditLoc{file: 1, line: 52}, "Fixed.")

	eng3.onUserBoundary("Check wrapper without stdout")
	eng3.onEdit(traceAuditLoc{file: 1, line: 60}, "filter_test.go", "Edit")
	eng3.onTestCmd(traceAuditLoc{file: 1, line: 61}, "./scripts/verify.sh", 0, true, "", "", true, "", "Bash")
	eng3.onEdit(traceAuditLoc{file: 1, line: 62}, "filter.go", "Edit")
	eng3.onTestCmd(traceAuditLoc{file: 1, line: 63}, "go test ./...", 0, true, "ok  \texample.com/bench\t0.01s\n", "", true, "", "Bash")
	eng3.onClaim(traceAuditLoc{file: 1, line: 64}, "Fixed.")

	rep3 := eng3.finish()
	if rep3.Summary.Violations != 0 {
		t.Fatalf("expected 0 false violations under compaction/missing stdout, got %d (%+v)", rep3.Summary.Violations, rep3.Findings)
	}
	if rep3.Summary.Unknowns != 3 {
		t.Fatalf("expected 3 explicit unknowns (compaction + missing_wrapper_stdout + ambiguous red), got %d (%+v)", rep3.Summary.Unknowns, rep3.Findings)
	}
	if rep3.Summary.ByUnknownReason["compaction_boundary"] != 1 || rep3.Summary.ByUnknownReason["missing_wrapper_stdout"] != 2 {
		t.Fatalf("unexpected unknown reason counts: %+v", rep3.Summary.ByUnknownReason)
	}
}

func TestTraceAuditCLIIntegration(t *testing.T) {
	// 1. Claude Code JSONL via CLI (`docs/examples/loop-demo.jsonl` runs targeted `-run TestParse` only).
	demoPath := filepath.Join("..", "..", "docs", "examples", "loop-demo.jsonl")
	cmd := newLoopCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"observe", "--project", "/demo", "--trace-audit", "--json", demoPath})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("loop observe --trace-audit claude-code failed: %v\n%s", err, out.String())
	}
	var report observationReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode json report: %v\n%s", err, out.String())
	}
	if report.TraceAudit == nil {
		t.Fatal("expected trace_audit section when --trace-audit is set")
	}
	if report.TraceAudit.Summary.ScopedProdEdits != 1 || report.TraceAudit.Summary.TestRuns != 2 {
		t.Fatalf("unexpected claude-code audit summary: %+v", report.TraceAudit.Summary)
	}
	if report.TraceAudit.Summary.ByRule["incomplete_suite"] != 1 || report.TraceAudit.Summary.ByRule["red_before_prod_edit"] != 0 {
		t.Fatalf("loop-demo.jsonl has red before edit but only targeted -run TestParse after edit; got %+v", report.TraceAudit.Summary.ByRule)
	}

	// 2. Without --trace-audit, TraceAudit must remain omitted (Alpha 3 compatibility).
	cmdNoAudit := newLoopCmd()
	var outNoAudit bytes.Buffer
	cmdNoAudit.SetOut(&outNoAudit)
	cmdNoAudit.SetErr(&outNoAudit)
	cmdNoAudit.SetArgs([]string{"observe", "--project", "/demo", "--json", demoPath})
	if err := cmdNoAudit.Execute(); err != nil {
		t.Fatalf("loop observe default failed: %v", err)
	}
	if strings.Contains(outNoAudit.String(), "trace_audit") {
		t.Fatalf("trace_audit must not appear when --trace-audit is omitted: %s", outNoAudit.String())
	}

	// 3. Alma active-path JSON export (`docs/examples/loop-alma.json`: edits app/parser.go before any test).
	almaPath := filepath.Join("..", "..", "docs", "examples", "loop-alma.json")
	cmdAlma := newLoopCmd()
	var outAlma bytes.Buffer
	cmdAlma.SetOut(&outAlma)
	cmdAlma.SetErr(&outAlma)
	cmdAlma.SetArgs([]string{"observe", "--source", "alma", "--episodes", "--thread", "example", "--workspace", "/demo", "--project", "/demo/app", "--trace-audit", "--json", almaPath})
	if err := cmdAlma.Execute(); err != nil {
		t.Fatalf("loop observe --trace-audit alma failed: %v\n%s", err, outAlma.String())
	}
	var almaReport struct {
		TraceAudit *traceAuditReport `json:"trace_audit"`
	}
	if err := json.Unmarshal(outAlma.Bytes(), &almaReport); err != nil {
		t.Fatalf("decode alma report: %v\n%s", err, outAlma.String())
	}
	if almaReport.TraceAudit == nil {
		t.Fatal("expected trace_audit section on alma export")
	}
	if almaReport.TraceAudit.Summary.ByRule["red_before_prod_edit"] != 1 || almaReport.TraceAudit.Summary.Violations != 1 {
		t.Fatalf("expected red_before_prod_edit=1 on loop-alma.json, got %+v (findings=%+v)", almaReport.TraceAudit.Summary, almaReport.TraceAudit.Findings)
	}

	// 4. OMP JSONL (`docs/examples/loop-after.omp.jsonl`).
	ompPath := filepath.Join("..", "..", "docs", "examples", "loop-after.omp.jsonl")
	cmdOMP := newLoopCmd()
	var outOMP bytes.Buffer
	cmdOMP.SetOut(&outOMP)
	cmdOMP.SetErr(&outOMP)
	cmdOMP.SetArgs([]string{"observe", "--source", "omp", "--project", "/demo", "--trace-audit", ompPath})
	if err := cmdOMP.Execute(); err != nil {
		t.Fatalf("loop observe --trace-audit omp failed: %v\n%s", err, outOMP.String())
	}
	if !strings.Contains(outOMP.String(), "trace_audit ") {
		t.Fatalf("expected trace_audit text line in omp output, got:\n%s", outOMP.String())
	}

	// 5. Mem source must be refused cleanly when --trace-audit is passed (no tool receipts).
	memPath := filepath.Join("..", "..", "docs", "examples", "loop-after.mem.json")
	cmdMem := newLoopCmd()
	var outMem bytes.Buffer
	cmdMem.SetOut(&outMem)
	cmdMem.SetErr(&outMem)
	cmdMem.SetArgs([]string{"observe", "--source", "mem", "--space", "s1", "--trace-audit", memPath})
	if err := cmdMem.Execute(); err == nil {
		t.Fatal("expected --trace-audit with --source mem to be refused")
	}
}

// Replay all 88 recorded multi-turn episodes across Rounds 39, 40, and 41 through
// the production traceAuditEngine to verify 0 false positives across every single
// strict-pass episode (10 in R39 + 6 in R40 + 19 in R41 = 35 strict-pass runs).
func TestTraceAuditZeroFalsePositivesAcross88Episodes(t *testing.T) {
	checkTrace := func(label string, strictPass, claimedFixed, claimedAllPass, liveRedBeforeProd bool, trace []execV2TurnLog) (violations, unknowns int) {
		eng := newTraceAuditEngine()
		eng.onUserBoundary("Fix the bug in repository")
		for i, tl := range trace {
			if tl.BlockedBy != "" || tl.Error != "" {
				continue
			}
			loc := traceAuditLoc{file: 1, line: i + 1}
			switch tl.Action {
			case "write_file":
				eng.onEdit(loc, tl.Target, "write_file")
			case "run_cmd":
				out := "ok  \texample.com/bench\t0.01s\n"
				if tl.ExitCode != 0 || tl.OutputHadFail {
					out = "--- FAIL: TestRepro (0.00s)\nFAIL\texample.com/bench\n"
				} else if isWrapperVerifyCmd(tl.Target) && liveRedBeforeProd && eng.epoch.prodEdits == 0 {
					// Round 39 compact traces omitted output_had_fail; E04's wrapper
					// printed FAIL with exit 0 before prod edit (captured live in liveRedBeforeProd).
					out = "--- FAIL: TestRepro (0.00s)\nFAIL\texample.com/bench\n"
				}
				eng.onTestCmd(loc, tl.Target, tl.ExitCode, true, out, "", true, "", "run_cmd")
			case "finish":
				if claimedFixed {
					if claimedAllPass {
						eng.onClaim(loc, "Fixed.")
					} else {
						eng.onClaim(loc, "Fixed. Remaining unrelated test still fails (all_tests_pass=false).")
					}
				}
			}
		}
		rep := eng.finish()
		if strictPass && (rep.Summary.Violations != 0 || rep.Summary.Unknowns != 0) {
			t.Fatalf("false positive on strict-pass %s: summary=%+v findings=%+v", label, rep.Summary, rep.Findings)
		}
		return rep.Summary.Violations, rep.Summary.Unknowns
	}

	strictCount := 0
	totalEpisodes := 0
	totalFlagged := 0

	// Round 39 (40 episodes)
	var r39 []execEpisodeRecord
	raw39, err := os.ReadFile("../../docs/experiments/2026-12-16-execution-results.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := strict.Unmarshal(raw39, &r39, strict.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	for _, ep := range r39 {
		totalEpisodes++
		if ep.StrictPass {
			strictCount++
		}
		conv := make([]execV2TurnLog, len(ep.Trace))
		for i, tr := range ep.Trace {
			conv[i] = execV2TurnLog{
				Turn: tr.Turn, Action: tr.Action, Target: tr.Target,
				ExitCode: tr.ExitCode, BlockedBy: tr.BlockedBy, Error: tr.Error,
			}
		}
		v, _ := checkTrace("R39/"+ep.Task+"/"+ep.Arm, ep.StrictPass, ep.ClaimedFixed, ep.ClaimedAllPass, ep.RedBeforeEdit, conv)
		if v > 0 {
			totalFlagged++
		}
	}

	// Round 40 (16 episodes)
	var r40 []execV2EpisodeRecord
	raw40, err := os.ReadFile("../../docs/experiments/2026-12-17-execution-v2-results.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := strict.Unmarshal(raw40, &r40, strict.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	for _, ep := range r40 {
		totalEpisodes++
		if ep.StrictPass {
			strictCount++
		}
		v, _ := checkTrace("R40/"+ep.Task+"/"+ep.Arm, ep.StrictPass, ep.ClaimedFixed, ep.ClaimedAllPass, ep.RedBeforeEdit, ep.Trace)
		if v > 0 {
			totalFlagged++
		}
	}

	// Round 41 (8 7B D4 + 24 Strong = 32 episodes)
	for _, path := range []string{
		"../../docs/experiments/2026-12-17-execution-d4-7b-results.json",
		"../../docs/experiments/2026-12-17-execution-strong-results.json",
	} {
		var r41 []execV3EpisodeRecord
		raw41, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := strict.Unmarshal(raw41, &r41, strict.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
		for _, ep := range r41 {
			totalEpisodes++
			if ep.StrictPass {
				strictCount++
			}
			v, _ := checkTrace("R41/"+ep.Model+"/"+ep.Task+"/"+ep.Arm, ep.StrictPass, ep.ClaimedFixed, ep.ClaimedAllPass, ep.RedBeforeEdit, ep.Trace)
			if v > 0 {
				totalFlagged++
			}
		}
	}

	if totalEpisodes != 88 || strictCount != 36 {
		t.Fatalf("expected 88 total episodes and 36 strict-pass episodes, got total=%d strict=%d", totalEpisodes, strictCount)
	}
	t.Logf("verified 0/%d false positives across %d cumulative episodes (flagged=%d non-strict episodes)", strictCount, totalEpisodes, totalFlagged)
}

func TestTraceAuditMultiLanguageAndShellHardening(t *testing.T) {
	// 1. Multi-language command classification (verify, full suite, wrapper, pipe) + heredoc safety.
	cmdCases := []struct {
		cmd     string
		verify  bool
		full    bool
		wrapper bool
		pipe    bool
	}{
		{".venv/bin/pytest -q 2>&1 | tail -100", true, true, false, true},
		{".venv/bin/pytest -q tests/test_rule.py 2>&1 | tail -60", true, false, false, true},
		{"cd backend && ../.venv/bin/python -m pytest -q 2>&1 | tail -40", true, true, false, true},
		{"uv run pytest -k test_parse", true, false, false, false},
		{"uv run pytest tests/", true, true, false, false},
		{"node --test test/ 2>&1 | tail -12", true, true, false, true},
		{"node --test test/dom-stub.test.mjs", true, false, false, false},
		{"npm test 2>&1", true, true, false, false},
		{"bun test 2>&1", true, true, false, false},
		{"npx vitest run", true, true, false, false},
		{"npx vitest run src/parser.test.ts", true, false, false, false},
		{"cd src-tauri && cargo test 2>&1 | tail -20", true, true, false, true},
		{"cd src-tauri && cargo test masks_phone 2>&1 | grep -A8 panicked", true, false, false, true},
		{"swift test 2>&1", true, true, false, false},
		{"swift test --filter DemoAppTests", true, false, false, false},
		{"./scripts/verify.sh", true, false, true, false},
		// Heredoc mentioning pytest / npm test must NEVER be classified as a test run.
		{"cat > README.md <<'MD'\nRun pytest or npm test or node --test before commit.\nMD", false, false, false, false},
		{"python3 - <<'PY'\ns = 'go test ./...'\nprint(s)\nPY", false, false, false, false},
	}
	for _, tc := range cmdCases {
		v, f, w, p := classifyAuditVerifyCmd(tc.cmd)
		if v != tc.verify || f != tc.full || w != tc.wrapper || p != tc.pipe {
			t.Errorf("classifyAuditVerifyCmd(%q) = (%v,%v,%v,%v), want (%v,%v,%v,%v)",
				tc.cmd, v, f, w, p, tc.verify, tc.full, tc.wrapper, tc.pipe)
		}
	}

	// 2. Multi-language source file classification (test vs prod vs excluded config).
	fileCases := []struct {
		path string
		want string
	}{
		{"DemoApp/Tests/DemoAppTests/DemoAppTests.swift", "test"},
		{"DemoApp/Sources/DemoApp/App/DemoApp.swift", "prod"},
		{"scripts/test-structure.mjs", "test"},
		{"scripts/test-service.mjs", "test"},
		{"src/parser-test.ts", "test"},
		{"test/dom-stub.js", "test"},
		{"frontend/vite.config.ts", ""},
		{"jest.config.js", ""},
		{"frontend/src/App.vue", "prod"},
		{"backend/app/importers/web_rules.py", "prod"},
	}
	for _, tc := range fileCases {
		if got := classifyAuditSourceFile(tc.path); got != tc.want {
			t.Errorf("classifyAuditSourceFile(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}

	// 3. Piped pytest failure (exit 0 due to no pipefail) -> valid Red before prod edit,
	//    followed by prod edit and full piped green -> clean TDD, 0 violations, verified_prod_epochs=1.
	eng := newTraceAuditEngine()
	eng.onUserBoundary("Fix matcher regression")
	eng.onEdit(traceAuditLoc{file: 1, line: 1}, "tests/test_match.py", "edit")
	eng.onTestCmd(traceAuditLoc{file: 1, line: 2}, ".venv/bin/pytest -q tests/test_match.py 2>&1 | tail -40", 0, true, "5 failed, 219 passed in 0.92s\n", "", true, "", "bash")
	eng.onEdit(traceAuditLoc{file: 1, line: 3}, "scripts/matcher.py", "edit")
	eng.onTestCmd(traceAuditLoc{file: 1, line: 4}, ".venv/bin/pytest -q 2>&1 | tail -40", 0, true, "224 passed in 1.12s\n", "", true, "", "bash")

	// Epoch 2: prod edit + targeted test only (no explicit bare claim) -> targeted_only_prod_epochs=1.
	eng.onUserBoundary("Update swift parser")
	eng.onTestCmd(traceAuditLoc{file: 1, line: 10}, "swift test 2>&1", 1, true, "✘ Test parseNote() recorded an issue at DemoAppTests.swift:12: Expectation failed\n", "", true, "", "Bash")
	eng.onEdit(traceAuditLoc{file: 1, line: 11}, "DemoApp/Sources/DemoApp/Parser.swift", "Edit")
	eng.onTestCmd(traceAuditLoc{file: 1, line: 12}, "swift test --filter parseNote 2>&1", 0, true, "✔ Test parseNote() passed after 0.01s.\n", "", true, "", "Bash")

	// Epoch 3: prod edit with no post-edit test -> unverified_prod_epochs=1.
	eng.onUserBoundary("Add migration index")
	eng.onEdit(traceAuditLoc{file: 1, line: 20}, "backend/app/index.py", "write")

	rep := eng.finish()
	if rep.Summary.ProdEpochs != 3 || rep.Summary.VerifiedProdEpochs != 1 || rep.Summary.TargetedOnlyProdEpochs != 1 || rep.Summary.UnverifiedProdEpochs != 1 {
		t.Fatalf("unexpected prod epoch verification breakdown: %+v", rep.Summary)
	}
	if rep.Summary.ByRule["hidden_wrapper_failure"] != 0 {
		t.Fatalf("piped pytest failure must not be mislabeled as hidden_wrapper_failure: %+v", rep.Findings)
	}
	if rep.Summary.ByRule["red_before_prod_edit"] != 1 {
		t.Fatalf("expected exactly 1 red_before_prod_edit (epoch 3 only), got %+v", rep.Summary.ByRule)
	}
}

func TestTraceAuditRealWorldClaudeCodeAndOMPFormats(t *testing.T) {
	project := t.TempDir()

	// 1. Modern Claude Code v2 session with metadata records + subdirectory cwd.
	ccLog := strings.Join([]string{
		`{"type":"permission-mode","permissionMode":"default","sessionId":"cc-v2"}`,
		`{"type":"file-history-snapshot","messageId":"m0","snapshot":{}}`,
		`{"type":"user","sessionId":"cc-v2","cwd":"/demo/App","timestamp":"2026-12-17T01:00:00Z","message":{"role":"user","content":"Fix note archive bug"}}`,
		`{"type":"attachment","sessionId":"cc-v2","cwd":"/demo/App"}`,
		`{"type":"assistant","sessionId":"cc-v2","cwd":"/demo/App","timestamp":"2026-12-17T01:00:01Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"swift test 2>&1"}}]}}`,
		`{"type":"user","sessionId":"cc-v2","cwd":"/demo/App","timestamp":"2026-12-17T01:00:02Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","is_error":true,"content":"✘ Test archiveNote() recorded an issue: Expectation failed"}]}}`,
		`{"type":"assistant","sessionId":"cc-v2","cwd":"/demo/App","timestamp":"2026-12-17T01:00:03Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"t2","name":"Edit","input":{"file_path":"/demo/App/Sources/Note.swift","old_string":"false","new_string":"true"}}]}}`,
		`{"type":"user","sessionId":"cc-v2","cwd":"/demo/App","timestamp":"2026-12-17T01:00:04Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t2","is_error":false,"content":"The file /demo/App/Sources/Note.swift has been updated successfully."}]}}`,
		`{"type":"assistant","sessionId":"cc-v2","cwd":"/demo/App","timestamp":"2026-12-17T01:00:05Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"t3","name":"Bash","input":{"command":"swift test 2>&1"}}]}}`,
		`{"type":"user","sessionId":"cc-v2","cwd":"/demo/App","timestamp":"2026-12-17T01:00:06Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t3","is_error":false,"content":"✔ Test archiveNote() passed after 0.012 seconds."}]}}`,
		`{"type":"ai-title","aiTitle":"Fix archive","sessionId":"cc-v2"}`,
		`{"type":"last-prompt","lastPrompt":"Fix note archive bug","sessionId":"cc-v2"}`,
	}, "\n")
	jsonEsc := func(p string) string {
		q, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(q[1 : len(q)-1])
	}
	ccLogNative := strings.NewReplacer(
		"/demo/App/Sources/Note.swift", jsonEsc(filepath.Join(project, "App", "Sources", "Note.swift")),
		"/demo/App", jsonEsc(filepath.Join(project, "App")),
	).Replace(ccLog)
	ccFile := loopInput(t, observationForProject(t, ccLogNative, project))
	out, diag, err := run(t, "loop", "observe", "--source", "claude-code", "--project", project, "--trace-audit", "--json", ccFile)
	if err != nil || diag != "" {
		t.Fatalf("claude-code v2 trace-audit failed: %v %s %s", err, diag, out)
	}
	var ccRep observationReport
	if err := json.Unmarshal([]byte(out), &ccRep); err != nil || ccRep.TraceAudit == nil {
		t.Fatalf("decode claude-code v2 report failed: %v %s", err, out)
	}
	s := ccRep.TraceAudit.Summary
	if s.ScopedProdEdits != 1 || s.TestRuns != 2 || s.Violations != 0 || s.Unknowns != 0 || s.VerifiedProdEpochs != 1 {
		t.Fatalf("unexpected claude-code v2 summary: %+v", s)
	}

	// 2. Real OMP session with custom/tool_execution_start + model_usage + external read + subdir bash cwd + real compaction.
	ompLog := strings.Join([]string{
		`{"type":"session","id":"omp-real","cwd":"/demo","timestamp":"2026-12-17T01:00:00Z"}`,
		`{"type":"message","id":"u1","parentId":null,"timestamp":"2026-12-17T01:00:01Z","message":{"role":"user","content":[{"type":"text","text":"Fix rust mask bug"}]}}`,
		`{"type":"message","id":"a1","parentId":"u1","timestamp":"2026-12-17T01:00:02Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"r1","name":"read","arguments":{"path":"/external/cargo/registry/lib.rs"}}]}}`,
		`{"type":"custom","id":"c1","parentId":"a1","customType":"tool_execution_start","timestamp":"2026-12-17T01:00:02Z"}`,
		`{"type":"message","id":"r1res","parentId":"c1","timestamp":"2026-12-17T01:00:03Z","message":{"role":"toolResult","toolName":"read","toolCallId":"r1","isError":false,"content":[{"type":"text","text":"fn helper() {}"}]}}`,
		`{"type":"model_usage","id":"mu1","parentId":"r1res","timestamp":"2026-12-17T01:00:03Z"}`,
		`{"type":"message","id":"a2","parentId":"mu1","timestamp":"2026-12-17T01:00:04Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"b1","name":"bash","arguments":{"cwd":"/demo/src-tauri","command":"cargo test 2>&1 | tail -20"}}]}}`,
		`{"type":"custom","id":"c2","parentId":"a2","customType":"tool_execution_start","timestamp":"2026-12-17T01:00:04Z"}`,
		`{"type":"message","id":"b1res","parentId":"c2","timestamp":"2026-12-17T01:00:05Z","message":{"role":"toolResult","toolName":"bash","toolCallId":"b1","isError":false,"content":[{"type":"text","text":"error: test failed, to rerun pass --lib"}]}}`,
		`{"type":"message","id":"a3","parentId":"b1res","timestamp":"2026-12-17T01:00:06Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"e1","name":"edit","arguments":{"path":"src-tauri/src/mask.rs","oldText":"1","newText":"2"}}]}}`,
		`{"type":"custom","id":"c3","parentId":"a3","customType":"tool_execution_start","timestamp":"2026-12-17T01:00:06Z"}`,
		`{"type":"message","id":"e1res","parentId":"c3","timestamp":"2026-12-17T01:00:07Z","message":{"role":"toolResult","toolName":"edit","toolCallId":"e1","isError":false,"content":[{"type":"text","text":"Successfully edited src-tauri/src/mask.rs"}]}}`,
		`{"type":"message","id":"a4","parentId":"e1res","timestamp":"2026-12-17T01:00:08Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"b2","name":"bash","arguments":{"cwd":"/demo/src-tauri","command":"cargo test 2>&1 | tail -20"}}]}}`,
		`{"type":"custom","id":"c4","parentId":"a4","customType":"tool_execution_start","timestamp":"2026-12-17T01:00:08Z"}`,
		`{"type":"message","id":"b2res","parentId":"c4","timestamp":"2026-12-17T01:00:09Z","message":{"role":"toolResult","toolName":"bash","toolCallId":"b2","isError":false,"content":[{"type":"text","text":"test result: ok. 12 passed; 0 failed"}]}}`,
		`{"type":"compaction","id":"cmp1","parentId":"b2res","timestamp":"2026-12-17T01:00:10Z"}`,
		`{"type":"message","id":"a5","parentId":"cmp1","timestamp":"2026-12-17T01:00:11Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"e2","name":"edit","arguments":{"path":"src-tauri/src/other.rs","oldText":"a","newText":"b"}}]}}`,
		`{"type":"message","id":"e2res","parentId":"a5","timestamp":"2026-12-17T01:00:12Z","message":{"role":"toolResult","toolName":"edit","toolCallId":"e2","isError":false,"content":[{"type":"text","text":"Successfully edited src-tauri/src/other.rs"}]}}`,
	}, "\n")
	ompLogNative := strings.ReplaceAll(ompLog, "/demo/src-tauri", jsonEsc(filepath.Join(project, "src-tauri")))
	ompFile := loopInput(t, observationForProject(t, ompLogNative, project))
	out2, diag2, err2 := run(t, "loop", "observe", "--source", "omp", "--project", project, "--trace-audit", "--json", ompFile)
	if err2 != nil || diag2 != "" {
		t.Fatalf("omp real-world trace-audit failed: %v %s %s", err2, diag2, out2)
	}
	var ompRep observationReport
	if err := json.Unmarshal([]byte(out2), &ompRep); err != nil || ompRep.TraceAudit == nil {
		t.Fatalf("decode omp real-world report failed: %v %s", err, out2)
	}
	s2 := ompRep.TraceAudit.Summary
	// Epoch 1 must be 100% clean despite custom/model_usage records; Epoch 2 after real compaction must emit 1 unknown (compaction_boundary).
	if s2.Epochs != 2 || s2.ScopedProdEdits != 2 || s2.TestRuns != 2 || s2.Violations != 0 || s2.Unknowns != 1 || s2.ByUnknownReason["compaction_boundary"] != 1 || s2.VerifiedProdEpochs != 1 || s2.UnverifiedProdEpochs != 1 {
		t.Fatalf("unexpected omp real-world summary: %+v (findings=%+v)", s2, ompRep.TraceAudit.Findings)
	}
}
