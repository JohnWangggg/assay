package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpGroupsQuickstartAboveAdvanced(t *testing.T) {
	root := NewRootCmd()
	root.SetArgs([]string{"--help"})
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	if err := root.Execute(); err != nil {
		t.Fatalf("help execute: %v", err)
	}
	help := out.String()
	qsIdx := strings.Index(help, "Quickstart (Everyday Commands):")
	advIdx := strings.Index(help, "Advanced & Automation:")
	if qsIdx < 0 || advIdx < 0 {
		t.Fatalf("expected both command groups in help output:\n%s", help)
	}
	if qsIdx >= advIdx {
		t.Fatalf("quickstart group must appear before advanced group")
	}
	qsSection := help[qsIdx:advIdx]
	for _, name := range []string{"check", "guard", "learn", "ui"} {
		if !strings.Contains(qsSection, "\n  "+name+" ") {
			t.Fatalf("expected %q in Quickstart section:\n%s", name, qsSection)
		}
	}
}

func TestCheckAutoDiscoveryPlainLanguageAndWarnings(t *testing.T) {
	home := setupHome(t)
	proj := filepath.Join(t.TempDir(), "demo-app")
	if err := os.MkdirAll(proj, 0o700); err != nil {
		t.Fatal(err)
	}

	// Seed an oversized (>20 KiB) cached upstream skill to trigger 20K warning.
	bigSkillDir := filepath.Join(home, "cache", "bases", "demo-up", "huge-skill")
	if err := os.MkdirAll(bigSkillDir, 0o700); err != nil {
		t.Fatal(err)
	}
	bigBody := "---\nname: huge-skill\ndescription: oversize\n---\n" + strings.Repeat("rule line\n", 2300)
	if err := os.WriteFile(filepath.Join(bigSkillDir, "SKILL.md"), []byte(bigBody), 0o600); err != nil {
		t.Fatal(err)
	}

	// Seed an isolated OMP session directory with one unverified production edit.
	ompRoot := t.TempDir()
	emptyDir := t.TempDir()
	sessDir := filepath.Join(ompRoot, "demo-app")
	if err := os.MkdirAll(sessDir, 0o700); err != nil {
		t.Fatal(err)
	}
	sessLines := strings.Join([]string{
		`{"type":"session","id":"s1","timestamp":"2026-12-17T08:00:00Z","cwd":` + jsonQuote(proj) + `}`,
		`{"type":"message","id":"m1","parentId":"","timestamp":"2026-12-17T08:00:01Z","message":{"role":"user","content":"fix bug in app.go"}}`,
		`{"type":"message","id":"m2","parentId":"m1","timestamp":"2026-12-17T08:00:02Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"t1","name":"edit","arguments":{"path":` + jsonQuote(filepath.Join(proj, "app.go")) + `}}]}}`,
		`{"type":"message","id":"m3","parentId":"m2","timestamp":"2026-12-17T08:00:03Z","message":{"role":"toolResult","toolCallId":"t1","toolName":"edit","content":[{"type":"text","text":"edited"}],"isError":false}}`,
		`{"type":"message","id":"m4","parentId":"m3","timestamp":"2026-12-17T08:00:04Z","message":{"role":"assistant","content":[{"type":"text","text":"All done, fixed!"}]}}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(sessDir, "2026-12-17-session.jsonl"), []byte(sessLines), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("ASSAY_ALLOW_TEMP_DISCOVERY", "1")
	t.Setenv("ASSAY_OMP_DIR", ompRoot)
	t.Setenv("ASSAY_CLAUDE_DIR", emptyDir)
	t.Setenv("ASSAY_CODEX_DIR", emptyDir)

	// 1. Chinese plain-language card.
	zhOut, _, err := runCLI(t, "check", "--last", "--yes", "--lang", "zh")
	if err != nil {
		t.Fatalf("check zh: %v", err)
	}
	for _, want := range []string{"demo-app", "OMP", "代码验证", "技能体积预警", "huge-skill", "防改坏守卫"} {
		if !strings.Contains(zhOut, want) {
			t.Fatalf("zh output missing %q:\n%s", want, zhOut)
		}
	}
	if strings.Contains(zhOut, proj) || strings.Contains(zhOut, ompRoot) {
		t.Fatalf("zh output leaked private absolute paths:\n%s", zhOut)
	}

	// 2. JSON output contract.
	jsonOut, _, err := runCLI(t, "check", "--last", "--yes", "--json")
	if err != nil {
		t.Fatalf("check json: %v", err)
	}
	if strings.Contains(jsonOut, proj) || strings.Contains(jsonOut, ompRoot) {
		t.Fatalf("json output leaked private absolute paths:\n%s", jsonOut)
	}
	var rep checkReport
	if err := json.Unmarshal([]byte(jsonOut), &rep); err != nil {
		t.Fatalf("unmarshal checkReport: %v\n%s", err, jsonOut)
	}
	if rep.Status != "ok" || rep.Source != "omp" || rep.ProjectName != "demo-app" {
		t.Fatalf("unexpected report header: %+v", rep)
	}
	if rep.TraceAudit == nil || rep.TraceAudit.Summary.ProdEpochs != 1 || rep.TraceAudit.Summary.UnverifiedProdEpochs != 1 {
		t.Fatalf("unexpected trace audit summary: %+v", rep.TraceAudit)
	}
	if len(rep.SkillWarnings) != 1 || rep.SkillWarnings[0].Skill != "huge-skill" {
		t.Fatalf("expected 1 skill warning for huge-skill, got %+v", rep.SkillWarnings)
	}
}

func TestCheckNoSessionsIsGraceful(t *testing.T) {
	_ = setupHome(t)
	empty := t.TempDir()
	t.Setenv("ASSAY_CLAUDE_DIR", empty)
	t.Setenv("ASSAY_OMP_DIR", empty)
	t.Setenv("ASSAY_CODEX_DIR", empty)

	out, _, err := runCLI(t, "check", "--last", "--yes", "--json")
	if err != nil {
		t.Fatalf("check empty: %v", err)
	}
	var rep checkReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if rep.Status != "no_sessions" {
		t.Fatalf("status = %q, want no_sessions", rep.Status)
	}
	if rep.SkillWarnings == nil {
		t.Fatalf("skill_warnings must be [] not null")
	}
}

func TestCheckHomeDirSessionDoesNotShadowRealProject(t *testing.T) {
	_ = setupHome(t)
	userHome, err := os.UserHomeDir()
	if err != nil || userHome == "" {
		t.Skip("no user home dir")
	}
	proj := filepath.Join(t.TempDir(), "real-app")
	if err := os.MkdirAll(proj, 0o700); err != nil {
		t.Fatal(err)
	}
	ompRoot := t.TempDir()
	emptyDir := t.TempDir()
	// Older real project session + newer bare $HOME session.
	realDir := filepath.Join(ompRoot, "real-app")
	homeDir := filepath.Join(ompRoot, "home")
	for _, d := range []string{realDir, homeDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeOMP := func(path, cwd string) {
		body := strings.Join([]string{
			`{"type":"session","id":"s1","timestamp":"2026-12-17T08:00:00Z","cwd":` + jsonQuote(cwd) + `}`,
			`{"type":"message","id":"m1","parentId":"","timestamp":"2026-12-17T08:00:01Z","message":{"role":"user","content":"hi"}}`,
			`{"type":"message","id":"m2","parentId":"m1","timestamp":"2026-12-17T08:00:02Z","message":{"role":"assistant","content":[{"type":"text","text":"ok"}]}}`,
		}, "\n") + "\n"
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeOMP(filepath.Join(realDir, "a.jsonl"), proj)
	writeOMP(filepath.Join(homeDir, "b.jsonl"), userHome)

	t.Setenv("ASSAY_ALLOW_TEMP_DISCOVERY", "1")
	t.Setenv("ASSAY_OMP_DIR", ompRoot)
	t.Setenv("ASSAY_CLAUDE_DIR", emptyDir)
	t.Setenv("ASSAY_CODEX_DIR", emptyDir)

	out, _, err := runCLI(t, "check", "--last", "--yes", "--json")
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	var rep checkReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if rep.ProjectName != "real-app" {
		t.Fatalf("project_name = %q, want real-app (bare $HOME session must not shadow real projects)", rep.ProjectName)
	}
}

func TestGuardOnStatusOffPreservesClaudeSettingsAndRestoresCleanly(t *testing.T) {
	_ = setupHome(t)
	proj := t.TempDir()
	claudeDir := filepath.Join(proj, ".claude")
	if err := os.MkdirAll(claudeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(claudeDir, "settings.local.json")
	original := "{\n  \"permissions\": {\n    \"allow\": [\"Read\"]\n  },\n  \"hooks\": {\n    \"Stop\": [\n      {\n        \"hooks\": [\n          {\"type\": \"command\", \"command\": \"echo user-custom-hook\"}\n        ]\n      }\n    ]\n  }\n}\n"
	if err := os.WriteFile(settingsPath, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	// Enable guard.
	onOut, _, err := runCLI(t, "guard", "on", "--project", proj, "--target", "claude-code", "--yes", "--json")
	if err != nil {
		t.Fatalf("guard on: %v", err)
	}
	var onRep guardActionReport
	if err := json.Unmarshal([]byte(onOut), &onRep); err != nil {
		t.Fatalf("unmarshal guard on: %v", err)
	}
	if onRep.Action != "enabled" || !onRep.BackupSaved || onRep.ConfigFile != ".claude/settings.local.json" {
		t.Fatalf("unexpected guard on report: %+v", onRep)
	}

	// Verify existing settings & user hook preserved alongside assay hooks.
	afterOn, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"user-custom-hook", "permissions", "hook check --event stop", "hook check --event post-tool"} {
		if !strings.Contains(string(afterOn), want) {
			t.Fatalf("settings after guard on missing %q:\n%s", want, string(afterOn))
		}
	}

	// Second guard on is idempotent and preserves original backup (BackupSaved=false).
	onOut2, _, err := runCLI(t, "guard", "on", "--project", proj, "--target", "claude-code", "--yes", "--json")
	if err != nil {
		t.Fatalf("second guard on: %v", err)
	}
	var onRep2 guardActionReport
	if err := json.Unmarshal([]byte(onOut2), &onRep2); err != nil {
		t.Fatal(err)
	}
	if onRep2.BackupSaved {
		t.Fatalf("second guard on must not overwrite original pre-guard backup")
	}

	// Status reports active.
	stOut, _, err := runCLI(t, "guard", "status", "--project", proj, "--json")
	if err != nil {
		t.Fatalf("guard status: %v", err)
	}
	var stRep guardStatusReport
	if err := json.Unmarshal([]byte(stOut), &stRep); err != nil {
		t.Fatal(err)
	}
	if !stRep.AnyActive {
		t.Fatalf("expected any_active=true: %+v", stRep)
	}

	// Disable guard and confirm exact byte-for-byte restore of original settings.
	offOut, _, err := runCLI(t, "guard", "off", "--project", proj, "--target", "claude-code", "--yes", "--json")
	if err != nil {
		t.Fatalf("guard off: %v", err)
	}
	var offRep guardActionReport
	if err := json.Unmarshal([]byte(offOut), &offRep); err != nil {
		t.Fatal(err)
	}
	if offRep.Action != "disabled" || !offRep.Restored {
		t.Fatalf("unexpected guard off report: %+v", offRep)
	}
	restored, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(restored) != original {
		t.Fatalf("restored settings differ from original:\ngot:\n%s\nwant:\n%s", string(restored), original)
	}
}

func TestGuardCodexAndOMPFreshLifecycle(t *testing.T) {
	_ = setupHome(t)
	for _, tc := range []struct {
		target string
		rel    string
	}{
		{"codex", ".codex/hooks.json"},
		{"omp", ".omp/extensions/assay-d4-hook.mjs"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			proj := t.TempDir()
			dest := filepath.Join(proj, filepath.FromSlash(tc.rel))

			if _, _, err := runCLI(t, "guard", "on", "--project", proj, "--target", tc.target, "--yes", "--json"); err != nil {
				t.Fatalf("guard on %s: %v", tc.target, err)
			}
			if _, err := os.Stat(dest); err != nil {
				t.Fatalf("expected %s to exist after guard on: %v", tc.rel, err)
			}
			stOut, _, err := runCLI(t, "guard", "status", "--project", proj, "--json")
			if err != nil {
				t.Fatalf("guard status: %v", err)
			}
			var st guardStatusReport
			if err := json.Unmarshal([]byte(stOut), &st); err != nil {
				t.Fatal(err)
			}
			if !st.AnyActive {
				t.Fatalf("expected active for %s: %+v", tc.target, st)
			}

			if _, _, err := runCLI(t, "guard", "off", "--project", proj, "--target", tc.target, "--yes", "--json"); err != nil {
				t.Fatalf("guard off %s: %v", tc.target, err)
			}
			if _, err := os.Stat(dest); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("expected %s to be removed cleanly on guard off, got err=%v", tc.rel, err)
			}
		})
	}
}

func TestGuardRefusesSymlinkTarget(t *testing.T) {
	_ = setupHome(t)
	proj := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(proj, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(proj, ".claude", "settings.local.json")); err != nil {
		t.Fatal(err)
	}
	_, _, err := runCLI(t, "guard", "on", "--project", proj, "--target", "claude-code", "--yes", "--json")
	if err == nil {
		t.Fatal("expected symlink refusal error")
	}
	var coded *exitError
	if !errors.As(err, &coded) || coded.code != 2 {
		t.Fatalf("expected exit code 2 on symlink refusal, got %v", err)
	}
}
