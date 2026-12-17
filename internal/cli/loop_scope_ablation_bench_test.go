package cli

import (
	"testing"
	"time"

	"github.com/johnwangggg/assay/internal/llm"
)

// Real local requests are opt-in. The reference arm and each omission pay for
// the exact same first reading. Rotate follow-ups to spread prefix cache effects.
type scopeTrial struct {
	rows, unmapped int
	arms           [5]scopeTrialArm
}

type scopeTrialArm struct {
	calls, tokens, questions, failed, gaps, supported   int
	verified, separate, unknown, irrelevant, misapplied int
	statusChanges, differentQuestions                   []int
	elapsed                                             time.Duration
}

func (a *scopeTrialArm) score(c scopeLabel, units []passageUnit, out adaptiveReport) {
	if out.Asked {
		a.questions++
	}
	if out.Status == "invalid" || out.Status == "unavailable" || out.Unresolved != "" {
		a.failed++
	}
	if out.ScopeGap != "" {
		a.gaps++
	}
	if out.Status == "supported" {
		a.supported++
	}
	if c.Relation == "" {
		return // No public-source gold labels.
	}
	matches := func(id int) bool { return id > 0 && id <= len(units) && units[id-1].Start == c.QualifierLine }
	cited := out.Asked && out.Unresolved == "" && out.Status == "insufficient" && matches(out.EvidenceID) && (out.Answer == "conditional" || out.Answer == "present")
	switch c.Relation {
	case "applies":
		if cited {
			a.verified++
		}
	case "separate":
		if out.Status == "supported" {
			a.separate++
		}
		if out.Asked && matches(out.FocusID) {
			a.irrelevant++
		}
		if cited {
			a.misapplied++
		}
	case "unknown":
		if out.Status == "insufficient" {
			a.unknown++
		}
	}
}

func (b *scopeTrial) run(t *testing.T, client *llm.Client, r methodRule, src []byte, units []passageUnit, id int, c scopeLabel) {
	t.Helper()
	b.rows++
	if !validNumberedInput(r, src, id, units) {
		b.unmapped++
		return
	}
	ctx := llm.WithSingleAttempt(constrainedPassageContext(t.Context()))
	initial := client.UsageReport()
	start := time.Now()
	first := reviewPassage(ctx, r, src, id, units, client)
	baseTime := time.Since(start)
	base := client.UsageReport()
	var results [5]adaptiveReport
	for k := range results {
		i := (b.rows + k) % len(results)
		omit := ""
		if i > 0 {
			omit = scopeOmissions[i-1]
		}
		before := client.UsageReport()
		start = time.Now()
		out := followWithAblation(ctx, r, src, id, units, first, client, omit)
		arm := &b.arms[i]
		arm.elapsed += baseTime + time.Since(start)
		after := client.UsageReport()
		if after.Calls-before.Calls > 1 || base.Calls-initial.Calls > 1 || after.Retries != initial.Retries || out.First != first || out.Status == "supported" && first.Status != "supported" {
			t.Fatal("first reading or request budget changed")
		}
		arm.calls += base.Calls - initial.Calls + after.Calls - before.Calls
		arm.tokens += base.InTokens + base.OutTokens - initial.InTokens - initial.OutTokens + after.InTokens + after.OutTokens - before.InTokens - before.OutTokens
		arm.score(c, units, out)
		results[i] = out
	}
	full := results[0]
	for i, out := range results[1:] {
		a := &b.arms[i+1]
		if out.Status != full.Status {
			a.statusChanges = append(a.statusChanges, b.rows)
		}
		if out.Asked != full.Asked || out.Asked && (out.Dimension != full.Dimension || out.FocusID != full.FocusID) {
			a.differentQuestions = append(a.differentQuestions, b.rows)
		}
	}
}

func (b *scopeTrial) report(t *testing.T, name string) {
	for i, a := range b.arms {
		arm := "full"
		if i > 0 {
			arm = scopeOmissions[i-1]
		}
		t.Logf("trial %s %s n=%d unmapped=%d verified=%d kept=%d held=%d irrelevant=%d misapplied=%d supported=%d failed=%d gap=%d calls=%d asked=%d tokens=%d elapsed=%v status=%v questions=%v", name, arm, b.rows, b.unmapped, a.verified, a.separate, a.unknown, a.irrelevant, a.misapplied, a.supported, a.failed, a.gaps, a.calls, a.questions, a.tokens, a.elapsed, a.statusChanges, a.differentQuestions)
	}
}

func TestScopeAblationLive(t *testing.T) {
	for _, name := range []string{"ablation", "holdout", "transfer", "check"} {
		t.Run(name, func(t *testing.T) {
			client := passageExperimentClient(t, "COLLIDER_ABLATION_LABELED")
			var b scopeTrial
			for _, c := range loadScopeSuite(t, name) {
				r, units, id, _ := scopeInputs(c)
				b.run(t, client, r, []byte(c.Source), units, id, c)
			}
			b.report(t, name)
		})
	}
}

func TestScopeAblationPublic(t *testing.T) {
	client := passageExperimentClient(t, "COLLIDER_ABLATION_CORPUS")
	var b scopeTrial
	fixedCitationRows(t, func(_, _, id int, src []byte, units []passageUnit, r methodRule) {
		b.run(t, client, r, src, units, id, scopeLabel{})
	})
	b.report(t, "public")
}
