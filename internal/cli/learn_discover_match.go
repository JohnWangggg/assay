package cli

import "regexp"

// A before/after ordering does not by itself restrict the task domain.
// Where a conditional trigger cannot be checked from a log, withhold it.
var discoveryRestricted = regexp.MustCompile(`(?i)\b(if|when|whenever|only|during|for|except|unless|high[- ]risk|low[- ]risk|prototype|experimental|migration|production only)\b|仅|如果|若|当|除非|高风险|低风险|原型|迁移|场景下|情况下`)

func discoveryCondition(line string, lines []string, heading int) bool {
	return discoveryRestricted.MatchString(line) || heading > 0 && discoveryRestricted.MatchString(lines[heading-1])
}

// A candidate is a question for review. The same task can inform two
// different questions but never contributes twice to the same denominator.
type discoveryReport struct {
	observed     *observationReport
	Alma         *almaCoverage      `json:"alma_coverage,omitempty"`
	Status       string             `json:"status"`
	Demo         bool               `json:"demo"`
	Source       string             `json:"source"`
	Sessions     int                `json:"sessions"`
	Duplicates   int                `json:"duplicate_sessions"`
	Tasks        int                `json:"tasks"`
	Corrected    int                `json:"with_correction"`
	Quiet        int                `json:"without_correction"`
	Unclassified int                `json:"correction_unknown"`
	Rework       int                `json:"rework_candidates"`
	External     *convergenceReport `json:"external"`
	Patterns     []discoveryPattern `json:"patterns"`
	Candidates   int                `json:"candidates"`
	Limits       []string           `json:"limitations"`
}

type discoveryPattern struct {
	Practice             string          `json:"practice"`
	Status               string          `json:"status"`
	Evidence             []discoveryTask `json:"local_evidence"`
	Matches              int             `json:"matched"`
	Differences          int             `json:"different"`
	QuietDifferences     int             `json:"different_without_correction"`
	CorrectedDifferences int             `json:"different_with_correction"`
	Unknown              int             `json:"unknown"`
	Anchors              []practiceLead  `json:"support"`
	Against              []practiceLead  `json:"opposing"`
	Conditional          []practiceLead  `json:"scope_unverified,omitempty"`
	Scope                string          `json:"scope"`
	Question             string          `json:"question,omitempty"`
	Exception            string          `json:"possible_counterexample,omitempty"`
	Next                 string          `json:"next,omitempty"`
}

type discoveryTask struct {
	File        int    `json:"file,omitempty"`
	Task        int    `json:"task"`
	Request     int    `json:"request,omitempty"`
	Positions   []int  `json:"evidence_positions,omitempty"`
	Corrections []int  `json:"corrections,omitempty"`
	Claim       int    `json:"first_claim,omitempty"`
	Order       string `json:"order"`
}

func discoverOrders(c *convergenceReport, local *observationReport) *discoveryReport {
	if c == nil || local == nil || local.episodeCounts == nil || len(local.Cases) > 4096 {
		return nil
	}
	r := newDiscovery(c, local.Source)
	r.observed = local
	if local.Alma != nil && local.Alma.Pages > 1 {
		coverage := *local.Alma
		coverage.Events = nil
		r.Alma = &coverage
		r.Limits = append(r.Limits, local.Limits...)
	}
	r.Sessions = local.Sessions
	r.Duplicates = local.Stats.Duplicates
	first := discoveryPattern{Practice: "test_first", Scope: "reproducible_defect"}
	verify := discoveryPattern{Practice: "verify_before_done", Scope: "checkable_fix"}
	for _, task := range local.Cases {
		if !task.Candidate {
			continue
		}
		r.Tasks++
		if len(task.Corrections) > 0 {
			r.Corrected++
		} else {
			r.Quiet++
		}
		if task.Rework {
			r.Rework++
		}
		row := discoveryTask{File: task.File, Task: task.Number, Request: task.Request, Positions: task.Evidence, Corrections: task.Corrections, Claim: task.firstClaim, Order: "unknown"}
		switch task.Order {
		case "fail_first":
			if len(task.Evidence) == 6 {
				row.Order = "matched"
			}
		case "edit_first":
			if len(task.Evidence) == 4 {
				row.Order = "different"
			}
		}
		first.add(row)
		// The observer only has a passing check for a complete known order.
		// Never infer a missing check from a claim with incomplete tool history.
		if row.Order != "unknown" && row.Claim > 0 {
			pass := task.Evidence[len(task.Evidence)-1]
			switch {
			case pass < row.Claim:
				row.Order = "matched"
			case pass > row.Claim:
				row.Order = "different"
			default:
				row.Order = "unknown"
			}
		} else {
			row.Order = "unknown"
		}
		verify.add(row)
	}
	r.match(first, 0, 0)
	r.match(verify, 0, 0)
	return r
}

func (p *discoveryPattern) add(t discoveryTask) {
	p.Evidence = append(p.Evidence, t)
	switch t.Order {
	case "matched":
		p.Matches++
	case "different":
		p.Differences++
		if t.File > 0 {
			if len(t.Corrections) > 0 {
				p.CorrectedDifferences++
			} else {
				p.QuietDifferences++
			}
		}
	default:
		p.Unknown++
	}
}

// A manual sheet is bound to one supporting line. Retain objections even
// when their scope differs. Neither a mirror nor a peer supplies more tasks.
func (r *discoveryReport) match(p discoveryPattern, focus, line int) {
	for _, f := range r.External.Families {
		if f.Practice != p.Practice {
			continue
		}
		for _, a := range f.Leads {
			if a.Stance == "oppose" {
				p.Against = append(p.Against, a)
				continue
			}
			if a.Stance != "support" || focus != 0 && (a.Source != focus || a.Line != line) {
				continue
			}
			if focus == 0 && r.External.needsScope[[2]int{a.Source, a.Line}] {
				p.Conditional = append(p.Conditional, a)
				continue
			}
			p.Anchors = append(p.Anchors, a)
		}
	}
	switch {
	case len(p.Anchors) == 0 && len(p.Conditional) > 0:
		p.Status = "scope_unverified"
	case len(p.Anchors) == 0:
		p.Status = "no_anchor"
	case p.Differences >= 2:
		p.Status = "review_candidate"
		r.Candidates++
		p.Question = "ask_" + p.Practice
		p.Exception = "exception_" + p.Practice
		p.Next = "review_comparable_tasks"
	case p.Differences == 1:
		p.Status = "single_difference"
	case p.Unknown > 0 || p.Matches == 0:
		p.Status = "insufficient_evidence"
	default:
		p.Status = "observed_alignment"
	}
	r.Patterns = append(r.Patterns, p)
}

func newDiscovery(c *convergenceReport, kind string) *discoveryReport {
	return &discoveryReport{Status: "review_only", Source: kind, External: c, Patterns: []discoveryPattern{}, Limits: []string{"supplied_sample_only", "heuristic_task_boundaries", "scope_needs_review", "no_correction_is_not_success", "no_benefit_inferred"}}
}
