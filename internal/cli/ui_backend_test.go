package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUIEvidenceDoesNotInventSuccess(t *testing.T) {
	for _, s := range []traceAuditSummary{
		{},
		{ProdEpochs: 1, VerifiedProdEpochs: 1, Unknowns: 1},
		{ProdEpochs: 1},
	} {
		for _, zh := range []bool{true, false} {
			result := checkReportToUI(checkReport{Status: "ok", TraceAudit: &traceAuditReport{Summary: s}}, zh)
			if result.Severity == "good" {
				t.Errorf("misleading success for incomplete evidence: %+v", s)
			}
		}
	}
}

func TestUIGuardRejectsImplicitOrMissingProject(t *testing.T) {
	home := setupHome(t)
	t.Chdir(t.TempDir())
	backend := buildUIBackend(home, "")
	for _, path := range []string{"", ".", filepath.Join(t.TempDir(), "missing")} {
		if _, _, err := backend.GuardToggle(path, "codex", true, false); err == nil {
			t.Error("guard accepted an implicit or missing target")
		}
	}
}

func TestUIGuardRefusesSharedDirectory(t *testing.T) {
	home, proj, shared := setupHome(t), t.TempDir(), t.TempDir()
	if err := os.Symlink(shared, filepath.Join(proj, ".codex")); err != nil {
		t.Skip("symlinks unavailable")
	}
	backend := buildUIBackend(home, proj)
	for _, on := range []bool{true, false} {
		if _, _, err := backend.GuardToggle(proj, "codex", on, true); err == nil {
			t.Fatal("refused operation unexpectedly accepted")
		}
	}
	if entries, err := os.ReadDir(shared); err != nil || len(entries) != 0 {
		t.Fatal("shared directory not preserved")
	}
}

func TestUIRollbackRejectsStaleConfirmation(t *testing.T) {
	home, proj := setupHome(t), t.TempDir()
	backend := buildUIBackend(home, proj)
	apply := func(stamp, name string) string {
		t.Helper()
		path := filepath.Join(home, "canonical", "global", name, "SKILL.md")
		tx := newTransaction(home, false)
		tx.stamp = stamp
		if _, err := tx.stage(txnFile{Path: path, Target: "canonical", Skill: name}, []byte(name)); err != nil {
			t.Fatal(err)
		}
		if err := tx.commit(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	first := apply("20261217T090000Z", "first")
	shown := backend.SkillsState().LatestStamp
	if shown != "20261217T090000Z" {
		t.Fatalf("unexpected displayed stamp %q", shown)
	}
	// An unrelated apply leaves the old file's hash valid, so the normal
	// hand-edit check cannot protect a stale confirmation.
	second := apply("20261217T100000Z", "second")
	written := string(mustRead(t, writtenStatePath(home)))
	for zh, hint := range map[bool]string{true: "刷新", false: "refresh"} {
		msg, err := backend.RollbackLatest(shown, zh)
		if msg != "" || err == nil || !strings.Contains(err.Error(), hint) {
			t.Errorf("expected refresh request, got %q, %v", msg, err)
		}
		for path, want := range map[string]string{first: "first", second: "second", writtenStatePath(home): written} {
			if got, err := os.ReadFile(path); err != nil || string(got) != want {
				t.Errorf("stale rollback changed %s: %v", filepath.Base(path), err)
			}
		}
	}
	if _, err := backend.RollbackLatest(backend.SkillsState().LatestStamp, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(second); !os.IsNotExist(err) || string(mustRead(t, first)) != "first" {
		t.Fatal("fresh confirmation did not remove only the second skill")
	}
}

func TestUIGuardSandboxHosts(t *testing.T) {
	for target, command := range map[string]string{
		"claude-code": "assay hook check --event",
		"codex":       "assay hook check --event",
		"omp":         `const BIN = "assay";`,
	} {
		t.Run(target, func(t *testing.T) {
			home, proj := setupHome(t), t.TempDir()
			backend := buildUIBackend(home, proj)
			path := filepath.Join(proj, guardConfigRelPath(target))
			on, _, err := backend.GuardToggle(proj, target, true, false)
			if err != nil || !on.AnyActive || !strings.Contains(string(mustRead(t, path)), command) {
				t.Fatalf("guard did not install assay: %v", err)
			}
			off, _, err := backend.GuardToggle(proj, target, false, false)
			if err != nil || off.AnyActive {
				t.Fatalf("guard off failed: %v", err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("guard left a new config behind")
			}
		})
	}
}

func TestUIBackendEndToEndCheckGuardAndRollback(t *testing.T) {
	home := setupHome(t)
	proj := filepath.Join(t.TempDir(), "ui-demo-app")
	if err := os.MkdirAll(filepath.Join(proj, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	originalSettings := "{\n  \"permissions\": {\"allow\": [\"Read\"]}\n}\n"
	settingsPath := filepath.Join(proj, ".claude", "settings.local.json")
	if err := os.WriteFile(settingsPath, []byte(originalSettings), 0o600); err != nil {
		t.Fatal(err)
	}

	// Seed an OMP session for proj with 1 unverified prod edit.
	ompRoot := t.TempDir()
	emptyDir := t.TempDir()
	sessDir := filepath.Join(ompRoot, "ui-demo-app")
	if err := os.MkdirAll(sessDir, 0o700); err != nil {
		t.Fatal(err)
	}
	sessLines := strings.Join([]string{
		`{"type":"session","id":"s1","timestamp":"2026-12-17T08:00:00Z","cwd":` + jsonQuote(proj) + `}`,
		`{"type":"message","id":"m1","parentId":"","timestamp":"2026-12-17T08:00:01Z","message":{"role":"user","content":"fix app.go"}}`,
		`{"type":"message","id":"m2","parentId":"m1","timestamp":"2026-12-17T08:00:02Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"t1","name":"edit","arguments":{"path":` + jsonQuote(filepath.Join(proj, "app.go")) + `}}]}}`,
		`{"type":"message","id":"m3","parentId":"m2","timestamp":"2026-12-17T08:00:03Z","message":{"role":"toolResult","toolCallId":"t1","toolName":"edit","content":[{"type":"text","text":"ok"}],"isError":false}}`,
		`{"type":"message","id":"m4","parentId":"m3","timestamp":"2026-12-17T08:00:04Z","message":{"role":"assistant","content":[{"type":"text","text":"done"}]}}`,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(sessDir, "session.jsonl"), []byte(sessLines), 0o600); err != nil {
		t.Fatal(err)
	}

	// Seed an oversized (>20 KiB) cached upstream skill.
	bigDir := filepath.Join(home, "cache", "bases", "demo-up", "oversize-skill")
	if err := os.MkdirAll(bigDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bigDir, "SKILL.md"), []byte("---\nname: oversize-skill\n---\n"+strings.Repeat("x\n", 11000)), 0o600); err != nil {
		t.Fatal(err)
	}

	// Seed a real rollbackable history stamp.
	canonPath := filepath.Join(home, "canonical", "global", "demo-skill", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(canonPath), 0o700); err != nil {
		t.Fatal(err)
	}
	beforeBody := "# Demo\n- old rule\n"
	afterBody := "# Demo\n- old rule\n- new rule\n"
	if err := os.WriteFile(canonPath, []byte(afterBody), 0o600); err != nil {
		t.Fatal(err)
	}
	stamp := "20261217T090000Z"
	backupPath := filepath.Join(home, "history", stamp, "files", "demo-skill.md")
	if err := os.MkdirAll(filepath.Dir(backupPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(backupPath, []byte(beforeBody), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := installManifest{
		Stamp: stamp,
		Files: []txnFile{
			{
				Path:   canonPath,
				Target: "canonical",
				Skill:  "demo-skill",
				Action: "update",
				Backup: backupPath,
				HashTo: hashText(afterBody),
			},
		},
	}
	mbytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "history", stamp, "manifest.json"), mbytes, 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("ASSAY_ALLOW_TEMP_DISCOVERY", "1")
	t.Setenv("ASSAY_OMP_DIR", ompRoot)
	t.Setenv("ASSAY_CLAUDE_DIR", emptyDir)
	t.Setenv("ASSAY_CODEX_DIR", emptyDir)

	backend := buildUIBackend(home, proj)

	// Card 1: ListProjects + RunCheck.
	projects := backend.ListProjects()
	if len(projects) == 0 || projects[0].Name != "ui-demo-app" {
		t.Fatalf("unexpected projects: %+v", projects)
	}
	res := backend.RunCheck(proj, true)
	if res.Status != "ok" || res.Badge != "需关注" || res.ProjectName != "ui-demo-app" {
		t.Fatalf("unexpected check result: %+v", res)
	}
	resEN := backend.RunCheck(proj, false)
	if resEN.Status != "ok" || resEN.Badge != "Needs review" {
		t.Fatalf("unexpected EN check result: %+v", resEN)
	}
	if strings.Contains(res.Headline+res.Detail+res.NextHint, proj) {
		t.Fatalf("check result leaked private path: %+v", res)
	}

	// Card 2: GuardStatus + GuardToggle on/off preserves & restores original settings.
	gs := backend.GuardStatus(proj)
	if gs.AnyActive || gs.ProjectName != "ui-demo-app" {
		t.Fatalf("initial guard state = %+v", gs)
	}
	gsOn, msgOn, err := backend.GuardToggle(proj, "claude-code", true, true)
	if err != nil || !gsOn.AnyActive || !strings.Contains(msgOn, "开启") {
		t.Fatalf("guard toggle on failed: state=%+v msg=%q err=%v", gsOn, msgOn, err)
	}
	installed, err := os.ReadFile(settingsPath)
	if err != nil || !strings.Contains(string(installed), "assay hook check --event") || strings.Contains(string(installed), "collider hook") {
		t.Error("desktop guard must invoke the installed Assay executable")
	}
	if other := backend.RunCheck(filepath.Dir(proj), true); other.Status != "no_sessions" {
		t.Error("a child project's session must not be attributed to the selected parent")
	}
	gsOff, msgOff, err := backend.GuardToggle(proj, "claude-code", false, true)
	if err != nil || gsOff.AnyActive || !strings.Contains(msgOff, "关闭") {
		t.Fatalf("guard toggle off failed: state=%+v msg=%q err=%v", gsOff, msgOff, err)
	}
	restoredSettings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(restoredSettings) != originalSettings {
		t.Fatalf("settings after UI guard off mismatch:\ngot:\n%s\nwant:\n%s", string(restoredSettings), originalSettings)
	}

	// Card 3: SkillsState + RollbackLatest restores canonical skill byte-for-byte.
	sk := backend.SkillsState()
	if sk.CachedCount != 1 || len(sk.Warnings) != 1 || sk.LatestStamp != stamp {
		t.Fatalf("unexpected skills state: %+v", sk)
	}
	rbMsg, err := backend.RollbackLatest(sk.LatestStamp, true)
	if err != nil || !strings.Contains(rbMsg, stamp) {
		t.Fatalf("rollback failed: msg=%q err=%v", rbMsg, err)
	}
	restoredCanon, err := os.ReadFile(canonPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(restoredCanon) != beforeBody {
		t.Fatalf("canonical skill not restored:\ngot:  %q\nwant: %q", string(restoredCanon), beforeBody)
	}
}
