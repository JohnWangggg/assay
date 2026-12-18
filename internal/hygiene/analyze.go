package hygiene

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

var (
	// Strong deterministic anchors indicating a rule or skill belongs to a single
	// project or one-off personal task rather than a global/default context space.
	reHexColor       = regexp.MustCompile(`(?i)#[0-9a-f]{6}\b`)
	rePortNumber     = regexp.MustCompile(`(?i)(?:localhost|127\.0\.0\.1|监听|port)\s*[:：]?\s*\d{4,5}\b|\b:\d{4,5}\b`)
	reBundleID       = regexp.MustCompile(`\b(?:com|io|org|net)\.[a-z0-9_-]+\.[a-z0-9_.-]+\b`)
	reProjectRelPath = regexp.MustCompile(`\b(?:src|public|packages|scripts|out|config|cmd|internal)/[A-Za-z0-9_./-]+\.[a-zA-Z0-9]{1,8}\b|\b[A-Za-z0-9_-]+\.(?:freezed\.dart|g\.dart|html|css|mmdb|sgmodule|yaml|yml|json)\b`)
	reVersionPin     = regexp.MustCompile(`\b(?:v?\d+\.\d+\.\d+|20\d{2}-\d{2}-\d{2}|P[0-9]+(?:\.[0-9]+)?|R[0-9]+\s*(?:负例|FPR|扫描)|S\d+\.\d+)\b`)
	reBacktickFlag   = regexp.MustCompile("`--[a-z0-9][a-z0-9_-]+`")
	reMedicalErrand  = regexp.MustCompile(`(?i)体检|核磁|MRI|院区|门诊|预约|脊髓型|诊所|appointment|clinic`)
	reTemplateNoise  = regexp.MustCompile(`(?i)check-in|例行检查|personal runs|cron|heartbeat|停滞时长`)
	reAlwaysApply    = regexp.MustCompile(`(?im)^\s*alwaysApply\s*:\s*true\s*$`)
	reGlobsField     = regexp.MustCompile(`(?im)^\s*globs\s*:\s*(\S.+)$`)
)

// genericPlatformNouns are high-frequency platform/tool terms that frequently
// trigger false-positive term-frequency crystallization when paired with empty checklists.
var genericPlatformNouns = map[string]bool{
	"github": true,
	"gitlab": true,
	"git":    true,
	"gpt":    true,
	"llm":    true,
	"ai":     true,
	"python": true,
	"golang": true,
	"go":     true,
	"docker": true,
	"node":   true,
	"npm":    true,
	"macos":  true,
	"linux":  true,
	"json":   true,
	"yaml":   true,
	"api":    true,
	"cli":    true,
	"mcp":    true,
}

// AnalyzeAll runs every deterministic, zero-LLM hygiene detector over a Snapshot
// and returns a privacy-safe, deterministically ordered Report.
func AnalyzeAll(snap Snapshot, opts Options) Report {
	now := opts.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	opts.Now = now

	var findings []Finding
	var stores []StoreSummary

	ruleFindings, ruleStore, activeRuleBytes := analyzeRules(snap.Rules, snap.ContextRuleStackBytes, opts)
	if ruleStore.Scanned > 0 || len(ruleFindings) > 0 {
		stores = append(stores, ruleStore)
		findings = append(findings, ruleFindings...)
	}

	skillFindings, skillStore := analyzeSkills(snap.Skills, opts)
	if skillStore.Scanned > 0 || len(skillFindings) > 0 {
		stores = append(stores, skillStore)
		findings = append(findings, skillFindings...)
	}

	crystalFindings, crystalStore := analyzeCrystals(snap.Crystals, opts)
	if crystalStore.Scanned > 0 || len(crystalFindings) > 0 {
		stores = append(stores, crystalStore)
		findings = append(findings, crystalFindings...)
	}

	docFindings, docStore := analyzeMemoryDocs(snap.MemoryDocs, opts)
	if docStore.Scanned > 0 || len(docFindings) > 0 {
		stores = append(stores, docStore)
		findings = append(findings, docFindings...)
	}

	dupFindings := detectCrossToolDuplication(snap.Skills)
	findings = append(findings, dupFindings...)

	sortFindings(findings)

	summary := Summary{
		ActiveRuleBytes: activeRuleBytes,
		ByCategory:      make(map[string]int),
	}
	for _, st := range stores {
		summary.TotalScanned += st.Scanned
	}
	for _, f := range findings {
		summary.ByCategory[string(f.Category)]++
		switch f.Severity {
		case SeverityCritical:
			summary.Critical++
		case SeverityWarn:
			summary.Warn++
		default:
			summary.Info++
		}
	}
	if stores == nil {
		stores = []StoreSummary{}
	}
	if findings == nil {
		findings = []Finding{}
	}

	return Report{
		GeneratedAt: now.Format(time.RFC3339),
		Stores:      stores,
		Summary:     summary,
		Findings:    findings,
	}
}

func analyzeRules(rules []RuleItem, overrideActiveBytes int, opts Options) ([]Finding, StoreSummary, int) {
	store := StoreSummary{Store: "context_rules", Scanned: len(rules)}
	if len(rules) == 0 {
		return nil, store, 0
	}

	var findings []Finding
	activeBytes := 0
	activeCount := 0

	for _, r := range rules {
		status := strings.ToLower(strings.TrimSpace(r.Status))
		if status == "archived" || status == "rejected" {
			continue
		}
		text := strings.TrimSpace(r.Title + "\n" + r.Body)
		if status == "active" {
			activeCount++
			activeBytes += len(text)
		}

		// Retired-repo reference check.
		if term := matchRetiredTerm(r.ID+" "+text, opts.RetiredTerms); term != "" {
			findings = append(findings, Finding{
				ID:         "rule:retired:" + r.ID,
				Category:   CategoryStaleOrRetiredRef,
				Severity:   SeverityWarn,
				Source:     "context_rules",
				Artifact:   r.ID,
				Metric:     fmt.Sprintf("status=%s, ref=%s", status, term),
				Summary:    fmt.Sprintf("Rule %q (%s) references retired identifier %q.", r.ID, status, term),
				Suggestion: "Archive or update this rule so stale repo names do not pollute future sessions.",
			})
		}

		// Global/default space scope-leak check.
		scope := strings.ToLower(strings.TrimSpace(r.Scope))
		if scope == "" || scope == "global" || scope == "space" {
			if cues := detectScopeLeakCues(r.ID, r.Title, r.Body, r.Tags); len(cues) > 0 {
				sev := SeverityWarn
				if status == "active" {
					sev = SeverityCritical
				}
				findings = append(findings, Finding{
					ID:         "rule:scope:" + r.ID,
					Category:   CategoryGlobalScopeLeak,
					Severity:   sev,
					Source:     "context_rules",
					Artifact:   r.ID,
					Metric:     fmt.Sprintf("status=%s, cues=%s", status, strings.Join(cues, ",")),
					Summary:    fmt.Sprintf("Rule %q sits in %s scope (%s) but carries project/errand-specific anchors (%s).", r.ID, scope, status, strings.Join(cues, ", ")),
					Suggestion: "Move to project-local rules or reversibly archive so it stops leaking into unrelated sessions.",
				})
			}
		}
	}

	effectiveBytes := activeBytes
	if overrideActiveBytes > 0 {
		effectiveBytes = overrideActiveBytes
	}
	store.BytesTotal = effectiveBytes

	if effectiveBytes >= RuleStackCriticalByte {
		findings = append(findings, Finding{
			ID:         "rule_stack:bloat",
			Category:   CategoryContextBundleBloat,
			Severity:   SeverityCritical,
			Source:     "context_rules",
			Artifact:   "active_rule_stack",
			Metric:     fmt.Sprintf("%d B across %d active rules (limit %d B)", effectiveBytes, activeCount, RuleStackCriticalByte),
			Summary:    fmt.Sprintf("Always-on active rules inject %d bytes on every session start.", effectiveBytes),
			Suggestion: "Archive project-specific rules out of default/global scope to reclaim startup context budget.",
		})
	} else if effectiveBytes >= RuleStackWarnBytes {
		findings = append(findings, Finding{
			ID:         "rule_stack:bloat",
			Category:   CategoryContextBundleBloat,
			Severity:   SeverityWarn,
			Source:     "context_rules",
			Artifact:   "active_rule_stack",
			Metric:     fmt.Sprintf("%d B across %d active rules (warn %d B)", effectiveBytes, activeCount, RuleStackWarnBytes),
			Summary:    fmt.Sprintf("Always-on active rules inject %d bytes on every session start.", effectiveBytes),
			Suggestion: "Review active global rules and archive narrow project details.",
		})
	}

	store.Findings = len(findings)
	return findings, store, effectiveBytes
}

func analyzeSkills(skills []SkillItem, opts Options) ([]Finding, StoreSummary) {
	store := StoreSummary{Store: "skills", Scanned: len(skills)}
	if len(skills) == 0 {
		return nil, store
	}
	var findings []Finding
	for _, s := range skills {
		stage := strings.ToLower(strings.TrimSpace(s.Stage))
		if stage == "archived" || stage == "rejected" {
			continue
		}
		// Skip disabled host skills from active bloat warnings.
		if stage == "" && !s.Enabled {
			continue
		}
		store.BytesTotal += s.Bytes

		label := s.Name
		if label == "" {
			label = s.Title
		}
		if label == "" {
			label = s.ID
		}
		artifact := fmt.Sprintf("%s:%s", s.Source, label)

		if s.BrokenLink {
			findings = append(findings, Finding{
				ID:         "skill:broken:" + artifact,
				Category:   CategoryStaleOrRetiredRef,
				Severity:   SeverityWarn,
				Source:     s.Source,
				Artifact:   label,
				Metric:     "broken_symlink",
				Summary:    fmt.Sprintf("Skill %q in %s points to a missing symlink target.", label, s.Source),
				Suggestion: "Remove the dead symlink or restore its target directory.",
			})
		}

		// Compaction cliff check for enabled/active skills with byte size.
		if s.Bytes >= SkillCriticalBytes {
			findings = append(findings, Finding{
				ID:         "skill:size:" + artifact,
				Category:   CategoryCompactionOverflow,
				Severity:   SeverityCritical,
				Source:     s.Source,
				Artifact:   label,
				Metric:     fmt.Sprintf("%d / %d B", s.Bytes, SkillCriticalBytes),
				Summary:    fmt.Sprintf("Enabled skill %q (%s) exceeds the 20K host compaction cliff (%d B).", label, s.Source, s.Bytes),
				Suggestion: "Split deep reference prose out of SKILL.md or disable this skill when not actively needed.",
			})
		} else if s.Bytes >= SkillWarnBytes {
			findings = append(findings, Finding{
				ID:         "skill:size:" + artifact,
				Category:   CategoryCompactionOverflow,
				Severity:   SeverityWarn,
				Source:     s.Source,
				Artifact:   label,
				Metric:     fmt.Sprintf("%d / %d B", s.Bytes, SkillCriticalBytes),
				Summary:    fmt.Sprintf("Enabled skill %q (%s) approaches the 20K host compaction cliff (%d B).", label, s.Source, s.Bytes),
				Suggestion: "Trim SKILL.md below 18,000 bytes so critical rules are never silently truncated.",
			})
		}

		combined := label + " " + s.Title + " " + s.Description
		if term := matchRetiredTerm(combined, opts.RetiredTerms); term != "" {
			findings = append(findings, Finding{
				ID:         "skill:retired:" + artifact,
				Category:   CategoryStaleOrRetiredRef,
				Severity:   SeverityWarn,
				Source:     s.Source,
				Artifact:   label,
				Metric:     fmt.Sprintf("ref=%s", term),
				Summary:    fmt.Sprintf("Skill %q (%s) still references retired identifier %q.", label, s.Source, term),
				Suggestion: "Disable or rename this stale skill so it does not fire on outdated workflows.",
			})
		}

		// Candidate/promotable global scope-leak check.
		if stage == "candidate" || stage == "promotable" || stage == "draft" {
			if stage == "draft" && s.EvidenceCount == 0 {
				findings = append(findings, Finding{
					ID:         "skill:unproven:" + artifact,
					Category:   CategoryGlobalScopeLeak,
					Severity:   SeverityInfo,
					Source:     s.Source,
					Artifact:   label,
					Metric:     "stage=draft, evidence=0",
					Summary:    fmt.Sprintf("Draft skill %q (%s) has zero recorded evidence.", label, s.Source),
					Suggestion: "Archive until real-task evidence exists.",
				})
				continue
			}
			if cues := detectScopeLeakCues(s.ID, s.Title, s.Description, nil); len(cues) > 0 {
				findings = append(findings, Finding{
					ID:         "skill:scope:" + artifact,
					Category:   CategoryGlobalScopeLeak,
					Severity:   SeverityWarn,
					Source:     s.Source,
					Artifact:   label,
					Metric:     fmt.Sprintf("stage=%s, cues=%s", stage, strings.Join(cues, ",")),
					Summary:    fmt.Sprintf("Auto-extracted %s skill %q carries project-specific anchors (%s).", stage, label, strings.Join(cues, ", ")),
					Suggestion: "Dismiss from the global candidate pool or keep scoped strictly to its originating project.",
				})
			}
		}
	}
	store.Findings = len(findings)
	return findings, store
}

func analyzeCrystals(crystals []CrystalItem, opts Options) ([]Finding, StoreSummary) {
	store := StoreSummary{Store: "crystals", Scanned: len(crystals)}
	if len(crystals) == 0 {
		return nil, store
	}
	var findings []Finding
	for _, c := range crystals {
		if c.Dormant {
			continue
		}
		nameLower := strings.ToLower(strings.TrimSpace(c.Name))
		stage := strings.ToLower(strings.TrimSpace(c.Stage))

		if stage == "candidate" && len(c.ChecklistKeys) == 0 && genericPlatformNouns[nameLower] {
			findings = append(findings, Finding{
				ID:         "crystal:generic:" + c.ID,
				Category:   CategoryFrequencyTemplateNoise,
				Severity:   SeverityWarn,
				Source:     c.Source,
				Artifact:   c.Name,
				Metric:     "stage=candidate, checklist=empty",
				Summary:    fmt.Sprintf("Candidate crystal %q is a generic platform noun with an empty checklist.", c.Name),
				Suggestion: "Cancel this frequency-noise candidate so unrelated conversations are not mixed together.",
			})
			continue
		}

		if reTemplateNoise.MatchString(c.Name + " " + c.ChecklistText) {
			sev := SeverityWarn
			if stage == "formal" {
				sev = SeverityCritical
			}
			findings = append(findings, Finding{
				ID:         "crystal:template:" + c.ID,
				Category:   CategoryFrequencyTemplateNoise,
				Severity:   sev,
				Source:     c.Source,
				Artifact:   c.Name,
				Metric:     fmt.Sprintf("stage=%s, template_cue", stage),
				Summary:    fmt.Sprintf("Crystal %q (%s) appears driven by a recurring check-in/cron template or stale stall log.", c.Name, stage),
				Suggestion: "Mark dormant or cancel so automated template prompts are not mistaken for domain knowledge.",
			})
		}

		// Stale formal snapshot check (>21 days since last update with unresolved status text).
		if stage == "formal" && c.UpdatedAt != "" {
			if ts, err := time.Parse(time.RFC3339, c.UpdatedAt); err == nil {
				ageDays := int(opts.Now.Sub(ts).Hours() / 24)
				if ageDays >= 21 {
					findings = append(findings, Finding{
						ID:         "crystal:stale:" + c.ID,
						Category:   CategoryStaleOrRetiredRef,
						Severity:   SeverityInfo,
						Source:     c.Source,
						Artifact:   c.Name,
						Metric:     fmt.Sprintf("age=%dd", ageDays),
						Summary:    fmt.Sprintf("Formal crystal %q has not been updated in %d days.", c.Name, ageDays),
						Suggestion: "Review whether this snapshot is still active or mark it dormant.",
					})
				}
			}
		}
	}
	store.Findings = len(findings)
	return findings, store
}

func analyzeMemoryDocs(docs []MemoryDocItem, _ Options) ([]Finding, StoreSummary) {
	store := StoreSummary{Store: "instruction_docs", Scanned: len(docs)}
	if len(docs) == 0 {
		return nil, store
	}
	var findings []Finding
	hasCursorMDC := false
	hasProjectGuide := false
	var legacyCursor []MemoryDocItem

	for _, d := range docs {
		store.BytesTotal += d.Bytes
		switch d.Source {
		case "claude-memory":
			if d.Lines > MemoryCriticalLines || d.Bytes > MemoryCriticalBytes {
				findings = append(findings, Finding{
					ID:         "memdoc:cliff:" + d.Label,
					Category:   CategoryCompactionOverflow,
					Severity:   SeverityCritical,
					Source:     d.Source,
					Artifact:   d.Label,
					Metric:     fmt.Sprintf("%d lines, %d B (limit %dL / %d B)", d.Lines, d.Bytes, MemoryCriticalLines, MemoryCriticalBytes),
					Summary:    fmt.Sprintf("Claude Code %s exceeds the silent 200-line / 25KB auto-memory truncation limit.", d.Label),
					Suggestion: "Convert MEMORY.md to a 1-line-per-entry index and move details into linked topic files.",
				})
			} else if d.Lines >= MemoryWarnLines || d.Bytes >= MemoryWarnBytes {
				findings = append(findings, Finding{
					ID:         "memdoc:cliff:" + d.Label,
					Category:   CategoryCompactionOverflow,
					Severity:   SeverityWarn,
					Source:     d.Source,
					Artifact:   d.Label,
					Metric:     fmt.Sprintf("%d lines, %d B (limit %dL / %d B)", d.Lines, d.Bytes, MemoryCriticalLines, MemoryCriticalBytes),
					Summary:    fmt.Sprintf("Claude Code %s is approaching the 200-line / 25KB truncation limit.", d.Label),
					Suggestion: "Prune stale entries before Claude Code silently drops lines past 200.",
				})
			}
		case "cursor-mdc":
			hasCursorMDC = true
			if reAlwaysApply.MatchString(d.Content) && !reGlobsField.MatchString(d.Content) {
				findings = append(findings, Finding{
					ID:         "cursor:always:" + d.Label,
					Category:   CategoryCursorScopeLeak,
					Severity:   SeverityWarn,
					Source:     d.Source,
					Artifact:   d.Label,
					Metric:     fmt.Sprintf("alwaysApply=true, globs=none, %d B", d.Bytes),
					Summary:    fmt.Sprintf("Cursor rule %s sets alwaysApply: true without a narrow glob filter.", d.Label),
					Suggestion: "Add explicit `globs:` or switch to `alwaysApply: false` with a clear `description:` for progressive loading.",
				})
			}
		case "cursor-legacy":
			legacyCursor = append(legacyCursor, d)
		case "project-guide":
			hasProjectGuide = true
			if d.Lines > RootGuideWarnLines {
				findings = append(findings, Finding{
					ID:         "guide:bloat:" + d.Label,
					Category:   CategoryCompactionOverflow,
					Severity:   SeverityWarn,
					Source:     d.Source,
					Artifact:   d.Label,
					Metric:     fmt.Sprintf("%d lines, %d B (recommended <= %dL)", d.Lines, d.Bytes, RootGuideWarnLines),
					Summary:    fmt.Sprintf("Root instruction file %s is %d lines long (>200 lines degrades instruction-following).", d.Label, d.Lines),
					Suggestion: "Keep root AGENTS.md/CLAUDE.md concise and move deep guides into progressive-disclosure docs or skills.",
				})
			}
		}
	}

	if len(legacyCursor) > 0 && (hasCursorMDC || hasProjectGuide) {
		for _, d := range legacyCursor {
			findings = append(findings, Finding{
				ID:         "cursor:legacy:" + d.Label,
				Category:   CategoryCursorScopeLeak,
				Severity:   SeverityWarn,
				Source:     d.Source,
				Artifact:   d.Label,
				Metric:     fmt.Sprintf("%d B alongside modern rules", d.Bytes),
				Summary:    fmt.Sprintf("Legacy %s coexists with .cursor/rules/*.mdc or AGENTS.md, risking conflicting directives.", d.Label),
				Suggestion: "Migrate active constraints into scoped .cursor/rules/*.mdc or root AGENTS.md and remove .cursorrules.",
			})
		}
	}

	store.Findings = len(findings)
	return findings, store
}

// detectCrossToolDuplication flags identical skill names installed across
// separate host roots or high-overlap active skill descriptions.
func detectCrossToolDuplication(skills []SkillItem) []Finding {
	type activeSkill struct {
		source string
		name   string
		tokens map[string]bool
	}
	var active []activeSkill
	byName := make(map[string][]string)

	for _, s := range skills {
		stage := strings.ToLower(strings.TrimSpace(s.Stage))
		// A candidate is a lead, not an installation. Scope checks for drafts
		// and candidates still run separately in analyzeSkills.
		if !s.Enabled || (stage != "" && stage != "active") {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(s.Name))
		if name == "" {
			continue
		}
		byName[name] = append(byName[name], s.Source)
		active = append(active, activeSkill{
			source: s.Source,
			name:   name,
			tokens: normalizeTokens(name + " " + s.Title + " " + s.Description),
		})
	}

	var findings []Finding
	// 1. Exact duplicate skill name across distinct host stores (excluding intentional
	// agents+claude dual targets only when from non-canonical duplicate pairs).
	seenExact := make(map[string]bool)
	for name, srcs := range byName {
		uniq := uniqueSorted(srcs)
		if len(uniq) < 2 {
			continue
		}
		// agents + claude-code is Assay's standard dual-target compilation pair;
		// flag only when alma-personal or nmem also duplicates the same skill name.
		if len(uniq) == 2 && uniq[0] == "agents" && uniq[1] == "claude-code" {
			continue
		}
		if seenExact[name] {
			continue
		}
		seenExact[name] = true
		findings = append(findings, Finding{
			ID:         "dup:exact:" + name,
			Category:   CategoryCrossToolDuplication,
			Severity:   SeverityWarn,
			Source:     strings.Join(uniq, "+"),
			Artifact:   name,
			Metric:     fmt.Sprintf("%d stores", len(uniq)),
			Summary:    fmt.Sprintf("Skill %q is enabled across multiple stores (%s).", name, strings.Join(uniq, ", ")),
			Suggestion: "Check ownership, scope and version before treating the same name as a duplicate.",
		})
	}

	// 2. High lexical overlap between distinct enabled skills (e.g., two anti-drift skills).
	seenPair := make(map[string]bool)
	for i := 0; i < len(active); i++ {
		for j := i + 1; j < len(active); j++ {
			a, b := active[i], active[j]
			if a.name == b.name {
				continue
			}
			sim := jaccard(a.tokens, b.tokens)
			if sim < 0.38 {
				continue
			}
			k1, k2 := a.name, b.name
			if k1 > k2 {
				k1, k2 = k2, k1
			}
			pairKey := k1 + "|" + k2
			if seenPair[pairKey] {
				continue
			}
			seenPair[pairKey] = true
			findings = append(findings, Finding{
				ID:         "dup:overlap:" + pairKey,
				Category:   CategoryCrossToolDuplication,
				Severity:   SeverityWarn,
				Source:     a.source + "+" + b.source,
				Artifact:   k1 + " / " + k2,
				Metric:     fmt.Sprintf("overlap=%.0f%%", sim*100),
				Summary:    fmt.Sprintf("Enabled skills %q and %q overlap heavily (%.0f%% token overlap).", k1, k2, sim*100),
				Suggestion: "Compare triggers, scope and exceptions. Similar descriptions alone do not establish duplication.",
			})
		}
	}
	return findings
}

func detectScopeLeakCues(id, title, body string, tags []string) []string {
	text := id + "\n" + title + "\n" + body
	var cues []string
	if reHexColor.MatchString(text) {
		cues = append(cues, "ui_hex_color")
	}
	if rePortNumber.MatchString(text) {
		cues = append(cues, "hardcoded_port")
	}
	if reBundleID.MatchString(text) {
		cues = append(cues, "bundle_id")
	}
	if reProjectRelPath.MatchString(text) {
		cues = append(cues, "project_file_path")
	}
	if reVersionPin.MatchString(text) {
		cues = append(cues, "pinned_version_or_phase")
	}
	if reBacktickFlag.MatchString(text) {
		cues = append(cues, "project_cli_flag")
	}
	if reMedicalErrand.MatchString(text) {
		cues = append(cues, "personal_medical_errand")
	}
	// Generic public narrow-domain tags that rarely belong in an always-on global space.
	tagSet := make(map[string]bool)
	for _, t := range tags {
		tagSet[strings.ToLower(strings.TrimSpace(t))] = true
	}
	for _, narrow := range []string{"sleep", "watchos", "watch", "testflight", "medical", "appointment", "ocr", "flutter", "reverse-engineering", "proxy", "audio", "metrics"} {
		if tagSet[narrow] {
			cues = append(cues, "narrow_domain_tag:"+narrow)
			break
		}
	}
	return cues
}

func matchRetiredTerm(text string, retired []string) string {
	lower := strings.ToLower(text)
	for _, term := range retired {
		t := strings.ToLower(strings.TrimSpace(term))
		if t != "" && strings.Contains(lower, t) {
			return term
		}
	}
	return ""
}

func normalizeTokens(s string) map[string]bool {
	stop := map[string]bool{
		"the": true, "and": true, "for": true, "with": true, "that": true,
		"this": true, "from": true, "when": true, "your": true, "into": true,
		"use": true, "only": true, "not": true, "before": true, "after": true,
		"are": true, "can": true, "all": true, "any": true, "one": true,
		"check": true, "run": true, "skill": true, "rules": true, "rule": true,
	}
	out := make(map[string]bool)
	var cur []rune
	flush := func() {
		if len(cur) >= 3 {
			tok := strings.ToLower(string(cur))
			if !stop[tok] {
				out[tok] = true
			}
		}
		cur = cur[:0]
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur = append(cur, r)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if b[k] {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func uniqueSorted(in []string) []string {
	m := make(map[string]bool, len(in))
	var out []string
	for _, v := range in {
		if !m[v] {
			m[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func severityRank(s Severity) int {
	switch s {
	case SeverityCritical:
		return 0
	case SeverityWarn:
		return 1
	default:
		return 2
	}
}

func sortFindings(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		ri, rj := severityRank(findings[i].Severity), severityRank(findings[j].Severity)
		if ri != rj {
			return ri < rj
		}
		if findings[i].Category != findings[j].Category {
			return findings[i].Category < findings[j].Category
		}
		if findings[i].Source != findings[j].Source {
			return findings[i].Source < findings[j].Source
		}
		return findings[i].Artifact < findings[j].Artifact
	})
}
