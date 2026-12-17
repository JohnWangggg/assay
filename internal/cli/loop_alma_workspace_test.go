package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoopAlmaWorkspace(t *testing.T) {
	base := filepath.Join(t.TempDir(), "private-work")
	project := filepath.Join(base, "repo")
	args := almaArgs()
	args[7] = project
	write := strings.NewReplacer("tool-Edit", "tool-Write", `"old_string":"a","new_string":"b"`, `"content":"abc"`, `"replacements":1,"changed":true`, `"bytes_written":3`).Replace(almaEdit)
	for _, tool := range []string{almaEdit, write} {
		for _, tc := range []struct {
			workspace, input, receipt string
			changed                   bool
		}{
			{"", "repo/a.go", "repo/a.go", false},
			{base, "repo/a.go", "repo/a.go", true},
			{project, "a.go", "a.go", true},
			{base, "repo/a.go", filepath.Join(project, "a.go"), true},
			{base, filepath.Join(project, "a.go"), "repo/a.go", true},
			{base, "repo/a.go", "repo/b.go", false},
			{base, "repo2/a.go", "repo2/a.go", false},
			{base, "repo", "repo", false},
			{base, "repo/../repo/a.go", "repo/../repo/a.go", false},
			{base, "repo/a.go", "repo/./a.go", false},
			{base, "repo//a.go", "repo//a.go", false},
			{base, "repo/a\x00.go", "repo/a\x00.go", false},
			{base, `repo/..\a.go`, `repo/..\a.go`, false},
		} {
			flags := args
			if tc.workspace != "" {
				flags = append(flags, "--workspace", tc.workspace)
			}
			part := tool
			for _, p := range []string{tc.input, tc.receipt} {
				encoded, _ := json.Marshal(filepath.FromSlash(p))
				part = strings.Replace(part, `"/demo/private.go"`, string(encoded), 1)
			}
			out, code, _ := memCommand(t, strings.Replace(almaPage, "TOOLS", part, 1), flags...)
			if code != 0 || strings.Contains(out, `"status":"changed"`) != tc.changed {
				t.Errorf("%q / %q: code %d, want changed=%t", tc.input, tc.receipt, code, tc.changed)
			}
		}
	}
	sep := string(filepath.Separator)
	for _, bad := range []string{"", "relative", filepath.VolumeName(base) + sep, base + sep, base + sep + ".", base + sep + "re", project + sep + "child", base + "2"} {
		if _, code, left := memCommand(t, "unused", append(args, "--workspace", bad)...); code != 2 || left != 6 {
			t.Errorf("accepted %q or read stdin", bad)
		}
	}
	for _, w := range []string{"", base} {
		if _, code, left := memCommand(t, "unused", "--json", "--source", "mem", "--space", "private", "--workspace", w, "-"); code != 2 || left != 6 {
			t.Error("workspace allowed for mem")
		}
	}
}

func TestLoopAlmaReviewMentions(t *testing.T) {
	for _, tc := range []struct{ from, to, count string }{
		{"", "", "0"}, {`"exitCode":0`, `"exitCode":1`, "0"},
		{"go test ./...", "cd private && go test ./... && make check", "1"},
		{"go test ./...", "make check || true", "1"},
		{"go test ./...", "cargo test; make checker", "0"},
		{`"state":`, `"truncated":true,"state":`, "0"},
		{`"state":`, `"hidden":true,"state":`, "0"},
		{`"stdoutComplete":true`, `"stdoutComplete":false`, "1"},
	} {
		body := strings.Replace(almaPage, "TOOLS", strings.Replace(almaCheck, tc.from, tc.to, 1), 1)
		out, code, _ := almaCommand(t, body, almaArgs()...)
		if code != 0 || !strings.Contains(out, `"unmatched_check_mentions":`+tc.count) || !strings.Contains(out, `"completion_mention_blocks":0`) || tc.count == "1" && !strings.Contains(out, `"matched_tools":0`) {
			t.Error(tc.to, "wrong command diagnostics")
		}
	}
	body := strings.Replace(almaPage, "TOOLS", almaEdit+","+almaCheck, 1)
	body = strings.NewReplacer("Update private parser", "已完成 private parser", `"Done."}]`, `"已完成修改，验证通过。"},{"type":"text","text":"完成了检查"},{"type":"text","text":"已实现功能"},{"type":"text","text":"测试全部通过"},{"type":"text","text":"Implemented it. All tests passed."},{"type":"text","hidden":true,"text":"Task completed yesterday"}]`).Replace(body)
	out, code, _ := almaCommand(t, body, almaArgs()...)
	if code != 0 || !strings.Contains(out, `"completion_mention_blocks":5`) || !strings.Contains(out, `"order":"unclaimed"`) || !strings.Contains(out, `"verified":0`) {
		t.Error(out)
	}
}
