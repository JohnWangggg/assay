package cli

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func (g *learnGuideSession) scanSource(path string, o observeOptions, data []byte) bool {
	g.observed, g.lastDiscovery = nil, nil
	g.shortcut, g.reviewScope = learnShortcut{}, ""
	input := path
	if o.source == "alma" {
		if data == nil {
			data = readObservation(path, 32<<20)
		}
		input = "-"
	}
	o.receipts = o.source == "alma"
	r := observeFiles([]string{input}, o, bytes.NewReader(data))
	if r == nil {
		g.say("未读入记录。请核对文件、完整分页、项目范围和来源标识。", "Check the file, complete pages, project scope and source ID.")
		return false
	}
	g.observed = r
	identity := o.thread
	if o.source != "alma" {
		identity = r.sessionDigest
	} else {
		g.shortcut = learnShortcut{Project: o.project, Workspace: o.workspace, Thread: o.thread}
		if path == "-" {
			g.shortcut.Source = "@alma"
		} else {
			g.shortcut.Source, _ = filepath.Abs(path)
			g.shortcut.Digest = methodHash(data)
		}
	}
	g.reviewScope = learnHash([]string{"scope-v1", o.source, o.space, o.project, o.workspace, identity})
	if g.first && r.Alma != nil {
		if g.explored == nil && !g.returnReview(false) {
			g.say("修复候选 %d 项 · 仅读取所选线程\n%s", "Repair candidates %d · Selected thread only\n%s", r.Candidates, almaBrief(r, g.learnLanguage))
			if r.Candidates == 0 {
				g.say("缺少可比较的修复请求。可用 e 核对检查位置。", "No comparable repairs. Use e to inspect checks.")
			}
			g.say("下一步 · 输入 2 选择手册，对照本次记录。", "Next · Choose 2 to compare this snapshot with a guide.")
		}
		return true
	}
	g.say("候选 %d · 先失败 %d · 先修改 %d · 未知 %d · 疑似返工 %d", "Candidates %d · Failure first %d · Edit first %d · Unknown %d · Possible rework %d", r.Candidates, r.Stats.Correct, r.Stats.Observable-r.Stats.Correct, r.Candidates-r.Stats.Observable, r.ReworkCandidates)
	for _, row := range r.Cases {
		if row.Candidate {
			g.say("任务 #%d · 请求位置 %d · %s", "Task #%d · Request position %d · %s", row.Number, row.Request, row.Order)
		}
	}
	g.say("仅供筛选，资格和实际收益仍需核实。", "Screening only. Eligibility and actual benefit require review.")
	return true
}

func (g *learnGuideSession) remember(alias string) {
	key := ":" + learnTrackID(alias)
	if !slices.Contains(g.tracks, key) {
		g.tracks = append(g.tracks, key)
	}
}

func (g *learnGuideSession) history(alias string) *learnTracking {
	if !guideSlug(alias) && !(strings.HasPrefix(alias, ":") && learnDigest.MatchString(alias[1:])) {
		return nil
	}
	v := (learnChanges{track: alias, history: true}).record(g.home, &learnReport{}, time.Now().UTC())
	if v != nil {
		g.remember(alias)
	}
	return v
}

func (g *learnGuideSession) timeline() bool {
	alias := g.ask("已有跟踪别名", "Existing track alias")
	v := g.history(alias)
	if v == nil {
		return false
	}
	r := buildTimeline(v.History, false)
	if r == nil {
		return false
	}
	g.say("%s", "%s", r.text(g.learnLanguage, false))
	return true
}

func (g *learnGuideSession) practiceDiscovery() bool {
	var result *discoveryReport
	mode := g.ask("d 虚构示例  1 选择手册和日志  2 对照本次已选材料，回车返回", "d Demo  1 Select guides and a log  2 Compare this session's selected inputs, Enter to return")
	switch mode {
	case "":
		return true
	case "d":
		result = discoveryDemo()
	case "1", "2":
		if mode == "1" {
			g.clearShortcutInputs()
			if !g.explore() {
				return false
			}
			n := g.number("1 Claude Code  2 OMP  3 Mem  4 Alma", "1 Claude Code  2 OMP  3 Mem  4 Alma", 1, 4)
			if n < 1 {
				return false
			}
			if !g.readSelected(n, true) {
				return false
			}
			if g.observed == nil {
				return true
			}
		}
		if g.explored == nil || g.observed == nil {
			g.say("先用 1 选择外部手册，再用 2 观察任务。", "Choose guides with 1 and observe a log with 2 first.")
			return true
		}
		result = discoverOrders(g.explored, g.observed)
	default:
		return false
	}
	if result == nil {
		return false
	}
	g.showFindings(result)
	return true
}

func (g *learnGuideSession) explore() bool {
	g.explored, g.guides, g.lastDiscovery = nil, nil, nil
	var paths, communities []string
	for len(paths) < 64 {
		path := g.ask("方法文档路径，留空结束选择", "Guide file path, blank to finish")
		if path == "" {
			break
		}
		community := g.ask("社区代号，例如 team-a", "Community slug, e.g. team-a")
		if !guideSlug(community) {
			return false
		}
		paths = append(paths, path)
		communities = append(communities, community)
	}
	if g.done || len(paths) == 0 {
		return false
	}
	r := (learnOptions{communities: communities}).run(paths)
	if r == nil {
		return false
	}
	g.explored, g.guides = r.Comparison, paths
	g.topics = len(r.Comparison.Families)
	g.say("%s", "%s", learnText(*r, bool(g.learnLanguage), true))
	return true
}

func (g *learnGuideSession) observe() bool {
	choice := g.number("记录来源  1 Claude Code  2 OMP  3 Mem 导出  4 Alma 导出", "Source  1 Claude Code  2 OMP  3 Mem export  4 Alma export", 1, 4)
	if choice < 1 {
		g.clearShortcutInputs()
		return false
	}
	if !g.readSelected(choice, false) {
		return false
	}
	if g.explored != nil && g.observed != nil {
		g.showFindings(discoverOrders(g.explored, g.observed))
	}
	return true
}

func (g *learnGuideSession) readSelected(choice int, confirm bool) bool {
	// Keep a guide selected before the first read, never one from a prior Alma source.
	if g.shortcut.Source != "" {
		g.clearShortcutInputs()
	} else {
		g.observed, g.lastDiscovery, g.reviewScope = nil, nil, ""
	}
	o := observeOptions{episodes: true, source: []string{"claude-code", "omp", "mem", "alma"}[choice-1]}
	if choice == 4 && g.first {
		g.say("输入 @alma 读取指定线程，或输入已有导出文件路径。", "Use @alma for one thread or enter an existing export path.")
	}
	path := g.ask("单个文件路径或所示来源", "File path or listed source")
	if path == "" || path == "-" {
		g.fileHint()
		return false
	}
	if choice == 3 {
		o.space = g.ask("精确空间 ID", "Exact space ID")
		o.project = g.ask("项目绝对路径，明确仅按已选空间筛选请输入 SPACE", "Absolute project directory or SPACE to restrict only to the selected space")
		if o.project == "SPACE" && sourceID(o.space) {
			o.project = ""
			return g.authorizeFile(path, o, confirm)
		}
	} else {
		if choice == 4 {
			if !g.almaProject(&o) {
				return false
			}
		} else {
			o.project = g.ask("精确项目绝对路径", "Exact absolute project directory")
		}
	}
	if !isCrossAbs(o.project) || isCrossRoot(o.project) {
		return false
	}
	if choice == 4 {
		o.thread = g.ask("精确线程 ID", "Exact thread ID")
		if !almaID.MatchString(o.thread) {
			g.say("线程 ID 无效，请核对后重试。", "Invalid thread ID. Check and retry.")
			return false
		}
		if g.first && path == "@alma" {
			if g.ask("输入 READ 调用本机 Alma 读取此线程的全部原始页，回车取消", "Type READ to fetch this thread via local Alma, Enter to cancel") != "READ" || g.done {
				g.cancelRead()
				return true
			}
			data := selectedThread(g.cmd.Context(), o.thread, threadPage)
			if len(data) == 0 {
				g.say("无法读取完整线程。检查 Alma 或改用完整导出文件。", "Alma unavailable or export incomplete. Check Alma or use a complete file.")
				return false
			}
			return g.scanSource("-", o, data)
		}
	}
	if g.done {
		return false
	}
	return g.authorizeFile(path, o, confirm)
}

func (g *learnGuideSession) authorizeFile(path string, o observeOptions, confirm bool) bool {
	if confirm && g.ask("输入 READ 仅本次读取该文件，回车取消", "Type READ to inspect this file once, Enter to cancel") != "READ" {
		g.cancelRead()
		return true
	}
	if g.done {
		return false
	}
	return g.scanSource(path, o, nil)
}
