package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const discoverLog = "../../docs/examples/learn-discover.jsonl"

func readDiscovery(t *testing.T, args ...string) discoveryReport {
	t.Helper()
	out, diag, err := runCLI(t, append([]string{"learn", "--discover", "--json"}, args...)...)
	var r discoveryReport
	if err != nil || diag != "" || json.Unmarshal([]byte(out), &r) != nil || r.Status != "review_only" || r.External == nil {
		t.Fatal("discovery failed")
	}
	for _, fragment := range []string{"private-", "/demo", "TestParse", "observability-guide.md", "Fix the", "SKILL.md", "test-driven-development", "Still broken"} {
		if strings.Contains(out, fragment) {
			t.Fatal("raw material echoed")
		}
	}
	return r
}

func discoveryInput(t *testing.T) (string, string) {
	project := t.TempDir()
	data := readObservation(discoverLog, methodLimit)
	return project, observationForProject(t, string(data), project)
}

func TestLearnDiscoverPublic(t *testing.T) {
	docs := pinnedDocuments(t)
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	args := []string{"--source", "claude-code", "--project", project, "--log", path, "--log", path}
	for _, d := range docs {
		args = append(args, filepath.Join(os.Getenv("ASSAY_METHOD_CORPUS"), d.pack, d.skill, "SKILL.md"), "--community", d.pack)
	}
	r := readDiscovery(t, args...)
	p := r.Patterns[0]
	if r.Demo || len(r.External.Sources) != 41 || r.Tasks != 3 || r.Duplicates != 1 || r.Candidates != 1 || p.Differences != 2 || len(p.Anchors) != 1 || p.Anchors[0].Source != 34 || p.Anchors[0].Line != 10 || r.Patterns[1].Status != "observed_alignment" || len(r.Patterns[1].Anchors) != 1 || r.Patterns[1].Anchors[0].Source != 37 || r.Patterns[1].Anchors[0].Line != 20 || r.Patterns[1].Matches != 3 {
		t.Fatal("unbound public discovery")
	}
	t.Logf("public guides=%d fictional tasks=%d quiet=%d corrected=%d candidates=%d anchor=%d:L%d", len(r.External.Sources), r.Tasks, r.Quiet, r.Corrected, r.Candidates, p.Anchors[0].Source, p.Anchors[0].Line)
}

func TestLearnDiscoverControls(t *testing.T) {
	project, body := discoveryInput(t)
	lines := strings.Split(strings.TrimSpace(body), "\n")
	run := func(data, doc string) discoveryReport {
		path := loopInput(t, data)
		return readDiscovery(t, doc, doc, "--community", "one", "--community", "two", "--project", project, "--source", "claude-code", "--log", path, "--log", path)
	}
	single := run(strings.Join(lines[:6], "\n"), learnGuide)
	if single.Tasks != 1 || single.Candidates != 0 || single.Patterns[0].Status != "single_difference" || single.External.Duplicates != 1 {
		t.Fatal("mirrors inflated count")
	}
	quiet := run(strings.Join(append(slices.Clone(lines[:12]), lines[13:]...), "\n"), learnGuide)
	if quiet.Corrected != 0 || quiet.Candidates != 1 || quiet.Quiet != 3 || quiet.Patterns[0].QuietDifferences != 2 || quiet.Patterns[0].CorrectedDifferences != 0 {
		t.Fatal("required explicit errors")
	}
	scoped := run(body, loopInput(t, "## Only for migrations\nRecord a failing test before editing the source file."))
	if scoped.Candidates != 0 || scoped.Patterns[0].Status != "scope_unverified" {
		t.Fatal("unverified scope")
	}
	if run(body, learnTeam).Candidates != 0 {
		t.Fatal("unrelated guide")
	}
	absent := run(strings.Join([]string{lines[0], lines[6]}, "\n"), learnGuide)
	if absent.Candidates != 0 || absent.Patterns[0].Unknown != 2 {
		t.Fatal("unobserved order")
	}
}

func TestLearnDiscoverClaims(t *testing.T) {
	project, body := discoveryInput(t)
	lines := strings.Split(strings.TrimSpace(body), "\n")
	early := strings.Replace(lines[5], "Fixed.", "Done.", 1)
	var rows []string
	for i, s := range lines {
		if i == 3 || i == 9 {
			rows = append(rows, strings.Replace(early, "00:00:05.000", []string{"00:00:02.500", "00:00:08.500"}[i/6], 1))
		}
		rows = append(rows, s)
	}
	result := readDiscovery(t, learnGuide, "--source", "claude-code", "--project", project, "--log", loopInput(t, strings.Join(rows, "\n")))
	p := result.Patterns[1]
	if p.Differences != 2 || p.Matches != 1 || p.Status != "review_candidate" || p.Evidence[0].Claim != 4 || result.Candidates != 2 {
		t.Fatal("later pass or second claim erased early claim", p)
	}
}

func TestLearnDiscoverManual(t *testing.T) {
	var index receiptIndex
	if json.Unmarshal(readObservation(learnIndex, methodLimit), &index) != nil {
		t.Fatal("fixture")
	}
	index.Cases[0].Entries[0].Position = 1
	data, _ := json.Marshal(index)
	args := []string{learnGuide, learnTeam, "--community", "a", "--community", "b", "--line", "5", "--revision", "demo-1", "--evidence", loopInput(t, string(data))}
	r := readDiscovery(t, args...)
	p := r.Patterns[0]
	if r.Candidates != 1 || p.Practice != "clarify" || len(p.Against) != 1 || p.Unknown != 2 || p.Differences != 2 || r.Quiet != 0 || r.Unclassified != 4 {
		t.Fatal("subject or stance lost", p)
	}
	args[9] = "stale"
	trackingRefuse(t, append([]string{"learn", "--discover", "--json"}, args...)...)
}

func TestLearnDiscoverGuide(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	out := runGuided(t, "r", "p", "d", "p", "1", learnGuide, "guide", "", "1", path, project, "READ", "p", "2", "q")
	if strings.Count(out, "Practice discovery · Read-only") != 3 || strings.Count(out, "Recurring difference for review") != 3 || strings.Count(out, "Built-in fictional demo") != 1 {
		t.Fatal(out)
	}
	if x := runGuided(t, "p", "1", learnGuide, "guide", "", "1", path, project, "", "q"); strings.Contains(x, "Practice discovery · Read-only") {
		t.Fatal("ignored cancellation")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("created state")
	}
}

func TestLearnDiscoverGuard(t *testing.T) {
	project, body := discoveryInput(t)
	path := loopInput(t, body)
	base := []string{"learn", "--discover", "--json", learnGuide, "--project", project, "--log", path, "--source", "claude-code"}
	for _, bad := range [][]string{{"--decision", "try"}, {"--history"}, {"--guide"}, {"--radar"}, {"--verify"}, {"--timeline"}, {"--profile", learnProfile}, {"--evidence", learnIndex}, {"--space", "wrong"}, {"--project", t.TempDir()}, {"--thread", "x"}, {"--log", "-"}, {"--log", loopInput(t, body+"\n")}, {"--discover=false"}} {
		trackingRefuse(t, append(slices.Clone(base), bad...)...)
	}
	trackingRefuse(t, "learn", "--discover", "--json", "--project", project)
	trackingRefuse(t, "learn", "--discover", "--json", learnGuide)
}

func TestLearnDiscoverAdapters(t *testing.T) {
	project := t.TempDir()
	demo := func(path string) string {
		return loopInput(t, observationForProject(t, string(readObservation("../../docs/examples/"+path, methodLimit)), project))
	}
	omp := readDiscovery(t, learnGuide, "--source", "omp", "--project", project, "--log", demo("loop-after.omp.jsonl"))
	if omp.Tasks != 1 || omp.Patterns[0].Matches != 1 || omp.Candidates != 0 {
		t.Fatal("OMP activity chain")
	}
	alma := readDiscovery(t, learnGuide, "--source", "alma", "--project", filepath.Join(project, "app"), "--thread", "example", "--log", demo("loop-alma.json"))
	if alma.Candidates != 0 || alma.Tasks != 0 {
		t.Fatal("non-repair became a candidate")
	}
	var mem map[string]any
	if json.Unmarshal(readObservation("../../docs/examples/loop-after.mem.json", methodLimit), &mem) != nil {
		t.Fatal("fixture")
	}
	mem["project"] = project
	data, _ := json.Marshal(mem)
	args := []string{learnGuide, "--source", "mem", "--project", project, "--space", "demo", "--log", loopInput(t, string(data))}
	m := readDiscovery(t, args...)
	if m.Candidates != 0 || m.Tasks != 1 || m.Patterns[0].Unknown != 1 || m.Corrected != 1 {
		t.Fatal("prose promoted to execution")
	}
	args[6] = "other"
	trackingRefuse(t, append([]string{"learn", "--discover", "--json"}, args...)...)
}

func TestLearnDiscoverDemo(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	r := readDiscovery(t)
	if !r.Demo || r.Tasks != 3 || r.Candidates != 1 || r.Quiet != 2 || r.Corrected != 1 || r.Rework != 1 || len(r.Patterns) != 2 {
		t.Fatal("demo counts")
	}
	p := r.Patterns[0]
	if p.Status != "review_candidate" || p.QuietDifferences != 1 || p.CorrectedDifferences != 1 || p.Matches != 1 || p.Differences != 2 || p.Exception == "" || p.Scope == "" || p.Anchors[0].Line != 17 || !slices.Equal(p.Evidence[1].Corrections, []int{13}) || r.Patterns[1].Matches != 3 {
		t.Fatal("missing support or contrary evidence")
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("wrote state")
	}
}
