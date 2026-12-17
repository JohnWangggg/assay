package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func independenceArgs(project string) []string {
	return []string{"--source", "alma", "--episodes", "--thread", "example", "--project", filepath.Join(project, "app"), "--workspace", project, "--review-skill", "sample-practice", "--skill-file", filepath.Join(project, "sample-practice", "SKILL.md"), "--independent", "--json", "-"}
}
func independentFixture(t *testing.T, project string) string {
	t.Helper()
	data := observationForProject(t, string(readObservation("../../docs/examples/skill-evidence.json", methodLimit)), project)
	if filepath.Separator != '/' {
		data = strings.ReplaceAll(data, "/app/", `\\app\\`)
		data = strings.ReplaceAll(data, "/app\"", `\\app"`)
		data = strings.ReplaceAll(data, "/sample-practice/SKILL.md", `\\sample-practice\\SKILL.md`)
	}
	return data
}
func TestIndependentNoSilentPromotion(t *testing.T) {
	home := filepath.Join(t.TempDir(), "empty")
	t.Setenv("ASSAY_HOME", home)
	project := t.TempDir()
	body := independentFixture(t, project)
	out, c, _ := memCommand(t, body, independenceArgs(project)...)
	if c != 0 {
		t.Fatalf("independent review refused, exit %d", c)
	}
	for _, want := range []string{`"independent_review":`, `"status":"needs_review"`, `"screened":3`, `"independent":0`, `"direct":1`, `"read_only":1`, `"unverified":1`, `"internalization":"unknown"`} {
		if !strings.Contains(out, want) {
			t.Error("missing", want)
		}
	}
	if strings.Contains(out, project) || strings.Contains(out, "sample-practice") {
		t.Fatal("material disclosed")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("wrote state")
	}
}
func TestIndependentNoRepair(t *testing.T) {
	out, c, _ := almaCommand(t, strings.Replace(almaPage, "TOOLS", pilotTool+","+almaEdit, 1), append(almaArgs(), "--review-skill", "test-driven-development", "--independent")...)
	if c != 0 || !strings.Contains(out, `"status":"no_opportunity"`) || !strings.Contains(out, `"independent":0`) {
		t.Fatal("missing denominator mistaken for success")
	}
}
func TestIndependentGuide(t *testing.T) {
	p := t.TempDir()
	file := loopInput(t, independentFixture(t, p))
	out := runGuided(t, "h", "1", file, filepath.Join(p, "app"), "example", "READ", "k", "sample-practice", filepath.Join(p, "sample-practice", "SKILL.md"), "", "READ", "v", "", "q")
	if !strings.Contains(out, "Independent practice") || !strings.Contains(out, "Unverified 1") || strings.Contains(out, "Not completed") {
		t.Fatal("no independent review in the skill view")
	}
}
func independentLabels(t *testing.T, items []practiceOpportunity, hash string, edit func(*independentSheet)) string {
	t.Helper()
	s := independentSheet{Version: "v1", Digest: hash, Minimum: 3, Days: 2}
	for i, v := range items {
		s.Rows = append(s.Rows, independentRow{Request: v.Request, Case: fmt.Sprintf("case-%d", i), Eligible: "yes", Comparable: "yes", Risk: "ordinary", Exception: "no", Injected: "no", Reminded: "no"})
	}
	if edit != nil {
		edit(&s)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return loopInput(t, string(b))
}

func TestIndependentReviewed(t *testing.T) {
	hash := learnHash("chosen")
	for _, tc := range []struct {
		name, status string
		want         int
	}{
		{"clean", "repeated_observation", 3}, {"one-day", "insufficient_sample", 3}, {"prior", "incomplete", 2}, {"prompt", "incomplete", 0}, {"injected", "incomplete", 0}, {"exposure-unknown", "incomplete", 2}, {"excluded", "insufficient_sample", 2}, {"risk", "retain_high_risk", 2}, {"exception", "check_exceptions", 2}, {"reverse", "counterexample", 2}, {"order", "incomplete", 2}, {"insufficient", "insufficient_sample", 3}, {"different", "incomplete", 2}, {"blocked", "incomplete", 2}, {"read", "insufficient_sample", 2}, {"invoked", "insufficient_sample", 2}} {
		t.Run(tc.name, func(t *testing.T) {
			items := []practiceOpportunity{}
			for j := 0; j < 3; j++ {
				items = append(items, practiceOpportunity{Request: j*2 + 1, Order: "fail_first", Day: fmt.Sprint(j / 2), Group: "unverified"})
			}
			file := independentLabels(t, items, hash, func(s *independentSheet) {
				r := &s.Rows[0]
				switch tc.name {
				case "one-day":
					items[2].Day = "0"
				case "prior":
					items[0].Prior = true
				case "prompt":
					r.Reminded = "yes"
				case "injected":
					r.Injected = "yes"
				case "exposure-unknown":
					r.Injected = "unknown"
				case "excluded":
					r.Eligible = "no"
				case "risk":
					r.Risk = "high"
				case "exception":
					r.Exception = "yes"
				case "reverse":
					items[0].Order = "edit_first"
				case "order":
					items[0].Order = "unknown"
				case "insufficient":
					s.Minimum = 4
				case "different":
					r.Comparable = "no"
				case "blocked":
					items[0].Group = "unassigned"
				case "read":
					items[0].Group = "read_only"
				case "invoked":
					items[0].Group = "direct"
				}
			})
			r := assessIndependent(items, hash, true, file)
			if r == nil || r.Independent != tc.want || r.Status != tc.status || r.Internalization != "unknown" || r.Action != "keep_support" || r.Excluded+r.Unknown+r.High+r.Exceptions+r.Independent+r.Contrary+r.Prompted != r.Screened {
				t.Error(r)
			}
		})
	}
}

func TestIndependentCarryover(t *testing.T) {
	project := t.TempDir()
	body := independentFixture(t, project)
	args := independenceArgs(project)
	out, c, _ := memCommand(t, body, args...)
	var doc struct {
		Review independentReport `json:"independent_review"`
	}
	if c != 0 || json.Unmarshal([]byte(out), &doc) != nil {
		t.Fatal("preview")
	}
	file := independentLabels(t, doc.Review.Items, doc.Review.Digest, nil)
	out, c, _ = memCommand(t, body, append(args, "--practice-sheet", file)...)
	if c != 0 || !strings.Contains(out, `"independent":0`) || !strings.Contains(out, "possible_carryover") || strings.Contains(out, "case-0") {
		t.Fatal("labels overrode observed exposure")
	}
	for _, variant := range []string{strings.Replace(body, "sample 3", "different sample", 1), strings.Replace(body, "TestParse", "TestOther", 1)} {
		if _, c, _ := memCommand(t, variant, append(args, "--practice-sheet", file)...); c != 2 {
			t.Error("accepted stale evidence")
		}
	}
	for _, index := range []int{10, 12} {
		a := slices.Clone(args)
		if index == 10 {
			a[index] = "other"
			a[12] = filepath.Join(project, "other", "SKILL.md")
		} else {
			a[index] = filepath.Join(project, "different", "sample-practice", "SKILL.md")
		}
		if _, c, _ := memCommand(t, body, append(a, "--practice-sheet", file)...); c != 2 {
			t.Error("accepted wrong scope")
		}
	}
}

func TestIndependentConstraints(t *testing.T) {
	for _, flags := range [][]string{{"--independent"}, {"--practice-sheet", "x"}, {"--review-skill", "demo", "--independent", "--include-archived"}, {"--review-skill", "demo", "--independent", "--practice-sheet", "-"}, {"--review-skill", "demo", "--independent", "--practice-sheet", "x"}, {"--review-skill", "demo", "--independent=false"}} {
		if _, c, left := almaCommand(t, "unused", append(almaArgs(), flags...)...); c != 2 || left != 6 {
			t.Errorf("invalid scope read input: %v", flags)
		}
	}
}

func TestIndependentTemplate(t *testing.T) {
	project := t.TempDir()
	body := independentFixture(t, project)
	args := independenceArgs(project)
	out, c, _ := memCommand(t, body, append(args, "--practice-template")...)
	if c != 0 {
		t.Fatal("no template")
	}
	var s independentSheet
	if json.Unmarshal([]byte(out), &s) != nil || len(s.Rows) != 3 || s.Rows[2].Request != 5 || s.Rows[2].Injected != "unknown" || !learnDigest.MatchString(s.Digest) {
		t.Fatal("invalid template")
	}
	if _, c, _ := memCommand(t, body, append(args, "--practice-sheet", loopInput(t, out))...); c != 0 {
		t.Fatal("template cannot be reviewed")
	}
}

func independentRun(t *testing.T, variant string) independentReport {
	t.Helper()
	p := t.TempDir()
	var page map[string]any
	if err := json.Unmarshal([]byte(independentFixture(t, p)), &page); err != nil {
		t.Fatal(err)
	}
	rows := page["messages"].([]any)
	for n, x := range rows {
		row := x.(map[string]any)
		msg := row["message"].(map[string]any)
		parts := msg["parts"].([]any)
		j := n / 2
		if n%2 == 0 {
			if variant == "prompt" && n == 0 {
				parts[0].(map[string]any)["text"] = "Fix the parse bug using TDD"
			}
			if variant == "shift" && n == 0 {
				row["timestamp"] = "2025-12-31T23:59:59Z"
			}
			if variant == "different-days" && n >= 2 {
				row["timestamp"] = strings.Replace(row["timestamp"].(string), "01-01", "01-02", 1)
			}
			continue
		}
		if j < 2 {
			parts = parts[1:]
		}
		if variant == "different-days" && n >= 3 {
			row["timestamp"] = strings.Replace(row["timestamp"].(string), "01-01", "01-02", 1)
		}
		for _, q := range parts {
			part := q.(map[string]any)
			if part["type"] == "text" {
				continue
			}
			if variant == "different-days" && n >= 3 {
				part["executionStartedAt"] = part["executionStartedAt"].(float64) + 86400000
			}
			if variant != "duplicate" && part["type"] == "tool-Bash" {
				test := fmt.Sprintf("TestParse%d", j)
				part["input"].(map[string]any)["command"] = "go test -run " + test
				out := part["output"].(map[string]any)
				out["stdout"] = strings.ReplaceAll(out["stdout"].(string), "TestParse", test)
			}
		}
		msg["parts"] = parts
	}
	raw, _ := json.Marshal(page)
	args := independenceArgs(p)
	out, c, _ := memCommand(t, string(raw), args...)
	var doc struct {
		Review independentReport `json:"independent_review"`
	}
	if c != 0 || json.Unmarshal([]byte(out), &doc) != nil || len(doc.Review.Items) != 3 {
		t.Fatal("preview")
	}
	file := independentLabels(t, doc.Review.Items, doc.Review.Digest, nil)
	out, c, _ = memCommand(t, string(raw), append(args, "--practice-sheet", file)...)
	if c != 0 || json.Unmarshal([]byte(out), &doc) != nil {
		t.Fatal("review")
	}
	return doc.Review
}

func TestIndependentRealOrderControls(t *testing.T) {
	for _, v := range []struct {
		name        string
		count, days int
		status      string
	}{{"duplicate", 1, 1, "incomplete"}, {"shift", 3, 1, "insufficient_sample"}, {"different-days", 3, 2, "repeated_observation"}, {"prompt", 0, 0, "incomplete"}} {
		t.Run(v.name, func(t *testing.T) {
			r := independentRun(t, v.name)
			if r.Independent != v.count || r.Days != v.days || r.Status != v.status {
				t.Errorf("independent=%d days=%d status=%s", r.Independent, r.Days, r.Status)
			}
		})
	}
}

func TestIndependentExplanation(t *testing.T) {
	r := assessIndependent([]practiceOpportunity{{Request: 5, Group: "unverified", Prior: true, Order: "fail_first"}}, learnHash("case"), true, "")
	if !strings.Contains(r.text(true), "请求 5") || !strings.Contains(r.text(false), "Request 5") || !strings.Contains(r.text(false), "Prior context") {
		t.Error("missing carryover explanation")
	}
}

func TestIndependentReviewLimits(t *testing.T) {
	var items []practiceOpportunity
	for j := 0; j < 129; j++ {
		items = append(items, practiceOpportunity{Request: j + 1, Group: "unverified", Order: "fail_first", Day: "1"})
	}
	for _, n := range []int{20, 21, 128, 129} {
		r := assessIndependent(items[:n], learnHash(n), true, "")
		if r.Screened != n || len(r.Items) != min(n, 128) || r.Unknown != n || (r.Status == "too_many_requests") != (n > 128) {
			t.Errorf("bad summary at %d", n)
		}
	}
}

func TestIndependentUnknownAndProtection(t *testing.T) {
	h := learnHash(44)
	items := []practiceOpportunity{}
	for j := 1; j < 5; j++ {
		items = append(items, practiceOpportunity{Request: j, Group: "unverified", Order: "fail_first", Day: fmt.Sprint(j)})
	}
	for _, tc := range []struct{ title, want string }{{"high", "retain_high_risk"}, {"exception", "check_exceptions"}, {"unknown", "incomplete"}, {"earlier_edit", "counterexample"}} {
		t.Run(tc.title, func(t *testing.T) {
			cases := slices.Clone(items)
			file := independentLabels(t, cases, h, func(s *independentSheet) {
				switch tc.title {
				case "high":
					s.Rows[3].Risk = "high"
				case "exception":
					s.Rows[3].Exception = "yes"
				case "unknown":
					s.Rows[3].Comparable = "unknown"
				case "earlier_edit":
					cases[3].Order = "edit_first"
				}
			})
			r := assessIndependent(cases, h, true, file)
			if r.Independent != 3 || r.Status != tc.want || r.Action != "keep_support" {
				t.Error("unresolved review bypassed")
			}
		})
	}
}

func TestIndependentTemplateGuard(t *testing.T) {
	for _, flags := range [][]string{{"--practice-template"}, {"--review-skill", "demo", "--independent", "--practice-template"}, {"--practice-template=false"}, {"--review-skill", "demo", "--independent", "--skill-file", filepath.Join(t.TempDir(), "demo", "SKILL.md"), "--practice-sheet", "x", "--practice-template"}} {
		if _, c, left := almaCommand(t, "unused", append(almaArgs(), flags...)...); c != 2 || left != 6 {
			t.Error("invalid sheet flags")
		}
	}
}

func TestIndependentReasons(t *testing.T) {
	h := learnHash("reasons")
	items := []practiceOpportunity{{Request: 1, Group: "unverified", Order: "fail_first", Day: "1"}}
	for _, tc := range []struct{ field, reason, zh string }{{"injected", "injection_unknown", "自动注入"}, {"reminded", "reminder_unknown", "人工提醒"}, {"comparable", "comparability_unknown", "可比"}, {"exception", "exception_unknown", "例外"}, {"eligible", "eligibility_unknown", "适用"}, {"risk", "risk_unknown", "风险"}} {
		t.Run(tc.field, func(t *testing.T) {
			file := independentLabels(t, items, h, func(s *independentSheet) {
				r := &s.Rows[0]
				switch tc.field {
				case "injected":
					r.Injected = "unknown"
				case "reminded":
					r.Reminded = "unknown"
				case "comparable":
					r.Comparable = "unknown"
				case "exception":
					r.Exception = "unknown"
				case "eligible":
					r.Eligible = "unknown"
				case "risk":
					r.Risk = "unknown"
				}
			})
			r := assessIndependent(items, h, true, file)
			if r.Unknown != 1 || r.Items[0].Reason != tc.reason || !strings.Contains(r.text(true), "请求 1 · "+tc.zh) {
				t.Error("missing specific reason")
			}
		})
	}
}

func TestIndependentPublishedFixtures(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("Unix paths in published export")
	}
	root := "../../docs/examples/"
	args := independenceArgs("/demo")
	data := string(readObservation(root+"independent-practice.json", methodLimit))
	for _, tc := range []struct {
		name, status string
		count, days  int
	}{{"checked", "repeated_observation", 3, 2}, {"unknown", "incomplete", 2, 1}} {
		out, c, _ := memCommand(t, data, append(args, "--practice-sheet", root+"independent-"+tc.name+".json")...)
		var doc struct {
			R independentReport `json:"independent_review"`
		}
		if c != 0 || json.Unmarshal([]byte(out), &doc) != nil || doc.R.Status != tc.status || doc.R.Independent != tc.count || doc.R.Days != tc.days || doc.R.Internalization != "unknown" || doc.R.Action != "keep_support" {
			t.Error("published example drifted", tc.name)
		}
	}
}

func TestIndependentScopeIsTestFirst(t *testing.T) {
	project := t.TempDir()
	body := independentFixture(t, project)
	args := independenceArgs(project)
	for _, name := range []string{"golang-concurrency", "differential-review"} {
		args[10] = name
		args[12] = filepath.Join(project, name, "SKILL.md")
		out, c, _ := memCommand(t, body, args...)
		if c != 0 || !strings.Contains(out, `"status":"unsupported_practice"`) || !strings.Contains(out, `"independent":0`) {
			t.Error("cross-practice inference", name)
		}
		if _, c, _ := memCommand(t, body, append(args, "--practice-template")...); c != 2 {
			t.Error("generated an irrelevant sheet")
		}
	}
}

func TestIndependentLegacy(t *testing.T) {
	p := t.TempDir()
	body := independentFixture(t, p)
	args := independenceArgs(p)
	a, ca, _ := memCommand(t, body, args...)
	b, cb, _ := memCommand(t, body, append(args[:len(args)-3:len(args)-3], "--json", "-")...)
	var left, right map[string]json.RawMessage
	if ca != 0 || cb != 0 || json.Unmarshal([]byte(a), &left) != nil || json.Unmarshal([]byte(b), &right) != nil || left["independent_review"] == nil {
		t.Fatal("missing review")
	}
	delete(left, "independent_review")
	if learnHash(left) != learnHash(right) {
		t.Fatal("modified unrelated observation")
	}
}
