package cli

import (
	"path"
	"path/filepath"
	"strings"
)

// isPOSIXAbs reports whether p is a forward-slash absolute path (such as
// Unix/macOS paths stored in captured transcripts or cross-platform fixtures).
func isPOSIXAbs(p string) bool {
	return strings.HasPrefix(p, "/") && !strings.ContainsRune(p, '\\')
}

// isCrossAbs reports whether p is an absolute path on either the current OS
// or POSIX forward-slash syntax.
func isCrossAbs(p string) bool {
	return isPOSIXAbs(p) || filepath.IsAbs(p)
}

// isCrossCleanAbs reports whether p is already cleaned and absolute.
func isCrossCleanAbs(p string) bool {
	if isPOSIXAbs(p) {
		return path.Clean(p) == p
	}
	return filepath.IsAbs(p) && filepath.Clean(p) == p
}

// isCrossRoot reports whether p is a filesystem root ("/" or "C:\").
func isCrossRoot(p string) bool {
	if isPOSIXAbs(p) {
		return path.Clean(p) == "/"
	}
	return filepath.Dir(p) == p
}

func crossBase(p string) string {
	if isPOSIXAbs(p) {
		return path.Base(p)
	}
	return filepath.Base(p)
}

func crossDir(p string) string {
	if isPOSIXAbs(p) {
		return path.Dir(p)
	}
	return filepath.Dir(p)
}

func crossClean(p string) string {
	if isPOSIXAbs(p) {
		return path.Clean(p)
	}
	return filepath.Clean(p)
}

func crossJoin(base, rel string) string {
	if isPOSIXAbs(base) && !strings.ContainsRune(rel, '\\') {
		return path.Join(base, rel)
	}
	return filepath.Join(base, rel)
}

// crossRelWithin returns (rel, true) when target is equal to or strictly inside
// base, handling both POSIX forward-slash paths and native Windows paths.
func crossRelWithin(base, target string) (string, bool) {
	if isPOSIXAbs(base) && isPOSIXAbs(target) {
		cb, ct := path.Clean(base), path.Clean(target)
		if cb != base || ct != target {
			return "", false
		}
		if ct == cb {
			return ".", true
		}
		prefix := cb
		if prefix != "/" {
			prefix += "/"
		}
		if !strings.HasPrefix(ct, prefix) {
			return "", false
		}
		rel := strings.TrimPrefix(ct, prefix)
		if rel == "" || strings.HasPrefix(rel, "/") || rel == ".." || strings.HasPrefix(rel, "../") {
			return "", false
		}
		return rel, true
	}
	if isPOSIXAbs(base) != isPOSIXAbs(target) {
		return "", false
	}
	rel, err := filepath.Rel(base, target)
	if err != nil || !filepath.IsLocal(rel) || filepath.Join(base, rel) != target {
		return "", false
	}
	return rel, true
}
