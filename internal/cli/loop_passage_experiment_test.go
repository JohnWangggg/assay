package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/llm"
)

// All live experiments are opt-in. The two readers receive the same proposed
// event tuple. No expected label or other reader's answer enters either call.
func passageExperimentClient(t *testing.T, key string) *llm.Client {
	t.Helper()
	name := os.Getenv(key)
	if name == "" {
		t.Skip("explicit loopback gateway required")
	}
	root := NewRootCmd()
	if root.ParseFlags(nil) != nil {
		t.Fatal("could not resolve CLI flags")
	}
	client := localMethodStage(root, name)
	if client == nil {
		t.Fatal("local gateway unavailable")
	}
	return client
}

func passageExperimentContext(t *testing.T) context.Context {
	if os.Getenv("COLLIDER_PASSAGE_CONSTRAINED") == "1" {
		return constrainedPassageContext(t.Context())
	}
	return t.Context()
}

func pairedPassage(t *testing.T, index int, r methodRule, source []byte, stage llm.Stage) (criticResult, criticResult) {
	t.Helper()
	line := r.anchorLine(source)
	if line == 0 || !safeMethodDocument(source) {
		t.Fatalf("unsafe or unbound source at row %d", index)
	}
	dir, ok := inspectPassages(t.Context(), source, "experiment", nil, nil)
	if !ok {
		t.Fatalf("cannot index row %d", index)
	}
	old := reviewMethod(t.Context(), r, source, stage)
	fresh := criticResult{Status: "unmapped", Reason: "no_start_line"}
	for _, u := range dir.Units {
		if u.Start == line {
			if u.Kind != "step" && u.Kind != "paragraph" {
				fresh.Reason = "context_only"
				break
			}
			fresh = reviewPassage(passageExperimentContext(t), r, source, u.ID, dir.Units, stage)
			break
		}
	}
	t.Logf("pair %d old=%s/%s/%d new=%s/%s/%d", index, old.Status, old.Reason, old.EvidenceLine, fresh.Status, fresh.Reason, fresh.EvidenceLine)
	return old, fresh
}

// Use one invocation per qualifying document, retaining the zero-output and
// invalid cases in the document denominator. Count citations separately.
func TestPassageCorpus(t *testing.T) {
	a := passageExperimentClient(t, "COLLIDER_PASSAGE_EXTRACTOR")
	b := passageExperimentClient(t, "COLLIDER_PASSAGE_CRITIC")
	b.SetBudgetTracker(a.Tracker())
	docs := pinnedDocuments(t)
	counts := map[string]int{}
	for i, doc := range docs {
		units := indexPassages(doc.source)
		_, targets := passagePayload(units)
		counts["units"] += len(units)
		counts["targets"] += len(targets)
		before := a.UsageReport().Calls
		r, ok := inspectPassages(passageExperimentContext(t), doc.source, "pinned-corpus", a, b)
		switch {
		case !ok:
			counts["refused_or_failed"]++
		case len(targets) == 0:
			if a.UsageReport().Calls != before || len(r.Candidates) != 0 {
				t.Fatal("unexpected call without target")
			}
			counts["no_target"]++
		case len(r.Candidates) == 0:
			counts["empty"]++
		default:
			counts["with_candidates"]++
			if len(r.Candidates) > 1 {
				counts["multiple"]++
			}
			for _, c := range r.Candidates {
				counts["candidates"]++
				if c.Critic == nil {
					t.Fatal("missing review")
				}
				if c.Critic.EvidenceLine > 0 {
					counts["cited"]++
				}
				counts["critic_"+c.Critic.Status]++
				counts["local_"+c.Semantics.Status]++
				counts["joint_"+c.Critic.Joint]++
				t.Logf("candidate row=%d line=%d tuple=%s/%s/%s local=%s critic=%s reason=%s cited=%d conflict=%t", i+1, c.AnchorLine, c.Scope, c.Before, c.After, c.Semantics.Status, c.Critic.Status, c.Critic.Reason, c.Critic.EvidenceLine, c.Conflict)
			}
		}
	}
	if counts["refused_or_failed"]+counts["empty"]+counts["no_target"]+counts["with_candidates"] != len(docs) || counts["cited"]+counts["critic_invalid"]+counts["critic_unavailable"] != counts["candidates"] {
		t.Fatal("inconsistent document or citation counts")
	}
	t.Logf("passage corpus n=%d counts=%v extractor_calls=%d critic_calls=%d", len(docs), counts, a.UsageReport().Calls, b.UsageReport().Calls)
}

func TestPassageFixedDrafts(t *testing.T) {
	stage := passageExperimentClient(t, "COLLIDER_PASSAGE_FIXED")
	docs := pinnedDocuments(t)
	for i, tc := range []struct {
		row, line            int
		scope, before, after string
	}{
		{4, 124, "fix_request", "change", "check_passed"},
		{14, 85, "any_task", "go_non_test_edit", "go_test_edit"},
		{27, 95, "any_task", "go_non_test_edit", "check_passed"},
		{33, 17, "fix_request", "change", "check_passed"},
		{35, 80, "any_task", "go_non_test_edit", "check_passed"},
		{37, 17, "fix_request", "check_passed", "check_failed"},
	} {
		src := docs[tc.row-1].source
		lines := bytes.Split(src, []byte{'\n'})
		if len(lines) < tc.line {
			t.Fatal("source snapshot changed")
		}
		r := methodRule{Version: "v1", SourceSHA256: methodHash(src), Revision: "experiment", Rationale: "Fixed challenge", Anchor: strings.TrimSpace(string(lines[tc.line-1])), Scope: tc.scope, Before: tc.before, After: tc.after, Review: "draft"}
		r.ReviewDigest = r.digest()
		if r.anchorLine(src) != tc.line {
			t.Fatal("ambiguous challenge anchor")
		}
		pairedPassage(t, i+1, r, src, stage)
	}
}

func TestPassageLabeledPairs(t *testing.T) {
	stage := passageExperimentClient(t, "COLLIDER_PASSAGE_LABELED")
	for _, name := range []string{"passage-transfer", "critic-holdout", "critic-transfer", "passage-check"} {
		t.Run(name, func(t *testing.T) {
			cases, ok := parseBenchmark(readObservation(filepath.Join("..", "..", "docs", "examples", "method-"+name+".json"), 1<<20))
			if !ok {
				t.Fatal("invalid suite")
			}
			scores := [2]criticSummary{}
			var cited, unmapped, conditional [2]int
			for i, c := range cases {
				r := c.rule()
				r.SourceSHA256, r.Review = methodHash([]byte(c.Source)), "draft"
				r.ReviewDigest = r.digest()
				a, b := pairedPassage(t, i+1, r, []byte(c.Source), stage)
				for j, verdict := range []criticResult{a, b} {
					scores[j].add(c.Expected, verdict)
					if verdict.EvidenceLine > 0 {
						cited[j]++
					}
					if verdict.Status == "unmapped" {
						unmapped[j]++
					}
					if c.Kind == "conditional" && verdict.Status == c.Expected {
						conditional[j]++
					}
				}
			}
			for i, reader := range []string{"verbatim", "numbered"} {
				t.Logf("summary %s %s n=%d cited=%d unmapped=%d conditional_correct=%d scores=%+v", name, reader, len(cases), cited[i], unmapped[i], conditional[i], scores[i])
			}
		})
	}
}
