package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

const assessExample = `{
 "review_digest":"private-digest","project":"private-project","change_id":"private-change",
 "baseline":{"start":"2026-01-01","end":"2026-01-14"},
 "trial":{"start":"2026-01-15","end":"2026-01-28"},"follow_up_days":7,
 "tasks":[
 {"id":"private-a","phase":"baseline","eligibility":"eligible","shown":"unknown","observed":"unknown","rework":"yes"},
 {"id":"b","phase":"trial","eligibility":"eligible","shown":"no","observed":"unknown","rework":"yes","extra_minutes":0},
 {"id":"b","phase":"trial","eligibility":"eligible","shown":"no","observed":"unknown","rework":"yes","extra_minutes":0},
 {"id":"c","phase":"trial","eligibility":"eligible","shown":"yes","observed":"observed","rework":"no","corrections":0,"extra_minutes":5},
 {"id":"d","phase":"trial","eligibility":"eligible","shown":"unknown","observed":"reversed","rework":"pending"},
 {"id":"e","phase":"trial","eligibility":"eligible","shown":"no","observed":"unknown","rework":"missing"},
 {"id":"f","phase":"trial","eligibility":"excluded","reason":"private planned rename"}]
}`

func TestAssessWholeCohort(t *testing.T) {
	r, err := assessSheet([]byte(assessExample), "private-digest")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(r)
	var out map[string]any
	if err != nil || json.Unmarshal(data, &out) != nil || out["user_decision"] != "pending" || out["rework_rate_trial_minus_baseline"] != -0.5 {
		t.Fatal(string(data), err)
	}
	trial := out["trial"].(map[string]any)
	for key, want := range map[string]float64{"screened": 5, "duplicates": 1, "eligible": 4, "shown_known": 3, "observable": 2, "correct": 1, "mature": 2, "pending": 1, "missing": 1, "rework_rate": .5, "worst_case_rate": .75, "timed": 2, "median_extra_minutes": 2.5, "corrections_observed": 1, "corrections": 0} {
		if trial[key] != want {
			t.Errorf("%s: %v", key, trial)
		}
	}
	for _, secret := range []string{"private", "pre_fix_failure"} {
		if strings.Contains(string(data)+r.text(), secret) {
			t.Fatal(secret)
		}
	}
}

func TestAssessUserChoiceWithIncompleteEvidence(t *testing.T) {
	body := strings.Replace(assessExample, `"rework":"yes"`, `"rework":"missing"`, 1)
	for _, choice := range []string{"keep", "adapt", "retire", "pending"} {
		sheet := strings.Replace(body, `{`, `{"decision":"`+choice+`","decision_reason":"private-review",`, 1)
		r, err := assessSheet([]byte(sheet), "private-digest")
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(r)
		var out map[string]any
		if err != nil || json.Unmarshal(data, &out) != nil || out["user_decision"] != choice || strings.Contains(string(data)+r.text(), "private") || !strings.Contains(r.text(), "unknown") {
			t.Fatal(string(data), err)
		}
		if v, ok := out["rework_rate_trial_minus_baseline"]; !ok || v != nil || r.Baseline.Median != nil || r.Baseline.Corrections != nil {
			t.Fatal(string(data))
		}
	}
}

func TestAssessRejectsAmbiguity(t *testing.T) {
	for _, edit := range [][2]string{
		{"private-digest", "other"}, {"private-project", " "}, {"private-change", ""},
		{"2026-01-15", "2026-01-14"}, {"2026-01-28", "2026-02-30"}, {`"follow_up_days":7`, `"follow_up_days":0`},
		{`"id":"b"`, `"id":"private-a"`}, {`"extra_minutes":0`, `"extra_minutes":1`},
		{"private planned rename", " "}, {`"observed":"unknown"`, `"observed":"no"`}, {"observed", "pre_fix_failure"},
		{"project", "Project"}, {`{`, `{"project":"other",`}, {`{`, `{"decision":"auto",`},
		{`{`, `{"decision":"keep",`}, {`{`, `{"decision":"retire","decision_reason":" ",`},
		{`{`, `{"decision":"",`}, {`{`, `{"decision":null,`}, {`]`, `]} {"x":[0]`},
	} {
		body := strings.Replace(assessExample, edit[0], edit[1], 1)
		if _, err := assessSheet([]byte(body), "private-digest"); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("edit %v: %v", edit, err)
		}
	}
}

func TestAssessReviewedBinding(t *testing.T) {
	const source = "# Testing\nWatch it fail before editing.\n"
	r := methodRule{Version: "v1", SourceSHA256: methodHash([]byte(source)), Revision: "r1", Anchor: "Watch it fail", Rationale: "Confirm regression", Scope: "fix_request", Before: "check_failed", After: "change", Review: "reviewed"}
	r.ReviewDigest = r.digest()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	rule := string(data)
	sheet := strings.Replace(assessExample, "private-digest", r.ReviewDigest, 1)
	for _, tc := range []struct {
		body, rule, doc string
		code            int
	}{
		{sheet, rule, source, 0},
		{assessExample, rule, source, 2},
		{sheet, strings.Replace(rule, "reviewed", "draft", 1), source, 2},
		{sheet, rule, source + "changed", 2},
	} {
		cmd := newAssessCmd()
		var out, diag bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&diag)
		cmd.SetArgs([]string{loopInput(t, tc.body), "--rule", loopInput(t, tc.rule), "--method-source", loopInput(t, tc.doc), "--json"})
		err := cmd.Execute()
		if (err == nil) != (tc.code == 0) || (err != nil && exitCode(err) != tc.code) || !json.Valid(out.Bytes()) || (tc.code == 0 && !strings.Contains(out.String(), `"user_decision":"pending"`)) {
			t.Fatal(out.String(), err)
		}
		for _, s := range []string{"private", r.ReviewDigest, r.Anchor, r.Rationale} {
			if strings.Contains(out.String()+diag.String()+fmt.Sprint(err), s) {
				t.Fatal("leaked input")
			}
		}
	}
}

func TestAssessRefusal(t *testing.T) {
	path := loopInput(t, assessExample)
	for _, args := range [][]string{{"--json"}, {"--json", "--private-option"}, {"--json", path, "--rule"}, {path, "--rule", path, "--method-source", path, "--json"}} {
		cmd := newAssessCmd()
		var out, diag bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&diag)
		cmd.SetArgs(args)
		err := cmd.Execute()
		var doc map[string]string
		if exitCode(err) != 2 || json.Unmarshal(out.Bytes(), &doc) != nil || doc["error"] != "invalid_input" || strings.Contains(out.String()+diag.String()+fmt.Sprint(err), "private") {
			t.Fatal(out.String(), diag.String(), err)
		}
	}
}
