package cli

import (
	"fmt"
	"strings"
)

func (r discoveryReport) locations(b *strings.Builder, l learnLanguage, p discoveryPattern, details bool) {
	if !details && p.Status != "review_candidate" {
		return
	}
	for _, leads := range [][]practiceLead{p.Anchors, p.Against} {
		for _, a := range leads {
			fmt.Fprintf(b, l.pick("  文档 #%d L%d · %s · %s\n", "  Guide #%d L%d · %s · %s\n"), a.Source, a.Line, l.label(a.Stance), l.label(a.Condition))
		}
	}
	for _, a := range p.Conditional {
		fmt.Fprintf(b, l.pick("  文档 #%d L%d · 条件未核实，已排除\n", "  Guide #%d L%d · Trigger unverified, withheld\n"), a.Source, a.Line)
	}
	printed := 0
	for _, t := range p.Evidence {
		if !details && (t.Order != "different" || printed >= 3) {
			continue
		}
		printed++
		if r.Source == "manual" {
			fmt.Fprintf(b, l.pick("  任务 #%d · 凭据行 %v · %s\n", "  Task #%d · Receipt rows %v · %s\n"), t.Task, t.Positions, l.label(t.Order))
			continue
		}
		fmt.Fprintf(b, l.pick("  日志 #%d · 请求 %d · 工具 %v · %s", "  Log #%d · Request %d · Tools %v · %s"), t.File, t.Request, t.Positions, l.label(t.Order))
		if t.Claim != 0 {
			fmt.Fprintf(b, l.pick(" · 首次声明 %d", " · First claim %d"), t.Claim)
		}
		if len(t.Corrections) > 0 {
			fmt.Fprintf(b, l.pick(" · 纠错 %v", " · Corrections %v"), t.Corrections)
		}
		fmt.Fprintln(b)
	}
}

func (r discoveryReport) text(l learnLanguage, details bool) string {
	var b strings.Builder
	fmt.Fprintln(&b, l.pick("主动认知碰撞 · 只读", "Practice discovery · Read-only"))
	if r.Demo {
		fmt.Fprintln(&b, l.pick("内置虚构示例 · 未读取个人记录", "Built-in fictional demo · No personal records read"))
	}
	kind := l.pick("修复候选", "Repair candidates")
	if r.Source == "manual" {
		kind = l.pick("人工任务", "Manual tasks")
	}
	fmt.Fprintf(&b, l.pick("外部文档 %d 份 · 重复 %d 份 · %s %d 项 · 待复核 %d 项\n", "Guides %d · Mirrors %d · %s %d · Review candidates %d\n"), len(r.External.Sources), r.External.Duplicates, kind, r.Tasks, r.Candidates)
	if r.Tasks == 0 && r.Source != "manual" {
		fmt.Fprintln(&b, l.pick("未找到可比较的修复请求。请选含明确缺陷与操作顺序的记录。", "No comparable repairs. Choose a log with explicit repair requests and ordered actions."))
	}
	if r.observed != nil && r.observed.Alma != nil {
		fmt.Fprintln(&b, almaBrief(r.observed, l))
		if details && r.observed.Receipts != nil {
			fmt.Fprintln(&b, receiptLocations(r.observed, l))
		}
	} else if a := r.Alma; a != nil {
		fmt.Fprintf(&b, l.pick("Alma · %d 页 · %d 条消息 · 已排除压缩前缀 %d 条 · 压缩边界 %d 处\n", "Alma · Pages %d · Messages %d · Compacted prefix excluded %d · Boundaries %d\n"), a.Pages, a.Messages, a.SkippedCompactedMessages, a.CompactionBoundaries)
	}
	if r.Source == "manual" {
		fmt.Fprintln(&b, l.pick("人工凭据 · 无纠错数据", "Manual receipts · Correction history unavailable"))
	} else {
		fmt.Fprintf(&b, l.pick("未见纠错 %d · 有纠错 %d · 疑似返工 %d · 重复会话 %d\n", "No correction seen %d · Corrected %d · Possible rework %d · Duplicate sessions %d\n"), r.Quiet, r.Corrected, r.Rework, r.Duplicates)
	}
	for _, p := range r.Patterns {
		fmt.Fprintf(&b, "\n%s · %s\n", l.label(p.Practice), l.label(p.Status))
		fmt.Fprintf(&b, l.pick("  符合 %d · 不同 %d · 未知 %d\n", "  Matched %d · Different %d · Unknown %d\n"), p.Matches, p.Differences, p.Unknown)
		if p.Differences > 0 && r.Source != "manual" {
			fmt.Fprintf(&b, l.pick("  差异任务中，未见纠错 %d 项，有纠错 %d 项\n", "  Differences with no correction seen %d · With correction %d\n"), p.QuietDifferences, p.CorrectedDifferences)
		}
		if p.Status == "review_candidate" {
			fmt.Fprintln(&b, "  "+l.label(p.Question))
			fmt.Fprintln(&b, l.pick("  核对范围", "  Check scope"), l.label(p.Scope))
			fmt.Fprintln(&b, l.pick("  可能的反例", "  Possible exception"), l.label(p.Exception))
			fmt.Fprintln(&b, "  "+l.label(p.Next))
		}
		r.locations(&b, l, p, details)
	}
	fmt.Fprintln(&b, l.pick("未见纠错不能证明任务成功。差异仅供复核，未登记试用。", "Silence cannot establish success. Review differences before deciding. No trial recorded."))
	return b.String()
}
