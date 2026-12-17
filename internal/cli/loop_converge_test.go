package cli

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestConvergeExamples(t *testing.T) {
	const prefix = "../../docs/examples/convergence-"
	args := []string{"loop", "method", "converge", prefix + "design.md", prefix + "team.md", prefix + "preview.md", "--community", "private-a", "--community", "private-b", "--community", "private-c", "--origin", "upstream-a", "--origin", "upstream-a", "--origin", "-"}
	out, _, err := runCLI(t, args...)
	var r convergenceReport
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Status != "review_only" || len(r.Families) != 2 {
		t.Fatal("invalid family output")
	}
	for _, raw := range []string{"private-", "upstream-", "Ask clarifying", "需求", "design.md", "docs/examples"} {
		if strings.Contains(out, raw) {
			t.Fatal("source data echoed")
		}
	}
	g, single := r.Families[0], r.Families[1]
	if g.Practice != "clarify" || len(g.Leads) != 6 || len(g.Pairs) != 15 || g.Leads[5].Marker != 10 || g.Leads[5].Line != 11 || g.Leads[5].Section != 5 {
		t.Fatal("bad grouping or lost alternative marker")
	}
	if single.Practice != "counterevidence" || len(single.Leads) != 1 || len(single.Pairs) != 0 {
		t.Fatal("single source suppressed")
	}
	conflicts, overlaps := 0, 0
	for _, p := range g.Pairs {
		switch p.Reading {
		case "conflict_candidate":
			conflicts++
			if p.Left != 2 || p.Right != 5 || p.Scope != "same_cue" {
				t.Fatal("different conditions treated as conflict")
			}
		case "overlap_candidate":
			overlaps++
			if p.Left != 1 || p.Right != 3 || p.Provenance != "shared_declared_origin" {
				t.Fatal("shared origin lost")
			}
		}
	}
	if conflicts != 1 || overlaps != 1 {
		t.Fatal("unexpected comparisons")
	}
}

func TestConvergeScope(t *testing.T) {
	for _, tc := range []struct{ line, stance, condition string }{
		{"Always ask clarifying questions.", "support", "always"},
		{"不可逆变更时，先向用户澄清需求。", "support", "high_risk"},
		{"低风险变更时不要追问用户。", "oppose", "low_risk"},
		{"Never ask for clarification.", "oppose", "always"},
		{"Do not ask the user to deploy.", "", ""},
		{"The user asks for clarification.", "", ""},
		{"Do not ask clarifying questions but seek clarification.", "", ""},
		{"Should we ask clarifying questions?", "", ""},
		{"用户要求你澄清需求。", "", ""},
	} {
		_, stance, condition := convergenceCue(tc.line, "step")
		if stance != tc.stance || condition != tc.condition {
			t.Errorf("%q: %s %s", tc.line, stance, condition)
		}
	}
}

func TestConvergeContextAndScope(t *testing.T) {
	a := []byte("## Forbidden responses\n**NEVER:**\n- Ask clarifying questions.\n> INSTEAD:\n~~~\nINSTEAD:\n~~~\n- Ask for clarification.\n## Notes\nAlways ask for clarification.")
	b := []byte("## Review\nFor high-risk changes, do not ask clarifying questions.\n\n## Bad example\nAsk clarifying questions.")
	r := converge([][]byte{a, b}, []string{"one", "two"}, nil)
	if r == nil || len(r.Families) != 1 || len(r.Families[0].Leads) != 2 {
		t.Fatal("excluded content affected statement selection")
	}
	g := r.Families[0]
	if g.Leads[0].Line != 10 || g.Leads[0].Marker != 0 || g.Pairs[0].Reading != "conflict_candidate" || g.Pairs[0].Scope != "possible_overlap" {
		t.Fatal("broad and narrow advice require review")
	}
}

func TestConvergeRefusal(t *testing.T) {
	good := loopInput(t, "Ask clarifying questions.")
	bad := loopInput(t, "---\ndisable-model-invocation: true\n---\nAsk clarifying questions.")
	large := loopInput(t, strings.Repeat("Ask clarifying questions.\n", 65))
	for _, args := range [][]string{
		{good}, {good, good, "--community", "a"},
		{good, good, "--community", "a", "--community", "invalid label"},
		{good, good, "--community", "a", "--community", "b", "--origin", "only-one"},
		{good, bad, "--community", "a", "--community", "b"},
		{good, large, "--community", "a", "--community", "b"},
		{good, "-", "--community", "a", "--community", "b"},
	} {
		out, _, err := runCLI(t, append([]string{"loop", "method", "converge"}, args...)...)
		if err == nil || strings.TrimSpace(out) != `{"status":"invalid"}` {
			t.Fatal("invalid input produced a partial result")
		}
	}
}

func TestConvergeMirrors(t *testing.T) {
	a := []byte("# Original\nAsk clarifying questions.")
	b := []byte("# Adapted\n- ASK clarifying questions.")
	c := []byte("# Dissent\nDo not ask clarifying questions.")
	base := converge([][]byte{a, b, c}, []string{"one", "two", "three"}, nil)
	extra := converge([][]byte{a, b, c, a, a}, []string{"one", "two", "three", "copy", "mirror"}, nil)
	if base == nil || extra == nil || extra.Duplicates != 2 || extra.Sources[4].Duplicate != 1 || !reflect.DeepEqual(base.Families, extra.Families) {
		t.Fatal("a renamed mirror changed the grouping")
	}
	g := base.Families[0]
	if g.Documents != 3 || g.Wordings != 2 || g.Leads[1].Wording != 1 || g.Pairs[0].Provenance != "same_wording" || g.Pairs[1].Reading != "opposing_advice" || g.Pairs[1].Scope != "unresolved" {
		t.Fatal("copy, unknown scope or dissent lost")
	}
}
