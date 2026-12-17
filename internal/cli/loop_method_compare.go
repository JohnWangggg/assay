package cli

import (
	"encoding/json"
	"regexp"

	"github.com/spf13/cobra"
)

var methodCommunity = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

type comparisonEntry struct {
	Index     int            `json:"index"`
	Review    string         `json:"review"`
	Semantics semanticResult `json:"semantics"`
	Duplicate int            `json:"duplicate_of,omitempty"`
	Line      int            `json:"anchor_line"`
}

type methodPair struct {
	Left      int    `json:"left"`
	Right     int    `json:"right"`
	Relation  string `json:"relation"`
	Direction string `json:"direction"`
}

type methodComparison struct {
	Entries       []comparisonEntry `json:"entries"`
	Pairs         []methodPair      `json:"pairs"`
	Eligible      int               `json:"eligible"`
	Duplicates    int               `json:"duplicates"`
	Excluded      int               `json:"excluded"`
	SameCommunity int               `json:"same_community_pairs"`
	Limitations   []string          `json:"limitations"`
}

func compareMethods(rules, sources, communities []string) *methodComparison {
	if len(rules) < 2 || len(rules) > 16 || len(rules) != len(sources) || len(rules) != len(communities) {
		return nil
	}
	out := &methodComparison{Pairs: []methodPair{}, Limitations: []string{"self_reported_communities", "candidate_pairs_only", "no_independence_or_benefit_inferred"}}
	// The same bytes cannot vote as two communities, even when the declared
	// revisions, quotes or rationales differ. Preserve genuinely distinct
	// claims from one document without counting repeated interpretations.
	owners := map[string]string{}
	seen := map[[4]string]int{}
	kept := make([]methodRule, len(rules))
	for i, path := range rules {
		if path == "-" || sources[i] == "-" || !methodCommunity.MatchString(communities[i]) {
			return nil
		}
		source := readObservation(sources[i], methodLimit)
		r, line := parseMethodRule(readObservation(path, methodLimit), source)
		if line == 0 {
			return nil
		}
		if owner := owners[r.SourceSHA256]; owner != "" && owner != communities[i] {
			return nil
		}
		owners[r.SourceSHA256] = communities[i]
		item := comparisonEntry{Index: i + 1, Review: r.Review, Semantics: methodSemantics(r, source), Line: line}
		key := [4]string{r.SourceSHA256, r.Scope, r.Before, r.After}
		switch {
		case item.Semantics.Status != "supported":
			out.Excluded++
		case seen[key] != 0:
			item.Duplicate = seen[key]
			out.Duplicates++
		default:
			seen[key] = i + 1
			kept[i] = r
			out.Eligible++
		}
		out.Entries = append(out.Entries, item)
	}
	for i, a := range kept {
		if a.Scope == "" {
			continue
		}
		for j := i + 1; j < len(kept); j++ {
			b := kept[j]
			p := methodPair{Left: i + 1, Right: j + 1}
			switch {
			case a.Before == b.Before && a.After == b.After:
				p.Relation, p.Direction = "overlap", "same"
			case a.Before == b.After && a.After == b.Before:
				p.Relation, p.Direction = "conflict_candidate", "opposite"
			default:
				continue
			}
			if communities[i] == communities[j] {
				out.SameCommunity++
				continue
			}
			if a.Scope != b.Scope {
				p.Relation = "scope_difference"
			}
			out.Pairs = append(out.Pairs, p)
		}
	}
	return out
}

func newMethodCompareCmd() *cobra.Command {
	var rules, sources, communities []string
	cmd := &cobra.Command{Use: "compare", Short: "Compare source-backed candidate orders across declared communities", RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 0 {
			return invalidMethod(cmd)
		}
		r := compareMethods(rules, sources, communities)
		if r == nil {
			return invalidMethod(cmd)
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(r)
	}}
	cmd.Flags().StringArrayVar(&rules, "rule", nil, "Draft or reviewed rule file (repeat in source order)")
	cmd.Flags().StringArrayVar(&sources, "method-source", nil, "Original document for each rule")
	cmd.Flags().StringArrayVar(&communities, "community", nil, "Declared community slug for each rule")
	return cmd
}
