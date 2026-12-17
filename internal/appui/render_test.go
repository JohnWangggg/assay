package appui

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func buildFixtureAppForRender(t *testing.T, page string, skinIndex int) *app {
	t.Helper()
	longRule := "禁止在未复现失败测试的情况下直接修改生产源码，并且每次修改后必须运行全套回归测试，确认输出中不存在隐藏的 exit 0 假绿或者管道吞错情况。" + strings.Repeat("这是用于验证长规则在试用规则列表与右侧详情页展示效果的补充说明。", 5)
	snap := &Snapshot{
		Home: t.TempDir(),
		Rules: []RuleState{
			{
				Hash:       "h1",
				Text:       longRule,
				Summary:    shortRuleText(longRule),
				Skill:      "/demo/projects/very-long-workspace-name/some-project",
				Action:     "added",
				TS:         "2026-12-17T08:00:00Z",
				Compliant:  4,
				Violated:   2,
				Unobserved: 1,
			},
			{
				Hash:       "h2",
				Text:       "修 Bug 前先跑一次失败测试确认复现，再动手修改业务代码。",
				Summary:    "修 Bug 前先跑一次失败测试确认复现，再动手修改业务代码。",
				Skill:      "project:/demo/projects/sample-cli",
				Action:     "distilled",
				TS:         "2026-12-16T10:20:00Z",
				Compliant:  7,
				Violated:   0,
				Unobserved: 0,
			},
			{
				Hash:       "h3",
				Text:       "任何批量迁移或配置改写前，先完整备份原文件并确保一键可回滚。",
				Summary:    "任何批量迁移或配置改写前，先完整备份原文件并确保一键可回滚。",
				Skill:      "test-driven-development",
				Action:     "rolled_back",
				TS:         "2026-12-15T14:00:00Z",
				Compliant:  1,
				Violated:   3,
				Unobserved: 2,
			},
		},
		Verdicts: []VerdictRow{
			{TS: "2026-12-17T08:10:00Z", RuleHash: "h1", RuleText: longRule, Skill: "project:/demo/projects/sample-cli", Verdict: "violated"},
			{TS: "2026-12-16T11:00:00Z", RuleHash: "h2", RuleText: "修 Bug 前先跑一次失败测试确认复现。", Skill: "test-driven-development", Verdict: "compliant"},
		},
		History: map[string][]VerdictRow{
			"h1": {
				{TS: "2026-12-17T08:10:00Z", RuleHash: "h1", Verdict: "violated"},
				{TS: "2026-12-16T19:00:00Z", RuleHash: "h1", Verdict: "compliant"},
				{TS: "2026-12-15T12:30:00Z", RuleHash: "h1", Verdict: "unobserved"},
			},
		},
		Funnel: TrialFunnel{Proposed: 12, Active: 18, Promoted: 4, RolledBack: 2, Rejected: 5, Distilled: 9},
		Trend: []VerdictTrendPoint{
			{Day: "2026-12-16", Compliant: 5, Violated: 2, Unobserved: 1},
			{Day: "2026-12-17", Compliant: 8, Violated: 1, Unobserved: 0},
		},
		Skills: []SkillSignal{
			{Skill: "test-driven-development", Label: "test-driven-development", Compliant: 8, Violated: 2, Unobserved: 1, Recurrences: 1},
		},
	}
	backend := &QuickstartBackend{
		ListProjects: func() []QuickstartProject {
			return []QuickstartProject{
				{Name: "示例前端项目", Source: "OMP", Age: "5 分钟前", Path: "/demo/web"},
				{Name: "acme-api", Source: "Claude Code", Age: "1 小时前", Path: "/demo/acme-api"},
				{Name: "示例服务后端", Source: "OMP", Age: "3 小时前", Path: "/demo/api"},
				{Name: "sample-sync-app", Source: "Codex", Age: "昨天", Path: "/demo/sync"},
			}
		},
		RunCheck: func(projectPath string, zh bool) QuickstartCheckResult {
			if !zh {
				return QuickstartCheckResult{
					Status:      "ok",
					ProjectName: "demo-frontend",
					SourceLabel: "OMP",
					Badge:       "Needs review",
					Severity:    "warn",
					Headline:    "Across 8 code-edit epochs: 0 full-suite green, 2 targeted-only, 6 unverified/failing.",
					Detail:      "Workflow note: 8 epochs edited code before seeing a failing test (ignore for greenfield scaffolding).",
					NextHint:    "Tip: enable the guardrail below (removable anytime with byte-exact restore).",
				}
			}
			return QuickstartCheckResult{
				Status:      "ok",
				ProjectName: "示例前端项目",
				SourceLabel: "OMP",
				Badge:       "需关注",
				Severity:    "warn",
				Headline:    "8 个源码改动周期中，0 个收尾跑通全套、2 个仅跑局部测试、6 个改完未通过/未跑全套。",
				Detail:      "流程提醒：发现 8 条纪律提醒（如未先复现失败测试就修改源码；若是新建脚手架可忽略）。",
				NextHint:    "建议：点击下方卡片开启防改坏守卫（随时可一键无痕关闭）。",
			}
		},
		GuardStatus: func(projectPath string) QuickstartGuardState {
			return QuickstartGuardState{
				ProjectName:   "示例前端项目",
				ProjectPath:   projectPath,
				AnyActive:     false,
				DefaultTarget: "claude-code",
				Hosts: []QuickstartGuardHost{
					{Target: "claude-code", Label: "Claude Code", Active: false, ConfigFile: ".claude/settings.local.json"},
					{Target: "codex", Label: "Codex", Active: false, ConfigFile: ".codex/hooks.json"},
					{Target: "omp", Label: "OMP", Active: false, ConfigFile: ".omp/extensions/assay-d4-hook.mjs"},
				},
			}
		},
		SkillsState: func() QuickstartSkillsState {
			return QuickstartSkillsState{
				CachedCount: 15,
				Warnings: []QuickstartSkillWarning{
					{Upstream: "superpowers", Skill: "subagent-driven-development", Bytes: 19980, Limit: 20000},
				},
				RecentApplies: []QuickstartAppliedEntry{
					{Date: "2026-12-17", Skill: "test-driven-development"},
				},
				LatestStamp: "20261217T090000Z",
			}
		},
	}
	return &app{
		snap:      snap,
		qs:        newQuickstartState(backend, true),
		page:      page,
		sections:  map[string]bool{"quickstart": true, "main": true},
		skinIndex: skinIndex,
		zh:        true,
		home:      snap.Home,
	}
}

func TestInteractiveClicksNeverPanic(t *testing.T) {
	a := buildFixtureAppForRender(t, "trials", 0)
	tester := ui.NewTester(a.view, 1080, 740)
	tester.Frame()

	// Regression for panic: index out of range [-1] when clicking status filters
	// whose matching slice no longer contains the previously selected rule Key.
	for _, label := range []string{"试用中", "已晋升", "已回滚", "待审/拒", "全部", "已晋升", "试用中"} {
		if err := tester.Click(label); err != nil {
			t.Fatalf("Click(%q): %v", label, err)
		}
		tester.Frame()
	}

	// Zero-match search filter and clear.
	a.filter = "___NO_MATCH___"
	tester.Frame()
	if err := tester.Click("清空"); err != nil {
		t.Fatalf("Click 清空: %v", err)
	}
	tester.Frame()

	// Switch live to English and verify English filters & labels work without panic.
	if err := tester.Click("EN"); err != nil {
		t.Fatalf("Click EN: %v", err)
	}
	tester.Frame()
	if a.zh {
		t.Fatal("expected a.zh=false after clicking EN")
	}
	for _, label := range []string{"Promoted", "Rolled Back", "All"} {
		if err := tester.Click(label); err != nil {
			t.Fatalf("Click EN filter %q: %v", label, err)
		}
		tester.Frame()
	}

	// Navigate through all pages and themes in English, then back to Chinese.
	for _, nav := range []string{"Verdicts", "Violated", "Compliant", "Overview", "Signals", "Quickstart"} {
		if err := tester.Click(nav); err != nil {
			t.Fatalf("Click %q: %v", nav, err)
		}
		tester.Frame()
	}
	for _, skin := range []string{"Blue", "Warm", "Dark"} {
		if err := tester.Click(skin); err != nil {
			t.Fatalf("Click skin %q: %v", skin, err)
		}
		tester.Frame()
	}
	if err := tester.Click("中文"); err != nil {
		t.Fatalf("Click 中文: %v", err)
	}
	tester.Frame()
	if !a.zh {
		t.Fatal("expected a.zh=true after clicking 中文")
	}
}

func TestHeadlessRenderAllPages(t *testing.T) {
	dumpDir := os.Getenv("ASSAY_UI_SNAPSHOT_DIR")
	pages := []string{"quickstart", "trials", "verdicts", "overview", "signals"}
	skins := []struct {
		name  string
		index int
	}{
		{"obsidian", 0},
		{"paper-blue", 1},
	}
	for _, skin := range skins {
		for _, p := range pages {
			name := p
			if skin.index != 0 {
				name = p + "-" + skin.name
			}
			t.Run(name, func(t *testing.T) {
				a := buildFixtureAppForRender(t, p, skin.index)
				tester := ui.NewTester(a.view, 1080, 740)
				tester.Frame()
				img := tester.Image()
				if img == nil || img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
					t.Fatalf("page %s produced empty image", name)
				}
				if dumpDir != "" {
					if err := os.MkdirAll(dumpDir, 0o700); err != nil {
						t.Fatal(err)
					}
					f, err := os.Create(filepath.Join(dumpDir, name+".png"))
					if err != nil {
						t.Fatal(err)
					}
					defer f.Close()
					if err := png.Encode(f, img); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	}
	if dumpDir != "" {
		t.Run("quickstart-en", func(t *testing.T) {
			a := buildFixtureAppForRender(t, "quickstart", 0)
			tester := ui.NewTester(a.view, 1080, 740)
			tester.Frame()
			if err := tester.Click("EN"); err != nil {
				t.Fatalf("Click EN: %v", err)
			}
			tester.Frame()
			f, err := os.Create(filepath.Join(dumpDir, "quickstart-en.png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, tester.Image()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
