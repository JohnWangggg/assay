package cli

import (
	"fmt"
	"strings"
)

// A personal review is a read-only projection. Each count belongs to one
// practice or receipt population. Never pool two practices over the same log.
type personalReview struct {
	lang     learnLanguage
	scope    string
	takeaway string
	facts    []guideFact
	notes    []string
	next     string
}

func (g *learnGuideSession) personal(local bool) {
	if g.lastDiscovery == nil && (g.observed == nil || g.observed.Alma == nil) {
		g.say("请先选择 Alma 记录、完成一次手册对照或在首页按 d 体验。", "Choose Alma records, compare a guide or use d on the home page first.")
		return
	}
	p := buildPersonal(g.learnLanguage, g.lastDiscovery, g.observed)
	var order []string
	if local {
		facts := p.priorities()
		if len(facts) < 2 {
			g.say("可排序的类别不足，保留原报告。", "Too few categories to rank. Showing the original review.")
		} else {
			g.say("排序范围 · %s", "Ranking scope · %s", p.scope)
			name := g.ask("仅发送固定类别与计数，为本次报告排序。输入可信本机网关名，回车取消", "Send only categories and counts for this review. Trusted local gateway name or Enter to cancel")
			if name == "" || g.done {
				return
			}
			old := g.cmd.ErrOrStderr()
			defer g.cmd.SetErr(old)
			if stage := localMethodStage(g.cmd, name); stage != nil {
				order = rankPersonal(g.cmd.Context(), stage, facts)
			}
			if len(order) == 0 {
				g.say("本机排序不可用，保留原报告。", "Local ranking unavailable. Original review retained.")
			} else {
				g.say("本机模型仅调整阅读顺序。", "Local model selected reading order only.")
			}
		}
	}
	g.say("%s", "%s", p.text(order))
}

func (p *personalReview) fact(code string, n int, zh, en string, args ...any) {
	if n > 0 {
		p.facts = append(p.facts, guideFact{Code: code, Count: n, message: fmt.Sprintf(p.lang.pick(zh, en), args...)})
	}
}

func buildPersonal(l learnLanguage, d *discoveryReport, o *observationReport) personalReview {
	p := personalReview{lang: l, next: l.pick("继续观察，先别增加强制规则。", "Keep observing before adding a rule.")}
	if d != nil {
		o = d.observed // A demo must never inherit the previously selected thread.
		p.scope = fmt.Sprintf(l.pick("本次对照 · 手册 %d 份 · 修复候选 %d 项", "This comparison · Guides %d · Repair candidates %d"), len(d.External.Sources), d.Tasks)
		if d.Source == "manual" {
			p.scope = fmt.Sprintf(l.pick("人工凭据 · %d 项任务，缺少纠错记录", "Manual receipts · %d tasks, correction data unavailable"), d.Tasks)
		}
		if d.Demo {
			p.scope = l.pick("虚构示例 · ", "Fictional demo · ") + p.scope
		}
	}
	if o != nil && o.Alma != nil {
		a := o.Alma
		p.scope = fmt.Sprintf(l.pick("限定线程 · %d 条消息 · 排除压缩前缀 %d 条 · 项目工具 %d/%d", "Thread · %d messages · %d compacted excluded · Project tools %d/%d"), a.Messages, a.SkippedCompactedMessages, a.Matched, a.Tools)
		p.receipts(o)
		if o.Candidates == 0 {
			p.notes = append(p.notes, l.pick("没有可比较的缺陷修复，无法从这份样本判断修复习惯。", "No comparable repairs. Repair habits remain unknown."))
		}
		if a.Tools > 0 && a.Matched == 0 && (o.Receipts == nil || o.Receipts.Live.Starts == 0) {
			p.notes = append(p.notes, l.pick("未匹配到项目工具，请核对工作区和相对路径。", "No project tool matched. Check workspace and relative paths."))
		}
	}
	if d == nil {
		p.notes = append(p.notes, l.pick("还没选手册。按 2 对照一份社区建议。", "No guide selected. Choose 2 to compare a guide."))
	} else {
		p.patterns(d)
	}
	if o != nil && o.Receipts != nil {
		s := o.Receipts.Live
		switch {
		case s.Failed > 0:
			p.takeaway = l.pick("先核实失败的检查，再评估这次交付。", "Start with the nonzero exit before assessing delivery.")
			p.next = l.pick("先查非零退出的命令和失败步骤，再判断是否需要重跑。", "Inspect the nonzero exit and failing step before deciding what to rerun.")
		case s.Unknown > 0:
			p.takeaway = l.pick("部分检查缺少可靠结果，先把它们留作未知。", "Some check results are missing or conflicting.")
			p.next = l.pick("先补齐终态与未截断的输出，再判断检查结果。", "Check terminal status and complete output before judging the result.")
		case s.Blocked > 0:
			p.takeaway = fmt.Sprintf(l.pick("%d 次检查通过。值得追问的是，检查覆盖了最后一次改动吗？", "%d checks passed. Did they cover the last change?"), s.Passed)
			p.next = l.pick("核对交付版本与检查范围。若只改文档，先查链接与格式。", "Check the delivered version and coverage. For docs-only edits, check links and formatting.")
		case s.Starts > 0 && s.Linked == 0 && (d == nil || d.Candidates == 0):
			p.next = l.pick("请对照首条完成声明和最终文件版本，再判断检查覆盖范围。", "Compare the first completion claim with the final version to check coverage.")
		}
	}
	return p
}

func (p *personalReview) receipts(o *observationReport) {
	l := p.lang
	if v := o.Verification; v != nil {
		if v.Claims == 0 {
			p.notes = append(p.notes, l.pick("未识别到独立完成声明，严格验证率未知。", "No standalone claim recognized. Strict verification rate unknown."))
		} else {
			p.fact("verified_claims", v.Verified, "%d/%d 条独立声明前有符合要求的检查。", "%d/%d standalone claims have a qualifying prior check.", v.Verified, v.Claims)
			if v.Claims > v.Verified {
				p.notes = append(p.notes, fmt.Sprintf(l.pick("另有 %d 条声明缺少可归属的检查。", "Claims without an attributable check: %d."), v.Claims-v.Verified))
			}
		}
	}
	if o.Receipts == nil {
		return
	}
	s := o.Receipts.Live
	if s.Starts == 0 {
		p.notes = append(p.notes, l.pick("没有可识别的 make check 回执，其他检查可能另有记录。", "No recognized make check run. Other checks may be recorded elsewhere."))
	}
	p.fact("checks_failed", s.Failed, "有 %d 次检查命令以非零状态退出。", "%d check commands failed with a nonzero exit.", s.Failed)
	p.fact("checks_unknown", s.Unknown, "有 %d 次检查结果无法确认。", "%d checks remain unresolved.", s.Unknown)
	p.fact("checks_passed", s.Passed, "记录中 %d/%d 次 make check 命令通过。可保留这些回执供核对。", "%d/%d make check commands passed. Keep the receipts for review.", s.Passed, s.Starts)
	if s.Starts > 0 {
		p.notes = append(p.notes, fmt.Sprintf(l.pick("%d 条线索可关联到检查。检查通过本身无法证明交付版本已验证。", "Completion leads linked to checks · %d. A pass alone cannot verify the delivered version."), s.Linked))
	}
	p.fact("later_activity", s.Blocked, "%d 条完成线索在检查启动后还有操作，覆盖范围待核实。", "Later activity leaves coverage unclear for %d completion leads.", s.Blocked)
	p.fact("unscoped_claims", s.Unscoped, "%d 条完成线索无法归属到明确请求。", "%d completion leads lack an identifiable request.", s.Unscoped)
	var md, code, trees int
	var location *almaLocation
	for _, i := range s.Items {
		if i.TreeMatched && i.Status == "passed" {
			trees++
		}
		if i.Barrier == nil || i.Claim == nil {
			continue
		}
		switch i.EditKind {
		case "markdown":
			md++
			if location == nil {
				location = i.Barrier
			}
		case "go_source", "go_test":
			code++
		}
	}
	if location != nil {
		p.fact("markdown_edits", md, "可见阻碍中 %d 处涉及 Markdown，例如消息/块 %d/%d。文档编辑本身不能证明代码有误。", "%d visible barriers involved Markdown, e.g. message/part %d/%d. This alone does not establish a code defect.", md, location.Message, location.Part)
	}
	p.fact("code_edits", code, "可见阻碍中 %d 处涉及 Go 实现或测试，请重查受影响的测试。", "%d visible barriers involved Go code or tests. Recheck affected tests.", code)
	p.fact("tree_matches", trees, "%d 次检查结束时文件树一致。后续交付仍需单独核对。", "%d visible checks ended on the expected tree. Confirm later delivery separately.", trees)
	if s.Truncated {
		p.notes = append(p.notes, l.pick("编辑类型与文件树仅统计前 20 条明细。", "Edit and tree counts cover the first 20 items only."))
	}
}

func (p *personalReview) patterns(d *discoveryReport) {
	l := p.lang
	found := false
	for _, q := range d.Patterns {
		if len(q.Anchors)+len(q.Against)+len(q.Conditional) == 0 {
			continue
		}
		found = true
		name := l.label(q.Practice)
		if len(q.Anchors) > 0 {
			a := q.Anchors[0]
			p.fact("external_support", len(q.Anchors), "手册 #%d L%d 建议「%s」。", "Guide #%d L%d recommends %s.", a.Source, a.Line, name)
		}
		if n := len(q.Conditional) + len(q.Against); n > 0 {
			var refs []string
			if len(q.Against) > 0 {
				a := q.Against[0]
				refs = append(refs, fmt.Sprintf(l.pick("相反意见 %d 条，见 #%d L%d", "%d objections, see #%d L%d"), len(q.Against), a.Source, a.Line))
			}
			if len(q.Conditional) > 0 {
				a := q.Conditional[0]
				refs = append(refs, fmt.Sprintf(l.pick("条件待核实 %d 条，见 #%d L%d", "%d unverified conditions, see #%d L%d"), len(q.Conditional), a.Source, a.Line))
			}
			p.fact("external_exceptions", n, "「%s」有待核实的范围 · %s", "%s needs a scope review · %s", name, strings.Join(refs, " · "))
			p.next = l.pick("先核对相反意见和适用范围，再决定是否值得尝试。", "Review objections and scope before considering a trial.")
		}
		if len(q.Anchors) == 0 {
			p.notes = append(p.notes, name+" · "+l.label(q.Status))
			continue
		}
		if d.Tasks == 0 {
			continue
		}
		p.fact("order_unknown", q.Unknown, "%s有 %d 项顺序未知，先核对记录完整性。", "%s has %d unknown orders. Check record completeness.", name, q.Unknown)
		// Mirror discovery's two-task screening threshold. This is a suggestion
		// for this sample, never a journal decision or a benefit estimate.
		if q.Status == "observed_alignment" && q.Matches >= 2 && q.Matches == d.Tasks && len(q.Conditional)+len(q.Against) == 0 {
			p.fact("order_matches", q.Matches, "可以保留 · 「%s」在本次 %d/%d 项任务中都做到了。", "%s matches %d/%d observed orders. Keep this order for now.", name, q.Matches, d.Tasks)
		} else if q.Differences == 0 || q.Unknown > 0 {
			p.fact("order_matches", q.Matches, "本次 %d/%d 项任务符合「%s」，先核对其他样本。", "%d/%d tasks match %s. Check more cases.", q.Matches, d.Tasks, name)
		} else if q.Matches > 0 {
			p.fact("order_matches", q.Matches, "本次 %d/%d 项任务符合「%s」。", "%d/%d tasks match %s.", q.Matches, d.Tasks, name)
		}
		if q.Differences == 0 {
			continue
		}
		line := fmt.Sprintf(l.pick("值得核对 · %d/%d 项任务与「%s」顺序不同。", "Review · %d/%d tasks differed from %s. "), q.Differences, d.Tasks, name)
		if q.Status == "review_candidate" {
			if p.takeaway == "" {
				if q.Practice == "test_first" {
					p.takeaway = l.pick("先看测试顺序。动手前有没有独立复现过缺陷？", "Check test order first. Was the defect reproduced before editing?")
				} else {
					p.takeaway = fmt.Sprintf(l.pick("先核对「%s」的重复差异。", "Check recurring differences in %s first."), name)
				}
			}
			line += "\n" + l.label(q.Question) + l.pick("可能的例外 · ", " Possible exception · ") + l.label(q.Exception)
			if len(q.Conditional)+len(q.Against) == 0 {
				p.next = l.pick("先复核差异和例外，再用同类任务比较额外耗时与返工。", "Review differences and exceptions, then compare cost and rework on similar tasks.")
			}
		} else {
			line += l.pick("单个案例不足以说明长期习惯。", "One example cannot establish a habit.")
		}
		p.fact("order_differences", q.Differences, "%s", "%s", line)
	}
	if !found {
		p.notes = append(p.notes, l.pick("未识别到可对照的建议。请检查手册正文和适用条件。", "No comparable advice recognized. Review the guide and its scope."))
	}
	if d.Tasks == 0 && (d.observed == nil || d.observed.Alma == nil) {
		p.notes = append(p.notes, l.pick("缺少可比较任务，请补充同类请求和操作顺序。", "No comparable tasks. Supply similar requests and their event order."))
	}
}

// Keep facts separate in the display. Repeated codes represent evidence for
// different practices, so send the number of affected practices, never a sum
// that double-counts tasks. No actual text or positions leave the process.
func (p personalReview) priorities() []guideFact {
	var counts []guideFact
	indexes := map[string]int{}
	for _, f := range p.facts {
		if i, ok := indexes[f.Code]; ok {
			counts[i].Count++
			continue
		}
		indexes[f.Code] = len(counts)
		counts = append(counts, guideFact{Code: f.Code, Count: 1})
	}
	for _, f := range p.facts {
		if !strings.HasPrefix(f.Code, "order_") && !strings.HasPrefix(f.Code, "external_") {
			counts[indexes[f.Code]].Count = f.Count
		}
	}
	return counts
}

func (p personalReview) text(order []string) string {
	l := p.lang
	lines := []string{l.pick("个人实践报告 · 只读", "Personal review · Read-only"), p.scope}
	if p.takeaway != "" {
		lines = append(lines, p.takeaway)
	}
	used := map[string]bool{}
	for _, key := range order {
		if used[key] {
			continue
		}
		for _, f := range p.facts {
			if f.Code == key {
				lines = append(lines, f.message)
			}
		}
		used[key] = true
	}
	for _, f := range p.facts {
		if !used[f.Code] {
			lines = append(lines, f.message)
		}
	}
	lines = append(lines, p.notes...)
	lines = append(lines, l.pick("下一步 · ", "Next · ")+p.next, l.pick("仅供复核，尚无收益结论，未登记试用。", "For review only. Benefit unproven. No trial recorded."))
	return strings.Join(lines, "\n")
}
