package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestObservabilityRoutes(t *testing.T) {
	src := readObservation("../../docs/examples/observability-guide.md", methodLimit)
	r := observability(src, "demo-1", 0)
	want := []string{"read_before_edit", "clarify", "compatibility", "single_responsibility", "counterevidence", "rework", "unobservable", "test_first", "verify_before_done"}
	if r == nil || r.Classified != len(want) || r.Unresolved != 1 || r.Context != 6 || r.Coverage != nil {
		t.Fatal("guide coverage changed")
	}
	for i, p := range r.Plans {
		if p.Practice != want[i] || p.Line != i*2+3 || p.Limit == "" || p.UnitID == 0 || len(p.Digest) != 64 {
			t.Fatalf("wrong route %d", i)
		}
		if got := observability(src, "demo-1", p.Line); got == nil || got.Plans[0].Digest != p.Digest {
			t.Fatal("inconsistent single-line plan")
		}
	}
	for _, line := range []int{1, 23, 25, 27, 28, 29} {
		p := observability(src, "demo-1", line)
		if p == nil || p.Context != 1 || p.Plans[0].Practice != "unknown" || planPractice(src, "demo-1", line, "clarify") != nil {
			t.Fatalf("context escaped at %d", line)
		}
	}
	if r.Plans[6].Mode != "not_observable" || len(r.Plans[6].Required) != 0 {
		t.Fatal("invented a proxy for a latent skill")
	}
}

func TestObservabilityManualBinding(t *testing.T) {
	src := []byte("# Work\r\n\r\nExplore what might disprove the hypothesis.\r\n")
	p := planPractice(src, "v1", 3, "counterevidence")
	if p == nil || p.Plans[0].Reason != "manual_hypothesis" || p.Plans[0].Line != 3 {
		t.Fatal("lost manual provenance")
	}
	for _, q := range []*observabilityReport{
		planPractice(src, "v2", 3, "counterevidence"),
		planPractice(src, "v1", 3, "clarify"),
		planPractice(append(src, '\n'), "v1", 3, "counterevidence"),
	} {
		if q == nil || q.Plans[0].Digest == p.Plans[0].Digest {
			t.Fatal("changed interpretation reused a plan")
		}
	}
	for _, line := range []string{"Never read a file before editing it.", "Read file a.go before editing b.go.", "Read the file before editing it and seek counterexamples.", "## Why\nAsk clarifying questions."} {
		if got := planPractice([]byte(line), "v1", strings.Count(line, "\n")+1, "clarify"); got != nil {
			t.Fatal("manual choice bypassed exclusion")
		}
	}
}

func TestObservabilityCoverage(t *testing.T) {
	base := []string{"loop", "method", "observability", "../../docs/examples/observability-guide.md", "--revision", "demo-1"}
	flags := []string{"--line", "5", "--evidence", "../../docs/examples/observability-clarify.json"}
	out, _, err := runCLI(t, append(slices.Clone(base), flags...)...)
	var r observabilityReport
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Status != "manual_coverage" || r.Coverage == nil {
		t.Fatal("invalid receipt report")
	}
	c := r.Coverage
	if c.Groups != 5 || c.Ordered != 1 || c.Reversed != 1 || c.Unknown != 3 || c.Reviewable != 0 || len(c.Results) != 5 || !slices.Equal(c.Results[2].Missing, []string{"user_answer"}) || c.Results[4].Reason != "ambiguous_receipts" {
		t.Fatal("missing, out-of-order or tied evidence miscounted")
	}
	for _, leak := range []string{"\"subject\"", "\"task\"", "\"entries\"", "requirement is unclear", "observability-guide.md"} {
		if strings.Contains(out, leak) {
			t.Fatal("receipt or source echoed")
		}
	}
	for _, extra := range [][]string{{"--line", "0"}, {"--line", "2"}, {"--line", "55"}, {"--practice", "clarify"}, {"--line", "21", "--practice", "other"}, {"--line", "3", "--practice", "clarify"}, flags[2:], {"--line", "3", "--evidence", flags[3]}, {"--bad"}} {
		out, _, err := runCLI(t, append(slices.Clone(base), extra...)...)
		if err == nil || strings.TrimSpace(out) != `{"status":"invalid"}` {
			t.Fatal("refusal contract changed")
		}
	}
}
