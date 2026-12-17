package cli

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestPassageFactModeOptIn(t *testing.T) {
	cmd, _, err := newMethodCmd().Find([]string{"passages"})
	if err != nil || cmd.Flags().Lookup("facts") == nil {
		t.Fatal("missing opt-in")
	}
	file := loopInput(t, passageFixture)
	for _, args := range [][]string{{"--facts"}, {"--facts", "--constrained"}, {"--facts", "--critic-model", "offline", "--proposal", "-"}} {
		out, _, err := runCLI(t, append([]string{"loop", "method", "passages", file, "--revision", "test"}, args...)...)
		if exitStatus(io.Discard, err) != 2 || strings.TrimSpace(out) != `{"status":"invalid"}` {
			t.Fatal("missing gateway or schema was accepted")
		}
	}
}

func TestPassageFactModeReadsRolesWithoutLeakingAnswers(t *testing.T) {
	// Corrector and recipient must not be conflated. Scope is classified
	// without sending the proposed range to the model.
	doc := "For every bug fix, wait for the user to correct the diagnosis before editing the file."
	answers := []string{"user", "both", "match", "bug_repair", "forward", "not_seen"}
	calls := 0
	stage := criticFake(func(ctx context.Context, system, payload, space string) (json.RawMessage, error) {
		var input map[string]json.RawMessage
		if json.Unmarshal([]byte(payload), &input) != nil || len(input) != 4 || input["units"] == nil || input["A"] == nil || input["B"] == nil || input["selected_id"] == nil || space != "" || strings.Contains(payload, "fix_request") || strings.Contains(payload, "rationale") {
			t.Fatal("unexpected model input")
		}
		answer := answers[calls]
		calls++
		return json.Marshal(map[string]any{"answer": answer, "evidence_id": 1})
	})
	ctx := context.WithValue(constrainedPassageContext(t.Context()), passageFactsKey{}, true)
	data := passageInput(doc, `{"evidence_id":1,"scope":"fix_request","before":"correction","after":"change"}`)
	r, ok := proposePassages(ctx, []byte(doc), "test", data, stage)
	if !ok || calls != 6 || len(r.Candidates) != 1 {
		t.Fatal("incomplete review", calls)
	}
	c := r.Candidates[0]
	if c.Critic != nil || c.Facts == nil || c.Facts.Status != "supported" || len(c.Facts.Checks) != 6 || c.Facts.Checks[0].Answer != "user" {
		t.Fatalf("wrong role or mode: %+v", c.Facts)
	}
	b, err := json.Marshal(r)
	if err != nil || strings.Contains(string(b), "diagnosis") || strings.Contains(string(b), "review_digest") {
		t.Fatal("unredacted reply or unintended authorization")
	}
}

func TestPassageFactsExposeUncitedBoundaries(t *testing.T) {
	r := methodRule{Before: "check_failed", After: "go_non_test_edit", Scope: "fix_request"}
	candidate := passageCandidate{Conditions: []int{2, 4}, Exceptions: []int{8}}
	res := factReport{Status: "insufficient", Checks: []factCheck{
		{"action", "missing", 2}, {"scope", "conditional", 4}, {"exception", "not_seen", 5},
	}}
	got := assembleReview(r, candidate, res)
	if len(got.Uncited) != 2 || got.Uncited[0] != 2 || got.Uncited[1] != 8 || len(got.Missing) != 3 || got.Joint != "unavailable" || got.TaskEvidence != [2]string{"failed_project_check", "other_go_file_receipt"} {
		t.Fatal(got)
	}
}

func TestPassageFactModeStableLocations(t *testing.T) {
	// New inflections must not join a previously standalone condition to
	// its surrounding paragraphs and silently shift a saved evidence ID.
	s := "Background.\nFor a bug fix, get a failing result before editing the file.\nFollow-up.\n\nEdit a file before reporting completion."
	units := indexPassages([]byte(s))
	if len(units) != 4 || units[1].Kind != "paragraph" || units[1].Start != 2 || units[1].End != 2 || units[3].ID != 4 || units[3].Start != 5 {
		t.Fatal("original locations lost")
	}
}

func TestPassageFactConflictSurvivesAgreement(t *testing.T) {
	r := methodRule{Scope: "any_task", Before: "change", After: "completion"}
	candidate := passageCandidate{Semantics: semanticResult{Status: "supported"}, Conflict: true}
	report := runFacts(&factsStage{}, "")
	if report.Status != "supported" || assembleReview(r, candidate, report).Joint != "conflict" {
		t.Fatal("opposite proposal hidden by a favorable model reading")
	}
	candidate.Conflict = false
	if assembleReview(r, candidate, report).Joint != "both_supported" {
		t.Fatal("independent agreement lost")
	}
}

func TestPassageFactModeNoPartialReview(t *testing.T) {
	ctx := constrainedPassageContext(t.Context())
	ctx = context.WithValue(ctx, passageFactsKey{}, true)
	stage := criticFake(func(context.Context, string, string, string) (json.RawMessage, error) {
		t.Fatal("a malformed batch reached inference")
		return nil, nil
	})
	bad := passageInput(passageFixture, passageItem+","+strings.Replace(passageItem, "3", "99", 1))
	if _, ok := proposePassages(ctx, []byte(passageFixture), "demo", bad, stage); ok {
		t.Fatal("partial batch accepted")
	}
}
