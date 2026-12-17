package cli

import (
	"fmt"
	"strings"
)

type learnLanguage bool

func (l learnLanguage) pick(zh, en string) string {
	if l {
		return zh
	}
	return en
}

func (l learnLanguage) label(key string) string {
	if words, ok := learnLabels[key]; ok {
		return l.pick(words[0], words[1])
	}
	return l.pick("待复核", "Review required")
}

func (l learnLanguage) family(b *strings.Builder, g practiceFamily, details bool) {
	if !details && len(g.Leads) == 1 {
		lead := g.Leads[0]
		fmt.Fprintf(b, "  %s · #%d L%d · %s · %s\n", l.label(g.Practice), lead.Source, lead.Line, l.label(lead.Stance), l.label(lead.Condition))
		return
	}
	fmt.Fprintf(b, l.pick("  %s · %d 份文档，%d 个社区\n", "  %s · Documents %d · Communities %d\n"), l.label(g.Practice), g.Documents, g.Communities)
	for i, lead := range g.Leads {
		fmt.Fprintf(b, "    [%d] #%d L%d · %s · %s", i+1, lead.Source, lead.Line, l.label(lead.Stance), l.label(lead.Condition))
		if details && lead.Section > 0 {
			fmt.Fprintf(b, l.pick(" · 标题 L%d", " · Heading L%d"), lead.Section)
		}
		if details && lead.Marker > 0 {
			fmt.Fprintf(b, l.pick(" · 列表标记 L%d", " · List marker L%d"), lead.Marker)
		}
		if lead.Wording > 0 {
			fmt.Fprintf(b, l.pick(" · 同措辞 [%d]", " · Same wording as [%d]"), lead.Wording)
		}
		fmt.Fprintln(b)
	}
	conflicts := 0
	for _, p := range g.Pairs {
		if p.Reading == "conflict_candidate" {
			conflicts++
		}
		if details {
			fmt.Fprintf(b, "    [%d ↔ %d] %s · %s · %s\n", p.Left, p.Right, l.label(p.Reading), l.label(p.Scope), l.label(p.Provenance))
		}
	}
	if conflicts > 0 {
		fmt.Fprintf(b, l.pick("    有 %d 对潜在冲突，请先核对原文。\n", "    Review %d potential conflicts in the original sources.\n"), conflicts)
	}
}

func (l learnLanguage) review(b *strings.Builder, index int, f *fitReport, details bool) {
	fmt.Fprintf(b, "\n%s · #%d L%d · %s\n", l.label(f.Plan.Practice), index, f.Plan.Line, l.label(f.Decision))
	fmt.Fprintf(b, "  %s · %s\n", l.label(f.Reason), l.label(f.Next))
	counts := func(title string, c fitCounts) {
		fmt.Fprintf(b, l.pick("  %s · 符合条件 %d · 排除 %d · 资格未知 %d\n", "  %s · Eligible %d · Excluded %d · Eligibility unknown %d\n"), title, c.Eligible, c.Excluded, c.Uncertain)
		if c.Known == 0 {
			fmt.Fprintf(b, l.pick("  顺序未知 %d · 无法判断是否已实践\n", "  Unknown order %d · Cannot determine prior practice\n"), c.Unknown)
		} else {
			fmt.Fprintf(b, l.pick("  顺序可见 %d · 其中符合 %d · 顺序未知 %d\n", "  Known order %d · Matched %d · Unknown order %d\n"), c.Known, c.Matched, c.Unknown)
		}
	}
	counts(l.pick("基线", "Baseline"), f.Baseline)
	if f.Trial != nil {
		counts(l.pick("试验", "Trial"), *f.Trial)
	}
	if f.Question != "" {
		fmt.Fprintln(b, l.pick("  本次行动建议 · ", "  Current question · ")+l.label(f.Question))
	}
	if f.ObservedDelta != nil {
		fmt.Fprintf(b, l.pick("  观察到的返工率降幅 %.2f 个百分点，不推断因果。\n", "  Observed rework reduction %.2f percentage points. Causality unknown.\n"), *f.ObservedDelta)
	}
	if !details {
		return
	}
	d := f.Dimensions
	fmt.Fprintf(b, l.pick("  相关性 %s · 新颖性 %s · 兼容性 %s\n  证据 %s · 成本 %s · 可证伪性 %s\n", "  Relevance %s · Novelty %s · Compatibility %s\n  Evidence %s · Cost %s · Falsifiability %s\n"), l.label(d.Relevance), l.label(d.Novelty), l.label(d.Compatibility), l.label(d.Evidence), l.label(d.Cost), l.label(d.Falsifiability))
	fmt.Fprintf(b, l.pick("  最少任务 %d · 随访 %d 天 · 计划摘要 %s\n", "  Minimum tasks %d · Follow-up %d days · Plan SHA-256 %s\n"), f.Minimum, f.FollowUp, f.Plan.Digest)
	if f.Estimate != nil {
		fmt.Fprintf(b, l.pick("  预估额外耗时 %d 分钟\n", "  Estimated extra minutes %d\n"), *f.Estimate)
	}
	if f.Budget != nil {
		fmt.Fprintf(b, l.pick("  单任务上限 %d 分钟\n", "  Per-task limit %d minutes\n"), *f.Budget)
	}
}

func learnText(r learnReport, zh, details bool) string {
	l := learnLanguage(zh)
	s := r.Comparison
	var b strings.Builder
	fmt.Fprintln(&b, l.pick("Assay · 学习报告", "Assay · Learning report"))
	if v := r.Tracking; v != nil {
		l.tracking(&b, v)
		if s == nil || !v.Prompt && !details {
			return b.String()
		}
	}
	if r.Demo {
		fmt.Fprintln(&b, l.pick("内置虚构示例 · 未读取个人记录", "Built-in fictional demo · No personal records read"))
	}
	fmt.Fprintf(&b, l.pick("%d 份输入，%d 份重复，%d 个实践主题\n", "Inputs %d · Duplicates %d · Practice topics %d\n"), len(s.Sources), s.Duplicates, len(s.Families))
	if r.Review != nil {
		l.review(&b, r.SourceIndex, r.Review, details)
		if details && r.EvidenceSHA != "" {
			fmt.Fprintln(&b, l.pick("  证据摘要", "  Evidence SHA-256"), r.EvidenceSHA)
		}
	}
	if len(s.Families) == 0 {
		fmt.Fprintln(&b, l.pick("\n没有识别出可比较的建议。无法据此判断你是否已经在实践。", "\nNo comparable suggestions found. Local practice remains unknown."))
	} else {
		fmt.Fprintln(&b, l.pick("\n来源对照 · 相似主题的适用条件可能不同", "\nSources · Check where each suggestion applies"))
		for _, g := range s.Families {
			l.family(&b, g, details)
		}
	}
	if r.Review == nil && r.Tracking == nil {
		fmt.Fprintln(&b, l.pick("\n未提供个人评估配置，尚未判断是否适用。", "\nNo local profile supplied. Applicability has not been assessed."))
	}
	if details {
		fmt.Fprintln(&b, l.pick("\n来源摘要 · 按输入顺序", "\nSource digests · Input order"))
		for _, src := range s.Sources {
			fmt.Fprintf(&b, "  #%d  %s", src.Index, src.SHA)
			fmt.Fprintf(&b, l.pick("  社区 %d", "  Community %d"), src.Community)
			if src.Origin > 0 {
				fmt.Fprintf(&b, l.pick("  声明源 %d", "  Declared origin %d"), src.Origin)
			}
			if src.Duplicate > 0 {
				fmt.Fprintf(&b, l.pick("  重复 #%d", "  Copy of #%d"), src.Duplicate)
			}
			fmt.Fprintln(&b)
		}
	}
	// Tracked reports state separately whether a local event was saved.
	if r.Tracking == nil {
		fmt.Fprintln(&b, l.pick("\n只读分析 · 未改动规则，未启动试验。", "\nRead-only review · No rules changed or trials started."))
	}
	return b.String()
}
