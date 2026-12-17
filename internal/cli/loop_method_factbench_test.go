package cli

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

// Explicit live benchmark. Keep skipped rows in the denominator. An invalid
// response never counts as correctly withholding an unsupported claim.
type factBench struct {
	rows, eligible, skipped int
	legacy, split           map[string]int
	answers                 map[string]int
	elapsed                 [2]time.Duration
	calls                   [2]int
	tokens                  [2]int
}

func newFactBench() *factBench {
	return &factBench{legacy: map[string]int{}, split: map[string]int{}, answers: map[string]int{}}
}

func (b *factBench) measure(t *testing.T, stage *llm.Client, r methodRule, src []byte, units []passageUnit, id int, label, kind string) {
	t.Helper()
	b.rows++
	if id == 0 || !validNumberedInput(r, src, id, units) {
		b.skipped++
		t.Logf("row %d not addressable", b.rows)
		return
	}
	b.eligible++
	ctx := constrainedPassageContext(t.Context())
	var single criticResult
	var facts factReport
	// Alternate the first reader to avoid always warming the same prefix.
	for turn := range 2 {
		i := (turn + b.rows) % 2
		before := stage.UsageReport()
		start := time.Now()
		if i == 0 {
			single = reviewPassage(ctx, r, src, id, units, stage)
		} else {
			facts = reviewFacts(ctx, r, src, id, units, stage)
		}
		b.elapsed[i] += time.Since(start)
		after := stage.UsageReport()
		b.calls[i] += after.Calls - before.Calls
		b.tokens[i] += after.InTokens + after.OutTokens - before.InTokens - before.OutTokens
	}
	for i, counts := range []map[string]int{b.legacy, b.split} {
		status := []string{single.Status, facts.Status}[i]
		counts[status]++
		if label == "" {
			continue
		}
		if status == label {
			counts["correct"]++
			if kind == "conditional" {
				counts["condition_correct"]++
			}
		}
		if status == "supported" && label != status {
			counts["false_support"]++
		}
	}
	all := len(facts.Checks) == 6
	var brief string
	for _, c := range facts.Checks {
		b.answers[c.Dimension+"/"+c.Answer]++
		brief += fmt.Sprintf(" %s=%s@%d", c.Dimension, c.Answer, c.EvidenceID)
		if c.EvidenceID < 1 || c.EvidenceID > len(units) {
			all = false
		}
	}
	if single.EvidenceLine > 0 {
		b.legacy["cited"]++
	}
	if all {
		b.split["all_cited"]++
	}
	t.Logf("row %d single=%s facts=%s/%s%s", b.rows, single.Status, facts.Status, facts.Reason, brief)
}

func (b *factBench) report(t *testing.T, name string) {
	t.Logf("comparison %s rows=%d eligible=%d skipped=%d single=%v facts=%v elapsed=%v calls=%v tokens=%v", name, b.rows, b.eligible, b.skipped, b.legacy, b.split, b.elapsed, b.calls, b.tokens)
	t.Logf("dimensions %s %v", name, b.answers)
}

func TestMethodFactLabeled(t *testing.T) {
	for _, name := range []string{"facts-check", "facts-transfer", "facts-holdout", "passage-check", "passage-transfer"} {
		t.Run(name, func(t *testing.T) {
			stage := passageExperimentClient(t, "COLLIDER_FACTS_LABELED")
			cases, ok := parseBenchmark(readObservation(filepath.Join("..", "..", "docs", "examples", "method-"+name+".json"), 1<<20))
			if !ok {
				t.Fatal("invalid suite")
			}
			b := newFactBench()
			for _, c := range cases {
				r, src := c.rule(), []byte(c.Source)
				r.SourceSHA256 = methodHash(src)
				units, id := indexPassages(src), 0
				line := r.anchorLine(src)
				for _, u := range units {
					if u.Start == line {
						id = u.ID
					}
				}
				b.measure(t, stage, r, src, units, id, c.Expected, c.Kind)
			}
			b.report(t, name)
		})
	}
}

func TestMethodFactCorpus(t *testing.T) {
	stage := passageExperimentClient(t, "COLLIDER_FACTS_CORPUS")
	b := newFactBench()
	fixedCitationRows(t, func(_, _, id int, src []byte, units []passageUnit, r methodRule) {
		b.measure(t, stage, r, src, units, id, "", "")
	})
	b.report(t, "fixed")
}
