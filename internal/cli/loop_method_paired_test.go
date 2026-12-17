package cli

import (
	"context"
	"encoding/json"
	strict "encoding/json/v2"
	"os"
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

// Explicit live experiment. Never let the normal test suite activate a model.
// Verify the entire snapshot before any call. Compare two readings of each
// exact draft, with no second extraction, editing or promotion.
func TestMethodPairedCorpus(t *testing.T) {
	extractor, critic := os.Getenv("COLLIDER_METHOD_EXTRACTOR"), os.Getenv("COLLIDER_METHOD_CRITIC")
	if extractor == "" || critic == "" || os.Getenv("ASSAY_METHOD_CORPUS") == "" {
		t.Skip("explicit corpus, local extractor and local critic required")
	}
	docs := pinnedDocuments(t)
	root := NewRootCmd()
	if err := root.ParseFlags(nil); err != nil {
		t.Fatal("could not resolve CLI flags")
	}
	a := localMethodStage(root, extractor)
	b := localMethodStage(root, critic)
	if a == nil || b == nil {
		t.Fatal("local stages unavailable")
	}
	b.SetBudgetTracker(a.Tracker())
	extraction := map[string]int{}
	pairs := map[string]int{}
	for i, doc := range docs {
		rule, status := corpusDraft(t.Context(), doc.source, a)
		extraction[status]++
		if status != "draft" {
			continue
		}
		local := methodSemantics(rule, doc.source)
		second := reviewMethod(t.Context(), rule, doc.source, b)
		pairs[local.Status+"/"+second.Status+"/"+second.Joint]++
		t.Logf("pair row=%d line=%d tuple=%s/%s/%s baseline=%s review=%s reason=%s evidence_line=%d joint=%s", i+1, rule.anchorLine(doc.source), rule.Scope, rule.Before, rule.After, local.Status, second.Status, second.Reason, second.EvidenceLine, second.Joint)
	}
	t.Logf("paired run: admitted=%d extraction=%v comparisons=%v", len(docs), extraction, pairs)
	if extraction["unavailable"] != 0 {
		t.Error("at least one extraction call failed")
	}
}

func corpusDraft(ctx context.Context, source []byte, stage llm.Stage) (methodRule, string) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	data, err := stage.Call(ctx, methodPrompt, string(source), "")
	if err != nil {
		return methodRule{}, "unavailable"
	}
	var obj map[string]json.RawMessage
	if len(data) <= methodLimit && strict.Unmarshal(data, &obj) == nil && obj != nil && len(obj) == 0 {
		return methodRule{}, "abstained"
	}
	r, ok := proposalDraft(data, source, "pinned-corpus")
	if !ok || r.Review != "draft" {
		return methodRule{}, "invalid"
	}
	return r, "draft"
}
