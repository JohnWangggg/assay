package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLearnFirstPreview(t *testing.T) {
	out := runGuided(t, "h", "d", "q")
	if !strings.Contains(out, "Built-in fictional demo") || !strings.Contains(out, "Recurring difference for review") || strings.Contains(out, "Not completed") {
		t.Fatal("no short discovery from home")
	}
	lines := strings.Split(out, "\n")
	if len(lines) > 23 && !strings.Contains(strings.Join(lines[len(lines)-23:], "\n"), "Built-in fictional demo") {
		t.Fatal("demo label scrolled away")
	}
}

func TestLearnFirstScope(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	project := t.TempDir()
	path := loopInput(t, almaInput(t, receiptFixture(), project))
	for _, consent := range []string{"", "READ"} {
		out := runGuided(t, "h", "1", path, project, "private-X", consent, "q")
		ok := strings.Contains(out, "Checks passed 1") && strings.Contains(out, "Repair candidates 0") && strings.Contains(out, "Messages 2")
		if ok != (consent == "READ") || strings.Contains(out, project) || strings.Contains(out, "Not completed") {
			t.Fatalf("incorrect quick review: %s", out)
		}
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("created state")
	}
}

func TestLearnFirstNoRepairs(t *testing.T) {
	project := t.TempDir()
	path := loopInput(t, almaInput(t, receiptFixture(), project))
	out, _, err := runCLI(t, "learn", "--discover", learnGuide, "--source", "alma", "--thread", "private-X", "--project", project, "--log", path, "--lang", "zh")
	for _, want := range []string{"修复候选 0", "检查通过 1", "2 条消息", "修复请求"} {
		if err != nil || !strings.Contains(out, want) {
			t.Fatal("no coverage or next step", out)
		}
	}
}

func TestLearnFirstWorkspaceAndProof(t *testing.T) {
	base := t.TempDir()
	raw := strings.ReplaceAll(almaEdit, "/demo/private.go", "repo/private.go")
	edit := strings.Replace(raw, "3197000", "3200000", 1)
	body := strings.Replace(receiptFixture(), checkReturn, checkReturn+","+edit, 1)
	path := loopInput(t, almaInput(t, body, filepath.Join(base, "repo")))
	out := runGuided(t, "h", "1", path, base+" | repo", "private-X", "READ", "2", learnGuide, "e", "q")
	for _, want := range []string{"Project tools 1/", "Checks passed 1", "Blocked 1", "Go source", "Guide #1 L19", "Barrier 2/4"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
	if strings.Contains(out, base) || strings.Contains(out, "intervening_edit") {
		t.Fatal("exposed path or internal reason")
	}
	out = runGuided(t, "h", "1", path, base+" | ../repo", "q")
	if !strings.Contains(out, "Check the workspace") || strings.Contains(out, "Checks passed") {
		t.Fatal("workspace escape")
	}
}

func TestLearnFirstSeparateChecks(t *testing.T) {
	project := t.TempDir()
	path := loopInput(t, almaInput(t, strings.Replace(almaPage, "TOOLS", almaCheck, 1), project))
	out := runGuided(t, "h", "1", path, project, "private-X", "READ", "e", "q")
	if !strings.Contains(out, "Strictly verified 1") || !strings.Contains(out, "Check 2/2") || !strings.Contains(out, "make check") || strings.Contains(out, "no_prior_receipt") {
		t.Fatal("strict check hidden behind separate review")
	}
}

func TestLearnFirstThreadConsent(t *testing.T) {
	for _, line := range []string{"", "yes", "q"} {
		out := runGuided(t, "h", "1", "@alma", t.TempDir(), "private-thread", line, "q")
		if !strings.Contains(out, "READ to fetch this thread") || strings.Contains(out, "Project tools") || strings.Contains(out, "Alma unavailable") {
			t.Fatal("thread fetch must require explicit consent")
		}
	}
	out := runGuided(t, "h", "1", "@alma", t.TempDir(), "--help", "q")
	if !strings.Contains(out, "Invalid thread ID") || strings.Contains(out, "READ to fetch") {
		t.Fatal("invalid thread argument")
	}
}

func TestLearnFirstPages(t *testing.T) {
	for _, mode := range []string{"complete", "wrong-thread", "missing", "drift", "offset", "truncated", "cancelled"} {
		pages := fictionalAlmaPages(t)
		calls := 0
		ctx, cancel := context.WithCancel(t.Context())
		switch mode {
		case "wrong-thread":
			pages[0]["messages"].([]any)[2].(map[string]any)["threadId"] = "wrong"
		case "missing":
			pages[0]["missingMessageIds"] = []string{"lost"}
		case "drift":
			pages[1]["total"] = 102
		case "offset":
			pages[0]["nextOffset"] = 99
		case "truncated":
			pages[0]["sourceTextTruncated"] = true
		case "cancelled":
			cancel()
		}
		data := selectedThread(ctx, "private-X", func(_ context.Context, id string, offset, budget int) []byte {
			if id != "private-X" || offset != calls*100 || calls >= 2 || calls == 1 && budget >= 32<<20 {
				t.Fatal("bad continuation")
			}
			b, _ := json.Marshal(pages[calls])
			calls++
			return b
		})
		cancel()
		if mode == "complete" {
			messages, n := almaPages([][]byte{data})
			if calls != 2 || len(messages) != 101 || n != 2 {
				t.Fatal("missing rows")
			}
		} else if data != nil || mode == "cancelled" && calls != 0 || mode != "drift" && calls > 1 {
			t.Fatal(mode, calls)
		}
	}
}

func TestLearnFirstAssessAnchor(t *testing.T) {
	home := filepath.Join(t.TempDir(), "empty")
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	out := runGuided(t, "p", "1", learnGuide, "guide", "", "1", loopInput(t, body), project, "READ", "t", "private-study", "demo-1", "1", "q")
	if !strings.Contains(out, "[t] Assess guide #1 L17") || !strings.Contains(out, "Relevant to the project?") || strings.Contains(out, "Line number of a supporting") || strings.Contains(out, "Not completed") {
		t.Error("re-entered source or line")
	}
	out = runGuided(t, "h", "d", "t", "q")
	if strings.Contains(out, "[t] Assess") || strings.Contains(out, "Project/practice alias") {
		t.Error("fictional discovery entered live assessment")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("unexpected state")
	}
}

func TestLearnFirstManualReviewHint(t *testing.T) {
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	out := runGuided(t, "h", "2", learnGuide, "a", "2", "1", path, project, "q")
	if !strings.Contains(out, "Recurring difference for review") || strings.Count(out, "Guide file path") != 1 {
		t.Error("after selecting a guide and observing another source the user still had to reselect materials")
	}
}

func TestLearnFirstNoGuide(t *testing.T) {
	out := runGuided(t, "h", "2", loopInput(t, "# Notes\n\nGood luck."), "q")
	if !strings.Contains(out, "explicit practice") {
		t.Error("empty handbook needs a next step")
	}
}

func TestLearnFirstReuse(t *testing.T) {
	project, body := discoveryInput(t)
	out := runGuided(t, "p", "1", learnGuide, "guide", "", "1", loopInput(t, body), project, "READ", "3", "private-track", "", "demo-1", "17", "1", "q")
	if !strings.Contains(out, "Relevant to the project?") || strings.Contains(out, "Not completed") {
		t.Fatal("guide cannot be reused")
	}
}
