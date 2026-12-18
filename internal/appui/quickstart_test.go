package appui

import (
	"errors"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func quickTestApp(t *testing.T) *app {
	t.Helper()
	a := buildFixtureAppForRender(t, "quickstart", 0)
	q := a.qs
	q.backend.ListProjects = func() []QuickstartProject {
		var projects []QuickstartProject
		for _, p := range []string{"/a/demo", "/b/demo", "/c/demo", "/d/demo", "/e/demo"} {
			projects = append(projects, QuickstartProject{Name: "demo", Path: p, Source: "OMP"})
		}
		return projects
	}
	q.backend.GuardStatus = func(p string) QuickstartGuardState {
		return QuickstartGuardState{ProjectPath: p, Hosts: []QuickstartGuardHost{
			{Target: "codex", Label: "Codex", ConfigFile: ".codex/hooks.json", Active: true},
			{Target: "omp", Label: "OMP", ConfigFile: ".omp/guard.mjs"},
		}}
	}
	q.backend.SkillsState = func() QuickstartSkillsState { return QuickstartSkillsState{LatestStamp: "batch"} }
	q.backend.GuardToggle = func(string, string, bool, bool) (QuickstartGuardState, string, error) {
		t.Fatal("unexpected guard write")
		return QuickstartGuardState{}, "", nil
	}
	q.backend.RollbackLatest = func(string, bool) (string, error) { t.Fatal("unexpected rollback"); return "", nil }
	q.refresh()
	return a
}

func TestQuickstartProjectPickerAndHostClicks(t *testing.T) {
	a := quickTestApp(t)
	q := a.qs
	labels := projectLabels(q.projects)
	if labels[0] == labels[4] || strings.Contains(strings.Join(labels, ""), "/") {
		t.Fatalf("ambiguous or unsafe labels %v", labels)
	}
	tester := ui.NewTester(a.view, 900, 650)
	tester.Frame()
	click := func(text string) {
		t.Helper()
		if err := tester.Click(text); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
	}
	click(labels[0])
	click(labels[4])
	if q.currentProjectPath() != "/e/demo" {
		t.Fatalf("wrong project %q", q.currentProjectPath())
	}
	click("关闭守卫")
	if q.pendingGuard == nil || q.pendingGuard.enable {
		t.Fatal("disable intent not captured")
	}
	click("OMP")
	if q.pendingGuard != nil || q.currentHostActive() {
		t.Fatal("stale host after click")
	}
	click("开启守卫")
	if q.pendingGuard == nil || !q.pendingGuard.enable {
		t.Fatal("enable intent not captured")
	}
	click("EN")
	if q.pendingGuard != nil || q.currentHostTarget() != "omp" {
		t.Fatal("language change lost host or retained consent")
	}
	click("Enable guard")
	click("Cancel")
	click("Roll back batch")
	click("Cancel")
	if q.confirmUndo || q.pendingGuard != nil {
		t.Fatal("confirmation not dismissed")
	}
}

func TestQuickstartInvalidatesConsent(t *testing.T) {
	for name, change := range map[string]func(*quickstartState){
		"refresh":  (*quickstartState).refresh,
		"check":    (*quickstartState).runCheckNow,
		"page":     (*quickstartState).cancelUndo,
		"language": func(q *quickstartState) { q.setLang(false) },
		"host":     func(q *quickstartState) { q.selectHost(1) },
		"project":  func(q *quickstartState) { q.selectProject(4) },
	} {
		t.Run(name, func(t *testing.T) {
			for _, guard := range []bool{true, false} {
				q := quickTestApp(t).qs
				if guard {
					q.requestGuard()
				} else {
					q.requestUndo()
				}
				if !q.confirmUndo && q.pendingGuard == nil {
					t.Fatal("not armed")
				}
				change(q)
				if q.confirmUndo || q.pendingGuard != nil {
					t.Fatal("stale consent")
				}
				q.toggleGuard()
				q.confirmRollback(nil)
			}
		})
	}
	q := quickTestApp(t).qs
	q.requestUndo()
	q.skillsState.LatestStamp = "other"
	q.confirmRollback(nil)
	q.requestGuard()
	q.guardState.Hosts[0].Active = false
	q.toggleGuard()
	q.guardState.Hosts = nil
	q.requestGuard()
	q.toggleGuard()
	q.refresh()
	q.projects = nil
	q.requestGuard()
	q.toggleGuard()
}

func TestQuickstartEvidenceLabels(t *testing.T) {
	a := quickTestApp(t)
	q := a.qs
	q.checkResult = QuickstartCheckResult{Status: "ok", Badge: "稳健", Severity: "good"}
	tester := ui.NewTester(a.view, 1080, 740)
	tester.Frame()
	for _, text := range []string{"证据不足", "暂无缓存"} {
		if _, ok := tester.Find(text); !ok {
			t.Errorf("missing %q", text)
		}
	}
	q.checkResult.Full = 2
	q.checkResult.Unknowns = 1
	q.skillsState = QuickstartSkillsState{CachedCount: 2, Warnings: []QuickstartSkillWarning{{Bytes: 19999, Limit: 20000}, {Bytes: 20000, Limit: 20000}}}
	tester.Frame()
	for _, text := range []string{"1 项未知", "1 接近阈值", "1 达到或超出"} {
		if _, ok := tester.Find(text); !ok {
			t.Errorf("missing %q", text)
		}
	}
}

func TestQuickstartStateTransitionsAndTwoStepRollback(t *testing.T) {
	guardOn := map[string]bool{}
	rolledBack := ""
	reloaded := false
	checkCalls := 0

	backend := &QuickstartBackend{
		ListProjects: func() []QuickstartProject {
			return []QuickstartProject{
				{Name: "alpha-app", Source: "OMP", Age: "5 分钟前", Path: "/demo/alpha"},
				{Name: "beta-app", Source: "Claude Code", Age: "1 小时前", Path: "/demo/beta"},
			}
		},
		RunCheck: func(projectPath string, zh bool) QuickstartCheckResult {
			checkCalls++
			if projectPath == "/demo/beta" {
				return QuickstartCheckResult{Status: "ok", ProjectName: "beta-app", Badge: "稳健", Severity: "good"}
			}
			return QuickstartCheckResult{Status: "ok", ProjectName: "alpha-app", Badge: "需关注", Severity: "warn"}
		},
		GuardStatus: func(projectPath string) QuickstartGuardState {
			active := guardOn[projectPath]
			return QuickstartGuardState{
				ProjectName:   projectPath,
				ProjectPath:   projectPath,
				AnyActive:     active,
				DefaultTarget: "codex",
				Hosts: []QuickstartGuardHost{
					{Target: "claude-code", Label: "Claude Code", Active: false, ConfigFile: ".claude/settings.local.json"},
					{Target: "codex", Label: "Codex", Active: active, ConfigFile: ".codex/hooks.json"},
					{Target: "omp", Label: "OMP", Active: false, ConfigFile: ".omp/extensions/assay-d4-hook.mjs"},
				},
			}
		},
		GuardToggle: func(projectPath, target string, enable, zh bool) (QuickstartGuardState, string, error) {
			if target == "omp" {
				return QuickstartGuardState{}, "", errors.New("symlink refused")
			}
			guardOn[projectPath] = enable
			st := QuickstartGuardState{
				ProjectName:   projectPath,
				ProjectPath:   projectPath,
				AnyActive:     enable,
				DefaultTarget: target,
				Hosts: []QuickstartGuardHost{
					{Target: "claude-code", Label: "Claude Code", Active: false, ConfigFile: ".claude/settings.local.json"},
					{Target: "codex", Label: "Codex", Active: enable, ConfigFile: ".codex/hooks.json"},
					{Target: "omp", Label: "OMP", Active: false, ConfigFile: ".omp/extensions/assay-d4-hook.mjs"},
				},
			}
			return st, "ok", nil
		},
		SkillsState: func() QuickstartSkillsState {
			stamp := "20261217T080000Z"
			if rolledBack != "" {
				stamp = ""
			}
			return QuickstartSkillsState{
				CachedCount: 3,
				LatestStamp: stamp,
			}
		},
		RollbackLatest: func(stamp string, zh bool) (string, error) {
			rolledBack = stamp
			return "rolled back " + stamp, nil
		},
	}

	qs := newQuickstartState(backend, true)
	if qs.checkResult.ProjectName != "alpha-app" || qs.checkResult.Badge != "需关注" {
		t.Fatalf("initial check result = %+v", qs.checkResult)
	}
	if qs.currentHostTarget() != "codex" {
		t.Fatalf("expected DefaultTarget codex selected, got %q", qs.currentHostTarget())
	}

	// Toggle guard ON then OFF.
	qs.requestGuard()
	qs.toggleGuard()
	if !qs.currentHostActive() || qs.guardNoticeErr {
		t.Fatalf("expected guard active after toggle on: active=%v err=%v", qs.currentHostActive(), qs.guardNoticeErr)
	}
	qs.requestGuard()
	qs.toggleGuard()
	if qs.currentHostActive() || qs.guardNoticeErr {
		t.Fatalf("expected guard inactive after toggle off")
	}

	// Backend error surfaces without clobbering state.
	qs.selectedHost = 2 // omp
	qs.requestGuard()
	qs.toggleGuard()
	if !qs.guardNoticeErr || qs.guardNotice != "symlink refused" {
		t.Fatalf("expected error notice, got err=%v msg=%q", qs.guardNoticeErr, qs.guardNotice)
	}

	// Switch project refreshes Card 1 and clears stale guard notice.
	qs.selectProject(1)
	if qs.checkResult.ProjectName != "beta-app" || qs.guardNotice != "" {
		t.Fatalf("project switch did not refresh cleanly: proj=%q notice=%q", qs.checkResult.ProjectName, qs.guardNotice)
	}

	// Manual re-check runs backend.
	before := checkCalls
	qs.runCheckNow()
	if checkCalls != before+1 {
		t.Fatalf("expected runCheckNow to call backend")
	}

	// Two-step rollback: cancel leaves stamp intact; confirm executes once.
	qs.requestUndo()
	if !qs.confirmUndo {
		t.Fatal("expected confirmUndo=true after requestUndo")
	}
	qs.cancelUndo()
	if qs.confirmUndo || rolledBack != "" {
		t.Fatalf("cancelUndo must not roll back")
	}
	qs.requestUndo()
	qs.confirmRollback(func() { reloaded = true })
	if rolledBack != "20261217T080000Z" || !reloaded || qs.confirmUndo || qs.undoNoticeErr {
		t.Fatalf("confirmRollback unexpected state: rolledBack=%q reloaded=%v confirm=%v err=%v",
			rolledBack, reloaded, qs.confirmUndo, qs.undoNoticeErr)
	}
	if qs.skillsState.LatestStamp != "" {
		t.Fatalf("expected latest stamp refreshed after rollback, got %q", qs.skillsState.LatestStamp)
	}
}
