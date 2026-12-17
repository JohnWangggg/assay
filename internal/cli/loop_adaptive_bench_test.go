package cli

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

// Reuse the exact same first reading for both arms. The adaptive arm pays
// for that reading and all subsequent routing, calls and validation.
type adaptiveBench struct {
	rows, skipped, asked, baselineCalls, calls, baselineTokens, tokens int
	baselineTime, elapsed                                              time.Duration
	first, final, triggers                                             map[string]int
}

func newAdaptiveBench() *adaptiveBench {
	return &adaptiveBench{first: map[string]int{}, final: map[string]int{}, triggers: map[string]int{}}
}

func scoreAdaptive(counts map[string]int, label benchmarkCase, status string, line int) {
	counts[status]++
	if label.Expected == "" {
		return
	}
	if status == label.Expected {
		counts["correct"]++
		if label.Kind == "conditional" && line > 0 && line == label.DecisiveLine {
			counts["restriction_cited"]++
		}
	}
	if status == "supported" {
		if label.Expected == "supported" {
			counts["true_support"]++
		} else {
			counts["false_support"]++
		}
	}
}

func (b *adaptiveBench) measure(t *testing.T, stage *llm.Client, r methodRule, src []byte, units []passageUnit, id int, label benchmarkCase) {
	t.Helper()
	b.rows++
	if !validNumberedInput(r, src, id, units) {
		b.skipped++
		t.Logf("row %d not addressable", b.rows)
		return
	}
	ctx := llm.WithSingleAttempt(constrainedPassageContext(t.Context()))
	before := stage.UsageReport()
	start := time.Now()
	first := reviewPassage(ctx, r, src, id, units, stage)
	mid := time.Since(start)
	u := stage.UsageReport()
	final := followAdaptive(ctx, r, src, id, units, first, stage)
	b.elapsed += time.Since(start)
	b.baselineTime += mid
	after := stage.UsageReport()
	b.baselineCalls += u.Calls - before.Calls
	b.calls += after.Calls - before.Calls
	b.baselineTokens += u.InTokens + u.OutTokens - before.InTokens - before.OutTokens
	b.tokens += after.InTokens + after.OutTokens - before.InTokens - before.OutTokens
	if after.Calls-before.Calls > 2 || after.Retries != before.Retries || after.Calls-u.Calls > 1 || (final.Status == "supported" && first.Status != "supported") {
		t.Fatal("retry, call ceiling or promotion invariant failed")
	}
	line := first.EvidenceLine
	if final.Asked {
		b.asked++
		b.triggers[final.Trigger]++
		line = 0
		if final.EvidenceID > 0 && final.EvidenceID <= len(units) {
			line = units[final.EvidenceID-1].Start
		}
	}
	if final.Unresolved != "" {
		b.final["unresolved"]++
		if first.Status != final.Status || final.EvidenceID != 0 {
			t.Fatal("an unresolved follow-up changed the original opinion")
		}
	}
	if first.Status == "supported" && final.Status != "supported" {
		switch {
		case final.Status == "invalid" || final.Status == "unavailable":
			b.final["lost_to_failure"]++
		case label.Expected == "supported":
			b.final["missed_positive"]++
		case label.Expected != "" && final.Status == label.Expected:
			b.final["fixed_false_support"]++
		}
	}
	scoreAdaptive(b.first, label, first.Status, first.EvidenceLine)
	scoreAdaptive(b.final, label, final.Status, line)
	t.Logf("row=%d initial=%s final=%s reason=%s unresolved=%s trigger=%s answer=%s line=%d gold=%d", b.rows, first.Status, final.Status, final.Reason, final.Unresolved, final.Trigger, final.Answer, line, label.DecisiveLine)
}

func (b *adaptiveBench) report(t *testing.T, name string) {
	t.Logf("paired %s n=%d skipped=%d asked=%d first=%v final=%v calls=%d/%d tokens=%d/%d time=%v/%v triggers=%v", name, b.rows, b.skipped, b.asked, b.first, b.final, b.baselineCalls, b.calls, b.baselineTokens, b.tokens, b.baselineTime, b.elapsed, b.triggers)
}

func TestAdaptiveLabeled(t *testing.T) {
	for _, name := range []string{"adaptive-check", "adaptive-transfer", "adaptive-holdout", "facts-check", "facts-transfer", "facts-holdout", "passage-check", "passage-transfer"} {
		t.Run(name, func(t *testing.T) {
			stage := passageExperimentClient(t, "COLLIDER_ADAPTIVE_LABELED")
			cases, ok := parseBenchmark(readObservation(filepath.Join("..", "..", "docs", "examples", "method-"+name+".json"), 1<<20))
			if !ok {
				t.Fatal("invalid suite")
			}
			b := newAdaptiveBench()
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
				b.measure(t, stage, r, src, units, id, c)
			}
			b.report(t, name)
		})
	}
}

func TestAdaptiveCorpus(t *testing.T) {
	stage := passageExperimentClient(t, "COLLIDER_ADAPTIVE_CORPUS")
	b := newAdaptiveBench()
	fixedCitationRows(t, func(_, _, id int, src []byte, units []passageUnit, r methodRule) {
		b.measure(t, stage, r, src, units, id, benchmarkCase{})
	})
	b.report(t, "fixed")
}
