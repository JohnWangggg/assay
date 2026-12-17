package cli

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/johnwangggg/assay/internal/llm"
)

type adaptiveStub struct {
	calls int
	reply string
	err   error
}

func (s *adaptiveStub) Call(ctx context.Context, system, payload, space string) (json.RawMessage, error) {
	s.calls++
	return json.RawMessage(s.reply), s.err
}

func TestAdaptiveFollow(t *testing.T) {
	r := methodRule{Anchor: "Tests pass before you report completion.", Before: "check_passed", After: "completion", Scope: "any_task"}
	first := criticResult{Status: "supported", Reason: "explicit_order", Joint: "uncertain", EvidenceLine: 1}
	for _, tc := range []struct {
		name, extra, reply, status, dimension string
		id                                    int
		err                                   error
	}{
		{"continuation", "This is not required for previews.", `{"answer":"conditional","evidence_id":1}`, "insufficient", "scope", 1, nil},
		{"section", "\n## Exceptions\nDrafts are exempt.", `{"answer":"present","evidence_id":3}`, "insufficient", "exception", 3, nil},
		{"heading only", "\n## Exceptions\nDrafts are exempt.", `{"answer":"present","evidence_id":2}`, "invalid", "exception", 0, nil},
		{"condition", "Only for public releases.", `{"answer":"conditional","evidence_id":2}`, "insufficient", "scope", 2, nil},
		{"wrong anchor", "Only for public releases.", `{"answer":"conditional","evidence_id":1}`, "invalid", "scope", 0, nil},
		{"wrong neighbor", "\nNotes.\n\nOnly for public releases.", `{"answer":"conditional","evidence_id":2}`, "invalid", "scope", 0, nil},
		{"exception", "Skip this for drafts.", `{"answer":"present","evidence_id":2}`, "insufficient", "exception", 2, nil},
		{"not seen", "Skip this for drafts.", `{"answer":"not_seen","evidence_id":1}`, "supported", "exception", 1, nil},
		{"budget", "Skip this for drafts.", "", "unavailable", "exception", 0, llm.ErrBudget},
		{"timeout", "Skip this for drafts.", "", "unavailable", "exception", 0, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(r.Anchor + "\n" + tc.extra)
			stage := &adaptiveStub{reply: tc.reply, err: tc.err}
			ctx := context.WithValue(context.Background(), constrainedPassageKey{}, true)
			got := followAdaptive(ctx, r, source, 1, indexPassages(source), first, stage)
			if tc.status == "invalid" || tc.status == "unavailable" {
				if got.Status != first.Status || got.Unresolved == "" || got.EvidenceID != 0 || !got.Asked || stage.calls != 1 || got.First != first {
					t.Fatalf("failed follow-up must be visible and preserve the first opinion: %+v", got)
				}
				return
			}
			if got.Unresolved != "" || got.Status != tc.status || got.Dimension != tc.dimension || got.EvidenceID != tc.id || !got.Asked || stage.calls != 1 || got.First != first {
				t.Fatalf("%+v, calls=%d", got, stage.calls)
			}
		})
	}
}

type adaptiveRepair struct{ *adaptiveStub }

func (s adaptiveRepair) UsageReport() llm.Usage { return llm.Usage{Repairs: s.calls} }

func TestAdaptiveGuards(t *testing.T) {
	r := methodRule{Anchor: "Tests pass before you report completion.", Before: "check_passed", After: "completion", Scope: "any_task"}
	first := criticResult{Status: "supported", Reason: "explicit_order", Joint: "uncertain", EvidenceLine: 1}
	source := []byte(r.Anchor + "\nOnly for public releases.")
	units := indexPassages(source)
	stage := &adaptiveStub{reply: `{"answer":"conditional","evidence_id":2}`}
	ctx := constrainedPassageContext(context.Background())
	if got := followAdaptive(context.Background(), r, source, 1, units, first, stage); got.Status != "unavailable" || got.Asked || stage.calls != 0 {
		t.Fatalf("unauthorized: %+v", got)
	}
	expired, cancel := context.WithTimeout(ctx, 0)
	defer cancel()
	if got := followAdaptive(expired, r, source, 1, units, first, stage); got.Unresolved != "timeout" || got.Status != first.Status || got.Asked || stage.calls != 0 {
		t.Fatalf("expired: %+v", got)
	}
	if got := followAdaptive(ctx, r, source, 1, units, first, adaptiveRepair{stage}); got.Unresolved != "invalid_reply" || got.Status != first.Status || !got.Asked || stage.calls != 1 {
		t.Fatalf("repair: %+v", got)
	}
	first.Status, first.Reason = "insufficient", "unclear"
	stage.reply = `{"answer":"general","evidence_id":1}`
	if got := followAdaptive(ctx, r, source, 1, units, first, stage); got.Status != "insufficient" || got.Asked || stage.calls != 1 {
		t.Fatalf("upgrade: %+v", got)
	}
}

func TestAdaptiveDisputes(t *testing.T) {
	r := methodRule{Anchor: "Tests pass before you report completion.", Before: "check_passed", After: "completion", Scope: "any_task"}
	first := criticResult{Status: "supported", Reason: "explicit_order", Joint: "uncertain", EvidenceLine: 1}
	ctx := constrainedPassageContext(context.Background())
	for _, extra := range []string{"\n    Additional prerequisite.", "\n\nReport completion before tests pass."} {
		source := []byte(r.Anchor + extra)
		stage := &adaptiveStub{reply: `{"answer":"forward","evidence_id":1}`}
		got := followAdaptive(ctx, r, source, 1, indexPassages(source), first, stage)
		if got.Status != "insufficient" || got.First != first || stage.calls > 1 {
			t.Fatalf("%q: %+v", extra, got)
		}
	}
	r.Before, r.After = r.After, r.Before
	first.Joint = "conflict"
	source := []byte(r.Anchor)
	stage := &adaptiveStub{reply: `{"answer":"reverse","evidence_id":1}`}
	got := followAdaptive(ctx, r, source, 1, indexPassages(source), first, stage)
	if got.Status != "insufficient" || got.Answer != "reverse" || got.First != first || stage.calls != 1 {
		t.Fatalf("conflict: %+v", got)
	}
}

func TestAdaptiveDimensions(t *testing.T) {
	ctx := constrainedPassageContext(context.Background())
	first := criticResult{Status: "supported", Reason: "explicit_order", Joint: "uncertain", EvidenceLine: 1}
	for _, tc := range []struct {
		anchor, after, scope, dimension, answer, status string
	}{
		{"Tests pass before you report completion.", "completion", "fix_request", "scope", "unclear", "insufficient"},
		{"Tests pass before the customer reports completion.", "completion", "any_task", "actor", "user", "insufficient"},
		{"Tests pass before you publish a note.", "completion", "any_task", "action", "missing", "supported"},
		{"Tests pass before you edit a file.", "go_test_edit", "any_task", "object", "different", "insufficient"},
		{"Tests pass and you report completion.", "completion", "any_task", "order", "reverse", "insufficient"},
		{"Tests pass and you report completion.", "completion", "any_task", "order", "forward", "supported"},
	} {
		r := methodRule{Anchor: tc.anchor, Before: "check_passed", After: tc.after, Scope: tc.scope}
		source := []byte(r.Anchor)
		stage := &adaptiveStub{reply: `{"answer":"` + tc.answer + `","evidence_id":1}`}
		got := followAdaptive(ctx, r, source, 1, indexPassages(source), first, stage)
		if got.Status != tc.status || got.Dimension != tc.dimension || got.Answer != tc.answer || !got.Asked || stage.calls != 1 {
			t.Errorf("%q: %+v, calls=%d", tc.anchor, got, stage.calls)
		}
	}
}

func TestAdaptiveClear(t *testing.T) {
	r := methodRule{Anchor: "Tests pass before you report completion.", Before: "check_passed", After: "completion", Scope: "any_task"}
	source := []byte(r.Anchor)
	stage := new(adaptiveStub)
	ctx := context.WithValue(context.Background(), constrainedPassageKey{}, true)
	first := criticResult{Status: "supported", Reason: "explicit_order", Joint: "both_supported", EvidenceLine: 1}
	got := followAdaptive(ctx, r, source, 1, indexPassages(source), first, stage)
	if got.Status != "supported" || got.Asked || stage.calls != 0 {
		t.Fatalf("%+v, calls=%d", got, stage.calls)
	}
}
