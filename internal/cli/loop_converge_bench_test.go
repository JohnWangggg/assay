package cli

import (
	strict "encoding/json/v2"
	"testing"
)

// Replay the previous planner labels. These labels test recognition of the
// practice only. They do not attest to provenance, scope or effectiveness.
func TestConvergePriorCases(t *testing.T) {
	var rows []struct {
		Line     string `json:"line"`
		Practice string `json:"practice"`
	}
	data := readObservation("../../docs/examples/method-observability-check.json", methodLimit)
	if strict.Unmarshal(data, &rows, strict.RejectUnknownMembers(true)) != nil || len(rows) != 30 {
		t.Fatal("invalid suite")
	}
	counts := map[string]int{}
	for _, row := range rows {
		src := []byte(row.Line)
		r := converge([][]byte{src, []byte("# Control")}, []string{"one", "two"}, nil)
		if r == nil {
			t.Fatal("fixture refused")
		}
		got := ""
		if len(r.Families) > 0 {
			got = r.Families[0].Practice
		}
		switch row.Practice {
		case "unobservable", "unknown":
			if got == "" {
				counts["excluded_"+row.Practice]++
			} else {
				counts["extra_"+row.Practice]++
			}
		default:
			if got == row.Practice {
				counts["recognized"]++
			} else if got == "" {
				counts["miss"]++
			} else {
				counts["wrong"]++
			}
		}
	}
	t.Logf("prior practice counts=%v", counts)
}

func TestConvergePublic(t *testing.T) {
	var files [][]byte
	var packs []string
	for _, d := range pinnedDocuments(t) {
		files = append(files, d.source)
		packs = append(packs, d.pack)
	}
	r := converge(files, packs, nil)
	if r == nil || len(r.Sources) != 41 {
		t.Fatal("incomplete public corpus")
	}
	for _, g := range r.Families {
		t.Logf("family %s documents=%d communities=%d wordings=%d leads=%v comparisons=%v", g.Practice, g.Documents, g.Communities, g.Wordings, g.Leads, g.Pairs)
	}
	if len(r.Families) != 3 || r.Families[2].Practice != "verify_before_done" || len(r.Families[2].Leads) != 1 || r.Families[2].Leads[0].Source != 37 || r.Families[2].Leads[0].Line != 20 || r.Families[2].Leads[0].Stance != "support" {
		t.Fatal("review changed public family coverage")
	}
	g := r.Families[0]
	if g.Practice != "clarify" || g.Documents != 3 || g.Communities != 2 || len(g.Leads) != 3 || len(g.Pairs) != 3 {
		t.Fatal("review changed clarification set")
	}
	for i, want := range []string{"after_context", "format_mismatch", "unspecified"} {
		if g.Leads[i].Condition != want || g.Leads[i].Stance != "support" || g.Pairs[i].Reading != "related" {
			t.Fatal("a shared theme became consensus")
		}
	}
	if g.Leads[2].Marker != 34 || g.Leads[2].Line != 36 || r.Families[1].Practice != "test_first" || len(r.Families[1].Leads) != 1 {
		t.Fatal("alternative marker or singleton lost")
	}
}
