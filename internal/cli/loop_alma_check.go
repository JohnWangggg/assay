package cli

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Recognize a small grammar. Never execute a recorded command, expand a
// variable, infer a working directory from a title or accept an arbitrary tail.
var (
	checkDir     = regexp.MustCompile(`^[\pL\pN_./:\\~-]+$`)
	checkFilter  = regexp.MustCompile(`^make check 2>&1 \| (?:tail -[1-9][0-9]{0,2}|grep -E '[^'\r\n]+'(?: \| cut -c1-[1-9][0-9]{1,2})?)$`)
	checkTree    = regexp.MustCompile(`^test "\$\(git write-tree\)" = ([0-9a-f]{40})$`)
	checkBranch  = regexp.MustCompile(`^test "\$\(git branch --show-current\)" = [A-Za-z0-9_./-]+$`)
	checkPrelude = regexp.MustCompile(`^go test (?:-count=1 )?\./internal/cli -run '\^[A-Za-z0-9_()|]+\$?'(?: -count=1)?$`)
)

type checkShape struct {
	compound bool
	filtered bool
	tree     string
}

func parseCheckSteps(steps []string, pipefail bool) (checkShape, bool) {
	s := checkShape{compound: true}
	found := false
	for i, step := range steps {
		switch step {
		case "set -o pipefail":
			pipefail = true
		case "export GOPROXY=off TMPDIR= PYTHONDONTWRITEBYTECODE=1", "export TMPDIR= GOPROXY=off PYTHONDONTWRITEBYTECODE=1", "git diff --check", "git diff --exit-code", "./scripts/check_public_hygiene.sh", "git status -sb", `test -z "$(git remote)"`:
		case "make cross", "TMPDIR= GOPROXY=off make cross":
			if !found {
				return s, false
			}
		case "git write-tree":
			if !found || s.tree == "" || i != len(steps)-1 {
				return s, false
			}
		case "make check", "TMPDIR= GOPROXY=off make check":
			if found {
				return s, false
			}
			found = true
		default:
			switch {
			case !found && (checkBranch.MatchString(step) || checkPrelude.MatchString(step)):
			case !found && s.tree == "" && checkTree.MatchString(step):
				s.tree = checkTree.FindStringSubmatch(step)[1]
			case !found && pipefail && checkFilter.MatchString(step):
				found = true
				s.filtered = true
			default:
				return s, false
			}
		}
	}
	return s, found && (s.tree == "" || steps[len(steps)-1] == "git write-tree")
}

func scopedCheck(cmd, cwd string, o observeOptions) (checkShape, bool) {
	var shape checkShape
	if len(cmd) > 4096 || strings.ContainsAny(cmd, "\n\r\t") || cwd != "" && cwd != o.project && cwd != o.workspace {
		return shape, false
	}
	if cmd == "make check" {
		return shape, cwd == o.project
	}
	sep := " && "
	if strings.HasPrefix(cmd, "set -eo pipefail; ") {
		sep = "; "
		cmd = strings.TrimPrefix(cmd, "set -eo pipefail; ")
	}
	steps := strings.Split(cmd, sep)
	if len(steps) < 2 || !strings.HasPrefix(steps[0], "cd ") {
		return shape, false
	}
	path := strings.TrimPrefix(steps[0], "cd ")
	if strings.HasPrefix(path, "~") || !checkDir.MatchString(path) || !cleanAlmaPath(path) {
		return shape, false
	}
	if !isCrossAbs(path) {
		if !filepath.IsLocal(path) || o.workspace == "" || cwd != "" && cwd != o.workspace {
			return shape, false
		}
		path = crossJoin(o.workspace, path)
	}
	if path != o.project {
		return shape, false
	}
	return parseCheckSteps(steps[1:], sep == "; ")
}
