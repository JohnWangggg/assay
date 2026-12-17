package cli

import (
	"context"
	"encoding/json"
	strict "encoding/json/v2"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

// A negative label rules out the proposed tuple, not every possible reading
// of that passage. Only positive labels supply target tuples for extraction.
type benchmarkExtraction struct {
	Calls             int `json:"calls"`
	Unavailable       int `json:"unavailable"`
	Abstained         int `json:"abstained"`
	Invalid           int `json:"invalid"`
	Drafts            int `json:"drafts"`
	PositiveDrafts    int `json:"positive_drafts"`
	PairMatches       int `json:"pair_matches"`
	DirectionMatches  int `json:"direction_matches"`
	ScopeMatches      int `json:"scope_matches"`
	Exact             int `json:"exact"`
	ExactAndSupported int `json:"exact_and_supported"`
	RejectedTuple     int `json:"rejected_tuple_repeated"`
}

func (b *benchmarkExtraction) measure(ctx context.Context, c benchmarkCase, stage llm.Stage) string {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	b.Calls++
	data, err := stage.Call(ctx, methodPrompt, c.Source, "")
	if err != nil {
		b.Unavailable++
		return "unavailable"
	}
	var obj map[string]json.RawMessage
	if len(data) <= methodLimit && strict.Unmarshal(data, &obj) == nil && obj != nil && len(obj) == 0 {
		b.Abstained++
		return "abstained"
	}
	r, ok := proposalDraft(data, []byte(c.Source), "evaluation")
	if !ok {
		b.Invalid++
		return "invalid"
	}
	b.Drafts++
	direction := r.Before == c.Before && r.After == c.After
	scope := r.Scope == c.Scope
	if c.Expected != "supported" {
		if direction && scope {
			b.RejectedTuple++
			return "rejected_tuple_repeated"
		}
		return "other_tuple_unscored"
	}
	b.PositiveDrafts++
	if scope {
		b.ScopeMatches++
	}
	if direction || r.Before == c.After && r.After == c.Before {
		b.PairMatches++
	}
	if !direction {
		return "pair_or_direction_mismatch"
	}
	b.DirectionMatches++
	if !scope {
		return "scope_mismatch"
	}
	b.Exact++
	if methodSemantics(r, []byte(c.Source)).Status == "supported" {
		b.ExactAndSupported++
		return "exact_and_supported"
	}
	return "exact_tuple_only"
}
