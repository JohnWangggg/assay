package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (g *learnGuideSession) homeStep() {
	g.say("\n[1] 看我的工作记录 · Alma    [2] 对照社区手册    [3] 回顾改变\n[l] 常用项目  [d] 虚构体验  [a] 高级工具与其他来源  [z] English  [q] 退出", "\n[1] Review my Alma work   [2] Compare a guide   [3] Revisit changes\n[l] Shortcuts  [d] Fictional demo  [a] Advanced & sources  [z] 中文  [q] Quit")
	if g.lastDiscovery != nil || g.observed != nil {
		g.say("[i] 个人报告  [n] 比较变化  [e] 核对证据  [m] 本机模型排序", "[i] Personal review  [n] Changes  [e] Evidence  [m] Local ranking")
	}
	if g.observed != nil && g.observed.Alma != nil {
		g.say("[k] 复核技能调用", "[k] Review skill evidence")
	}
	choice := strings.ToLower(g.ask("选择", "Choose"))
	switch choice {
	case "k":
		g.reviewSkill()
	case "":
		g.done = true
	case "l":
		g.shortcuts()
	case "a":
		g.first = false
	case "z":
		g.learnLanguage = !g.learnLanguage
	case "d":
		g.showFindings(discoveryDemo())
	case "1":
		if !g.readSelected(4, true) || g.observed == nil {
			return
		}
		if g.explored != nil {
			g.showFindings(discoverOrders(g.explored, g.observed))
		}
	case "2":
		g.guides, g.explored, g.topics, g.lastDiscovery = nil, nil, 0, nil
		path := g.ask("手册文件路径，回车返回", "Guide file path, Enter to return")
		if path == "" || g.done {
			return
		}
		r := (learnOptions{}).run([]string{path})
		if r == nil {
			g.say("手册未读入。请检查路径和文档格式。", "Guide unavailable. Check the path and file format.")
			return
		}
		g.guides, g.explored, g.topics, g.lastDiscovery = []string{path}, r.Comparison, len(r.Comparison.Families), nil
		if g.topics == 0 && g.observed == nil {
			g.say("未识别出具体建议。请选含明确操作顺序的手册正文。", "No explicit practice found. Choose guidance with a clear action order.")
			return
		}
		if g.observed != nil {
			g.showFindings(discoverOrders(g.explored, g.observed))
		} else {
			g.say("%s", "%s", learnText(*r, bool(g.learnLanguage), false))
			g.say("输入 1 选择 Alma 导出，或用 a → 2 选择其他来源。", "Choose 1 for an Alma export or a → 2 for another source.")
		}
	case "3":
		if !g.radar() {
			g.say("请检查跟踪编号或本地记录。", "Check the track number or local records.")
		}
	case "n":
		g.returnReview(true)
	case "i", "m":
		g.personal(choice == "m")
	case "e":
		g.evidence()
	case "t":
		if !g.assessFinding() {
			g.say("请先选定一条可评估的建议，或用 a → 3。", "Select one finding first or use a → 3.")
		}
	case "p":
		g.practiceDiscovery()
	default:
		g.say("请选择 1、2、3 或菜单字母。", "Choose 1, 2, 3 or a menu letter.")
	}
}

func (g *learnGuideSession) fileHint() {
	g.say("此处需输入文件路径。管道请用 learn --discover 加手册和 --log -。", "Enter a file path here. For pipes use learn --discover with a guide and --log -.")
}
func (g *learnGuideSession) cancelRead() {
	g.say("已取消，未读取日志。", "Cancelled. No log read.")
}

// An absolute project alone carries no information about the base of relative edits.
func (g *learnGuideSession) almaProject(o *observeOptions) bool {
	g.say("相对项目路径以启动目录为工作区。其他工作区请输入 工作区绝对路径 | 相对项目。", "Relative projects use the launch directory. Or enter /workspace | relative/project.")
	raw := g.ask("项目路径（当前目录填 .）", "Project path (. for current directory)")
	base, p, pair := strings.Cut(raw, "|")
	if !pair {
		p = raw
		base = ""
	}
	p, base = strings.TrimSpace(p), strings.TrimSpace(base)
	if !pair && isCrossAbs(p) {
		o.project = p
	} else {
		if !pair {
			var err error
			base, err = os.Getwd()
			if err != nil {
				return false
			}
		}
		if !isCrossAbs(base) || !cleanAlmaPath(base) || isCrossRoot(base) || !filepath.IsLocal(p) || !cleanAlmaPath(p) {
			g.say("请检查工作区和相对项目路径。", "Check the workspace and relative project path.")
			return false
		}
		o.workspace, o.project = base, crossJoin(base, p)
	}
	if !cleanAlmaPath(o.project) || isCrossRoot(o.project) {
		g.say("请提供具体项目目录。", "Supply a specific project directory.")
		return false
	}
	return true
}

func (g *learnGuideSession) showFindings(r *discoveryReport) {
	if r != nil && r.Demo {
		g.clearShortcutInputs()
	}
	g.lastDiscovery = r
	if r == nil {
		g.say("未能对照，请检查所选材料。", "Check the selected sources and try again.")
		return
	}
	if !r.Demo && g.returnReview(false) {
		return
	}
	l := g.learnLanguage
	g.say("主动认知碰撞 · 只读", "Practice discovery · Read-only")
	if r.Demo {
		g.say("内置虚构示例 · 未读取个人记录", "Built-in fictional demo · No personal records read")
	}
	g.say("手册 %d 份 · 修复候选 %d 项 · 待复核 %d 项", "Guides %d · Repair candidates %d · For review %d", len(r.External.Sources), r.Tasks, r.Candidates)
	if r.observed != nil && r.observed.Alma != nil {
		g.say("%s", "%s", almaBrief(r.observed, l))
	}
	for _, p := range r.Patterns {
		g.say("%s · %s｜符合 %d · 不同 %d · 未知 %d", "%s · %s | Match %d · Differ %d · Unknown %d", l.label(p.Practice), l.label(p.Status), p.Matches, p.Differences, p.Unknown)
		if len(p.Anchors) > 0 {
			a := p.Anchors[0]
			g.say("  手册 #%d 第 %d 行", "  Guide #%d L%d", a.Source, a.Line)
		}
		if p.Status == "insufficient_evidence" && r.Tasks > 0 {
			g.say("  缺少完整顺序，请核对请求、修改和检查回执。", "  Check request, edit and result order for missing events.")
		}
		if p.Status == "review_candidate" {
			g.say("  %s\n  也可能是 · %s", "  %s\n  Alternative · %s", l.label(p.Question), l.label(p.Exception))
		}
	}
	if r.Tasks == 0 {
		g.say("请选含独立修复请求与执行顺序的记录。", "Choose a log with an explicit repair request and ordered actions.")
	} else if r.Candidates == 0 {
		g.say("未形成建议。请核对手册条件、检查顺序和样本是否可比。", "No recommendation. Check scope, event order and comparable repairs.")
	}
	g.say("输入 i 看个人报告，e 查依据。尚未登记试用。", "Enter i for a review or e for evidence. No trial recorded.")
	if a := g.singleFinding(); a != nil {
		g.say("[t] 评估手册 #%d 第 %d 行，先核对原文版本", "[t] Assess guide #%d L%d after a version check", a.Source, a.Line)
	} else if r.Candidates > 0 && !r.Demo {
		g.say("请核对条件和反例，再从高级菜单选择 3 评估。", "Review conditions and exceptions, then use Advanced → 3.")
	}
}

func (g *learnGuideSession) singleFinding() *practiceLead {
	r := g.lastDiscovery
	if r == nil || r.Demo || r.Candidates != 1 || r.External != g.explored || r.observed != g.observed {
		return nil
	}
	for _, p := range r.Patterns {
		if p.Status == "review_candidate" && len(p.Anchors) == 1 && len(p.Against) == 0 && len(p.Conditional) == 0 && p.Anchors[0].Source > 0 && p.Anchors[0].Source <= len(g.guides) {
			return &p.Anchors[0]
		}
	}
	return nil
}

func (g *learnGuideSession) assessFinding() bool {
	a := g.singleFinding()
	return a != nil && g.assess(a)
}

func (g *learnGuideSession) evidence() {
	if r := g.lastDiscovery; r != nil {
		g.say("%s", "%s", r.text(g.learnLanguage, true))
		return
	}
	if r := g.observed; r != nil && r.Receipts != nil {
		g.say("%s", "%s", receiptLocations(r, g.learnLanguage))
		return
	}
	g.say("先选择记录或运行虚构体验。", "Choose a record or start the demo first.")
}

func almaBrief(r *observationReport, l learnLanguage) string {
	a := r.Alma
	var b strings.Builder
	fmt.Fprintf(&b, l.pick("Alma · %d 页 · %d 条消息 · 压缩排除 %d 条 · 边界 %d 处\n项目工具 %d/%d", "Alma · Pages %d · Messages %d · Compacted %d · Boundaries %d\nProject tools %d/%d"), max(a.Pages, 1), a.Messages, a.SkippedCompactedMessages, a.CompactionBoundaries, a.Matched, a.Tools)
	if v := r.Verification; v != nil {
		fmt.Fprintf(&b, l.pick("\n任务段 %d · 严格完成声明 %d · 严格验证通过 %d", "\nTask segments %d · Strict claims %d · Strictly verified %d"), v.Tasks, v.Claims, v.Verified)
	}
	if r.Receipts != nil {
		s := r.Receipts.Live
		fmt.Fprintf(&b, l.pick("\n单独复核 make check · 检查通过 %d/%d · 失败 %d · 未知 %d", "\nSeparate make check review · Checks passed %d/%d · Failed %d · Unknown %d"), s.Passed, s.Starts, s.Failed, s.Unknown)
		fmt.Fprintf(&b, l.pick("\n完成线索 · 可关联 %d · 后续活动阻断 %d · 归属不明 %d", "\nCompletion leads · Linked %d · Blocked %d · Unscoped %d"), s.Linked, s.Blocked, s.Unscoped)
		if s.Blocked > 0 {
			md := 0
			for _, item := range s.Items {
				if item.Barrier != nil && item.EditKind == "markdown" {
					md++
				}
			}
			if md > 0 {
				fmt.Fprintf(&b, l.pick("\n可见阻碍中 %d 处涉及 Markdown 编辑。请核对文档与交付版本。", "\nVisible barriers include %d Markdown edits. Check the delivered docs."), md)
			} else {
				b.WriteString(l.pick("\n检查启动后仍有活动。请核对改动文件与最终交付版本。", "\nActivity followed launch. Compare edits with the delivered version."))
			}
		} else if s.Unknown > 0 {
			b.WriteString(l.pick("\n请核对检查是否结束，输出是否完整。", "\nCheck for missing or incomplete command results."))
		}
	}
	if a.Tools > 0 && a.Matched == 0 {
		b.WriteString(l.pick("\n请核对项目目录与工作区，确认相对路径的起点。", "\nCheck project and workspace paths for relative edits."))
	}
	return b.String()
}

func receiptLocations(r *observationReport, l learnLanguage) string {
	var b strings.Builder
	b.WriteString(l.pick("严格验证 · 消息/内容块", "Strict verification · Message/part"))
	if v := r.Verification; v != nil {
		for _, it := range v.Items {
			fmt.Fprintf(&b, l.pick("\n请求 %d/%d", "\nRequest %d/%d"), it.Request.Message, it.Request.Part)
			if c := it.Check; c != nil {
				fmt.Fprintf(&b, l.pick("  检查 %d/%d", "  Check %d/%d"), c.Message, c.Part)
			}
			if c := it.Claim; c != nil {
				fmt.Fprintf(&b, l.pick("  声明 %d/%d", "  Claim %d/%d"), c.Message, c.Part)
			} else {
				b.WriteString(l.pick("  无独立声明", "  No standalone claim"))
			}
		}
		if v.Truncated {
			b.WriteString(l.pick("\n仅列出前 20 项。", "\nFirst 20 items only."))
		}
	}
	b.WriteString(l.pick("\nmake check 线索 · 单独复核，不计入严格验证", "\nmake check leads · Outside strict verification"))
	for _, i := range r.Receipts.Live.Items {
		b.WriteString("\n")
		for n, pos := range []*almaLocation{i.Start, i.Result, i.Barrier, i.Claim} {
			if pos != nil {
				fmt.Fprintf(&b, "%s %d/%d  ", l.pick([]string{"启动", "返回", "阻碍", "声明"}[n], []string{"Start", "Result", "Barrier", "Claim"}[n]), pos.Message, pos.Part)
			}
		}
		switch i.Status {
		case "passed":
			b.WriteString(l.pick("检查通过", "Passed"))
		case "failed":
			b.WriteString(l.pick("检查失败", "Failed"))
		case "unknown":
			b.WriteString(l.pick("结果待核实", "Check result uncertain"))
		}
		switch i.Reason {
		case "missing_task":
			b.WriteString(l.pick("无法定位任务", "No clear task"))
		case "no_prior_receipt":
			b.WriteString(l.pick("未找到更早的 make check 回执", "No earlier make check receipt"))
		case "intervening_activity":
			b.WriteString(l.pick(" · 后续操作待核对", " · Later activity needs review"))
		case "intervening_edit":
			switch i.EditKind {
			case "markdown":
				b.WriteString(l.pick(" · Markdown 文档修改", " · Markdown edit"))
			case "go_test":
				b.WriteString(l.pick(" · Go 测试修改", " · Go test edit"))
			case "go_source":
				b.WriteString(l.pick(" · Go 源码修改", " · Go source edit"))
			default:
				b.WriteString(l.pick(" · 项目文件修改", " · Project edit"))
			}
		}
		if i.TreeMatched {
			b.WriteString(l.pick(" · 当次文件树一致", " · Same tree at check end"))
		}
	}
	if r.Receipts.Live.Truncated {
		b.WriteString(l.pick("\n仅列出前 20 项。", "\nFirst 20 items only."))
	}
	return b.String()
}
