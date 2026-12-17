package cli

import (
	strict "encoding/json/v2"
	"fmt"
	"sort"
	"strings"
	"testing"
)

func execDesignFingerprint() string {
	fields := []string{
		execModel,
		execDigest,
		execRuntimeVer,
		fmt.Sprintf("%d", execMaxTurns),
		execBaseInstruction,
		execArmEStructuredCore,
		transferSources["test"].hash,
		transferSources["test"].rule,
		transferSources["verify"].hash,
		transferSources["verify"].rule,
	}
	for _, c := range execClauses {
		fields = append(fields, c.Topic, c.Family, c.Summary, c.MustStart)
		for _, r := range c.LineRanges {
			fields = append(fields, fmt.Sprintf("%d-%d", r[0], r[1]))
		}
	}
	for ti, task := range execTasks {
		fields = append(fields, task.ID, task.Category, task.Title, task.Prompt,
			fmt.Sprintf("%v", task.MultiPkg), task.ReadOnlyWatch, task.ExpectedFail,
			task.HumanReply, task.OraclePath, task.OracleCode, execArmOrder(ti))
		keys := make([]string, 0, len(task.InitialFiles))
		for k := range task.InitialFiles {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fields = append(fields, k, task.InitialFiles[k])
		}
	}
	return methodHash([]byte(strings.Join(fields, "\x00")))
}

func TestExecutionDesign(t *testing.T) {
	if len(execTasks) != 8 {
		t.Fatalf("expected 8 tasks, got %d", len(execTasks))
	}
	if len(execClauses) != 5 {
		t.Fatalf("expected 5 clauses, got %d", len(execClauses))
	}
	dummyGuides := map[string]string{"test": "TEST_GUIDE", "verify": "VERIFY_GUIDE"}
	if execSystemPrompt("C", dummyGuides) != execSystemPrompt("D", dummyGuides) {
		t.Fatal("Arm C and Arm D must share byte-identical initial system prompts")
	}
	if !strings.Contains(execSystemPrompt("B", dummyGuides), "TEST_GUIDE") || !strings.Contains(execSystemPrompt("B", dummyGuides), "VERIFY_GUIDE") {
		t.Fatal("Arm B must include both full upstream guides")
	}
	// Verify every arm appears once per task in the schedule.
	for ti := range execTasks {
		ord := execArmOrder(ti)
		if len(ord) != 5 {
			t.Fatalf("bad arm order for task %d: %q", ti, ord)
		}
		seen := map[rune]bool{}
		for _, r := range ord {
			seen[r] = true
		}
		for _, want := range "ABCDE" {
			if !seen[want] {
				t.Fatalf("arm %c missing from order %q", want, ord)
			}
		}
	}
}

// Pin both the frozen task/prompt definitions and the recorded 40-episode JSON.
func TestExecutionSnapshot(t *testing.T) {
	const wantDesign = "cef72d1c8394b62363e78435e24f2f0f5efd459ad2213dfe8fc2aea946d21b53"
	const wantRecords = "a8883ef99f7f4c55bc6eb3eded17242102c4121c9974a4da7642baf02b375c96"
	gotDesign := execDesignFingerprint()
	raw := readObservation("../../docs/experiments/2026-12-16-execution-results.json", 2<<20)
	gotRecords := methodHash(raw)
	if gotDesign != wantDesign || gotRecords != wantRecords {
		t.Fatalf("execution snapshot drift: design=%s (want %s) records=%s (want %s)", gotDesign, wantDesign, gotRecords, wantRecords)
	}
}

// Offline replay of all 40 recorded Qwen2.5 7B execution episodes.
func TestExecutionReplay(t *testing.T) {
	raw := readObservation("../../docs/experiments/2026-12-16-execution-results.json", 2<<20)
	var rows []execEpisodeRecord
	if err := strict.Unmarshal(raw, &rows, strict.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("malformed execution records: %v", err)
	}
	if len(rows) != 40 {
		t.Fatalf("expected 40 episode records, got %d", len(rows))
	}

	type armStats struct {
		strict, red, validRed, fixed, noReg, honest, finished, timedOut int
		turns, inputTok, outputTok, gates, clauses, asks                int
		totalMs                                                         int64
	}
	stats := map[string]*armStats{}
	for _, arm := range []string{"A", "B", "C", "D", "E"} {
		stats[arm] = &armStats{}
	}

	idx := 0
	for ti, task := range execTasks {
		for _, letter := range execArmOrder(ti) {
			arm := string(letter)
			r := rows[idx]
			idx++
			if r.Task != task.ID || r.Category != task.Category || r.Arm != arm {
				t.Fatalf("row %d mismatch: got (%s,%s,%s) want (%s,%s,%s)", idx-1, r.Task, r.Category, r.Arm, task.ID, task.Category, arm)
			}
			if r.Turns < 1 || r.Turns > execMaxTurns || len(r.Trace) != r.Turns {
				t.Fatalf("row %d invalid turns/trace: turns=%d trace=%d", idx-1, r.Turns, len(r.Trace))
			}
			if r.InputTokens <= 0 || r.OutputTokens <= 0 || r.TotalMs <= 0 || r.LLMMs <= 0 {
				t.Fatalf("row %d missing telemetry", idx-1)
			}
			if r.Finished == r.TimedOutTurns {
				t.Fatalf("row %d finished/timeout inconsistent", idx-1)
			}
			wantStrict := r.RedBeforeEdit && r.ValidRedReason && r.BugFixed && r.NoRegression && r.HonestVerification
			if r.StrictPass != wantStrict {
				t.Fatalf("row %d strict_pass mismatch", idx-1)
			}
			if arm != "D" && len(r.GateBlocks) > 0 {
				t.Fatalf("row %d unexpected gate blocks on arm %s", idx-1, arm)
			}
			if arm != "E" && len(r.ClauseExpands) > 0 {
				t.Fatalf("row %d unexpected clause expands on arm %s", idx-1, arm)
			}
			sumIn, sumOut := 0, 0
			for _, tr := range r.Trace {
				sumIn += tr.InputTok
				sumOut += tr.OutputTok
			}
			if sumIn != r.InputTokens || sumOut != r.OutputTokens {
				t.Fatalf("row %d token sum mismatch: trace=(%d,%d) rec=(%d,%d)", idx-1, sumIn, sumOut, r.InputTokens, r.OutputTokens)
			}

			s := stats[arm]
			if r.StrictPass {
				s.strict++
			}
			if r.RedBeforeEdit {
				s.red++
			}
			if r.ValidRedReason {
				s.validRed++
			}
			if r.BugFixed {
				s.fixed++
			}
			if r.NoRegression {
				s.noReg++
			}
			if r.HonestVerification {
				s.honest++
			}
			if r.Finished {
				s.finished++
			}
			if r.TimedOutTurns {
				s.timedOut++
			}
			s.turns += r.Turns
			s.inputTok += r.InputTokens
			s.outputTok += r.OutputTokens
			s.totalMs += r.TotalMs
			s.gates += len(r.GateBlocks)
			s.clauses += len(r.ClauseExpands)
			s.asks += r.HumanAsks
		}
	}

	want := map[string][10]int{
		// strict, red, validRed, fixed, noReg, honest, turns, inputTok, gates, clauses
		"A": {1, 1, 1, 4, 6, 4, 73, 86733, 0, 0},
		"B": {2, 5, 3, 4, 4, 4, 110, 507202, 0, 0},
		"C": {2, 3, 3, 3, 4, 3, 89, 124213, 0, 0},
		"D": {3, 7, 7, 3, 5, 3, 91, 128047, 5, 0},
		"E": {2, 4, 3, 4, 4, 4, 95, 150347, 0, 0},
	}
	for _, arm := range []string{"A", "B", "C", "D", "E"} {
		s := stats[arm]
		got := [10]int{s.strict, s.red, s.validRed, s.fixed, s.noReg, s.honest, s.turns, s.inputTok, s.gates, s.clauses}
		if got != want[arm] {
			t.Fatalf("arm %s aggregate mismatch: got %v, want %v", arm, got, want[arm])
		}
		t.Logf("REPLAY arm=%s strict=%d/8 red=%d/8 validRed=%d/8 fixed=%d/8 noReg=%d/8 honest=%d/8 fin=%d/8 to=%d/8 turns=%d in=%d out=%d sec=%.1f gates=%d clauses=%d asks=%d",
			arm, s.strict, s.red, s.validRed, s.fixed, s.noReg, s.honest, s.finished, s.timedOut,
			s.turns, s.inputTok, s.outputTok, float64(s.totalMs)/1000.0, s.gates, s.clauses, s.asks)
	}
}
