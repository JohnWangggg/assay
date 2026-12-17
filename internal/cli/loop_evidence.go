package cli

import (
	"regexp"
	"strings"
)

var (
	bugRequest  = regexp.MustCompile(`(?i)^(?:(?:please |can you |could you )?fix\b.*\b(?:bug|defect|regression|crash|panic|incorrect|wrong|broken|fails?|failure)\b|(?:请|帮我|请帮我)?修(?:复|好).*?(?:bug|错误|缺陷|崩溃|回归|异常|失败|不正确))`)
	multiple    = regexp.MustCompile(`(?i)\b(?:and|also|then|another|two|other|or|don't|not|without)\b|以及|另外|同时|并|两个|不要|和|再次|[;；\n]`)
	claim       = regexp.MustCompile(`(?i)^(?:fixed(?: it| the bug)?|i(?:'ve)? fixed (?:it|the bug)|the bug is fixed|已(?:经)?修(?:复|好)(?:了)?|修好了)[.!。！]*$`)
	recurrence  = regexp.MustCompile(`(?i)^(?:(?:no[,， ]+)?(?:(?:it(?:'s| is)?)?\s*still (?:broken|fails|failing|not fixed)|same (?:bug|issue|error))|(?:还是|仍然|依然|还)(?:没修好|没修复|不对|报错|有问题))[.!。！]*$`)
	correction  = regexp.MustCompile(`(?i)^(?:no[,! ]+|wrong\b|that's (?:wrong|incorrect)|you misunderstood|不对|错了|不是这样|你理解错了|你改错了)`)
	testCommand = regexp.MustCompile(`^go test(?: (?:-v|-count=1|\.|\./[a-zA-Z0-9_/-]+))* -run[ =]['"]?\^?(Test[A-Z0-9_][a-zA-Z0-9_]*)\$?['"]?(?: (?:-v|-count=1|\.|\./[a-zA-Z0-9_/-]+))*$`)
	testStatus  = regexp.MustCompile(`(?m)^--- (FAIL|PASS): (\w+)(?: \([0-9.]+s\))?[ \t]*$`)
	assertion   = regexp.MustCompile(`(?im)^\s*[^\s:]+_test\.go:\d+:\s+.*(?:\bgot\b.*\bwant(?:ed)?\b|\bwant\b.*\bgot\b|\bexpected\b.*\b(?:got|actual)\b|assertion failed)`)
	badRun      = regexp.MustCompile(`(?i)build failed|setup failed|undefined:|syntax error|panic:|fatal error|permission denied|no tests to run|\(cached\)|exit code (?:[^1]|1[0-9])|timed out|--- SKIP:`)
	editOK      = regexp.MustCompile(`(?i)^(?:the file (.+) has been updated successfully\.?|file created successfully at: (.+)|(?:file )?updated successfully\.?|successfully edited (.+))$`)
)

type logScreen struct {
	episodes         *episodeStream
	c                observation
	messages         int
	other, ambiguous bool
	ids              map[string]bool
	pending          *nativeBlock
	useLine          int
	red, edit, green int
	command          string
}

func (s *logScreen) accept(role string, b nativeBlock, line int, project string) {
	s.messages++
	if s.episodes != nil && !s.episodes.accept(s, role, b, line) {
		return
	}
	switch b.Type {
	case "text":
		text := strings.TrimSpace(b.Text)
		if role == "assistant" {
			if s.c.Request != 0 && s.c.firstClaim == 0 && (claim.MatchString(text) || completion.MatchString(text)) {
				s.c.firstClaim = line
			}
			if s.c.Request != 0 && claim.MatchString(text) {
				s.c.Claim = line
			}
			return
		}
		switch {
		case s.c.Request == 0 && s.episodes == nil:
			if bugRequest.MatchString(text) && !multiple.MatchString(text) {
				s.c.Request = line
			} else {
				s.other = true
			}
		case bugRequest.MatchString(text) || multiple.MatchString(text):
			s.other = true
		case recurrence.MatchString(text) || correction.MatchString(text):
			s.c.Corrections = append(s.c.Corrections, line)
			if s.c.Claim > 0 && recurrence.MatchString(text) {
				s.c.Rework = true
			}
			if s.green == 0 {
				s.ambiguous = true
			}
		default:
			s.other = true
		}
	case "tool_use":
		if role != "assistant" || s.pending != nil || strings.TrimSpace(b.ID) == "" || s.ids[b.ID] || (s.c.Request == 0 && s.episodes == nil) {
			s.ambiguous = true
			return
		}
		s.ids[b.ID] = true
		s.pending = &b
		s.useLine = line
	case "tool_result":
		if role != "user" || s.pending == nil || b.Ref != s.pending.ID || line <= s.useLine {
			s.ambiguous = true
			return
		}
		s.result(*s.pending, b, line, project)
		s.pending = nil
	case "thinking", "redacted_thinking":
		if role != "assistant" {
			s.ambiguous = true
		}
	default:
		s.ambiguous = true
	}
}

// Only serial pairs count. Any opaque mutation or unclassified test run
// prevents inferring either order, including implementation-first.
func (s *logScreen) result(use, result nativeBlock, line int, project string) {
	if use.Name == "Read" || use.Name == "Glob" || use.Name == "Grep" {
		return
	}
	parts, ok := nativeBlocks(result.Content)
	if !ok || len(parts) != 1 || parts[0].Type != "text" {
		s.ambiguous = true
		return
	}
	text := strings.TrimSpace(strings.ReplaceAll(parts[0].Text, "\r\n", "\n"))

	switch use.Name {
	case "Edit", "Write":
		p := use.Input.Path
		if !isCrossAbs(p) {
			p = crossJoin(project, p)
		}
		_, ok := crossRelWithin(project, crossClean(p))
		if !ok || result.Error || !editOK.MatchString(text) || !strings.HasSuffix(p, ".go") || use.Name == "Edit" && use.Input.Old == use.Input.New || use.Name == "Write" && use.Input.Content == "" {
			s.ambiguous = true
			return
		}
		// A success message naming another file does not prove this edit.
		if match := editOK.FindStringSubmatch(text); len(match) > 1 {
			for _, target := range match[1:] {
				if target == "" {
					continue
				}
				if !isCrossAbs(target) {
					target = crossJoin(project, target)
				}
				if crossClean(target) != crossClean(p) {
					s.ambiguous = true
					return
				}
			}
		}
		s.recordEdit(p, line)
	case "Bash":
		s.recordTest(use.Input.Command, text, result.Error, line)
	default:
		s.ambiguous = true
	}
}

func (s *logScreen) recordEdit(path string, line int) {
	if strings.HasSuffix(path, "_test.go") {
		if s.red != 0 || s.edit != 0 {
			s.ambiguous = true
		}
		return
	}
	if s.green != 0 {
		s.ambiguous = true
	}
	if s.edit == 0 {
		s.edit = line
		s.c.Evidence = append(s.c.Evidence, s.useLine, line)
	}
}

func (s *logScreen) recordTest(cmd, text string, failed bool, line int) {
	m := testCommand.FindStringSubmatch(cmd)
	status := testStatus.FindAllStringSubmatch(text, -1)
	if m == nil || len(status) != 1 || status[0][2] != m[1] || badRun.MatchString(text) || s.command != "" && cmd != s.command {
		s.ambiguous = true
		return
	}
	if strings.Contains(text, "=== RUN") && (strings.Count(text, "=== RUN") != 1 || !strings.HasPrefix(strings.TrimSpace(strings.SplitN(text, "=== RUN", 2)[1]), m[1]+"\n")) {
		s.ambiguous = true
		return
	}
	s.command = cmd
	switch status[0][1] {
	case "FAIL":
		// Verbose Go output prints the assertion before the FAIL line.
		before, after, _ := strings.Cut(text, status[0][0])
		if strings.Contains(text, "=== RUN") {
			_, after, _ = strings.Cut(before, "=== RUN   "+m[1]+"\n")
			if strings.Count(text, "=== RUN") != 1 {
				s.ambiguous = true
			}
		}
		if !failed || !assertion.MatchString(after) || s.green != 0 {
			s.ambiguous = true
			return
		}
		if s.edit == 0 && s.red == 0 {
			s.red = line
			s.c.Evidence = append(s.c.Evidence, s.useLine, line)
		}
	case "PASS":
		if failed || strings.Contains(text, "FAIL") || strings.Contains(text, "Exit code") || s.edit == 0 {
			s.ambiguous = true
			return
		}
		if s.green == 0 {
			s.green = line
			s.c.Evidence = append(s.c.Evidence, s.useLine, line)
		}
	}
}

func (s *logScreen) finish() observation {
	if s.c.Request == 0 && s.episodes == nil || s.other {
		return observation{Order: "unknown"}
	}
	s.c.Candidate = s.c.Request != 0
	s.c.Order = "unknown"
	if s.ambiguous || s.pending != nil {
		s.c.Evidence = nil
		return s.c
	}
	// A truncated log ending at an edit tells us nothing about a later test.
	if s.edit != 0 && s.red == 0 && s.green != 0 {
		s.c.Order = "edit_first"
	} else if s.red != 0 && s.edit != 0 && s.green != 0 {
		s.c.Order = "fail_first"
	}
	return s.c
}
