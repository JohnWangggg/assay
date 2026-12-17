package cli

import (
	"context"
	"encoding/json"
	strict "encoding/json/v2"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

// rankPersonal returns optional reading priorities. The caller renders all
// facts, keeping the original order for those without a priority.
func rankPersonal(ctx context.Context, stage llm.Stage, facts []guideFact) []string {
	if stage == nil || ctx.Err() != nil || len(facts) == 0 || len(facts) > 14 {
		return nil
	}
	type countFact struct {
		Code  string `json:"code"`
		Count int    `json:"count"`
	}
	counts := make([]countFact, 0, len(facts))
	available := make(map[string]bool, len(facts))
	for _, f := range facts {
		switch f.Code {
		case "checks_passed", "checks_failed", "checks_unknown", "later_activity",
			"markdown_edits", "code_edits", "unscoped_claims", "tree_matches", "verified_claims",
			"order_differences", "order_matches", "order_unknown", "external_support", "external_exceptions":
		default:
			return nil
		}
		if f.Count <= 0 || available[f.Code] {
			return nil
		}
		available[f.Code] = true
		counts = append(counts, countFact{f.Code, f.Count})
	}
	data, err := json.Marshal(counts)
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	const prompt = `Choose one to three report sections to read first. Return only JSON {"codes":["code"]} with distinct input codes in reading order.`
	reply, err := stage.Call(ctx, prompt, string(data), "")
	if err != nil || ctx.Err() != nil || len(reply) > 1024 {
		return nil
	}
	var out struct {
		Codes []string `json:"codes"`
	}
	if strict.Unmarshal(reply, &out, strict.RejectUnknownMembers(true)) != nil || len(out.Codes) < 1 || len(out.Codes) > 3 {
		return nil
	}
	for _, code := range out.Codes {
		if !available[code] {
			return nil
		}
		delete(available, code)
	}
	return out.Codes
}
