package cli

import (
	"regexp"
	"strings"
	"testing"
)

// docs/ROADMAP.md is the loop's operating record: a block's heading carries either the
// version that shipped it or an explicit "open". Twelve shipped items sat unticked
// because the tick lived only in a PR body — so the record claimed work was outstanding
// that had already been released four versions earlier.
//
// Two states, both stated: a block is closed with `✅ shipped x.y.z` or it is `⏳ open`.
// A bare heading is the case that lied, so it is the case this test refuses.
func TestRoadmapBlocksAreTickedWithAVersion(t *testing.T) {
	body := readRepoFile(t, "docs/ROADMAP.md")
	heading := regexp.MustCompile(`(?m)^## P\d`)
	// Three states, not two. "Abandoned" is a real outcome and the one most likely to
	// be quietly re-litigated: an approach that was tried, measured and rejected has to
	// say so, or the next reader repeats it. It is deliberately spelled out with a
	// reason word rather than folded into "open", which would invite a retry without
	// the measurement that killed it.
	tick := regexp.MustCompile(`^## P\d[^\n]*(✅ shipped \d+\.\d+\.\d+|⏳ open|⛔ abandoned)`)
	var unticked []string
	for _, line := range strings.Split(body, "\n") {
		if heading.MatchString(line) && !tick.MatchString(line) {
			unticked = append(unticked, line)
		}
	}
	if len(unticked) > 0 {
		t.Fatalf("roadmap blocks that are neither shipped-with-a-version nor explicitly open: %s", strings.Join(unticked, " | "))
	}
}

// The third state must not become a loophole: a block may be abandoned, but only with
// the reason attached. A bare "⛔ abandoned" heading is the thing that would let a
// rejected approach be retried without anyone learning why it was rejected.
func TestAnAbandonedBlockCarriesItsReason(t *testing.T) {
	body := readRepoFile(t, "docs/ROADMAP.md")
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "## P") || !strings.Contains(line, "⛔ abandoned") {
			continue
		}
		// The block runs to the next level-2 heading; it must explain itself there.
		block := line
		for j := i + 1; j < len(lines); j++ {
			if strings.HasPrefix(lines[j], "## ") {
				break
			}
			block += "\n" + lines[j]
		}
		if !strings.Contains(block, "**Conclusion.**") {
			t.Fatalf("%q is abandoned without a stated conclusion", line)
		}
		if len(strings.Fields(block)) < 60 {
			t.Fatalf("%q is abandoned with %d words; a rejection this cheap will be retried", line, len(strings.Fields(block)))
		}
	}
}

// docs/DECISIONS.md is the append-only boundary ledger: future sessions will quietly
// re-litigate rejected ideas unless each entry states what was rejected and what new
// evidence would justify revisiting it. Checking the shape mechanically keeps entries
// from degrading into one-line announcements.
func TestDecisionLedgerEntriesAreComplete(t *testing.T) {
	body := readRepoFile(t, "docs/DECISIONS.md")
	lines := strings.Split(body, "\n")
	idRe := regexp.MustCompile(`^### (D-\d+)\b`)
	required := []string{
		"**Decision:**",
		"**Rejected alternatives:**",
		"**Evidence:**",
		"**North Star link:**",
		"**Revisit trigger:**",
	}
	seen := make(map[string]bool)
	count := 0
	for i, line := range lines {
		m := idRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		count++
		id := m[1]
		if seen[id] {
			t.Fatalf("duplicate decision ID %s in docs/DECISIONS.md", id)
		}
		seen[id] = true

		end := len(lines)
		for j := i + 1; j < len(lines); j++ {
			if strings.HasPrefix(lines[j], "### ") || strings.HasPrefix(lines[j], "## ") {
				end = j
				break
			}
		}
		blockLines := lines[i+1 : end]
		for _, field := range required {
			found := false
			for _, bl := range blockLines {
				if idx := strings.Index(bl, field); idx >= 0 {
					val := strings.TrimSpace(bl[idx+len(field):])
					if val != "" {
						found = true
						break
					}
				}
			}
			if !found {
				t.Fatalf("%q in docs/DECISIONS.md is missing a non-empty %s field", line, field)
			}
		}
	}
	if count == 0 {
		t.Fatal("docs/DECISIONS.md has no ### D-NNN entries")
	}
}

// AGENTS.md, docs/DECISIONS.md, and .github/PULL_REQUEST_TEMPLATE.md link directly to
// the rejection tests and North Star pulse. Keep those anchors mechanically alive so a
// casual doc edit cannot silently disconnect the anti-drift gate.
func TestAntiDriftAnchorsAreIntact(t *testing.T) {
	northStar := readRepoFile(t, "docs/NORTH_STAR.md")
	if !strings.Contains(northStar, "## Rejection tests") {
		t.Fatal("docs/NORTH_STAR.md is missing the '## Rejection tests' section")
	}
	roadmap := readRepoFile(t, "docs/ROADMAP.md")
	if !strings.Contains(roadmap, "## North Star pulse") {
		t.Fatal("docs/ROADMAP.md is missing the '## North Star pulse' section")
	}
	if !strings.Contains(roadmap, "Plumbing streak") {
		t.Fatal("docs/ROADMAP.md North Star pulse is missing the 'Plumbing streak' counter")
	}
}
