package cli

import (
	"context"
	"regexp"
	"strings"
)

type passageScopeKey struct{}

func scopedPassageContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, passageScopeKey{}, true)
}

// Nodes share the original unit IDs and line ranges. SectionID points to
// the enclosing heading (the parent for a heading), with zero at the root.
type scopeNode struct {
	ID        int    `json:"id"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
	SectionID int    `json:"section_id"`
	Level     int    `json:"level,omitempty"`
	Role      string `json:"role"`
}

type scopeCandidate struct {
	ID        int `json:"id"`
	UnitID    int `json:"unit_id"`
	SectionID int `json:"section_id"`
}

type scopeEdge struct {
	CandidateID int    `json:"candidate_id"`
	UnitID      int    `json:"unit_id"`
	Relation    string `json:"relation"`
	Status      string `json:"status"`
}

type scopeOpposition struct {
	Left   int    `json:"left"`
	Right  int    `json:"right"`
	Review string `json:"review"`
}

// Skipped lines are diagnostic locations only. They have no passage ID and
// cannot be selected by a proposal, the graph or a follow-up question.
type scopeOmittedCue struct {
	Line   int    `json:"line"`
	Region string `json:"region"`
}

type scopeGraph struct {
	OmittedCues []scopeOmittedCue `json:"omitted_cues,omitempty"`
	Nodes       []scopeNode       `json:"nodes"`
	Candidates  []scopeCandidate  `json:"candidates,omitempty"`
	Edges       []scopeEdge       `json:"edges,omitempty"`
	Oppositions []scopeOpposition `json:"oppositions,omitempty"`
}

var (
	scopeAmbiguous = regexp.MustCompile(`(?i)\b(?:one of (?:these|those|the|both)|one such|either of|one of them|one of (?:the )?above|some of (?:these|those))\b|其中一|上述某|上面.{0,6}一项|某一(?:项|节|条)|其中之[一二]|有一节|哪一节|所指的|指代不明|未指明|不确定指`)
	scopeFragment  = regexp.MustCompile(`(?i)^(?:unless\b|except\b|exception\b|除非|例外|除外)`)
	scopeGeneral   = regexp.MustCompile(`(?i)^(?:general (?:rules?|requirements?|guidelines?)|global (?:rules?|constraints?)|总则|通用规则|全局限制)[:：]?$|\b(?:all (?:sections|steps|tasks)|throughout this (?:document|guide))\b|所有章节|各节均|全文适用`)
	scopeExcept    = regexp.MustCompile(`(?i)\b(?:exempt(?:ions?|ed)?|waiv(?:er|ed|es?)|excused from|opt out|in lieu of|take the place of)\b|豁免|可免|可以省略|省去|免(?:做|跑|检|等|去|于)`)
	scopeLimit     = regexp.MustCompile(`(?i)\b(?:if|provided that|subject to|constraints?|only)\b|如果|仅限|须满足|前提`)
)

func scopeTitle(text string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(text), "#"))
}

func scopeRole(text string) string {
	switch {
	case passageExcept.MatchString(text), scopeExcept.MatchString(text):
		return "exception"
	case scopeAmbiguous.MatchString(text), passageQualifier(text) != "", numberedLimit.MatchString(text), semanticNegative.MatchString(text), scopeLimit.MatchString(text), scopeGeneral.MatchString(text):
		return "condition"
	}
	return ""
}

// Only match a named target in a reference construction. A shared topic
// word alone cannot turn a sibling's exception into a local restriction.
type namedScope struct {
	pattern   *regexp.Regexp
	duplicate bool
}

func scopeReference(title string) *regexp.Regexp {
	name := regexp.QuoteMeta(strings.ToLower(title))
	slug := strings.Join(strings.Fields(name), "-")
	pattern, _ := regexp.Compile(`(?i)(?:\(#` + slug + `\)|(?:\b(?:to|for|under|in|section|see|override[s]?)\s+(?:the )?|针对|适用于|关于|上述|参见|见|《|「|“|§\s*)["“「《]?` + name + `(?:$|[^a-z0-9_])|` + name + `(?:一节|章节|节的|的例外|除外))`)
	return pattern
}

func buildScopeGraph(units []passageUnit, candidates []passageCandidate) scopeGraph {
	return ablatedScopeGraph(units, candidates, "")
}

func ablatedScopeGraph(units []passageUnit, candidates []passageCandidate, omit string) scopeGraph {
	g := scopeGraph{Nodes: make([]scopeNode, len(units))}
	titles := make(map[string]int)
	section := 0
	for i, u := range units {
		n := scopeNode{ID: u.ID, Start: u.Start, End: u.End, Role: scopeRole(strings.Join(strings.Fields(u.Text), " "))}
		if u.Kind == "heading" {
			text := strings.TrimSpace(u.Text)
			titles[strings.ToLower(scopeTitle(text))]++
			n.Level = len(text) - len(strings.TrimLeft(text, "#"))
			for section != 0 && g.Nodes[section-1].Level >= n.Level {
				section = g.Nodes[section-1].SectionID
			}
			n.SectionID, section = section, u.ID
			if n.Role == "" {
				n.Role = "heading"
			}
		} else {
			n.SectionID = section
			for h := section; h != 0; h = g.Nodes[h-1].SectionID {
				if g.Nodes[h-1].Role == "exception" {
					n.Role = "exception"
					break
				}
				if n.Role == "" && g.Nodes[h-1].Role == "condition" {
					n.Role = "condition"
				}
			}
			if n.Role == "" {
				n.Role = "body"
			}
		}
		g.Nodes[i] = n
	}
	for i, c := range candidates {
		anchor := g.Nodes[c.EvidenceID-1].SectionID
		g.Candidates = append(g.Candidates, scopeCandidate{i + 1, c.EvidenceID, anchor})
		for j, prior := range candidates[:i] {
			if prior.Scope == c.Scope && prior.Before == c.After && prior.After == c.Before {
				review := "possible_coexistence"
				if g.Candidates[j].SectionID == anchor {
					review = "review_same_section"
				}
				g.Oppositions = append(g.Oppositions, scopeOpposition{j + 1, i + 1, review})
			}
		}
		ancestors := make(map[int]bool)
		var refs []namedScope
		for h := anchor; h != 0; h = g.Nodes[h-1].SectionID {
			ancestors[h] = true
			if title := scopeTitle(units[h-1].Text); omit != "reference" && title != "" {
				refs = append(refs, namedScope{scopeReference(title), titles[strings.ToLower(title)] > 1})
			}
		}
		for _, n := range g.Nodes {
			if n.ID == c.EvidenceID || (n.Role != "condition" && n.Role != "exception") {
				continue
			}
			relation, status := g.relation(units, n, anchor, ancestors, refs, omit)
			if omit == "isolation" && status == "separate" {
				status = "local"
			}
			g.Edges = append(g.Edges, scopeEdge{i + 1, n.ID, relation, status})
		}
	}
	return g
}

func (g scopeGraph) relation(units []passageUnit, n scopeNode, anchor int, ancestors map[int]bool, refs []namedScope, omit string) (string, string) {
	section := n.SectionID
	if n.Level != 0 {
		section = n.ID
	}
	descendant, exception, general := false, 0, false
	for h := n.ID; h != 0; h = g.Nodes[h-1].SectionID {
		text := scopeTitle(units[h-1].Text)
		for _, ref := range refs {
			if ref.pattern == nil || ref.pattern.MatchString(text) {
				if ref.duplicate || ref.pattern == nil {
					return "ambiguous_reference", "unresolved"
				}
				return "reference", "local"
			}
		}
		general = general || scopeGeneral.MatchString(text)
		descendant = descendant || h == anchor
		if g.Nodes[h-1].Level != 0 && g.Nodes[h-1].Role == "exception" {
			exception = h
		}
	}
	switch {
	case omit != "ambiguity" && scopeAmbiguous.MatchString(units[n.ID-1].Text):
		return "ambiguous_reference", "unresolved"
	case general:
		return "general", "local"
	case section == anchor:
		return "same", "local"
	case section == 0:
		return "preamble", "local"
	case ancestors[section]:
		if omit == "inheritance" {
			return "ancestor", "separate"
		}
		return "ancestor", "local"
	case exception != 0:
		parent := g.Nodes[exception-1].SectionID
		if !adaptiveSection.MatchString(strings.TrimSpace(units[exception-1].Text)) {
			return "exception_section", "unresolved"
		}
		if omit == "inheritance" && parent != anchor && ancestors[parent] {
			return "exception_section", "separate"
		}
		if parent == anchor || ancestors[parent] {
			return "exception_section", "local"
		}
		if parent == 0 {
			return "exception_section", "unresolved"
		}
		return "exception_section", "separate"
	case descendant:
		// A child can narrow its own procedure. Do not silently propagate it
		// up to the parent. A fragment without a subject stays open.
		if n.Role == "exception" && scopeFragment.MatchString(strings.TrimSpace(units[n.ID-1].Text)) {
			return "descendant", "unresolved"
		}
		return "descendant", "separate"
	case anchor == 0:
		return "other", "unresolved"
	case g.Nodes[anchor-1].SectionID == g.Nodes[section-1].SectionID:
		return "sibling", "separate"
	default:
		return "other", "separate"
	}
}
