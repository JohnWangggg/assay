package cli

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

type personalRankStage func(context.Context, string, string, string) (json.RawMessage, error)

func (s personalRankStage) Call(ctx context.Context, system, payload, space string) (json.RawMessage, error) {
	return s(ctx, system, payload, space)
}

func TestRankPersonalRejectsBeforeSending(t *testing.T) {
	stage := personalRankStage(func(context.Context, string, string, string) (json.RawMessage, error) {
		t.Fatal("invalid input reached gateway")
		return nil, nil
	})
	good := guideFact{Code: "checks_failed", Count: 1}
	for _, facts := range [][]guideFact{
		nil, {}, {good, good}, {good, {Code: "checks_failed", Count: 2}},
		{good, {Code: "checks_passed"}}, {{Code: "code_edits", Count: -1}},
		{{Count: 1}}, {good, {Code: "private-text", Count: 1}},
		{{Code: "checks_failed\n", Count: 1}}, {{Code: strings.Repeat("a", 2048), Count: 1}},
		make([]guideFact, 15),
	} {
		if got := rankPersonal(t.Context(), stage, facts); got != nil {
			t.Fatalf("invalid input returned %v", got)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if rankPersonal(ctx, stage, []guideFact{good}) != nil || rankPersonal(t.Context(), nil, []guideFact{good}) != nil {
		t.Fatal("unavailable gateway returned priorities")
	}
}

func TestRankPersonalRejectsReplies(t *testing.T) {
	facts := []guideFact{{"checks_failed", 1, ""}, {"code_edits", 2, ""}, {"tree_matches", 3, ""}, {"later_activity", 4, ""}}
	const valid = `{"codes":["checks_failed"]}`
	for _, reply := range []string{
		"", "null", `{}`, `{"codes":null}`, `{"codes":[]}`, `{"codes":"checks_failed"}`,
		`{"codes":["checks_failed",1]}`, `{"codes":["checks_failed","checks_failed"]}`,
		`{"codes":["checks_failed","checks_passed"]}`, `{"codes":["private-text"]}`,
		`{"codes":["checks_failed","code_edits","tree_matches","later_activity"]}`,
		`{"Codes":["checks_failed"]}`, `{"codes":["checks_failed"],"note":"text"}`,
		`{"codes":["code_edits"],"codes":["checks_failed"]}`, valid + `{}`, "```" + valid + "```",
		valid + strings.Repeat(" ", 1025-len(valid)),
	} {
		stage := personalRankStage(func(context.Context, string, string, string) (json.RawMessage, error) {
			return json.RawMessage(reply), nil
		})
		if got := rankPersonal(t.Context(), stage, facts); got != nil {
			t.Fatalf("accepted %q as %v", reply, got)
		}
	}
	failed := personalRankStage(func(context.Context, string, string, string) (json.RawMessage, error) {
		return json.RawMessage(valid), context.DeadlineExceeded
	})
	if rankPersonal(t.Context(), failed, facts) != nil {
		t.Fatal("used reply despite gateway error")
	}
}

func TestRankPersonalOnlySendsCounts(t *testing.T) {
	codes := []string{"checks_passed", "checks_failed", "checks_unknown", "later_activity", "markdown_edits", "code_edits", "unscoped_claims", "tree_matches", "verified_claims", "order_differences", "order_matches", "order_unknown", "external_support", "external_exceptions"}
	var facts []guideFact
	var wire []map[string]any
	for i, code := range codes {
		facts = append(facts, guideFact{code, i + 1, "private-text"})
		wire = append(wire, map[string]any{"code": code, "count": i + 1})
	}
	before := slices.Clone(facts)
	start := time.Now()
	stage := personalRankStage(func(ctx context.Context, system, payload, space string) (json.RawMessage, error) {
		deadline, ok := ctx.Deadline()
		if !ok || deadline.Before(start.Add(20*time.Second)) || deadline.After(time.Now().Add(20*time.Second)) {
			t.Fatalf("unexpected deadline %v", deadline)
		}
		want, _ := json.Marshal(wire)
		if strings.Contains(system, "private-text") || space != "" || payload != string(want) {
			t.Fatal("gateway received unexpected data")
		}
		return json.RawMessage(`{"codes":["external_exceptions","checks_failed","order_unknown"]}`), nil
	})
	got := rankPersonal(t.Context(), stage, facts)
	if !slices.Equal(got, []string{"external_exceptions", "checks_failed", "order_unknown"}) || !slices.Equal(facts, before) {
		t.Fatalf("unexpected priorities %v or modified input", got)
	}
}
