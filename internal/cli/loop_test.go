package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const loopSheet = `{"change_id":"private-v1","source":"superpowers","revision":"private","method":"red first","local_difference":"edit first","scope":"private","baseline":{"start":"2026-01-01","end":"2026-01-14"},"trial":{"start":"2026-01-15","end":"2026-01-28"},"follow_up_days":7,"tasks":[%s]}`
const loopRow = `{"id":"private-a","phase":"trial","eligibility":"eligible","shown":"no","pre_fix_failure":"unknown","rework":"yes","corrections":2,"extra_minutes":0}`

func loopInput(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "private.json")
	if err := os.WriteFile(p, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoopWholeCohort(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	rows := []string{loopRow, loopRow,
		`{"id":"b","phase":"trial","eligibility":"eligible","shown":"yes","pre_fix_failure":"yes","rework":"no","corrections":0,"extra_minutes":9}`,
		`{"id":"c","phase":"trial","eligibility":"eligible","shown":"unknown","pre_fix_failure":"no","rework":"pending"}`,
		`{"id":"d","phase":"trial","eligibility":"eligible","shown":"yes","pre_fix_failure":"unknown","rework":"missing"}`,
		`{"id":"e","phase":"trial","eligibility":"excluded","reason":"stale assertion after planned UI rename"}`,
		`{"id":"f","phase":"trial","eligibility":"unknown","reason":"private"}`,
		`{"id":"g","phase":"baseline","eligibility":"eligible","shown":"unknown","pre_fix_failure":"unknown","rework":"missing"}`}
	body := fmt.Sprintf(loopSheet, strings.Join(rows, ","))
	p := loopInput(t, body)
	out, diag, err := run(t, "loop", "score", p, "--json")
	var report map[string]map[string]any
	if err != nil || diag != "" || json.Unmarshal([]byte(out), &report) != nil || strings.Contains(out, "private") {
		t.Fatalf("%s %s %v", out, diag, err)
	}
	for key, want := range map[string]float64{"screened": 6, "eligible": 4, "excluded": 1, "unknown_eligibility": 1, "shown": 2, "shown_known": 3, "observable": 2, "correct": 1, "mature": 2, "rework": 1, "pending": 1, "missing": 1, "rework_rate": .5, "worst_case_rate": .75, "corrections": 2, "corrections_observed": 2, "timed": 2, "median_extra_minutes": 4.5, "duplicates": 1} {
		if report["trial"][key] != want {
			t.Errorf("%s want %v: %s", key, want, out)
		}
	}
	for _, key := range []string{"rework_rate", "correct_rate", "median_extra_minutes", "corrections"} {
		if v, ok := report["baseline"][key]; !ok || v != nil {
			t.Errorf("expected unknown %s: %s", key, out)
		}
	}
	text, diag, err := run(t, "loop", "score", p)
	if err != nil || diag != "" || !strings.Contains(text, "unknown") || !strings.Contains(text, "3/4") || strings.Contains(text, "private") {
		t.Fatal(text, diag, err)
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("home created")
	}
	if got, err := os.ReadFile(p); err != nil || string(got) != body {
		t.Fatal("input changed")
	}
}

func TestLoopRejectsWithoutEcho(t *testing.T) {
	valid := fmt.Sprintf(loopSheet, loopRow)
	for i, body := range []string{"", valid + "{}", fmt.Sprintf(loopSheet, ""), fmt.Sprintf(loopSheet, loopRow+","+strings.Replace(loopRow, "trial", "baseline", 1)), strings.Replace(valid, "private-v1", " ", 1), strings.Replace(valid, "2026-01-15", "2026-01-14", 1), strings.Replace(valid, `"shown"`, `"shown":"yes","shown"`, 1), strings.Replace(valid, `"shown"`, `"private"`, 1), strings.Replace(valid, `"yes"`, `"private"`, 1), strings.Replace(valid, `"no"`, `null`, 1), strings.Replace(valid, `minutes":0`, `minutes":-1`, 1), strings.Replace(valid, "eligible", "excluded", 1)} {
		out, diag, err := run(t, "loop", "score", loopInput(t, body), "--json")
		if exitStatus(io.Discard, err) != 2 || !json.Valid([]byte(out)) || strings.Contains(fmt.Sprint(out, diag, err), "private") {
			t.Fatalf("case %d: %s %s %v", i, out, diag, err)
		}
	}
}

func TestLoopNoEligibleTasks(t *testing.T) {
	body := fmt.Sprintf(loopSheet, `{"id":"a","phase":"trial","eligibility":"excluded","reason":"planned rename"}`)
	out, _, err := run(t, "loop", "score", loopInput(t, body), "--json")
	var report map[string]map[string]any
	if err != nil || json.Unmarshal([]byte(out), &report) != nil || report["trial"]["eligible_rate"] != float64(0) || report["baseline"]["eligible_rate"] != nil {
		t.Fatal(out, err)
	}
	for _, phase := range []string{"baseline", "trial"} {
		for _, key := range []string{"exposure_coverage", "order_coverage", "outcome_coverage", "worst_case_rate"} {
			if v, ok := report[phase][key]; !ok || v != nil {
				t.Errorf("want unknown %s.%s: %s", phase, key, out)
			}
		}
	}
}

func TestLoopTemplate(t *testing.T) {
	sample, diag, err := run(t, "loop", "template")
	if err != nil || diag != "" || !json.Valid([]byte(sample)) {
		t.Fatal(sample, diag, err)
	}
	out, _, err := run(t, "loop", "score", "--json", loopInput(t, sample))
	if err != nil || !json.Valid([]byte(out)) {
		t.Fatal(out, err)
	}
	for _, lang := range []string{"zh", "en"} {
		if !strings.Contains(readRepoFile(t, "docs/reference."+lang+".md"), sample) {
			t.Error("missing runnable template", lang)
		}
	}
}
