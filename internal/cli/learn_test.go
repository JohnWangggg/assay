package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const learnGuide = "../../docs/examples/observability-guide.md"
const learnTeam = "../../docs/examples/convergence-team.md"
const learnProfile = "../../docs/examples/applicability-clarify.json"
const learnIndex = "../../docs/examples/observability-clarify.json"

func TestLearnPublic(t *testing.T) {
	docs := pinnedDocuments(t)
	args := []string{"learn", "--json"}
	root := os.Getenv("ASSAY_METHOD_CORPUS")
	for _, d := range docs {
		args = append(args, filepath.Join(root, d.pack, d.skill, "SKILL.md"), "--community", d.pack)
	}
	args = append(args, "--focus", "34", "--revision", "22f0b463e7a5", "--line", "10", "--profile", "../../docs/experiments/2026-12-15-applicability-preflight.json", "--evidence", "../../docs/experiments/2026-12-14-test-first.json")
	out, _, err := runCLI(t, args...)
	var r learnReport
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Demo || r.Review == nil || r.Comparison == nil || r.SourceIndex != 34 || len(r.Comparison.Families) != 3 || r.Comparison.Families[2].Practice != "verify_before_done" {
		t.Fatal("public replay failed")
	}
	if r.Review.Decision != "insufficient_evidence" || r.Review.Baseline.Unknown != 4 || r.Review.Baseline.Known != 0 || r.Review.ObservedDelta != nil {
		t.Fatal("inferred historical benefit")
	}
	for _, fragment := range []string{root, "038ad1e", "test-driven-development", "superpowers", "initial dump"} {
		if strings.Contains(out, fragment) {
			t.Fatal("source or task text disclosed")
		}
	}
	t.Logf("sources=%d leads=%d+%d decision=%s unknown=%d", len(r.Comparison.Sources), len(r.Comparison.Families[0].Leads), len(r.Comparison.Families[1].Leads), r.Review.Decision, r.Review.Baseline.Unknown)
}

func TestLearnEmptyAndConflict(t *testing.T) {
	src := loopInput(t, "# PrivateMarker\nNothing actionable here.")
	for _, lang := range []string{"zh", "en"} {
		out, _, err := runCLI(t, "learn", src, "--lang", lang)
		if err != nil || strings.Contains(out, "PrivateMarker") || strings.Contains(out, "0%") || !strings.Contains(out, learnLanguage(lang == "zh").pick("没有识别出", "No comparable")) {
			t.Fatal("empty result mislabeled")
		}
	}
	out, _, err := runCLI(t, "learn", src, "--json")
	var r learnReport
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Demo || r.Review != nil || len(r.Comparison.Families) != 0 {
		t.Fatal("real input fell back to demo")
	}
	out, _, err = runCLI(t, "learn", "../../docs/examples/convergence-design.md", "../../docs/examples/convergence-preview.md", "--community", "private-a", "--community", "private-b", "--lang", "zh", "--details")
	if err != nil || strings.Contains(out, "private-") || !strings.Contains(out, "潜在冲突") || !strings.Contains(out, "列表标记 L10") || !strings.Contains(out, "未提供个人评估配置") {
		t.Fatal("missing opposition or original context")
	}
}

func TestLearnDemo(t *testing.T) {
	home := filepath.Join(t.TempDir(), "unused")
	t.Setenv("ASSAY_HOME", home)
	for _, lang := range []string{"zh", "en"} {
		out, diag, err := runCLI(t, "learn", "--lang", lang, "--details")
		if err != nil || diag != "" || strings.Contains(out, "%!") {
			t.Fatal("unexpected diagnostic")
		}
		want := []string{"fictional demo", "Insufficient evidence", "Check local sources first", "#1 L5", "#2 L5", "Against", "Evidence SHA-256", "Read-only"}
		if lang == "zh" {
			want = []string{"内置虚构示例", "证据不足", "先查项目资料", "#1 L5", "#2 L5", "反对", "证据摘要", "只读"}
		}
		for _, word := range want {
			if !strings.Contains(out, word) {
				t.Errorf("missing %s", word)
			}
		}
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("demo accessed configuration directory")
	}
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	if !learnChinese("auto") || learnChinese("en") {
		t.Fatal("locale override")
	}
}

func TestLearnParity(t *testing.T) {
	out, _, err := runCLI(t, "learn", "--json")
	var demo learnReport
	if err != nil || json.Unmarshal([]byte(out), &demo) != nil || !demo.Demo || demo.SourceIndex != 1 || demo.Review == nil {
		t.Fatal("demo failed")
	}
	args := []string{"learn", learnGuide, learnTeam, "--community", "guide", "--community", "team", "--line", "5", "--revision", "demo-1", "--profile", learnProfile, "--evidence", learnIndex, "--json"}
	real, _, err := runCLI(t, args...)
	var got learnReport
	demo.Demo = false
	if err != nil || json.Unmarshal([]byte(real), &got) != nil || !reflect.DeepEqual(demo, got) {
		t.Fatal("embedded and explicit fixtures disagree")
	}
	if got.Review.Baseline != (fitCounts{Eligible: 4, Known: 2, Matched: 1, Unknown: 2}) || got.Review.Question != "inspect" || got.Review.Decision != "insufficient_evidence" {
		t.Fatal("baseline changed")
	}
	if got.EvidenceSHA != methodHash(readObservation(learnIndex, methodLimit)) {
		t.Fatal("evidence binding lost")
	}
	args[1], args[2] = args[2], args[1]
	args = append(args, "--focus", "2")
	reordered, _, err := runCLI(t, args...)
	var switched learnReport
	if err != nil || json.Unmarshal([]byte(reordered), &switched) != nil || switched.SourceIndex != 2 || !reflect.DeepEqual(switched.Review, got.Review) {
		t.Fatal("focus changed the interpretation")
	}
}

func TestLearnRefusals(t *testing.T) {
	bad := loopInput(t, "---\ndisable-model-invocation: true\n---\nAsk for clarification.")
	for i, args := range [][]string{
		{"--lang", "invalid"}, {"--line", "5"}, {"--profile", learnProfile}, {"--focus", "1"},
		{learnGuide, "--evidence", learnIndex}, {learnGuide, "--revision", "demo-1"}, {learnGuide, "--origin", "bad label"},
		{learnGuide, learnTeam}, {learnGuide, bad, "--community", "a", "--community", "b"},
		{learnGuide, "--line", "5", "--revision", "stale", "--profile", learnProfile, "--evidence", learnIndex},
		{learnGuide, "--line", "5", "--revision", "demo-1", "--profile", learnProfile},
		{learnGuide, "--line", "5", "--revision", "demo-1", "--profile", learnProfile, "--evidence", learnTeam},
		{learnGuide, learnGuide, "--community", "a", "--community", "b", "--focus", "2", "--line", "5", "--revision", "demo-1", "--profile", learnProfile, "--evidence", learnIndex},
		{learnTeam, "--line", "5", "--revision", "demo-1", "--profile", learnProfile, "--evidence", learnIndex},
		{"-"}, {"--unknown"},
	} {
		out, _, err := runCLI(t, append([]string{"learn", "--json"}, args...)...)
		if err == nil || exitStatus(io.Discard, err) != 2 || strings.TrimSpace(out) != `{"status":"invalid"}` {
			t.Errorf("case %d not refused cleanly", i)
		}
	}
}
