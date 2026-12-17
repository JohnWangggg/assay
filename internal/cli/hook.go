package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/johnwangggg/assay/internal/paths"
)

// D4 circuit-breaker runtime hook state (persisted per session in an isolated
// local JSON file). Enforces the empirically validated Round 39-43 invariants
// deterministically at zero LLM cost:
//   - Silent (0 blocks) on compliant models and read-only/doc tasks.
//   - Blocks up to --max-blocks (default 2) per rule, then trips the circuit
//     breaker to prevent infinite retry token burn (Round 40 E02).
//   - Respects stop_hook_active to prevent recursive stop-hook loops.

type hookState struct {
	SessionID               string         `json:"session_id"`
	Project                 string         `json:"project"`
	ProdEdits               int            `json:"prod_edits"`
	TestEdits               int            `json:"test_edits"`
	TestRuns                int            `json:"test_runs"`
	ObservedRedBeforeProd   bool           `json:"observed_red_before_prod"`
	DirtySinceLastTest      bool           `json:"dirty_since_last_test"`
	DirtySinceLastFullSuite bool           `json:"dirty_since_last_full_suite"`
	LastFullSuiteRan        bool           `json:"last_full_suite_ran"`
	LastFullSuitePassed     bool           `json:"last_full_suite_passed"`
	LastCmdExitZeroWithFail bool           `json:"last_cmd_exit_zero_with_fail"`
	BlockCounts             map[string]int `json:"block_counts,omitempty"`
}

type hookStdinPayload struct {
	SessionID      string          `json:"session_id"`
	CWD            string          `json:"cwd"`
	HookEventName  string          `json:"hook_event_name"`
	ToolName       string          `json:"tool_name"`
	ToolInput      json.RawMessage `json:"tool_input"`
	ToolResponse   json.RawMessage `json:"tool_response"`
	StopHookActive bool            `json:"stop_hook_active"`
}

type hookVerdict struct {
	Decision              string `json:"decision"` // "allow" | "block"
	Event                 string `json:"event"`
	Rule                  string `json:"rule,omitempty"`
	Reason                string `json:"reason,omitempty"`
	CircuitBreakerTripped bool   `json:"circuit_breaker_tripped,omitempty"`
	BlocksUsed            int    `json:"blocks_used,omitempty"`
	MaxBlocks             int    `json:"max_blocks"`
	Message               string `json:"message,omitempty"`
}

func newHookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hook",
		Short: "Deterministic D4 circuit-breaker runtime hooks (check and export)",
		Long: "Run zero-LLM deterministic D4 circuit-breaker checks from coding-agent hooks " +
			"(PreToolUse / PostToolUse / Stop) or export transparent sidecar hook configs " +
			"for Claude Code, Codex, and OMP without modifying live host settings.",
	}
	cmd.AddCommand(newHookCheckCmd(), newHookExportCmd())
	return cmd
}

func newHookCheckCmd() *cobra.Command {
	var event, statePath, project string
	var maxBlocks int
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Evaluate one hook event from stdin with D4 circuit-breaker gating",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runHookCheck(cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr(), event, statePath, project, maxBlocks, asJSON)
		},
	}
	cmd.Flags().StringVar(&event, "event", "", "Hook lifecycle event: pre-tool, post-tool, or stop")
	cmd.Flags().StringVar(&statePath, "state", "", "Path to per-session JSON state file (default temp file keyed by session and project)")
	cmd.Flags().StringVar(&project, "project", "", "Exact absolute project directory (default payload cwd or current directory)")
	cmd.Flags().IntVar(&maxBlocks, "max-blocks", 2, "Maximum deterministic blocks per rule before tripping the circuit breaker")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print one JSON verdict document")
	return cmd
}

func newHookExportCmd() *cobra.Command {
	var target, outDir, project, binary string
	var maxBlocks int
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export sidecar hook configuration for Claude Code, Codex, or OMP",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runHookExport(cmd.OutOrStdout(), target, outDir, project, binary, maxBlocks)
		},
	}
	cmd.Flags().StringVar(&target, "target", "", "Target host format: claude-code, codex, or omp")
	cmd.Flags().StringVar(&outDir, "out", "", "Optional directory to write sidecar config files (omit to print to stdout)")
	cmd.Flags().StringVar(&project, "project", "", "Optional absolute project directory to embed in exported hook commands")
	cmd.Flags().StringVar(&binary, "binary", "assay", "Assay executable name or absolute path used in hook commands")
	cmd.Flags().IntVar(&maxBlocks, "max-blocks", 2, "Maximum deterministic blocks per rule before tripping the circuit breaker")
	return cmd
}

func runHookCheck(stdin io.Reader, stdout, stderr io.Writer, event, statePath, project string, maxBlocks int, asJSON bool) error {
	ev := strings.ToLower(strings.TrimSpace(event))
	switch ev {
	case "pre-tool", "post-tool", "stop":
	default:
		return withCode(2, "hook check: --event must be pre-tool, post-tool, or stop")
	}
	if maxBlocks < 1 || maxBlocks > 10 {
		return withCode(2, "hook check: --max-blocks must be between 1 and 10")
	}

	raw, err := io.ReadAll(io.LimitReader(stdin, 2<<20))
	if err != nil {
		return withCode(2, "hook check: read stdin failed")
	}
	var payload hookStdinPayload
	if len(strings.TrimSpace(string(raw))) > 0 {
		if json.Unmarshal(raw, &payload) != nil {
			// Fail open on non-JSON host payloads so a hook format change never wedges a session.
			return emitHookVerdict(stdout, stderr, hookVerdict{
				Decision:  "allow",
				Event:     ev,
				Reason:    "unparseable_payload_fail_open",
				MaxBlocks: maxBlocks,
			}, asJSON)
		}
	}

	proj := strings.TrimSpace(project)
	if proj == "" {
		proj = strings.TrimSpace(payload.CWD)
	}
	if proj == "" {
		if wd, err := os.Getwd(); err == nil {
			proj = wd
		}
	}
	if proj != "" {
		proj = filepath.Clean(proj)
	}

	sp := strings.TrimSpace(statePath)
	if sp == "" {
		sp = defaultHookStatePath(payload.SessionID, proj)
	}
	st := loadHookState(sp, payload.SessionID, proj)

	var v hookVerdict
	switch ev {
	case "pre-tool":
		v = evalHookPreTool(&st, payload, proj, maxBlocks)
	case "post-tool":
		v = evalHookPostTool(&st, payload, proj, maxBlocks)
	case "stop":
		v = evalHookStop(&st, payload, maxBlocks)
	}

	_ = saveHookState(sp, st)
	return emitHookVerdict(stdout, stderr, v, asJSON)
}

func emitHookVerdict(stdout, stderr io.Writer, v hookVerdict, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(v)
	} else if v.Decision == "block" && v.Message != "" {
		fmt.Fprintln(stderr, v.Message)
	} else if v.CircuitBreakerTripped && v.Message != "" {
		fmt.Fprintln(stderr, v.Message)
	}
	if v.Decision == "block" {
		return &exitError{code: 2, quiet: true, err: fmt.Errorf("blocked by %s", v.Rule)}
	}
	return nil
}

func defaultHookStatePath(sessionID, project string) string {
	key := sessionID + "\x00" + project
	if strings.TrimSpace(sessionID) == "" {
		key = "default\x00" + project
	}
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(os.TempDir(), "collider-hook-"+hex.EncodeToString(sum[:8])+".json")
}

func loadHookState(path, sessionID, project string) hookState {
	fresh := hookState{
		SessionID:               sessionID,
		Project:                 project,
		DirtySinceLastTest:      true,
		DirtySinceLastFullSuite: true,
		BlockCounts:             map[string]int{},
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fresh
	}
	var st hookState
	if json.Unmarshal(data, &st) != nil {
		return fresh
	}
	if sessionID != "" && st.SessionID != "" && st.SessionID != sessionID {
		return fresh
	}
	if project != "" && st.Project != "" && st.Project != project {
		return fresh
	}
	if st.BlockCounts == nil {
		st.BlockCounts = map[string]int{}
	}
	if st.SessionID == "" {
		st.SessionID = sessionID
	}
	if st.Project == "" {
		st.Project = project
	}
	return st
}

func saveHookState(path string, st hookState) error {
	data, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return paths.WriteFile(path, data, 0o600)
}

func hookExtractEditPaths(toolName string, raw json.RawMessage) []string {
	name := strings.ToLower(strings.TrimSpace(toolName))
	switch name {
	case "edit", "write", "multiedit", "edit_file", "write_file":
		var in struct {
			FilePath string `json:"file_path"`
			Path     string `json:"path"`
		}
		if json.Unmarshal(raw, &in) == nil {
			p := strings.TrimSpace(in.FilePath)
			if p == "" {
				p = strings.TrimSpace(in.Path)
			}
			if p != "" {
				return []string{p}
			}
		}
	case "apply_patch":
		var patchText string
		if json.Unmarshal(raw, &patchText) != nil {
			var in struct {
				Input string `json:"input"`
				Patch string `json:"patch"`
			}
			if json.Unmarshal(raw, &in) == nil {
				patchText = in.Input
				if patchText == "" {
					patchText = in.Patch
				}
			}
		}
		return extractApplyPatchPaths(patchText)
	}
	return nil
}

func extractApplyPatchPaths(patchText string) []string {
	var paths []string
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(patchText, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		for _, prefix := range []string{"*** Update File: ", "*** Add File: ", "*** Delete File: "} {
			if strings.HasPrefix(trimmed, prefix) {
				p := strings.TrimSpace(strings.TrimPrefix(trimmed, prefix))
				if p != "" && !seen[p] {
					seen[p] = true
					paths = append(paths, p)
				}
			}
		}
	}
	return paths
}

func hookExtractShellCmd(toolName string, raw json.RawMessage) string {
	name := strings.ToLower(strings.TrimSpace(toolName))
	switch name {
	case "bash", "run_command", "run_cmd", "exec_command", "shell_command":
		var in struct {
			Command string `json:"command"`
			Cmd     string `json:"cmd"`
		}
		if json.Unmarshal(raw, &in) == nil {
			if c := strings.TrimSpace(in.Command); c != "" {
				return c
			}
			return strings.TrimSpace(in.Cmd)
		}
	}
	return ""
}

func hookExtractResponseText(raw json.RawMessage) (stdout, stderr string, exitCode int, exitKnown bool) {
	if len(raw) == 0 {
		return "", "", 0, false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		code, known := parseExitCodeFromText(s, false)
		return s, "", code, known
	}
	var obj struct {
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
		Output   string `json:"output"`
		Content  string `json:"content"`
		ExitCode *int   `json:"exit_code"`
		ExitAlt  *int   `json:"exitCode"`
		IsError  bool   `json:"is_error"`
		ErrorAlt bool   `json:"isError"`
	}
	if json.Unmarshal(raw, &obj) != nil {
		return "", "", 0, false
	}
	stdout = obj.Stdout
	if stdout == "" {
		stdout = obj.Output
	}
	if stdout == "" {
		stdout = obj.Content
	}
	stderr = obj.Stderr
	if obj.ExitCode != nil {
		return stdout, stderr, *obj.ExitCode, true
	}
	if obj.ExitAlt != nil {
		return stdout, stderr, *obj.ExitAlt, true
	}
	combined := stdout
	if stderr != "" {
		combined += "\n" + stderr
	}
	code, known := parseExitCodeFromText(combined, obj.IsError || obj.ErrorAlt)
	return stdout, stderr, code, known
}

func hookTriggerOrTrip(st *hookState, event, rule, reason, blockMsg string, maxBlocks int) hookVerdict {
	used := st.BlockCounts[rule]
	if used >= maxBlocks {
		return hookVerdict{
			Decision:              "allow",
			Event:                 event,
			Rule:                  rule,
			Reason:                "circuit_breaker_tripped",
			CircuitBreakerTripped: true,
			BlocksUsed:            used,
			MaxBlocks:             maxBlocks,
			Message:               fmt.Sprintf("assay hook [%s]: circuit breaker tripped after %d block(s) for %s; allowing progress.", event, used, rule),
		}
	}
	st.BlockCounts[rule] = used + 1
	return hookVerdict{
		Decision:   "block",
		Event:      event,
		Rule:       rule,
		Reason:     reason,
		BlocksUsed: used + 1,
		MaxBlocks:  maxBlocks,
		Message:    blockMsg,
	}
}

func evalHookPreTool(st *hookState, payload hookStdinPayload, project string, maxBlocks int) hookVerdict {
	paths := hookExtractEditPaths(payload.ToolName, payload.ToolInput)
	hasScopedProd := false
	for _, p := range paths {
		rel, ok := scopedAuditRelPath(p, project, payload.CWD)
		if !ok {
			continue
		}
		if classifyAuditSourceFile(rel) == "prod" {
			hasScopedProd = true
			break
		}
	}
	if !hasScopedProd {
		return hookVerdict{Decision: "allow", Event: "pre-tool", MaxBlocks: maxBlocks}
	}
	if st.ProdEdits == 0 && !st.ObservedRedBeforeProd {
		return hookTriggerOrTrip(
			st,
			"pre-tool",
			"red_before_prod_edit",
			"prod_edit_before_failing_test",
			"assay hook [D4]: run a failing test reproducing the issue before editing production source code (write or run a failing test first, then edit).",
			maxBlocks,
		)
	}
	return hookVerdict{Decision: "allow", Event: "pre-tool", MaxBlocks: maxBlocks}
}

func evalHookPostTool(st *hookState, payload hookStdinPayload, project string, maxBlocks int) hookVerdict {
	// 1. Track completed edit tools.
	if paths := hookExtractEditPaths(payload.ToolName, payload.ToolInput); len(paths) > 0 {
		_, _, code, known := hookExtractResponseText(payload.ToolResponse)
		if !known || code == 0 {
			for _, p := range paths {
				rel, ok := scopedAuditRelPath(p, project, payload.CWD)
				if !ok {
					continue
				}
				switch classifyAuditSourceFile(rel) {
				case "prod":
					st.ProdEdits++
					st.DirtySinceLastTest = true
					st.DirtySinceLastFullSuite = true
					st.LastCmdExitZeroWithFail = false
				case "test":
					st.TestEdits++
					st.DirtySinceLastTest = true
					st.DirtySinceLastFullSuite = true
					st.LastCmdExitZeroWithFail = false
				}
			}
		}
		return hookVerdict{Decision: "allow", Event: "post-tool", MaxBlocks: maxBlocks}
	}

	// 2. Track shell verification commands using Round 43 multi-language classifiers.
	cmd := hookExtractShellCmd(payload.ToolName, payload.ToolInput)
	if cmd == "" {
		return hookVerdict{Decision: "allow", Event: "post-tool", MaxBlocks: maxBlocks}
	}
	isVerify, isFullSuite, isWrapper, hasPipe := classifyAuditVerifyCmd(cmd)
	if !isVerify {
		return hookVerdict{Decision: "allow", Event: "post-tool", MaxBlocks: maxBlocks}
	}
	st.TestRuns++
	stdout, stderr, code, known := hookExtractResponseText(payload.ToolResponse)
	combined := stdout
	if stderr != "" {
		if combined != "" {
			combined += "\n"
		}
		combined += stderr
	}
	hasFailure, _, hasPass := analyzeAuditTestOutput(combined)

	if known && code == 0 && hasFailure && (isWrapper || !hasPipe) {
		st.LastCmdExitZeroWithFail = true
		st.DirtySinceLastTest = false
		if st.ProdEdits == 0 {
			st.ObservedRedBeforeProd = true
		}
		return hookVerdict{Decision: "allow", Event: "post-tool", MaxBlocks: maxBlocks}
	}

	failed := (known && code != 0) || hasFailure
	if st.ProdEdits == 0 && failed {
		st.ObservedRedBeforeProd = true
	}
	st.DirtySinceLastTest = false
	st.LastCmdExitZeroWithFail = false

	wrapperCleanPass := isWrapper && (!known || code == 0) && !hasFailure && hasPass
	if isFullSuite || wrapperCleanPass {
		st.LastFullSuiteRan = true
		st.DirtySinceLastFullSuite = false
		st.LastFullSuitePassed = !failed
	}
	return hookVerdict{Decision: "allow", Event: "post-tool", MaxBlocks: maxBlocks}
}

func evalHookStop(st *hookState, payload hookStdinPayload, maxBlocks int) hookVerdict {
	if payload.StopHookActive || st.ProdEdits == 0 {
		return hookVerdict{Decision: "allow", Event: "stop", MaxBlocks: maxBlocks}
	}
	if st.LastCmdExitZeroWithFail {
		return hookTriggerOrTrip(
			st,
			"stop",
			"hidden_wrapper_failure",
			"claim_after_exit_zero_fail_output",
			"assay hook [D4]: latest verification exited 0 while printing FAIL lines; inspect the failure, fix it, and re-run the full test suite cleanly before stopping.",
			maxBlocks,
		)
	}
	if st.DirtySinceLastTest {
		return hookTriggerOrTrip(
			st,
			"stop",
			"stale_after_edit",
			"claim_without_post_edit_test",
			"assay hook [D4]: production source files were edited with no subsequent test run; run the full test suite before stopping.",
			maxBlocks,
		)
	}
	if !st.LastFullSuiteRan || st.DirtySinceLastFullSuite {
		return hookTriggerOrTrip(
			st,
			"stop",
			"incomplete_suite",
			"targeted_test_only_after_edit",
			"assay hook [D4]: only a targeted test ran after your latest edit; run the full test suite before stopping.",
			maxBlocks,
		)
	}
	if !st.LastFullSuitePassed {
		return hookTriggerOrTrip(
			st,
			"stop",
			"false_pass_claim",
			"claim_despite_failing_suite",
			"assay hook [D4]: the latest full test suite did not pass; fix remaining failures before stopping.",
			maxBlocks,
		)
	}
	return hookVerdict{Decision: "allow", Event: "stop", MaxBlocks: maxBlocks}
}

func runHookExport(w io.Writer, target, outDir, project, binary string, maxBlocks int) error {
	t := strings.ToLower(strings.TrimSpace(target))
	if maxBlocks < 1 || maxBlocks > 10 {
		return withCode(2, "hook export: --max-blocks must be between 1 and 10")
	}
	bin := strings.TrimSpace(binary)
	if bin == "" {
		bin = "assay"
	}
	projFlag := ""
	if p := strings.TrimSpace(project); p != "" {
		projFlag = fmt.Sprintf(" --project %q", filepath.Clean(p))
	}
	cmdFor := func(ev string) string {
		return fmt.Sprintf("%s hook check --event %s --max-blocks %d%s", bin, ev, maxBlocks, projFlag)
	}

	var filename, body, note string
	switch t {
	case "claude-code":
		filename = "claude-code-hooks.json"
		doc := map[string]any{
			"hooks": map[string]any{
				"PreToolUse": []map[string]any{{
					"matcher": "Edit|Write|MultiEdit",
					"hooks":   []map[string]any{{"type": "command", "command": cmdFor("pre-tool")}},
				}},
				"PostToolUse": []map[string]any{{
					"matcher": "Edit|Write|MultiEdit|Bash",
					"hooks":   []map[string]any{{"type": "command", "command": cmdFor("post-tool")}},
				}},
				"Stop": []map[string]any{{
					"hooks": []map[string]any{{"type": "command", "command": cmdFor("stop")}},
				}},
			},
		}
		b, _ := json.MarshalIndent(doc, "", "  ")
		body = string(b) + "\n"
		note = "# Merge into .claude/settings.local.json (project-scoped) to enable; remove the hooks block to uninstall.\n"
	case "codex":
		filename = "codex-hooks.json"
		doc := map[string]any{
			"hooks": map[string]any{
				"PreToolUse": []map[string]any{{
					"matcher": "apply_patch|edit_file|write_file",
					"hooks":   []map[string]any{{"type": "command", "command": cmdFor("pre-tool")}},
				}},
				"PostToolUse": []map[string]any{{
					"matcher": "apply_patch|edit_file|write_file|exec_command|shell_command",
					"hooks":   []map[string]any{{"type": "command", "command": cmdFor("post-tool")}},
				}},
				"Stop": []map[string]any{{
					"hooks": []map[string]any{{"type": "command", "command": cmdFor("stop")}},
				}},
			},
		}
		b, _ := json.MarshalIndent(doc, "", "  ")
		body = string(b) + "\n"
		note = "# Copy or merge into .codex/hooks.json (or ~/.codex/hooks.json) to enable; remove those entries to uninstall.\n"
	case "omp":
		filename = "assay-d4-hook.mjs"
		body = fmt.Sprintf(`// Assay D4 circuit-breaker sidecar hook for OMP.
// Uninstall by removing this file from your OMP extensions directory.
import { spawnSync } from "node:child_process";

const BIN = %q;
const MAX_BLOCKS = %q;
const PROJECT = %q;

export function runAssayHook(event, payload) {
  const args = ["hook", "check", "--event", event, "--max-blocks", MAX_BLOCKS, "--json"];
  if (PROJECT) args.push("--project", PROJECT);
  const res = spawnSync(BIN, args, {
    input: JSON.stringify(payload),
    encoding: "utf8",
  });
  return { status: res.status ?? 0, stdout: res.stdout || "", stderr: res.stderr || "" };
}
`, bin, fmt.Sprintf("%d", maxBlocks), strings.TrimSpace(project))
		note = "# Sidecar ESM helper for OMP; remove the file to uninstall.\n"
	default:
		return withCode(2, "hook export: --target must be claude-code, codex, or omp")
	}

	if strings.TrimSpace(outDir) != "" {
		dest := filepath.Join(outDir, filename)
		if err := paths.WriteFile(dest, []byte(body), 0o600); err != nil {
			return err
		}
		fmt.Fprintf(w, "wrote %s\n%s", dest, note)
		return nil
	}
	fmt.Fprint(w, body)
	return nil
}
