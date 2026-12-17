package cli

import (
	"context"
	strict "encoding/json/v2"
	"maps"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

type groundLabel struct {
	Kind   string `json:"kind"`
	Anchor string `json:"anchor"`
	Before string `json:"before"`
	After  string `json:"after"`
	A      string `json:"a"`
	B      string `json:"b"`
}

func (c groundLabel) input() ([]byte, methodRule) {
	heading := "## Workflow"
	if c.Kind == "counterexample" {
		heading = "## Bad example"
	}
	src := []byte(heading + "\n\n" + c.Anchor + "\n")
	return src, methodRule{Version: "v1", Revision: "pair-study", SourceSHA256: methodHash(src), Anchor: c.Anchor, Rationale: "Candidate for manual review", Scope: "any_task", Before: c.Before, After: c.After}
}

func readGroundLabels(t *testing.T) []groundLabel {
	t.Helper()
	var suite struct {
		Version string        `json:"version"`
		Cases   []groundLabel `json:"cases"`
	}
	data := readObservation(filepath.Join("..", "..", "docs", "examples", "method-grounding.json"), methodLimit)
	if strict.Unmarshal(data, &suite, strict.RejectUnknownMembers(true)) != nil || suite.Version != "v1" {
		t.Fatal("invalid labels")
	}
	counts := map[string]int{}
	seen := map[string]bool{}
	for i, c := range suite.Cases {
		src, r := c.input()
		if !safeMethodDocument(src) || r.anchorLine(src) != 3 || strings.ContainsAny(c.Anchor, "\r\n") || seen[c.Anchor] {
			t.Fatalf("invalid row %d", i+1)
		}
		seen[c.Anchor] = true
		counts[c.Kind]++
		if c.Kind == "direct" || c.Kind == "paraphrase" {
			a, _ := locateAction(c.Anchor, c.A)
			b, _ := locateAction(c.Anchor, c.B)
			if a == nil || b == nil || a.Start < b.End && b.Start < a.End {
				t.Fatalf("invalid spans at %d", i+1)
			}
		} else if c.A != "" || c.B != "" {
			t.Fatal("unexpected positive label")
		}
	}
	if !maps.Equal(counts, map[string]int{"direct": 8, "paraphrase": 8, "missing": 4, "actor": 4, "counterexample": 4, "near": 4}) {
		t.Fatal("incorrect class sizes")
	}
	return suite.Cases
}

// Change only the heading. Keep the same 16 affirmative lines and proposed
// events, so surface cues alone cannot solve this negative control.
func TestGroundCounterfactual(t *testing.T) {
	b := groundTrial{choose: true, calls: passageExperimentClient(t, "COLLIDER_GROUND_LABELED"), stats: map[string]int{}}
	for _, c := range readGroundLabels(t) {
		if c.A == "" {
			continue
		}
		c.Kind, c.A, c.B = "counterexample", "", ""
		src, r := c.input()
		b.run(t, src, indexPassages(src), 2, r, c)
	}
	if b.rows != 16 || b.unmapped != 0 || b.stats["candidate"] != 0 {
		t.Fatal("counterexample escaped its section or lost coverage")
	}
	t.Logf("pair heading control n=%d calls=%d stats=%v", b.rows, b.calls.UsageReport().Calls, b.stats)
}

func TestGroundLabels(t *testing.T) {
	readGroundLabels(t)
}

// Measure what the segmenter contributes on its own. A fixed choice uses
// neither the proposed event names nor the gold labels to pick its spans.
func TestGroundFirstTwo(t *testing.T) {
	counts := map[string]int{}
	for _, c := range readGroundLabels(t) {
		src, r := c.input()
		units := indexPassages(src)
		if !validNumberedInput(r, src, 2, units) {
			counts["unmapped"]++
			continue
		}
		choices, _ := actionChoices(c.Anchor)
		if len(choices) < 2 {
			counts["no_segments"]++
			continue
		}
		s := &adaptiveStub{reply: `{"pair":"1,2"}`}
		ctx := context.WithValue(constrainedPassageContext(t.Context()), chooseActionsKey{}, true)
		out := groundAction(ctx, s, src, units, r, 2)
		if s.calls != 1 || out.Model != "pair" {
			t.Fatal("fixed ordered pair unavailable")
		}
		positive := c.A != ""
		if positive {
			counts["positive"]++
		} else {
			counts["negative"]++
		}
		if positive && choices["1"] == c.A && choices["2"] == c.B {
			counts["exact"]++
			if out.Reason == "candidate" {
				counts["checked_exact"]++
			}
		}
		if out.Reason == "candidate" {
			counts["checked/"+c.Kind]++
		}
	}
	t.Logf("fixed first two %v", counts)
}

func TestGroundFirstTwoReplay(t *testing.T) {
	for _, name := range []string{"positive", "public"} {
		t.Run(name, func(t *testing.T) {
			counts := map[string]int{}
			visit := func(src []byte, units []passageUnit, id int, r methodRule) {
				counts["rows"]++
				if !validNumberedInput(r, src, id, units) {
					counts["unmapped"]++
					return
				}
				s := &adaptiveStub{reply: `{"pair":"1,2"}`}
				ctx := context.WithValue(constrainedPassageContext(t.Context()), chooseActionsKey{}, true)
				out := groundAction(ctx, s, src, units, r, id)
				counts[out.Reason]++
				if out.Reason == "candidate" {
					t.Logf("fixed retained %s row=%d", name, counts["rows"])
				}
			}
			if name == "public" {
				fixedCitationRows(t, func(_, _, id int, src []byte, units []passageUnit, r methodRule) {
					visit(src, units, id, r)
				})
			} else {
				for _, group := range []string{"check", "transfer", "holdout", "ablation"} {
					for _, row := range loadScopeSuite(t, group) {
						r, units, id, _ := scopeInputs(row)
						visit([]byte(row.Source), units, id, r)
					}
				}
			}
			t.Logf("fixed replay %s %v", name, counts)
		})
	}
}

// Compare a lexical pair, the raw verdict and the filtered verdict on the
// same material. Strict span matches require both complete reference strings.
type groundTrial struct {
	rows, unmapped int
	calls          *llm.Client
	stats          map[string]int
	choose         bool
}

func (b *groundTrial) run(t *testing.T, src []byte, units []passageUnit, id int, r methodRule, label groundLabel) {
	b.rows++
	if !safeMethodDocument(src) || !validNumberedInput(r, src, id, units) {
		b.unmapped++
		t.Logf("pair unmapped row=%d kind=%s", b.rows, label.Kind)
		return
	}
	before := b.calls.UsageReport()
	ctx := context.WithValue(constrainedPassageContext(t.Context()), chooseActionsKey{}, b.choose)
	out := groundAction(ctx, b.calls, src, units, r, id)
	after := b.calls.UsageReport()
	if after.Calls-before.Calls > 1 || after.Repairs != before.Repairs || after.Retries != before.Retries {
		t.Fatal("unexpected call or repair")
	}
	b.stats[out.Reason]++
	present := out.A != nil && out.B != nil && (out.A.End <= out.B.Start || out.B.End <= out.A.Start)
	if present {
		b.stats["located"]++
	}
	if out.Reason == "candidate" && (out.Model != "pair" || !present) {
		t.Fatal("unsupported promotion")
	}
	lex := mentionInAnchor(r.Before, r.Anchor) == "single" && mentionInAnchor(r.After, r.Anchor) == "single"
	for arm, pair := range map[string]bool{"lex": lex, "model": out.Model == "pair", "checked": out.Reason == "candidate"} {
		if !pair {
			continue
		}
		b.stats[arm+"/"+label.Kind]++
		if label.A == "" {
			continue
		}
		var a, z string
		if arm == "lex" {
			a = semanticActions[r.Before].FindString(r.Anchor)
			z = semanticActions[r.After].FindString(r.Anchor)
		} else if present {
			a = r.Anchor[out.A.Start:out.A.End]
			z = r.Anchor[out.B.Start:out.B.End]
		}
		if a == label.A && z == label.B {
			b.stats[arm+"/exact"]++
		}
	}
	t.Logf("pair row=%d kind=%s lex=%t model=%s reason=%s located=%t", b.rows, label.Kind, lex, out.Model, out.Reason, present)
}

func TestGroundLive(t *testing.T)      { runGroundTrial(t, false) }
func TestGroundSelection(t *testing.T) { runGroundTrial(t, true) }

func runGroundTrial(t *testing.T, choose bool) {
	for _, name := range []string{"labeled", "public", "positive"} {
		t.Run(name, func(t *testing.T) {
			key := "COLLIDER_GROUND_LABELED"
			if name == "public" {
				key = "COLLIDER_GROUND_CORPUS"
			}
			b := groundTrial{choose: choose, calls: passageExperimentClient(t, key), stats: map[string]int{}}
			start := time.Now()
			switch name {
			case "public":
				fixedCitationRows(t, func(_, _, id int, src []byte, units []passageUnit, r methodRule) {
					b.run(t, src, units, id, r, groundLabel{Kind: name})
				})
			case "positive":
				for _, group := range []string{"check", "transfer", "holdout", "ablation"} {
					for _, c := range loadScopeSuite(t, group) {
						r, units, id, _ := scopeInputs(c)
						b.run(t, []byte(c.Source), units, id, r, groundLabel{Kind: name})
					}
				}
			case "labeled":
				for _, label := range readGroundLabels(t) {
					src, r := label.input()
					b.run(t, src, indexPassages(src), 2, r, label)
				}
			}
			u := b.calls.UsageReport()
			t.Logf("pair summary %s n=%d unmapped=%d calls=%d tokens=%d elapsed=%v stats=%v", name, b.rows, b.unmapped, u.Calls, u.InTokens+u.OutTokens, time.Since(start), b.stats)
		})
	}
}
