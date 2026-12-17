package appui

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/johnwangggg/assay/internal/paths"
)

// uiPreferences is the one file the window owns. The evidence ledgers stay
// read-only to the GUI; this is the window's own appearance and language
// setting, beside them only because every Assay state file lives in
// state/.
type uiPreferences struct {
	Skin string `json:"skin"`
	Lang string `json:"lang,omitempty"` // "" / "auto" | "zh" | "en"
}

const (
	skinObsidianName    = "obsidian"
	skinPaperBlueName   = "paper-blue"
	skinPaperOrangeName = "paper-orange"
)

var skinOrder = []string{skinObsidianName, skinPaperBlueName, skinPaperOrangeName}

func uiPrefsPath(home string) string {
	dir := stateDir(home)
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "ui_prefs.json")
}

func loadUIPrefs(home string) uiPreferences {
	prefs := uiPreferences{Skin: skinObsidianName}
	path := uiPrefsPath(home)
	if path == "" {
		return prefs
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return prefs
	}
	_ = json.Unmarshal(data, &prefs)
	if skinIndexFor(prefs.Skin) < 0 {
		prefs.Skin = skinObsidianName
	}
	if prefs.Lang != "zh" && prefs.Lang != "en" {
		prefs.Lang = ""
	}
	return prefs
}

func saveUIPrefs(home string, prefs uiPreferences) error {
	path := uiPrefsPath(home)
	if path == "" {
		return nil
	}
	data, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return paths.WriteSecretFile(path, append(data, '\n'))
}

func skinIndexFor(name string) int {
	for i, candidate := range skinOrder {
		if candidate == name {
			return i
		}
	}
	return -1
}

// DetectSystemChinese reports whether the host OS locale prefers Chinese.
// It checks POSIX locale variables first, then falls back to macOS AppleLocale
// because .app bundles launched from Finder/Dock do not inherit shell LANG.
func DetectSystemChinese() bool {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return strings.HasPrefix(strings.ToLower(v), "zh")
		}
	}
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("defaults", "read", "-g", "AppleLocale").Output(); err == nil {
			if v := strings.TrimSpace(string(out)); v != "" {
				return strings.HasPrefix(strings.ToLower(v), "zh")
			}
		}
	}
	return false
}

// ResolveChinese determines the initial UI language: explicit CLI flag wins,
// then saved ui_prefs.json language, then host OS locale auto-detection.
func ResolveChinese(flagLang, savedLang string) bool {
	switch strings.ToLower(strings.TrimSpace(flagLang)) {
	case "zh":
		return true
	case "en":
		return false
	}
	switch strings.ToLower(strings.TrimSpace(savedLang)) {
	case "zh":
		return true
	case "en":
		return false
	}
	return DetectSystemChinese()
}
