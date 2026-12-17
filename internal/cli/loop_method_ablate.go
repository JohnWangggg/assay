package cli

import (
	"context"
	"slices"

	"github.com/johnwangggg/assay/internal/llm"
)

type scopeOmissionKey struct{}

var scopeOmissions = [...]string{"reference", "inheritance", "ambiguity", "isolation"}

// Only paired tests set this key. Keep all caller constraints and the same first reading.
func followWithAblation(ctx context.Context, r methodRule, source []byte, evidenceID int, units []passageUnit, first criticResult, stage llm.Stage, omit string) adaptiveReport {
	if omit != "" && !slices.Contains(scopeOmissions[:], omit) {
		return adaptiveReport{First: first, Status: "invalid", Reason: "invalid_input"}
	}
	ctx = context.WithValue(scopedPassageContext(ctx), scopeOmissionKey{}, omit)
	return followAdaptive(ctx, r, source, evidenceID, units, first, stage)
}
