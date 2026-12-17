package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/paths"
)

func radarRun(t *testing.T, extra ...string) learningRadar {
	t.Helper()
	out, diag, err := runCLI(t, append([]string{"learn", "--radar", "--json"}, extra...)...)
	var r learningRadar
	if err != nil || diag != "" || json.Unmarshal([]byte(out), &r) != nil || r.Status != "radar" {
		t.Fatal("radar unavailable")
	}
	for _, fragment := range []string{"private-", "observability-guide.md", "/demo", "\"id\"", "expect", ".json", "sha256", "\"version\""} {
		if strings.Contains(out, fragment) {
			t.Fatal("private field leaked")
		}
	}
	return r
}

func checkRadarAcknowledgement(t *testing.T, home string, x radarItem, due time.Time) {
	path := filepath.Join(home, "state", "learn", x.id+".json")
	before := readObservation(path, learnFileLimit)
	runGuided(t, "r", "1", "a", "no", "q")
	if radarRun(t).Pending != 1 {
		t.Fatal("cancel marked read")
	}
	runGuided(t, "r", "1", "a", "SAVE", "q")
	if len(before) == 0 || !bytes.Equal(before, readObservation(path, learnFileLimit)) || len(radarRun(t, "--changes-only").Items) != 0 {
		t.Fatal("acknowledgement mutated journal or left an alert")
	}
	if saveRadarMeta(home, x, func(m *radarMeta) { m.Seen = "" }) {
		t.Fatal("stale acknowledgement accepted")
	}
	old := readRadar(home, false).Items[0]
	runGuided(t, "r", "1", "f", "1", "private-two", "1", "SAVE", "q")
	if radarRun(t).Pending != 0 || saveRadarMeta(home, old, func(m *radarMeta) { m.Seen = "" }) {
		t.Fatal("helpful feedback reopened or stale journal accepted")
	}
	if a, b := radarAt(home, true, due.Add(-time.Nanosecond)), radarAt(home, true, due); a.Pending != 0 || b.Pending != 1 || b.Due != 1 || b.Active != 0 {
		t.Fatal("deadline boundary")
	}
	runGuided(t, "r", "1", "f", "3", "private-three", "0", "SAVE", "q")
	if r := radarRun(t, "--changes-only"); r.Pending != 1 || r.Totals.Count != 3 || r.Totals.Minutes != 8 {
		t.Fatal("new negative feedback failed to reopen")
	}
}

func TestLearnRadarBookmark(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	input := guidedBaseline()
	source := readObservation(learnGuide, methodLimit)
	input[2] = loopInput(t, string(source))
	out := runGuided(t, append(input, "SAVE", "1", "8", "7", "SAVE", "b", "SAVE", "r", "1", "t", "q")...)
	if strings.Contains(out, "Not completed") || strings.Contains(out, "Active trials 2") || !radarRun(t).Items[0].Saved {
		t.Fatal("bookmark or duplicate identity")
	}
	out = runGuided(t, "r", "1", "o", "READ", "", "5", "1", "0", "v", "SAVE", "q")
	if strings.Contains(out, "Not completed") || radarRun(t).Items[0].Summary == nil {
		t.Fatal(out)
	}
	if err := paths.WriteSecretFile(input[2], append(source, '\n')); err != nil {
		t.Fatal(err)
	}
	if radarRun(t).Pending != 0 {
		t.Fatal("implicit source scan")
	}
	out = runGuided(t, "r", "1", "o", "READ", "r", "1", "c", "READ", "SAVE", "q")
	if !strings.Contains(out, "Inputs changed") || !strings.Contains(out, "Source bytes changed") || radarRun(t).Pending != 1 {
		t.Fatal("source drift missed")
	}
	runGuided(t, "r", "1", "a", "SAVE", "r", "1", "c", "READ", "q")
	if radarRun(t).Pending != 0 {
		t.Fatal("repeated source alert")
	}
	runGuided(t, "r", "1", "x", "SAVE", "q")
	if radarRun(t).Items[0].Saved {
		t.Fatal("bookmark retained")
	}
}

func TestLearnRadarGuard(t *testing.T) {
	home := filepath.Join(t.TempDir(), "empty")
	t.Setenv("ASSAY_HOME", home)
	if r := radarRun(t); r.Tracks != 0 || r.Items == nil {
		t.Fatal("empty radar")
	}
	for _, bad := range [][]string{{"--guide"}, {"--timeline"}, {"--verify"}, {"--track", "private-track"}, {"--history"}, {"--decision", "undo"}, {"--radar=false"}, {learnGuide}} {
		trackingRefuse(t, append([]string{"learn", "--json", "--radar"}, bad...)...)
	}
	trackingRefuse(t, "learn", "--json", "--changes-only")
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("empty radar wrote state")
	}
	dir := filepath.Join(home, "state", "learn")
	if paths.WriteSecretFile(filepath.Join(dir, learnHash("broken")+".json"), []byte("invalid")) != nil {
		t.Fatal("fixture")
	}
	if r := radarRun(t); r.Tracks != 0 || r.Unavailable != 1 {
		t.Fatal("missing corrupt journal count")
	}
}

func TestLearnRadarSources(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	project := t.TempDir()
	data := observationForProject(t, sourceOMP, project)
	path := loopInput(t, data)
	cfg, _ := json.Marshal(map[string]any{"local_sources": map[string]any{"omp": map[string]any{"enabled": true, "dir": project}}})
	if paths.WriteSecretFile(filepath.Join(home, "config.yaml"), cfg) != nil {
		t.Fatal("fixture")
	}
	out := runGuided(t, "s", "2", path, project, "", "q")
	if !strings.Contains(out, "OMP · Enabled · Directory present") || strings.Contains(out, "Screening only") || strings.Contains(out, project) {
		t.Fatal(out)
	}
	if out = runGuided(t, "s", "2", path, project, "READ", "q"); !strings.Contains(out, "Failure first 1") {
		t.Fatal(out)
	}
}

func TestLearnRadarDamagedBookmark(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	args := trackedArgs()
	p := trackingRun(t, args...).Tracking
	v := trackingRun(t, append(args, "--decision", "defer", "--reason", "timing", "--days", "1", "--expect", p.Expect)...).Tracking
	other := trackedArgs()
	other[len(other)-1] = "private-other"
	q := trackingRun(t, other...).Tracking
	trackingRun(t, append(other, "--decision", "keep", "--reason", "cost", "--expect", q.Expect)...)
	if err := paths.WriteSecretFile(radarMetaPath(home, v.ID), []byte("broken")); err != nil {
		t.Fatal(err)
	}
	x := radarAt(home, false, *v.Until)
	if x == nil || x.Tracks != 2 || x.Unavailable != 1 || !x.Items[0].Due || x.Pending != 1 || x.Items[0].id != v.ID {
		t.Fatal("alert hidden")
	}
	if saveRadarMeta(home, x.Items[0], func(m *radarMeta) { m.Seen = x.Items[0].signal }) {
		t.Fatal("overwrote damaged state")
	}
	trackingRun(t, append(args, "--decision", "undo", "--reason", "withdraw", "--expect", v.Expect)...)
	if radarAt(home, true, *v.Until).Pending != 0 {
		t.Fatal("withdrawn alert resurfaced")
	}
}

func TestLearnRadarSignals(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	args := trackedArgs()
	v := trackingRun(t, args...).Tracking
	v = trackingRun(t, append(args, "--decision", "try", "--reason", "test", "--days", "3", "--expect", v.Expect)...).Tracking
	if x := radarRun(t, "--changes-only"); x.Active != 1 || x.Pending != 0 || len(x.Items) != 0 {
		t.Fatal("quiet trial resurfaced")
	}
	runGuided(t, "r", "1", "f", "4", "private-one", "7", "SAVE", "q")
	first := readRadar(home, false)
	if first.Pending != 1 || first.Items[0].Negative != 1 || !first.Items[0].Over || first.Totals.Minutes != 7 {
		t.Fatal("missing alert")
	}
	checkRadarAcknowledgement(t, home, first.Items[0], *v.Until)
}
