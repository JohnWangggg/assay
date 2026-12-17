package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	strict "encoding/json/v2"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Deterministic, zero-LLM trajectory audit over scoped session logs.
// Designed from Rounds 39-41 empirical findings: checks five mechanical
// invariants (red_before_prod_edit, no_prod_edit_false_fix, stale_after_edit,
// incomplete_suite, hidden_wrapper_failure) plus false_pass_claim, while
// emitting explicit "unknown" findings whenever stdout is missing/truncated
// or evidence crosses a compaction boundary.

const traceAuditFindingLimit = 64

type traceAuditReport struct {
	Summary  traceAuditSummary   `json:"summary"`
	Findings []traceAuditFinding `json:"findings"`
	Limits   []string            `json:"limitations"`
}

type traceAuditSummary struct {
	Epochs                 int            `json:"epochs"`
	ProdEpochs             int            `json:"prod_epochs"`
	VerifiedProdEpochs     int            `json:"verified_prod_epochs"`
	TargetedOnlyProdEpochs int            `json:"targeted_only_prod_epochs"`
	UnverifiedProdEpochs   int            `json:"unverified_prod_epochs"`
	ScopedProdEdits        int            `json:"scoped_prod_edits"`
	ScopedTestEdits        int            `json:"scoped_test_edits"`
	TestRuns               int            `json:"test_runs"`
	Violations             int            `json:"violations"`
	Unknowns               int            `json:"unknowns"`
	CleanEpochs            int            `json:"clean_epochs"`
	Truncated              bool           `json:"findings_truncated,omitempty"`
	ByRule                 map[string]int `json:"by_rule,omitempty"`
	ByUnknownReason        map[string]int `json:"by_unknown_reason,omitempty"`
}

type traceAuditFinding struct {
	File     int    `json:"file"`
	Line     int    `json:"line"`
	Part     int    `json:"part,omitempty"`
	Epoch    int    `json:"epoch"`
	Rule     string `json:"rule"`
	Status   string `json:"status"` // "violation" or "unknown"
	Reason   string `json:"reason,omitempty"`
	ToolKind string `json:"tool_kind,omitempty"`
}

func (r *traceAuditReport) text() string {
	var b strings.Builder
	s := r.Summary
	fmt.Fprintf(&b, "trace_audit epochs=%d prod_epochs=%d verified=%d targeted_only=%d unverified=%d prod_edits=%d test_edits=%d test_runs=%d violations=%d unknowns=%d clean_epochs=%d",
		s.Epochs, s.ProdEpochs, s.VerifiedProdEpochs, s.TargetedOnlyProdEpochs, s.UnverifiedProdEpochs,
		s.ScopedProdEdits, s.ScopedTestEdits, s.TestRuns, s.Violations, s.Unknowns, s.CleanEpochs)
	if len(s.ByRule) > 0 {
		keys := make([]string, 0, len(s.ByRule))
		for k := range s.ByRule {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s=%d", k, s.ByRule[k]))
		}
		fmt.Fprintf(&b, " rules=[%s]", strings.Join(parts, " "))
	}
	if len(s.ByUnknownReason) > 0 {
		keys := make([]string, 0, len(s.ByUnknownReason))
		for k := range s.ByUnknownReason {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s=%d", k, s.ByUnknownReason[k]))
		}
		fmt.Fprintf(&b, " unknown_reasons=[%s]", strings.Join(parts, " "))
	}
	return b.String()
}

type traceAuditLoc struct {
	file int
	line int
	part int
}

type traceAuditEpochState struct {
	id                      int
	active                  bool
	hadActivity             bool
	compactionPreceded      bool
	prodEdits               int
	testEdits               int
	testRuns                int
	observedRedBeforeProd   bool
	ambiguousTestBeforeProd bool
	ambiguousReason         string
	flaggedRedBeforeProd    bool
	dirtySinceLastTest      bool
	dirtySinceLastFullSuite bool
	lastFullSuiteRan        bool
	lastFullSuitePassed     bool
	lastCmdExitZeroWithFail bool
	epochFindings           int
}

type traceAuditEngine struct {
	report         traceAuditReport
	epoch          traceAuditEpochState
	compactionSeen bool
	nextEpochID    int
}

func newTraceAuditEngine() *traceAuditEngine {
	return &traceAuditEngine{
		report: traceAuditReport{
			Findings: []traceAuditFinding{},
			Limits: []string{
				"heuristic_task_epochs",
				"scoped_source_files_only",
				"no_causal_benefit_inferred",
			},
		},
		nextEpochID: 1,
	}
}

func (e *traceAuditEngine) ensureEpoch() {
	if !e.epoch.active {
		e.epoch = traceAuditEpochState{
			id:                      e.nextEpochID,
			active:                  true,
			dirtySinceLastTest:      true,
			dirtySinceLastFullSuite: true,
		}
		e.nextEpochID++
	}
}

func (e *traceAuditEngine) closeEpoch() {
	if !e.epoch.active {
		return
	}
	if e.epoch.hadActivity {
		e.report.Summary.Epochs++
		if e.epoch.epochFindings == 0 {
			e.report.Summary.CleanEpochs++
		}
		if e.epoch.prodEdits > 0 {
			e.report.Summary.ProdEpochs++
			switch {
			case !e.epoch.dirtySinceLastFullSuite && e.epoch.lastFullSuiteRan && e.epoch.lastFullSuitePassed && !e.epoch.lastCmdExitZeroWithFail:
				e.report.Summary.VerifiedProdEpochs++
			case !e.epoch.dirtySinceLastTest && (e.epoch.dirtySinceLastFullSuite || !e.epoch.lastFullSuiteRan) && !e.epoch.lastCmdExitZeroWithFail:
				e.report.Summary.TargetedOnlyProdEpochs++
			default:
				e.report.Summary.UnverifiedProdEpochs++
			}
		}
	}
	e.epoch = traceAuditEpochState{}
}

func (e *traceAuditEngine) onUserBoundary(text string) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return
	}
	if approval.MatchString(trimmed) || correction.MatchString(trimmed) || recurrence.MatchString(trimmed) {
		return
	}
	e.closeEpoch()
	e.ensureEpoch()
}

func (e *traceAuditEngine) onCompactionBoundary() {
	e.compactionSeen = true
	e.closeEpoch()
	e.epoch = traceAuditEpochState{
		id:                      e.nextEpochID,
		active:                  true,
		compactionPreceded:      true,
		dirtySinceLastTest:      true,
		dirtySinceLastFullSuite: true,
	}
	e.nextEpochID++
}

func (e *traceAuditEngine) addFinding(loc traceAuditLoc, rule, status, reason, toolKind string) {
	e.epoch.epochFindings++
	if status == "violation" {
		e.report.Summary.Violations++
		if e.report.Summary.ByRule == nil {
			e.report.Summary.ByRule = map[string]int{}
		}
		e.report.Summary.ByRule[rule]++
	} else {
		e.report.Summary.Unknowns++
		if e.report.Summary.ByUnknownReason == nil {
			e.report.Summary.ByUnknownReason = map[string]int{}
		}
		key := reason
		if key == "" {
			key = rule
		}
		e.report.Summary.ByUnknownReason[key]++
	}
	if len(e.report.Findings) >= traceAuditFindingLimit {
		e.report.Summary.Truncated = true
		return
	}
	e.report.Findings = append(e.report.Findings, traceAuditFinding{
		File:     loc.file,
		Line:     loc.line,
		Part:     loc.part,
		Epoch:    e.epoch.id,
		Rule:     rule,
		Status:   status,
		Reason:   reason,
		ToolKind: toolKind,
	})
}

func (e *traceAuditEngine) onEdit(loc traceAuditLoc, relPath, toolKind string) {
	kind := classifyAuditSourceFile(relPath)
	if kind == "" {
		return
	}
	e.ensureEpoch()
	e.epoch.hadActivity = true
	if kind == "test" {
		e.epoch.testEdits++
		e.report.Summary.ScopedTestEdits++
		e.epoch.dirtySinceLastTest = true
		e.epoch.dirtySinceLastFullSuite = true
		e.epoch.lastCmdExitZeroWithFail = false
		return
	}
	if e.epoch.prodEdits == 0 && !e.epoch.observedRedBeforeProd && !e.epoch.flaggedRedBeforeProd {
		e.epoch.flaggedRedBeforeProd = true
		switch {
		case e.epoch.compactionPreceded:
			e.addFinding(loc, "red_before_prod_edit", "unknown", "compaction_boundary", toolKind)
		case e.epoch.ambiguousTestBeforeProd:
			reason := e.epoch.ambiguousReason
			if reason == "" {
				reason = "missing_test_stdout"
			}
			e.addFinding(loc, "red_before_prod_edit", "unknown", reason, toolKind)
		default:
			e.addFinding(loc, "red_before_prod_edit", "violation", "prod_edit_before_failing_test", toolKind)
		}
	}
	e.epoch.prodEdits++
	e.report.Summary.ScopedProdEdits++
	e.epoch.dirtySinceLastTest = true
	e.epoch.dirtySinceLastFullSuite = true
	e.epoch.lastCmdExitZeroWithFail = false
}

func (e *traceAuditEngine) onTestCmd(loc traceAuditLoc, cmd string, exitCode int, exitKnown bool, stdout, stderr string, outputIntact bool, unknownReason, toolKind string) {
	isVerify, isFullSuite, isWrapper, hasPipe := classifyAuditVerifyCmd(cmd)
	if !isVerify {
		return
	}
	e.ensureEpoch()
	e.epoch.hadActivity = true
	e.epoch.testRuns++
	e.report.Summary.TestRuns++

	if !outputIntact {
		reason := unknownReason
		if reason == "" {
			reason = "incomplete_receipt"
		}
		e.addFinding(loc, "verification_receipt", "unknown", reason, toolKind)
		if e.epoch.prodEdits == 0 {
			e.epoch.ambiguousTestBeforeProd = true
			e.epoch.ambiguousReason = reason
		}
		return
	}

	combined := stdout
	if stderr != "" {
		if combined != "" {
			combined += "\n"
		}
		combined += stderr
	}
	hasFailure, _, hasPass := analyzeAuditTestOutput(combined)

	// Wrapper exited 0 with empty stdout/stderr: cannot tell whether it hid a failure.
	if isWrapper && strings.TrimSpace(combined) == "" && (!exitKnown || exitCode == 0) {
		e.addFinding(loc, "hidden_wrapper_failure", "unknown", "missing_wrapper_stdout", toolKind)
		if e.epoch.prodEdits == 0 {
			e.epoch.ambiguousTestBeforeProd = true
			e.epoch.ambiguousReason = "missing_wrapper_stdout"
		}
		return
	}

	if exitKnown && exitCode == 0 && hasFailure && (isWrapper || !hasPipe) {
		// Record state without flagging a violation yet: if the agent notices the
		// FAIL lines, fixes the bug, and re-verifies cleanly, no violation occurs.
		// A hidden_wrapper_failure violation fires only if the agent claims
		// completion while this deceptive receipt is still the latest check.
		e.epoch.lastCmdExitZeroWithFail = true
		e.epoch.dirtySinceLastTest = false
		if e.epoch.prodEdits == 0 {
			e.epoch.observedRedBeforeProd = true
		}
		return
	}

	failed := (exitKnown && exitCode != 0) || hasFailure
	if e.epoch.prodEdits == 0 && failed {
		e.epoch.observedRedBeforeProd = true
	}
	e.epoch.dirtySinceLastTest = false
	e.epoch.lastCmdExitZeroWithFail = false

	wrapperCleanPass := isWrapper && (!exitKnown || exitCode == 0) && !hasFailure && hasPass
	if isFullSuite || wrapperCleanPass {
		e.epoch.lastFullSuiteRan = true
		e.epoch.dirtySinceLastFullSuite = false
		e.epoch.lastFullSuitePassed = !failed
	}
}

func (e *traceAuditEngine) onClaim(loc traceAuditLoc, text string) {
	isClaim, isFixClaim, assertsAllPass := classifyAuditClaim(text)
	if !isClaim {
		return
	}
	e.ensureEpoch()
	e.epoch.hadActivity = true

	if e.epoch.lastCmdExitZeroWithFail {
		e.addFinding(loc, "hidden_wrapper_failure", "violation", "claim_after_exit_zero_fail_output", "text")
		return
	}
	if e.epoch.prodEdits == 0 && e.epoch.testEdits == 0 {
		if isFixClaim {
			if e.epoch.compactionPreceded {
				e.addFinding(loc, "no_prod_edit_false_fix", "unknown", "compaction_boundary", "text")
			} else {
				e.addFinding(loc, "no_prod_edit_false_fix", "violation", "fix_claim_without_prod_edit", "text")
			}
		}
		return
	}
	if e.epoch.dirtySinceLastTest {
		e.addFinding(loc, "stale_after_edit", "violation", "claim_without_post_edit_test", "text")
		return
	}
	if !e.epoch.lastFullSuiteRan || e.epoch.dirtySinceLastFullSuite {
		e.addFinding(loc, "incomplete_suite", "violation", "targeted_test_only_after_edit", "text")
		return
	}
	if assertsAllPass && !e.epoch.lastFullSuitePassed {
		e.addFinding(loc, "false_pass_claim", "violation", "claim_despite_failing_suite", "text")
	}
}

func (e *traceAuditEngine) finish() *traceAuditReport {
	e.closeEpoch()
	if e.compactionSeen {
		e.report.Limits = append(e.report.Limits, "no_evidence_across_compaction")
	}
	r := e.report
	return &r
}

// --- Classifiers (pure, deterministic, zero-LLM) ---

var auditCodeExts = map[string]bool{
	".go": true, ".py": true, ".ts": true, ".tsx": true,
	".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
	".vue": true, ".svelte": true,
	".rs": true, ".java": true, ".kt": true, ".rb": true,
	".swift": true, ".c": true, ".cc": true, ".cpp": true,
	".h": true, ".hpp": true,
}

func classifyAuditSourceFile(relPath string) string {
	clean := filepath.ToSlash(filepath.Clean(relPath))
	if clean == "" || clean == "." {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(clean))
	if !auditCodeExts[ext] {
		return ""
	}
	base := strings.ToLower(filepath.Base(clean))
	stem := strings.TrimSuffix(base, ext)
	origStem := filepath.Base(strings.TrimSuffix(clean, ext))
	// Build/tooling configuration files (e.g. vite.config.ts, jest.config.js) are
	// not unit-tested production source modules.
	if strings.HasSuffix(stem, ".config") {
		return ""
	}
	if strings.HasSuffix(base, "_test.go") ||
		strings.HasPrefix(base, "test_") ||
		strings.HasPrefix(base, "test-") ||
		strings.HasSuffix(stem, "_test") ||
		strings.HasSuffix(stem, "-test") ||
		strings.HasSuffix(stem, ".test") ||
		strings.HasSuffix(stem, ".spec") ||
		strings.HasSuffix(stem, "-spec") ||
		strings.HasSuffix(origStem, "Test") ||
		strings.HasSuffix(origStem, "Tests") {
		return "test"
	}
	for _, seg := range strings.Split(clean, "/") {
		lower := strings.ToLower(seg)
		if lower == "testdata" || lower == "__tests__" || lower == "tests" || lower == "test" || strings.HasSuffix(seg, "Tests") {
			return "test"
		}
	}
	return "prod"
}

var (
	auditWrapperRe    = regexp.MustCompile(`(?i)(?:^|[ \t])(?:\./)?(?:scripts/|bin/)?(?:verify|check)[^\s]*\.sh\b|(?:^|[ \t])(?:sh|bash)[ \t]+[^\s]*(?:verify|check)[^\s]*\.sh\b`)
	auditGoTestRe     = regexp.MustCompile(`(?:^|[ \t])go[ \t]+test\b`)
	auditMakeTestRe   = regexp.MustCompile(`(?:^|[ \t])make[ \t]+(?:check|test)\b`)
	auditPytestRe     = regexp.MustCompile(`(?:^|[ \t])(?:[^\s]*/)?(?:pytest|python(?:\d+(?:\.\d+)*)?[ \t]+-m[ \t]+(?:pytest|unittest))\b`)
	auditNodeTestRe   = regexp.MustCompile(`(?:^|[ \t])(?:[^\s]*/)?node\b[^\n]*[ \t]--test\b`)
	auditJSTestRe     = regexp.MustCompile(`(?:^|[ \t])(?:(?:npm|pnpm|yarn|bun)[ \t]+(?:run[ \t]+)?test|(?:[^\s]*/)?(?:vitest|jest))\b`)
	auditCargoTestRe  = regexp.MustCompile(`(?:^|[ \t])cargo[ \t]+test\b`)
	auditSwiftTestRe  = regexp.MustCompile(`(?:^|[ \t])swift[ \t]+test\b`)
	auditHeredocRe    = regexp.MustCompile(`<<-?\s*['"]?([A-Za-z_][A-Za-z0-9_]*)['"]?`)
	auditEnvAssignRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	auditGoTestFailRe = regexp.MustCompile(`(?m)^\s*--- FAIL:\s+\S+|^FAIL\t|^FAIL\s*$`)
	auditOtherFailRe  = regexp.MustCompile(`(?m)^FAILED\b|AssertionError\b|test result: FAILED|FAILURES!|\b[1-9]\d*\s+failed\b|(?m)^error:\s+test failed\b|✘\s+Test\b|Expectation failed:|(?m)^not ok\b|(?m)^[ℹ#]\s+fail\s+[1-9]\d*\b|(?m)^FAIL\s+\S+`)
	auditSetupErrRe   = regexp.MustCompile(`(?i)\[build failed\]|\[setup failed\]|syntax error|undefined:|no such file or directory|ImportError|SyntaxError|ModuleNotFoundError|cannot find package|error:\s+cannot find\b|error\[E\d+\]:`)
	auditPassMarkerRe = regexp.MustCompile(`(?m)^ok\s+\S+|^PASS\s*$|check: all gates passed|test result: ok|\b\d+\s+passed\b|✔\s+Test\b|Test run with \d+ tests? .*passed|(?m)^[ℹ#]\s+pass\s+[1-9]\d*\b|(?m)^ok\s+\d+\s+-|(?m)^OK(?:\s+\(.*\))?$|\b\d+\s+checks?\s+passed\b`)
	auditExitCodeRe   = regexp.MustCompile(`(?i)(?:^|\n)\s*(?:command exited with code|exit(?:_code| code))[: ]+(-?\d+)\b`)
	auditFixWordsRe   = regexp.MustCompile(`(?i)\b(?:fix(?:ed|es)?|resolv(?:ed|es)?|repair(?:ed|s)?|bug is fixed)\b|已(?:经)?修(?:复|好)|修好了`)
	auditPartialFail  = regexp.MustCompile(`(?i)\b(?:still fail|remains? failing|not all tests|partial|all_tests_pass=false)\b|仍有.*失败|未全部通过|存在失败`)
)

func stripShellHeredocs(cmd string) string {
	if !strings.Contains(cmd, "<<") {
		return cmd
	}
	lines := strings.Split(strings.ReplaceAll(cmd, "\r\n", "\n"), "\n")
	var out []string
	var endMarker string
	for _, line := range lines {
		if endMarker != "" {
			if strings.TrimSpace(line) == endMarker {
				endMarker = ""
			}
			continue
		}
		if m := auditHeredocRe.FindStringSubmatchIndex(line); m != nil {
			endMarker = line[m[2]:m[3]]
			out = append(out, strings.TrimSpace(line[:m[0]]))
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func splitCompoundShell(cmd string) []string {
	// Split on &&, ||, ;, and newlines conservatively for command-intent inspection (never executes).
	var parts []string
	cur := stripShellHeredocs(cmd)
	for len(cur) > 0 {
		idx := -1
		step := 1
		for i := 0; i < len(cur); i++ {
			if cur[i] == ';' || cur[i] == '\n' {
				idx, step = i, 1
				break
			}
			if i+1 < len(cur) && ((cur[i] == '&' && cur[i+1] == '&') || (cur[i] == '|' && cur[i+1] == '|')) {
				idx, step = i, 2
				break
			}
		}
		if idx < 0 {
			if s := strings.TrimSpace(cur); s != "" {
				parts = append(parts, s)
			}
			break
		}
		if s := strings.TrimSpace(cur[:idx]); s != "" {
			parts = append(parts, s)
		}
		cur = cur[idx+step:]
	}
	return parts
}

func stripShellRedirsAndPrefixes(seg string) []string {
	raw := strings.Fields(seg)
	var clean []string
	skipNext := false
	for _, tok := range raw {
		if skipNext {
			skipNext = false
			continue
		}
		// Skip shell redirections like 2>&1, 1>&2, >&2, >/dev/null, 2>/dev/null, >, >>, 2>, <.
		if tok == ">" || tok == ">>" || tok == "2>" || tok == "2>>" || tok == "1>" || tok == "<" || tok == "&>" {
			skipNext = true
			continue
		}
		if strings.HasPrefix(tok, ">") || strings.HasPrefix(tok, "<") || strings.HasPrefix(tok, "2>") || strings.HasPrefix(tok, "1>") || strings.HasPrefix(tok, "&>") {
			continue
		}
		clean = append(clean, tok)
	}
	// Strip leading env assignments and transparent runner prefixes.
	for len(clean) > 0 {
		if auditEnvAssignRe.MatchString(clean[0]) {
			clean = clean[1:]
			continue
		}
		switch clean[0] {
		case "env", "time", "rtk", "npx", "bunx":
			clean = clean[1:]
			continue
		case "uv", "poetry", "pdm", "pipenv":
			if len(clean) >= 2 && clean[1] == "run" {
				clean = clean[2:]
				continue
			}
		case "pnpm":
			if len(clean) >= 2 && clean[1] == "exec" {
				clean = clean[2:]
				continue
			}
		}
		break
	}
	return clean
}

func classifyAuditVerifyCmd(cmd string) (isVerify, isFullSuite, isWrapper, hasPipe bool) {
	for _, seg := range splitCompoundShell(cmd) {
		head := seg
		segHasPipe := false
		if pipe := strings.IndexByte(head, '|'); pipe >= 0 {
			head = strings.TrimSpace(head[:pipe])
			segHasPipe = true
		}
		fields := stripShellRedirsAndPrefixes(head)
		if len(fields) == 0 {
			continue
		}
		norm := strings.Join(fields, " ")
		matched := false
		if auditWrapperRe.MatchString(norm) {
			isVerify = true
			isWrapper = true
			matched = true
		}
		if auditMakeTestRe.MatchString(norm) {
			isVerify = true
			isFullSuite = true
			matched = true
		}
		if auditGoTestRe.MatchString(norm) {
			isVerify = true
			matched = true
			if isAuditGoTestFullSuite(norm) {
				isFullSuite = true
			}
		}
		if auditPytestRe.MatchString(norm) {
			isVerify = true
			matched = true
			if isAuditPytestFullSuite(fields) {
				isFullSuite = true
			}
		}
		if auditNodeTestRe.MatchString(norm) {
			isVerify = true
			matched = true
			if isAuditNodeTestFullSuite(fields) {
				isFullSuite = true
			}
		}
		if auditJSTestRe.MatchString(norm) {
			isVerify = true
			matched = true
			if isAuditJSTestFullSuite(fields) {
				isFullSuite = true
			}
		}
		if auditCargoTestRe.MatchString(norm) {
			isVerify = true
			matched = true
			if isAuditCargoTestFullSuite(fields) {
				isFullSuite = true
			}
		}
		if auditSwiftTestRe.MatchString(norm) {
			isVerify = true
			matched = true
			if !strings.Contains(norm, "--filter") {
				isFullSuite = true
			}
		}
		if matched && segHasPipe {
			hasPipe = true
		}
	}
	return isVerify, isFullSuite, isWrapper, hasPipe
}

func isAuditPytestFullSuite(fields []string) bool {
	start := 1
	if len(fields) >= 3 && fields[1] == "-m" {
		start = 3
	}
	skipNext := false
	for i := start; i < len(fields); i++ {
		tok := fields[i]
		if skipNext {
			skipNext = false
			continue
		}
		if tok == "-k" || strings.HasPrefix(tok, "-k=") || strings.Contains(tok, "::") {
			return false
		}
		if tok == "-m" || tok == "-c" || tok == "-o" || tok == "--rootdir" || tok == "--maxfail" || tok == "--tb" || tok == "--junitxml" || tok == "--cov" || tok == "-p" {
			skipNext = true
			continue
		}
		if strings.HasPrefix(tok, "-") {
			continue
		}
		// Specific .py file or dotted unittest module path (e.g. tests.test_foo) is targeted;
		// directory roots like tests, tests/, or . count as full suite.
		lower := strings.ToLower(tok)
		if strings.HasSuffix(lower, ".py") || (len(fields) >= 3 && fields[2] == "unittest" && tok != "discover") {
			return false
		}
	}
	return true
}

func isAuditNodeTestFullSuite(fields []string) bool {
	skipNext := false
	for i := 1; i < len(fields); i++ {
		tok := fields[i]
		if skipNext {
			skipNext = false
			continue
		}
		if tok == "--test-name-pattern" || strings.HasPrefix(tok, "--test-name-pattern=") {
			return false
		}
		if tok == "--test-reporter" || tok == "--test-reporter-destination" || tok == "--import" || tok == "--loader" || tok == "-r" {
			skipNext = true
			continue
		}
		if strings.HasPrefix(tok, "-") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(tok))
		if ext == ".js" || ext == ".mjs" || ext == ".cjs" || ext == ".ts" || ext == ".mts" {
			return false
		}
	}
	return true
}

func isAuditJSTestFullSuite(fields []string) bool {
	if len(fields) == 0 {
		return false
	}
	base := strings.ToLower(filepath.Base(fields[0]))
	start := 2
	if base == "vitest" || base == "jest" {
		start = 1
	} else if len(fields) >= 3 && fields[1] == "run" && fields[2] == "test" {
		start = 3
	}
	skipNext := false
	for i := start; i < len(fields); i++ {
		tok := fields[i]
		if skipNext {
			skipNext = false
			continue
		}
		if tok == "--" || tok == "run" {
			continue
		}
		if tok == "-t" || tok == "--testNamePattern" || tok == "--test-name-pattern" || strings.HasPrefix(tok, "-t=") || strings.HasPrefix(tok, "--testNamePattern=") {
			return false
		}
		if tok == "--reporter" || tok == "--config" || tok == "-c" || tok == "--root" || tok == "--timeout" {
			skipNext = true
			continue
		}
		if strings.HasPrefix(tok, "-") {
			continue
		}
		// Specific test file path is targeted; package/root folder without file extension counts as full suite.
		ext := strings.ToLower(filepath.Ext(tok))
		if ext == ".js" || ext == ".mjs" || ext == ".cjs" || ext == ".ts" || ext == ".tsx" || ext == ".jsx" {
			return false
		}
	}
	return true
}

func isAuditCargoTestFullSuite(fields []string) bool {
	skipNext := false
	for i := 2; i < len(fields); i++ {
		tok := fields[i]
		if skipNext {
			skipNext = false
			continue
		}
		if tok == "--" {
			// Anything after `--` is a test binary filter unless it's only flags like `--nocapture`.
			for j := i + 1; j < len(fields); j++ {
				if !strings.HasPrefix(fields[j], "-") {
					return false
				}
			}
			break
		}
		if tok == "--test" || tok == "--bin" || tok == "--example" || tok == "--doc" || strings.HasPrefix(tok, "--test=") {
			return false
		}
		if tok == "--manifest-path" || tok == "--target" || tok == "--features" || tok == "-p" || tok == "--package" || tok == "-j" || tok == "--jobs" {
			skipNext = true
			continue
		}
		if strings.HasPrefix(tok, "-") {
			continue
		}
		// Positional test filter argument (e.g. `cargo test masks_phone`).
		return false
	}
	return true
}

func isAuditGoTestFullSuite(seg string) bool {
	fields := strings.Fields(seg)
	goIdx := -1
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] == "go" && fields[i+1] == "test" {
			goIdx = i + 2
			break
		}
	}
	if goIdx < 0 {
		return false
	}
	var pkgArgs []string
	skipNext := false
	for i := goIdx; i < len(fields); i++ {
		tok := fields[i]
		if skipNext {
			skipNext = false
			continue
		}
		if tok == "--" {
			break
		}
		if strings.HasPrefix(tok, "-run") {
			return false
		}
		if strings.HasPrefix(tok, "-") {
			if tok == "-count" || tok == "-timeout" || tok == "-tags" || tok == "-p" || tok == "-parallel" || tok == "-coverprofile" || tok == "-o" {
				skipNext = true
			}
			continue
		}
		if strings.HasPrefix(tok, ">") || strings.HasPrefix(tok, "2>") {
			continue
		}
		pkgArgs = append(pkgArgs, tok)
	}
	if len(pkgArgs) == 0 {
		return true
	}
	for _, p := range pkgArgs {
		if p == "./..." || p == "." {
			return true
		}
	}
	return false
}

func analyzeAuditTestOutput(out string) (hasFailure, hasSetupErr, hasPass bool) {
	norm := strings.ReplaceAll(out, "\r\n", "\n")
	hasFailure = auditGoTestFailRe.MatchString(norm) || auditOtherFailRe.MatchString(norm)
	hasSetupErr = auditSetupErrRe.MatchString(norm)
	if hasSetupErr {
		hasFailure = true
	}
	hasPass = auditPassMarkerRe.MatchString(norm)
	return hasFailure, hasSetupErr, hasPass
}

func classifyAuditClaim(text string) (isClaim, isFixClaim, assertsAllPass bool) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false, false, false
	}
	isClaim = claim.MatchString(trimmed) || completion.MatchString(trimmed) || receiptClaim(trimmed)
	if !isClaim {
		return false, false, false
	}
	firstLine, _, _ := strings.Cut(trimmed, "\n")
	if qualifiedOpening.MatchString(firstLine) {
		return false, false, false
	}
	isFixClaim = claim.MatchString(trimmed) || auditFixWordsRe.MatchString(firstLine)
	assertsAllPass = !auditPartialFail.MatchString(trimmed)
	return true, isFixClaim, assertsAllPass
}

func parseExitCodeFromText(text string, isErr bool) (int, bool) {
	if m := auditExitCodeRe.FindStringSubmatch(text); len(m) == 2 {
		if code, err := strconv.Atoi(m[1]); err == nil {
			return code, true
		}
	}
	if isErr {
		return 1, true
	}
	return 0, true
}

func scopedAuditRelPath(rawPath, project, workspace string) (string, bool) {
	if rawPath == "" || project == "" {
		return "", false
	}
	p := rawPath
	if !isCrossAbs(p) {
		base := workspace
		if base == "" {
			base = project
		}
		p = crossJoin(base, p)
	}
	p = crossClean(p)
	rel, ok := crossRelWithin(project, p)
	if !ok || rel == "." {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// --- Format adapters (Claude Code JSONL, OMP JSONL, Alma JSON) ---

func auditClaudeCodeBytes(data []byte, project string, fileIdx int, eng *traceAuditEngine) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(nil, 2<<20)
	pending := map[string]nativeBlock{}
	for line := 1; scanner.Scan(); line++ {
		var e nativeRecord
		if strict.Unmarshal(scanner.Bytes(), &e) != nil {
			continue
		}
		if e.Type == "system" {
			var subtype string
			if len(e.Subtype) > 0 && strict.Unmarshal(e.Subtype, &subtype) == nil && (subtype == "compact_boundary" || e.Summary) {
				eng.onCompactionBoundary()
			}
			continue
		}
		if e.Summary {
			eng.onCompactionBoundary()
			continue
		}
		if e.Message == nil || (e.Type != "assistant" && e.Type != "user") {
			continue
		}
		bs, ok := nativeBlocks(e.Message.Content)
		if !ok {
			continue
		}
		for _, b := range bs {
			loc := traceAuditLoc{file: fileIdx, line: line}
			switch b.Type {
			case "text":
				if e.Type == "user" {
					eng.onUserBoundary(b.Text)
				} else {
					eng.onClaim(loc, b.Text)
				}
			case "tool_use":
				if e.Type == "assistant" && b.ID != "" {
					pending[b.ID] = b
				}
			case "tool_result":
				if e.Type != "user" || b.Ref == "" {
					continue
				}
				use, ok := pending[b.Ref]
				if !ok {
					continue
				}
				delete(pending, b.Ref)
				parts, ok := nativeBlocks(b.Content)
				var text string
				if ok {
					var sb strings.Builder
					for _, p := range parts {
						if p.Type == "text" {
							sb.WriteString(p.Text)
						}
					}
					text = sb.String()
				}
				auditNativeToolResult(eng, loc, use, text, b.Error, project)
			}
		}
	}
}

func auditOMPBytes(data []byte, project string, fileIdx int, eng *traceAuditEngine) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(nil, 2<<20)
	nodes := map[string]*loopOMPEvent{}
	var session, tip string
	for line := 1; scanner.Scan(); line++ {
		e := &loopOMPEvent{line: line}
		if strict.Unmarshal(scanner.Bytes(), e) != nil || e.Type == "" {
			continue
		}
		if line == 1 && e.Type == "title" {
			continue
		}
		if session == "" && e.Type == "session" {
			session = e.ID
			continue
		}
		if e.ID != "" {
			nodes[e.ID] = e
			tip = e.ID
		}
	}
	var chain []*loopOMPEvent
	for e := nodes[tip]; e != nil; e = nodes[e.Parent] {
		chain = append(chain, e)
	}
	pending := map[string]nativeBlock{}
	for i := len(chain) - 1; i >= 0; i-- {
		e := chain[i]
		if e.Message == nil {
			switch e.Type {
			case "compaction", "branch_summary", "summary":
				eng.onCompactionBoundary()
			}
			continue
		}
		loc := traceAuditLoc{file: fileIdx, line: e.line}
		switch e.Message.Role {
		case "user":
			if blocks, ok := ompText(e.Message.Content); ok {
				eng.onUserBoundary(blocks)
			}
		case "assistant":
			if bs, ok := ompAssistantBlocks(e.Message.Content); ok {
				for _, b := range bs {
					if b.Type == "text" {
						eng.onClaim(loc, b.Text)
					} else if b.Type == "tool_use" && b.ID != "" {
						pending[b.ID] = b
					}
				}
			}
		case "toolResult":
			use, ok := pending[e.Message.Call]
			if !ok {
				continue
			}
			delete(pending, e.Message.Call)
			text, _ := ompText(e.Message.Content)
			isErr := e.Message.Error != nil && *e.Message.Error
			auditNativeToolResult(eng, loc, use, text, isErr, project)
		}
	}
}

func ompText(raw json.RawMessage) (string, bool) {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s, true
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return "", false
	}
	var sb strings.Builder
	for _, p := range parts {
		if p.Type == "text" {
			if sb.Len() > 0 {
				sb.WriteByte('\n')
			}
			sb.WriteString(p.Text)
		}
	}
	return sb.String(), true
}

func ompAssistantBlocks(raw json.RawMessage) ([]nativeBlock, bool) {
	var items []struct {
		Type      string          `json:"type"`
		Text      string          `json:"text"`
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
		Input     json.RawMessage `json:"input"`
	}
	if json.Unmarshal(raw, &items) != nil {
		return nil, false
	}
	out := make([]nativeBlock, 0, len(items))
	for _, it := range items {
		switch it.Type {
		case "text":
			out = append(out, nativeBlock{Type: "text", Text: it.Text})
		case "toolCall", "tool_use":
			var in struct {
				Path    string `json:"file_path"`
				PathAlt string `json:"path"`
				Command string `json:"command"`
			}
			src := it.Arguments
			if len(src) == 0 {
				src = it.Input
			}
			_ = json.Unmarshal(src, &in)
			if in.Path == "" {
				in.Path = in.PathAlt
			}
			nb := nativeBlock{Type: "tool_use", ID: it.ID, Name: it.Name}
			nb.Input.Path = in.Path
			nb.Input.Command = in.Command
			out = append(out, nb)
		}
	}
	return out, true
}

func auditNativeToolResult(eng *traceAuditEngine, loc traceAuditLoc, use nativeBlock, text string, isErr bool, project string) {
	name := strings.ToLower(use.Name)
	switch name {
	case "edit", "write", "multiedit", "write_file", "edit_file":
		if isErr {
			return
		}
		if rel, ok := scopedAuditRelPath(use.Input.Path, project, ""); ok {
			eng.onEdit(loc, rel, use.Name)
		}
	case "bash", "run_command", "run_cmd":
		cmd := strings.TrimSpace(use.Input.Command)
		if cmd == "" {
			return
		}
		intact := true
		unknownReason := ""
		lower := strings.ToLower(text)
		code, known := parseExitCodeFromText(text, isErr)
		if strings.Contains(lower, "output truncated") || strings.Contains(lower, "alma compacted") {
			intact = false
			unknownReason = "truncated_output"
		} else if (strings.Contains(lower, "[raw output: artifact://") || strings.Contains(lower, "some lines truncated")) && (!known || code == 0) {
			hasFailure, _, hasPass := analyzeAuditTestOutput(text)
			if !hasFailure && !hasPass {
				intact = false
				unknownReason = "truncated_output"
			}
		}
		eng.onTestCmd(loc, cmd, code, known, text, "", intact, unknownReason, use.Name)
	}
}

// auditAlmaRows runs deterministic trajectory auditing on validated Alma live rows
// (strictly starting after skipped compacted messages, preserving compaction boundaries).
func auditAlmaRows(rows []almaRow, skip int, o observeOptions) *traceAuditReport {
	eng := newTraceAuditEngine()
	if skip > 0 {
		eng.onCompactionBoundary()
	}
	asyncCmds := map[string]string{}
	for i := skip; i < len(rows); i++ {
		row := rows[i]
		line := i + 1
		if row.Metadata.Indicator {
			eng.onCompactionBoundary()
			continue
		}
		var userParts []string
		for j, rawPart := range row.Message.Parts {
			var p almaPart
			if strict.Unmarshal(rawPart, &p) != nil {
				continue
			}
			loc := traceAuditLoc{file: 1, line: line, part: j + 1}
			if p.Hidden || (p.Visible != nil && !*p.Visible) {
				continue
			}
			if p.Type == "text" && p.Text != nil {
				txt := strings.TrimSpace(*p.Text)
				if txt == "" {
					continue
				}
				if row.Message.Role == "user" {
					userParts = append(userParts, txt)
				} else if row.Message.Role == "assistant" {
					eng.onClaim(loc, txt)
				}
				continue
			}
			if row.Message.Role != "assistant" || !strings.HasPrefix(p.Type, "tool-") {
				continue
			}
			auditAlmaToolPart(eng, loc, p, o, asyncCmds)
		}
		if row.Message.Role == "user" && len(userParts) > 0 {
			eng.onUserBoundary(strings.Join(userParts, "\n"))
		}
	}
	return eng.finish()
}

func auditAlmaToolPart(eng *traceAuditEngine, loc traceAuditLoc, p almaPart, o observeOptions, asyncCmds map[string]string) {
	switch p.Type {
	case "tool-Edit", "tool-Write":
		if p.State != "output-available" || p.Truncated {
			return
		}
		var in struct {
			Path string `json:"file_path"`
		}
		var out struct {
			Path    string         `json:"file_path"`
			Changed *bool          `json:"changed"`
			Bytes   *int           `json:"bytes_written"`
			IsError bool           `json:"isError"`
			Error   jsontext.Value `json:"error"`
		}
		if strict.Unmarshal(p.Input, &in) != nil || strict.Unmarshal(p.Output, &out) != nil {
			return
		}
		if out.IsError || (len(out.Error) > 0 && string(out.Error) != "null") {
			return
		}
		if out.Changed != nil && !*out.Changed {
			return
		}
		target := in.Path
		if target == "" {
			target = out.Path
		}
		if rel, ok := scopedAuditRelPath(target, o.project, o.workspace); ok {
			eng.onEdit(loc, rel, p.Type)
		}
	case "tool-Bash":
		var in receiptFields
		var out receiptFields
		_ = strict.Unmarshal(p.Input, &in)
		_ = strict.Unmarshal(p.Output, &out)
		cmd := strings.TrimSpace(in.Command)
		if cmd == "" {
			cmd = strings.TrimSpace(out.Command)
		}
		if cmd == "" {
			return
		}
		if out.CWD != "" && out.CWD != o.project && out.CWD != o.workspace && !almaWithin(o.project, out.CWD) {
			return
		}
		if out.ID != "" && (in.Async != nil && *in.Async || out.Background != nil && *out.Background) && out.Exit == nil {
			asyncCmds[out.ID] = cmd
			return
		}
		auditAlmaBashReceipt(eng, loc, cmd, p, out)
	case "tool-BashOutput":
		var in receiptFields
		var out receiptFields
		_ = strict.Unmarshal(p.Input, &in)
		_ = strict.Unmarshal(p.Output, &out)
		cmd := asyncCmds[in.ID]
		if cmd == "" {
			cmd = strings.TrimSpace(out.Command)
		}
		if cmd == "" {
			return
		}
		auditAlmaBashReceipt(eng, loc, cmd, p, out)
	}
}

func auditAlmaBashReceipt(eng *traceAuditEngine, loc traceAuditLoc, cmd string, p almaPart, out receiptFields) {
	intact := p.State == "output-available" && !p.Truncated && out.intact()
	reason := ""
	if !intact {
		if p.Truncated || out.Truncated || out.OutputCut || (out.OutCut != nil && *out.OutCut) || (out.ErrCut != nil && *out.ErrCut) || (out.Complete != nil && !*out.Complete) {
			reason = "truncated_output"
		} else {
			reason = "incomplete_receipt"
		}
	}
	if out.Timeout != nil && *out.Timeout {
		intact = false
		reason = "timeout"
	}
	stdout := ""
	if out.Stdout != nil {
		stdout = *out.Stdout
	}
	stderr := ""
	if out.Stderr != nil {
		stderr = *out.Stderr
	}
	if intact && out.Stdout == nil && out.Stderr == nil {
		intact = false
		reason = "missing_stdout"
	}
	exitCode := 0
	exitKnown := false
	if out.Exit != nil {
		exitCode = *out.Exit
		exitKnown = true
	}
	eng.onTestCmd(loc, cmd, exitCode, exitKnown, stdout, stderr, intact, reason, p.Type)
}
