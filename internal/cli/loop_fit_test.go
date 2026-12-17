package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"
)

func TestFitQuestions(t *testing.T) {
	var cases []struct {
		Scenario   string `json:"scenario"`
		Material   string `json:"material"`
		Answer     string `json:"answer"`
		Permission string `json:"permission"`
		Expected   string `json:"expected"`
	}
	if strict.Unmarshal(readObservation("../../docs/examples/clarification-actions.json", methodLimit), &cases, strict.RejectUnknownMembers(true)) != nil || len(cases) != 12 {
		t.Fatal("invalid cases")
	}
	counts := map[string]int{}
	for i, tc := range cases {
		a := clarificationActionFor(fitQuestion{tc.Material, tc.Answer, tc.Permission})
		if tc.Scenario == "" || a != tc.Expected {
			t.Errorf("case %d got %s", i+1, a)
		}
		counts[a]++
	}
	for _, k := range []string{"ask", "inspect", "reuse", "confirm", "unknown", "proceed"} {
		if counts[k] != 2 {
			t.Fatal("incomplete question coverage")
		}
	}
	for _, material := range []string{"yes", "no", "unknown"} {
		for _, answer := range []string{"provided", "prior_decision", "local_source", "user_only", "unknown"} {
			for _, permission := range []string{"granted", "not_needed", "required", "unknown"} {
				a := clarificationActionFor(fitQuestion{material, answer, permission})
				if a == "" || permission == "required" && a != "confirm" || permission == "unknown" && a != "unknown" || a == "ask" && (material != "yes" || answer != "user_only") {
					t.Fatal("permission or relevance bypassed")
				}
			}
		}
	}
}

func TestFitClarification(t *testing.T) {
	base := []string{"loop", "method", "applicability", "../../docs/examples/observability-guide.md", "--revision", "demo-1", "--line", "5", "--profile", "../../docs/examples/applicability-clarify.json", "--evidence", "../../docs/examples/observability-clarify.json"}
	out, _, err := runCLI(t, base...)
	var r fitReport
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Status != "review_only" || r.Question != "inspect" || r.Decision != "insufficient_evidence" || r.Baseline != (fitCounts{Eligible: 4, Known: 2, Matched: 1, Unknown: 2}) || r.Dimensions.Novelty != "unknown" {
		t.Fatal("incomplete observations misread")
	}
	for _, raw := range []string{"clarifying_question\",\"position", "observability-guide.md", "If the requirement", "\"subject\"", "\"task\""} {
		if strings.Contains(out, raw) {
			t.Fatal("private source echoed")
		}
	}
	for _, i := range []int{3, 5, 7, 9, 11} {
		args := append([]string{}, base...)
		args[i] = "other"
		if i == 7 {
			args[i] = "3"
		}
		if i == 3 {
			args[i] = loopInput(t, "---\ndisable-model-invocation: true\n---\n\nAsk clarifying questions.")
		}
		got, _, fail := runCLI(t, args...)
		if fail == nil || strings.TrimSpace(got) != `{"status":"invalid"}` {
			t.Errorf("invalid argument %d accepted", i)
		}
	}
}

func TestFitBaselineOnly(t *testing.T) {
	data := readObservation("../../docs/experiments/2026-12-15-ordinary-baseline.json", methodLimit)
	r, err := scoreLoopRecord(data)
	if err != nil || r.Baseline.Screened != 1 || r.Baseline.Excluded != 1 || r.Baseline.ReworkRate != nil || r.Trial.Screened != 0 {
		t.Fatal("excluded feature counted as a fix")
	}
	if _, err := scoreLoopRecord([]byte(strings.Replace(string(data), `"phase":"baseline"`, `"phase":"trial"`, 1))); err == nil {
		t.Fatal("trial without window")
	}
}

func TestFitPublicPreflight(t *testing.T) {
	docs := pinnedDocuments(t)
	var src []byte
	for _, d := range docs {
		if d.pack == "superpowers" && d.skill == "test-driven-development" {
			src = d.source
		}
	}
	plan := observability(src, "22f0b463e7a5", 10)
	if plan == nil || plan.Plans[0].Practice != "test_first" {
		t.Fatal("upstream changed")
	}
	e := filepath.Join("..", "..", "docs", "experiments")
	var profile fitInput
	if strict.Unmarshal(readObservation(filepath.Join(e, "2026-12-15-applicability-preflight.json"), methodLimit), &profile, strict.RejectUnknownMembers(true)) != nil {
		t.Fatal("invalid profile")
	}
	result := assessFit(plan.Plans[0], "22f0b463e7a5", profile, readObservation(filepath.Join(e, "2026-12-14-test-first.json"), methodLimit))
	if result == nil || result.Decision != "insufficient_evidence" || result.Baseline != (fitCounts{Eligible: 4, Unknown: 4, Excluded: 1}) || result.Trial != nil || result.ObservedDelta != nil || result.Dimensions.Cost != "unknown" || result.Dimensions.Falsifiability != "undefined" {
		t.Fatal("historical observability confused with benefit")
	}
}
