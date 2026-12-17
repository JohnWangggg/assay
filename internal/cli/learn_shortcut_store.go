package cli

import (
	"bytes"
	"crypto/rand"
	strict "encoding/json/v2"
	"os"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/johnwangggg/assay/internal/paths"
)

const shortcutLimit = 64 << 10

var shortcutName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,23}$`)

type learnShortcut struct {
	Name, Source, Digest       string
	Project, Workspace, Thread string
	Guide, GuideDigest         string
}

type shortcutList struct {
	Version  int
	Revision string
	Items    []learnShortcut
	Checksum string
}

func shortcutPath(home string) string {
	return filepath.Join(home, "state", "learn", "shortcuts.json")
}

func shortcutAbsolute(p string) bool {
	return len(p) <= 4096 && isCrossAbs(p) && !isCrossRoot(p) && cleanAlmaPath(p)
}

func (s learnShortcut) valid() bool {
	if !shortcutName.MatchString(s.Name) || !guideSlug(s.Name) || !almaID.MatchString(s.Thread) || !shortcutAbsolute(s.Project) {
		return false
	}
	if w := s.Workspace; w != "" && (!shortcutAbsolute(w) || !almaWithin(w, s.Project)) {
		return false
	}
	if s.Source == "@alma" {
		if s.Digest != "" {
			return false
		}
	} else if !shortcutAbsolute(s.Source) || !learnDigest.MatchString(s.Digest) {
		return false
	}
	return s.Guide == "" && s.GuideDigest == "" || shortcutAbsolute(s.Guide) && learnDigest.MatchString(s.GuideDigest)
}

func validShortcuts(items []learnShortcut) bool {
	if len(items) > 12 {
		return false
	}
	seen := map[string]bool{}
	for _, s := range items {
		if !s.valid() || seen[s.Name] {
			return false
		}
		seen[s.Name] = true
	}
	return true
}

// The checksum detects corruption. Even a consistent file grants no read authority.
func readShortcuts(home string) ([]learnShortcut, string, bool) {
	if !learnStateSafe(home) {
		return nil, "", false
	}
	path := shortcutPath(home)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, "", os.IsNotExist(err)
	}
	// Windows synthesizes 0666 or 0444 from the read-only attribute.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		return nil, "", false
	}
	data := readObservation(path, shortcutLimit)
	var list shortcutList
	if strict.Unmarshal(data, &list, strict.RejectUnknownMembers(true)) != nil || list.Version != 1 || list.Revision == "" || !validShortcuts(list.Items) || list.Checksum != learnHash(list.Items) {
		return nil, "", false
	}
	canonical, err := strict.Marshal(list)
	if err != nil || !bytes.Equal(data, canonical) {
		return nil, "", false
	}
	return list.Items, methodHash(data), true
}

func writeShortcuts(home, expected string, items []learnShortcut) bool {
	if !learnStateSafe(home) || !validShortcuts(items) {
		return false
	}
	list := shortcutList{Version: 1, Revision: rand.Text(), Items: items, Checksum: learnHash(items)}
	data, err := strict.Marshal(list)
	if err != nil || len(data) > shortcutLimit {
		return false
	}
	lock, err := paths.Acquire(home, 0)
	if err != nil {
		return false
	}
	defer lock.Release()
	_, rev, ok := readShortcuts(home)
	return ok && rev == expected && paths.WriteSecretFile(shortcutPath(home), data) == nil
}
