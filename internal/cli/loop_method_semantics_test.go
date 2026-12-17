package cli

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestMethodQuoteContext(t *testing.T) {
	const quote = "Run a successful check before announcing completion."
	for _, tc := range []struct{ prefix, suffix, want string }{
		{"", "", "supported"}, {"Never ", "", "contradicted"},
		{"Only for releases: ", "", "insufficient"}, {"Only for releases:\n", "", "insufficient"},
		{"If the build is available, ", "", "insufficient"}, {"", "\n" + quote, "insufficient"},
		{"```\n", "\n```", "insufficient"}, {"> ", "", "insufficient"},
		{"", "\nException: skip this for demos.", "insufficient"},
		{"Bad example:\n", "", "insufficient"}, {"The user says: ", "", "insufficient"},
	} {
		r := methodRule{Scope: "any_task", Anchor: quote, Before: "check_passed", After: "completion"}
		if got := methodSemantics(r, []byte(tc.prefix+quote+tc.suffix)); got.Status != tc.want {
			t.Errorf("context %q %q: got %+v, want %s", tc.prefix, tc.suffix, got, tc.want)
		}
	}
}

func compareInput(t *testing.T, source, community, scope string, reverse bool) []string {
	t.Helper()
	before, after := "check_passed", "completion"
	if reverse {
		before, after = after, before
	}
	r := methodRule{Version: "v1", SourceSHA256: methodHash([]byte(source)), Anchor: source, Revision: "v1", Rationale: "private comment", Scope: scope, Before: before, After: after, Review: "draft"}
	r.ReviewDigest = r.digest()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return []string{"--rule", loopInput(t, string(b)), "--method-source", loopInput(t, source), "--community", community}
}

func TestCompareCrossCommunity(t *testing.T) {
	args := []string{"loop", "method", "compare"}
	first := compareInput(t, "Run a successful check before announcing completion.", "alpha", "any_task", false)
	args = append(args, first...)
	args = append(args, first...)
	args = append(args, compareInput(t, "先检查通过，再宣布完成。", "beta", "any_task", false)...)
	args = append(args, compareInput(t, "Announce completion before the tests pass.", "gamma", "any_task", true)...)
	args = append(args, compareInput(t, "For bug fixes, require a passing check before announcing completion.", "gamma", "fix_request", false)...)
	args = append(args, compareInput(t, "If requested, run a successful check before announcing completion.", "delta", "any_task", false)...)
	out, diag, err := runCLI(t, args...)
	var r methodComparison
	if err != nil || json.Unmarshal([]byte(out), &r) != nil || r.Eligible != 4 || r.Duplicates != 1 || r.Excluded != 1 || r.SameCommunity != 1 || len(r.Pairs) != 5 || r.Entries[1].Duplicate != 1 {
		t.Fatal(err, out)
	}
	counts := map[string]int{}
	for _, p := range r.Pairs {
		counts[p.Relation]++
	}
	if counts["overlap"] != 1 || counts["conflict_candidate"] != 2 || counts["scope_difference"] != 2 || strings.ContainsAny(diag, "\n") || strings.Contains(out, "private") || strings.Contains(out, "alpha") || strings.Contains(out, "successful check") {
		t.Fatal(out)
	}
	args[14] = "impostor"
	for _, bad := range [][]string{args, args[:9], args[:4]} {
		out, _, err := runCLI(t, bad...)
		if exitStatus(io.Discard, err) != 2 || strings.TrimSpace(out) != `{"status":"invalid"}` {
			t.Fatal("expected refusal", out)
		}
	}
}
