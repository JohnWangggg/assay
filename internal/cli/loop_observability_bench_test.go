package cli

import (
	strict "encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"
)

func TestObservabilityLabels(t *testing.T) {
	data := readObservation(filepath.Join("..", "..", "docs", "examples", "method-observability-check.json"), methodLimit)
	var rows []struct {
		Line     string `json:"line"`
		Practice string `json:"practice"`
	}
	if strict.Unmarshal(data, &rows, strict.RejectUnknownMembers(true)) != nil || len(rows) != 30 {
		t.Fatal("invalid suite")
	}
	seen, counts := map[string]bool{}, map[string]int{}
	hits, misses, wrong, falsePos := 0, 0, 0, 0
	for i, row := range rows {
		if _, ok := practiceRoutes[row.Practice]; !ok || seen[row.Line] || strings.ContainsAny(row.Line, "\r\n") {
			t.Fatal("invalid label")
		}
		counts[row.Practice]++
		seen[row.Line] = true
		r := observability([]byte(row.Line), "sample", 1)
		if r == nil || len(r.Plans) != 1 {
			t.Fatalf("refused row %d", i+1)
		}
		p := r.Plans[0]
		switch {
		case row.Practice == "unknown":
			if p.Practice != "unknown" {
				falsePos++
			}
		case p.Practice == row.Practice:
			hits++
		case p.Practice == "unknown":
			misses++
		default:
			wrong++
		}
		if p.Practice != row.Practice {
			t.Logf("mismatch row=%d expected=%s got=%s reason=%s role=%s", i+1, row.Practice, p.Practice, p.Reason, p.Role)
		}
	}
	for key := range practiceRoutes {
		want := 2
		if key == "unknown" {
			want = 12
		}
		if counts[key] != want {
			t.Fatal("class distribution changed")
		}
	}
	t.Logf("practice labels correct=%d abstained=%d wrong=%d negative_routed=%d", hits, misses, wrong, falsePos)
}

// Score only practices with an existing event pair. Other positive anchors
// are outside this comparison and must not be labeled as negative cases.
func TestObservabilityReplay(t *testing.T) {
	counts := map[string]int{}
	for i, c := range readGroundLabels(t) {
		src, _ := c.input()
		r := observability(src, "replay", 3)
		if r == nil {
			t.Fatal("missing anchor")
		}
		got := r.Plans[0].Practice
		want := "unknown"
		switch {
		case c.A == "":
			counts["negative"]++
		case c.Before == "check_failed" && methodEventMatches("change", c.After):
			want = "test_first"
		case c.Before == "check_passed" && c.After == "completion":
			want = "verify_before_done"
		default:
			counts["outside"]++
			continue
		}
		if got == want {
			counts[want]++
		} else {
			t.Logf("replay mismatch row=%d kind=%s want=%s got=%s", i+1, c.Kind, want, got)
			if want == "unknown" {
				counts["false_hint"]++
			} else {
				counts["miss"]++
			}
		}
	}
	t.Logf("practice replay %v", counts)
}

func TestObservabilityPublic(t *testing.T) {
	docs := pinnedDocuments(t)
	kinds := map[string]int{}
	matched, lines, context, unresolved := 0, 0, 0, 0
	for i, d := range docs {
		r := observability(d.source, "pinned", 0)
		if r == nil || r.Classified != len(r.Plans) {
			t.Fatal("coverage mismatch")
		}
		if r.Classified > 0 {
			matched++
		}
		lines += r.Classified
		context += r.Context
		unresolved += r.Unresolved
		for _, p := range r.Plans {
			kinds[p.Practice]++
			t.Logf("public hint doc=%d line=%d practice=%s", i+1, p.Line, p.Practice)
		}
	}
	t.Logf("practice public docs=%d matched=%d lines=%d context=%d unresolved=%d kinds=%v", len(docs), matched, lines, context, unresolved, kinds)
}
