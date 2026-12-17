package cli

import (
	"crypto/sha256"
	strict "encoding/json/v2"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/johnwangggg/assay/internal/retro"
	"github.com/johnwangggg/assay/internal/trace"
)

// Keep the original cohort intact. Only the later subset contributes to
// these order and rework counts; neither is an adoption or outcome label.
type followReport struct {
	ChangeID         string `json:"change_id,omitempty"`
	Gap              int    `json:"gap_index"`
	Practice         string `json:"practice"`
	Discovery        int    `json:"discovery"`
	NotAfter         int    `json:"not_after"`
	UnknownTime      int    `json:"unknown_time"`
	Later            int    `json:"later"`
	FailFirst        int    `json:"fail_first"`
	EditFirst        int    `json:"edit_first"`
	UnknownOrder     int    `json:"unknown_order"`
	ReworkCandidates int    `json:"rework_candidates"`

	cutoff time.Time
	seen   map[string]bool
}

func (f *followReport) text() string {
	return fmt.Sprintf("change %s gap %d practice %s; discovery %d not_after %d unknown_time %d; later %d fail_first %d edit_first %d unknown_order %d rework_candidates %d",
		f.ChangeID, f.Gap, f.Practice, f.Discovery, f.NotAfter, f.UnknownTime, f.Later, f.FailFirst, f.EditFirst, f.UnknownOrder, f.ReworkCandidates)
}

func (f *followReport) record(id string, when time.Time, c observation) string {
	switch {
	case f.seen[id]:
		f.Discovery++
		return "discovery"
	case when.IsZero():
		f.UnknownTime++
		return "unknown_time"
	case !when.After(f.cutoff):
		f.NotAfter++
		return "not_after"
	}
	f.Later++
	switch c.Order {
	case "fail_first":
		f.FailFirst++
	case "edit_first":
		f.EditFirst++
	default:
		f.UnknownOrder++
	}
	if c.Rework {
		f.ReworkCandidates++
	}
	return "later"
}

// Use trace's UUID/token identity, but never its content fallback: pointers
// have no message bodies. Local IDs can also lack the adapter's prefix.
func followSession(id string) string {
	id = strings.ToLower(strings.TrimSpace(id))
	if key := trace.CanonicalSessionKey(trace.Thread{ID: id}); strings.HasPrefix(key, "session:") {
		return key
	}
	id, _, _ = strings.Cut(id, "/")
	for _, prefix := range []string{"mem-", "mem:", "claude-code-", "claude-code:", "omp-", "omp:"} {
		id = strings.TrimPrefix(id, prefix)
	}
	return strings.TrimSpace(id)
}

// A benchmark name alone says nothing about which TDD step was suggested.
// Limit matching to explicit sequencing language, not arbitrary report prose.
var firstStep = regexp.MustCompile(`(?i)\b(tests?[- ]first|red[- ]green[- ]refactor|` +
	`(?:tests?|regression|reproduction|failure|red) (?:must )?(?:fail )?before (?:the |any )?(?:fix|patch|implementation|production code|code|edit|change|writing|changing|editing)|` +
	`first write (?:a )?failing test|watch (?:the )?test fail first)\b|测试先行|先写(?:失败的?|回归)?测试|先(?:看到|观察到|让)?测试失败|先红后绿`)
var rejectFirst = regexp.MustCompile(`(?i)\b(?:not|never|avoid|skip|don't|instead of|rather than|tests? after|test[- ]first is optional)\b|不要|无需|不必|跳过|先修复后测试`)

func readFollow(data []byte, index int, o observeOptions) *followReport {
	var r retro.Report
	if strict.Unmarshal(data, &r, strict.RejectUnknownMembers(true)) != nil || r.Quiet || r.Status != "" || index < 1 || index > len(r.StructuralGaps) {
		return nil
	}
	// --upstream labels the whole report triage. Only a structural gap,
	// never a triage row, can supply the reference practice below.
	if r.Mode != "retro" && !(r.Mode == "triage" && sourceID(r.UpstreamName)) {
		return nil
	}
	if o.source == "mem" && (r.SpaceID == "" || r.SpaceID != o.space) {
		return nil
	}
	at, err := time.Parse(time.RFC3339Nano, r.GeneratedAt)
	if err != nil || at.IsZero() {
		return nil
	}
	g := r.StructuralGaps[index-1]
	name := strings.ToLower(g.BenchmarkName)
	anchor := strings.Join(strings.Fields(g.BenchmarkAnchor), " ")
	contrast := strings.Join(strings.Fields(g.Contrast), " ")
	habit := strings.Join(strings.Fields(g.LocalHabit), " ")
	if name != "test-driven-development" && name != "tdd" || habit == "" || contrast == "" || strings.EqualFold(habit, contrast) || len(anchor) < 6 {
		return nil
	}
	if (!firstStep.MatchString(anchor) && !firstStep.MatchString(contrast)) || rejectFirst.MatchString(anchor) || rejectFirst.MatchString(contrast) {
		return nil
	}
	// retro already grounded these pointers against its private snapshot.
	// The export cannot reverify quotes or reconstruct crystal ancestry.
	refs := map[string]bool{}
	for _, p := range g.LocalCitations {
		switch p.Kind {
		case "thread", "session", "community", "crystal":
		default:
			return nil
		}
		key := followSession(p.ID)
		if key == "" || strings.TrimSpace(p.ID) != p.ID {
			return nil
		}
		refs[key] = true
	}
	if len(refs) < 2 {
		return nil
	}
	// The discovery set spans the report, not just the selected finding.
	include := func(items []retro.EvidencePointer) {
		for _, p := range items {
			refs[followSession(p.ID)] = true
		}
	}
	for _, gap := range r.StructuralGaps {
		include(gap.LocalCitations)
	}
	for _, principle := range r.MaturePrinciples {
		include(principle.LocalCitations)
	}
	for _, entry := range r.Triage {
		include(entry.LocalCitations)
	}
	for _, proposal := range r.UpgradeProposals {
		for _, ref := range proposal.EvidenceRefs {
			refs[followSession(ref.ThreadID)] = true
		}
	}
	// Length framing avoids delimiter collisions. File names, report date,
	// ordering and the observation adapter are not proposal revisions.
	h := sha256.New()
	for _, part := range []string{"test_first:v1", r.SpaceID, o.project, r.UpstreamName, name, anchor, g.Title, g.LocalHabit, contrast} {
		fmt.Fprintf(h, "%d:%s", len(part), part)
	}
	return &followReport{ChangeID: fmt.Sprintf("%x", h.Sum(nil)), Gap: index, Practice: "test_first", cutoff: at, seen: refs}
}
