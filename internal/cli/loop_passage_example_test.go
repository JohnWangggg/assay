package cli

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPassageHandbookExample(t *testing.T) {
	dir := filepath.Join("..", "..", "docs", "examples")
	source := readObservation(filepath.Join(dir, "passage-practices.md"), methodLimit)
	orders := readObservation(filepath.Join(dir, "passage-orders.json"), methodLimit)
	critic := numberedReply(`{"verdict":"insufficient","reason":"conditional","evidence_id":8}`)
	r, ok := proposePassages(t.Context(), source, "demo-1", orders, critic)
	if !ok || len(r.Candidates) != 3 || len(r.Units) != 9 || r.Status != "candidates_only" {
		t.Fatal("handbook and proposal no longer agree")
	}
	a, b, c := r.Candidates[0], r.Candidates[1], r.Candidates[2]
	if !slices.Equal(a.Opposes, []int{3}) || !slices.Equal(c.Opposes, []int{1}) || b.Conflict || len(b.Opposes) != 0 || !slices.Contains(c.Conditions, 6) || !slices.Contains(c.Exceptions, 8) {
		t.Fatal("lost candidate relationship or exception")
	}
	for _, item := range r.Candidates {
		if item.CriticID != 8 || item.Critic == nil || item.Critic.EvidenceLine != 14 || item.Critic.Joint != "uncertain" {
			t.Fatalf("expected exception 8 on line 14: %+v", item)
		}
	}
	data, err := json.Marshal(r)
	if err != nil || strings.Contains(string(data), "shortcut") || strings.Contains(string(data), "review_digest") {
		t.Fatal("private text or review authority in output")
	}
	if _, ok := checkedMethodRule(data, source); ok {
		t.Fatal("preview admitted as an approved rule")
	}
}
