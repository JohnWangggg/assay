package cli

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/johnwangggg/assay/internal/llm"
)

type adaptiveReport struct {
	Status     string       `json:"status"`
	Reason     string       `json:"reason"`
	Dimension  string       `json:"dimension"`
	Trigger    string       `json:"trigger"`
	EvidenceID int          `json:"evidence_id"`
	Asked      bool         `json:"asked"`
	Answer     string       `json:"answer"`
	First      criticResult `json:"-"` // Already serialized as the sibling critic.
	FocusID    int          `json:"focus_id"`
	Unresolved string       `json:"unresolved,omitempty"`
	ScopeGap   string       `json:"scope_gap,omitempty"`
}

// Count entry into Call, including failed calls, but not a deadline that
// expires inside askFact before dispatch. Preserve its repair accounting.
type adaptiveStage struct {
	llm.Stage
	asked bool
}

func (s *adaptiveStage) Call(ctx context.Context, system, payload, space string) (json.RawMessage, error) {
	s.asked = true
	return s.Stage.Call(ctx, system, payload, space)
}

func (s *adaptiveStage) UsageReport() llm.Usage {
	if m, ok := s.Stage.(interface{ UsageReport() llm.Usage }); ok {
		return m.UsageReport()
	}
	return llm.Usage{}
}

func followAdaptive(ctx context.Context, r methodRule, source []byte, evidenceID int, units []passageUnit, first criticResult, stage llm.Stage) adaptiveReport {
	out := adaptiveReport{First: first, Status: first.Status, Reason: first.Reason}
	stop := func(status, reason string) adaptiveReport {
		out.Status, out.Reason = status, reason
		return out
	}
	if !safeMethodDocument(source) || (r.SourceSHA256 != "" && r.SourceSHA256 != methodHash(source)) || !validNumberedInput(r, source, evidenceID, units) {
		return stop("invalid", "invalid_input")
	}
	if stage == nil || ctx.Value(constrainedPassageKey{}) != true {
		return stop("unavailable", "not_available")
	}
	if local, ok := stage.(interface{ IsLocal() bool }); ok && !local.IsLocal() {
		return stop("unavailable", "not_local")
	}
	if first.Status == "invalid" || first.Status == "unavailable" {
		return out
	}
	excerpts, qualified := numberedContext(units, evidenceID-1, source)
	ids := make([]int, 0, len(excerpts))
	cited := 0
	for _, e := range excerpts {
		ids = append(ids, e.ID)
		if units[e.ID-1].Start == first.EvidenceLine {
			cited = e.ID
		}
	}
	if !validCriticReason(first.Status, first.Reason) || cited == 0 || (first.Status == "supported" && cited != evidenceID) {
		return stop("invalid", "invalid_first")
	}
	// A failed extra check contributes no semantic evidence. Keep the
	// original opinion visible, with a separate unresolved review flag.
	unresolved := func(reason string) adaptiveReport {
		out.Unresolved = reason
		return out
	}
	if first.Status == "insufficient" {
		return out
	}
	if missingFactContext(source, units, evidenceID, ids) {
		if ctx.Value(passageScopeKey{}) == true {
			out.ScopeGap = "original_context"
		}
		return stop("insufficient", "context_gap")
	}
	// A second explicit sequence in the visible text can defeat either
	// verdict. A single follow-up cannot resolve competing instructions.
	for _, e := range excerpts {
		if e.ID == evidenceID || units[e.ID-1].Kind == "heading" {
			continue
		}
		other := r
		other.Anchor, _, _ = strings.Cut(e.Text, "\n")
		result := methodSemantics(other, []byte(e.Text))
		if result.Status != "insufficient" && result.Status != first.Status {
			out.FocusID = e.ID
			return stop("insufficient", "conflicting_evidence")
		}
	}
	local := methodSemantics(r, source)
	if ctx.Value(passageScopeKey{}) == true {
		var gap bool
		omit, _ := ctx.Value(scopeOmissionKey{}).(string)
		excerpts, ids, out.Dimension, out.Trigger, out.FocusID, gap = scopedFocusWithOmission(r, units, excerpts, evidenceID, local, first.Joint, omit)
		if gap {
			out.ScopeGap = "outside_window"
			return stop("insufficient", "context_gap")
		}
		if unindexedScopeLimit(source, units) {
			out.ScopeGap = "unindexed_cue"
			return stop("insufficient", "context_gap")
		}
		if out.Trigger == "ambiguous_reference" {
			return stop("insufficient", "ambiguous_reference")
		}
		if out.Dimension == "" {
			// Unrelated visible clauses alone do not imply missing context.
			qualified = qualified && scopeRole(units[evidenceID-1].Text) != ""
		}
	} else {
		out.Dimension, out.Trigger, out.FocusID = adaptiveFocus(r, excerpts, evidenceID, local, first.Joint)
	}
	// An explicit prohibition is not itself an exception. Ask about a
	// separate restriction even if the first reader inferred a reversal.
	if first.Status == "contradicted" && (out.FocusID == 0 || out.FocusID == evidenceID) {
		out.Dimension, out.Trigger, out.FocusID = "", "", 0
		if first.Joint == "conflict" {
			return stop("insufficient", "conflict")
		}
		return out
	}
	if out.Dimension == "" {
		if qualified {
			if ctx.Value(passageScopeKey{}) == true {
				out.ScopeGap = "anchor_qualification"
			}
			return stop("insufficient", "context_gap")
		}
		return out
	}
	var q factQuestion
	for _, candidate := range factQuestions {
		if candidate.dimension == out.Dimension {
			q = candidate
			break
		}
	}
	expected := expectedFact(q, r)
	input := map[string]any{"units": excerpts, "selected_id": evidenceID, "A": factEvent[r.Before], "B": factEvent[r.After]}
	if out.FocusID != evidenceID {
		// Neither the first verdict nor the gold location enters this call.
		// Supply both alternatives, retaining headings to check relevance.
		limited := "conditional"
		if out.Dimension == "exception" {
			limited, expected = "present", "not_seen"
		} else {
			expected = "unrelated"
		}
		q.answers = []string{limited, expected, "unclear"}
		q.question = "Does the other passage limit when the selected instruction applies? " + limited + " = it narrows or waives that instruction. Cite the OTHER passage's ID. " + expected + " = it concerns another topic. Cite the instruction's ID. If undecidable, answer unclear."
		var pair []numberedExcerpt
		for _, e := range excerpts {
			if e.ID == evidenceID || e.ID == out.FocusID || units[e.ID-1].Kind == "heading" {
				pair = append(pair, e)
			}
		}
		ids = []int{evidenceID, out.FocusID}
		input = map[string]any{"units": pair, "selected_id": evidenceID, "other_id": out.FocusID}
	}
	payload, err := json.Marshal(input)
	if err != nil || len(payload) > 8192 {
		return unresolved("context_limit")
	}
	meter := &adaptiveStage{Stage: stage}
	check, reason := askFact(ctx, meter, q, string(payload), ids, evidenceID, expected)
	out.Asked = meter.asked
	if reason != "" {
		return unresolved(reason)
	}
	if check.Answer != expected && check.Answer != "unclear" && check.EvidenceID != out.FocusID {
		return unresolved("unverified_evidence")
	}
	out.Answer, out.EvidenceID = check.Answer, check.EvidenceID
	if first.Joint == "conflict" || local.Status == "contradicted" {
		return stop("insufficient", "conflict")
	}
	// A narrow proposal needs affirmative scope evidence. A successful
	// check on another dimension cannot resolve that discrepancy.
	if local.Reason == "scope_mismatch" && (q.dimension != "scope" || check.Answer != expected) {
		return stop("insufficient", "scope_mismatch")
	}
	if check.Answer == expected || check.Answer == "unclear" || check.Answer == "missing" {
		return out
	}
	return stop("insufficient", q.dimension)
}

var adaptiveActor = regexp.MustCompile(`(?i)\b(?:user|customer|reviewer|operator|maintainer)\b|用户|客户|审查者|维护者`)

var adaptiveSection = regexp.MustCompile(`(?i)^#+ (?:exceptions?|exclusions?|scope|conditions?|limitations?|restrictions?|prerequisites?|例外|适用范围|条件|限制|前提)[:：]?$`)

// An explicit file suffix already answers the subtype question. It cannot
// by itself establish that an edit happened, or in which order.
func qualifiedGoTarget(text, event string) bool {
	if event != "go_test_edit" && event != "go_non_test_edit" {
		return true
	}
	for _, word := range strings.FieldsFunc(text, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_')
	}) {
		if strings.HasSuffix(word, ".go") && len(word) > 3 && (strings.HasSuffix(word, "_test.go") == (event == "go_test_edit")) {
			return true
		}
	}
	return false
}

func adaptiveBodyVisible(excerpts []numberedExcerpt, id int) bool {
	for _, e := range excerpts {
		if e.ID == id {
			return !passageHeading.MatchString(strings.TrimSpace(e.Text))
		}
	}
	return false
}

func adaptiveFocus(r methodRule, excerpts []numberedExcerpt, id int, local semanticResult, joint string) (string, string, int) {
	// Prefer a separately citable restriction over ambiguity on the anchor.
	// Within a class, prefer the nearest passage in document order.
	for _, kind := range []string{"exception", "condition"} {
		focus, distance := 0, 0
		for _, e := range excerpts {
			if e.ID == id {
				continue
			}
			text := strings.Join(strings.Fields(e.Text), " ")
			qual := passageQualifier(text)
			if qual == "" && (numberedLimit.MatchString(text) || semanticNegative.MatchString(text)) {
				qual = "condition"
			}
			// Bare section names identify a topic. Its first body unit
			// carries the actual terms, even without another cue word.
			candidate := e.ID
			if passageHeading.MatchString(text) && adaptiveSection.MatchString(text) {
				candidate++
				if candidate == id || !adaptiveBodyVisible(excerpts, candidate) {
					continue
				}
			}
			d := max(candidate-id, id-candidate)
			if qual == kind && (focus == 0 || d < distance) {
				focus, distance = candidate, d
			}
		}
		if focus != 0 {
			if kind == "exception" {
				return "exception", "separate_exception", focus
			}
			return "scope", "separate_condition", focus
		}
	}
	// Some continuations share the anchor's physical ID. Never invent a
	// second citation for them or treat them as omitted context.
	for _, e := range excerpts {
		if e.ID != id {
			continue
		}
		_, rest, _ := strings.Cut(e.Text, "\n")
		if passageExcept.MatchString(rest) {
			return "exception", "continuation", id
		}
		if passageQualifier(rest) != "" || numberedLimit.MatchString(rest) || semanticNegative.MatchString(rest) {
			return "scope", "continuation", id
		}
	}
	switch {
	case local.Reason == "scope_mismatch" || local.Reason == "qualified_context":
		return "scope", local.Reason, id
	case joint == "conflict" || local.Status == "contradicted" || local.Reason == "ambiguous_order" || local.Reason == "negated_alternative":
		return "order", local.Reason, id
	case adaptiveActor.MatchString(r.Anchor) && r.Before != "correction" && r.After != "correction":
		return "actor", "explicit_role", id
	case local.Reason == "ambiguous_action" && (strings.HasPrefix(r.Before, "go_") || strings.HasPrefix(r.After, "go_")):
		if !qualifiedGoTarget(r.Anchor, r.Before) || !qualifiedGoTarget(r.Anchor, r.After) {
			return "object", "specific_target", id
		}
		return "", "", 0
	case local.Status == "insufficient":
		return "action", local.Reason, id
	}
	return "", "", 0
}
