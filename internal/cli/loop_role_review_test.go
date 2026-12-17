package cli

import (
	"context"
	"encoding/json"
	strict "encoding/json/v2"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

func withDocumentRoles(t *testing.T) context.Context {
	return context.WithValue(t.Context(), passageRolesKey{}, true)
}

func TestRoleReviewPair(t *testing.T) {
	for _, tc := range []struct{ text, event, count string }{
		{"edit cart_test.go", "go_non_test_edit", "not_matched"},
		{"edit cart_test.go", "go_test_edit", "single"},
		{"edit cart_test.go, edit cart.go", "go_non_test_edit", "single"},
		{"Tests passed. Tests passed.", "check_passed", "multiple"},
		{"测试通过后宣布完成。", "completion", "single"},
		{"测试通过后宣布完成。", "check_passed", "single"},
		{"Run the checks.", "check_passed", "not_matched"},
	} {
		if got := mentionInAnchor(tc.event, tc.text); got != tc.count {
			t.Errorf("%s: %s", tc.event, got)
		}
	}
	src := "## Bad example\nTests pass before you report completion.\n\n## Steps\nRun the check.\n"
	proposal := passageInput(src, `{"evidence_id":2,"scope":"any_task","before":"check_passed","after":"completion"}`)
	plain, ok := proposePassages(scopedPassageContext(t.Context()), []byte(src), "demo", proposal, nil)
	if !ok || plain.Roles != nil || plain.Candidates[0].AnchorReview != nil {
		t.Fatal("plain mode changed")
	}
	report, ok := proposePassages(scopedPassageContext(withDocumentRoles(t)), []byte(src), "demo", proposal, nil)
	if !ok || len(report.Roles) == 0 || len(report.Candidates) != 1 {
		t.Fatal("missing role metadata")
	}
	info := report.Candidates[0].AnchorReview
	if info == nil || info.Review != "context_only" || info.Role != "counterexample" || info.EventMentions != [2]string{"single", "single"} || info.Receipts != [2]string{"passing_project_check", "assistant_completion_claim"} {
		t.Fatal("an example cannot establish a rule even with both actions present")
	}
	report.Roles, report.Candidates[0].AnchorReview = nil, nil
	if !reflect.DeepEqual(plain, report) {
		t.Fatal("role view changed original result")
	}
	if _, ok := proposePassages(withDocumentRoles(t), []byte(src+"\n"), "demo", proposal, nil); ok {
		t.Fatal("stale digest accepted")
	}
}

func TestRoleReviewCLI(t *testing.T) {
	src := "---\nname: marker-zyx\ndescription: Use when recording marker-zyx.\n---\n## Workflow\nRun checks.\n\n```\nRun marker-zyx\n```"
	file := loopInput(t, src)
	out, _, err := runCLI(t, "loop", "method", "passages", file, "--revision", "demo", "--roles", "--scope-graph")
	var report passageReport
	if err != nil || json.Unmarshal([]byte(out), &report) != nil || strings.Contains(out, "marker-zyx") || report.ScopeGraph == nil || report.Status != "directory" || len(report.Roles) == 0 {
		t.Fatal("unsafe or incomplete role output")
	}
	bad := loopInput(t, "---\ndisable-model-invocation: true\n---\n## Work\nRun checks.")
	if out, _, err := runCLI(t, "loop", "method", "passages", bad, "--revision", "demo", "--roles"); err == nil || strings.TrimSpace(out) != `{"status":"invalid"}` {
		t.Fatal("roles bypassed source admission")
	}
}

// The label is an independent annotation of a physical line. No model is
// called. Coverage and accuracy are kept separate, including every unknown.
func TestRoleReviewLabeled(t *testing.T) {
	for _, name := range []string{"check", "holdout"} {
		t.Run(name, func(t *testing.T) { scoreRoleReview(t, name, nil) })
	}
}

func TestRoleReviewLive(t *testing.T) {
	for _, name := range []string{"check", "holdout"} {
		t.Run(name, func(t *testing.T) {
			client := passageExperimentClient(t, "COLLIDER_ROLE_LABELED")
			scoreRoleReview(t, name, client)
		})
	}
}

func scoreRoleReview(t *testing.T, name string, client *llm.Client) {
	start := time.Now()
	var targets, failures, skipped int
	var suite struct {
		Version string `json:"version"`
		Cases   []struct {
			ID     string `json:"id"`
			Source string `json:"source"`
			Labels []struct {
				Line int    `json:"line"`
				Role string `json:"role"`
			} `json:"labels"`
		} `json:"cases"`
	}
	data := readObservation(filepath.Join("..", "..", "docs", "examples", "method-roles-"+name+".json"), 1<<20)
	if strict.Unmarshal(data, &suite, strict.RejectUnknownMembers(true)) != nil || suite.Version != "v1" || len(suite.Cases) != 12 {
		t.Fatal("invalid role suite")
	}
	gold := strings.Fields("metadata trigger principle step condition exception example counterexample rationale heading")
	hits, errors := map[string]int{}, map[string]int{}
	ids := make(map[string]bool)
	total, correct, unclassified, falseRules := 0, 0, 0, 0
	for _, c := range suite.Cases {
		report, ok := inspectPassages(withDocumentRoles(t), []byte(c.Source), "demo", nil, nil)
		if !ok || ids[c.ID] || c.ID == "" || len(c.Labels) != len(gold) {
			t.Fatal("invalid or inadmissible case")
		}
		ids[c.ID] = true
		lines := strings.Split(c.Source, "\n")
		roles := make(map[int]string)
		for _, row := range report.Roles {
			if row.Start < 1 || row.End < row.Start || row.End > len(lines) || row.Role == "" {
				t.Fatal("invalid source span")
			}
			for i := row.Start; i <= row.End; i++ {
				if roles[i] != "" {
					t.Fatal("overlapping roles")
				}
				roles[i] = row.Role
			}
		}
		for i, line := range lines {
			if strings.TrimSpace(line) != "" && roles[i+1] == "" {
				t.Fatal("missing physical line")
			}
		}
		if client != nil {
			probe := probeRoles(constrainedPassageContext(t.Context()), []byte(c.Source), client)
			targets += len(probe.Lines)
			skipped += probe.Skipped
			if probe.Status != "suggestions_only" && probe.Status != "no_targets" {
				failures++
			}
			for key, reading := range probe.Readings {
				line, err := strconv.Atoi(key)
				if err != nil || roles[line] != "unknown" {
					t.Fatal("attempted to override existing annotation")
				}
				roles[line] = reading
			}
		}
		seen := map[string]bool{}
		for _, label := range c.Labels {
			pred := roles[label.Line]
			if pred == "" || seen[label.Role] || strings.TrimSpace(lines[label.Line-1]) == "" {
				t.Fatal("invalid or duplicate label")
			}
			delete(roles, label.Line)
			seen[label.Role] = true
			total++
			if pred == label.Role {
				correct++
				hits[pred]++
			} else {
				errors[label.Role+"/"+pred]++
			}
			if pred == "unknown" {
				unclassified++
			}
			switch label.Role {
			case "trigger", "metadata", "rationale", "example", "counterexample":
				if pred == "step" || pred == "principle" {
					falseRules++
				}
			}
		}
		for _, k := range gold {
			if !seen[k] {
				t.Fatal("incomplete label set")
			}
		}
	}
	if client != nil {
		u := client.UsageReport()
		if u.Calls > len(suite.Cases) || u.Retries != 0 || u.Repairs != 0 {
			t.Fatal("request ceiling exceeded")
		}
		t.Logf("role cost %s calls=%d tokens=%d targets=%d skipped=%d failed=%d time=%v", name, u.Calls, u.InTokens+u.OutTokens, targets, skipped, failures, time.Since(start))
	}
	t.Logf("role labels %s live=%t n=%d correct=%d unknown=%d false_rules=%d hits=%v errors=%v", name, client != nil, total, correct, unclassified, falseRules, hits, errors)
}

func TestRoleReviewPublic(t *testing.T) {
	rows, both := 0, 0
	status, mentions := map[string]int{}, map[string]int{}
	documents := map[int]bool{}
	fixedCitationRows(t, func(doc, line, id int, src []byte, units []passageUnit, r methodRule) {
		rows++
		documents[doc] = true
		order, err := json.Marshal(passageOrder{id, r.Scope, r.Before, r.After})
		if err != nil {
			t.Fatal(err)
		}
		batch := passageInput(string(src), string(order))
		view, ok := proposePassages(scopedPassageContext(withDocumentRoles(t)), src, "pinned", batch, nil)
		if !ok || len(view.Candidates) != 1 || view.Candidates[0].AnchorReview == nil || view.Candidates[0].AnchorLine != line || !reflect.DeepEqual(view.Units, units) {
			t.Fatalf("unbound public row %d", rows)
		}
		a := view.Candidates[0].AnchorReview
		status[a.Review]++
		mentions[strings.Join(a.EventMentions[:], "/")]++
		if a.EventMentions == [2]string{"single", "single"} {
			both++
		}
		if rows == 2 || rows == 7 || rows == 8 || rows == 12 {
			cues := map[string]int{}
			for _, cue := range view.ScopeGraph.OmittedCues {
				for _, role := range view.Roles {
					if cue.Line >= role.Start && cue.Line <= role.End {
						cues[cue.Region+"/"+role.Role]++
					}
				}
			}
			t.Logf("role gap row=%d role=%s mentions=%v cues=%v", rows, a.Role, a.EventMentions, cues)
		}
	})
	if rows != 23 {
		t.Fatal("public baseline changed")
	}
	t.Logf("role public n=%d documents=%d single_pair=%d review=%v mentions=%v", rows, len(documents), both, status, mentions)
}
