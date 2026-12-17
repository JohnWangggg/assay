package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func reviewJSON(t *testing.T, r *observationReport) string {
	t.Helper()
	data, err := json.Marshal(r)
	var fields map[string]json.RawMessage
	if r == nil || err != nil || json.Unmarshal(data, &fields) != nil {
		t.Fatal(r, err)
	}
	return string(fields["review"])
}

func TestLoopReviewWording(t *testing.T) {
	for reason, examples := range map[string][]string{
		"symptom_mention": {"有个BUG", "报错", "启动崩溃", "构建失败", "网络故障", "出错了", "app crashes", "an error", "build failed"},
		"repair_wording":  {"修复", "帮忙修一下", "已经修好", "please fix this"},
		"compound":        {"修复错误并更新测试", "Fix the bug and update docs"},
		"quoted":          {"他说“修复错误”", "> Fix this bug", "`error`"},
		"":                {"debug prefix", "写文档", "Fix another bug", "另外修复登录错误"},
	} {
		for _, text := range examples {
			body := strings.Replace(memExport, "Fix the private parser bug", text, 1)
			r := observeFiles([]string{"-"}, observeOptions{source: "mem", space: "private-space", episodes: true}, strings.NewReader(body))
			want := ""
			if reason != "" {
				want = `{"total":1,"isolated_approvals":0,"truncated":false,"items":[{"file":1,"line":1,"reason":"` + reason + `"}]}`
			}
			if got := reviewJSON(t, r); got != want {
				t.Errorf("%q: got %s, want %s", text, got, want)
			}
		}
	}
}

func TestLoopReviewSources(t *testing.T) {
	project := t.TempDir()
	first := strings.Split(observeDemo, "\n")[0]
	turn := func(content string) string { return strings.Replace(first, `"Fix the parser bug"`, content, 1) }
	body := strings.Join([]string{
		turn(`"继续"`), turn(`"OK"`), turn(`[{"type":"text","text":"private-marker 报错"},{"type":"text","text":"bug"}]`),
		turn(`[{"type":"text","text":"bug"},{"type":"text","text":"Fix the parser bug"}]`),
		turn(`"继续"`), turn(`"还是没修好"`), turn(`"still fails"`),
		strings.ReplaceAll(observeDemo, "Fixed.", "private-marker bug"),
	}, "\n")
	body = strings.Replace(body, "Exit code 1", "bug error", 1)
	path := loopInput(t, observationForProject(t, body, project))
	o := observeOptions{source: "claude-code", project: project, episodes: true}
	r := observeFiles([]string{path, path}, o, nil)
	if got := reviewJSON(t, r); got != `{"total":1,"isolated_approvals":2,"truncated":false,"items":[{"file":1,"line":3,"reason":"symptom_mention"}]}` || r.Candidates != 2 || r.Sessions != 1 || r.Stats.Duplicates != 1 {
		t.Fatal(got, r)
	}
	var b strings.Builder
	r.Review.writeText(&b)
	if b.String() != "review total 1 isolated_approvals 2 truncated false; lexical leads only, not requests, confirmed misses or human labels\nreview file 1 line 3 reason symptom_mention\n" {
		t.Fatal(b.String())
	}
	o.episodes = false
	if got := reviewJSON(t, observeFiles([]string{path}, o, nil)); got != "" {
		t.Fatal(got)
	}
	omp := strings.NewReplacer("Fix the parser bug", "private-marker error", "Fix another bug", "error", "Successfully edited", "error").Replace(sourceOMP)
	o.source, o.episodes = "omp", true
	if got := reviewJSON(t, observeFiles([]string{loopInput(t, observationForProject(t, omp, project))}, o, nil)); got != `{"total":1,"isolated_approvals":0,"truncated":false,"items":[{"file":1,"line":3,"reason":"symptom_mention"}]}` {
		t.Fatal(got)
	}
}

func TestLoopReviewLongSession(t *testing.T) {
	e := &episodeStream{}
	s := logScreen{episodes: e}
	r := &observationReport{episodeCounts: &episodeCounts{}}
	for line := 1; line <= 10000; line++ {
		e.accept(&s, "user", nativeBlock{Type: "text", Text: "还是报错"}, line)
		e.accept(&s, "user", nativeBlock{Type: "text", Text: "bug"}, line)
	}
	e.publish(r, 3, "demo")
	if r.Review == nil || r.Review.Total != 10000 || !r.Review.Truncated || len(e.review.Items) != 20 || len(r.Review.Items) != 20 || r.Review.Items[19].Line != 20 {
		t.Fatal(r.Review)
	}
}

func TestLoopReviewApprovalOnly(t *testing.T) {
	body := strings.NewReplacer("Fix the private parser bug", "可以", "Fixed.", "bug error").Replace(memExport)
	r := observeFiles([]string{"-"}, observeOptions{source: "mem", space: "private-space", episodes: true}, strings.NewReader(body))
	if got := reviewJSON(t, r); got != `{"total":0,"isolated_approvals":1,"truncated":false}` {
		t.Fatal(got)
	}
}

func TestLoopReviewBound(t *testing.T) {
	o := observeOptions{source: "mem", space: "private-space", episodes: true}
	body := strings.NewReplacer("Fix the private parser bug", "OK", `"role":"assistant"`, `"role":"user"`, "Fixed.", "private-marker 出错").Replace(memExport)
	var paths []string
	for _, id := range "abcdefghijklmnopqrstuvwxyz" {
		paths = append(paths, loopInput(t, strings.Replace(body, "private-topic", "private-topic-"+string(id), 1)))
	}
	r := observeFiles(paths, o, nil)
	got := reviewJSON(t, r)
	if !strings.HasPrefix(got, `{"total":26,"isolated_approvals":26,"truncated":true,`) || strings.Count(got, `"file"`) != 20 || !strings.Contains(got, `"file":20,"line":2`) || r.Episodes != 0 || r.Stats.Screened != 0 {
		t.Fatal(got, r)
	}
	conflict := loopInput(t, strings.Replace(body, "private-topic", "private-topic-a", 1)+"\n")
	if observeFiles(append(paths, conflict), o, nil) != nil {
		t.Fatal("published conflicting session")
	}
}
