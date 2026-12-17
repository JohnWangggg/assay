package cli

import (
	"path/filepath"
	"slices"
	"strconv"
)

func shortcutTag(value string) string {
	if value == "" {
		return "—"
	}
	return methodHash([]byte(value))[:12]
}

func (g *learnGuideSession) shortcutScope(s learnShortcut) {
	g.say("%s · SHA-256 前 12 位", "%s · SHA-256 prefixes", s.Name)
	if s.Source == "@alma" {
		g.say("@alma · 调用本机 Alma，读取指定线程全部原始页", "@alma · Run local Alma to fetch all raw pages of this thread")
	} else {
		g.say("导出文件 %s · 内容 %.12s", "Export file %s · Content %.12s", shortcutTag(s.Source), s.Digest)
	}
	g.say("项目 %s · 工作区 %s · 线程 %s", "Project %s · Workspace %s · Thread %s", shortcutTag(s.Project), shortcutTag(s.Workspace), shortcutTag(s.Thread))
	if s.Guide == "" {
		g.say("无手册", "No guide")
	} else {
		g.say("手册 %s · 内容 %.12s", "Guide %s · Content %.12s", shortcutTag(s.Guide), s.GuideDigest)
	}
}

func (g *learnGuideSession) clearShortcutInputs() {
	g.observed, g.lastDiscovery, g.reviewScope, g.shortcut = nil, nil, "", learnShortcut{}
	g.guides, g.explored, g.topics = nil, nil, 0
	g.report, g.reload, g.result, g.book, g.track, g.resultHead = nil, nil, nil, nil, "", ""
}

func (g *learnGuideSession) shortcuts() {
	items, rev, ok := readShortcuts(g.home)
	if !ok {
		g.clearShortcutInputs()
		g.say("常用项目配置无效或不安全，未读取材料。", "Unsafe or invalid shortcuts. No sources read.")
		return
	}
	for i, s := range items {
		g.say("[%d] %s", "[%d] %s", i+1, s.Name)
	}
	choice := g.ask("编号读取  [s] 保存当前  [f] 忘记  回车返回", "Number to load  [s] Save current  [f] Forget  Enter to return")
	if choice == "s" {
		g.saveShortcut(items, rev)
		return
	}
	g.clearShortcutInputs()
	if choice == "" {
		return
	}
	forget := choice == "f"
	if forget {
		choice = g.ask("忘记哪个编号", "Number to forget")
	}
	n, err := strconv.Atoi(choice)
	if err != nil || n < 1 || n > len(items) || strconv.Itoa(n) != choice {
		return
	}
	s := items[n-1]
	g.shortcutScope(s)
	if forget {
		if g.ask("输入 SAVE 忘记此项目，保留原文件和历史", "SAVE to forget this shortcut. Files and history stay intact") == "SAVE" {
			g.commitShortcuts(rev, slices.Delete(items, n-1, n), true)
		}
		return
	}
	if g.ask("输入 READ 仅读取上述范围，回车取消", "READ to load only this scope, Enter to cancel") != "READ" {
		g.cancelRead()
		return
	}
	if _, current, valid := readShortcuts(g.home); !valid || current != rev || !g.loadShortcut(s) {
		g.clearShortcutInputs()
		g.say("配置或材料已变化或不可用。请用 1 重新选择。", "Shortcut or sources changed or unavailable. Choose 1 to start again.")
	}
}

func (g *learnGuideSession) saveShortcut(items []learnShortcut, rev string) {
	s := g.shortcut
	if g.observed == nil || g.observed.Alma == nil || len(g.guides) > 1 {
		g.say("请先读取一份 Alma 记录，可选一份手册。", "Read one Alma source first, optionally with one guide.")
		return
	}
	if len(g.guides) == 1 {
		s.Guide, _ = filepath.Abs(g.guides[0])
		s.GuideDigest = g.explored.Sources[0].SHA
	}
	s.Name = g.ask("小写代号，字母开头，可含数字和 -，最多 24 位", "Lowercase name, letter first, digits and - allowed, max 24")
	items = append(items, s)
	if !validShortcuts(items) {
		g.say("请检查代号、重复项和范围，最多 12 项。", "Check name, duplicates and scope. Maximum 12 shortcuts.")
		return
	}
	g.shortcutScope(s)
	g.say("本机私有配置将保留代号、路径、线程 ID 和摘要，不含正文。", "Private local config keeps name, paths, thread ID and hashes. No text.")
	if g.ask("输入 SAVE 保存，回车取消", "SAVE to store, Enter to cancel") == "SAVE" {
		g.commitShortcuts(rev, items, false)
	}
}

func (g *learnGuideSession) commitShortcuts(rev string, items []learnShortcut, forget bool) {
	if g.done || g.cmd.Context().Err() != nil || !writeShortcuts(g.home, rev, items) {
		g.say("未写入，请重新打开常用项目。", "No change saved. Reopen shortcuts.")
	} else if forget {
		g.say("已忘记常用项目。", "Shortcut forgotten.")
	} else {
		g.say("已保存常用项目。", "Shortcut saved.")
	}
}

// Validate the guide before starting Alma. Replay exactly the bytes we checked.
func (g *learnGuideSession) loadShortcut(s learnShortcut) bool {
	if !s.valid() || g.done || g.cmd.Context().Err() != nil {
		return false
	}
	if s.Guide != "" {
		r := (learnOptions{}).run([]string{s.Guide})
		if r == nil || r.Comparison.Sources[0].SHA != s.GuideDigest {
			return false
		}
		g.guides, g.explored, g.topics = []string{s.Guide}, r.Comparison, len(r.Comparison.Families)
	}
	o := observeOptions{source: "alma", episodes: true, project: s.Project, workspace: s.Workspace, thread: s.Thread}
	path := s.Source
	var data []byte
	if path == "@alma" {
		path = "-"
		data = selectedThread(g.cmd.Context(), o.thread, threadPage)
	} else {
		data = readObservation(path, 32<<20)
		if methodHash(data) != s.Digest {
			return false
		}
	}
	if len(data) == 0 || !g.scanSource(path, o, data) {
		return false
	}
	if g.explored != nil {
		g.showFindings(discoverOrders(g.explored, g.observed))
	}
	return true
}
