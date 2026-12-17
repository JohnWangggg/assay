package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestAdaptiveDoesNotRewardUncitedConditions(t *testing.T) {
	item := criticCase()
	item.Source = "# Scope\n\n" + item.Anchor + "\n\nOnly for releases."
	item.Kind, item.Expected = "conditional", "insufficient"
	for _, line := range []int{-1, 2, 3, 5, 6} {
		item.DecisiveLine = line
		b, err := json.Marshal(map[string]any{"version": "v1", "cases": []benchmarkCase{item}})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := parseBenchmark(b); ok != (line == 5) {
			t.Fatalf("bad decisive line handling for %d", line)
		}
	}
	item.DecisiveLine = 5
	counts := map[string]int{}
	scoreAdaptive(counts, item, "insufficient", 3)
	scoreAdaptive(counts, item, "invalid", 5)
	scoreAdaptive(counts, item, "insufficient", 5)
	if counts["correct"] != 2 || counts["restriction_cited"] != 1 {
		t.Fatal(counts)
	}
}

func TestAdaptivePassageKeepsFirstReading(t *testing.T) {
	source := "Tests pass before you report completion.\n\nOnly for releases."
	batch := passageInput(source, `{"evidence_id":1,"scope":"any_task","before":"check_passed","after":"completion"}`)
	for _, cited := range []int{1, 2} {
		calls := 0
		stage := criticFake(func(ctx context.Context, system, data, space string) (json.RawMessage, error) {
			calls++
			if calls == 1 {
				return json.RawMessage(`{"verdict":"supported","reason":"explicit_order","evidence_id":1}`), nil
			}
			if calls > 2 || space != "" || strings.Contains(data, "explicit_order") || strings.Contains(data, "supported") || strings.Contains(data, "decisive_line") {
				t.Fatal("follow-up saw a prior answer, a label or an extra request")
			}
			return json.Marshal(map[string]any{"answer": "conditional", "evidence_id": cited})
		})
		ctx := context.WithValue(constrainedPassageContext(t.Context()), passageAdaptiveKey{}, true)
		r, ok := proposePassages(ctx, []byte(source), "demo", batch, stage)
		if !ok || len(r.Candidates) != 1 || calls != 2 || r.Status != "candidates_only" {
			t.Fatal("unexpected candidate or request count", calls)
		}
		c := r.Candidates[0]
		if c.Critic == nil || c.Critic.Status != "supported" || c.Adaptive == nil || c.Facts != nil || c.Adaptive.FocusID != 2 {
			t.Fatal("first opinion missing")
		}
		a := c.Adaptive
		if cited == 1 && (a.Status != "supported" || a.Unresolved == "" || a.EvidenceID != 0) {
			t.Fatal("wrong citation counted as a correction")
		}
		if cited == 2 && (a.Status != "insufficient" || a.EvidenceID != 2 || a.Unresolved != "") {
			t.Fatal("qualified support not withdrawn")
		}
	}
}

func TestAdaptivePassageFlags(t *testing.T) {
	cmd, _, err := newMethodCmd().Find([]string{"passages"})
	if err != nil || cmd.Flags().Lookup("adaptive") == nil {
		t.Fatal("no adaptive option")
	}
	file := loopInput(t, passageFixture)
	for _, flags := range [][]string{{}, {"--constrained"}, {"--critic-model", "offline"}, {"--critic-model", "offline", "--constrained", "--facts"}} {
		args := []string{"loop", "method", "passages", file, "--revision", "demo", "--adaptive", "--proposal", "-"}
		root := NewRootCmd()
		in := bytes.NewReader(passageInput(passageFixture, passageItem))
		left := in.Len()
		var buf bytes.Buffer
		root.SetOut(&buf)
		root.SetErr(io.Discard)
		root.SetIn(in)
		root.SetArgs(append(args, flags...))
		if exitStatus(io.Discard, root.Execute()) != 2 || in.Len() != left || strings.TrimSpace(buf.String()) != `{"status":"invalid"}` {
			t.Fatal("invalid mode must fail before reading stdin", buf.String())
		}
	}
	out, _, err := runCLI(t, "loop", "method", "passages", file, "--revision", "demo")
	if err != nil || !json.Valid([]byte(out)) || strings.Contains(out, "adaptive") {
		t.Fatal("offline mode changed")
	}
}
