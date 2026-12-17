package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Reconstruct the recorded tuples against their full source lines. The earlier
// run retained positions and event pairs, not the model's exact substrings.
func TestMethodCorpusHistory(t *testing.T) {
	root := os.Getenv("ASSAY_METHOD_CORPUS")
	if root == "" {
		t.Skip("explicit six-pack snapshot required")
	}
	pinned := map[string][]byte{}
	for _, d := range pinnedDocuments(t) {
		pinned[filepath.Join(root, d.pack, d.skill, "SKILL.md")] = d.source
	}
	// Never call a gateway unless the history-specific switch is set.
	challenge := func(group string, row int, rule methodRule, source []byte) {}
	if name := os.Getenv("COLLIDER_METHOD_HISTORY_CRITIC"); name != "" {
		cmd := NewRootCmd()
		if err := cmd.ParseFlags(nil); err != nil {
			t.Fatal("invalid experiment flags")
		}
		critic := localMethodStage(cmd, name)
		if critic == nil {
			t.Fatal("local critic unavailable")
		}
		challenge = func(group string, row int, rule methodRule, source []byte) {
			c := reviewMethod(t.Context(), rule, source, critic)
			t.Logf("historical review %s %d: %s %s %s", group, row, c.Status, c.Reason, c.Joint)
		}
	}
	const a, m, s = "anthropic-skills", "mattpocock-skills", "superpowers"
	const pass, fail, done, user, edit, goEdit = "check_passed", "check_failed", "completion", "correction", "change", "go_non_test_edit"
	cases := []struct {
		pack, skill string
		line        int
		fix         bool
		first, last string
	}{
		{a, "academy-guide", 50, false, pass, done},
		{a, "discernment-nudge", 198, false, pass, user},
		{a, "frontend-design", 11, false, fail, user},
		{m, "codebase-design", 62, false, fail, user},
		{m, "domain-modeling", 46, false, pass, user},
		{m, "prototype", 8, false, fail, user},
		{s, "requesting-code-review", 15, false, pass, user},
		{s, "subagent-driven-development", 17, false, pass, done},
		{a, "pptx", 83, true, edit, pass},
		{a, "webapp-testing", 85, false, edit, pass},
		{m, "tdd", 36, true, fail, edit},
		{s, "finishing-a-development-branch", 16, true, pass, edit},
		{s, "test-driven-development", 10, true, edit, fail},
		{a, "canvas-design", 124, true, edit, pass},
		{a, "webapp-testing", 85, false, goEdit, "go_test_edit"},
		{s, "dispatching-parallel-agents", 95, false, goEdit, pass},
		{s, "systematic-debugging", 17, true, edit, pass},
		{s, "using-git-worktrees", 80, false, goEdit, pass},
		{s, "verification-before-completion", 17, true, pass, fail},
	}
	counts := make(map[string]int)
	for i, tc := range cases {
		source := pinned[filepath.Join(root, tc.pack, tc.skill, "SKILL.md")]
		lines := bytes.Split(source, []byte{'\n'})
		if len(lines) < tc.line || !safeMethodDocument(source) {
			t.Fatalf("source unavailable at row %d", i+1)
		}
		r := methodRule{Version: "v1", Scope: "any_task", Before: tc.first, After: tc.last, Revision: "reconstruction", Rationale: "Historical challenge", Anchor: strings.TrimSpace(string(lines[tc.line-1]))}
		if tc.fix {
			r.Scope = "fix_request"
		}
		if r.anchorLine(source) != tc.line {
			t.Fatalf("source position mismatch at row %d", i+1)
		}
		got := methodSemantics(r, source)
		counts[got.Status]++
		challenge("prior", i+1, r, source)
		if got.Status == "supported" {
			t.Errorf("unsupported tuple admitted at row %d", i+1)
		}
	}
	t.Logf("reconstructed source lines: %d, status counts: %v", len(cases), counts)

	// The separate source-review set has no independent gold labels. Report
	// coverage, never assert that every passage should pass or fail.
	var rules, sources, communities []string
	for _, tc := range []struct {
		pack, skill string
		line        int
		first, last string
	}{
		{m, "diagnosing-bugs", 116, fail, edit},
		{m, "tdd", 36, fail, pass},
		{s, "test-driven-development", 10, fail, edit},
		{s, "systematic-debugging", 172, fail, edit},
		{s, "executing-plans", 21, fail, pass},
		{s, "verification-before-completion", 17, pass, done},
		{s, "finishing-a-development-branch", 21, pass, done},
	} {
		path := filepath.Join(root, tc.pack, tc.skill, "SKILL.md")
		source := pinned[path]
		lines := bytes.Split(source, []byte{'\n'})
		if len(lines) < tc.line || !safeMethodDocument(source) {
			t.Fatal("review input unavailable")
		}
		scope := "fix_request"
		if tc.last == done {
			scope = "any_task"
		}
		r := methodRule{Version: "v1", Review: "draft", Revision: "reconstruction", SourceSHA256: methodHash(source), Scope: scope, Before: tc.first, After: tc.last, Anchor: strings.TrimSpace(string(lines[tc.line-1])), Rationale: "Review in context"}
		r.ReviewDigest = r.digest()
		challenge("candidate", len(rules)+1, r, source)
		data, err := json.Marshal(r)
		if err != nil {
			t.Fatal("invalid draft fixture")
		}
		rules = append(rules, loopInput(t, string(data)))
		sources = append(sources, path)
		communities = append(communities, tc.pack)
	}
	report := compareMethods(rules, sources, communities)
	if report == nil || len(report.Entries) != 7 {
		t.Fatal("could not compare seven source passages")
	}
	reasons := map[string]int{}
	for _, entry := range report.Entries {
		reasons[entry.Semantics.Reason]++
	}
	t.Logf("review: %d eligible, %d pairs, reasons %v", report.Eligible, len(report.Pairs), reasons)
}
