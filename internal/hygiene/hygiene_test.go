package hygiene

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAnalyzeAllDetectsFiveAutoGeneratorFailureModes(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

	snap := Snapshot{
		ContextRuleStackBytes: 24_000,
		Rules: []RuleItem{
			{
				ID:     "global-lang",
				Title:  "Respond in Chinese and keep technical identifiers in English",
				Body:   "Use concise Chinese for summaries while keeping code identifiers verbatim.",
				Scope:  "global",
				Status: "active",
				Tags:   []string{"communication", "preference"},
			},
			{
				ID:     "demo-ui-hex",
				Title:  "Keep light-mode secondary labels dark enough",
				Body:   "In src/index.css use #4E545B and keep localhost:8080 proxy active.",
				Scope:  "space",
				Status: "active",
				Tags:   []string{"ui"},
			},
			{
				ID:     "legacy-repo-rule",
				Title:  "Check canonical apply bounds in old-repo",
				Body:   "When running old-repo apply, validate target paths.",
				Scope:  "space",
				Status: "draft",
			},
			{
				ID:     "archived-noise",
				Title:  "Archived rule with #FF6B6B should be ignored",
				Body:   "Already archived.",
				Scope:  "space",
				Status: "archived",
			},
		},
		Skills: []SkillItem{
			{
				Source:      "alma-personal",
				ID:          "oversized-ui",
				Name:        "oversized-ui-skill",
				Description: "Large skill exceeding compaction cliff",
				Enabled:     true,
				Bytes:       22_500,
			},
			{
				Source:      "agents",
				ID:          "anti-drift-audit",
				Name:        "anti-drift-audit",
				Description: "Run read-only strategic anti-drift audit across git history against north star roadmap decisions",
				Enabled:     true,
				Bytes:       4_500,
			},
			{
				Source:      "alma-personal",
				ID:          "north-star-drift-guardrails",
				Name:        "north-star-drift-guardrails",
				Description: "Run strategic anti-drift audit against north star roadmap decisions across multi-round sessions",
				Enabled:     true,
				Bytes:       9_000,
			},
			{
				Source:        "nmem",
				ID:            "cand-1",
				Title:         "Validate package com.example.demo on localhost:6152",
				Description:   "Run scripts/check.sh on packages/candidate/demo.json",
				Stage:         "promotable",
				EvidenceCount: 12,
			},
			{
				Source:     "agents",
				ID:         "dead-link",
				Name:       "dead-link",
				Enabled:    true,
				BrokenLink: true,
			},
		},
		Crystals: []CrystalItem{
			{
				Source: "alma",
				ID:     "cry_1",
				Name:   "github",
				Stage:  "candidate",
			},
			{
				Source:        "alma",
				ID:            "cry_2",
				Name:          "routine personal runs",
				Stage:         "formal",
				ChecklistKeys: []string{"identity"},
				ChecklistText: "Recurring check-in prompt asking for personal runs status",
				UpdatedAt:     "2026-11-10T00:00:00Z",
			},
			{
				Source:        "alma",
				ID:            "cry_3",
				Name:          "healthy-rule",
				Stage:         "formal",
				ChecklistKeys: []string{"subjects", "conditions"},
				ChecklistText: "Verified cross-project workflow",
				UpdatedAt:     "2026-12-17T00:00:00Z",
			},
		},
		MemoryDocs: []MemoryDocItem{
			{
				Source:  "claude-memory",
				Label:   "demo/MEMORY.md",
				Lines:   215,
				Bytes:   19_000,
				Content: strings.Repeat("entry\n", 215),
			},
			{
				Source:  "cursor-mdc",
				Label:   ".cursor/rules/broad.mdc",
				Bytes:   1200,
				Lines:   30,
				Content: "---\ndescription: broad rule\nalwaysApply: true\n---\nAlways use pattern X.\n",
			},
			{
				Source:  "cursor-legacy",
				Label:   ".cursorrules",
				Bytes:   800,
				Lines:   20,
				Content: "Legacy cursor instructions.\n",
			},
			{
				Source:  "project-guide",
				Label:   "AGENTS.md",
				Bytes:   4000,
				Lines:   95,
				Content: strings.Repeat("line\n", 95),
			},
		},
	}

	rep := AnalyzeAll(snap, Options{
		RetiredTerms: []string{"old-repo"},
		Now:          now,
	})

	wantCategories := []Category{
		CategoryContextBundleBloat,
		CategoryGlobalScopeLeak,
		CategoryStaleOrRetiredRef,
		CategoryCompactionOverflow,
		CategoryFrequencyTemplateNoise,
		CategoryCursorScopeLeak,
		CategoryCrossToolDuplication,
	}
	for _, cat := range wantCategories {
		if rep.Summary.ByCategory[string(cat)] == 0 {
			t.Errorf("expected at least one finding in category %q, got 0 (all=%v)", cat, rep.Summary.ByCategory)
		}
	}

	// Clean rule and clean crystal must produce zero findings.
	for _, f := range rep.Findings {
		if f.Artifact == "global-lang" || f.Artifact == "archived-noise" || f.Artifact == "healthy-rule" || f.Artifact == "AGENTS.md" {
			t.Errorf("unexpected false positive finding for clean artifact %q: %+v", f.Artifact, f)
		}
	}
}

func TestDuplicationRequiresTwoEnabledSkills(t *testing.T) {
	const shared = "compare project evidence before recommending changes from independent upstream methods"
	host := SkillItem{Source: "alma-personal", Name: "check-evidence", Description: shared, Enabled: true}
	for _, name := range []string{host.Name, "review-evidence"} {
		for _, stage := range []string{"candidate", "draft", "promotable", "stale", "rejected", "archived", "active"} {
			t.Run(name+"/"+stage, func(t *testing.T) {
				other := parseNmemSkills([]byte(`{"skills":[{"name":"` + name + `","stage":"` + stage + `","description":"` + shared + `"}]}`))
				if len(other) != 1 {
					t.Fatal("fixture was not parsed")
				}
				got := detectCrossToolDuplication(append(other, host))
				if stage != "active" && len(got) != 0 {
					t.Fatalf("%s must not be reported as an enabled duplicate", stage)
				}
				if stage == "active" && (len(got) != 1 || strings.Contains(got[0].Suggestion, "disable")) {
					t.Fatalf("expected a review lead, not a disable recommendation: %+v", got)
				}
			})
		}
	}
}

func TestCollectLocalOfflineProjectAndSkillDirs(t *testing.T) {
	proj := t.TempDir()
	home := t.TempDir()

	if err := os.WriteFile(filepath.Join(proj, "AGENTS.md"), []byte(strings.Repeat("rule\n", 210)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, ".cursorrules"), []byte("legacy\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(proj, ".cursor", "rules"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, ".cursor", "rules", "global.mdc"), []byte("---\nalwaysApply: true\n---\nUse foo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	memDir := filepath.Join(home, ".claude", "projects", "-tmp-demo-proj", "memory")
	if err := os.MkdirAll(memDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(memDir, "MEMORY.md"), []byte(strings.Repeat("- item\n", 205)), 0o600); err != nil {
		t.Fatal(err)
	}

	snap := CollectLocal(CollectOptions{
		ProjectDir:   proj,
		HomeDir:      home,
		SkipLoopback: true,
	})
	rep := AnalyzeAll(snap, Options{})

	if rep.Summary.ByCategory[string(CategoryCompactionOverflow)] < 2 {
		t.Fatalf("expected MEMORY.md (>200L) and AGENTS.md (>200L) compaction warnings, got %+v", rep.Summary.ByCategory)
	}
	if rep.Summary.ByCategory[string(CategoryCursorScopeLeak)] < 2 {
		t.Fatalf("expected alwaysApply .mdc and legacy .cursorrules findings, got %+v", rep.Summary.ByCategory)
	}
	// Privacy check: no raw temp dir path should leak into Artifact labels.
	for _, f := range rep.Findings {
		if strings.Contains(f.Artifact, home) || strings.Contains(f.Artifact, proj) {
			t.Fatalf("raw local path leaked in finding artifact: %q", f.Artifact)
		}
	}
}
