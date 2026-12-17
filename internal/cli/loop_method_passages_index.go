package cli

import (
	"regexp"
	"strings"
)

var (
	passageHeading  = regexp.MustCompile(`^#{1,6}(?:\s|$)`)
	passageStep     = regexp.MustCompile(`^(?:[-+*]|[0-9]+[.)、])\s+`)
	passageScope    = regexp.MustCompile(`(?i)\b(?:when|scope|only|requires?|limitations?|restrictions?|constraints?|applies to|for bugs?)\b|限制|适用|当.+时|条件`)
	passageFixIntro = regexp.MustCompile(`(?i)\bfor bug fix(?:es)?\b|\bwhen fixing (?:a |the |any )?(?:bug|defect|regression)s?\b|当修复(?:缺陷|错误|问题|故障|漏洞|\s*bug)时`)
	passageExcept   = regexp.MustCompile(`(?i)\b(?:exceptions?|except|unless|exclusions?|does not apply|not applicable|skip)\b|例外|除非|除外|不适用|跳过`)
)

func passageQualifier(s string) string {
	return classifyPassage(s, passageAction)
}

// The v1 boundary vocabulary determines physical IDs in saved proposals.
// Classify new forms only after splitting so IDs cannot shift silently.
func classifyPassage(s string, actions *regexp.Regexp) string {
	switch {
	case passageExcept.MatchString(s):
		return "exception"
	case semanticConditional.MatchString(s), semanticException.MatchString(s):
		return "condition"
	case semanticFix.MatchString(s) && !passageScope.MatchString(passageFixIntro.ReplaceAllString(s, "")) && (semanticForward.MatchString(s) || semanticBackward.MatchString(s)) && actions.MatchString(semanticFix.ReplaceAllString(s, "")):
		// Bug repair is representable by fix_request. Other qualifiers still constrain it.
		return ""
	case passageScope.MatchString(s), semanticFix.MatchString(s):
		return "condition"
	}
	return ""
}

// Keep offsets in the original file. Never recover a location by searching
// a stripped body, which can repeat YAML, examples or earlier instructions.
func indexPassages(source []byte) []passageUnit {
	return indexPassagesWithOmissions(source, nil)
}

// An optional observer can identify skipped regions without treating their
// contents as instructions, evidence or extra input for a reader.
func indexPassagesWithOmissions(source []byte, omit func(int, string, string)) []passageUnit {
	lines := strings.Split(strings.ReplaceAll(string(source), "\r\n", "\n"), "\n")
	var units []passageUnit
	first, front := true, false
	fence := ""
	start := -1
	kind := ""
	flush := func(end int) {
		if start >= 0 {
			units = append(units, passageUnit{len(units) + 1, start + 1, end, kind, strings.Join(lines[start:end], "\n")})
			start = -1
		}
	}
	for i, line := range lines {
		s := strings.TrimSpace(line)
		if first && s != "" {
			first = false
			front = strings.HasPrefix(s, "---")
			if front {
				continue
			}
		}
		if front {
			if omit != nil {
				omit(i+1, "frontmatter", line)
			}
			if s == "---" {
				front = false
			}
			continue
		}
		if fence != "" {
			if omit != nil {
				omit(i+1, "fence", line)
			}
			if strings.HasPrefix(s, fence) && strings.Trim(s, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
			flush(i)
			if omit != nil {
				omit(i+1, "fence", line)
			}
			fence = s[:len(s)-len(strings.TrimLeft(s, s[:1]))]
			continue
		}
		if s == "" || strings.HasPrefix(s, ">") || strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t") || s == "---" {
			flush(i)
			if omit != nil && s != "" && s != "---" {
				region := "indent"
				if strings.HasPrefix(s, ">") {
					region = "quote"
				}
				omit(i+1, region, line)
			}
			continue
		}
		k := classifyPassage(s, boundaryAction)
		switch {
		case passageHeading.MatchString(s):
			k = "heading"
		case k != "":
		case passageStep.MatchString(s):
			k = "step"
		case start >= 0:
			continue
		default:
			k = "paragraph"
		}
		flush(i)
		start, kind = i, k
		if k == "heading" || k == "condition" || k == "exception" {
			flush(i + 1)
		}
	}
	flush(len(lines))
	for i, u := range units {
		if u.Kind == "condition" && passageQualifier(u.Text) == "" {
			units[i].Kind = "paragraph"
			if passageStep.MatchString(strings.TrimSpace(u.Text)) {
				units[i].Kind = "step"
			}
		}
	}
	return units
}

// Include enclosing headings, siblings' qualifications and both neighbors.
// A dedicated exception section may constrain an earlier section too.
func passageContext(units []passageUnit, id int) (ids, conditions, exceptions []int) {
	var headings [6]int
	for _, u := range units[:id-1] {
		if u.Kind == "heading" {
			s := strings.TrimSpace(u.Text)
			level := len(s) - len(strings.TrimLeft(s, "#"))
			headings[level-1] = u.ID
			clear(headings[level:])
		}
	}
	section := 0
	for _, h := range headings {
		if h > section {
			section = h
		}
	}
	inside := true
	boundarySection := false
	for _, u := range units {
		if u.Kind == "heading" {
			boundarySection = passageExcept.MatchString(u.Text) || passageScope.MatchString(u.Text) && !strings.Contains(strings.ToLower(u.Text), "only")
		}
		if u.ID > id && u.Kind == "heading" {
			inside = false
		}
		if u.ID == id {
			continue
		}
		qual := passageQualifier(u.Text)
		include := boundarySection || u.ID == id-1 || u.ID == id+1 || qual == "exception" || (inside && u.ID > section && qual != "")
		for _, h := range headings {
			include = include || h == u.ID
		}
		if !include {
			continue
		}
		ids = append(ids, u.ID)
		switch qual {
		case "exception":
			exceptions = append(exceptions, u.ID)
		case "condition":
			conditions = append(conditions, u.ID)
		}
	}
	return
}
