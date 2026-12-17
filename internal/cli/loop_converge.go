package cli

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

type convergenceSource struct {
	Index     int    `json:"index"`
	SHA       string `json:"source_sha256"`
	Community int    `json:"community"`
	Origin    int    `json:"declared_origin,omitempty"`
	Duplicate int    `json:"duplicate_of,omitempty"`
}

type practiceLead struct {
	Source    int    `json:"source"`
	Line      int    `json:"line"`
	Section   int    `json:"heading_line,omitempty"`
	Marker    int    `json:"marker_line,omitempty"`
	Stance    string `json:"stance"`
	Condition string `json:"condition"`
	Wording   int    `json:"same_wording_as,omitempty"`
}

type leadPair struct {
	Left       int    `json:"left"`
	Right      int    `json:"right"`
	Provenance string `json:"provenance"`
	Scope      string `json:"scope"`
	Reading    string `json:"reading"`
}

type practiceFamily struct {
	Practice    string         `json:"practice"`
	Documents   int            `json:"documents"`
	Communities int            `json:"communities"`
	Wordings    int            `json:"wordings"`
	Leads       []practiceLead `json:"leads"`
	Pairs       []leadPair     `json:"pairs"`
}

type convergenceReport struct {
	// Derived while source bytes are available, never serialized or used to
	// change the existing comparison, review digest or decision history.
	needsScope map[[2]int]bool
	cueHashes  map[[2]int]string
	Status     string              `json:"status"`
	Sources    []convergenceSource `json:"sources"`
	Duplicates int                 `json:"duplicate_documents"`
	Families   []practiceFamily    `json:"families"`
	Limits     []string            `json:"limitations"`
}

// No transitive closure. A common practice is a search key, not an
// equivalence class. Unknown conditions cannot establish agreement.
func compareLeads(a, b practiceLead, sameWords bool, sources []convergenceSource) leadPair {
	x, y := sources[a.Source-1], sources[b.Source-1]
	p := leadPair{Provenance: "independence_unknown", Scope: "unresolved", Reading: "related"}
	switch {
	case a.Source == b.Source:
		p.Provenance = "same_document"
	case x.Origin != 0 && x.Origin == y.Origin:
		p.Provenance = "shared_declared_origin"
	case sameWords:
		p.Provenance = "same_wording"
	case x.Community == y.Community:
		p.Provenance = "same_community"
	}
	known := func(s string) bool { return s != "unspecified" && s != "other_condition" }
	if known(a.Condition) && known(b.Condition) {
		switch {
		case a.Condition == b.Condition:
			p.Scope = "same_cue"
		case a.Condition == "always" || b.Condition == "always":
			p.Scope = "possible_overlap"
		default:
			p.Scope = "different_cues"
		}
	}
	if a.Stance != b.Stance {
		p.Reading = "opposing_advice"
		if p.Scope == "same_cue" || p.Scope == "possible_overlap" {
			p.Reading = "conflict_candidate"
		}
	} else if p.Scope == "same_cue" {
		p.Reading = "overlap_candidate"
	}
	return p
}

func sourceOrdinal(key string, ids map[string]int) int {
	if ids[key] == 0 {
		ids[key] = len(ids) + 1
	}
	return ids[key]
}

// Preserve distinct contexts even when two lines have the same wording.
func finishFamily(g *practiceFamily, words []string, sources []convergenceSource) {
	docs, communities, first := map[int]bool{}, map[int]bool{}, map[string]int{}
	g.Pairs = []leadPair{}
	for i, a := range g.Leads {
		docs[a.Source] = true
		communities[sources[a.Source-1].Community] = true
		if prior := first[words[i]]; prior != 0 {
			g.Leads[i].Wording = prior
		} else {
			first[words[i]] = i + 1
		}
		for j := i + 1; j < len(g.Leads); j++ {
			pair := compareLeads(a, g.Leads[j], words[i] == words[j], sources)
			pair.Left, pair.Right = i+1, j+1
			g.Pairs = append(g.Pairs, pair)
		}
	}
	g.Documents, g.Communities, g.Wordings = len(docs), len(communities), len(first)
}

func converge(inputs [][]byte, communities, origins []string) *convergenceReport {
	if len(inputs) < 2 {
		return nil
	}
	return comparePracticeSources(inputs, communities, origins)
}

// A single guide can be inspected by learn without inventing a peer.
func comparePracticeSources(inputs [][]byte, communities, origins []string) *convergenceReport {
	if len(inputs) == 0 || len(inputs) > 64 || len(communities) != len(inputs) || len(origins) != 0 && len(origins) != len(inputs) {
		return nil
	}
	r := &convergenceReport{Status: "review_only", Families: []practiceFamily{}, Limits: []string{"self_reported_provenance", "line_level_cues", "no_independence_or_benefit_inferred"}}
	seen, labels, roots := map[string]int{}, map[string]int{}, map[string]int{}
	for i, src := range inputs {
		if !methodCommunity.MatchString(communities[i]) || !safeMethodDocument(src) {
			return nil
		}
		s := convergenceSource{Index: i + 1, SHA: methodHash(src), Community: sourceOrdinal(communities[i], labels)}
		if len(origins) != 0 && origins[i] != "-" {
			if !methodCommunity.MatchString(origins[i]) {
				return nil
			}
			s.Origin = sourceOrdinal(origins[i], roots)
		}
		if prior := seen[s.SHA]; prior != 0 {
			s.Duplicate = prior
			r.Duplicates++
		} else {
			seen[s.SHA] = s.Index
		}
		r.Sources = append(r.Sources, s)
	}
	return clusterPractices(inputs, r)
}

func clusterPractices(inputs [][]byte, r *convergenceReport) *convergenceReport {
	groups := map[string]*practiceFamily{}
	words := map[string][]string{}
	var names []string
	for i, src := range inputs {
		if r.Sources[i].Duplicate != 0 {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
		var block adviceBlock
		for _, row := range documentRoles(src, indexPassages(src)) {
			if row.UnitID == 0 {
				continue
			}
			line := lines[row.Start-1]
			if block.skip(row, line) {
				continue
			}
			kind, stance, condition := convergenceCue(line, row.Role)
			if kind == "" {
				continue
			}
			// Here "if" states the verification prerequisite, not a task scope.
			// Still check the original heading for restrictions.
			scopeLine := line
			if kind == "verify_before_done" && freshVerification.MatchString(line) {
				scopeLine = ""
			}
			if discoveryCondition(scopeLine, lines, block.heading) {
				if r.needsScope == nil {
					r.needsScope = map[[2]int]bool{}
				}
				r.needsScope[[2]int{i + 1, row.Start}] = true
			}
			g := groups[kind]
			if g == nil {
				g = &practiceFamily{Practice: kind}
				groups[kind] = g
				names = append(names, kind)
			}
			if len(g.Leads) >= 64 {
				return nil
			}
			lead := practiceLead{i + 1, row.Start, block.heading, block.marker, stance, condition, 0}
			g.Leads = append(g.Leads, lead)
			if r.cueHashes == nil {
				r.cueHashes = map[[2]int]string{}
			}
			r.cueHashes[[2]int{lead.Source, lead.Line}] = practiceCueDigest(kind, lead, lines)
			key := strings.Join(strings.Fields(strings.ToLower(passageStep.ReplaceAllString(strings.TrimSpace(line), ""))), " ")
			words[kind] = append(words[kind], key)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		finishFamily(groups[name], words[name], r.Sources)
		r.Families = append(r.Families, *groups[name])
	}
	return r
}

func newConvergeCmd() *cobra.Command {
	var communities, origins []string
	cmd := &cobra.Command{Use: "converge <source-file...>", Short: "Compare related practice statements without ranking their sources", RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) < 2 || len(args) > 64 || len(args) != len(communities) || len(origins) != 0 && len(origins) != len(args) {
			return invalidMethod(cmd)
		}
		inputs := make([][]byte, len(args))
		for i, path := range args {
			if path == "-" {
				return invalidMethod(cmd)
			}
			inputs[i] = readObservation(path, methodLimit)
		}
		r := converge(inputs, communities, origins)
		if r == nil {
			return invalidMethod(cmd)
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(r)
	}}
	cmd.Flags().StringArrayVar(&communities, "community", nil, "One declared community slug per file, in input order")
	cmd.Flags().StringArrayVar(&origins, "origin", nil, "Optional lineage slug per file, use - for unknown")
	return cmd
}
