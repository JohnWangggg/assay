package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pilotTool = `{"type":"tool-Skill","toolCallId":"private-trigger","state":"output-available","executionStartedAt":1796983196100,"executionDurationMs":50,"input":{"skill":"private-demo"},"output":"# Skill: private-demo\n\nprivate body"}`
const pilotRead = `{"type":"tool-Read","toolCallId":"private-read","state":"output-available","executionStartedAt":1796983196200,"executionDurationMs":50,"input":{"file_path":"/demo/private-demo/SKILL.md"},"output":{"content":"private body"}}`

func TestSkillReviewEntry(t *testing.T) {
	body := strings.Replace(almaPage, "TOOLS", pilotTool+","+almaEdit+","+almaCheck, 1)
	args := append(almaArgs(), "--review-skill", "private-demo")
	out, code, _ := almaCommand(t, body, args...)
	if code != 0 {
		t.Fatalf("skill review refused, exit %d", code)
	}
	for _, want := range []string{`"skill_review":`, `"invoked":1`, `"followed_by_action":1`, `"message":2,"part":2`, `"causality":"unknown"`} {
		if !strings.Contains(out, want) {
			t.Error("missing", want)
		}
	}
	if strings.Contains(out, "private-") || strings.Contains(out, "private body") {
		t.Error("leaked material")
	}
}

func skillReplay(t *testing.T, body string, extra ...string) skillReview {
	t.Helper()
	project := t.TempDir()
	args := almaArgs()
	args[7] = project
	args = append(args, "--review-skill", "private-demo", "--skill-file", filepath.Join(project, "private-demo", "SKILL.md"))
	// Replace the complete path before the shared fixture helper translates /demo.
	name, err := json.Marshal(filepath.Join(project, "private-demo", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	body = strings.ReplaceAll(body, "/demo/private-demo/SKILL.md", string(name[1:len(name)-1]))
	out, code, _ := memCommand(t, almaInput(t, body, project), append(args, extra...)...)
	var x struct {
		Review *skillReview `json:"skill_review"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &x) != nil || x.Review == nil || x.Review.Causality != "unknown" || strings.Contains(out, project) {
		t.Fatal("invalid result", code)
	}
	return *x.Review
}

func TestSkillReviewControls(t *testing.T) {
	for _, tc := range []struct {
		name, tools                               string
		invoked, unconfirmed, read, after, before int
	}{
		{"mention", `{"type":"text","text":"private-demo"},` + almaCheck, 0, 0, 0, 0, 0},
		{"read", pilotRead + "," + almaCheck, 0, 0, 1, 0, 0},
		{"both", pilotTool + "," + pilotRead + "," + almaCheck, 1, 0, 1, 1, 0},
		{"hidden", strings.Replace(pilotTool, `"state":`, `"hidden":true,"state":`, 1) + "," + almaEdit, 0, 0, 0, 0, 0},
		{"error", strings.Replace(pilotTool, "output-available", "output-error", 1) + "," + almaCheck, 0, 1, 0, 0, 0},
		{"contradiction", strings.Replace(pilotTool, `"state":`, `"errorText":"failed","state":`, 1) + "," + almaCheck, 0, 1, 0, 0, 0},
		{"part cut", strings.Replace(pilotTool, `"state":`, `"truncated":true,"state":`, 1) + "," + almaCheck, 0, 1, 0, 0, 0},
		{"image", strings.Replace(pilotRead, `"content":`, `"is_image":true,"content":`, 1), 0, 0, 0, 0, 0},
		{"overlap", strings.Replace(pilotTool, "3196100", "3196999", 1) + "," + almaEdit, 1, 0, 0, 0, 0},
		{"earlier action", almaEdit + "," + strings.Replace(pilotTool, "3196100", "3197800", 1) + "," + almaCheck, 1, 0, 0, 0, 1},
		{"duplicate", pilotTool + "," + strings.NewReplacer("private-trigger", "other", "3196100", "3196230").Replace(pilotTool) + "," + almaCheck, 2, 0, 0, 1, 0},
		{"foreign", pilotTool + "," + strings.ReplaceAll(almaCheck, "/demo", "/demo2"), 1, 0, 0, 0, 0},
		{"approval", pilotTool + `,{"type":"text","text":"Done."},` + almaEdit, 1, 0, 0, 0, 0},
		{"missing time", strings.Replace(pilotTool, "1796983196100", "0", 1) + "," + almaEdit, 1, 0, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := skillReplay(t, strings.Replace(almaPage, "TOOLS", tc.tools, 1)).Live
			if s.Invoked != tc.invoked || s.Attempts != tc.unconfirmed || s.FileReads != tc.read || s.Followed != tc.after || s.Before != tc.before || s.Tasks != s.Before+s.Followed+s.Incomplete {
				t.Errorf("unexpected review %+v", s)
			}
		})
	}
}

func TestSkillReviewSequences(t *testing.T) {
	fail := strings.NewReplacer("private-check", "red", "3198000", "3196400", "go test ./...", "go test -run TestParse", "ok private", `--- FAIL: TestParse\nparse_test.go:12: got 1 want 2`, `"exitCode":0`, `"exitCode":1`).Replace(almaCheck)
	pass := strings.NewReplacer("go test ./...", "go test -run TestParse", "ok private", "--- PASS: TestParse").Replace(almaCheck)
	for _, tc := range []struct {
		title, prefix string
		red, green, n int
	}{{"invoked", pilotTool + "," + fail + ",", 1, 0, 3}, {"read only", pilotRead + "," + fail + ",", 0, 0, 0}, {"no trigger", fail + ",", 0, 0, 0}, {"edit first", pilotTool + ",", 0, 1, 2}, {"build error", pilotTool + "," + strings.Replace(fail, "got 1 want 2", "build failed", 1) + ",", 0, 0, 0}} {
		t.Run(tc.title, func(t *testing.T) {
			body := strings.NewReplacer("TOOLS", tc.prefix+almaEdit+","+pass, "Update private parser", "Fix the parse bug").Replace(almaPage)
			s := skillReplay(t, body).Live
			if s.After.FailFirst != tc.red || s.After.EditFirst != tc.green || tc.n > 0 && len(s.Items[0].Sequence) != tc.n {
				t.Fatal(s)
			}
		})
	}
}

func TestSkillReviewArchive(t *testing.T) {
	body := strings.NewReplacer("OLD", strings.Replace(pilotTool, "3196100", "3192100", 1), "BEFORE", almaCheck, "AFTER", strings.NewReplacer("private-check", "later", "3198000", "3203100").Replace(almaCheck)).Replace(compactSample)
	a := skillReplay(t, body)
	b := skillReplay(t, body, "--include-archived")
	if a.Archived != nil || b.Archived == nil || b.Archived.Invoked != 1 || b.Archived.Followed != 0 || a.Live.Invoked != 0 || learnHash(a.Live) != learnHash(b.Live) {
		t.Fatal("section boundary lost")
	}
}

func TestSkillReviewBounded(t *testing.T) {
	var tools []string
	for i := 0; i < 24; i++ {
		tools = append(tools, strings.NewReplacer("private-trigger", fmt.Sprintf("id%d", i), "3196100", fmt.Sprint(3196100+60*i)).Replace(pilotTool))
	}
	s := skillReplay(t, strings.Replace(almaPage, "TOOLS", strings.Join(tools, ",")+","+almaCheck, 1)).Live
	if len(s.Items) != 20 || s.Invoked != 24 || !s.Truncated || s.Followed != 1 || s.Items[0].Relation != "action_after" {
		t.Fatal("detail cap changed totals")
	}
}

func TestSkillReviewScope(t *testing.T) {
	for _, extra := range [][]string{{"--review-skill", ""}, {"--review-skill", "../x"}, {"--skill-file", "/demo/SKILL.md"}, {"--review-skill", "alpha", "--skill-file", "alpha/SKILL.md"}, {"--review-skill", "alpha", "--skill-file", "/other/beta/SKILL.md"}, {"--review-skill", "alpha", "--rule", "invalid"}} {
		if _, c, n := almaCommand(t, "unused", append(almaArgs(), extra...)...); c != 2 || n != 6 {
			t.Error("unsafe scope")
		}
	}
}

func TestSkillReviewBehaviorWithoutCall(t *testing.T) {
	for _, tc := range []struct{ prefix, field string }{{"", "no_visible_invocation"}, {pilotRead + ",", "read_only"}, {pilotTool + ",", "after_invocation"}} {
		pass := strings.NewReplacer("go test ./...", "go test -run TestParse", "ok private", "--- PASS: TestParse").Replace(almaCheck)
		body := strings.NewReplacer("TOOLS", tc.prefix+almaEdit+","+pass, "Update private parser", "Fix the parse bug").Replace(almaPage)
		s := skillReplay(t, body).Live
		b, _ := json.Marshal(s)
		if !strings.Contains(string(b), `"`+tc.field+`":{"repairs":1,"fail_edit_pass":0,"edit_pass":1`) {
			t.Error("missing behavior cohort", tc.field)
		}
	}
}

func TestSkillReviewGuide(t *testing.T) {
	home := filepath.Join(t.TempDir(), "empty")
	t.Setenv("ASSAY_HOME", home)
	project := t.TempDir()
	target, _ := json.Marshal(filepath.Join(project, "private-demo", "SKILL.md"))
	read := strings.Replace(pilotRead, `"/demo/private-demo/SKILL.md"`, string(target), 1)
	file := loopInput(t, almaInput(t, strings.Replace(almaPage, "TOOLS", pilotTool+","+read+","+almaCheck, 1), project))
	run := func(consent string) string {
		return runGuided(t, "h", "1", file, project, "private-X", "READ", "k", "private-demo", filepath.Join(project, "private-demo", "SKILL.md"), "", consent, "e", "q")
	}
	if out := run(""); strings.Contains(out, "Skill evidence · Read-only") || !strings.Contains(out, "READ to recheck") {
		t.Error("no separate consent")
	}
	out := run("READ")
	for _, want := range []string{"Skill evidence · Read-only", "Invoked 1", "File reads 1", "Later action 1", "2/2", "Effect unknown"} {
		if !strings.Contains(out, want) {
			t.Error("missing", want)
		}
	}
	if strings.Contains(out, project) || strings.Contains(out, "Not completed") {
		t.Error("leak or failed review")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("model or write side effect")
	}
}

func TestSkillReviewBoundaries(t *testing.T) {
	for _, tc := range []struct{ title, sep string }{{"another task", "Update another file"}, {"approval", "yes"}, {"correction", "still broken"}} {
		t.Run(tc.title, func(t *testing.T) {
			var x map[string]any
			if err := json.Unmarshal([]byte(strings.Replace(almaPage, "TOOLS", pilotTool, 1)), &x); err != nil {
				t.Fatal(err)
			}
			rows := x["messages"].([]any)
			m := rows[1].(map[string]any)["message"].(map[string]any)
			m["parts"] = m["parts"].([]any)[:2]
			var a any
			json.Unmarshal([]byte(almaEdit), &a)
			next := func(id, parent, role, ts string, depth int, part any) any {
				return map[string]any{"id": id, "threadId": "private-X", "parentId": parent, "depth": depth, "parentToolCallId": nil, "timestamp": ts, "message": map[string]any{"id": "m-" + id, "role": role, "parts": []any{part}}}
			}
			x["total"] = 4
			x["messages"] = append(rows, next("c", "private-b", "user", "2026-12-11T09:59:56.500Z", 2, map[string]any{"type": "text", "text": tc.sep}), next("d", "c", "assistant", "2026-12-11T09:59:56.800Z", 3, a))
			data, _ := json.Marshal(x)
			s := skillReplay(t, string(data)).Live
			if s.Invoked != 1 || s.Followed != 0 || s.Incomplete != 1 {
				t.Fatal("crossed request")
			}
		})
	}
}

func TestSkillReviewIncompleteOrder(t *testing.T) {
	for _, tc := range []struct{ name, tools string }{
		{"wrong nested result", pilotTool + "," + strings.Replace(almaCheck, `"exitCode":0`, `"errorText":"bad","exitCode":0`, 1)},
		{"truncated output", pilotTool + "," + strings.Replace(almaCheck, `"exitCode":0`, `"stdoutComplete":false,"exitCode":0`, 1)},
		{"reused hidden id", strings.Replace(pilotTool, `"state":`, `"hidden":true,"state":`, 1) + "," + pilotTool + "," + almaCheck},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(almaPage, "TOOLS", tc.tools, 1)
			out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-skill", "private-demo")...)
			if code == 0 && (!strings.Contains(out, `"followed_by_action":0`) || tc.name == "reused hidden id" && !strings.Contains(out, `"invoked":0`)) {
				t.Error("ambiguous evidence accepted")
			}
		})
	}
}

func TestSkillReviewDetailLanguage(t *testing.T) {
	r := skillReplay(t, strings.Replace(almaPage, "TOOLS", pilotTool+","+almaEdit, 1))
	zh := r.text(true, true)
	if !strings.Contains(zh, "明确调用") || !strings.Contains(zh, "先调用") || strings.Contains(zh, "action_after") {
		t.Error("untranslated evidence")
	}
}

func TestSkillReviewExplainUnknown(t *testing.T) {
	for _, tc := range []struct{ name, tools, want string }{
		{"none", pilotTool, "no_project_action"},
		{"overlap", strings.Replace(pilotTool, "3196100", "3196999", 1) + "," + almaEdit, "overlap"},
		{"foreign", pilotTool + "," + strings.ReplaceAll(almaCheck, "/demo", "/demo2"), "outside_project"},
		{"tool", pilotTool + "," + strings.Replace(almaCheck, "tool-Bash", "tool-Other", 1), "unverified_tool"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := skillReplay(t, strings.Replace(almaPage, "TOOLS", tc.tools, 1)).Live
			b, _ := json.Marshal(s.Items)
			if !strings.Contains(string(b), `"reason":"`+tc.want+`"`) || !strings.Contains(string(b), `"relation":"unknown"`) {
				t.Error("missing unknown reason", string(b))
			}
		})
	}
}

func TestSkillReviewReferences(t *testing.T) {
	for _, tc := range []struct {
		title, command string
		want           int
	}{{"reference", `cat /demo/private-demo/SKILL.md`, 1}, {"twice", `cat /demo/private-demo/SKILL.md /demo/private-demo/SKILL.md`, 1}, {"quoted", `echo '/demo/private-demo/SKILL.md'`, 1}, {"suffix", `cat /demo/private-demo/SKILL.md.old`, 0}, {"prefix", `cat /other/demo/private-demo/SKILL.md`, 0}, {"variable", `cat $HOME/private-demo/SKILL.md`, 0}} {
		t.Run(tc.title, func(t *testing.T) {
			body := strings.Replace(almaPage, "TOOLS", strings.Replace(almaCheck, "go test ./...", tc.command, 1), 1)
			s := skillReplay(t, body).Live
			data, _ := json.Marshal(s)
			if !strings.Contains(string(data), fmt.Sprintf(`"path_mentions":%d`, tc.want)) || s.FileReads != 0 || s.Invoked != 0 || s.Followed != 0 || len(s.Items) != tc.want {
				t.Error("reference was promoted or lost", string(data))
			}
		})
	}
}

func TestSkillReviewCacheReference(t *testing.T) {
	for _, tc := range []struct {
		name, command string
		want          int
	}{{"home", `cat $HOME/.assay/cache/fetched/team/private-demo/SKILL.md`, 1}, {"script", `root / '.assay/cache/fetched/team/private-demo/SKILL.md'`, 1}, {"similar", `cat .assay/cache/fetched/team/private-demo/SKILL.md.old`, 0}, {"other", `cat .assay/cache/fetched/team/private-demo-2/SKILL.md`, 0}, {"same command twice", `echo .assay/cache/fetched/team/private-demo/SKILL.md .assay/cache/fetched/team/private-demo/SKILL.md`, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(almaPage, "TOOLS", strings.Replace(almaCheck, "go test ./...", tc.command, 1), 1)
			out, code, _ := almaCommand(t, body, append(almaArgs(), "--review-skill", "private-demo")...)
			if code != 0 || !strings.Contains(out, fmt.Sprintf(`"cache_mentions":%d`, tc.want)) || !strings.Contains(out, `"invoked":0`) || !strings.Contains(out, `"file_reads":0`) {
				t.Error("cache mention misclassified")
			}
		})
	}
}

func TestSkillReviewPublishedExample(t *testing.T) {
	raw := readObservation("../../docs/examples/skill-evidence.json", methodLimit)
	project := t.TempDir()
	data := observationForProject(t, string(raw), project)
	if filepath.Separator != '/' {
		data = strings.ReplaceAll(data, "/app/", `\\app\\`)
		data = strings.ReplaceAll(data, "/app\"", `\\app"`)
		data = strings.ReplaceAll(data, "/sample-practice/SKILL.md", `\\sample-practice\\SKILL.md`)
	}
	args := []string{"--source", "alma", "--episodes", "--thread", "example", "--project", filepath.Join(project, "app"), "--workspace", project, "--review-skill", "sample-practice", "--skill-file", filepath.Join(project, "sample-practice", "SKILL.md"), "--json", "-"}
	out, c, _ := memCommand(t, data, args...)
	var r struct {
		Review skillReview `json:"skill_review"`
	}
	if c != 0 || json.Unmarshal([]byte(out), &r) != nil {
		t.Fatal("published fixture refused")
	}
	s := r.Review.Live
	if s.After.FailFirst != 1 || s.ReadOnly.FailFirst != 1 || s.NoInvocation.FailFirst != 1 || s.Unassigned.Repairs != 0 || s.Invoked != 1 || s.FileReads != 1 || r.Review.Causality != "unknown" {
		t.Fatal("ambiguous example", s)
	}
	detail, _ := json.Marshal(r.Review.Live)
	if !strings.Contains(string(detail), `"request":{"message":5,"part":1}`) || !strings.Contains(string(detail), `"message":6,"part":3`) {
		t.Error("no-signal comparison lacks reviewable positions")
	}
}

func TestSkillReviewNonInterference(t *testing.T) {
	body := strings.Replace(almaPage, "TOOLS", pilotTool+","+almaCheck, 1)
	var original, extended map[string]json.RawMessage
	a, ca, _ := almaCommand(t, body, almaArgs()...)
	b, cb, _ := almaCommand(t, body, append(almaArgs(), "--review-skill", "private-demo")...)
	if ca != 0 || cb != 0 || json.Unmarshal([]byte(a), &original) != nil || json.Unmarshal([]byte(b), &extended) != nil || extended["skill_review"] == nil {
		t.Fatal("missing review")
	}
	delete(extended, "skill_review")
	if learnHash(original) != learnHash(extended) {
		t.Error("changed existing observation")
	}
}
