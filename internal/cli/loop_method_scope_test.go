package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestScopeGraphRelations(t *testing.T) {
	units := indexPassages([]byte(`Only for releases.
# Guide
When approved.
## Build
Run tests.
Only on weekdays.
### Notes
Unless offline.
### Exceptions
Drafts.

Sketches.
## Publish
Skip signing.

Exception to Build: demos.
# 总则
所有章节均须审核。`))
	g := buildScopeGraph(units, []passageCandidate{{passageOrder: passageOrder{EvidenceID: 5}}})
	want := map[int]string{1: "preamble/local", 3: "ancestor/local", 6: "same/local", 8: "descendant/unresolved", 10: "exception_section/local", 11: "exception_section/local", 13: "sibling/separate", 14: "reference/local", 16: "general/local"}
	for _, e := range g.Edges {
		if w, ok := want[e.UnitID]; ok {
			if e.CandidateID != 1 || e.Relation+"/"+e.Status != w {
				t.Errorf("%+v want %s", e, w)
			}
			delete(want, e.UnitID)
		}
	}
	if len(want) != 0 || g.Nodes[4].SectionID != 4 || g.Nodes[3].SectionID != 2 || g.Nodes[10].Role != "exception" {
		t.Fatalf("missing %v graph %+v", want, g)
	}
}

func TestScopeGraphDuplicateNamesAndOpposites(t *testing.T) {
	units := indexPassages([]byte("## Build\nTests pass before reporting completion.\n\nReport completion before tests pass.\n\n## Build\nReport completion before tests pass.\n\n## Notes\nException to Build: demos."))
	g := buildScopeGraph(units, []passageCandidate{
		{passageOrder: passageOrder{2, "any_task", "check_passed", "completion"}},
		{passageOrder: passageOrder{3, "any_task", "completion", "check_passed"}},
		{passageOrder: passageOrder{5, "any_task", "completion", "check_passed"}},
	})
	if len(g.Oppositions) != 2 || g.Oppositions[0].Review != "review_same_section" || g.Oppositions[1].Review != "possible_coexistence" {
		t.Fatal("different section paths collapsed")
	}
	ambiguous := 0
	for _, e := range g.Edges {
		if e.UnitID == g.Candidates[e.CandidateID-1].UnitID {
			t.Fatal("proposal used as its own exception")
		}
		if e.UnitID == 7 && e.Relation == "ambiguous_reference" && e.Status == "unresolved" {
			ambiguous++
		}
	}
	if ambiguous != 3 {
		t.Fatal("repeated title treated as a unique target")
	}
}

func TestScopeGraphRecipientAndActor(t *testing.T) {
	for _, tc := range []struct{ clause, dim string }{
		{"Tell the user it is done.", ""}, {"The user reports completion.", "actor"},
		{"向用户宣布完成。", ""}, {"由用户宣布完成。", "actor"},
	} {
		u := indexPassages([]byte(tc.clause))
		r := methodRule{Before: "check_passed", After: "completion", Anchor: tc.clause}
		_, _, dim, _, _, _ := scopedFocus(r, u, []numberedExcerpt{{ID: 1, Text: tc.clause}}, 1, semanticResult{Status: "supported"}, "uncertain")
		if dim != tc.dim {
			t.Fatalf("recipient confused with author: %q", tc.clause)
		}
	}
}

func TestScopeGraphRepairExample(t *testing.T) {
	src := readObservation("../../docs/examples/facts-practice.md", methodLimit)
	proposal := readObservation("../../docs/examples/facts-orders.json", methodLimit)
	plain, ok := proposePassages(t.Context(), src, "demo-1", proposal, nil)
	if !ok || plain.ScopeGraph != nil {
		t.Fatal("ordinary proposal changed")
	}
	r, ok := proposePassages(scopedPassageContext(t.Context()), src, "demo-1", proposal, nil)
	if !ok || r.ScopeGraph == nil || len(r.ScopeGraph.Edges) != 3 {
		t.Fatal("missing source links")
	}
	for i, status := range []string{"separate", "separate", "local"} {
		e := r.ScopeGraph.Edges[i]
		if e.CandidateID != i+1 || e.UnitID != 8 || e.Status != status {
			t.Fatal("documentation exception leaked into a different procedure")
		}
	}
	r.ScopeGraph = nil
	a, _ := json.Marshal(plain)
	b, _ := json.Marshal(r)
	if string(a) != string(b) {
		t.Fatal("scope metadata changed the proposal")
	}
	if _, ok := proposePassages(scopedPassageContext(t.Context()), append(src, '\n'), "demo-1", proposal, nil); ok {
		t.Fatal("proposal bound to stale source")
	}
}

func TestScopeGraphDirectory(t *testing.T) {
	src := []byte("# SyntheticMarker\n## 例外\n%2Ffiction%2Fhidden")
	for _, enabled := range []bool{false, true} {
		ctx := context.Background()
		if enabled {
			ctx = scopedPassageContext(ctx)
		}
		r, ok := inspectPassages(ctx, src, "v1", nil, nil)
		data, err := json.Marshal(r)
		if !ok || err != nil || r.SourceSHA256 != methodHash(src) || strings.Contains(string(data), "scope_graph") != enabled || strings.Contains(string(data), "SyntheticMarker") || strings.Contains(string(data), "fiction") {
			t.Fatalf("unsafe or missing directory %s", data)
		}
	}
}

func TestScopeGraphAdaptive(t *testing.T) {
	r := methodRule{Anchor: "Tests pass before you report completion.", Before: "check_passed", After: "completion", Scope: "any_task"}
	first := criticResult{Status: "supported", Reason: "explicit_order", Joint: "uncertain", EvidenceLine: 2}
	for _, tc := range []struct {
		tail, reply, reason string
		calls, focus, cite  int
	}{
		{"Only for releases.\n## Formatting\nSkip spaces.", `{"answer":"conditional","evidence_id":3}`, "scope", 1, 3, 3},
		{"## Formatting\nSkip spaces.", "", "explicit_order", 0, 0, 0},
		{"## Formatting\nSkip spaces.\n> Except for drafts.", "", "context_gap", 0, 0, 0},
		{"## Exceptions\nDraft builds.", `{"answer":"present","evidence_id":4}`, "exception", 1, 4, 4},
		{"## Notes\nException to Build: previews.", `{"answer":"present","evidence_id":4}`, "exception", 1, 4, 4},
		{"> Unless offline.\nOnly for releases.", "", "context_gap", 0, 0, 0},
		{strings.Repeat("Only on Mondays.\n", 22), "", "context_gap", 0, 0, 0},
	} {
		src := []byte("## Build\n" + r.Anchor + "\n" + tc.tail)
		s := &adaptiveStub{reply: tc.reply}
		ctx := scopedPassageContext(constrainedPassageContext(context.Background()))
		got := followAdaptive(ctx, r, src, 2, indexPassages(src), first, s)
		status := "insufficient"
		if tc.reason == "explicit_order" {
			status = first.Status
		}
		if got.First != first || got.Status != status || got.Reason != tc.reason || got.FocusID != tc.focus || got.EvidenceID != tc.cite || s.calls != tc.calls {
			t.Errorf("%s: %+v calls %d", tc.tail, got, s.calls)
		}
	}
}
