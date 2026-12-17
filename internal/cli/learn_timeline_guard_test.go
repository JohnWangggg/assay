package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/paths"
)

func timelineRead(t *testing.T, extra ...string) timelineReport {
	t.Helper()
	out, diag, err := runCLI(t, append([]string{"learn", "--timeline", "--json"}, extra...)...)
	var r timelineReport
	if err != nil || diag != "" || json.Unmarshal([]byte(out), &r) != nil || r.Status != "timeline" || len(r.Timeline.Stages) == 0 {
		t.Fatal("timeline unavailable")
	}
	for _, s := range []string{"private-", "observability-guide.md", "case_sha256", "\"expect\"", "If the requirement"} {
		if strings.Contains(out, s) {
			t.Fatal("unexpected disclosure")
		}
	}
	return r
}

func TestTimelineIsolation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	base := trackedArgs()
	v := trackingRun(t, base...).Tracking
	s := trackingRun(t, append(base, "--decision", "try", "--reason", "test", "--days", "7", "--expect", v.Expect)...).Tracking
	file := filepath.Join(home, "state", "learn", v.ID+".json")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	a := []string{"learn", "--json", "--timeline", "--track", "private-clarification"}
	trackingRefuse(t, append(a, "--feedback", "helpful", "--minutes", "0", "--case", "private-task", "--expect", s.Expect)...)
	trackingRefuse(t, append(a, "--history", "--decision", "undo", "--reason", "withdraw", "--expect", s.Expect)...)
	tr := timelineRead(t, a[3:]...)
	if tr.Demo || tr.Timeline.Totals.Count != 0 || tr.Timeline.State != "try" {
		t.Fatal("missing outcome counted")
	}
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(before, after) {
		t.Fatal("timeline wrote journal")
	}
	if paths.WriteSecretFile(file, bytes.Replace(before, []byte(`"test"`), []byte(`"cost"`), 1)) != nil {
		t.Fatal("fixture failed")
	}
	trackingRefuse(t, a...)
}

func TestTimelineLinkedState(t *testing.T) {
	home, target := t.TempDir(), t.TempDir()
	t.Setenv("ASSAY_HOME", target)
	a := trackedArgs()
	s := trackingRun(t, a...).Tracking
	trackingRun(t, append(a, "--decision", "keep", "--reason", "cost", "--expect", s.Expect)...)
	if err := os.Symlink(filepath.Join(target, "state"), filepath.Join(home, "state")); err != nil {
		t.Skip("symlink unsupported")
	}
	t.Setenv("ASSAY_HOME", home)
	trackingRefuse(t, "learn", "--json", "--timeline", "--track", "private-clarification")
}

func TestTimelineGuard(t *testing.T) {
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ASSAY_HOME", home)
	a := []string{"learn", "--json", "--timeline", "--track", "private-clarification"}
	for _, extra := range [][]string{nil, {"--history"}, {learnGuide}, {"--reason", "timing"}, {"--case", "one"}, {"--minutes", "0"}, {"--decision", "undo", "--reason", "withdraw", "--expect", strings.Repeat("0", 64)}, {"--because", "1"}, {"--adjustment", "change-order"}, {"--expect", strings.Repeat("0", 64)}, {"--profile", learnProfile}, {"--track", "../private-path"}} {
		trackingRefuse(t, append(a, extra...)...)
	}
	if _, err := os.Stat(home); !os.IsNotExist(err) {
		t.Fatal("missing track created a home")
	}
}
