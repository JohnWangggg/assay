package cli

import (
	"bytes"
	"context"
	"encoding/json"
	strict "encoding/json/v2"
	"strings"

	"github.com/spf13/cobra"

	"github.com/johnwangggg/assay/internal/llm"
)

type passageOrder struct {
	EvidenceID int    `json:"evidence_id"`
	Scope      string `json:"scope"`
	Before     string `json:"before"`
	After      string `json:"after"`
}

type groundingKey struct{}
type passageRolesKey struct{}
type passageFactsKey struct{}
type passageAdaptiveKey struct{}

type passageCandidate struct {
	passageOrder
	Grounding    *actionGrounding `json:"grounding,omitempty"`
	AnchorReview *anchorReview    `json:"anchor_review,omitempty"`
	Digest       string           `json:"candidate_sha256"`
	AnchorLine   int              `json:"anchor_line"`
	Conditions   []int            `json:"condition_ids,omitempty"`
	Exceptions   []int            `json:"exception_ids,omitempty"`
	Conflict     bool             `json:"conflict"`
	Opposes      []int            `json:"opposes_candidates,omitempty"`
	CriticID     int              `json:"critic_evidence_id,omitempty"`
	Semantics    semanticResult   `json:"semantics"`
	Critic       *criticResult    `json:"critic,omitempty"`
	Facts        *factReview      `json:"facts,omitempty"`
	Adaptive     *adaptiveReport  `json:"adaptive,omitempty"`
}

type passageReport struct {
	RoleProbe    *roleProbe         `json:"role_probe,omitempty"`
	Roles        []documentRole     `json:"roles,omitempty"`
	ScopeGraph   *scopeGraph        `json:"scope_graph,omitempty"`
	Status       string             `json:"status"`
	SourceSHA256 string             `json:"source_sha256"`
	Units        []passageUnit      `json:"units"`
	Requested    []int              `json:"requested_ids,omitempty"`
	Skipped      []int              `json:"skipped_ids,omitempty"`
	Uncovered    []int              `json:"uncovered_ids,omitempty"`
	Candidates   []passageCandidate `json:"candidates,omitempty"`
}

func inspectPassages(ctx context.Context, source []byte, revision string, extractor, critic llm.Stage) (passageReport, bool) {
	return runPassages(ctx, source, revision, extractor, critic, nil)
}

func proposePassages(ctx context.Context, source []byte, revision string, data []byte, critic llm.Stage) (passageReport, bool) {
	if len(data) == 0 || len(data) > methodLimit {
		return passageReport{}, false
	}
	return runPassages(ctx, source, revision, nil, critic, data)
}

func runPassages(ctx context.Context, source []byte, revision string, extractor, critic llm.Stage, data []byte) (passageReport, bool) {
	var invalid passageReport
	if !safeMethodDocument(source) || !methodRevision.MatchString(revision) || !methodText(revision, false) || ctx.Err() != nil {
		return invalid, false
	}
	var cues []scopeOmittedCue
	var observe func(int, string, string)
	if ctx.Value(passageScopeKey{}) == true {
		observe = func(line int, region, text string) {
			if scopeRole(text) != "" {
				cues = append(cues, scopeOmittedCue{line, region})
			}
		}
	}
	units := indexPassagesWithOmissions(source, observe)
	r := passageReport{Status: "directory", SourceSHA256: methodHash(source), Units: units}
	if ctx.Value(passageRolesKey{}) == true {
		r.Roles = documentRoles(source, units)
	}
	if observe != nil {
		graph := buildScopeGraph(units, nil)
		graph.OmittedCues = cues
		r.ScopeGraph = &graph
	}
	if data == nil && extractor == nil {
		return r, critic == nil
	}
	r.Status = "candidates_only"
	var orders []passageOrder
	requested := make(map[int]bool)
	if extractor != nil {
		var ok bool
		orders, r.Requested, ok = extractPassages(ctx, units, extractor)
		if !ok {
			return invalid, false
		}
		for _, id := range r.Requested {
			requested[id] = true
		}
	} else {
		var p struct {
			SourceSHA256 string         `json:"source_sha256"`
			Candidates   []passageOrder `json:"candidates"`
		}
		if strict.Unmarshal(data, &p, strict.RejectUnknownMembers(true)) != nil || p.SourceSHA256 != r.SourceSHA256 {
			return invalid, false
		}
		orders = p.Candidates
	}
	if orders == nil || len(orders) > 3 {
		return invalid, false
	}
	// Validate the entire batch before passing even the first item to a critic.
	var rules []methodRule
	covered := make(map[int]bool)
	for _, order := range orders {
		id := order.EvidenceID
		if id < 1 || id > len(units) || (extractor != nil && !requested[id]) {
			return invalid, false
		}
		u := units[id-1]
		if u.Kind != "step" && u.Kind != "paragraph" {
			return invalid, false
		}
		anchor, _, _ := strings.Cut(u.Text, "\n")
		rule := methodRule{Version: "v1", Review: "draft", SourceSHA256: r.SourceSHA256, Revision: revision, Anchor: anchor, Rationale: "Candidate for manual review", Scope: order.Scope, Before: order.Before, After: order.After}
		if rule.anchorLine(source) != u.Start || bytes.Count(source, []byte(anchor)) != 1 {
			return invalid, false
		}
		_, conditions, exceptions := passageContext(units, id)
		c := passageCandidate{passageOrder: order, AnchorLine: u.Start, Conditions: conditions, Exceptions: exceptions, Semantics: methodSemantics(rule, source)}
		// Bind the location and interpretation without emitting a review credential.
		identity, _ := json.Marshal([]any{"passage-v1", rule.digest(), id, u.Start, u.End})
		c.Digest = methodHash(identity)
		if len(conditions)+len(exceptions) > 0 && c.Semantics.Status == "supported" {
			c.Semantics = semanticResult{"insufficient", "qualified_context"}
		}
		for i, prior := range r.Candidates {
			if prior.passageOrder == order {
				return invalid, false
			}
			if prior.Scope == order.Scope && prior.Before == order.After && prior.After == order.Before {
				// Opposites may even cite the same passage. Use candidate
				// ordinals, not passage IDs, to keep both interpretations.
				r.Candidates[i].Conflict = true
				r.Candidates[i].Opposes = append(prior.Opposes, len(r.Candidates)+1)
				c.Conflict = true
				c.Opposes = append(c.Opposes, i+1)
			}
		}
		r.Candidates = append(r.Candidates, c)
		rules = append(rules, rule)
		covered[id] = true
		if extractor == nil && !requested[id] {
			requested[id] = true
			r.Requested = append(r.Requested, id)
		}
	}
	for _, u := range units {
		if !requested[u.ID] {
			r.Skipped = append(r.Skipped, u.ID)
		}
		if !covered[u.ID] {
			r.Uncovered = append(r.Uncovered, u.ID)
		}
	}
	if r.ScopeGraph != nil && len(r.Candidates) > 0 {
		*r.ScopeGraph = buildScopeGraph(units, r.Candidates)
		r.ScopeGraph.OmittedCues = cues
	}
	if len(r.Roles) != 0 {
		for i, rule := range rules {
			reading := reviewRoleAnchor(r.Candidates[i], rule.Anchor, r.Roles)
			r.Candidates[i].AnchorReview = &reading
		}
	}
	if stage, ok := ctx.Value(groundingKey{}).(llm.Stage); ok {
		for i, rule := range rules {
			c := &r.Candidates[i]
			reading := groundAction(ctx, stage, source, units, rule, c.EvidenceID)
			c.Grounding = &reading
		}
	}
	if critic != nil {
		for i, rule := range rules {
			c := &r.Candidates[i]
			if ctx.Value(passageFactsKey{}) == true {
				facts := reviewFacts(ctx, rule, source, c.EvidenceID, units, critic)
				c.Facts = assembleReview(rule, *c, facts)
				continue
			}
			reviewCtx := ctx
			if ctx.Value(passageAdaptiveKey{}) == true {
				reviewCtx = llm.WithSingleAttempt(ctx)
			}
			result := reviewPassage(reviewCtx, rule, source, c.EvidenceID, units, critic)
			if result.Joint == "both_supported" && (c.Semantics.Status != "supported" || c.Conflict) {
				result.Joint = "uncertain"
			}
			if result.EvidenceLine > 0 {
				for _, u := range units {
					if u.Start == result.EvidenceLine {
						c.CriticID = u.ID
						break
					}
				}
			}
			c.Critic = &result
			if ctx.Value(passageAdaptiveKey{}) == true {
				extra := followAdaptive(reviewCtx, rule, source, c.EvidenceID, units, result, critic)
				c.Adaptive = &extra
			}
		}
	}
	return r, true
}

func newMethodPassagesCmd() *cobra.Command {
	var revision, proposal, model, challenge, roleModel, groundModel string
	var constrained, facts, adaptive, scoped, roles bool
	cmd := &cobra.Command{Use: "passages <source-file>", Short: "Index external passages or propose orders for manual review", RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		if len(args) != 1 || !methodRevision.MatchString(revision) || !methodText(revision, false) ||
			f.Changed("proposal") && strings.TrimSpace(proposal) == "" || f.Changed("local-model") && strings.TrimSpace(model) == "" || f.Changed("critic-model") && strings.TrimSpace(challenge) == "" ||
			f.Changed("role-model") && (strings.TrimSpace(roleModel) == "" || !constrained || !roles || model != "" || challenge != "") ||
			f.Changed("ground-model") && (strings.TrimSpace(groundModel) == "" || !constrained || !roles || proposal == "" || model != "" || challenge != "" || roleModel != "") ||
			constrained && model == "" && challenge == "" && roleModel == "" && groundModel == "" || (facts || adaptive) && (!constrained || challenge == "") || facts && adaptive ||
			proposal != "" && model != "" || challenge != "" && proposal == "" && model == "" {
			return invalidMethod(cmd)
		}
		source := readObservation(args[0], methodLimit)
		if !safeMethodDocument(source) {
			return invalidMethod(cmd)
		}
		var extractor, critic llm.Stage
		var budget *llm.BudgetTracker
		if model != "" {
			client := localMethodStage(cmd, model)
			if client == nil {
				return invalidMethod(cmd)
			}
			extractor, budget = client, client.Tracker()
		}
		if challenge != "" {
			client := localMethodStage(cmd, challenge)
			if client == nil {
				return invalidMethod(cmd)
			}
			if budget != nil {
				client.SetBudgetTracker(budget)
			}
			critic = client
		}
		ctx := cmd.Context()
		if groundModel != "" {
			client := localMethodStage(cmd, groundModel)
			if client == nil {
				return invalidMethod(cmd)
			}
			ctx = context.WithValue(ctx, groundingKey{}, client)
			ctx = context.WithValue(ctx, chooseActionsKey{}, true)
		}
		if roles {
			ctx = context.WithValue(ctx, passageRolesKey{}, true)
		}
		if scoped {
			ctx = scopedPassageContext(ctx)
		}
		if constrained {
			ctx = constrainedPassageContext(ctx)
		}
		if facts {
			ctx = context.WithValue(ctx, passageFactsKey{}, true)
		}
		if adaptive {
			ctx = context.WithValue(ctx, passageAdaptiveKey{}, true)
		}
		var report passageReport
		var ok bool
		if proposal != "" {
			report, ok = proposePassages(ctx, source, revision, observationInput(proposal, methodLimit, cmd.InOrStdin()), critic)
		} else {
			report, ok = inspectPassages(ctx, source, revision, extractor, critic)
		}
		if !ok {
			return invalidMethod(cmd)
		}
		if roleModel != "" {
			client := localMethodStage(cmd, roleModel)
			if client == nil {
				return invalidMethod(cmd)
			}
			probe := probeRoles(ctx, source, client)
			report.RoleProbe = &probe
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(report)
	}}
	cmd.Flags().StringVar(&groundModel, "ground-model", "", "Locate and check two actions with a local gateway (requires --proposal --roles --constrained)")
	cmd.Flags().StringVar(&roleModel, "role-model", "", "Local review of unidentified prose only (requires --roles and --constrained)")
	cmd.Flags().BoolVar(&roles, "roles", false, "Show document roles and anchor event mentions for manual inspection")
	cmd.Flags().BoolVar(&scoped, "scope-graph", false, "Show section and restriction links and use them for adaptive follow-up")
	cmd.Flags().BoolVar(&adaptive, "adaptive", false, "Ask at most one targeted follow-up after the critic (requires --critic-model and --constrained)")
	cmd.Flags().BoolVar(&facts, "facts", false, "Review six evidence dimensions separately (requires --critic-model and --constrained)")
	cmd.Flags().BoolVar(&constrained, "constrained", false, "Require JSON Schema generation on local OpenAI-compatible models")
	cmd.Flags().StringVar(&revision, "revision", "", "Source revision identifier")
	cmd.Flags().StringVar(&proposal, "proposal", "", "Digest-bound candidate JSON file or - for stdin")
	cmd.Flags().StringVar(&model, "local-model", "", "Named local extraction gateway")
	cmd.Flags().StringVar(&challenge, "critic-model", "", "Named local review gateway")
	return cmd
}
