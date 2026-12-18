package hygiene

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CollectOptions controls read-only local artifact collection.
type CollectOptions struct {
	ProjectDir   string // optional project directory for AGENTS.md / CLAUDE.md / .cursor rules
	HomeDir      string // defaults to os.UserHomeDir()
	SnapshotDir  string // if non-empty, load offline JSON snapshots instead of probing loopback APIs
	NmemAPIURL   string // defaults to http://127.0.0.1:14242
	AlmaAPIURL   string // defaults to http://127.0.0.1:23001
	SkipLoopback bool   // disables local loopback HTTP probes (used in offline tests)
}

// CollectLocal gathers read-only artifacts from local files and optional
// loopback host APIs (or from an offline SnapshotDir when provided).
func CollectLocal(opts CollectOptions) Snapshot {
	if strings.TrimSpace(opts.SnapshotDir) != "" {
		return collectFromSnapshotDir(opts.SnapshotDir)
	}
	home := opts.HomeDir
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	nmemURL := opts.NmemAPIURL
	if nmemURL == "" {
		nmemURL = "http://127.0.0.1:14242"
	}
	almaURL := opts.AlmaAPIURL
	if almaURL == "" {
		almaURL = "http://127.0.0.1:23001"
	}

	var snap Snapshot

	// 1. Project & Claude Code instruction/memory docs.
	if opts.ProjectDir != "" {
		snap.MemoryDocs = append(snap.MemoryDocs, collectProjectDocs(opts.ProjectDir)...)
	}
	if home != "" {
		snap.MemoryDocs = append(snap.MemoryDocs, collectClaudeMemories(filepath.Join(home, ".claude", "projects"))...)
		snap.Skills = append(snap.Skills, collectSkillDir(filepath.Join(home, ".agents", "skills"), "agents")...)
		snap.Skills = append(snap.Skills, collectSkillDir(filepath.Join(home, ".claude", "skills"), "claude-code")...)
	}

	// 2. Optional local loopback probes (strictly read-only GET, 1.5s timeout).
	if !opts.SkipLoopback {
		client := &http.Client{Timeout: 1500 * time.Millisecond}

		if body, ok := httpGetLocal(client, strings.TrimRight(nmemURL, "/")+"/settings/rules"); ok {
			snap.Rules = append(snap.Rules, parseNmemRules(body)...)
		}
		if body, ok := httpGetLocal(client, strings.TrimRight(nmemURL, "/")+"/skills?limit=500"); ok {
			snap.Skills = append(snap.Skills, parseNmemSkills(body)...)
		}
		if body, ok := httpGetLocal(client, strings.TrimRight(almaURL, "/")+"/api/crystal/overview"); ok {
			snap.Crystals = append(snap.Crystals, parseAlmaCrystals(body)...)
		}
		if body, ok := httpGetLocal(client, strings.TrimRight(almaURL, "/")+"/api/skills"); ok {
			snap.Skills = append(snap.Skills, parseAlmaPersonalSkills(body)...)
		} else if home != "" {
			// Fallback to disk scan if Alma API is not running.
			snap.Skills = append(snap.Skills, collectSkillDir(filepath.Join(home, ".config", "alma", "skills"), "alma-personal")...)
		}
	} else if home != "" {
		snap.Skills = append(snap.Skills, collectSkillDir(filepath.Join(home, ".config", "alma", "skills"), "alma-personal")...)
	}

	return snap
}

// collectFromSnapshotDir loads frozen backup JSON files (e.g. from a pre-cleanup
// backup folder) for deterministic offline replay and benchmarking.
func collectFromSnapshotDir(dir string) Snapshot {
	var snap Snapshot
	if b, err := os.ReadFile(filepath.Join(dir, "nmem-rules-before.json")); err == nil {
		snap.Rules = append(snap.Rules, parseNmemRules(b)...)
	} else if b, err := os.ReadFile(filepath.Join(dir, "nmem-rules.json")); err == nil {
		snap.Rules = append(snap.Rules, parseNmemRules(b)...)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "nmem-context-before.json")); err == nil {
		snap.ContextRuleStackBytes = parseNmemContextRuleStackBytes(b)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "nmem-skills-before.json")); err == nil {
		snap.Skills = append(snap.Skills, parseNmemSkills(b)...)
	} else if b, err := os.ReadFile(filepath.Join(dir, "nmem-skills.json")); err == nil {
		snap.Skills = append(snap.Skills, parseNmemSkills(b)...)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "alma-crystals-before.json")); err == nil {
		snap.Crystals = append(snap.Crystals, parseAlmaCrystals(b)...)
	} else if b, err := os.ReadFile(filepath.Join(dir, "alma-crystals.json")); err == nil {
		snap.Crystals = append(snap.Crystals, parseAlmaCrystals(b)...)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "alma-skills-before.json")); err == nil {
		snap.Skills = append(snap.Skills, parseAlmaPersonalSkills(b)...)
	} else if b, err := os.ReadFile(filepath.Join(dir, "alma-skills.json")); err == nil {
		snap.Skills = append(snap.Skills, parseAlmaPersonalSkills(b)...)
	}
	return snap
}

func httpGetLocal(client *http.Client, url string) ([]byte, bool) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, false
	}
	return b, true
}

func collectProjectDocs(projectDir string) []MemoryDocItem {
	var docs []MemoryDocItem
	for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
		p := filepath.Join(projectDir, name)
		if b, err := os.ReadFile(p); err == nil {
			docs = append(docs, MemoryDocItem{
				Source:  "project-guide",
				Label:   name,
				Content: string(b),
				Bytes:   len(b),
				Lines:   countLines(b),
			})
		}
	}
	if b, err := os.ReadFile(filepath.Join(projectDir, ".cursorrules")); err == nil {
		docs = append(docs, MemoryDocItem{
			Source:  "cursor-legacy",
			Label:   ".cursorrules",
			Content: string(b),
			Bytes:   len(b),
			Lines:   countLines(b),
		})
	}
	mdcDir := filepath.Join(projectDir, ".cursor", "rules")
	if entries, err := os.ReadDir(mdcDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".mdc") {
				continue
			}
			if b, err := os.ReadFile(filepath.Join(mdcDir, e.Name())); err == nil {
				docs = append(docs, MemoryDocItem{
					Source:  "cursor-mdc",
					Label:   ".cursor/rules/" + e.Name(),
					Content: string(b),
					Bytes:   len(b),
					Lines:   countLines(b),
				})
			}
		}
	}
	return docs
}

func collectClaudeMemories(projectsRoot string) []MemoryDocItem {
	entries, err := os.ReadDir(projectsRoot)
	if err != nil {
		return nil
	}
	var docs []MemoryDocItem
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		memPath := filepath.Join(projectsRoot, e.Name(), "memory", "MEMORY.md")
		b, err := os.ReadFile(memPath)
		if err != nil {
			continue
		}
		// Sanitize project key to basename-like tail so raw home paths never leak.
		label := "memory/MEMORY.md"
		if parts := strings.Split(strings.Trim(e.Name(), "-"), "-"); len(parts) > 0 {
			label = parts[len(parts)-1] + "/MEMORY.md"
		}
		docs = append(docs, MemoryDocItem{
			Source:  "claude-memory",
			Label:   label,
			Content: string(b),
			Bytes:   len(b),
			Lines:   countLines(b),
		})
	}
	return docs
}

func collectSkillDir(dir, source string) []SkillItem {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var skills []SkillItem
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		full := filepath.Join(dir, name)
		fi, err := os.Stat(full)
		if err != nil {
			// Check if it is a broken symlink.
			if lfi, lerr := os.Lstat(full); lerr == nil && lfi.Mode()&os.ModeSymlink != 0 {
				skills = append(skills, SkillItem{
					Source:     source,
					ID:         name,
					Name:       name,
					Enabled:    true,
					BrokenLink: true,
				})
			}
			continue
		}
		if !fi.IsDir() {
			continue
		}
		skillPath := filepath.Join(full, "SKILL.md")
		b, err := os.ReadFile(skillPath)
		if err != nil {
			continue
		}
		fmName, fmDesc := parseFrontmatterBrief(string(b))
		if fmName == "" {
			fmName = name
		}
		skills = append(skills, SkillItem{
			Source:      source,
			ID:          name,
			Name:        fmName,
			Description: fmDesc,
			Enabled:     true,
			Bytes:       len(b),
		})
	}
	return skills
}

func parseNmemRules(data []byte) []RuleItem {
	var wrap struct {
		Rules []RuleItem `json:"rules"`
	}
	if err := json.Unmarshal(data, &wrap); err == nil && wrap.Rules != nil {
		return wrap.Rules
	}
	var raw []RuleItem
	if err := json.Unmarshal(data, &raw); err == nil {
		return raw
	}
	return nil
}

func parseNmemContextRuleStackBytes(data []byte) int {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return 0
	}
	if rs, ok := raw["rule_stack"]; ok {
		return len(rs)
	}
	return 0
}

func parseNmemSkills(data []byte) []SkillItem {
	var wrap struct {
		Skills []struct {
			ID            string  `json:"id"`
			Stage         string  `json:"stage"`
			Name          *string `json:"name"`
			Title         string  `json:"title"`
			Pitch         string  `json:"pitch"`
			Description   *string `json:"description"`
			EvidenceCount int     `json:"evidence_count"`
		} `json:"skills"`
	}
	if err := json.Unmarshal(data, &wrap); err != nil {
		return nil
	}
	out := make([]SkillItem, 0, len(wrap.Skills))
	for _, s := range wrap.Skills {
		name := ""
		if s.Name != nil {
			name = *s.Name
		}
		desc := s.Pitch
		if s.Description != nil && *s.Description != "" {
			desc = *s.Description
		}
		out = append(out, SkillItem{
			Source:        "nmem",
			ID:            s.ID,
			Name:          name,
			Title:         s.Title,
			Description:   desc,
			Stage:         s.Stage,
			Enabled:       strings.EqualFold(s.Stage, "active"),
			EvidenceCount: s.EvidenceCount,
		})
	}
	return out
}

func parseAlmaPersonalSkills(data []byte) []SkillItem {
	type almaSkill struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Source      string `json:"source"`
		Path        string `json:"path"`
		Enabled     bool   `json:"enabled"`
	}
	var list []almaSkill
	var wrap struct {
		Skills []almaSkill `json:"skills"`
	}
	if err := json.Unmarshal(data, &wrap); err == nil && len(wrap.Skills) > 0 {
		list = wrap.Skills
	} else if err := json.Unmarshal(data, &list); err != nil {
		return nil
	}

	var out []SkillItem
	for _, s := range list {
		if s.Source != "personal" {
			continue
		}
		sz := 0
		if s.Path != "" {
			if fi, err := os.Stat(filepath.Join(s.Path, "SKILL.md")); err == nil {
				sz = int(fi.Size())
			}
		}
		out = append(out, SkillItem{
			Source:      "alma-personal",
			ID:          s.ID,
			Name:        s.Name,
			Description: s.Description,
			Enabled:     s.Enabled,
			Bytes:       sz,
		})
	}
	return out
}

func parseAlmaCrystals(data []byte) []CrystalItem {
	type rawCrystal struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Stage     string `json:"stage"`
		Type      string `json:"type"`
		Dormant   any    `json:"dormant"`
		Checklist string `json:"checklist"`
		UpdatedAt string `json:"updated_at"`
	}
	var ov struct {
		Backpack []rawCrystal `json:"backpack"`
		Formal   []rawCrystal `json:"formal"`
	}
	if err := json.Unmarshal(data, &ov); err != nil {
		return nil
	}
	all := append(ov.Backpack, ov.Formal...)
	out := make([]CrystalItem, 0, len(all))
	for _, c := range all {
		dormant := false
		switch v := c.Dormant.(type) {
		case bool:
			dormant = v
		case float64:
			dormant = v != 0
		}
		var keys []string
		if strings.TrimSpace(c.Checklist) != "" && strings.TrimSpace(c.Checklist) != "{}" {
			var m map[string]any
			if err := json.Unmarshal([]byte(c.Checklist), &m); err == nil {
				for k := range m {
					keys = append(keys, k)
				}
			}
		}
		out = append(out, CrystalItem{
			Source:        "alma",
			ID:            c.ID,
			Name:          c.Name,
			Stage:         c.Stage,
			Type:          c.Type,
			Dormant:       dormant,
			ChecklistKeys: keys,
			ChecklistText: c.Checklist,
			UpdatedAt:     c.UpdatedAt,
		})
	}
	return out
}

func countLines(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	n := bytes.Count(b, []byte{'\n'})
	if b[len(b)-1] != '\n' {
		n++
	}
	return n
}

func parseFrontmatterBrief(text string) (name, desc string) {
	if !strings.HasPrefix(text, "---\n") && !strings.HasPrefix(text, "---\r\n") {
		return "", ""
	}
	rest := text[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return "", ""
	}
	fm := rest[:end]
	for _, line := range strings.Split(fm, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "name:") {
			name = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "name:")), `"'`)
		} else if strings.HasPrefix(line, "description:") {
			desc = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "description:")), `"'`)
		}
	}
	return name, desc
}
