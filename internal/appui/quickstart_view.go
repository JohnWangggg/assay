package appui

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// Keep the project identity independent of both recency and the session host:
// the latter may not be the host whose guard is being changed.
func projectNames(projects []QuickstartProject) []string {
	names := make([]string, len(projects))
	counts := map[string]int{}
	for i, p := range projects {
		name := path.Base(strings.ReplaceAll(p.Name, `\`, "/"))
		if name == "/" || name == "." {
			name = "—"
		}
		names[i] = trimTo(name, 12)
		counts[names[i]]++
	}
	// Check the final, shortened candidates too: two different collision
	// groups can share both a prefix and a parent.
	base := slices.Clone(names)
	seen := map[string]int{}
	for i, name := range names {
		if counts[name] > 1 {
			if parent := projectParent(projects[i].Path); parent != "" {
				names[i] = trimTo(name, 7) + " [" + parent + "]"
			} else {
				seen[name]++ // Never use an unqualified conflicting name.
			}
		}
		seen[names[i]]++
	}
	for i, name := range names {
		if seen[name] > 1 {
			sum := sha256.Sum256([]byte(projects[i].Path))
			names[i] = fmt.Sprintf("%s [#%x]", trimTo(base[i], 7), sum[:4])
		}
	}
	return names
}

func projectParent(raw string) string {
	dir := path.Dir(strings.ReplaceAll(raw, `\`, "/"))
	home, _ := os.UserHomeDir()
	if strings.EqualFold(dir, strings.ReplaceAll(home, `\`, "/")) {
		return ""
	}
	switch strings.ToLower(path.Base(path.Dir(dir))) {
	case "users", "home", "documents and settings":
		return ""
	}
	parent := path.Base(dir)
	if strings.HasPrefix(parent, ".") || len([]rune(parent)) > 8 {
		return ""
	}
	for _, r := range parent {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return ""
		}
	}
	return parent
}

func projectLabels(projects []QuickstartProject) []string {
	labels := projectNames(projects)
	for i, p := range projects {
		if p.Source != "" {
			labels[i] += "   ·   " + trimTo(p.Source, 12)
		}
	}
	return labels
}

func (a *app) quickstartView(c *ui.Context) {
	qs := a.qs
	if qs == nil {
		a.overviewView(c)
		return
	}
	ui.Scroll(c).Fill().Padding(0, 4).Children(func() {
		ui.Box(c).Height(18)
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, a.tr("快速开始", "Quickstart")).FontSize(22).Bold().Grow(1)
			if len(qs.projects) > 0 {
				labels := projectLabels(qs.projects)
				choice := labels[qs.selectedProj]
				ui.Text(c, a.tr("项目", "Project")).FontSize(12).TextColor(c.Theme().TextMuted)
				ui.Select(c.Key("qs-proj"), &choice, labels).Width(302).Label("Project")
				if choice != labels[qs.selectedProj] {
					qs.selectProject(slices.Index(labels, choice))
				}
			}
			if ui.Button(c.Key("qs-refresh"), a.tr("刷新", "Refresh")).Clicked() {
				qs.refresh()
				a.snap = LoadSnapshot(a.home)
			}
		})
		ui.Box(c).Height(16)
		a.quickstartCheckCard(c, qs)
		ui.Box(c).Height(12)
		a.quickstartGuardCard(c, qs)
		ui.Box(c).Height(12)
		a.quickstartSkillsCard(c, qs)
		ui.Box(c).Height(18)
	})
}

func quickCard(c *ui.Context) ui.Element {
	t := c.Theme()
	return ui.Column(c).Background(t.Surface).Border(1, t.Border).Radius(13).Padding(15, 19).Gap(10)
}

func quickBadge(c *ui.Context, text string, color ui.Color) {
	ui.Text(c, text).FontSize(12).Bold().TextColor(color).Background(color.Alpha(.11)).Radius(6).Padding(4, 9).SingleLine()
}

func (a *app) verification(r QuickstartCheckResult) (string, int) {
	if r.Status != "ok" {
		if r.Headline != "" {
			return r.Headline, 0
		}
		return a.tr("暂无可分析的会话", "No session available to check"), 0
	}
	total := r.Full + r.Targeted + r.Unverified
	if total == 0 {
		if r.Unknowns > 0 {
			return a.tr("记录不完整，无法判断验证情况", "Incomplete trace · verification unknown"), 0
		}
		if r.Severity == "muted" && r.Headline != "" {
			return r.Headline, 0
		}
		return a.tr("未观察到可分析的源码改动", "No analyzable source edits observed"), 0
	}
	return fmt.Sprintf(a.tr("%d / %d 个改动周期通过全套测试", "%d of %d edit cycles passed the full suite"), r.Full, total), total
}

func (a *app) quickstartCheckCard(c *ui.Context, qs *quickstartState) {
	t := c.Theme()
	quickCard(c).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Text(c, a.tr("最近会话验证", "Latest session")).FontSize(15).Bold()
			local := a.tr("本机只读 · 不上传", "Read-only · Local only")
			if src := qs.source(); src != "" {
				local = src + "   ·   " + local
			}
			ui.Text(c, local).FontSize(12).TextColor(t.TextMuted).Grow(1)
			if ui.PrimaryButton(c.Key("qs-run-check"), a.tr("重新体检", "Run Check")).Padding(8, 20).Clicked() {
				qs.runCheckNow()
			}
		})
		r := qs.checkResult
		headline, total := a.verification(r)
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			size := float32(17)
			if total > 0 {
				size = 23
			}
			ui.Text(c, headline).Bold().FontSize(size).Grow(1)
			switch {
			case r.Unknowns > 0:
				quickBadge(c, fmt.Sprintf(a.tr("%d 项未知", "%d unknown"), r.Unknowns), t.Warning)
			case total == 0:
				quickBadge(c, a.tr("证据不足", "Insufficient data"), t.TextMuted)
			case r.Unverified+r.Targeted > 0 || r.Severity == "warn":
				quickBadge(c, a.tr("需关注", "Needs review"), t.Warning)
			default:
				quickBadge(c, a.tr("全套通过", "Full suite passed"), t.Accent)
			}
		})
		if total > 0 {
			groups := []struct {
				count int
				label string
				col   ui.Color
			}{
				{r.Full, a.tr("全套通过", "Full suite passed"), t.Accent},
				{r.Targeted, a.tr("仅局部测试", "Targeted only"), t.TextMuted},
				{r.Unverified, a.tr("未验证或失败", "Unverified or failed"), t.Warning},
			}
			ui.Row(c).Height(8).Gap(3).Children(func() {
				for _, g := range groups {
					if g.count > 0 {
						ui.Box(c).Grow(float32(g.count)).Height(8).Background(g.col).Radius(4)
					}
				}
			})
			ui.Row(c).Children(func() {
				for _, g := range groups {
					ui.Row(c).Grow(1).AlignItems(ui.Center).Gap(7).Children(func() {
						ui.Box(c).Size(8, 8).Radius(4).Background(g.col)
						ui.Textf(c, "%d", g.count).FontSize(17).Bold()
						ui.Text(c, g.label).FontSize(12)
					})
				}
			})
		}
		if r.Detail != "" {
			ui.Text(c, r.Detail).FontSize(12).TextColor(t.TextMuted)
		}
		if total == 0 && r.NextHint != "" && r.Status != "ok" {
			ui.Text(c, r.NextHint).FontSize(12).TextColor(t.TextMuted)
		}
	})
}

func (s *quickstartState) source() string {
	if s.checkResult.SourceLabel != "" {
		return s.checkResult.SourceLabel
	}
	if s.checkResult.Status == "ok" && s.currentProjectPath() != "" {
		return s.projects[s.selectedProj].Source
	}
	return ""
}

func (a *app) quickstartGuardCard(c *ui.Context, qs *quickstartState) {
	t := c.Theme()
	quickCard(c).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(14).Children(func() {
			ui.Text(c, a.tr("项目守卫", "Project guard")).FontSize(16).Bold().Grow(1)
			if len(qs.guardState.Hosts) > 0 {
				labels := make([]string, len(qs.guardState.Hosts))
				for i, h := range qs.guardState.Hosts {
					labels[i] = h.Label
				}
				idx := qs.selectedHost
				if ui.Segmented(c.Key("qs-guard-host"), &idx, labels...).Label("Guard Host").Changed() {
					qs.selectHost(idx)
				}
			}
		})
		// Segmented mutates its binding during layout. Read the target, status
		// and action together only after applying that change.
		if _, ok := qs.intent(); !ok {
			ui.Text(c, a.tr("没有可用的项目或宿主，无法更改配置。", "Select an available project and host to change the guard.")).TextColor(t.TextMuted).FontSize(13)
			return
		}
		h := qs.host()
		ui.Row(c).AlignItems(ui.Center).Gap(9).Children(func() {
			target := a.tr("写入目标：", "Write to: ") + h.Label + " · " + projectNames(qs.projects)[qs.selectedProj]
			ui.Text(c, target).FontSize(13).Bold()
			if h.Active {
				quickBadge(c, a.tr("已开启", "On"), t.Accent)
			} else {
				quickBadge(c, a.tr("未开启", "Off"), t.TextMuted)
			}
			ui.Text(c, h.ConfigFile).FontSize(12).TextColor(t.TextMuted).Grow(1)
		})
		if src := qs.source(); src != "" && !strings.EqualFold(src, h.Label) && !strings.EqualFold(src, h.Target) {
			ui.Textf(c, a.tr("会话来自 %s，当前配置仅作用于 %s。", "Session from %s. This setting affects only %s."), src, h.Label).FontSize(12).TextColor(t.Warning)
		}
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			if qs.pendingGuard != nil {
				prompt := a.tr("备份并写入本项目配置？", "Back up and update project config?")
				confirm := a.tr("确认开启", "Confirm enable")
				if h.Active {
					prompt = a.tr("关闭守卫并恢复原配置？若文件已变更会停止。", "Restore the original settings? Later edits stop recovery.")
					confirm = a.tr("确认关闭", "Confirm disable")
				}
				// Keep confirmation across the row from the original hit target.
				if ui.Button(c.Key("qs-guard-confirm"), confirm).Clicked() {
					qs.toggleGuard()
				}
				ui.Text(c, prompt).FontSize(13).TextColor(t.Warning).Grow(1)
				if ui.Button(c.Key("qs-guard-cancel"), a.tr("取消", "Cancel")).Width(128).Clicked() {
					qs.cancelUndo()
				}
			} else {
				ui.Text(c, a.tr("修改前检查失败用例，收尾前检查全套测试。仅限本项目。", "Checks for a failing test before edits and a full suite before finish. Project only.")).FontSize(12).TextColor(t.TextMuted).Grow(1)
				action := a.tr("开启守卫", "Enable guard")
				if h.Active {
					action = a.tr("关闭守卫", "Disable guard")
				}
				if ui.Button(c.Key("qs-guard-toggle"), action).Clicked() {
					qs.requestGuard()
				}
			}
		})
		qs.notice(c, qs.guardNotice, qs.guardNoticeErr)
	})
}

func (s *quickstartState) notice(c *ui.Context, msg string, failed bool) {
	if msg == "" {
		return
	}
	col := c.Theme().Text
	if failed {
		col = c.Theme().Danger
	}
	for _, p := range s.projects {
		if p.Path != "" {
			msg = strings.ReplaceAll(msg, p.Path, "…")
		}
	}
	ui.Text(c, msg).FontSize(12).TextColor(col)
}

func (a *app) quickstartSkillsCard(c *ui.Context, qs *quickstartState) {
	t, sk := c.Theme(), qs.skillsState
	quickCard(c).Children(func() {
		near, reached := 0, 0
		for _, w := range sk.Warnings {
			if w.Bytes >= w.Limit {
				reached++
			} else {
				near++
			}
		}
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, a.tr("技能缓存", "Skill cache")).FontSize(16).Bold()
			ui.Textf(c, a.tr("%d 个技能", "%d cached"), sk.CachedCount).FontSize(12).Grow(1).TextColor(t.TextMuted)
			if near > 0 {
				quickBadge(c, fmt.Sprintf(a.tr("%d 接近阈值", "%d near limit"), near), t.Warning)
			}
			if reached > 0 {
				quickBadge(c, fmt.Sprintf(a.tr("%d 达到或超出", "%d at or over"), reached), t.Danger)
			}
			if len(sk.Warnings) == 0 {
				label := a.tr("暂无缓存", "No cache")
				if sk.CachedCount > 0 {
					label = a.tr("无体积预警", "No size alerts")
				}
				quickBadge(c, label, t.TextMuted)
			}
		})
		if len(sk.Warnings)+len(sk.RecentApplies) > 0 {
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				summary := fmt.Sprintf(a.tr("近期应用 %d 条", "%d recent edits"), len(sk.RecentApplies))
				if len(sk.Warnings) > 0 {
					w := sk.Warnings[0]
					summary = fmt.Sprintf("%s/%s   ·   %d / %d B", trimTo(w.Upstream, 16), trimTo(w.Skill, 30), w.Bytes, w.Limit)
				}
				ui.Text(c, summary).Grow(1).SingleLine().Ellipsis("…").FontSize(12).TextColor(t.TextMuted)
				label := a.tr("查看明细", "Details")
				if qs.expanded {
					label = a.tr("收起", "Collapse")
				}
				if ui.Button(c.Key("qs-details"), label).Clicked() {
					qs.expanded = !qs.expanded
				}
			})
		}
		hairline(c)
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			confirming := qs.confirmUndo
			if confirming && ui.Button(c.Key("qs-undo-confirm"), a.tr("确认回滚", "Confirm rollback")).Clicked() {
				qs.confirmRollback(func() { a.snap = LoadSnapshot(a.home) })
			}
			ui.Column(c).Grow(1).Gap(5).Children(func() {
				ui.Text(c, a.tr("全局历史 · 最近批次", "Global history · Latest batch")).FontSize(13).Bold()
				stamp := sk.LatestStamp
				if stamp == "" {
					stamp = a.tr("暂无可回滚批次", "No batch to restore")
				}
				ui.Text(c, stamp).FontSize(12).TextColor(t.TextMuted)
			})
			if confirming {
				if ui.Button(c.Key("qs-undo-cancel"), a.tr("取消", "Cancel")).Width(128).Clicked() {
					qs.cancelUndo()
				}
			} else if sk.LatestStamp != "" {
				if ui.Button(c.Key("qs-undo-req"), a.tr("回滚此批次", "Roll back batch")).Clicked() {
					qs.requestUndo()
				}
			}
		})
		if qs.confirmUndo {
			ui.Text(c, a.tr("恢复整批文件，不限当前项目。手动编辑过的文件将跳过。", "Restore this batch across projects? Manually edited files will be skipped.")).FontSize(12).TextColor(t.Warning)
		}
		qs.notice(c, qs.undoNotice, qs.undoNoticeErr)
		if qs.expanded {
			for _, w := range sk.Warnings {
				label, col := a.tr("接近", "Near"), t.Warning
				if w.Bytes >= w.Limit {
					label, col = a.tr("达到或超出", "At or over"), t.Danger
				}
				ui.Textf(c, "%s   ·   %s/%s   ·   %d / %d B", label, w.Upstream, w.Skill, w.Bytes, w.Limit).FontSize(12).TextColor(col)
			}
			for _, e := range sk.RecentApplies {
				ui.Textf(c, a.tr("已应用   %s   %s", "Applied   %s   %s"), e.Date, e.Skill).FontSize(12).TextColor(t.TextMuted)
			}
		}
	})
}
