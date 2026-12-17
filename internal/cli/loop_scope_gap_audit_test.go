package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Inspect only the four additional gaps from the first scope experiment.
// Row numbers are 1-based positions in fixedCitationRows, not document IDs.
// This classifies source locations. It cannot label an instruction as useful.
func TestScopeGapLocations(t *testing.T) {
	n, examined := 0, 0
	fixedCitationRows(t, func(doc, line, id int, src []byte, units []passageUnit, r methodRule) {
		n++
		if !slices.Contains([]int{2, 7, 8, 12}, n) {
			return
		}
		if !validNumberedInput(r, src, id, units) || !safeMethodDocument(src) {
			t.Fatal("unbound material")
		}
		examined++
		visible, _ := numberedContext(units, id-1, src)
		g := buildScopeGraph(units, []passageCandidate{{passageOrder: passageOrder{id, r.Scope, r.Before, r.After}}})
		var outside []int
		for _, edge := range g.Edges {
			if edge.Status != "separate" && !slices.ContainsFunc(visible, func(e numberedExcerpt) bool { return e.ID == edge.UnitID }) {
				outside = append(outside, units[edge.UnitID-1].Start)
			}
		}
		directory, ok := inspectPassages(scopedPassageContext(t.Context()), src, "pinned", nil, nil)
		if !ok || directory.ScopeGraph == nil || !slices.Equal(directory.Units, units) {
			t.Fatal("graph changed the index")
		}
		locations := make(map[string][]int)
		for _, cue := range directory.ScopeGraph.OmittedCues {
			locations[cue.Region] = append(locations[cue.Region], cue.Line)
		}
		want := []scopeOmittedCue{{3, "frontmatter"}}
		if n == 7 || n == 8 {
			for _, line := range []int{28, 32, 47, 66, 137} {
				want = append(want, scopeOmittedCue{line, "fence"})
			}
		}
		if !slices.Equal(directory.ScopeGraph.OmittedCues, want) || n == 2 && !slices.Equal(outside, []int{14}) {
			t.Fatalf("source locations changed for row %d", n)
		}
		if unindexedScopeLimit(src, units) != (len(locations) > 0) || (n == 2) != (len(outside) > 0) || n != 2 && len(locations) == 0 {
			t.Fatalf("gap classification changed for row %d", n)
		}
		t.Logf("gap row=%d doc=%d anchor=%d outside=%v omitted=%v", n, doc, line, outside, locations)
	})
	if n != 23 || examined != 4 {
		t.Fatal("incomplete fixed set")
	}
}

func TestScopeOmissionReport(t *testing.T) {
	source := "## Build\nTests pass before reporting completion.\n\n> Unless ExampleMarker.\n\n~~~text\nOnly for ExampleMarker.\n~~~"
	data := passageInput(source, `{"evidence_id":2,"scope":"any_task","before":"check_passed","after":"completion"}`)
	plain, ok := proposePassages(t.Context(), []byte(source), "demo", data, nil)
	if !ok || plain.ScopeGraph != nil {
		t.Fatal("plain proposal changed")
	}
	scoped, ok := proposePassages(scopedPassageContext(t.Context()), []byte(source), "demo", data, nil)
	if !ok || scoped.ScopeGraph == nil || !slices.Equal(scoped.ScopeGraph.OmittedCues, []scopeOmittedCue{{4, "quote"}, {7, "fence"}}) || len(scoped.Units) != 2 || len(scoped.ScopeGraph.Edges) != 0 {
		t.Fatal("omissions must stay separate from usable evidence")
	}
	blob, err := json.Marshal(scoped)
	if err != nil || strings.Contains(string(blob), "ExampleMarker") || !strings.Contains(string(blob), "omitted_cues") {
		t.Fatal("expected only location metadata")
	}
}

func TestScopeOmissionBoundaries(t *testing.T) {
	src := []byte("---\r\ndescription: only when\r\n---\r\n## Work\r\nDo this.\r\n````md\r\n```\r\nUnless this.\r\n````\r\n> Except here.\r\n    Only then.\r\n~~~\r\nIf missing.")
	var got []string
	units := indexPassagesWithOmissions(src, func(line int, kind, text string) {
		if scopeRole(text) != "" {
			got = append(got, kind)
		}
	})
	if strings.Join(got, ",") != "frontmatter,fence,quote,indent,fence" || !slices.Equal(units, indexPassages(src)) || !unindexedScopeLimit(src, units) {
		t.Fatalf("lost a boundary or changed a unit: %v", got)
	}
}
