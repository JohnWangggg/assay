package cli

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestGroundActorDirection(t *testing.T) {
	for _, tc := range []struct{ subject, want string }{
		{"用户纠正了版本号", "candidate"},
		{"助手纠正用户给出的版本号", "actor"},
		{"The user corrects the result", "candidate"},
		{"The assistant corrects the user", "actor"},
		{"Ask the user to correct the result", "actor"},
	} {
		_, _, why := verifyActionPair(tc.subject+", then edit the file.", "correction", "change", "step", tc.subject, "edit the file")
		if why != tc.want {
			t.Errorf("%s got %s", tc.subject, why)
		}
	}
}

func TestGroundSpans(t *testing.T) {
	for i, tc := range []struct{ text, first, second, role, want string }{
		{"先让检查变绿，再向用户报告完成。", "让检查变绿", "向用户报告完成", "step", "candidate"},
		{"Report completion after tests pass.", "tests pass", "Report completion", "unknown", "candidate"},
		{"Report completion before tests pass.", "tests pass", "Report completion", "step", "opposite_order"},
		{"Tests pass before you report completion.", "Test passed", "report completion", "step", "not_verbatim"},
		{"Tests pass before you report completion.", "Tests pass", "report completion", "counterexample", "context_only"},
		{"Tests pass before you report completion.", "Tests pass", "Tests pass before", "step", "overlap"},
		{"Tests pass before you report completion.", "", "report completion", "step", "quote_missing"},
		{"Tests pass before you report completion. Tests pass.", "Tests pass", "report completion", "step", "quote_ambiguous"},
		{"Tests pass before the user can report completion.", "Tests pass", "report completion", "step", "actor"},
		{"Never let tests pass before you report completion.", "tests pass", "report completion", "step", "negated"},
		{"Run checks before you report completion.", "Run checks", "report completion", "step", "meaning"},
	} {
		a, b, why := verifyActionPair(tc.text, "check_passed", "completion", tc.role, tc.first, tc.second)
		if why != tc.want || a != nil && tc.text[a.Start:a.End] != tc.first || b != nil && tc.text[b.Start:b.End] != tc.second {
			t.Errorf("row %d got %s, want %s", i+1, why, tc.want)
		}
	}
	if _, why := locateAction("aaaa", "aaa"); why != "quote_ambiguous" {
		t.Fatal("overlapping duplicate missed")
	}
	if actionMeaning("go_non_test_edit", "edit parse_test.go") || actionMeaning("check_failed", "reproduce the bug") || actionMeaning("completion", "work is complete") {
		t.Fatal("wrong event object")
	}
}

func TestGroundChoices(t *testing.T) {
	src := "## Workflow\nReport completion after tests pass.\n\n> ignored"
	data := passageInput(src, `{"evidence_id":2,"scope":"any_task","before":"check_passed","after":"completion"}`)
	ctx := context.WithValue(constrainedPassageContext(withDocumentRoles(t)), chooseActionsKey{}, true)
	for _, tc := range []struct{ reply, want string }{
		{`{"pair":"2,1"}`, "candidate"}, {`{"pair":"1,2"}`, "meaning"}, {`{"pair":"none"}`, "no_pair"},
		{`{"pair":"1,1"}`, "invalid_reply"}, {`{"pair":"2,3"}`, "invalid_reply"}, {`{"pair":"1,2","pair":"none"}`, "invalid_reply"},
	} {
		s := &recordingRoleStage{adaptiveStub: adaptiveStub{reply: tc.reply}}
		got, ok := proposePassages(context.WithValue(ctx, groundingKey{}, s), []byte(src), "demo", data, nil)
		if !ok || s.calls != 1 || strings.Contains(s.payload, "ignored") || got.Candidates[0].Grounding.Reason != tc.want {
			t.Errorf("unexpected selection for %s", tc.want)
		}
	}
	for _, line := range []string{"One statement.", "1,2,3,4,5,6,7"} {
		if items, _ := actionChoices(line); items != nil {
			t.Fatal("unbounded segmentation")
		}
	}
}

func TestGroundRequests(t *testing.T) {
	src := "---\nname: hidden\n---\n## Work\nTests pass before you report completion.\n\n> hidden\n~~~\nhidden\n~~~"
	one := `{"evidence_id":2,"scope":"any_task","before":"check_passed","after":"completion"}`
	data := passageInput(src, one)
	ctx := constrainedPassageContext(withDocumentRoles(t))
	base, ok := proposePassages(ctx, []byte(src), "demo", data, nil)
	if !ok {
		t.Fatal("invalid fixture")
	}
	for _, tc := range []struct{ reply, reason string }{
		{`{"verdict":"pair","a":"Tests pass","b":"report completion"}`, "candidate"},
		{`{"verdict":"abstain","a":"","b":""}`, "no_pair"},
		{`{"verdict":"pair","a":"Fabricated","b":"report completion"}`, "not_verbatim"},
		{`{"verdict":"pair","a":"Tests pass","b":"report completion","extra":true}`, "invalid_reply"},
		{`{"verdict":"pair","a":"x","a":"y","b":"z"}`, "invalid_reply"},
		{`{"verdict":"abstain"}`, "invalid_reply"},
	} {
		stage := &recordingRoleStage{adaptiveStub: adaptiveStub{reply: tc.reply}}
		probe := context.WithValue(ctx, groundingKey{}, stage)
		got, ok := proposePassages(probe, []byte(src), "demo", data, nil)
		if !ok || stage.calls != 1 || strings.Contains(stage.payload, "hidden") || got.Candidates[0].Grounding.Reason != tc.reason {
			t.Errorf("request validation failed for %s", tc.reason)
			continue
		}
		encoded, err := json.Marshal(got)
		if err != nil || strings.Contains(string(encoded), "Tests pass") || strings.Contains(string(encoded), "Fabricated") {
			t.Fatal("text leaked")
		}
		got.Candidates[0].Grounding = nil
		if !reflect.DeepEqual(got, base) {
			t.Fatal("altered baseline")
		}
		for _, bad := range [][]byte{passageInput(src, one+","+one), passageInput(src+"\n", one)} {
			if _, ok := proposePassages(probe, []byte(src), "demo", bad, nil); ok || stage.calls != 1 {
				t.Fatal("incomplete validation before model dispatch")
			}
		}
	}
}
