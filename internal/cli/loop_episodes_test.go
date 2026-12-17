package cli

import (
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"
)

type episodePreview struct {
	Sessions, Episodes, Candidates, Autonomous int
	Stats                                      loopStats
	Cases                                      []struct {
		File, Episode              int
		Start                      int `json:"start_line"`
		End                        int `json:"end_line"`
		Kind, Window, Order        string
		Candidate                  bool
		Corrections, Continuations []int
		Tools                      []int `json:"tool_lines"`
	}
	Follow *followReport `json:"follow_up"`
}

func previewLog(t *testing.T, source, body string) episodePreview {
	t.Helper()
	project := t.TempDir()
	path := loopInput(t, observationForProject(t, body, project))
	out, diag, err := run(t, "loop", "observe", "--episodes", "--source", source, "--project", project, "--json", path, path)
	var r episodePreview
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Sessions != 1 || r.Stats.Duplicates != 1 || r.Episodes != len(r.Cases) {
		t.Fatal(out, diag, err)
	}
	for _, v := range []string{project, "demo", "TestParse", "parser", "parse.go", "abandoned"} {
		if strings.Contains(out+diag, v) {
			t.Fatal(out)
		}
	}
	return r
}

func TestLoopEpisodesTasks(t *testing.T) {
	first := strings.Split(observeDemo, "\n")[0]
	turn := func(text string) string { return strings.Replace(first, "Fix the parser bug", text, 1) }
	body := strings.Join([]string{observeDemo, turn("继续"), turn("可以"), turn("按你的建议来"), turn("另外修复登录错误"), turn("还是没修好"), turn("写文档"), turn("Still broken")}, "\n")
	r := previewLog(t, "claude-code", body)
	if r.Candidates != 2 || r.Episodes != 2 {
		t.Fatal(r)
	}
	a, b := r.Cases[0], r.Cases[1]
	if a.File != 1 || a.Episode != 1 || a.Start != 1 || a.End != 12 || a.Order != "fail_first" || !slices.Equal(a.Continuations, []int{10, 11, 12}) || !slices.Equal(a.Corrections, []int{9}) || b.Episode != 2 || b.Start != 13 || b.End != 14 || !slices.Equal(b.Corrections, []int{14}) {
		t.Fatal(r)
	}
	p := t.TempDir()
	out, _, err := run(t, "loop", "observe", "--json", "--project", p, loopInput(t, observationForProject(t, body, p)))
	if err != nil || strings.Contains(out, "episode") || !strings.Contains(out, `"candidates":0`) {
		t.Fatal(out, err)
	}
}

func TestLoopEpisodesTools(t *testing.T) {
	lines := strings.Split(observeDemo, "\n")
	auto := strings.Join(lines[1:7], "\n")
	r := previewLog(t, "claude-code", auto)
	if r.Autonomous != 1 || r.Candidates != 0 || r.Episodes != 1 || r.Cases[0].Candidate || r.Cases[0].Kind != "autonomous_reproduction" || !slices.Equal(r.Cases[0].Tools, []int{1, 2, 3, 4, 5, 6}) {
		t.Fatal(r)
	}
	for _, body := range []string{strings.Replace(auto, "PASS: TestParse", "PASS: TestNext", 1), strings.Replace(auto, "got 1, want 2", "build failed", 1), strings.Replace(auto, `"tool_use_id":"a"`, `"tool_use_id":"x"`, 1)} {
		if r := previewLog(t, "claude-code", body); r.Autonomous != 0 {
			t.Fatal(r)
		}
	}
	for i := 2; i <= 6; i++ {
		body := strings.Join(lines[:i], "\n") + "\n" + strings.Replace(lines[0], "the parser", "another", 1) + "\n" + strings.Join(lines[i:], "\n")
		r := previewLog(t, "claude-code", body)
		if r.Candidates != 2 || r.Cases[0].Order != "unknown" || r.Cases[1].Order == "fail_first" {
			t.Fatal(i, r)
		}
	}
}

func TestLoopEpisodesOMP(t *testing.T) {
	body := `{"type":"title","title":"demo","pad":" ","updatedAt":1,"v":1}` + "\n" + sourceOMP
	r := previewLog(t, "omp", body)
	if r.Episodes != 1 || r.Cases[0].Start != 4 || r.Cases[0].End != 11 || r.Cases[0].Order != "fail_first" {
		t.Fatal(r)
	}
	project := t.TempDir()
	bad := strings.Replace(body, `"id":"abandoned"`, `"id":"abandoned","cwd":"private"`, 1)
	out, diag, err := run(t, "loop", "observe", "--episodes", "--source", "omp", "--project", project, "--json", loopInput(t, observationForProject(t, bad, project)))
	if exitStatus(io.Discard, err) != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` || strings.Contains(diag, "private") {
		t.Fatal(out, diag, err)
	}
}

func TestLoopEpisodesBoundaries(t *testing.T) {
	lines := strings.Split(observeDemo, "\n")
	compact := `{"type":"system","subtype":"compact_boundary","sessionId":"demo","cwd":"/demo"}`
	body := strings.Join(lines[:3], "\n") + "\n" + compact + "\n" + strings.Join(lines[3:], "\n")
	r := previewLog(t, "claude-code", body)
	if r.Episodes != 1 || r.Cases[0].End != 3 || r.Cases[0].Order != "unknown" || len(r.Cases[0].Corrections) != 0 {
		t.Error(r)
	}
	// An unrelated task with no request can still contain a paired reproduction.
	r = previewLog(t, "claude-code", strings.Replace(observeDemo, "Fix the parser bug", "Investigate the parser", 1))
	if r.Autonomous != 1 || r.Candidates != 0 || r.Stats.Eligible != 0 || r.Stats.Screened != 1 || r.Stats.Observable != 0 || !slices.Equal(r.Cases[0].Corrections, []int{9}) {
		t.Error(r)
	}
	// The active chain must still validate the scope of tools outside any candidate.
	bad := strings.Replace(sourceOMP, `"path":"parse.go"`, `"path":"../parse.go"`, 1)
	project := t.TempDir()
	out, _, err := run(t, "loop", "observe", "--episodes", "--source", "omp", "--project", project, "--json", loopInput(t, observationForProject(t, bad, project)))
	if exitStatus(io.Discard, err) != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` {
		t.Fatal(out, err)
	}
}

func TestLoopEpisodesLongMem(t *testing.T) {
	const request = `{"role":"user","content":"Fix the parser bug","timestamp":"2026-01-02T00:00:00Z"},`
	body := `{"id":"private-z","space_id":"private-space","messages":[` + strings.Repeat(request, 1000) + `{"role":"assistant","content":"Fixed.","timestamp":"2026-01-01T00:00:00Z"}]}`
	out, code, _ := memCommand(t, body, "--episodes", "--source", "mem", "--space", "private-space", "--json", "--retro", followFile(t, followFixture()), "--gap", "1", "-")
	var r episodePreview
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Sessions != 1 || r.Episodes != 1000 || r.Stats.Screened != 1000 || r.Follow == nil || r.Follow.UnknownTime != 1000 || r.Cases[999].Start != 1000 || strings.Count(out, `"time_source":"invalid"`) != 1000 {
		t.Fatal(code, r.Sessions, r.Episodes, r.Follow)
	}
}

func TestLoopEpisodesMem(t *testing.T) {
	body := `{"id":"private-z","space_id":"private-space","messages":[{"role":"user","content":"Fix the parser bug","timestamp":"2026-01-01T00:00:00Z"},{"role":"user","content":"Fix another bug"},{"role":"user","content":"修复登录错误","timestamp":"2026-01-02T00:00:00Z"},{"role":"assistant","content":"--- PASS: TestParse"}]}`
	for _, id := range []string{"private-z", "private-c"} {
		out, code, _ := memCommand(t, strings.Replace(body, "private-z", id, 1), "--episodes", "--source", "mem", "--space", "private-space", "--json", "--retro", followFile(t, followFixture()), "--gap", "1", "-")
		var r episodePreview
		if code != 0 || strings.Contains(out, "private") || json.Unmarshal([]byte(out), &r) != nil || r.Candidates != 3 || r.Follow == nil || !strings.Contains(out, `"time_source":"missing"`) || strings.Count(out, `"project_match":"space_only"`) != 3 {
			t.Fatal(out, code)
		}
		if id == "private-c" {
			if r.Follow.Discovery != 3 {
				t.Fatal(out)
			}
		} else if r.Follow.Later != 1 || r.Follow.UnknownOrder != 1 || r.Follow.NotAfter != 1 || r.Follow.UnknownTime != 1 {
			t.Fatal(out)
		}
	}
}
