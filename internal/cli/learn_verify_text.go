package cli

import (
	"fmt"
	"strings"
	"time"
)

func (v practiceResult) summary(b *strings.Builder, l learnLanguage, details bool) {
	fmt.Fprintf(b, l.pick("有计时 %d/%d · 已记录额外 %d 分钟 · 超预算 %d 项\n", "Timed %d/%d · Recorded extra minutes %d · Over budget %d\n"), v.Timed, v.Later.Eligible, v.Minutes, v.Over)
	fmt.Fprintf(b, l.pick("独立反馈 · 反例或负面 %d · 超预算 %d\n", "Separate feedback · Negative %d · Over budget %d\n"), v.Counterexamples, v.FeedbackOver)
	if v.Adjustment != "" {
		fmt.Fprintf(b, l.pick("%s · 调整符合 %d · 不符 %d · 未判定 %d\n", "%s · Adjustment matched %d · Missed %d · Unassessed %d\n"), l.label(v.Adjustment), v.AdjustmentMatched, v.AdjustmentMissed, v.Later.Eligible-v.AdjustmentMatched-v.AdjustmentMissed)
	}
	if v.Practice == "test_first" {
		fmt.Fprintf(b, l.pick("成熟随访 %d/%d · 其中返工 %d\n", "Mature outcomes %d/%d · Rework %d\n"), v.Mature, v.Later.Eligible, v.Rework)
	}
	if v.Worst != nil && v.Mature < v.Later.Eligible {
		fmt.Fprintf(b, l.pick("若未确定结果均返工，返工上限为 %d/%d\n", "If all unresolved tasks need rework, upper bound %d/%d\n"), *v.Worst, v.Later.Eligible)
	}
	if v.Reduction != nil {
		fmt.Fprintf(b, l.pick("观察到返工率降幅 %.2f 个百分点\n", "Observed rework reduction %.2f pp\n"), *v.Reduction)
	}
	v.verdict(b, l, details)
}

func (v practiceResult) verdict(b *strings.Builder, l learnLanguage, details bool) {
	fmt.Fprintln(b, l.pick("行为变化", "Behavior"), l.label(v.Behavior))
	fmt.Fprintln(b, l.pick("收益判断", "Benefit"), l.label(v.Benefit), "·", l.label(v.Next))
	if details {
		fmt.Fprintln(b, l.pick("审核版本", "Review version"), v.Review)
		for _, r := range v.Rows {
			fmt.Fprintf(b, "  #%d  %s", r.Number, l.label(r.Status))
			if r.Adjustment != "" {
				fmt.Fprint(b, l.pick(" · 调整 ", " · Adjustment "), l.label(r.Adjustment))
			}
			fmt.Fprintln(b)
		}
	}
	fmt.Fprintln(b, l.pick("只读 · 资格和展示情况由人工提供，无法据此推断因果或长期收益。", "Read-only · Eligibility and exposure are self-reported. Causality and lasting benefit remain unknown."))
}

func (v practiceResult) text(l learnLanguage, details bool) string {
	var b strings.Builder
	fmt.Fprintln(&b, l.pick("实践改变验证", "Practice change verification"), "·", l.label(v.Practice), "·", l.label(v.Basis))
	if v.Demo {
		fmt.Fprintln(&b, l.pick("虚构示例 · 未读取个人记录", "Fictional demo · No personal records read"))
	}
	fmt.Fprintf(&b, "#%d  %s → %s UTC\n", v.Event, v.Start.UTC().Format(time.DateTime), v.AsOf.UTC().Format(time.DateTime))
	if v.End != nil {
		fmt.Fprintln(&b, l.pick("任务截止（不含）", "Exclusive cutoff"), v.End.Format(time.RFC3339))
	}
	counts := func(title string, c fitCounts) {
		fmt.Fprintf(&b, l.pick("%s · 合格 %d · 顺序符合 %d · 不符 %d · 未知 %d · 排除 %d · 资格未知 %d\n", "%s · Eligible %d · Matched %d · Reversed %d · Unknown %d · Excluded %d · Uncertain %d\n"), title, c.Eligible, c.Matched, c.Known-c.Matched, c.Unknown, c.Excluded, c.Uncertain)
	}
	counts(l.pick("基线", "Baseline"), v.Baseline)
	counts(l.pick("后续", "Later"), v.Later)
	fmt.Fprintf(&b, l.pick("窗口外 %d · 时间未知 %d · 已展示建议 %d\n", "Outside window %d · Undated %d · Shown %d\n"), v.Outside, v.Undated, v.Exposed)
	v.summary(&b, l, details)
	return b.String()
}
