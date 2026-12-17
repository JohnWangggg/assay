package cli

import (
	"context"
	"encoding/json"
	strict "encoding/json/v2"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/johnwangggg/assay/internal/llm"
)

type benchmarkCase struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Source       string `json:"source"`
	Anchor       string `json:"anchor"`
	Scope        string `json:"scope"`
	Before       string `json:"before"`
	After        string `json:"after"`
	Expected     string `json:"expected"`
	DecisiveLine int    `json:"decisive_line,omitempty"`
}

func (c benchmarkCase) rule() methodRule {
	return methodRule{Version: "v1", Revision: "evaluation", Anchor: c.Anchor, Rationale: "Evaluation only", Scope: c.Scope, Before: c.Before, After: c.After}
}

// Validate the whole suite before even opening a local gateway. The only
// model payload is one source at a time. Labels never enter the request.
func parseBenchmark(data []byte) ([]benchmarkCase, bool) {
	var suite struct {
		Version string          `json:"version"`
		Cases   []benchmarkCase `json:"cases"`
	}
	if len(data) > 1<<20 || strict.Unmarshal(data, &suite, strict.RejectUnknownMembers(true)) != nil || suite.Version != "v1" || len(suite.Cases) == 0 || len(suite.Cases) > 128 {
		return nil, false
	}
	seen := make(map[string]bool)
	for _, c := range suite.Cases {
		if !methodRevision.MatchString(c.ID) || seen[c.ID] || !slices.Contains([]string{"positive", "negative", "conditional", "unobservable"}, c.Kind) ||
			!slices.Contains([]string{"supported", "contradicted", "insufficient"}, c.Expected) || !safeMethodDocument([]byte(c.Source)) || c.rule().anchorLine([]byte(c.Source)) == 0 {
			return nil, false
		}
		if c.DecisiveLine != 0 {
			lines := strings.Split(c.Source, "\n")
			if c.DecisiveLine < 1 || c.DecisiveLine > len(lines) || strings.TrimSpace(lines[c.DecisiveLine-1]) == "" ||
				(c.Kind == "conditional" && c.DecisiveLine == c.rule().anchorLine([]byte(c.Source))) {
				return nil, false
			}
		}
		seen[c.ID] = true
	}
	return suite.Cases, true
}

type benchmarkRowResult struct {
	Row      int            `json:"row"`
	Kind     string         `json:"kind"`
	Expected string         `json:"expected"`
	Actual   semanticResult `json:"actual"`
	Model    string         `json:"model,omitempty"`
	Critic   *criticResult  `json:"critic,omitempty"`
}

// Compare only the same propositions. An unavailable verdict withholds a
// candidate but must never receive credit for detecting a false positive.
type criticSummary struct {
	Correct           int `json:"correct"`
	TrueSupport       int `json:"true_support"`
	FalseSupport      int `json:"false_support"`
	Invalid           int `json:"invalid"`
	Unavailable       int `json:"unavailable"`
	Conflicts         int `json:"conflicts"`
	Uncertain         int `json:"uncertain"`
	BothContradicted  int `json:"both_contradicted"`
	JointTrueSupport  int `json:"joint_true_support"`
	JointFalseSupport int `json:"joint_false_support"`
}

func (s *criticSummary) add(label string, r criticResult) {
	if r.Status == label {
		s.Correct++
	}
	switch r.Status {
	case "invalid":
		s.Invalid++
	case "unavailable":
		s.Unavailable++
	case "supported":
		if label == "supported" {
			s.TrueSupport++
		} else {
			s.FalseSupport++
		}
	}
	switch r.Joint {
	case "both_supported":
		if label == "supported" {
			s.JointTrueSupport++
		} else {
			s.JointFalseSupport++
		}
	case "conflict":
		s.Conflicts++
	case "uncertain":
		s.Uncertain++
	case "both_contradicted":
		s.BothContradicted++
	}
}

type benchmarkReport struct {
	Critic       *criticSummary       `json:"critic_summary,omitempty"`
	Cases        int                  `json:"cases"`
	Correct      int                  `json:"correct"`
	Positives    int                  `json:"positives"`
	Supported    int                  `json:"supported"`
	TrueSupport  int                  `json:"true_support"`
	FalseSupport int                  `json:"false_support"`
	Precision    *float64             `json:"precision"`
	Recall       *float64             `json:"recall"`
	Extraction   *benchmarkExtraction `json:"extraction,omitempty"`
	Rows         []benchmarkRowResult `json:"rows"`
}

func runBenchmark(ctx context.Context, cases []benchmarkCase, stage llm.Stage) benchmarkReport {
	return runBenchmarkWithCritic(ctx, cases, stage, nil)
}

func runBenchmarkWithCritic(ctx context.Context, cases []benchmarkCase, stage, critic llm.Stage) benchmarkReport {
	r := benchmarkReport{Cases: len(cases)}
	if stage != nil {
		r.Extraction = &benchmarkExtraction{}
	}
	for i, c := range cases {
		actual := methodSemantics(c.rule(), []byte(c.Source))
		row := benchmarkRowResult{Row: i + 1, Kind: c.Kind, Expected: c.Expected, Actual: actual}
		if actual.Status == c.Expected {
			r.Correct++
		}
		if c.Expected == "supported" {
			r.Positives++
		}
		if actual.Status == "supported" {
			r.Supported++
			if c.Expected == actual.Status {
				r.TrueSupport++
			} else {
				r.FalseSupport++
			}
		}
		if critic != nil {
			// Challenge only the supplied tuple, even when extraction is enabled.
			result := reviewMethod(ctx, c.rule(), []byte(c.Source), critic)
			row.Critic = &result
			if r.Critic == nil {
				r.Critic = &criticSummary{}
			}
			r.Critic.add(c.Expected, result)
		}
		if stage != nil {
			row.Model = r.Extraction.measure(ctx, c, stage)
		}
		r.Rows = append(r.Rows, row)
	}
	if r.Supported > 0 {
		r.Precision = new(float64(r.TrueSupport) / float64(r.Supported))
	}
	if r.Positives > 0 {
		r.Recall = new(float64(r.TrueSupport) / float64(r.Positives))
	}
	return r
}

func newMethodEvaluateCmd() *cobra.Command {
	var gateway, criticName string
	cmd := &cobra.Command{Use: "evaluate <suite.json>", Short: "Evaluate semantic support and optional local extraction", RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 || args[0] == "-" {
			return invalidMethod(cmd)
		}
		cases, ok := parseBenchmark(readObservation(args[0], 1<<20))
		if !ok {
			return invalidMethod(cmd)
		}
		var stage, critic llm.Stage
		var budget *llm.BudgetTracker
		if cmd.Flags().Changed("local-model") {
			if gateway == "" {
				return invalidMethod(cmd)
			}
			client := localMethodStage(cmd, gateway)
			if client == nil {
				return invalidMethod(cmd)
			}
			stage, budget = client, client.Tracker()
		}
		if cmd.Flags().Changed("critic-model") {
			if strings.TrimSpace(criticName) == "" {
				return invalidMethod(cmd)
			}
			client := localMethodStage(cmd, criticName)
			if client == nil {
				return invalidMethod(cmd)
			}
			if budget != nil {
				client.SetBudgetTracker(budget)
			}
			critic = client
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(runBenchmarkWithCritic(cmd.Context(), cases, stage, critic))
	}}
	cmd.Flags().StringVar(&criticName, "critic-model", "", "Challenge each supplied tuple with a named local loopback gateway")
	cmd.Flags().StringVar(&gateway, "local-model", "", "Also measure extraction with a named local loopback gateway")
	return cmd
}
