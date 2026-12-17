package cli

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

type recordingRoleStage struct {
	adaptiveStub
	payload string
}

func (s *recordingRoleStage) Call(ctx context.Context, system, payload, space string) (json.RawMessage, error) {
	s.payload = payload
	return s.adaptiveStub.Call(ctx, system, payload, space)
}

func TestRoleProbeIsolation(t *testing.T) {
	ctx := constrainedPassageContext(t.Context())
	src := []byte("---\nname: hidden\ndescription: Use when hidden.\n---\n## Work\nRun hidden.\n> hidden\n    hidden\n~~~\nhidden\n~~~\nA plain sentence.\n## Counterexamples\nAnother hidden item.")
	for i, reply := range []string{`{"12":"rationale"}`, `{"10":"step"}`, `{}`, `{"12":"authority"}`, `{"12":"step","12":"step"}`, `{"12":"example","13":"step"}`, `{"012":"trigger"}`, `{"12":"metadata"}`, `null`, `{"12":false}`} {
		stage := &recordingRoleStage{adaptiveStub: adaptiveStub{reply: reply}}
		p := probeRoles(ctx, src, stage)
		if stage.calls != 1 || stage.payload != `{"12":"A plain sentence."}` || !slices.Equal(p.Lines, []int{12}) {
			t.Fatal("unexpected request, extra call or omitted text leaked")
		}
		if i == 0 {
			if p.Status != "suggestions_only" || p.Readings["12"] != "rationale" {
				t.Fatal("lost review suggestion")
			}
		} else if p.Status != "invalid_reply" || p.Readings != nil {
			t.Fatalf("unexpected reply accepted at %d", i)
		}
	}
	stage := &adaptiveStub{}
	if probeRoles(ctx, []byte("# Heading\nRun checks."), stage).Status != "no_targets" || probeRoles(ctx, []byte("---\ndisable-model-invocation: true\n---\nPlain."), stage).Status != "unavailable" || probeRoles(t.Context(), src, stage).Status != "unavailable" || stage.calls != 0 {
		t.Fatal("safety or eligibility check bypassed")
	}
}

func TestRoleProbeBounds(t *testing.T) {
	ctx := constrainedPassageContext(t.Context())
	for _, tc := range []struct {
		count, size, sent int
	}{{13, 20, 12}, {10, 1000, 8}, {2, 1025, 0}} {
		s := &recordingRoleStage{adaptiveStub: adaptiveStub{err: context.DeadlineExceeded}}
		src := []byte(strings.Repeat(strings.Repeat("word ", tc.size/5)+"\n\n", tc.count))
		p := probeRoles(ctx, src, s)
		if len(s.payload) > 8192 || len(p.Lines) != tc.sent || p.Skipped != tc.count-tc.sent || s.calls > 1 || p.Readings != nil || tc.sent > 0 && p.Status != "unavailable" {
			t.Fatalf("limits not respected for %d x %d: %+v", tc.count, tc.size, p)
		}
	}
}

func TestRoleProbeFlags(t *testing.T) {
	file := loopInput(t, "## Review\nA sentence.")
	for _, args := range [][]string{{"--role-model", "test"}, {"--roles", "--role-model", "test"}, {"--roles", "--constrained", "--role-model", ""}, {"--roles", "--constrained", "--role-model", "test", "--local-model", "other"}, {"--roles", "--constrained", "--role-model", "test", "--critic-model", "other"}} {
		out, _, err := runCLI(t, append([]string{"loop", "method", "passages", file, "--revision", "demo"}, args...)...)
		if err == nil || strings.TrimSpace(out) != `{"status":"invalid"}` {
			t.Fatal("invalid role option combination accepted")
		}
	}
}

func TestRoleAnchorPositiveControls(t *testing.T) {
	for _, name := range []string{"check", "transfer", "holdout", "ablation"} {
		rows := loadScopeSuite(t, name)
		both, missing, unmapped := 0, 0, 0
		for _, row := range rows {
			r, units, id, _ := scopeInputs(row)
			if !validNumberedInput(r, []byte(row.Source), id, units) {
				unmapped++
				continue
			}
			if mentionInAnchor(r.Before, r.Anchor) == "single" && mentionInAnchor(r.After, r.Anchor) == "single" {
				both++
			} else {
				missing++
			}
		}
		t.Logf("pair control %s n=%d both=%d other=%d unmapped=%d", name, len(rows), both, missing, unmapped)
	}
}
