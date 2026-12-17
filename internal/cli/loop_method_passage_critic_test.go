package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

const numberedSupport = `{"verdict":"supported","reason":"explicit_order","evidence_id":2}`

func numberedFixture(extra ...string) (methodRule, []byte, []passageUnit) {
	lines := append([]string{"# Review", criticLine}, extra...)
	source := []byte(lines[0] + "\n" + strings.Join(lines[1:], "\n\n"))
	units := indexPassages(source)
	r := criticCase().rule()
	r.Anchor, r.SourceSHA256 = criticLine, methodHash(source)
	return r, source, units
}

func numberedReply(reply string) criticFake {
	return func(context.Context, string, string, string) (json.RawMessage, error) { return []byte(reply), nil }
}

func TestNumberedCriticIsolation(t *testing.T) {
	r, source, units := numberedFixture("Adjacent.", "Unrelated.")
	r.Rationale, r.ReviewDigest = "private", "hidden"
	calls := 0
	stage := criticFake(func(ctx context.Context, system, payload, space string) (json.RawMessage, error) {
		calls++
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > 25*time.Second || space != "" || strings.Contains(system+payload, "private") || strings.Contains(system+payload, "hidden") || strings.Contains(payload, "Unrelated") {
			t.Fatal("unbounded or contaminated request")
		}
		var p map[string]json.RawMessage
		if json.Unmarshal([]byte(payload), &p) != nil || len(p) != 5 || string(p["selected_id"]) != "2" || string(p["before"]) != `"check_passed"` || string(p["after"]) != `"completion"` || string(p["scope"]) != `"any_task"` || !strings.Contains(string(p["units"]), criticLine) {
			t.Fatalf("wrong proposal %s", payload)
		}
		return []byte(numberedSupport), nil
	})
	if got := reviewPassage(t.Context(), r, source, 2, units, stage); calls != 1 || got != (criticResult{"supported", "explicit_order", "both_supported", 2}) {
		t.Fatalf("calls=%d result=%+v", calls, got)
	}
}

func TestNumberedCriticRejectsBeforeCall(t *testing.T) {
	stage := criticFake(func(context.Context, string, string, string) (json.RawMessage, error) {
		t.Fatal("invalid input reached model")
		return nil, nil
	})
	for _, name := range []string{"zero", "outside", "duplicate", "line", "overlap", "missing", "selected", "neighbor", "kind", "anchor", "digest", "event", "scope"} {
		r, source, units := numberedFixture("Unless offline.")
		id := 2
		switch name {
		case "zero":
			id = 0
		case "outside":
			id = 4
		case "duplicate":
			units[2].ID = 2
		case "line":
			units[1].End = 999
		case "overlap":
			units[2].Start = 2
		case "missing":
			units = units[:2]
		case "selected":
			units[1].Text += " forged"
		case "neighbor":
			units[2].Text = "forged"
		case "kind":
			units[1].Kind = "forged"
		case "anchor":
			r.Anchor = "Tests must pass"
		case "digest":
			r.SourceSHA256 = "wrong"
		case "event":
			r.Before = "forged"
		case "scope":
			r.Scope = "forged"
		}
		if got := reviewPassage(t.Context(), r, source, id, units, stage); got != (criticResult{"invalid", "invalid_input", "unavailable", 0}) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestNumberedCriticQualifications(t *testing.T) {
	for _, marker := range []string{"Exceptions:", "Only when", "Do not", "This does not", "以下情况除外", "不得", "前提条件", "Unless"} {
		r, source, units := numberedFixture("Details.", "Background.", marker, "offline tasks.")
		stage := criticFake(func(_ context.Context, _, payload, _ string) (json.RawMessage, error) {
			if !strings.Contains(payload, marker) || !strings.Contains(payload, "offline tasks.") {
				t.Errorf("lost qualification %s", marker)
			}
			return []byte(numberedSupport), nil
		})
		if got := reviewPassage(t.Context(), r, source, 2, units, stage); got.Status != "supported" || got.Joint != "uncertain" {
			t.Errorf("%s: %+v", marker, got)
		}
	}
}

func TestNumberedCriticAcrossHeadings(t *testing.T) {
	for _, doc := range []string{
		"# Only for previews\n## Handoff\nNotes.\n\n" + criticLine,
		"# Handoff\n" + criticLine + "\n\nDetails.\n## Exceptions\nOffline tasks.",
		"# Handoff\n" + criticLine + "\n\nDetails.\n## Restrictions\nNever\n\nrelease offline.",
		"# Handoff\n" + criticLine + "\nThis rule does\nnot apply offline.",
	} {
		r, _, _ := numberedFixture()
		source := []byte(doc)
		r.SourceSHA256 = methodHash(source)
		units := indexPassages(source)
		id, marker := 2, "offline"
		if strings.Contains(doc, "previews") {
			id, marker = 4, "previews"
		}
		stage := criticFake(func(_ context.Context, _, payload, _ string) (json.RawMessage, error) {
			if !strings.Contains(strings.ToLower(payload), marker) {
				t.Errorf("missing %q in %s", marker, payload)
			}
			return json.Marshal(map[string]any{"verdict": "supported", "reason": "explicit_order", "evidence_id": id})
		})
		if got := reviewPassage(t.Context(), r, source, id, units, stage); got.Status != "supported" || got.Joint != "uncertain" {
			t.Errorf("lost qualification in %q: %+v", doc, got)
		}
	}
}

func TestNumberedCriticScopeAndSkippedLines(t *testing.T) {
	for _, tc := range []struct{ tail, joint string }{
		{"Notes.\n\n## Formatting\nOnly indent lists.", "both_supported"},
		{"Notes.\n    Unless skipped.", "uncertain"},
	} {
		r, source, units := numberedFixture(tc.tail)
		stage := criticFake(func(_ context.Context, _, payload, _ string) (json.RawMessage, error) {
			if strings.Contains(payload, "indent lists") || strings.Contains(payload, "Unless skipped") {
				t.Fatal("unrelated section or excluded source reached critic")
			}
			return []byte(numberedSupport), nil
		})
		if got := reviewPassage(t.Context(), r, source, 2, units, stage); got.Joint != tc.joint {
			t.Fatal(got)
		}
	}
}

func TestNumberedCriticWrappedAndScoped(t *testing.T) {
	for _, tc := range []struct{ line, scope, before, after, joint string }{
		{"Tests must pass before\nreporting completion.", "any_task", "check_passed", "completion", "uncertain"},
		{"Edit foo_test.go before editing foo.go.", "any_task", "go_test_edit", "go_non_test_edit", "uncertain"},
		{"Edit a Go test file before editing a non-test Go file.", "any_task", "go_test_edit", "go_non_test_edit", "both_supported"},
		{"For every bug fix, tests must pass before reporting completion.", "fix_request", "check_passed", "completion", "both_supported"},
		{"For every bug fix, tests must pass before reporting completion.", "any_task", "check_passed", "completion", "uncertain"},
	} {
		source := []byte("# Review\r\n  " + strings.ReplaceAll(tc.line, "\n", "\r\n") + "\r\n")
		r := criticCase().rule()
		r.SourceSHA256, r.Scope, r.Before, r.After = methodHash(source), tc.scope, tc.before, tc.after
		r.Anchor, _, _ = strings.Cut(tc.line, "\n")
		stage := criticFake(func(_ context.Context, _, payload, _ string) (json.RawMessage, error) {
			if !strings.Contains(payload, strings.ReplaceAll(tc.line, "\n", `\n`)) {
				t.Errorf("incomplete unit %s", payload)
			}
			return []byte(numberedSupport), nil
		})
		if got := reviewPassage(t.Context(), r, source, 2, indexPassages(source), stage); got.Joint != tc.joint || got.Status != "supported" {
			t.Errorf("%s %s: %+v", tc.scope, tc.line, got)
		}
	}
}

func TestNumberedCriticBounds(t *testing.T) {
	r, source, units := numberedFixture(strings.Repeat("x", 9000))
	if got := reviewPassage(t.Context(), r, source, 2, units, numberedReply(numberedSupport)); got.Status != "unavailable" {
		t.Fatal(got)
	}
	r, source, units = numberedFixture(strings.Repeat("Unless offline.\n\n", 30))
	stage := criticFake(func(_ context.Context, _, payload, _ string) (json.RawMessage, error) {
		if strings.Count(payload, `"id":`) > 16 || len(payload) > 8192 {
			t.Fatal("unbounded request")
		}
		return []byte(numberedSupport), nil
	})
	if got := reviewPassage(t.Context(), r, source, 2, units, stage); got.Joint != "uncertain" {
		t.Fatal(got)
	}
}

func TestNumberedCriticCitations(t *testing.T) {
	r, source, units := numberedFixture("Adjacent.", "Unrelated.")
	for _, reply := range []string{
		strings.Replace(numberedSupport, ":2", ":1", 1),
		`{"verdict":"insufficient","reason":"unclear","evidence_id":4}`,
		`{"verdict":"insufficient","reason":"unclear","evidence_id":0}`,
		`{"verdict":"supported","reason":"unclear","evidence_id":2}`,
		numberedSupport[:len(numberedSupport)-1] + `,"evidence_id":2}`,
		numberedSupport[:len(numberedSupport)-1] + `,"extra":true}`,
		numberedSupport + `{}`,
	} {
		if got := reviewPassage(t.Context(), r, source, 2, units, numberedReply(reply)); got.Status != "invalid" || got.EvidenceLine != 0 {
			t.Errorf("accepted %s: %+v", reply, got)
		}
	}
	stage := numberedReply(`{"verdict":"insufficient","reason":"conditional","evidence_id":3}`)
	if got := reviewPassage(t.Context(), r, source, 2, units, stage); got != (criticResult{"insufficient", "conditional", "uncertain", 4}) {
		t.Fatal(got)
	}
}

type numberedRepair struct{ llm.Usage }

func (s *numberedRepair) UsageReport() llm.Usage { return s.Usage }
func (s *numberedRepair) Call(context.Context, string, string, string) (json.RawMessage, error) {
	s.Repairs++
	return []byte(numberedSupport), nil
}

func TestNumberedCriticUnavailable(t *testing.T) {
	r, source, units := numberedFixture()
	for _, tc := range []struct {
		stage  llm.Stage
		reason string
	}{
		{nil, "not_available"},
		{&numberedRepair{}, "invalid_reply"},
		{criticFake(func(context.Context, string, string, string) (json.RawMessage, error) {
			return nil, context.DeadlineExceeded
		}), "timeout"},
	} {
		if got := reviewPassage(t.Context(), r, source, 2, units, tc.stage); got.Reason != tc.reason || got.Joint != "unavailable" || got.EvidenceLine != 0 {
			t.Fatal(got)
		}
	}
}
