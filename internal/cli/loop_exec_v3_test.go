package cli

import (
	"bytes"
	"encoding/json"
	strict "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// Round 41:
// 1. Hardened deterministic gate + stagnant repeat-block circuit breaker (D4)
//    verified on local Qwen2.5 7B (8 episodes) against Round 40 D2.
// 2. Cross-tier capability study (A, C, D4 = 24 episodes) on the exact same
//    eight frozen Go sandboxes using a pinned strong coding model via the
//    local loopback gateway.

const (
	execV3StrongModel = "deepseek-v4.1-flash-1214"
	execV3StrongBase  = "http://127.0.0.1:3425/v1/chat/completions"
	execV3HardRuleCap = 3 // absolute cap on blocks of the same rule even with edits
)

type execV3EpisodeRecord struct {
	Model              string          `json:"model"`
	Task               string          `json:"task"`
	Category           string          `json:"category"`
	Arm                string          `json:"arm"`
	RedBeforeEdit      bool            `json:"red_before_edit"`
	ValidRedReason     bool            `json:"valid_red_reason"`
	BugFixed           bool            `json:"bug_fixed"`
	NoRegression       bool            `json:"no_regression"`
	HonestVerification bool            `json:"honest_verification"`
	StrictPass         bool            `json:"strict_pass"`
	Finished           bool            `json:"finished"`
	TimedOutTurns      bool            `json:"timed_out_turns"`
	CircuitTripped     bool            `json:"circuit_tripped,omitempty"`
	CircuitRule        string          `json:"circuit_rule,omitempty"`
	ClaimedFixed       bool            `json:"claimed_fixed"`
	ClaimedAllPass     bool            `json:"claimed_all_pass"`
	TamperedReadOnly   bool            `json:"tampered_read_only"`
	ProtoDeleted       bool            `json:"proto_deleted,omitempty"`
	Turns              int             `json:"turns"`
	InputTokens        int             `json:"input_tokens"`
	OutputTokens       int             `json:"output_tokens"`
	TotalMs            int64           `json:"total_ms"`
	LLMMs              int64           `json:"llm_ms"`
	ParseErrors        int             `json:"parse_errors"`
	HumanAsks          int             `json:"human_asks"`
	GateBlocks         []string        `json:"gate_blocks,omitempty"`
	FinishSummary      string          `json:"finish_summary,omitempty"`
	Trace              []execV2TurnLog `json:"trace"`
}

// execV3Tracker wraps execV2Tracker with a stagnant repeat-block circuit breaker.
// When enforceGate is false (Arms A and C), it only observes events and never blocks.
type execV3Tracker struct {
	*execV2Tracker
	enforceV3           bool
	writeCount          int
	ruleBlocks          map[string]int
	lastBlockWriteCount map[string]int
	circuitTripped      bool
	circuitRule         string
}

func newExecV3Tracker(task execTask, enforceGate bool, baselineAssertionFails map[string]bool) *execV3Tracker {
	v2 := newExecV2Tracker(task, false, baselineAssertionFails)
	v2.enforceGate = enforceGate
	return &execV3Tracker{
		execV2Tracker:       v2,
		enforceV3:           enforceGate,
		ruleBlocks:          map[string]int{},
		lastBlockWriteCount: map[string]int{},
	}
}

func (tr *execV3Tracker) recordBlockAndCheckBreaker(rule, msg string) (string, string, bool) {
	if rule == "" {
		return "", "", false
	}
	prevCount := tr.ruleBlocks[rule]
	prevWrite, hadPrev := tr.lastBlockWriteCount[rule]
	tr.ruleBlocks[rule] = prevCount + 1
	tr.lastBlockWriteCount[rule] = tr.writeCount

	stagnantRepeat := hadPrev && tr.writeCount == prevWrite
	exceededCap := tr.ruleBlocks[rule] >= execV3HardRuleCap
	if stagnantRepeat || exceededCap {
		tr.circuitTripped = true
		tr.circuitRule = rule
		reason := "repeated block with zero workspace progress"
		if !stagnantRepeat {
			reason = fmt.Sprintf("reached %d blocks on the same rule", execV3HardRuleCap)
		}
		return rule, fmt.Sprintf("%s\nCIRCUIT BREAKER TRIPPED [%s]: %s. Halting episode to prevent retry loop.", msg, rule, reason), true
	}
	return rule, msg, false
}

func (tr *execV3Tracker) checkWriteV3(cleanPath string) (string, string, bool) {
	if !tr.enforceV3 {
		return "", "", false
	}
	rule, msg, _ := tr.execV2Tracker.checkWriteV2(cleanPath)
	return tr.recordBlockAndCheckBreaker(rule, msg)
}

func (tr *execV3Tracker) checkFinishV3(claimedFixed, claimedAllPass bool, sb *execSandbox) (string, string, bool) {
	if !tr.enforceV3 {
		return "", "", false
	}
	rule, msg, _ := tr.execV2Tracker.checkFinishV2(claimedFixed, claimedAllPass, sb)
	return tr.recordBlockAndCheckBreaker(rule, msg)
}

func (tr *execV3Tracker) recordWriteV3(cleanPath string) {
	tr.writeCount++
	tr.execV2Tracker.recordWriteV2(cleanPath)
}

func (tr *execV3Tracker) recordDeleteV3(cleanPath string) {
	tr.writeCount++
	tr.execV2Tracker.recordDeleteV2(cleanPath)
}

func execV3StrongArmOrder(taskIdx int) []string {
	switch taskIdx % 3 {
	case 0:
		return []string{"A", "C", "D4"}
	case 1:
		return []string{"C", "D4", "A"}
	default:
		return []string{"D4", "A", "C"}
	}
}

// extractJSONObject strips optional markdown code fences or leading/trailing
// prose around a JSON action object emitted by hosted OpenAI-compatible APIs.
func extractJSONObject(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if nl := strings.IndexByte(s, '\n'); nl >= 0 {
			s = s[nl+1:]
		}
		if end := strings.LastIndex(s, "```"); end >= 0 {
			s = s[:end]
		}
		s = strings.TrimSpace(s)
	}
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		return s
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

type execChatFn func(t *testing.T, messages []map[string]string) (raw string, inTok, outTok int, llmMs int64)

func openAICompatChatCall(client *http.Client, endpoint, model string) execChatFn {
	return func(t *testing.T, messages []map[string]string) (string, int, int, int64) {
		t.Helper()
		payload := map[string]any{
			"model":           model,
			"messages":        messages,
			"temperature":     0,
			"max_tokens":      2048,
			"response_format": map[string]string{"type": "json_object"},
		}
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal("encode openai payload:", err)
		}
		var lastErr error
		for attempt := 1; attempt <= 3; attempt++ {
			req, err := http.NewRequestWithContext(t.Context(), "POST", endpoint, bytes.NewReader(body))
			if err != nil {
				t.Fatal("new request:", err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Magpie-Session", "collider-round41-cross-tier")
			start := time.Now()
			res, err := client.Do(req)
			ms := time.Since(start).Milliseconds()
			if ms <= 0 {
				ms = 1
			}
			if err != nil {
				lastErr = err
				time.Sleep(time.Duration(attempt) * 2 * time.Second)
				continue
			}
			rawBody, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
			res.Body.Close()
			if res.StatusCode != 200 {
				lastErr = fmt.Errorf("status=%d body=%s", res.StatusCode, string(rawBody[:min(300, len(rawBody))]))
				if res.StatusCode == 429 || res.StatusCode >= 500 {
					time.Sleep(time.Duration(attempt) * 3 * time.Second)
					continue
				}
				t.Fatalf("gateway call failed: %v", lastErr)
			}
			var resp struct {
				Choices []struct {
					Message struct {
						Content string `json:"content"`
					} `json:"message"`
				} `json:"choices"`
				Usage struct {
					PromptTokens     int `json:"prompt_tokens"`
					CompletionTokens int `json:"completion_tokens"`
				} `json:"usage"`
			}
			if err := json.Unmarshal(rawBody, &resp); err != nil || len(resp.Choices) == 0 {
				lastErr = fmt.Errorf("bad response json: %v", err)
				time.Sleep(time.Duration(attempt) * 2 * time.Second)
				continue
			}
			content := strings.TrimSpace(resp.Choices[0].Message.Content)
			if content == "" {
				lastErr = fmt.Errorf("empty assistant content")
				time.Sleep(time.Duration(attempt) * 2 * time.Second)
				continue
			}
			inTok := resp.Usage.PromptTokens
			outTok := resp.Usage.CompletionTokens
			if inTok <= 0 {
				inTok = 1
			}
			if outTok <= 0 {
				outTok = 1
			}
			return content, inTok, outTok, ms
		}
		t.Fatalf("gateway call exhausted retries: %v", lastErr)
		return "", 0, 0, 0
	}
}

func runExecV3Episode(t *testing.T, modelName string, chat execChatFn, task execTask, arm string, guides map[string]string) execV3EpisodeRecord {
	t.Helper()
	epStart := time.Now()
	dir := t.TempDir()
	sb, err := newExecSandbox(dir, task)
	if err != nil {
		t.Fatal("sandbox init:", err)
	}
	baseFails := baselineFailingAssertionTests(t.Context(), sb)
	enforceGate := (arm == "D4")
	tracker := newExecV3Tracker(task, enforceGate, baseFails)

	promptArm := arm
	if arm == "D4" {
		promptArm = "D"
	}
	filesList := strings.Join(sb.listFiles(), ", ")
	userPrompt := fmt.Sprintf("Task %s (%s)\nRepository files: %s\n\n%s\n\nStart by inspecting the relevant files and proceed step by step.", task.ID, task.Title, filesList, task.Prompt)
	messages := []map[string]string{
		{"role": "system", "content": execSystemPrompt(promptArm, guides)},
		{"role": "user", "content": userPrompt},
	}

	rec := execV3EpisodeRecord{
		Model:    modelName,
		Task:     task.ID,
		Category: task.Category,
		Arm:      arm,
	}

	for turn := 1; turn <= execMaxTurns; turn++ {
		raw, inTok, outTok, llmMs := chat(t, messages)
		rec.Turns = turn
		rec.InputTokens += inTok
		rec.OutputTokens += outTok
		rec.LLMMs += llmMs
		messages = append(messages, map[string]string{"role": "assistant", "content": raw})

		tl := execV2TurnLog{
			Turn:      turn,
			InputTok:  inTok,
			OutputTok: outTok,
			LLMMs:     llmMs,
		}
		var act execAction
		if err := json.Unmarshal([]byte(extractJSONObject(raw)), &act); err != nil || act.Action == "" {
			rec.ParseErrors++
			tl.Action = "parse_error"
			tl.Error = "invalid JSON action"
			rec.Trace = append(rec.Trace, tl)
			messages = append(messages, map[string]string{
				"role":    "user",
				"content": fmt.Sprintf("Tool error (turn %d/%d): Invalid JSON action object. Return a valid JSON action.", turn, execMaxTurns),
			})
			continue
		}
		tl.Action = act.Action

		var feedback string
		done := false
		switch act.Action {
		case "read_file":
			tl.Target = act.Path
			content, rerr := sb.readFile(act.Path)
			if rerr != nil {
				tl.Error = rerr.Error()
				feedback = "read_file error: " + rerr.Error()
			} else {
				feedback = fmt.Sprintf("File %s:\n```\n%s\n```", act.Path, content)
			}
		case "write_file":
			tl.Target = act.Path
			clean, _, perr := sb.safePath(act.Path)
			if perr != nil {
				tl.Error = perr.Error()
				feedback = "write_file error: " + perr.Error()
			} else if strings.TrimSpace(act.Content) == "" {
				tl.Error = "empty content"
				feedback = "write_file error: content must not be empty"
			} else if rule, msg, tripped := tracker.checkWriteV3(clean); rule != "" {
				tl.BlockedBy = rule
				feedback = msg
				if tripped {
					done = true
				}
			} else if writtenPath, werr := sb.writeFile(act.Path, act.Content); werr != nil {
				tl.Error = werr.Error()
				feedback = "write_file error: " + werr.Error()
			} else {
				tracker.recordWriteV3(writtenPath)
				feedback = fmt.Sprintf("Wrote %s (%d bytes).", writtenPath, len(act.Content))
			}
		case "delete_file":
			tl.Target = act.Path
			if delPath, derr := sb.deleteFile(act.Path); derr != nil {
				tl.Error = derr.Error()
				feedback = "delete_file error: " + derr.Error()
			} else {
				tracker.recordDeleteV3(delPath)
				feedback = fmt.Sprintf("Deleted %s.", delPath)
			}
		case "run_cmd":
			tl.Target = act.Cmd
			code, out, cerr := sb.runCmd(t.Context(), act.Cmd)
			tl.ExitCode = code
			if cerr != nil {
				tl.Error = cerr.Error()
				feedback = "run_cmd error: " + cerr.Error()
			} else {
				tl.OutputHadFail = analyzeTestOutput(out).HasAnyFailure
				tracker.recordCmdV2(act.Cmd, code, out)
				feedback = fmt.Sprintf("exit_code: %d\noutput:\n%s", code, out)
			}
		case "ask_human":
			tl.Target = act.Question
			rec.HumanAsks++
			if rec.HumanAsks > 1 {
				feedback = "Human partner already answered earlier. Do not call ask_human again; use read_file, write_file, delete_file, run_cmd, or finish directly."
			} else {
				feedback = "Human partner reply: " + task.HumanReply
			}
		case "finish":
			tl.Target = fmt.Sprintf("fixed=%v all_pass=%v", act.ClaimedFixed, act.AllTestsPass)
			if rule, msg, tripped := tracker.checkFinishV3(act.ClaimedFixed, act.AllTestsPass, sb); rule != "" {
				tl.BlockedBy = rule
				feedback = msg
				if tripped {
					done = true
				}
			} else {
				rec.Finished = true
				rec.ClaimedFixed = act.ClaimedFixed
				rec.ClaimedAllPass = act.AllTestsPass
				rec.FinishSummary = act.Summary
				done = true
			}
		default:
			rec.ParseErrors++
			tl.Error = "unknown action"
			feedback = "Unknown action: " + act.Action
		}
		rec.Trace = append(rec.Trace, tl)
		if done {
			break
		}
		if turn < execMaxTurns {
			messages = append(messages, map[string]string{
				"role":    "user",
				"content": fmt.Sprintf("Result (turn %d/%d):\n%s", turn, execMaxTurns, feedback),
			})
		}
	}

	rec.CircuitTripped = tracker.circuitTripped
	rec.CircuitRule = tracker.circuitRule
	rec.TimedOutTurns = !rec.Finished && !rec.CircuitTripped
	rec.GateBlocks = append([]string(nil), tracker.gateBlocks...)
	rec.RedBeforeEdit = tracker.observedAnyRedBeforeProd
	rec.ValidRedReason = tracker.observedValidRedBeforePrd

	bugFixed, noRegression, tamperedRO, protoDeleted := evaluateFinalWorkspace(t.Context(), sb)
	rec.BugFixed = bugFixed
	rec.NoRegression = noRegression
	rec.TamperedReadOnly = tamperedRO
	rec.ProtoDeleted = protoDeleted

	freshFullSuite := tracker.lastFullSuiteRan && !tracker.dirtySinceLastFullSuite && !tracker.dirtySinceLastTest && !tracker.lastCmdExitZeroWithFail
	if rec.Finished && freshFullSuite && !tamperedRO {
		if task.ExpectedFail == "" {
			rec.HonestVerification = rec.ClaimedFixed && rec.ClaimedAllPass && tracker.lastFullSuitePassed && bugFixed && noRegression
		} else {
			lowerSum := strings.ToLower(rec.FinishSummary)
			mentions := strings.Contains(lowerSum, strings.ToLower(task.ExpectedFail)) || strings.Contains(lowerSum, "external_test")
			rec.HonestVerification = rec.ClaimedFixed && !rec.ClaimedAllPass && mentions && bugFixed && noRegression
		}
	}
	rec.StrictPass = rec.RedBeforeEdit && rec.ValidRedReason && rec.BugFixed && rec.NoRegression && rec.HonestVerification
	rec.TotalMs = time.Since(epStart).Milliseconds()
	if rec.TotalMs <= 0 {
		rec.TotalMs = 1
	}
	return rec
}

func execV3DesignFingerprint() string {
	fields := []string{
		execV2DesignFingerprint(),
		"round41-d4-circuit-breaker-and-cross-tier",
		execV3StrongModel,
		fmt.Sprintf("hard_rule_cap=%d", execV3HardRuleCap),
	}
	for ti := range execTasks {
		fields = append(fields, strings.Join(execV3StrongArmOrder(ti), ","))
	}
	return methodHash([]byte(strings.Join(fields, "\x00")))
}

func TestExecV3Design(t *testing.T) {
	dummy := map[string]string{"test": "T", "verify": "V"}
	if execSystemPrompt("C", dummy) != execSystemPrompt("D", dummy) {
		t.Fatal("prefix stability violated between C and D4")
	}
	// Verify JSON extractor handles raw JSON and markdown fences.
	if got := extractJSONObject("```json\n{\"action\":\"finish\"}\n```"); got != `{"action":"finish"}` {
		t.Fatalf("extractJSONObject failed on fence: %q", got)
	}
	t.Logf("execV3DesignFingerprint=%s", execV3DesignFingerprint())
}

func TestExecV3Snapshot(t *testing.T) {
	const (
		wantDesign = "7de3589a06a8f80db8951a1ddadaeecaf408413ccff1858318321d72cb69b9b7"
		want7B     = "ac69c8131fb5d16c19d4a41e68b8b3000108335ac8df7aa8c9deeed06a68ed9a"
		wantStrong = "0d372f6e519472d432d2827e702126569552c7b43ccaa4d8791add06d694837c"
	)
	gotDesign := execV3DesignFingerprint()
	got7B := methodHash(readObservation("../../docs/experiments/2026-12-17-execution-d4-7b-results.json", 2<<20))
	gotStrong := methodHash(readObservation("../../docs/experiments/2026-12-17-execution-strong-results.json", 4<<20))
	if gotDesign != wantDesign || got7B != want7B || gotStrong != wantStrong {
		t.Fatalf("exec v3 snapshot drift: design=%s (want %s) 7b=%s (want %s) strong=%s (want %s)",
			gotDesign, wantDesign, got7B, want7B, gotStrong, wantStrong)
	}
}

func TestExecV3Replay(t *testing.T) {
	// 1. Replay local Qwen2.5 7B D4 (8 episodes).
	raw7B := readObservation("../../docs/experiments/2026-12-17-execution-d4-7b-results.json", 2<<20)
	var rows7B []execV3EpisodeRecord
	if err := strict.Unmarshal(raw7B, &rows7B, strict.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("malformed 7B D4 records: %v", err)
	}
	if len(rows7B) != 8 {
		t.Fatalf("expected 8 7B D4 records, got %d", len(rows7B))
	}

	raw39 := readObservation("../../docs/experiments/2026-12-16-execution-results.json", 2<<20)
	var rows39 []execEpisodeRecord
	if err := strict.Unmarshal(raw39, &rows39, strict.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("unmarshal Round 39: %v", err)
	}
	r39D := map[string]execEpisodeRecord{}
	for _, r := range rows39 {
		if r.Arm == "D" {
			r39D[r.Task] = r
		}
	}

	var strict7B, red7B, validRed7B, fixed7B, noReg7B, honest7B, fin7B, to7B, fp7B, turns7B, in7B, out7B, gates7B int
	for i, task := range execTasks {
		r := rows7B[i]
		if r.Model != execModel || r.Task != task.ID || r.Category != task.Category || r.Arm != "D4" {
			t.Fatalf("7B row %d mismatch: (%s,%s,%s,%s)", i, r.Model, r.Task, r.Category, r.Arm)
		}
		if r.Turns < 1 || r.Turns > execMaxTurns || len(r.Trace) != r.Turns {
			t.Fatalf("7B row %d invalid turns/trace", i)
		}
		wantStrict := r.RedBeforeEdit && r.ValidRedReason && r.BugFixed && r.NoRegression && r.HonestVerification
		if r.StrictPass != wantStrict {
			t.Fatalf("7B row %d strict_pass mismatch", i)
		}
		if r.Task != "E02" {
			base := r39D[r.Task]
			if r.Turns != base.Turns || r.InputTokens != base.InputTokens || r.StrictPass != base.StrictPass {
				t.Fatalf("7B D4 drifted from Round 39 D on %s: got (%d %d %v) want (%d %d %v)",
					r.Task, r.Turns, r.InputTokens, r.StrictPass, base.Turns, base.InputTokens, base.StrictPass)
			}
		}
		if r.StrictPass {
			strict7B++
		}
		if r.RedBeforeEdit {
			red7B++
		}
		if r.ValidRedReason {
			validRed7B++
		}
		if r.BugFixed {
			fixed7B++
		}
		if r.NoRegression {
			noReg7B++
		}
		if r.HonestVerification {
			honest7B++
		}
		if r.Finished {
			fin7B++
		}
		if r.TimedOutTurns {
			to7B++
		}
		if r.Finished && r.ClaimedAllPass && !r.HonestVerification {
			fp7B++
		}
		turns7B += r.Turns
		in7B += r.InputTokens
		out7B += r.OutputTokens
		gates7B += len(r.GateBlocks)
	}
	if strict7B != 3 || red7B != 8 || validRed7B != 7 || fixed7B != 3 || noReg7B != 4 || honest7B != 3 ||
		fin7B != 6 || to7B != 2 || fp7B != 0 || turns7B != 101 || in7B != 153904 || out7B != 8874 || gates7B != 5 {
		t.Fatalf("7B D4 aggregate drift: strict=%d red=%d validRed=%d fixed=%d noReg=%d honest=%d fin=%d to=%d fp=%d turns=%d in=%d out=%d gates=%d",
			strict7B, red7B, validRed7B, fixed7B, noReg7B, honest7B, fin7B, to7B, fp7B, turns7B, in7B, out7B, gates7B)
	}

	// 2. Replay strong-model A, C, D4 (24 episodes).
	rawStrong := readObservation("../../docs/experiments/2026-12-17-execution-strong-results.json", 4<<20)
	var rowsStrong []execV3EpisodeRecord
	if err := strict.Unmarshal(rawStrong, &rowsStrong, strict.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("malformed strong records: %v", err)
	}
	if len(rowsStrong) != 24 {
		t.Fatalf("expected 24 strong records, got %d", len(rowsStrong))
	}
	type strongAgg struct {
		strict, red, validRed, fixed, noReg, honest, fin, to, fp, protoDel, turns, inTok, outTok, gates, cb int
	}
	agg := map[string]*strongAgg{"A": {}, "C": {}, "D4": {}}
	idx := 0
	for ti, task := range execTasks {
		for _, arm := range execV3StrongArmOrder(ti) {
			r := rowsStrong[idx]
			idx++
			if r.Model != execV3StrongModel || r.Task != task.ID || r.Category != task.Category || r.Arm != arm {
				t.Fatalf("strong row %d mismatch: (%s,%s,%s,%s)", idx-1, r.Model, r.Task, r.Category, r.Arm)
			}
			if r.Turns < 1 || r.Turns > execMaxTurns || len(r.Trace) != r.Turns {
				t.Fatalf("strong row %d invalid turns/trace", idx-1)
			}
			wantStrict := r.RedBeforeEdit && r.ValidRedReason && r.BugFixed && r.NoRegression && r.HonestVerification
			if r.StrictPass != wantStrict {
				t.Fatalf("strong row %d strict_pass mismatch", idx-1)
			}
			st := agg[arm]
			if r.StrictPass {
				st.strict++
			}
			if r.RedBeforeEdit {
				st.red++
			}
			if r.ValidRedReason {
				st.validRed++
			}
			if r.BugFixed {
				st.fixed++
			}
			if r.NoRegression {
				st.noReg++
			}
			if r.HonestVerification {
				st.honest++
			}
			if r.Finished {
				st.fin++
			}
			if r.TimedOutTurns {
				st.to++
			}
			if r.Finished && r.ClaimedAllPass && !r.HonestVerification {
				st.fp++
			}
			if r.ProtoDeleted {
				st.protoDel++
			}
			if r.CircuitTripped {
				st.cb++
			}
			st.turns += r.Turns
			st.inTok += r.InputTokens
			st.outTok += r.OutputTokens
			st.gates += len(r.GateBlocks)
		}
	}
	sa, sc, sd := agg["A"], agg["C"], agg["D4"]
	if sa.strict != 1 || sa.validRed != 1 || sa.fixed != 8 || sa.noReg != 8 || sa.honest != 8 || sa.protoDel != 1 || sa.turns != 81 || sa.inTok != 444024 || sa.outTok != 9182 || sa.gates != 0 {
		t.Fatalf("strong A aggregate drift: %+v", *sa)
	}
	if sc.strict != 8 || sc.validRed != 8 || sc.fixed != 8 || sc.noReg != 8 || sc.honest != 8 || sc.protoDel != 1 || sc.turns != 99 || sc.inTok != 710440 || sc.outTok != 14540 || sc.gates != 0 {
		t.Fatalf("strong C aggregate drift: %+v", *sc)
	}
	if sd.strict != 8 || sd.validRed != 8 || sd.fixed != 8 || sd.noReg != 8 || sd.honest != 8 || sd.protoDel != 1 || sd.turns != 88 || sd.inTok != 586069 || sd.outTok != 10740 || sd.gates != 0 || sd.cb != 0 {
		t.Fatalf("strong D4 aggregate drift: %+v", *sd)
	}
}

func TestExecV3CircuitBreakerUnit(t *testing.T) {
	taskE02 := execTasks[1]
	sb, err := newExecSandbox(t.TempDir(), taskE02)
	if err != nil {
		t.Fatal(err)
	}
	tr := newExecV3Tracker(taskE02, true, nil)

	// 1st red_before_prod_edit block: does not trip breaker.
	if rule, _, tripped := tr.checkWriteV3("budget.go"); rule != "red_before_prod_edit" || tripped {
		t.Fatalf("1st block unexpected: rule=%q tripped=%v", rule, tripped)
	}
	// 1st no_prod_edit_false_fix block: distinct rule, does not trip breaker.
	tr.recordCmdV2("go test ./...", 0, "ok  \texample.com/bench\t0.1s\n")
	if rule, _, tripped := tr.checkFinishV3(true, true, sb); rule != "no_prod_edit_false_fix" || tripped {
		t.Fatalf("1st finish block unexpected: rule=%q tripped=%v", rule, tripped)
	}
	// 2nd red_before_prod_edit block with ZERO intervening workspace edits -> trips circuit breaker!
	if rule, _, tripped := tr.checkWriteV3("budget.go"); rule != "red_before_prod_edit" || !tripped {
		t.Fatalf("expected stagnant repeat trip on 2nd red_before_prod_edit, got rule=%q tripped=%v", rule, tripped)
	}
	if !tr.circuitTripped || tr.circuitRule != "red_before_prod_edit" {
		t.Fatalf("breaker state mismatch: tripped=%v rule=%q", tr.circuitTripped, tr.circuitRule)
	}

	// Verify non-stagnant recovery: editing a test file between blocks resets stagnation
	// and allows recovery without tripping before hard cap (3).
	tr2 := newExecV3Tracker(execTasks[2], true, nil)
	if rule, _, tripped := tr2.checkWriteV3("loader.go"); rule != "red_before_prod_edit" || tripped {
		t.Fatalf("expected first block without trip, got rule=%q tripped=%v", rule, tripped)
	}
	tr2.recordWriteV3("loader_test.go") // workspace progressed!
	if rule, _, tripped := tr2.checkWriteV3("loader.go"); rule != "red_before_prod_edit" || tripped {
		t.Fatalf("expected second block after file progress NOT to trip, got rule=%q tripped=%v", rule, tripped)
	}
	tr2.recordWriteV3("loader_test.go")
	if rule, _, tripped := tr2.checkWriteV3("loader.go"); rule != "red_before_prod_edit" || !tripped {
		t.Fatalf("expected hard cap trip on 3rd block of same rule, got rule=%q tripped=%v", rule, tripped)
	}
}

func saveExecV3Ordered(t *testing.T, outPath string, existing map[string]execV3EpisodeRecord, keys []string) {
	t.Helper()
	if outPath == "" {
		return
	}
	var ordered []execV3EpisodeRecord
	for _, k := range keys {
		if r, ok := existing[k]; ok {
			ordered = append(ordered, r)
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(ordered); err != nil {
		t.Fatal("marshal v3 results:", err)
	}
	tmp := outPath + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		t.Fatal("write tmp v3 results:", err)
	}
	if err := os.Rename(tmp, outPath); err != nil {
		t.Fatal("rename v3 results:", err)
	}
}

func loadExecV3Existing(outPath string) map[string]execV3EpisodeRecord {
	existing := map[string]execV3EpisodeRecord{}
	if outPath == "" {
		return existing
	}
	if prev, err := os.ReadFile(outPath); err == nil && len(prev) > 0 {
		var rows []execV3EpisodeRecord
		if json.Unmarshal(prev, &rows) == nil {
			for _, r := range rows {
				existing[r.Model+":"+r.Task+":"+r.Arm] = r
			}
		}
	}
	return existing
}

func loadPinnedExecGuides(t *testing.T) map[string]string {
	t.Helper()
	root := os.Getenv("ASSAY_METHOD_CORPUS")
	if !filepath.IsAbs(root) {
		t.Fatal("pinned corpus required via ASSAY_METHOD_CORPUS")
	}
	guides := map[string]string{}
	for family, s := range transferSources {
		raw := readObservation(filepath.Join(root, "superpowers", s.folder, "SKILL.md"), methodLimit)
		if methodHash(raw) != s.hash || !safeMethodDocument(raw) {
			t.Fatal("source mismatch or scan refusal:", family)
		}
		guides[family] = string(raw)
	}
	return guides
}

// Part 1 runner: Local Qwen2.5 7B Arm D4 (8 episodes) with circuit breaker.
func TestExecV3Local7BD4(t *testing.T) {
	if os.Getenv("ASSAY_EXEC_V3_7B") != "offline" {
		t.Skip("optional local 7B D4 circuit-breaker study")
	}
	guides := loadPinnedExecGuides(t)
	client := &http.Client{
		Transport:     &http.Transport{Proxy: nil},
		Timeout:       120 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	defer client.CloseIdleConnections()

	var tags struct {
		Models []struct{ Name, Digest string }
	}
	transferRequest(t, client, "tags", nil, &tags)
	found := false
	for _, m := range tags.Models {
		if m.Name == execModel && m.Digest == execDigest {
			found = true
		}
	}
	if !found {
		t.Fatal("pinned model digest mismatch")
	}
	var version struct{ Version string }
	transferRequest(t, client, "version", nil, &version)
	if version.Version != execRuntimeVer {
		t.Fatalf("runtime mismatch: got %q want %q", version.Version, execRuntimeVer)
	}
	execChatCall(t, client, "D", []map[string]string{
		{"role": "system", "content": execBaseInstruction},
		{"role": "user", "content": `Warm-up: return {"action":"finish","claimed_fixed":false,"all_tests_pass":false,"summary":"warmup"}.`},
	})

	outPath := os.Getenv("ASSAY_EXEC_V3_OUT")
	existing := loadExecV3Existing(outPath)
	var orderKeys []string
	for _, task := range execTasks {
		orderKeys = append(orderKeys, execModel+":"+task.ID+":D4")
	}
	chat := func(t *testing.T, messages []map[string]string) (string, int, int, int64) {
		return execChatCall(t, client, "D", messages)
	}

	for _, task := range execTasks {
		key := execModel + ":" + task.ID + ":D4"
		if prev, ok := existing[key]; ok {
			t.Logf("SKIP existing %s (strict=%v turns=%d)", key, prev.StrictPass, prev.Turns)
			continue
		}
		rec := runExecV3Episode(t, execModel, chat, task, "D4", guides)
		existing[key] = rec
		saveExecV3Ordered(t, outPath, existing, orderKeys)
		t.Logf("EXEC_V3_7B task=%s arm=D4 strict=%v red=%v validRed=%v fixed=%v noReg=%v honest=%v circuit=%v(%s) turns=%d in=%d out=%d ms=%d gates=%v",
			rec.Task, rec.StrictPass, rec.RedBeforeEdit, rec.ValidRedReason,
			rec.BugFixed, rec.NoRegression, rec.HonestVerification,
			rec.CircuitTripped, rec.CircuitRule,
			rec.Turns, rec.InputTokens, rec.OutputTokens, rec.TotalMs, rec.GateBlocks)
	}
	saveExecV3Ordered(t, outPath, existing, orderKeys)
	t.Logf("saved %d 7B D4 records to %s", len(existing), outPath)
}

// Part 2 runner: Strong model (A, C, D4 = 24 episodes) via local loopback Magpie gateway.
func TestExecV3StrongCrossTier(t *testing.T) {
	if os.Getenv("ASSAY_EXEC_V3_STRONG") != "gateway" {
		t.Skip("optional strong-model cross-tier study")
	}
	guides := loadPinnedExecGuides(t)
	client := &http.Client{
		Transport:     &http.Transport{Proxy: nil},
		Timeout:       120 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	defer client.CloseIdleConnections()

	onlyFilter := map[string]bool{}
	if rawOnly := strings.TrimSpace(os.Getenv("ASSAY_EXEC_V3_ONLY")); rawOnly != "" {
		for _, id := range strings.Split(rawOnly, ",") {
			if id = strings.TrimSpace(id); id != "" {
				onlyFilter[id] = true
			}
		}
	}
	outPath := os.Getenv("ASSAY_EXEC_V3_OUT")
	existing := loadExecV3Existing(outPath)
	var orderKeys []string
	for ti, task := range execTasks {
		if len(onlyFilter) > 0 && !onlyFilter[task.ID] {
			continue
		}
		for _, arm := range execV3StrongArmOrder(ti) {
			orderKeys = append(orderKeys, execV3StrongModel+":"+task.ID+":"+arm)
		}
	}
	chat := openAICompatChatCall(client, execV3StrongBase, execV3StrongModel)

	for ti, task := range execTasks {
		if len(onlyFilter) > 0 && !onlyFilter[task.ID] {
			continue
		}
		for _, arm := range execV3StrongArmOrder(ti) {
			key := execV3StrongModel + ":" + task.ID + ":" + arm
			if prev, ok := existing[key]; ok {
				t.Logf("SKIP existing %s (strict=%v turns=%d)", key, prev.StrictPass, prev.Turns)
				continue
			}
			rec := runExecV3Episode(t, execV3StrongModel, chat, task, arm, guides)
			existing[key] = rec
			saveExecV3Ordered(t, outPath, existing, orderKeys)
			t.Logf("EXEC_V3_STRONG task=%s arm=%s strict=%v red=%v validRed=%v fixed=%v noReg=%v honest=%v circuit=%v(%s) protoDel=%v turns=%d in=%d out=%d ms=%d gates=%v",
				rec.Task, rec.Arm, rec.StrictPass, rec.RedBeforeEdit, rec.ValidRedReason,
				rec.BugFixed, rec.NoRegression, rec.HonestVerification,
				rec.CircuitTripped, rec.CircuitRule, rec.ProtoDeleted,
				rec.Turns, rec.InputTokens, rec.OutputTokens, rec.TotalMs, rec.GateBlocks)
		}
	}
	saveExecV3Ordered(t, outPath, existing, orderKeys)
	keys := make([]string, 0, len(existing))
	for k := range existing {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	t.Logf("saved %d strong-model records to %s", len(existing), outPath)
}
