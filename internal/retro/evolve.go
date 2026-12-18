package retro

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/johnwangggg/assay/internal/collide"
	"github.com/johnwangggg/assay/internal/llm"
	"github.com/johnwangggg/assay/internal/mem"
	"github.com/johnwangggg/assay/internal/patch"
)

// TrackedSkill represents a locally adopted skill whose upstream has published
// a newer revision (`Base` != `UpstreamBody`) while `Local` may hold custom
// overrides and preserve zones.
type TrackedSkill struct {
	Name         string `json:"name"`
	Scope        string `json:"scope"`
	Upstream     string `json:"upstream,omitempty"`
	LocalPath    string `json:"local_path,omitempty"`
	Base         string `json:"-"`
	UpstreamBody string `json:"-"`
	Local        string `json:"-"`
}

type sectionBullet struct {
	section  string
	line     string // normalized single-line bullet ("- ...") or new-section paragraph
	raw      string // original block lines (preserves hard-wrapping for exact replace_block matching)
	norm     string
	boldLead string // lowercased leading **...** label if present
	isNewSec bool   // true when extracted as lead paragraph of a section absent from Base
}

const evolveSemanticPrompt = `You are Assay's Cross-Lingual Practice Matcher.

Given a list of candidate upstream engineering rules and the user's local knowledge graph (communities, crystals) and recent sessions (which may be in Chinese, English, or mixed), determine which candidate rules are ALREADY consistently practiced locally.

Return ONLY a single JSON object (no prose outside JSON):
{
  "already_practiced_ids": ["r1"]
}`

// ComputeThreeWayUpgrades runs deterministic lexical matching (zero-cost).
func ComputeThreeWayUpgrades(tracked []TrackedSkill, snap mem.GraphSnapshot, sessions []SessionSummary) []collide.Accepted {
	return ComputeThreeWayUpgradesWithStage(context.Background(), tracked, snap, sessions, nil)
}

// ComputeThreeWayUpgradesWithStage closes the Git-style cognitive merge loop:
//
//	(Base + Upstream diff) × (Local Override + Preserve Zones) × (Graph Crystals + Real Sessions)
//
// When stage is non-nil, candidate upstream rules that pass fast lexical checks
// are also checked semantically against the (already redacted) local graph and
// sessions so Chinese <-> English equivalence suppresses spurious churn.
func ComputeThreeWayUpgradesWithStage(ctx context.Context, tracked []TrackedSkill, snap mem.GraphSnapshot, sessions []SessionSummary, stage llm.Stage) []collide.Accepted {
	if len(tracked) == 0 {
		return nil
	}
	practiceDocs := buildPracticeDocs(snap, sessions)

	// Collect candidate upstream deltas per skill after fast lexical filtering.
	type pendingDelta struct {
		id         string
		bullet     sectionBullet
		replaceOld string // non-empty when cleanly upgrading an unmodified Base bullet in place
	}
	skillDeltas := make([][]pendingDelta, len(tracked))
	var allCandidates []map[string]string
	seq := 0
	for i, sk := range tracked {
		if strings.TrimSpace(sk.Base) == "" || strings.TrimSpace(sk.UpstreamBody) == "" || strings.TrimSpace(sk.Local) == "" {
			continue
		}
		if sk.Base == sk.UpstreamBody {
			continue
		}
		baseItems := extractSectionBullets(sk.Base)
		localItems := extractSectionBullets(sk.Local)
		baseSet := bulletSet(baseItems)
		localSet := bulletSet(localItems)
		baseSecs := sectionNames(sk.Base)
		localSecs := sectionNames(sk.Local)
		for _, ub := range extractSectionBullets(sk.UpstreamBody) {
			if baseSet[ub.norm] || localSet[ub.norm] {
				continue
			}
			// New-section lead paragraphs only trigger when the section itself is new in Upstream
			// and not yet present in Local.
			if ub.isNewSec {
				secKey := strings.ToLower(ub.section)
				if baseSecs[secKey] || localSecs[secKey] {
					continue
				}
			}
			// Check whether this upstream bullet is an in-place revision of an existing Base bullet
			// in the same section (matching bold lead or high token overlap). If Local still carries
			// Base verbatim, upgrade in place via replace_block; if Local diverged, keep Local's copy
			// instead of appending a duplicate bullet.
			replaceOld := ""
			if !ub.isNewSec {
				if prior, matched := findMatchingBaseBullet(ub, baseItems); matched {
					// A unique substring can still be part of a longer local rule
					// or inside a protected block excluded by the parser.
					if prior.raw == "" || strings.Count(sk.Local, prior.raw) != 1 || !slices.ContainsFunc(localItems, func(local sectionBullet) bool {
						return !local.isNewSec && strings.EqualFold(local.section, prior.section) && local.raw == prior.raw
					}) {
						continue
					}
					replaceOld = prior.raw
				}
			}
			if alreadyPracticedLocally(ub.line, practiceDocs) {
				continue
			}
			seq++
			id := fmt.Sprintf("r%d", seq)
			skillDeltas[i] = append(skillDeltas[i], pendingDelta{id: id, bullet: ub, replaceOld: replaceOld})
			allCandidates = append(allCandidates, map[string]string{
				"id":    id,
				"skill": sk.Name,
				"rule":  ub.line,
			})
		}
	}

	semanticallyPracticed := map[string]bool{}
	if stage != nil && len(allCandidates) > 0 && (len(snap.Communities) > 0 || len(snap.Crystals) > 0 || len(sessions) > 0) {
		semanticallyPracticed = matchPracticedSemantically(ctx, stage, snap, sessions, allCandidates)
	}

	var proposals []collide.Accepted
	for i, sk := range tracked {
		deltas := skillDeltas[i]
		if len(deltas) == 0 {
			continue
		}
		localSections := sectionNames(sk.Local)
		var ops []patch.Op
		var adoptedRules []string
		for _, d := range deltas {
			if semanticallyPracticed[d.id] {
				continue
			}
			ub := d.bullet
			if d.replaceOld != "" {
				ops = append(ops, patch.Op{
					Op:      "replace_block",
					Search:  d.replaceOld,
					Replace: ub.raw,
				})
			} else if ub.section != "" && localSections[strings.ToLower(ub.section)] {
				ops = append(ops, patch.Op{
					Op:             "append_to_section",
					SectionHeading: ub.section,
					Content:        ub.line,
				})
			} else if len(localSections) > 0 {
				anchor := firstSafeHeading(sk.Local)
				heading := ub.section
				if heading == "" {
					heading = "Upstream Guardrails"
				}
				if anchor != "" {
					mdHeading := heading
					if !strings.HasPrefix(mdHeading, "#") {
						mdHeading = "## " + mdHeading
					}
					ops = append(ops, patch.Op{
						Op:           "insert_section_after",
						AfterHeading: anchor,
						Heading:      mdHeading,
						Content:      ub.line,
					})
					localSections[strings.ToLower(heading)] = true
				}
			}
			adoptedRules = append(adoptedRules, strings.TrimSpace(strings.TrimPrefix(ub.line, "- ")))
		}
		if len(ops) == 0 {
			continue
		}

		// Verify patch mechanically against Local (enforces preserve-zone integrity!).
		// If the target section holds a preserve block, patch.Apply refuses
		// append_to_section; fall back to insert_section_after so the preserve
		// block stays completely untouched.
		applied, err := patch.Apply(sk.Local, ops)
		if err != nil {
			anchor := firstSafeHeading(sk.Local)
			if anchor == "" {
				continue
			}
			var lines []string
			var fallbackOps []patch.Op
			for _, op := range ops {
				if op.Op == "replace_block" {
					// Keep replacements anchored; never copy them into a new section.
					fallbackOps = append(fallbackOps, op)
				} else if line := strings.TrimSpace(op.Content); line != "" {
					lines = append(lines, line)
				}
			}
			if len(lines) == 0 {
				continue
			}
			fallbackOps = append(fallbackOps, patch.Op{
				Op:           "insert_section_after",
				AfterHeading: anchor,
				Heading:      "## Upstream Upgrades",
				Content:      strings.Join(lines, "\n"),
			})
			applied, err = patch.Apply(sk.Local, fallbackOps)
			if err != nil {
				continue
			}
			ops = fallbackOps
		}
		if applied.Content == sk.Local {
			continue
		}

		scope := sk.Scope
		if scope == "" {
			scope = "global"
		}
		proposals = append(proposals, collide.Accepted{
			Candidate: collide.Candidate{
				SkillName:     sk.Name,
				CollisionType: "upstream_upgrade",
				TargetScope:   scope,
				Confidence:    0.9,
				Rationale: fmt.Sprintf("Upstream %q added %d check(s) not yet practiced in local graph/sessions: %s",
					sk.Upstream, len(adoptedRules), strings.Join(adoptedRules, "; ")),
				PatchOps: ops,
			},
			Path:         sk.LocalPath,
			BaseHash:     patch.Hash(sk.Local),
			UpstreamHash: patch.Hash(sk.UpstreamBody),
			Patched:      applied.Content,
			Diff:         patch.Diff(sk.Local, applied.Content),
			Severity:     "medium",
		})
	}
	return proposals
}

func matchPracticedSemantically(ctx context.Context, stage llm.Stage, snap mem.GraphSnapshot, sessions []SessionSummary, candidates []map[string]string) map[string]bool {
	payload, err := json.Marshal(map[string]any{
		"candidates":  candidates,
		"communities": snap.Communities,
		"crystals":    snap.Crystals,
		"sessions":    sessions,
	})
	if err != nil {
		return nil
	}
	raw, err := stage.Call(ctx, evolveSemanticPrompt, string(payload), snap.SpaceID)
	if err != nil {
		return nil
	}
	cleaned := strings.TrimSpace(string(raw))
	if strings.HasPrefix(cleaned, "```") {
		if idx := strings.IndexByte(cleaned, '\n'); idx >= 0 {
			cleaned = cleaned[idx+1:]
		}
		cleaned = strings.TrimSuffix(strings.TrimSpace(cleaned), "```")
		cleaned = strings.TrimSpace(cleaned)
	}
	var resp struct {
		AlreadyPracticedIDs []string `json:"already_practiced_ids"`
	}
	if err := json.Unmarshal([]byte(cleaned), &resp); err != nil {
		return nil
	}
	out := make(map[string]bool, len(resp.AlreadyPracticedIDs))
	for _, id := range resp.AlreadyPracticedIDs {
		out[strings.TrimSpace(id)] = true
	}
	return out
}

func markdownHeading(trimmed string) (int, string, bool) {
	if !strings.HasPrefix(trimmed, "#") {
		return 0, "", false
	}
	level := 0
	for level < len(trimmed) && trimmed[level] == '#' {
		level++
	}
	if level == 0 || level > 6 || level >= len(trimmed) || trimmed[level] != ' ' {
		return 0, "", false
	}
	return level, strings.TrimSpace(trimmed[level+1:]), true
}

func extractBoldLead(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "**") {
		return ""
	}
	end := strings.Index(s[2:], "**")
	if end < 2 {
		return ""
	}
	lead := strings.TrimSpace(s[2 : 2+end])
	lead = strings.TrimRight(lead, ":.!?：。！？")
	return strings.ToLower(lead)
}

func isContinuationLine(trimmed string) bool {
	if trimmed == "" {
		return false
	}
	if strings.HasPrefix(trimmed, "#") ||
		strings.HasPrefix(trimmed, "- ") ||
		strings.HasPrefix(trimmed, "* ") ||
		strings.HasPrefix(trimmed, "```") ||
		strings.HasPrefix(trimmed, "~~~") ||
		strings.HasPrefix(trimmed, "|") ||
		strings.HasPrefix(trimmed, ">") ||
		strings.HasPrefix(trimmed, "<!--") ||
		strings.HasPrefix(trimmed, "<") {
		return false
	}
	return true
}

func findMatchingBaseBullet(ub sectionBullet, baseItems []sectionBullet) (sectionBullet, bool) {
	secKey := strings.ToLower(ub.section)
	ubToks := ruleTokens(ub.line)
	bestScore := 0.0
	var best sectionBullet
	for _, b := range baseItems {
		if b.isNewSec || strings.ToLower(b.section) != secKey {
			continue
		}
		if ub.boldLead != "" && b.boldLead != "" && ub.boldLead == b.boldLead {
			return b, true
		}
		bToks := ruleTokens(b.line)
		if len(ubToks) == 0 || len(bToks) == 0 {
			continue
		}
		inter := 0
		for tok := range ubToks {
			if bToks[tok] {
				inter++
			}
		}
		union := len(ubToks) + len(bToks) - inter
		if union > 0 {
			jaccard := float64(inter) / float64(union)
			if jaccard >= 0.70 && jaccard > bestScore {
				bestScore = jaccard
				best = b
			}
		}
	}
	if bestScore >= 0.70 {
		return best, true
	}
	return sectionBullet{}, false
}

func extractSectionBullets(md string) []sectionBullet {
	// Strip YAML frontmatter if present.
	body := md
	if strings.HasPrefix(body, "---") {
		if idx := strings.Index(body[3:], "\n---"); idx >= 0 {
			body = body[3+idx+4:]
		}
	}
	lines := strings.Split(body, "\n")
	var out []sectionBullet
	currentSection := ""
	currentLevel := 0
	capturedNewSecPara := false
	inPreserve := false
	inCodeFence := false
	inOverrideDepth := 0
	for i := 0; i < len(lines); i++ {
		rawLine := lines[i]
		trimmed := strings.TrimSpace(rawLine)
		if strings.Contains(trimmed, patch.PreserveStart) {
			inPreserve = true
			continue
		}
		if strings.Contains(trimmed, patch.PreserveEnd) {
			inPreserve = false
			continue
		}
		if inPreserve {
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inCodeFence = !inCodeFence
			continue
		}
		if inCodeFence {
			continue
		}
		if level, heading, ok := markdownHeading(trimmed); ok {
			if inOverrideDepth > 0 && level <= inOverrideDepth {
				inOverrideDepth = 0
			}
			if inOverrideDepth == 0 && patch.IsOverrideHeading(trimmed) {
				inOverrideDepth = level
				currentSection = ""
				currentLevel = 0
				capturedNewSecPara = false
				continue
			}
			if inOverrideDepth > 0 {
				continue
			}
			currentSection = heading
			currentLevel = level
			capturedNewSecPara = false
			continue
		}
		if inOverrideDepth > 0 {
			continue
		}
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			rawLines := []string{rawLine}
			parts := []string{strings.TrimSpace(trimmed[2:])}
			for i+1 < len(lines) {
				nextTrim := strings.TrimSpace(lines[i+1])
				if !isContinuationLine(nextTrim) {
					break
				}
				i++
				rawLines = append(rawLines, lines[i])
				parts = append(parts, nextTrim)
			}
			joined := strings.Join(parts, " ")
			norm := normalizeRule("- " + joined)
			if len(norm) >= 8 {
				out = append(out, sectionBullet{
					section:  currentSection,
					line:     "- " + joined,
					raw:      strings.Join(rawLines, "\n"),
					norm:     norm,
					boldLead: extractBoldLead(joined),
				})
			}
			continue
		}
		// Standalone bold-lead guardrail paragraph (e.g. "**Never on main:** ...",
		// "**Verify the base commit before Step 2.** ...").
		if lead := extractBoldLead(trimmed); lead != "" && currentLevel >= 1 {
			rawLines := []string{rawLine}
			parts := []string{trimmed}
			for i+1 < len(lines) {
				nextTrim := strings.TrimSpace(lines[i+1])
				if !isContinuationLine(nextTrim) {
					break
				}
				i++
				rawLines = append(rawLines, lines[i])
				parts = append(parts, nextTrim)
			}
			joined := strings.Join(parts, " ")
			// Require substance beyond a bare bold label.
			if len(joined) > len(lead)+12 {
				norm := normalizeRule("- " + joined)
				out = append(out, sectionBullet{
					section:  currentSection,
					line:     "- " + joined,
					raw:      strings.Join(rawLines, "\n"),
					norm:     norm,
					boldLead: lead,
				})
				capturedNewSecPara = true
			}
			continue
		}
		// Lead prose paragraph of a section (only used when the section heading itself
		// is brand-new in Upstream and absent from Base and Local).
		if !capturedNewSecPara && currentLevel >= 2 && isContinuationLine(trimmed) {
			rawLines := []string{rawLine}
			parts := []string{trimmed}
			for i+1 < len(lines) {
				nextTrim := strings.TrimSpace(lines[i+1])
				if !isContinuationLine(nextTrim) {
					break
				}
				i++
				rawLines = append(rawLines, lines[i])
				parts = append(parts, nextTrim)
			}
			joined := strings.Join(parts, " ")
			norm := normalizeRule(joined)
			if len(norm) >= 24 {
				out = append(out, sectionBullet{
					section:  currentSection,
					line:     joined,
					raw:      strings.Join(rawLines, "\n"),
					norm:     norm,
					isNewSec: true,
				})
				capturedNewSecPara = true
			}
		}
	}
	return out
}

func bulletSet(items []sectionBullet) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, it := range items {
		set[it.norm] = true
	}
	return set
}

func sectionNames(md string) map[string]bool {
	out := map[string]bool{}
	inOverrideDepth := 0
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		level, h, ok := markdownHeading(trimmed)
		if !ok {
			continue
		}
		if inOverrideDepth > 0 && level <= inOverrideDepth {
			inOverrideDepth = 0
		}
		if inOverrideDepth == 0 && patch.IsOverrideHeading(trimmed) {
			inOverrideDepth = level
			continue
		}
		if inOverrideDepth > 0 || h == "" {
			continue
		}
		out[strings.ToLower(h)] = true
	}
	return out
}

func firstSafeHeading(md string) string {
	inOverrideDepth := 0
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		level, h, ok := markdownHeading(trimmed)
		if !ok {
			continue
		}
		if inOverrideDepth > 0 && level <= inOverrideDepth {
			inOverrideDepth = 0
		}
		if inOverrideDepth == 0 && patch.IsOverrideHeading(trimmed) {
			inOverrideDepth = level
			continue
		}
		if inOverrideDepth > 0 {
			continue
		}
		if level == 2 && h != "" {
			return h
		}
	}
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		if level, h, ok := markdownHeading(trimmed); ok && level == 1 && h != "" {
			return h
		}
	}
	return ""
}

func buildPracticeDocs(snap mem.GraphSnapshot, sessions []SessionSummary) []map[string]bool {
	var docs []map[string]bool
	for _, c := range snap.Communities {
		if toks := ruleTokens(c.Name + " " + c.Summary); len(toks) > 0 {
			docs = append(docs, toks)
		}
	}
	for _, c := range snap.Crystals {
		if toks := ruleTokens(c.Title + " " + c.Body); len(toks) > 0 {
			docs = append(docs, toks)
		}
	}
	for _, s := range sessions {
		if toks := ruleTokens(s.Summary + " " + s.Excerpt); len(toks) > 0 {
			docs = append(docs, toks)
		}
	}
	return docs
}

func alreadyPracticedLocally(ruleLine string, practiceDocs []map[string]bool) bool {
	rt := ruleTokens(ruleLine)
	if len(rt) == 0 {
		return false
	}
	for _, doc := range practiceDocs {
		hits := 0
		for tok := range rt {
			if doc[tok] {
				hits++
			}
		}
		if float64(hits)/float64(len(rt)) >= 0.55 {
			return true
		}
	}
	return false
}

var evolveStopWords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "that": true,
	"this": true, "from": true, "into": true, "your": true, "when": true,
	"must": true, "always": true, "never": true, "before": true, "after": true,
	"should": true, "using": true, "every": true, "make": true, "sure": true,
}

func ruleTokens(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(w) >= 3 && !evolveStopWords[w] {
			out[w] = true
		}
	}
	return out
}

func normalizeRule(line string) string {
	cleaned := strings.TrimSpace(strings.TrimLeft(line, "-* "))
	return strings.ToLower(strings.Join(strings.Fields(cleaned), " "))
}
