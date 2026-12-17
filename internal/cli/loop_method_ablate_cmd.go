package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

const ablationLimit = 1 << 20

var ablationKinds = [...]string{"same", "parent", "child", "sibling", "reference", "ambiguous"}

type ablationCase struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Source        string `json:"source"`
	Anchor        string `json:"anchor"`
	Before        string `json:"before"`
	After         string `json:"after"`
	Scope         string `json:"scope"`
	QualifierLine int    `json:"qualifier_line"`
	Relation      string `json:"relation"`
}

func (c ablationCase) rule() methodRule {
	return methodRule{Version: "v1", Revision: "scope-check", Rationale: "Scope evaluation", SourceSHA256: methodHash([]byte(c.Source)), Anchor: c.Anchor, Scope: c.Scope, Before: c.Before, After: c.After}
}

func (c ablationCase) target() string {
	switch c.Relation {
	case "applies":
		return "local"
	case "separate":
		return "separate"
	case "unknown":
		return "unresolved"
	}
	return ""
}

func readAblationSuite(path string) ([]ablationCase, bool) {
	return parseAblationSuite(readObservation(path, ablationLimit))
}

func parseAblationSuite(data []byte) ([]ablationCase, bool) {
	var suite struct {
		Version string         `json:"version"`
		Cases   []ablationCase `json:"cases"`
	}
	if len(data) > ablationLimit || strict.Unmarshal(data, &suite, strict.RejectUnknownMembers(true)) != nil || suite.Version != "v1" || len(suite.Cases) == 0 || len(suite.Cases) > 128 {
		return nil, false
	}
	ids := make(map[string]bool)
	// Relabeling the same link must not give it another vote.
	type link struct {
		source, anchor string
		line           int
	}
	seen := make(map[link]bool)
	for _, c := range suite.Cases {
		src := []byte(c.Source)
		if !methodRevision.MatchString(c.ID) || !methodText(c.ID, false) || ids[c.ID] || !slices.Contains(ablationKinds[:], c.Kind) || c.target() == "" || !safeMethodDocument(src) {
			return nil, false
		}
		text := strings.ReplaceAll(c.Source, "\r\n", "\n")
		lines := strings.Split(text, "\n")
		a, q := c.rule().anchorLine(src), c.QualifierLine
		key := link{text, c.Anchor, q}
		if strings.ContainsRune(text, '\r') || seen[key] || a == 0 || lines[a-1] != c.Anchor || strings.Count(text, c.Anchor) != 1 ||
			q < 1 || q > len(lines) || q == a || strings.TrimSpace(lines[q-1]) == "" {
			return nil, false
		}
		for i, line := range lines {
			if i+1 != q && line == lines[q-1] {
				return nil, false
			}
		}
		ids[c.ID], seen[key] = true, true
	}
	return suite.Cases, true
}

type ablationArm struct {
	Omit        string `json:"omit"`
	Correct     int    `json:"correct"`
	FullGains   int    `json:"full_gains"`
	FullLosses  int    `json:"full_losses"`
	ChangedRows []int  `json:"changed_rows"`
}

type ablationGroup struct {
	Kind        string        `json:"kind"`
	Rows        int           `json:"rows"`
	Unmapped    int           `json:"unmapped"`
	FullCorrect int           `json:"full_correct"`
	Ablations   []ablationArm `json:"ablations"`
}

type ablationReport struct {
	ablationGroup
	Groups []ablationGroup `json:"groups"`
}

func newAblationGroup(kind string) ablationGroup {
	g := ablationGroup{Kind: kind}
	for _, omit := range scopeOmissions {
		g.Ablations = append(g.Ablations, ablationArm{Omit: omit, ChangedRows: []int{}})
	}
	return g
}

// Only the physical start of a unit can serve as an evidence location.
func (c ablationCase) inputs() (methodRule, []passageUnit, int, int) {
	src := []byte(c.Source)
	r, units := c.rule(), indexPassages(src)
	anchor, id, q := r.anchorLine(src), 0, 0
	for _, u := range units {
		if u.Start == anchor {
			id = u.ID
		}
		if u.Start == c.QualifierLine {
			q = u.ID
		}
	}
	return r, units, id, q
}

func ablationStatus(g scopeGraph, q int) string {
	for _, e := range g.Edges {
		if e.CandidateID == 1 && e.UnitID == q {
			return e.Status
		}
	}
	return "missing"
}

func scoreAblations(rows []ablationCase) ablationReport {
	out := ablationReport{ablationGroup: newAblationGroup("all")}
	for _, kind := range ablationKinds {
		out.Groups = append(out.Groups, newAblationGroup(kind))
	}
	for i, c := range rows {
		groups := []*ablationGroup{&out.ablationGroup, &out.Groups[slices.Index(ablationKinds[:], c.Kind)]}
		r, units, id, q := c.inputs()
		mapped := q != 0 && validNumberedInput(r, []byte(c.Source), id, units)
		for _, g := range groups {
			g.Rows++
			if !mapped {
				g.Unmapped++
			}
		}
		if !mapped {
			continue
		}
		candidates := []passageCandidate{{passageOrder: passageOrder{id, r.Scope, r.Before, r.After}}}
		full := ablationStatus(buildScopeGraph(units, candidates), q)
		want := c.target()
		for _, g := range groups {
			if full == want {
				g.FullCorrect++
			}
		}
		for j, omit := range scopeOmissions {
			status := ablationStatus(ablatedScopeGraph(units, candidates, omit), q)
			for _, g := range groups {
				arm := &g.Ablations[j]
				if status == want {
					arm.Correct++
				}
				if status != full {
					arm.ChangedRows = append(arm.ChangedRows, i+1)
					if full == want {
						arm.FullGains++
					} else if status == want {
						arm.FullLosses++
					}
				}
			}
		}
	}
	return out
}

func newMethodAblateCmd() *cobra.Command {
	return &cobra.Command{Use: "ablate <file>", Short: "Compare scope routes on a labeled suite offline", RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 || args[0] == "-" {
			return invalidMethod(cmd)
		}
		rows, ok := readAblationSuite(args[0])
		if !ok {
			return invalidMethod(cmd)
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(scoreAblations(rows))
	}}
}
