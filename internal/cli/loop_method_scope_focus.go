package cli

import (
	"regexp"
	"slices"
	"strings"
)

// Indexing can omit fenced, quoted or indented text. A skipped caveat is
// still a gap, even when every indexed restriction belongs to another task.
func unindexedScopeLimit(source []byte, units []passageUnit) bool {
	lines := strings.Split(string(source), "\n")
	pos := 0
	for i := 0; i <= len(units); i++ {
		end := len(lines)
		if i < len(units) {
			end = units[i].Start - 1
		}
		for _, line := range lines[pos:end] {
			if scopeRole(line) != "" {
				return true
			}
		}
		if i < len(units) {
			pos = units[i].End
		}
	}
	return false
}

// Naming the audience of a completion message is not an actor switch.
var scopeRecipient = regexp.MustCompile(`(?i)\b(?:tell(?:ing)?|notify(?:ing)?|inform(?:ing)?|report(?:ing)? to) (?:the )?(?:user|customer|reviewer)\b|(?:告诉|回复|通知|向)(?:用户|客户|审查者)`)

// Work only within the first reader's window. A graph edge can prioritize
// a restriction but cannot make a hidden passage available for citation.
func scopedFocus(r methodRule, units []passageUnit, excerpts []numberedExcerpt, id int, local semanticResult, joint string) ([]numberedExcerpt, []int, string, string, int, bool) {
	return scopedFocusWithOmission(r, units, excerpts, id, local, joint, "")
}

func scopedFocusWithOmission(r methodRule, units []passageUnit, excerpts []numberedExcerpt, id int, local semanticResult, joint, omit string) ([]numberedExcerpt, []int, string, string, int, bool) {
	g := ablatedScopeGraph(units, []passageCandidate{{passageOrder: passageOrder{EvidenceID: id}}}, omit)
	var visible []int
	var selected []numberedExcerpt
	for _, e := range excerpts {
		visible = append(visible, e.ID)
		if e.ID == id {
			selected = append(selected, e)
		}
	}
	focus, best, distance := 0, 0, 0
	for _, edge := range g.Edges {
		n := g.Nodes[edge.UnitID-1]
		if n.ID == id || edge.Status == "separate" {
			continue
		}
		if !slices.Contains(visible, n.ID) {
			return nil, nil, "", "", 0, true
		}
		if n.Level != 0 {
			continue
		}
		if edge.Status == "unresolved" && edge.Relation != "exception_section" {
			// The source has no unambiguous target. Never let the reader
			// infer an attachment by treating its nearest section as fact.
			return excerpts, visible, "", "ambiguous_reference", n.ID, false
		}
		// A dedicated but unbound exception section may justify a question
		// about its body. Prefer a positively linked clause when available.
		rank := 3
		if edge.Status == "unresolved" {
			rank = 1
		}
		if edge.Relation == "reference" {
			rank += 2
		}
		if n.Role == "exception" {
			rank++
		}
		d := max(id-n.ID, n.ID-id)
		if rank > best || rank == best && d < distance {
			focus, best, distance = n.ID, rank, d
		}
	}
	if focus == 0 {
		dimension, trigger, target := adaptiveFocus(r, selected, id, local, joint)
		if dimension == "actor" && !adaptiveActor.MatchString(scopeRecipient.ReplaceAllString(r.Anchor, "")) {
			return selected, []int{id}, "", "", 0, false
		}
		return selected, []int{id}, dimension, trigger, target, false
	}
	if g.Nodes[focus-1].Role == "exception" {
		return excerpts, visible, "exception", "separate_exception", focus, false
	}
	return excerpts, visible, "scope", "separate_condition", focus, false
}
