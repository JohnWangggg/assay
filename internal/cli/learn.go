package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/johnwangggg/assay/docs/examples"
)

type learnReport struct {
	Status                   string             `json:"status"`
	Demo                     bool               `json:"demo"`
	Comparison               *convergenceReport `json:"comparison"`
	SourceIndex              int                `json:"source_index,omitempty"`
	Review                   *fitReport         `json:"review,omitempty"`
	EvidenceSHA              string             `json:"evidence_sha256,omitempty"`
	Tracking                 *learnTracking     `json:"tracking,omitempty"`
	profileDigest, cueDigest string
	baselineData             []byte
}

type learnOptions struct {
	communities, origins        []string
	focus, line                 int
	revision, profile, evidence string
	lang                        string
	asJSON, details             bool
}

func learnChinese(lang string) bool {
	if lang == "auto" {
		for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
			if s := os.Getenv(key); s != "" {
				return strings.HasPrefix(strings.ToLower(s), "zh")
			}
		}
	}
	return lang == "zh"
}

func (o learnOptions) run(args []string) *learnReport {
	demo := len(args) == 0
	read := readObservation
	if demo {
		args = []string{"observability-guide.md", "convergence-team.md"}
		o.communities = []string{"guide", "team"}
		o.focus, o.line, o.revision = 1, 5, "demo-1"
		o.profile, o.evidence = "applicability-clarify.json", "observability-clarify.json"
		read = func(path string, limit int64) []byte {
			b, err := examples.Learn.ReadFile(path)
			if err != nil || int64(len(b)) > limit {
				return nil
			}
			return b
		}
	}
	if len(args) > 64 || o.profile == "" && (o.line != 0 || o.revision != "" || o.evidence != "") {
		return nil
	}
	if len(args) == 1 && len(o.communities) == 0 {
		o.communities = []string{"single"}
	}
	if len(o.communities) != len(args) || len(o.origins) != 0 && len(o.origins) != len(args) {
		return nil
	}
	inputs := make([][]byte, len(args))
	for i, path := range args {
		if path == "-" {
			return nil
		}
		inputs[i] = read(path, methodLimit)
	}
	r := &learnReport{Demo: demo, Status: "review_only", Comparison: comparePracticeSources(inputs, o.communities, o.origins)}
	if r.Comparison == nil {
		return nil
	}
	if o.profile == "" {
		return r
	}
	if o.focus < 1 || o.focus > len(inputs) || o.line < 1 || r.Comparison.Sources[o.focus-1].Duplicate != 0 {
		return nil
	}
	return o.assess(r, inputs[o.focus-1], read)
}

func practiceCueDigest(practice string, lead practiceLead, lines []string) string {
	cue := []string{practice, lead.Stance, lead.Condition}
	for _, n := range []int{lead.Section, lead.Marker, lead.Line} {
		if n > 0 {
			cue = append(cue, strings.Join(strings.Fields(lines[n-1]), " "))
		}
	}
	return learnHash(cue)
}

// Only a positive source lead may carry a local assessment. Keep the
// assessment attached to its own physical line, even in a mixed family.
func (o learnOptions) assess(r *learnReport, src []byte, read func(string, int64) []byte) *learnReport {
	plan := observability(src, o.revision, o.line)
	if plan == nil || o.profile == "-" || o.evidence == "-" {
		return nil
	}
	p := plan.Plans[0]
	for _, group := range r.Comparison.Families {
		if group.Practice != p.Practice {
			continue
		}
		for _, lead := range group.Leads {
			if lead.Source == o.focus && lead.Line == o.line && lead.Stance == "support" {
				r.SourceIndex = o.focus
				lines := strings.Split(string(src), "\n")
				r.cueDigest = practiceCueDigest(p.Practice, lead, lines)
			}
		}
	}
	if r.SourceIndex == 0 {
		return nil
	}
	var profile fitInput
	if strict.Unmarshal(read(o.profile, methodLimit), &profile, strict.RejectUnknownMembers(true)) != nil {
		return nil
	}
	var evidence []byte
	if o.evidence != "" {
		evidence = read(o.evidence, 4<<20)
		if len(evidence) == 0 {
			return nil
		}
	}
	r.Review = assessFit(p, o.revision, profile, evidence)
	if r.Review == nil {
		return nil
	}
	r.EvidenceSHA = profile.Evidence
	r.baselineData = evidence
	criteria, _ := json.Marshal(profile)
	r.profileDigest = methodHash(criteria)
	return r
}

func newLearnCmd() *cobra.Command {
	var o learnOptions
	var changes learnChanges
	var verification verifyOptions
	var discovery discoveryOptions
	var guide, radar, changesOnly bool
	fail := func(cmd *cobra.Command) error {
		if o.asJSON {
			if err := json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{"status": "invalid"}); err != nil {
				return err
			}
		}
		if learnChinese(o.lang) {
			return withCode(2, "learn 输入无效，请检查来源、行号和证据摘要。参见 assay learn --help")
		}
		return withCode(2, "learn: check sources, selected line and evidence digests. See assay learn --help")
	}
	cmd := &cobra.Command{Use: "learn [source-file...]", Short: "Review external practices offline or try a built-in fictional example", RunE: func(cmd *cobra.Command, args []string) error {
		if o.lang != "en" && o.lang != "zh" && o.lang != "auto" {
			return fail(cmd)
		}
		if discovery.selected(cmd) {
			r := discovery.run(cmd, args, o, verification)
			if r == nil {
				return fail(cmd)
			}
			if o.asJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(r)
			}
			l := learnLanguage(learnChinese(o.lang))
			if discovery.personal {
				report := buildPersonal(l, r, nil).text(nil)
				if o.details {
					report += "\n\n" + r.text(l, true)
				}
				_, err := fmt.Fprintln(cmd.OutOrStdout(), report)
				return err
			}
			_, err := fmt.Fprint(cmd.OutOrStdout(), r.text(l, o.details))
			return err
		}
		if cmd.Flags().Changed("radar") || cmd.Flags().Changed("changes-only") {
			if !radar || len(args) != 0 || !radarFlags(cmd) {
				return fail(cmd)
			}
			home, err := resolveHome(cmd)
			if err != nil {
				return fail(cmd)
			}
			r := readRadar(home, changesOnly)
			if r == nil {
				return fail(cmd)
			}
			if o.asJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(r)
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), r.text(learnLanguage(learnChinese(o.lang))))
			return err
		}
		if guide || len(args) == 0 && !cmd.Flags().Changed("guide") && cmd.Flags().NFlag() == guideAllowedFlags(cmd) && guideTerminal(cmd) {
			if len(args) != 0 || cmd.Flags().NFlag() != guideAllowedFlags(cmd) {
				return fail(cmd)
			}
			return runGuide(cmd, learnLanguage(learnChinese(o.lang)))
		}
		for _, key := range []string{"community", "origin", "focus", "line", "revision", "profile", "evidence"} {
			if cmd.Flags().Changed(key) && (len(args) == 0 || strings.TrimSpace(cmd.Flags().Lookup(key).Value.String()) == "") {
				return fail(cmd)
			}
		}
		if cmd.Flags().Changed("focus") && o.profile == "" || cmd.Flags().Changed("line") && o.line <= 0 {
			return fail(cmd)
		}
		if !changes.valid(cmd) {
			return fail(cmd)
		}
		if cmd.Flags().Changed("verify") || cmd.Flags().Changed("observations") || cmd.Flags().Changed("log") || cmd.Flags().Changed("project") {
			result := verification.run(cmd, o, changes, args)
			if result == nil {
				return fail(cmd)
			}
			if o.asJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
			}
			_, err := fmt.Fprint(cmd.OutOrStdout(), result.text(learnLanguage(learnChinese(o.lang)), o.details))
			return err
		}
		if changes.timeline {
			if len(args) != 0 {
				return fail(cmd)
			}
			line := changes.readTimeline(cmd)
			if line == nil {
				return fail(cmd)
			}
			if o.asJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(line)
			}
			_, err := fmt.Fprint(cmd.OutOrStdout(), line.text(learnLanguage(learnChinese(o.lang)), o.details))
			return err
		}
		var r *learnReport
		if changes.history && len(args) == 0 {
			r = &learnReport{Status: "history"}
		} else {
			r = o.run(args)
		}
		if r == nil || !changes.apply(cmd, r) {
			return fail(cmd)
		}
		if o.asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(r)
		}
		_, err := fmt.Fprint(cmd.OutOrStdout(), learnText(*r, learnChinese(o.lang), o.details))
		return err
	}}
	cmd.SetFlagErrorFunc(func(cmd *cobra.Command, _ error) error { return fail(cmd) })
	changes.flags(cmd)
	verification.flags(cmd)
	discovery.flags(cmd)
	cmd.Flags().BoolVar(&radar, "radar", false, "Read a cross-session summary of local practice journals")
	cmd.Flags().BoolVar(&changesOnly, "changes-only", false, "With --radar, show only unacknowledged review signals")
	cmd.Flags().BoolVar(&guide, "guide", false, "Open the bilingual guided review (automatic on an interactive terminal with no arguments)")
	f := cmd.Flags()
	f.StringVar(&o.lang, "lang", "auto", "Report language: auto, zh or en")
	f.BoolVar(&o.details, "details", false, "Include source digests, provenance and assessment details")
	f.BoolVar(&o.asJSON, "json", false, "Emit one complete JSON document")
	f.StringArrayVar(&o.communities, "community", nil, "Community slug per source in order (optional for one source)")
	f.StringArrayVar(&o.origins, "origin", nil, "Optional origin slug per source, - for unknown")
	f.IntVar(&o.focus, "focus", 1, "Source to assess (1-based, with --profile)")
	f.IntVar(&o.line, "line", 0, "Physical line to assess in that source")
	f.StringVar(&o.revision, "revision", "", "Revision used to bind the focus plan")
	f.StringVar(&o.profile, "profile", "", "Local criteria for one --line and --revision")
	f.StringVar(&o.evidence, "evidence", "", "Local evidence file pinned by --profile")
	return cmd
}
