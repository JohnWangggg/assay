package cli

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/paths"
)

func TestGuardProtectsEdits(t *testing.T) {
	for _, target := range []string{"omp", "codex", "claude-code"} {
		for _, legacy := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/legacy=%t", target, legacy), func(t *testing.T) {
				home, proj := t.TempDir(), t.TempDir()
				dest := filepath.Join(proj, guardConfigRelPath(target))
				backup := guardBackupPath(home, proj, target)
				read := func(path string) []byte {
					raw, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					return raw
				}
				write := func(path string, data []byte) {
					if err := paths.WriteFile(path, data, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				original := []byte(`{"keep":true}`)
				write(dest, original)
				if _, err := enableGuardCore(home, proj, target, "assay", 2); err != nil {
					t.Fatal(err)
				}
				if legacy {
					write(backup, []byte(fmt.Sprintf(`{"target":%q,"dest_path":%q,"existed":true,"original":%q}`, target, dest, original)))
				} else if _, err := enableGuardCore(home, proj, target, "custom", 4); err != nil {
					t.Fatal(err)
				}
				enabled, saved := read(dest), read(backup)
				if !legacy && !bytes.Contains(saved, []byte(fmt.Sprintf("%x", sha256.Sum256(enabled)))) {
					t.Error("backup missing digest of last write")
				}
				edited := append(bytes.Clone(enabled), '\n')
				write(dest, edited)
				_, onErr := enableGuardCore(home, proj, target, "assay", 2)
				_, offErr := disableGuardCore(home, proj, target)
				for _, err := range []error{onErr, offErr} {
					if err == nil || !strings.Contains(err.Error(), "manually") {
						t.Errorf("expected manual comparison advice, got %v", err)
					}
				}
				if !bytes.Equal(read(dest), edited) || !bytes.Equal(read(backup), saved) {
					t.Fatal("edited config or backup changed")
				}
				write(dest, enabled)
				if _, err := disableGuardCore(home, proj, target); err != nil || !bytes.Equal(read(dest), original) {
					t.Fatalf("clean restore failed: %v", err)
				}
			})
		}
	}
}

func TestGuardRejectsUnreadableOrInvalidState(t *testing.T) {
	for _, kind := range []string{"original", "backup", "invalid", "incomplete"} {
		t.Run(kind, func(t *testing.T) {
			home, proj := t.TempDir(), t.TempDir()
			dest := filepath.Join(proj, guardConfigRelPath("omp"))
			backup := guardBackupPath(home, proj, "omp")
			if kind == "original" {
				if err := os.MkdirAll(dest, 0o700); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := paths.WriteFile(dest, []byte("runAssayHook"), 0o600); err != nil {
					t.Fatal(err)
				}
				if kind == "backup" {
					if err := os.MkdirAll(backup, 0o700); err != nil {
						t.Fatal(err)
					}
				} else if err := paths.WriteFile(backup, []byte(map[string]string{"invalid": "{", "incomplete": "{}"}[kind]), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := enableGuardCore(home, proj, "omp", "assay", 2); err == nil {
				t.Error("on accepted invalid state")
			}
			if _, err := disableGuardCore(home, proj, "omp"); err == nil {
				t.Error("off accepted invalid state")
			}
			if kind == "original" {
				if _, err := os.Stat(backup); !os.IsNotExist(err) {
					t.Error("unexpected backup")
				}
			} else if raw, err := os.ReadFile(dest); err != nil || string(raw) != "runAssayHook" {
				t.Error("changed config despite invalid backup")
			}
		})
	}
}
