package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/retro"
)

func followFixture() retro.Report {
	return retro.Report{
		Mode: "retro", GeneratedAt: "2026-01-01T00:00:00Z", SpaceID: "private-space", UpstreamName: "private-pack",
		StructuralGaps: []retro.StructuralGap{{
			ID: "private-gap", BenchmarkName: "test-driven-development",
			BenchmarkAnchor: "NO PRODUCTION CODE WITHOUT A FAILING TEST FIRST",
			LocalHabit:      "private edits before regression", Contrast: "Run a failing regression before the fix",
			LocalCitations: []retro.EvidencePointer{{Kind: "thread", ID: "omp-private-a"}, {Kind: "thread", ID: "private-b"}},
		}},
		MaturePrinciples: []retro.MaturePrinciple{{LocalCitations: []retro.EvidencePointer{{Kind: "thread", ID: "claude-code-private-c"}}}},
	}
}

func followFile(t *testing.T, r retro.Report) string {
	t.Helper()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return loopInput(t, string(data))
}

func TestLoopFollowRefuses(t *testing.T) {
	project := t.TempDir()
	log := loopInput(t, observationForProject(t, observeDemo, project))
	file := followFile(t, followFixture())
	refuse := func(flags ...string) {
		t.Helper()
		out, diag, err := run(t, append([]string{"loop", "observe", log, "--project", project, "--json"}, flags...)...)
		if exitStatus(io.Discard, err) != 2 || strings.TrimSpace(out) != `{"error":"invalid_input"}` || strings.Contains(fmt.Sprint(diag, err), "private") {
			t.Fatalf("%v: %s %s %v", flags, out, diag, err)
		}
	}
	refuse("--retro", file)
	refuse("--gap", "1")
	refuse("--retro", file, "--gap")
	refuse("--source", "other")
	refuse("--space=")
	refuse("--source", "omp", "--space", "private")
	refuse("--source", "mem")
	for _, bad := range []string{"0", "-1", "2", "private", "0x1"} {
		refuse("--retro", file, "--gap", bad)
	}
	for _, bad := range []string{`{}`, `{"mode":"retro","mode":"retro"}`, `{} {}`} {
		refuse("--retro", loopInput(t, bad), "--gap", "1")
	}
	for _, change := range []func(*retro.Report, *retro.StructuralGap){
		func(r *retro.Report, g *retro.StructuralGap) { r.Mode = "single_step" },
		func(r *retro.Report, g *retro.StructuralGap) { r.Quiet = true },
		func(r *retro.Report, g *retro.StructuralGap) { r.GeneratedAt = "yesterday" },
		func(r *retro.Report, g *retro.StructuralGap) { g.LocalHabit = " " },
		func(r *retro.Report, g *retro.StructuralGap) { g.Contrast = "" },
		func(r *retro.Report, g *retro.StructuralGap) { g.BenchmarkName = "not-tdd" },
		func(r *retro.Report, g *retro.StructuralGap) { g.BenchmarkAnchor = "" },
		func(r *retro.Report, g *retro.StructuralGap) {
			g.BenchmarkAnchor, g.Contrast = "Write more tests", "Improve coverage"
		},
		func(r *retro.Report, g *retro.StructuralGap) { g.Contrast = "Write tests after the fix" },
		func(r *retro.Report, g *retro.StructuralGap) { g.Contrast = g.LocalHabit },
		func(r *retro.Report, g *retro.StructuralGap) { g.BenchmarkAnchor = "Do not test first" },
		func(r *retro.Report, g *retro.StructuralGap) { g.LocalCitations = g.LocalCitations[:1] },
		func(r *retro.Report, g *retro.StructuralGap) { g.LocalCitations[1].ID = "claude-code-private-a" },
		func(r *retro.Report, g *retro.StructuralGap) { g.LocalCitations[1].Kind = "fake" },
	} {
		r := followFixture()
		change(&r, &r.StructuralGaps[0])
		refuse("--retro", followFile(t, r), "--gap", "1")
	}
}

func TestLoopFollowUpstreamGap(t *testing.T) {
	r := followFixture()
	r.Mode = "triage"
	r.Triage = []retro.TriageEntry{{BenchmarkName: "test-driven-development", Bucket: "high_value_gap_pilot"}}
	check := func(want bool) {
		t.Helper()
		data, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if (readFollow(data, 1, observeOptions{}) != nil) != want {
			t.Fatalf("upstream structural gap accepted: want %t", want)
		}
	}
	check(true)
	r.UpstreamName = ""
	check(false)
	r.UpstreamName = "superpowers"
	r.StructuralGaps = nil
	check(false)
}

func TestLoopFollowOMP(t *testing.T) {
	project := t.TempDir()
	log := observationForProject(t, `{"type":"session","id":"private-new","cwd":"/demo"}
{"type":"message","id":"u","parentId":null,"timestamp":"2026-01-02T00:00:00Z","message":{"role":"user","content":[{"type":"text","text":"Fix the parser bug"}]}}`, project)
	r := followFixture()
	g := r.StructuralGaps[0]
	g.BenchmarkAnchor = "Write a failing reproducible test before writing production code."
	g.Contrast = "Local routine writes implementation first, whereas the benchmark requires a failing automated test up front."
	r.StructuralGaps = append(r.StructuralGaps, g)
	r.StructuralGaps[0].LocalCitations = []retro.EvidencePointer{{Kind: "thread", ID: "claude-code-private-new"}}
	out, diag, err := run(t, "loop", "observe", loopInput(t, log), "--project", project, "--source", "omp", "--retro", followFile(t, r), "--gap", "2", "--json")
	var report observationReport
	if err != nil || diag != "" || json.Unmarshal([]byte(out), &report) != nil || report.Follow == nil || report.Follow.Gap != 2 || report.Follow.Discovery != 1 || report.Follow.Later != 0 || report.Cases[0].Window != "discovery" {
		t.Fatal(out, diag, err)
	}
}

func TestLoopFollowMem(t *testing.T) {
	log := loopInput(t, `{"id":"omp-private-z","space_id":"private-space","messages":[{"role":"user","content":"Fix the parser bug","timestamp":"2026-01-02T00:00:00Z"}]}`)
	check := func(r retro.Report, ok bool) string {
		t.Helper()
		out, diag, err := run(t, "loop", "observe", log, "--source", "mem", "--space", "private-space", "--retro", followFile(t, r), "--gap", "1", "--json")
		var report observationReport
		if strings.Contains(fmt.Sprint(out, diag, err), "private") || json.Unmarshal([]byte(out), &report) != nil {
			t.Fatal(out, diag, err)
		}
		if !ok {
			if exitStatus(io.Discard, err) != 2 {
				t.Fatal(out, err)
			}
			return ""
		}
		if err != nil || report.Follow == nil || report.Follow.UnknownOrder != 1 || report.Follow.ChangeID == "" {
			t.Fatal(out, err)
		}
		return report.Follow.ChangeID
	}
	r := followFixture()
	r.StructuralGaps[0].BenchmarkName = "tdd"
	id := check(r, true)
	r.GeneratedAt = "2026-01-01T01:00:00Z"
	if id != check(r, true) {
		t.Fatal("report timestamp changed proposal identity")
	}
	r.StructuralGaps[0].Contrast += " using a minimal fixture"
	if id == check(r, true) {
		t.Fatal("different proposals merged")
	}
	r.SpaceID = "other"
	check(r, false)
	r.SpaceID = ""
	check(r, false)
}

func TestLoopFollowWindow(t *testing.T) {
	project := t.TempDir()
	log := func(id, day string) string {
		lines := strings.Split(observeDemo, "\n")
		for i := range lines {
			lines[i] = strings.Replace(lines[i], `"demo"`, `"`+id+`"`, 1)
			if day != "" {
				lines[i] = fmt.Sprintf(`{"timestamp":"%sT00:00:%02dZ",`, day, i) + lines[i][1:]
			}
		}
		return loopInput(t, observationForProject(t, strings.Join(lines, "\n"), project))
	}
	later := log("private-later", "2026-01-02")
	args := []string{"loop", "observe", "--source", "claude-code", "--project", project, "--retro", followFile(t, followFixture()), "--gap", "1", later, later, log("private-a", "2026-01-02"), log("private-c", ""), log("private-old", "2025-12-31"), log("private-equal", "2026-01-01"), log("private-missing", "")}
	for _, jsonMode := range []bool{false, true} {
		if jsonMode {
			args = append(args, "--json")
		}
		out, diag, err := run(t, args...)
		if err != nil || diag != "" || strings.Contains(out, "private") || strings.Contains(out, project) || strings.Contains(out, "PRODUCTION") || !strings.Contains(out, "test_first") {
			t.Fatal(out, diag, err)
		}
		if jsonMode {
			var r observationReport
			if json.Unmarshal([]byte(out), &r) != nil || r.Candidates != 6 || r.Stats.Duplicates != 1 || r.Follow == nil {
				t.Fatal(out)
			}
			f := r.Follow
			if f.Gap != 1 || f.Discovery != 2 || f.NotAfter != 2 || f.UnknownTime != 1 || f.Later != 1 || f.FailFirst != 1 || f.ReworkCandidates != 1 {
				t.Fatal(out)
			}
		}
	}
}
