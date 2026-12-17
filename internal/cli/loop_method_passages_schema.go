package cli

import "context"

type constrainedPassageKey struct{}

func constrainedPassageContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, constrainedPassageKey{}, true)
}

func passageObject(properties map[string]any, required ...string) map[string]any {
	return map[string]any{
		"type": "object", "properties": properties,
		"required": required, "additionalProperties": false,
	}
}

func passageEnum(values ...string) map[string]any {
	return map[string]any{"type": "string", "enum": values}
}

// Only the IDs in this request may vary with the document.
func passageExtractionSchema(ids []int) map[string]any {
	event := passageEnum("change", "go_test_edit", "go_non_test_edit", "check_failed", "check_passed", "completion", "correction")
	order := passageObject(map[string]any{
		"evidence_id": map[string]any{"type": "integer", "enum": ids},
		"scope":       passageEnum("any_task", "fix_request"),
		"before":      event,
		"after":       event,
	}, "evidence_id", "scope", "before", "after")
	return passageObject(map[string]any{
		"candidates": map[string]any{"type": "array", "maxItems": 3, "items": order},
	}, "candidates")
}

func passageCriticSchema(ids []int) map[string]any {
	return passageObject(map[string]any{
		"verdict": passageEnum("supported", "contradicted", "insufficient"),
		"reason": passageEnum("explicit_order", "negated_order", "opposite_order", "conditional",
			"scope_mismatch", "role_mismatch", "ambiguous_order", "missing_event", "unclear"),
		"evidence_id": map[string]any{"type": "integer", "enum": ids},
	}, "verdict", "reason", "evidence_id")
}
