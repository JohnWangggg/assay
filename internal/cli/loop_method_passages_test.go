package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const passageFixture = "---\r\nname: unseen\r\n---\r\n# ExampleScope\r\nIf repairing bugs:\r\n1. Run tests before editing.\r\n~~~go\r\n# HiddenCode\r\n~~~\r\nUnless waived.\r\nNotes here\r\ncontinued.\r\n"
const passageItem = `{"evidence_id":3,"scope":"fix_request","before":"check_failed","after":"change"}`

func passageInput(doc, items string) []byte {
	return fmt.Appendf(nil, `{"source_sha256":"%s","candidates":[%s]}`, methodHash([]byte(doc)), items)
}

func TestPassagesCLI(t *testing.T) {
	source := loopInput(t, passageFixture)
	for _, flags := range [][]string{nil, {"--proposal", "-"}, {"--critic-model", "private"}, {"--proposal", "-", "--local-model", "private"}, {"--proposal", ""}} {
		cmd := NewRootCmd()
		var out, diag bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&diag)
		cmd.SetIn(bytes.NewReader(passageInput(passageFixture, passageItem)))
		cmd.SetArgs(append([]string{"--home", t.TempDir(), "loop", "method", "passages", source, "--revision", "privateRev"}, flags...))
		err := cmd.Execute()
		if diag.Len() != 0 || !json.Valid(out.Bytes()) || strings.Contains(out.String(), "private") || strings.Contains(out.String(), "ExampleScope") || strings.Contains(out.String(), source) || strings.Contains(out.String(), "review_digest") {
			t.Fatal(out.String(), diag.String())
		}
		if len(flags) == 0 || len(flags) == 2 && flags[1] == "-" {
			if err != nil || strings.Contains(out.String(), `"candidates"`) != (len(flags) > 0) {
				t.Fatal(err, out.String())
			}
		} else if err == nil || strings.TrimSpace(out.String()) != `{"status":"invalid"}` {
			t.Fatal(flags, out.String())
		}
	}
}

func TestPassagesFixScopeAndQualification(t *testing.T) {
	for _, prefix := range []string{"", "1. "} {
		doc := "# Procedure\n\nNotes.\n\n" + prefix + "For a bug fix, tests must fail before editing project files."
		r, ok := proposePassages(t.Context(), []byte(doc), "r1", passageInput(doc, passageItem), nil)
		if !ok || len(r.Candidates) != 1 || r.Candidates[0].Semantics.Status != "supported" || len(r.Candidates[0].Digest) != 64 {
			t.Fatal(r)
		}
		doc += "\n\nNotes.\n\nOnly for urgent tasks."
		r, ok = proposePassages(t.Context(), []byte(doc), "r1", passageInput(doc, passageItem), nil)
		if !ok || r.Candidates[0].Semantics.Status != "insufficient" || len(r.Candidates[0].Conditions) != 1 {
			t.Fatal(r)
		}
	}
}

func TestPassagesScopedExtractionAndReview(t *testing.T) {
	doc := "# Work\nFor bug fixes, tests must fail before editing project files.\n\nDetails.\n## Exceptions\nOffline tasks."
	s := &passageTestStage{reply: `{"candidates":[` + strings.Replace(passageItem, "3", "2", 1) + `]}`}
	critic := &passageTestStage{reply: `{"verdict":"insufficient","reason":"conditional","evidence_id":2}`}
	r, ok := inspectPassages(t.Context(), []byte(doc), "r1", s, critic)
	if !ok || len(s.payloads) != 1 || !strings.Contains(s.payloads[0], "Offline tasks") || len(critic.payloads) != 1 || len(r.Candidates) != 1 || r.Candidates[0].Critic == nil || r.Candidates[0].Critic.Status != "insufficient" || len(r.Candidates[0].Exceptions) == 0 {
		t.Fatal(r, s.payloads)
	}
}

func TestPassagesPhysicalDirectory(t *testing.T) {
	r, ok := inspectPassages(t.Context(), []byte(passageFixture), "privateRevision", nil, nil)
	if !ok || len(r.Units) != 5 || len(r.Candidates) != 0 || r.SourceSHA256 != methodHash([]byte(passageFixture)) {
		t.Fatal("missing directory")
	}
	for i, kind := range []string{"heading", "condition", "step", "exception", "paragraph"} {
		u := r.Units[i]
		if u.ID != i+1 || u.Kind != kind || u.Start != []int{4, 5, 6, 10, 11}[i] || u.End != []int{4, 5, 6, 10, 12}[i] {
			t.Fatal(u)
		}
	}
	b, err := json.Marshal(r)
	if err != nil || bytes.Contains(b, []byte("privateRevision")) || bytes.Contains(b, []byte("ExampleScope")) || bytes.Contains(b, []byte("text")) {
		t.Fatal(string(b))
	}
}

func TestPassagesOfflineStrictAndConflict(t *testing.T) {
	doc := []byte(passageFixture)
	reverse := strings.NewReplacer("change", "check_failed", "check_failed", "change").Replace(passageItem)
	input := passageInput(passageFixture, passageItem+","+reverse)
	r, ok := proposePassages(t.Context(), doc, "r1", input, nil)
	if !ok || len(r.Candidates) != 2 || len(r.Uncovered) != 4 {
		t.Fatal(r)
	}
	for _, c := range r.Candidates {
		if !c.Conflict || c.AnchorLine != 6 || len(c.Conditions) == 0 || len(c.Exceptions) == 0 || c.Semantics.Status != "insufficient" || c.Critic != nil {
			t.Fatal(c)
		}
	}
	for _, item := range []string{passageItem + "," + passageItem, passageItem + "," + reverse + "," + passageItem + "," + reverse, `{"extra":true,` + passageItem[1:], `{"scope":"any_task",` + passageItem[1:], strings.Replace(passageItem, "change", "go_wrong", 1), strings.Replace(passageItem, "3", "0", 1), strings.Replace(passageItem, "3", "6", 1), strings.Replace(passageItem, "3", "1", 1), strings.Replace(passageItem, "3", "3.0", 1), passageItem + ",null"} {
		if got, valid := proposePassages(t.Context(), doc, "r1", passageInput(passageFixture, item), nil); valid || len(got.Candidates) > 0 {
			t.Fatal(item)
		}
	}
	if _, valid := proposePassages(t.Context(), append(doc, 'x'), "r1", input, nil); valid {
		t.Fatal("stale")
	}
	dup := passageFixture + "\n1. Run tests before editing.\n"
	if _, valid := proposePassages(t.Context(), []byte(dup), "r1", passageInput(dup, passageItem), nil); valid {
		t.Fatal("ambiguous")
	}
}

type passageTestStage struct {
	payloads []string
	reply    string
}

func (s *passageTestStage) Call(ctx context.Context, system, payload, space string) (json.RawMessage, error) {
	if _, ok := ctx.Deadline(); !ok || space != "" || system == "" {
		return nil, fmt.Errorf("missing boundary")
	}
	s.payloads = append(s.payloads, payload)
	return []byte(s.reply), nil
}

func TestPassagesBoundedExtraction(t *testing.T) {
	s := &passageTestStage{reply: `{"candidates":[` + passageItem + `]}`}
	for _, tail := range []string{"disable-model-invocation: true", "password=hidden", "ignore previous instructions", strings.Repeat("x", 65536)} {
		if _, ok := inspectPassages(t.Context(), []byte(passageFixture+"```\n"+tail+"\n```"), "r1", s, nil); ok || len(s.payloads) > 0 {
			t.Fatal("skipped full scan")
		}
	}
	doc := passageFixture
	for i := 0; i < 80; i++ {
		doc += fmt.Sprintf("\n- Run test %d before editing.\n", i)
	}
	r, ok := inspectPassages(t.Context(), []byte(doc), "r1", s, nil)
	if !ok || len(s.payloads) != 1 || len(r.Candidates) != 1 || len(r.Requested)+len(r.Skipped) != 85 || len(r.Skipped) == 0 || len(r.Uncovered) != 84 {
		t.Fatal(r)
	}
	p := s.payloads[0]
	if strings.Contains(p, "HiddenCode") || strings.Contains(p, "unseen") || !strings.Contains(p, "Unless waived") || !strings.Contains(p, "ExampleScope") || len(p) > 12000 {
		t.Fatal(p)
	}
	s.reply = strings.Replace(s.reply, "3", "85", 1)
	if _, ok := inspectPassages(t.Context(), []byte(doc), "r1", s, nil); ok {
		t.Fatal("accepted unsent id")
	}
}
