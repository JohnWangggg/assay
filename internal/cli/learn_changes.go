package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type learnChanges struct {
	track, decision, reason, expect, feedback, task string
	minutes                                         uint32
	days                                            int
	history, timeline                               bool
	because                                         int
	adjustment                                      string
}

func (l learnLanguage) tracking(b *strings.Builder, v *learnTracking) {
	if v.Recorded {
		fmt.Fprintln(b, l.pick("已保存本地记录 · 未改动技能或规则", "Recorded locally · No skills or rules changed"))
	} else {
		fmt.Fprintln(b, l.pick("本地记录预览 · 未写入", "Local preview · No changes"))
	}
	fmt.Fprintf(b, l.pick("%s · %s · 共 %d 条记录\n", "%s · %s · Records %d\n"), l.label(v.State), l.label(v.Trigger), v.Count)
	if v.Reason != "" {
		fmt.Fprintln(b, l.pick("上次决定的原因", "Decision reason"), l.label(v.Reason))
	}
	if v.DecisionVersion != "" && v.DecisionVersion != v.Version {
		fmt.Fprintln(b, l.pick("当前版本已变，决定和反馈仍归上次审核的版本。", "Version changed. The decision and feedback belong to the earlier review."))
	}
	if v.OverBudget && v.Trigger != "cost_exceeded" {
		fmt.Fprintln(b, l.label("cost_exceeded"))
	}
	if v.Until != nil {
		fmt.Fprintln(b, l.pick("复核时间", "Review due"), v.Until.Format(time.RFC3339))
	}
	if v.Feedback > 0 {
		fmt.Fprintf(b, l.pick("反馈 %d 项 · 额外 %d 分钟 · 反例或负面结果 %d 项\n", "Feedback %d · Extra minutes %d · Negative results %d\n"), v.Feedback, v.Minutes, v.Counterexamples)
	}
	for i, e := range v.History {
		fmt.Fprintf(b, "  %d  %s  %s · %s", i+1, e.At.Format(time.RFC3339), l.label(e.Action), l.label(e.Reason))
		if e.Minutes != nil {
			fmt.Fprintf(b, " · %d min", *e.Minutes)
		}
		fmt.Fprintf(b, " · %.12s\n", e.Snapshot.Version)
	}
	fmt.Fprintln(b, "--expect", v.Expect)
}

func (c *learnChanges) flags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.BoolVar(&c.timeline, "timeline", false, "Read one track as a timeline, or show a fictional example without --track")
	f.IntVar(&c.because, "because", 0, "Cite one feedback event by its number in the current trial")
	f.StringVar(&c.adjustment, "adjustment", "", "Requested change for modify: narrow-scope, add-exception, change-order or lower-cost")
	f.StringVar(&c.track, "track", "", "Local project and practice alias for a bound assessment")
	f.StringVar(&c.decision, "decision", "", "Record try, defer, reject, modify, keep, adopt or undo")
	f.StringVar(&c.reason, "reason", "", "Decision reason code, e.g. timing, test, disagree, outcome or withdraw")
	f.StringVar(&c.expect, "expect", "", "Exact review fingerprint from the last preview")
	f.IntVar(&c.days, "days", 0, "Review after 1 to 365 days (try or defer)")
	f.StringVar(&c.feedback, "feedback", "", "Report helpful, neutral, harm, counterexample or unknown")
	f.StringVar(&c.task, "case", "", "Unique local feedback case slug")
	f.Uint32Var(&c.minutes, "minutes", 0, "Additional minutes for this case, including zero")
	f.BoolVar(&c.history, "history", false, "Include local decision history for this track")
}

func (c learnChanges) valid(cmd *cobra.Command) bool {
	changed := cmd.Flags().Changed
	if changed("because") && (c.because < 1 || c.decision == "") || changed("adjustment") && (c.adjustment == "" || c.decision != "modify") {
		return false
	}
	if changed("timeline") && (!c.timeline || changed("history") || changed("decision") || changed("feedback") || changed("expect")) {
		return false
	}
	for _, k := range []string{"track", "decision", "reason", "expect", "feedback", "case"} {
		if changed(k) && cmd.Flags().Lookup(k).Value.String() == "" {
			return false
		}
	}
	if c.track == "" {
		return c.decision == "" && c.feedback == "" && c.reason == "" && c.expect == "" && c.task == "" && !changed("minutes") && !changed("days") && !c.history
	}
	if !methodCommunity.MatchString(c.track) || !methodText(c.track, false) {
		return false
	}
	write := c.decision != "" || c.feedback != ""
	if write != changed("expect") || write && !learnDigest.MatchString(c.expect) {
		return false
	}
	if c.feedback != "" {
		return c.decision == "" && c.reason == "" && changed("minutes") && !changed("days") && methodCommunity.MatchString(c.task) && methodText(c.task, false)
	}
	if changed("minutes") || c.task != "" || changed("reason") != (c.decision != "") || c.decision == "feedback" {
		return false
	}
	return changed("days") == (c.decision == "try" || c.decision == "defer")
}

func (c learnChanges) apply(cmd *cobra.Command, r *learnReport) bool {
	if c.track == "" {
		return true
	}
	if r.Demo || r.Review == nil && r.Comparison != nil {
		return false
	}
	home, err := resolveHome(cmd)
	if err != nil {
		return false
	}
	r.Tracking = c.record(home, r, time.Now().UTC())
	if r.Tracking == nil {
		return false
	}
	if r.Tracking.Recorded {
		r.Status = "recorded"
	}
	// Avoid presenting the same recommendation again. Keep source evidence
	// available and leave untracked reports entirely unchanged.
	if !r.Tracking.Prompt || r.Tracking.Counterexamples > 0 || r.Tracking.OverBudget || r.Tracking.Trigger == "review_due" {
		r.Review = nil
	}
	return true
}
