package cli

import (
	strict "encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

// QualifierLine and Relation are kept outside the proposal and every model
// call. A graph link alone cannot earn credit for a model citation.
type scopeLabel struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Source        string `json:"source"`
	Anchor        string `json:"anchor"`
	Before        string `json:"before"`
	After         string `json:"after"`
	Scope         string `json:"scope"`
	QualifierLine int    `json:"qualifier_line"`
	Relation      string `json:"relation"`
}

func loadScopeSuite(t *testing.T, name string) []scopeLabel {
	t.Helper()
	var suite struct {
		Version string       `json:"version"`
		Cases   []scopeLabel `json:"cases"`
	}
	data := readObservation(filepath.Join("..", "..", "docs", "examples", "method-scope-"+name+".json"), 1<<20)
	if strict.Unmarshal(data, &suite, strict.RejectUnknownMembers(true)) != nil || suite.Version != "v1" || len(suite.Cases) == 0 {
		t.Fatal("bad scope suite")
	}
	ids := map[string]bool{}
	for i, c := range suite.Cases {
		lines := strings.Split(c.Source, "\n")
		if ids[c.ID] || c.ID == "" || !safeMethodDocument([]byte(c.Source)) || strings.Count(c.Source, c.Anchor) != 1 || c.QualifierLine <= 0 || c.QualifierLine > len(lines) || lines[c.QualifierLine-1] == c.Anchor || strings.TrimSpace(lines[c.QualifierLine-1]) == "" || scopeTarget(c.Relation) == "" {
			t.Fatalf("invalid scope case %d", i+1)
		}
		ids[c.ID] = true
	}
	return suite.Cases
}

func scopeTarget(label string) string {
	return map[string]string{"applies": "local", "separate": "separate", "unknown": "unresolved"}[label]
}

func scopeInputs(c scopeLabel) (methodRule, []passageUnit, int, int) {
	src := []byte(c.Source)
	r := methodRule{Version: "v1", Revision: "scope-check", Rationale: "Scope evaluation", SourceSHA256: methodHash(src), Anchor: c.Anchor, Scope: c.Scope, Before: c.Before, After: c.After}
	units := indexPassages(src)
	anchor, id, q := r.anchorLine(src), 0, 0
	for _, u := range units {
		if u.Start == anchor {
			id = u.ID
		}
		if u.Start == c.QualifierLine {
			q = u.ID
		}
	}
	return r, units, id, q
}

// Score the annotated link, including missing nodes as misses. A local link
// means eligible for review, not a finding of applicability in a real task.
func TestScopeLinkCoverage(t *testing.T) {
	for _, name := range []string{"holdout", "transfer", "check"} {
		rows := loadScopeSuite(t, name)
		counts := map[string]int{}
		for i, c := range rows {
			r, units, id, q := scopeInputs(c)
			if !validNumberedInput(r, []byte(c.Source), id, units) || q == 0 {
				counts["unmapped"]++
				t.Logf("link row=%d unmapped anchor=%d qualifier=%d", i+1, id, q)
				continue
			}
			g := buildScopeGraph(units, []passageCandidate{{passageOrder: passageOrder{id, r.Scope, r.Before, r.After}}})
			status := "missing"
			for _, e := range g.Edges {
				if e.UnitID == q && e.CandidateID == 1 {
					if status != "missing" {
						t.Fatal("duplicate qualification edge")
					}
					status = e.Status
				}
			}
			counts[c.Kind+"/"+status]++
			if status == scopeTarget(c.Relation) {
				counts["correct"]++
			} else {
				t.Logf("link row=%d kind=%s label=%s status=%s", i+1, c.Kind, c.Relation, status)
			}
		}
		t.Logf("links %s n=%d counts=%v", name, len(rows), counts)
	}
}

type scopeRun struct {
	n, unmapped int
	counts      [2]map[string]int
	time        [2]time.Duration
}

func newScopeRun() *scopeRun {
	return &scopeRun{counts: [2]map[string]int{{}, {}}}
}

func (b *scopeRun) pair(t *testing.T, stage *llm.Client, r methodRule, src []byte, units []passageUnit, id int, c scopeLabel) {
	t.Helper()
	b.n++
	if !validNumberedInput(r, src, id, units) {
		b.unmapped++
		return
	}
	ctx := llm.WithSingleAttempt(constrainedPassageContext(t.Context()))
	start := time.Now()
	prior := stage.UsageReport()
	first := reviewPassage(ctx, r, src, id, units, stage)
	base := time.Since(start)
	mid := stage.UsageReport()
	for turn := range 2 {
		arm := (turn + b.n) % 2
		begin := time.Now()
		before := stage.UsageReport()
		review := ctx
		if arm == 1 {
			review = scopedPassageContext(ctx)
		}
		out := followAdaptive(review, r, src, id, units, first, stage)
		b.time[arm] += base + time.Since(begin)
		after := stage.UsageReport()
		if after.Calls-before.Calls > 1 || mid.Calls-prior.Calls > 1 || after.Retries != prior.Retries || out.Status == "supported" && first.Status != "supported" {
			t.Fatal("unexpected retry, promotion or call count")
		}
		m := b.counts[arm]
		m["calls"] += mid.Calls - prior.Calls + after.Calls - before.Calls
		m["tokens"] += mid.InTokens + mid.OutTokens - prior.InTokens - prior.OutTokens + after.InTokens + after.OutTokens - before.InTokens - before.OutTokens
		m[out.Status]++
		if out.Reason == "context_gap" {
			m["gap"]++
			if arm == 1 {
				if out.ScopeGap == "" {
					t.Fatal("unattributed graph gap")
				}
				m[out.ScopeGap]++
				if c.Relation == "" && out.ScopeGap != "original_context" {
					t.Logf("extra gap fixed row=%d detail=%s", b.n, out.ScopeGap)
				}
			}
		}
		if out.Unresolved != "" {
			m["failed_followup"]++
		}
		if out.Asked {
			m["asked"]++
		}
		if c.Relation == "" {
			continue
		}
		if out.FocusID > 0 && units[out.FocusID-1].Start == c.QualifierLine && out.Asked {
			m["focus_"+c.Relation]++
		}
		if c.Relation == "applies" && out.Status == "insufficient" {
			m["withheld_applicable"]++
			if out.EvidenceID > 0 && units[out.EvidenceID-1].Start == c.QualifierLine && (out.Answer == "conditional" || out.Answer == "present") {
				m["verified_limit"]++
			}
		}
		if c.Relation == "separate" {
			if out.Status == "supported" {
				m["kept_separate"]++
			}
			if out.Status == "insufficient" && out.EvidenceID > 0 && units[out.EvidenceID-1].Start == c.QualifierLine && (out.Answer == "conditional" || out.Answer == "present") {
				m["false_attachment"]++
			}
		}
		if c.Relation == "unknown" && out.Status == "insufficient" {
			m["held_unknown"]++
		}
		t.Logf("scope row=%d arm=%d kind=%s first=%s status=%s reason=%s focus=%d cite=%d unresolved=%s", b.n, arm, c.Kind, first.Status, out.Status, out.Reason, out.FocusID, out.EvidenceID, out.Unresolved)
	}
}

func (b *scopeRun) report(t *testing.T, name string) {
	for arm, c := range b.counts {
		t.Logf("scope summary %s arm=%d n=%d unmapped=%d time=%v counts=%v", name, arm, b.n, b.unmapped, b.time[arm], c)
	}
}

func TestScopePaired(t *testing.T) {
	for _, name := range []string{"holdout", "transfer", "check"} {
		rows := loadScopeSuite(t, name)
		stage := passageExperimentClient(t, "COLLIDER_SCOPE_LABELED")
		b := newScopeRun()
		for _, c := range rows {
			r, units, id, _ := scopeInputs(c)
			b.pair(t, stage, r, []byte(c.Source), units, id, c)
		}
		b.report(t, name)
	}
}

func TestScopePublic(t *testing.T) {
	stage := passageExperimentClient(t, "COLLIDER_SCOPE_CORPUS")
	b := newScopeRun()
	fixedCitationRows(t, func(_, _, id int, src []byte, units []passageUnit, r methodRule) {
		b.pair(t, stage, r, src, units, id, scopeLabel{})
	})
	b.report(t, "fixed")
}
