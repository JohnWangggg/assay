package cli

import (
	"strings"
	"testing"
)

// Freeze the first numbered run's proposals before changing the output
// format. The same 23 source positions and interpretations go to each critic.
// This set measures usable references, not the truth of generated advice.
func TestPassageFixedCitations(t *testing.T) {
	stage := passageExperimentClient(t, "COLLIDER_PASSAGE_CITATIONS")
	counts := map[string]int{}
	fixedCitationRows(t, func(row, line, id int, source []byte, units []passageUnit, r methodRule) {
		res := reviewPassage(passageExperimentContext(t), r, source, id, units, stage)
		counts[res.Status]++
		if res.EvidenceLine > 0 {
			counts["cited"]++
		}
		if res.Joint == "both_supported" {
			counts["both_supported"]++
		}
		t.Logf("fixed row=%d line=%d status=%s reason=%s cited=%d", row, line, res.Status, res.Reason, res.EvidenceLine)
	})
	t.Logf("fixed citations: %v", counts)
}

func fixedCitationRows(t *testing.T, visit func(int, int, int, []byte, []passageUnit, methodRule)) {
	t.Helper()
	docs := pinnedDocuments(t)
	for _, tc := range []struct {
		row, line int
	}{
		{3, 57}, {13, 43}, {15, 48}, {15, 72}, {16, 48}, {16, 46}, {20, 160}, {20, 164},
		{25, 241}, {25, 254}, {26, 44}, {26, 116}, {28, 214}, {28, 221}, {30, 32}, {30, 146},
		{32, 243}, {32, 310}, {34, 230}, {35, 69}, {35, 123}, {40, 16}, {40, 23},
	} {
		source := docs[tc.row-1].source
		units := indexPassages(source)
		id := 0
		for _, u := range units {
			if u.Start == tc.line {
				id = u.ID
				break
			}
		}
		if id == 0 {
			t.Fatal("fixed source position no longer indexed")
		}
		first, last := "check_passed", "completion"
		switch {
		case tc.row == 3:
			first, last = "completion", "change"
		case tc.row == 13:
			first = "go_non_test_edit"
		case tc.row == 25 && tc.line == 254:
			last = "correction"
		}
		anchor, _, _ := strings.Cut(units[id-1].Text, "\n")
		r := methodRule{Version: "v1", Revision: "pinned-corpus", SourceSHA256: methodHash(source), Review: "draft", Rationale: "Candidate for manual review", Anchor: anchor, Scope: "any_task", Before: first, After: last}
		visit(tc.row, tc.line, id, source, units, r)
	}
}
