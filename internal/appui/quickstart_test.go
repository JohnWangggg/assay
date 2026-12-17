package appui

import (
	"errors"
	"testing"
)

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
	qs.toggleGuard()
	if !qs.currentHostActive() || qs.guardNoticeErr {
		t.Fatalf("expected guard active after toggle on: active=%v err=%v", qs.currentHostActive(), qs.guardNoticeErr)
	}
	qs.toggleGuard()
	if qs.currentHostActive() || qs.guardNoticeErr {
		t.Fatalf("expected guard inactive after toggle off")
	}

	// Backend error surfaces without clobbering state.
	qs.selectedHost = 2 // omp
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
