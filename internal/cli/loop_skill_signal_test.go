package cli

import (
	"encoding/json/jsontext"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestSkillSignal(t *testing.T) {
	base := t.TempDir()
	const (
		skill  = `{"skill":"demo"}`
		result = `"# Skill: demo\nbody"`
		file   = "/work/demo/SKILL.md"
		read   = `{"file_path":"demo/SKILL.md"}`
		text   = `{"content":"body"}`
	)
	for _, tc := range []struct {
		label, kind, input, output, target, want string
	}{
		{"exact", "tool-Skill", skill, result, "", "invoked"},
		{"crlf", "tool-Skill", skill, `"# Skill: demo\r\n\r\nbody"`, "", "invoked"},
		{"suffix", "tool-Skill", `{"skill":"demo-2"}`, result, "", ""},
		{"case", "tool-Skill", `{"skill":"Demo"}`, result, "", ""},
		{"nested", "tool-Skill", `{"input":{"skill":"demo"}}`, result, "", ""},
		{"wrapper", "tool-Task", skill, result, "", ""},
		{"mention", "text", skill, result, "", ""},
		{"missing", "tool-Skill", skill, "", "", "attempt"},
		{"object", "tool-Skill", skill, `{"content":"# Skill: demo\nbody"}`, "", "attempt"},
		{"later header", "tool-Skill", skill, `"intro\n# Skill: demo\nbody"`, "", "attempt"},
		{"header suffix", "tool-Skill", skill, `"# Skill: demo-2\nbody"`, "", "attempt"},
		{"blank body", "tool-Skill", skill, `"# Skill: demo\n \t"`, "", "attempt"},
		{"cut body", "tool-Skill", skill, `"# Skill: demo\nbody\n[output truncated]"`, "", "attempt"},
		{"cut input", "tool-Skill", `{"skill":"demo","sourceTextTruncated":true}`, result, "", "attempt"},
		{"relative", "tool-Read", read, text, file, "read"},
		{"absolute", "tool-Read", `{"file_path":"/work/demo/SKILL.md"}`, `{"type":"text","content":"body"}`, file, "read"},
		{"no target", "tool-Read", read, text, "", ""},
		{"relative target", "tool-Read", read, text, "demo/SKILL.md", ""},
		{"similar", "tool-Read", `{"file_path":"demo/SKILL.md.old"}`, text, file, ""},
		{"traversal", "tool-Read", `{"file_path":"../work/demo/SKILL.md"}`, text, file, ""},
		{"nested path", "tool-Read", `{"input":{"file_path":"demo/SKILL.md"}}`, text, file, ""},
		{"empty", "tool-Read", read, `{"content":" \n"}`, file, "read_attempt"},
		{"image", "tool-Read", read, `{"type":"image","content":"data"}`, file, "read_attempt"},
		{"image flag", "tool-Read", read, `{"isImage":true,"content":"data"}`, file, "read_attempt"},
		{"image mime", "tool-Read", read, `{"mimeType":"image/png","content":"data"}`, file, "read_attempt"},
		{"error text", "tool-Read", read, `{"content":"body","errorText":"failed"}`, file, "read_attempt"},
		{"error", "tool-Read", read, `{"content":"body","error":"failed"}`, file, "read_attempt"},
		{"error flag", "tool-Read", read, `{"content":"body","isError":true}`, file, "read_attempt"},
		{"cut output", "tool-Read", read, `{"content":"body","outputTruncated":true}`, file, "read_attempt"},
		{"missing read", "tool-Read", read, "", file, "read_attempt"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			if tc.target == file {
				tc.target = filepath.Join(base, "demo", "SKILL.md")
			}
			input := strings.ReplaceAll(tc.input, strconv.Quote(file), strconv.Quote(filepath.Join(base, "demo", "SKILL.md")))
			input = strings.ReplaceAll(input, strconv.Quote("demo/SKILL.md"), strconv.Quote(filepath.FromSlash("demo/SKILL.md")))
			p := almaPart{Type: tc.kind, State: "output-available", Input: jsontext.Value(input), Output: jsontext.Value(tc.output)}
			if got := skillSignal(p, "demo", tc.target, base); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSkillSignalVisibilityAndState(t *testing.T) {
	base := t.TempDir()
	for _, tc := range []struct {
		kind, input, output, attempt string
	}{
		{"tool-Skill", `{"skill":"demo"}`, `"# Skill: demo\nbody"`, "attempt"},
		{"tool-Read", `{"file_path":"SKILL.md"}`, `{"content":"body"}`, "read_attempt"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			p := almaPart{Type: tc.kind, State: "output-available", Input: jsontext.Value(tc.input), Output: jsontext.Value(tc.output)}
			check := func(want string) {
				t.Helper()
				if got := skillSignal(p, "demo", filepath.Join(base, "SKILL.md"), base); got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
			}
			p.Hidden = true
			check("")
			p.Hidden = false
			p.Visible = new(bool)
			check("")
			p.Visible = nil
			p.Truncated = true
			check(tc.attempt)
			p.Truncated = false
			p.State = "output-error"
			check(tc.attempt)
		})
	}
}
