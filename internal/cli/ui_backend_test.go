package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
