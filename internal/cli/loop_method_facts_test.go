package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/llm"
)

const factsLine = "Edit the file before announcing completion."

type factsStage struct {
	calls, repairs int
	reverse        bool
	change         int
	reply          string
	err            error
	repair         bool
}

func (s *factsStage) UsageReport() llm.Usage { return llm.Usage{Repairs: s.repairs} }

func (s *factsStage) Call(ctx context.Context, prompt, payload, space string) (json.RawMessage, error) {
	s.calls++
	dim := []string{"actor", "action", "object", "scope", "order", "exception"}[s.calls-1]
	if _, ok := ctx.Deadline(); !ok || !strings.Contains(prompt, dim+"?") || space != "" || !strings.Contains(payload, factsLine) {
		panic("missing deadline or wrong question")
	}
	if s.reverse && s.calls == 5 {
		return json.RawMessage(`{"answer":"reverse","evidence_id":1}`), nil
	}
	if s.calls == s.change {
		if s.repair {
			s.repairs++
		}
		return json.RawMessage(s.reply), s.err
	}
	answer := []string{"assistant", "both", "match", "general", "forward", "not_seen"}[s.calls-1]
	return json.RawMessage(fmt.Sprintf(`{"answer":%q,"evidence_id":1}`, answer)), nil
}

func runFacts(s *factsStage, suffix string) factReport {
	source := []byte(factsLine + suffix)
	r := methodRule{Anchor: factsLine, Scope: "any_task", Before: "change", After: "completion"}
	return reviewFacts(constrainedPassageContext(context.Background()), r, source, 1, indexPassages(source), s)
}

func TestReviewFactsDimensions(t *testing.T) {
	for _, tc := range []struct {
		at     int
		answer string
		want   string
	}{
		{0, "", "supported"}, {1, "third_party", "insufficient"}, {2, "missing", "insufficient"},
		{3, "different", "insufficient"}, {4, "conditional", "insufficient"},
		{5, "reverse", "contradicted"}, {5, "forbidden", "contradicted"},
		{6, "present", "insufficient"}, {6, "unclear", "insufficient"},
	} {
		s := &factsStage{change: tc.at, reply: fmt.Sprintf(`{"answer":%q,"evidence_id":1}`, tc.answer)}
		got := runFacts(s, "")
		if got.Status != tc.want || len(got.Checks) != 6 || s.calls != 6 {
			t.Errorf("%v: %+v", tc, got)
		}
	}
}

func TestReviewFactsConflict(t *testing.T) {
	s := &factsStage{reverse: true, change: 6, reply: `{"answer":"present","evidence_id":2}`}
	got := runFacts(s, "\n\nExcept for generated files.")
	if got.Status != "insufficient" || len(got.Checks) != 6 || got.Checks[4].Answer != "reverse" || got.Checks[5].EvidenceID != 2 {
		t.Fatal(got)
	}
}

func TestReviewFactsEvidence(t *testing.T) {
	const exception = "\n\nExcept for generated files."
	s := &factsStage{change: 6, reply: `{"answer":"present","evidence_id":2}`}
	got := runFacts(s, exception)
	if got.Status != "insufficient" || len(got.Checks) != 6 || got.Checks[5] != (factCheck{"exception", "present", 2}) {
		t.Fatalf("lost separate citation: %+v", got)
	}
	for _, suffix := range []string{exception, "\n    Unless waived.", "\n    for emergency patches.", "\n\n# Scope\n" + strings.Repeat("- Detail\n", 20)} {
		if got := runFacts(&factsStage{}, suffix); got.Status != "insufficient" {
			t.Errorf("lost qualification or context: %+v", got)
		}
	}
}

func TestReviewFactsRejectReply(t *testing.T) {
	for _, reply := range []string{
		`{"answer":"assistant","evidence_id":2}`, `{"answer":"third_party","evidence_id":3}`,
		`{"answer":"both","evidence_id":1}`, `{"answer":"assistant"}`, `null`,
		`{"answer":"assistant","answer":"match","evidence_id":1}`,
		`{"answer":"assistant","evidence_id":1,"text":"private"}`,
	} {
		s := &factsStage{change: 1, reply: reply}
		got := runFacts(s, "\n\nSecond.\n\nThird.")
		b, _ := json.Marshal(got)
		if got.Status != "invalid" || len(got.Checks) != 5 || got.Checks[0].Dimension != "action" || strings.Contains(string(b), "private") || strings.Contains(string(b), factsLine) {
			t.Errorf("%s: %s", reply, b)
		}
	}
}

func TestReviewFactsFailures(t *testing.T) {
	for _, err := range []error{context.DeadlineExceeded, fmt.Errorf("private")} {
		s := &factsStage{change: 3, err: err}
		got := runFacts(s, "")
		if got.Status != "unavailable" || s.calls != 3 || len(got.Checks) != 2 || strings.Contains(got.Reason, "private") {
			t.Errorf("call failure: %+v", got)
		}
	}
	s := &factsStage{change: 2, repair: true, reply: `{"answer":"both","evidence_id":1}`}
	if got := runFacts(s, ""); got.Status != "invalid" || len(got.Checks) != 5 {
		t.Errorf("repaired answer: %+v", got)
	}
}

func TestReviewFactsBinding(t *testing.T) {
	source := []byte(factsLine + "\n\nOther.")
	r := methodRule{Anchor: factsLine, Scope: "any_task", Before: "change", After: "completion"}
	ctx := constrainedPassageContext(context.Background())
	s := &factsStage{}
	units := indexPassages(source)
	units[1].Text = "Altered."
	if got := reviewFacts(ctx, r, source, 1, units, s); got.Status != "invalid" || s.calls != 0 {
		t.Fatal(got)
	}
	r.SourceSHA256 = methodHash([]byte(factsLine))
	if got := reviewFacts(ctx, r, source, 1, indexPassages(source), s); got.Status != "invalid" || s.calls != 0 {
		t.Fatal(got)
	}
}

func TestReviewFactsInvalidInput(t *testing.T) {
	got := reviewFacts(constrainedPassageContext(context.Background()), methodRule{}, nil, 1, nil, nil)
	if got.Status != "invalid" || got.Reason != "invalid_input" || len(got.Checks) != 0 {
		t.Fatalf("unexpected report: %+v", got)
	}
}
