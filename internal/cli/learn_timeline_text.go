package cli

import (
	"fmt"
	"strings"
	"time"
)

func (l learnLanguage) timelineEvidence(b *strings.Builder, s timelineStage, details bool) {
	if len(s.Changes) > 0 {
		var changes []string
		for _, k := range s.Changes {
			changes = append(changes, l.label(k))
		}
		fmt.Fprintln(b, l.pick("  与上次决定相比，以下内容有变", "  Changed since the previous decision"), strings.Join(changes, " · "))
	}
	if !details {
		return
	}
	v := s.Snapshot
	fmt.Fprintf(b, l.pick("  当时评估 %s · 顺序已知 %d · 随访成熟 %d\n", "  Assessment %s · Known order %d · Mature follow-up %d\n"), l.label(v.Assessment), v.Known, v.Mature)
	fmt.Fprintln(b, l.pick("  版本", "  Version"), v.Version)
	fmt.Fprintln(b, l.pick("  来源", "  Source"), v.Source)
	fmt.Fprintln(b, l.pick("  计划", "  Plan"), v.Plan)
	if v.Evidence != "" {
		fmt.Fprintln(b, l.pick("  证据", "  Evidence"), v.Evidence)
	}
}

func (l learnLanguage) timelineSummary(b *strings.Builder, t learnTimeline) {
	x := t.Totals
	fmt.Fprintln(b, "\n"+l.pick("最近决定", "Latest decision"), l.label(t.State))
	if x.Count == 0 {
		fmt.Fprintln(b, l.pick("尚无反馈，实践成本未知。", "No feedback yet. Practice cost is unknown."))
	} else {
		fmt.Fprintf(b, l.pick("历次反馈 %d 条 · 额外 %d 分钟 · 超预算 %d 次\n", "All trials · Reports %d · Extra minutes %d · Over budget %d\n"), x.Count, x.Minutes, x.OverBudget)
		var results []string
		for _, k := range []string{"helpful", "neutral", "harm", "counterexample", "unknown"} {
			if n := x.Outcomes[k]; n > 0 {
				results = append(results, fmt.Sprintf("%s %d", l.label(k), n))
			}
		}
		fmt.Fprintln(b, strings.Join(results, " · "))
	}
	fmt.Fprintln(b, l.pick("只读 · 反馈来自人工记录，实际执行情况与长期收益仍需验证。", "Read-only · Self-reported feedback. Implementation and lasting benefit remain unverified."))
}

func (r timelineReport) text(l learnLanguage, details bool) string {
	var b strings.Builder
	t := r.Timeline
	fmt.Fprintf(&b, l.pick("认知演化 · %s · %d 个审核版本\n", "Practice timeline · %s · %d review versions\n"), l.label(t.Practice), t.Versions)
	if r.Demo {
		fmt.Fprintln(&b, l.pick("内置虚构示例 · 未读取个人记录", "Built-in fictional demo · No personal records read"))
	}
	for _, s := range t.Stages {
		fmt.Fprintf(&b, "\n#%d  v%d  %s  %s · %s\n", s.Number, s.Revision, s.At.UTC().Format("2006-01-02"), l.label(s.Action), l.label(s.Reason))
		if s.Because > 0 {
			fmt.Fprintf(&b, l.pick("  明确引用反馈 #%d\n", "  Cited feedback #%d\n"), s.Because)
		}
		if s.Adjustment != "" {
			fmt.Fprintln(&b, l.pick("  请求调整", "  Requested change"), l.label(s.Adjustment))
		}
		if s.Until != nil {
			fmt.Fprintln(&b, l.pick("  复核时间", "  Review due"), s.Until.Format(time.RFC3339))
		}
		l.timelineEvidence(&b, s, details)
		for _, f := range s.Feedback {
			fmt.Fprintf(&b, "  #%d  %s  %s · %d min", f.Number, f.At.UTC().Format("2006-01-02"), l.label(f.Outcome), f.Minutes)
			if f.OverBudget {
				fmt.Fprint(&b, " · ", l.label("cost_exceeded"))
			}
			fmt.Fprintln(&b)
		}
	}
	l.timelineSummary(&b, t)
	return b.String()
}
