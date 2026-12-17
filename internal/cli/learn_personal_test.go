package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLearnPersonalDemo(t *testing.T) {
	out, diag, err := runCLI(t, "learn", "--discover", "--personal", "--lang", "zh")
	if err != nil || diag != "" {
		t.Fatal("no personal review entry")
	}
	for _, want := range []string{"虚构示例", "2/3", "3/3", "#1 L17", "#1 L19", "返工", "可能", "仅供复核"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}

func TestLearnPersonalSession(t *testing.T) {
	home := filepath.Join(t.TempDir(), "empty")
	t.Setenv("ASSAY_HOME", home)
	project := t.TempDir()
	edit := strings.NewReplacer("3197000", "3200000", "private.go", "private.md").Replace(almaEdit)
	raw := strings.Replace(receiptFixture(), checkReturn, checkReturn+","+edit, 1)
	path := loopInput(t, almaInput(t, raw, project))
	out := runGuided(t, "h", "1", path, project, "private-X", "READ", "i", "2", learnGuide, "i", "e", "q")
	if strings.Count(out, "Personal review · Read-only") != 2 {
		t.Fatal("expected a review with and without a guide")
	}
	for _, want := range []string{"1/1 make check", "Markdown", "2/4", "#1 L19", "No comparable repairs", "No guide selected", "Check the delivered"} {
		if !strings.Contains(out, want) {
			t.Error("missing", want)
		}
	}
	if strings.Contains(out, "Keep this order") || strings.Contains(out, project) {
		t.Fatal("overclaimed or leaked")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("unexpected state")
	}
}

func TestLearnPersonalFocus(t *testing.T) {
	project := t.TempDir()
	path := loopInput(t, almaInput(t, receiptFixture(), project))
	guide := loopInput(t, "# Review\nRun a successful check before announcing completion.")
	out, _, err := runCLI(t, "learn", "--discover", guide, "--personal", "--source", "alma", "--thread", "private-X", "--project", project, "--log", path, "--lang", "zh")
	if err != nil || strings.Contains(out, "测试先行") || strings.Contains(out, "先复现失败") || !strings.Contains(out, "#1 L2") || !strings.Contains(out, "交付") || !strings.Contains(out, "1 条线索") {
		t.Fatal("review needs focused interpretation", out)
	}
}

func TestLearnPersonalPreserve(t *testing.T) {
	o := &observationReport{Alma: &almaCoverage{}, Receipts: &receiptReview{Live: receiptSection{Starts: 4, Failed: 1, Unknown: 1, Passed: 2, Truncated: true, Blocked: 1, Items: []receiptItem{{Claim: &almaLocation{2, 2}, Barrier: &almaLocation{2, 1}, EditKind: "go_test"}}}}}
	p := buildPersonal(false, nil, o)
	before := p.text(nil)
	after := p.text([]string{"checks_passed", "checks_passed", "not_a_code"})
	for _, s := range []string{"2/4 make check", "failed", "unresolved", "first 20", "Go code or tests", "Inspect the nonzero"} {
		if !strings.Contains(before, s) || !strings.Contains(after, s) {
			t.Error("missing", s)
		}
	}
	if strings.Count(after, "2/4 make check") != 1 || strings.Contains(after, "not_a_code") || strings.Index(after, "2/4") > strings.Index(after, "failed") {
		t.Fatal("unexpected reordering")
	}
	if got := buildPersonal(false, discoveryDemo(), o).text(nil); strings.Contains(got, "make check") || !strings.Contains(got, "Fictional demo") {
		t.Error("mixed real and fictional evidence")
	}
}

func TestLearnPersonalBoundaries(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	for _, a := range [][]string{{"--personal"}, {"--personal", "--discover", "--json"}, {"--personal", "--discover", "--track", "private-track"}, {"--personal", "--discover", "--decision", "try"}, {"--personal", "--guide"}, {"--personal=false", "--discover"}} {
		if _, _, err := runCLI(t, append([]string{"learn"}, a...)...); err == nil {
			t.Error("invalid flags accepted", a)
		}
	}
	out := runGuided(t, "h", "d", "i", "m", "", "m", "missing", "q")
	if strings.Count(out, "Personal review · Read-only") != 2 || !strings.Contains(out, "Original review retained") {
		t.Error("cancellation or fallback changed output")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("unexpected state")
	}
}

func TestLearnPersonalKeep(t *testing.T) {
	for _, mode := range []string{"single", "mixed", "opposition", "restricted", "clean", "no_anchor"} {
		d := discoveryDemo()
		q := d.Patterns[1]
		d.Patterns = []discoveryPattern{q}
		p := &d.Patterns[0]
		switch mode {
		case "single":
			d.Tasks = 1
			p.Matches = 1
		case "mixed":
			p.Unknown = 1
			p.Matches = 2
			p.Status = "insufficient_evidence"
		case "opposition":
			p.Against = []practiceLead{{Source: 2, Line: 21, Stance: "oppose"}}
		case "restricted":
			p.Conditional = []practiceLead{{Source: 2, Line: 22, Stance: "support"}}
		case "no_anchor":
			p.Anchors = nil
			p.Status = "no_anchor"
		}
		r := buildPersonal(false, d, nil).text(nil)
		if strings.Contains(r, "Keep this order") != (mode == "clean") || mode == "opposition" && !strings.Contains(r, "#2 L21") || mode == "restricted" && !strings.Contains(r, "#2 L22") {
			t.Error(mode, r)
		}
	}
}

func TestLearnPersonalModelPreservesAll(t *testing.T) {
	d := discoveryDemo()
	before := learnHash(d)
	p := buildPersonal(true, d, nil)
	stage := &guideModel{reply: `{"codes":["order_matches"]}`}
	order := rankPersonal(t.Context(), stage, p.priorities())
	if len(order) != 1 || !strings.Contains(stage.payload, `"order_matches","count":2`) || strings.Contains(stage.payload, "#1") || strings.Contains(stage.payload, "返工") {
		t.Fatal("wrong scope sent to model")
	}
	lines := func(s string) map[string]int {
		m := map[string]int{}
		for _, line := range strings.Split(s, "\n") {
			m[line]++
		}
		return m
	}
	if learnHash(lines(p.text(nil))) != learnHash(lines(p.text(order))) || learnHash(d) != before {
		t.Fatal("a fact or original observation changed")
	}
}

func TestLearnPersonalManual(t *testing.T) {
	out, _, err := runCLI(t, "learn", "--discover", learnGuide, "--personal", "--line", "5", "--revision", "demo-1", "--evidence", "../../docs/examples/observability-clarify.json", "--lang", "zh", "--details")
	if err != nil || !strings.Contains(out, "人工凭据") || !strings.Contains(out, "#1 L5") || !strings.Contains(out, "凭据行") || strings.Contains(out, "修复候选") {
		t.Fatal("manual path mislabeled", out)
	}
}

func TestLearnPersonalTakeaway(t *testing.T) {
	d := discoveryDemo()
	for _, tc := range []struct {
		live receiptSection
		want string
	}{
		{receiptSection{Starts: 3, Passed: 3, Blocked: 2}, "3 checks passed"},
		{receiptSection{Starts: 3, Passed: 2, Failed: 1, Blocked: 1}, "nonzero exit"},
		{receiptSection{Starts: 3, Passed: 2, Unknown: 1}, "missing or conflicting"},
	} {
		o := &observationReport{Alma: &almaCoverage{}, Receipts: &receiptReview{Live: tc.live}}
		r := buildPersonal(false, nil, o)
		first := strings.Split(r.text([]string{"checks_passed"}), "\n")
		if len(first) < 3 || !strings.Contains(first[2], tc.want) {
			t.Error("required finding must survive reprioritization", first[2])
		}
	}
	if s := buildPersonal(true, d, nil).text(nil); !strings.Contains(s, "先看测试顺序") || !strings.Contains(s, "例外") {
		t.Error("demo needs a specific takeaway")
	}
}

func TestLearnPersonalSwitch(t *testing.T) {
	t.Setenv("ASSAY_HOME", filepath.Join(t.TempDir(), "empty"))
	project := t.TempDir()
	file := loopInput(t, almaInput(t, receiptFixture(), project))
	for _, demo := range [][]string{{"d"}, {"a", "d", "h"}} {
		seq := append([]string{"h", "1", file, project, "private-X", "READ"}, demo...)
		out := runGuided(t, append(seq, "i", "m", "", "q")...)
		i := strings.LastIndex(out, "Personal review · Read-only")
		if i >= 0 && (!strings.Contains(out[i:], "Fictional demo") || strings.Contains(out[i:], "make check")) {
			t.Error("personal review reused real records after a demo")
		}
		if strings.Contains(out, "Send only categories") && !strings.Contains(out, "Ranking scope · Fictional demo") {
			t.Error("confirm scope first")
		}
	}
}

func TestLearnPersonalMixedResults(t *testing.T) {
	for _, tc := range []struct{ from, to, want string }{
		{`"exitCode":0`, `"exitCode":1`, "failed"},
		{`"stdoutTruncated":false`, `"stdoutTruncated":true`, "unresolved"},
	} {
		project := t.TempDir()
		path := loopInput(t, almaInput(t, strings.Replace(receiptFixture(), tc.from, tc.to, 1), project))
		out, _, err := runCLI(t, "learn", "--discover", learnGuide, "--personal", "--source", "alma", "--thread", "private-X", "--project", project, "--log", path, "--lang", "en")
		if err != nil || !strings.Contains(out, tc.want) || strings.Contains(out, "Keep this order") || strings.Contains(out, "1/1 make check") {
			t.Fatal("unsafe result", out)
		}
	}
}
