package hygiene

import "time"

// Severity ranks deterministic hygiene findings from highest to lowest urgency.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityWarn     Severity = "warn"
	SeverityInfo     Severity = "info"
)

// Category classifies each deterministic hygiene failure mode observed across
// auto-generating AI coding hosts and memory stores.
type Category string

const (
	CategoryCompactionOverflow     Category = "compaction_overflow"
	CategoryContextBundleBloat     Category = "context_bundle_bloat"
	CategoryGlobalScopeLeak        Category = "global_scope_leak"
	CategoryStaleOrRetiredRef      Category = "stale_or_retired_ref"
	CategoryFrequencyTemplateNoise Category = "frequency_template_noise"
	CategoryCursorScopeLeak        Category = "cursor_scope_leak"
	CategoryCrossToolDuplication   Category = "cross_tool_duplication"
)

// Threshold constants calibrated from real host boundaries (2026):
//   - Skill compaction cliff: 20,000 bytes (warn at 18,000 bytes).
//   - Claude Code MEMORY.md silent truncation: 200 lines or 25,000 bytes.
//   - Root AGENTS.md / CLAUDE.md bloat: 200 lines.
//   - Always-on global rule payload: 8,000 bytes warn / 16,000 bytes critical.
const (
	SkillWarnBytes        = 18_000
	SkillCriticalBytes    = 20_000
	MemoryWarnLines       = 180
	MemoryCriticalLines   = 200
	MemoryWarnBytes       = 22_000
	MemoryCriticalBytes   = 25_000
	RootGuideWarnLines    = 200
	RuleStackWarnBytes    = 8_000
	RuleStackCriticalByte = 16_000
)

// RuleItem is a normalized always-on context rule from a local memory store
// (for example Nowledge Mem /settings/rules).
type RuleItem struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Body   string   `json:"body"`
	Scope  string   `json:"scope"`  // "global" | "space" | "agent" | "project"
	Status string   `json:"status"` // "active" | "draft" | "archived"
	Tags   []string `json:"tags,omitempty"`
}

// SkillItem is a normalized local skill or auto-extracted candidate skill.
type SkillItem struct {
	Source        string `json:"source"` // e.g. "agents", "claude-code", "alma-personal", "nmem"
	ID            string `json:"id"`
	Name          string `json:"name"`
	Title         string `json:"title,omitempty"`
	Description   string `json:"description,omitempty"`
	Stage         string `json:"stage,omitempty"` // "active" | "promotable" | "candidate" | "draft" | "archived" | "rejected"
	Enabled       bool   `json:"enabled"`
	Bytes         int    `json:"bytes"`
	EvidenceCount int    `json:"evidence_count,omitempty"`
	BrokenLink    bool   `json:"broken_link,omitempty"`
}

// CrystalItem is a normalized auto-crystallized entity/rule from a chat host
// backpack (such as Alma's /api/crystal/overview).
type CrystalItem struct {
	Source        string   `json:"source"` // e.g. "alma"
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Stage         string   `json:"stage"` // "candidate" | "formal"
	Type          string   `json:"type,omitempty"`
	Dormant       bool     `json:"dormant"`
	ChecklistKeys []string `json:"checklist_keys,omitempty"`
	ChecklistText string   `json:"checklist_text,omitempty"`
	UpdatedAt     string   `json:"updated_at,omitempty"`
}

// MemoryDocItem represents a markdown/rule instruction file such as Claude Code
// MEMORY.md, Cursor .cursor/rules/*.mdc, legacy .cursorrules, AGENTS.md, or CLAUDE.md.
type MemoryDocItem struct {
	Source  string `json:"source"` // e.g. "claude-memory", "cursor-mdc", "cursor-legacy", "project-guide"
	Label   string `json:"label"`  // sanitized label (never a raw /Users/... path)
	Content string `json:"-"`      // content is analyzed in memory and never serialized into reports
	Bytes   int    `json:"bytes"`
	Lines   int    `json:"lines"`
}

// Snapshot holds all normalized read-only inputs for one deterministic audit run.
type Snapshot struct {
	Rules      []RuleItem      `json:"rules,omitempty"`
	Skills     []SkillItem     `json:"skills,omitempty"`
	Crystals   []CrystalItem   `json:"crystals,omitempty"`
	MemoryDocs []MemoryDocItem `json:"memory_docs,omitempty"`
	// ContextRuleStackBytes optionally overrides the computed active-rule byte
	// count when an authoritative Context Bundle measurement is available.
	ContextRuleStackBytes int `json:"context_rule_stack_bytes,omitempty"`
}

// Options configures deterministic hygiene analysis.
type Options struct {
	// RetiredTerms lists retired repository or product names (case-insensitive)
	// that should be flagged when still active in rules or skills.
	RetiredTerms []string
	// Now anchors staleness checks; defaults to time.Now().UTC().
	Now time.Time
}

// Finding is one actionable, sanitized hygiene finding (never embeds raw home paths).
type Finding struct {
	ID         string   `json:"id"`
	Category   Category `json:"category"`
	Severity   Severity `json:"severity"`
	Source     string   `json:"source"`
	Artifact   string   `json:"artifact"`
	Metric     string   `json:"metric,omitempty"`
	Summary    string   `json:"summary"`
	Suggestion string   `json:"suggestion"`
}

// StoreSummary reports coverage for one audited local store.
type StoreSummary struct {
	Store      string `json:"store"`
	Scanned    int    `json:"scanned"`
	Findings   int    `json:"findings"`
	BytesTotal int    `json:"bytes_total,omitempty"`
}

// Summary aggregates report counts for quick scanning and machine contracts.
type Summary struct {
	TotalScanned    int            `json:"total_scanned"`
	Critical        int            `json:"critical"`
	Warn            int            `json:"warn"`
	Info            int            `json:"info"`
	ActiveRuleBytes int            `json:"active_rule_bytes"`
	ByCategory      map[string]int `json:"by_category"`
}

// Report is the single JSON document emitted by `assay check --artifacts --json`.
type Report struct {
	GeneratedAt string         `json:"generated_at"`
	Stores      []StoreSummary `json:"stores"`
	Summary     Summary        `json:"summary"`
	Findings    []Finding      `json:"findings"`
}
