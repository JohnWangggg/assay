package appui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// QuickstartProject is one auto-discovered local project candidate shown in the
// minimal home view. Path stays internal to the backend callback and is never
// rendered verbatim in the window.
type QuickstartProject struct {
	Name   string
	Source string
	Age    string
	Path   string
}

// QuickstartCheckResult is the plain-language summary rendered inside Card 1.
type QuickstartCheckResult struct {
	Status      string // "ok" | "no_sessions" | "unreadable"
	ProjectName string
	SourceLabel string
	Badge       string // e.g. "稳健"/"Healthy" | "需关注"/"Needs review" | ...
	Severity    string // "good" | "warn" | "muted"
	Headline    string
	Detail      string
	NextHint    string
}

// QuickstartGuardHost reports one host's project-local guardrail state.
type QuickstartGuardHost struct {
	Target     string // "claude-code" | "codex" | "omp"
	Label      string // "Claude Code" | "Codex" | "OMP"
	Active     bool
	ConfigFile string // relative sidecar path only
}

// QuickstartGuardState is the project-scoped guard status rendered in Card 2.
type QuickstartGuardState struct {
	ProjectName   string
	ProjectPath   string
	AnyActive     bool
	DefaultTarget string
	Hosts         []QuickstartGuardHost
}

// QuickstartSkillWarning is one cached skill near/over the 20K compaction limit.
type QuickstartSkillWarning struct {
	Upstream string
	Skill    string
	Bytes    int
	Limit    int
}

// QuickstartAppliedEntry is one applied skill patch from the append-only ledger.
type QuickstartAppliedEntry struct {
	Stamp string
	Skill string
	Date  string
}

// QuickstartSkillsState is the skill-health and rollback summary rendered in Card 3.
type QuickstartSkillsState struct {
	CachedCount   int
	Warnings      []QuickstartSkillWarning
	RecentApplies []QuickstartAppliedEntry
	LatestStamp   string
}

// QuickstartBackend connects the three-card home view to the CLI's real
// zero-LLM check, reversible project-local guard toggle, and rollback engines
// without creating a package import cycle.
type QuickstartBackend struct {
	ListProjects   func() []QuickstartProject
	RunCheck       func(projectPath string, zh bool) QuickstartCheckResult
	GuardStatus    func(projectPath string) QuickstartGuardState
	GuardToggle    func(projectPath, target string, enable, zh bool) (QuickstartGuardState, string, error)
	SkillsState    func() QuickstartSkillsState
	RollbackLatest func(stamp string, zh bool) (string, error)
}

type quickstartState struct {
	backend        *QuickstartBackend
	zh             bool
	projects       []QuickstartProject
	selectedProj   int
	checkResult    QuickstartCheckResult
	hasChecked     bool
	guardState     QuickstartGuardState
	selectedHost   int
	guardNotice    string
	guardNoticeErr bool
	skillsState    QuickstartSkillsState
	confirmUndo    bool
	undoNotice     string
	undoNoticeErr  bool
}

func newQuickstartState(backend *QuickstartBackend, zh bool) *quickstartState {
	s := &quickstartState{backend: backend, zh: zh}
	s.refresh()
	return s
}

func (s *quickstartState) setLang(zh bool) {
	if s.zh == zh {
		return
	}
	s.zh = zh
	s.guardNotice = ""
	s.guardNoticeErr = false
	s.undoNotice = ""
	s.undoNoticeErr = false
	s.confirmUndo = false
	s.loadForSelectedProject()
}

func (s *quickstartState) currentProjectPath() string {
	if len(s.projects) == 0 || s.selectedProj < 0 || s.selectedProj >= len(s.projects) {
		return ""
	}
	return s.projects[s.selectedProj].Path
}

func (s *quickstartState) currentHostTarget() string {
	if len(s.guardState.Hosts) == 0 {
		return "claude-code"
	}
	if s.selectedHost < 0 || s.selectedHost >= len(s.guardState.Hosts) {
		return s.guardState.Hosts[0].Target
	}
	return s.guardState.Hosts[s.selectedHost].Target
}

func (s *quickstartState) currentHostActive() bool {
	if len(s.guardState.Hosts) == 0 || s.selectedHost < 0 || s.selectedHost >= len(s.guardState.Hosts) {
		return s.guardState.AnyActive
	}
	return s.guardState.Hosts[s.selectedHost].Active
}

func (s *quickstartState) syncDefaultHostIndex() {
	if len(s.guardState.Hosts) == 0 {
		s.selectedHost = 0
		return
	}
	for i, h := range s.guardState.Hosts {
		if h.Active {
			s.selectedHost = i
			return
		}
	}
	for i, h := range s.guardState.Hosts {
		if h.Target == s.guardState.DefaultTarget {
			s.selectedHost = i
			return
		}
	}
	if s.selectedHost < 0 || s.selectedHost >= len(s.guardState.Hosts) {
		s.selectedHost = 0
	}
}

func (s *quickstartState) refresh() {
	if s.backend == nil {
		return
	}
	prevPath := s.currentProjectPath()
	if s.backend.ListProjects != nil {
		s.projects = s.backend.ListProjects()
	}
	s.selectedProj = 0
	if prevPath != "" {
		for i, p := range s.projects {
			if p.Path == prevPath {
				s.selectedProj = i
				break
			}
		}
	}
	s.loadForSelectedProject()
	if s.backend.SkillsState != nil {
		s.skillsState = s.backend.SkillsState()
	}
	s.confirmUndo = false
}

func (s *quickstartState) selectProject(idx int) {
	if idx < 0 || idx >= len(s.projects) || idx == s.selectedProj {
		return
	}
	s.selectedProj = idx
	s.guardNotice = ""
	s.guardNoticeErr = false
	s.confirmUndo = false
	s.loadForSelectedProject()
}

func (s *quickstartState) loadForSelectedProject() {
	if s.backend == nil {
		return
	}
	proj := s.currentProjectPath()
	if s.backend.RunCheck != nil {
		s.checkResult = s.backend.RunCheck(proj, s.zh)
		s.hasChecked = true
	}
	if s.backend.GuardStatus != nil {
		s.guardState = s.backend.GuardStatus(proj)
		s.syncDefaultHostIndex()
	}
}

func (s *quickstartState) runCheckNow() {
	if s.backend == nil {
		return
	}
	proj := s.currentProjectPath()
	if s.backend.RunCheck != nil {
		s.checkResult = s.backend.RunCheck(proj, s.zh)
		s.hasChecked = true
	}
	if s.backend.GuardStatus != nil {
		s.guardState = s.backend.GuardStatus(proj)
	}
	if s.backend.SkillsState != nil {
		s.skillsState = s.backend.SkillsState()
	}
}

func (s *quickstartState) toggleGuard() {
	if s.backend == nil || s.backend.GuardToggle == nil {
		return
	}
	proj := s.currentProjectPath()
	target := s.currentHostTarget()
	enable := !s.currentHostActive()
	nextState, msg, err := s.backend.GuardToggle(proj, target, enable, s.zh)
	if err != nil {
		s.guardNotice = err.Error()
		s.guardNoticeErr = true
		return
	}
	s.guardState = nextState
	s.guardNotice = msg
	s.guardNoticeErr = false
}

func (s *quickstartState) requestUndo() {
	if s.skillsState.LatestStamp == "" {
		return
	}
	s.confirmUndo = true
	s.undoNotice = ""
	s.undoNoticeErr = false
}

func (s *quickstartState) cancelUndo() {
	s.confirmUndo = false
}

func (s *quickstartState) confirmRollback(onReload func()) {
	if s.backend == nil || s.backend.RollbackLatest == nil || s.skillsState.LatestStamp == "" {
		s.confirmUndo = false
		return
	}
	msg, err := s.backend.RollbackLatest(s.skillsState.LatestStamp, s.zh)
	s.confirmUndo = false
	if err != nil {
		s.undoNotice = err.Error()
		s.undoNoticeErr = true
		return
	}
	s.undoNotice = msg
	s.undoNoticeErr = false
	if s.backend.SkillsState != nil {
		s.skillsState = s.backend.SkillsState()
	}
	if onReload != nil {
		onReload()
	}
}

func (a *app) quickstartView(c *ui.Context) {
	t := c.Theme()
	qs := a.qs
	if qs == nil {
		a.overviewView(c)
		return
	}

	ui.Scroll(c).Fill().Padding(0, 4).Children(func() {
		// Top Header
		ui.Row(c).AlignItems(ui.Center).Padding(20, 0).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(4).Children(func() {
				ui.Text(c, a.tr("Assay · 快速开始", "Assay · Quickstart")).FontSize(22).Bold()
				ui.Text(c, a.tr(
					"不用记命令行，不改全局设置。三张卡片完成体检、开守卫与随时回滚。",
					"No CLI flags, no global config edits. Check sessions, toggle guardrails, and roll back in three cards.",
				)).FontSize(12).TextColor(t.TextMuted)
			})
			if ui.Button(c.Key("qs-refresh"), a.tr("刷新", "Refresh")).Clicked() {
				qs.refresh()
				a.snap = LoadSnapshot(a.home)
			}
		})

		// Recent Project Switcher (auto-discovered, basenames only)
		if len(qs.projects) > 0 {
			limit := len(qs.projects)
			if limit > 4 {
				limit = 4
			}
			labels := make([]string, 0, limit)
			for i := 0; i < limit; i++ {
				labels = append(labels, trimTo(qs.projects[i].Name, 18))
			}
			ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(0, 0).Children(func() {
				ui.Text(c, a.tr("当前项目", "Project")).FontSize(11).TextColor(t.TextMuted).SingleLine().Shrink(0)
				idx := qs.selectedProj
				if idx < 0 || idx >= limit {
					idx = 0
				}
				if ui.Segmented(c.Key("qs-proj"), &idx, labels...).Label("Project").Changed() {
					qs.selectProject(idx)
				}
			})
			ui.Box(c).Height(12)
		} else {
			ui.Text(c, a.tr(
				"尚未自动发现本机项目会话；用 AI 助手写一段代码后点右上角「刷新」即可识别。",
				"No local coding sessions found yet. Run a session in Claude Code, Codex, or OMP, then click Refresh.",
			)).FontSize(11).TextColor(t.TextMuted)
			ui.Box(c).Height(10)
		}

		// Card 1: One-step Health Check
		a.quickstartCheckCard(c, qs)
		ui.Box(c).Height(14)

		// Card 2: One-click Reversible Guardrail Toggle
		a.quickstartGuardCard(c, qs)
		ui.Box(c).Height(14)

		// Card 3: Skill Health & 1-click Rollback
		a.quickstartSkillsCard(c, qs)
		ui.Box(c).Height(20)
	})
}

func (a *app) quickstartCheckCard(c *ui.Context, qs *quickstartState) {
	t := c.Theme()
	res := qs.checkResult
	badgeCol := colMuted
	switch res.Severity {
	case "good":
		badgeCol = semanticCompliant(c)
	case "warn":
		badgeCol = semanticViolated(c)
	}
	title := a.tr("① 一键项目体检", "1. Session Health Check")
	if res.ProjectName != "" {
		if res.SourceLabel != "" {
			title = a.tr(
				fmt.Sprintf("① 一键项目体检 · %s（%s）", res.ProjectName, res.SourceLabel),
				fmt.Sprintf("1. Health Check · %s (%s)", res.ProjectName, res.SourceLabel),
			)
		} else {
			title = a.tr(
				fmt.Sprintf("① 一键项目体检 · %s", res.ProjectName),
				fmt.Sprintf("1. Health Check · %s", res.ProjectName),
			)
		}
	}

	ui.Column(c).Background(t.Surface).Radius(10).Padding(16, 18).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, title).FontSize(15).Bold().Grow(1)
			badge := res.Badge
			if badge == "" {
				badge = a.tr("待体检", "Ready")
			}
			ui.Text(c, badge).FontSize(12).Bold().TextColor(badgeCol)
		})
		headline := res.Headline
		if headline == "" {
			headline = a.tr(
				"点击下方按钮，零 LLM 只读检查最近一次 AI 写代码会话是否漏跑测试。",
				"Click below to run a zero-LLM read-only check on your latest AI coding session.",
			)
		}
		ui.Text(c, headline).FontSize(13)
		if res.Detail != "" {
			ui.Text(c, res.Detail).FontSize(12).TextColor(t.TextMuted)
		}
		if res.NextHint != "" {
			ui.Text(c, res.NextHint).FontSize(11).TextColor(semanticAdded(c))
		}
		ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(4, 0).Children(func() {
			if ui.PrimaryButton(c.Key("qs-run-check"), a.tr("重新体检", "Run Check")).Clicked() {
				qs.runCheckNow()
			}
			ui.Text(c, a.tr(
				"纯本地只读扫描 · 零 Token 消耗 · 不上传任何记录",
				"Local read-only scan · Zero tokens · Zero cloud upload",
			)).FontSize(11).TextColor(t.TextMuted)
		})
	})
}

func (a *app) quickstartGuardCard(c *ui.Context, qs *quickstartState) {
	t := c.Theme()
	gs := qs.guardState
	active := qs.currentHostActive()
	statusLabel := a.tr("未开启", "OFF")
	statusCol := colMuted
	if active {
		statusLabel = a.tr("已开启", "ON")
		statusCol = semanticCompliant(c)
	}
	projLabel := gs.ProjectName
	if projLabel == "" {
		projLabel = a.tr("当前目录", "Current Folder")
	}

	ui.Column(c).Background(t.Surface).Radius(10).Padding(16, 18).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, a.tr(
				fmt.Sprintf("② 防改坏守卫开关 · %s", projLabel),
				fmt.Sprintf("2. Reversible Guardrail · %s", projLabel),
			)).FontSize(15).Bold().Grow(1)
			ui.Text(c, statusLabel).FontSize(12).Bold().TextColor(statusCol)
		})
		ui.Text(c, a.tr(
			"改源码前自动提醒先跑失败测试，收尾前提醒跑全套测试；同条规则最多拦 2 次自动熔断不卡死。",
			"Checks for a failing test before code edits and full-suite tests before stop; auto-pauses after 2 blocks so agents never loop.",
		)).FontSize(12).TextColor(t.TextMuted)

		if len(gs.Hosts) > 0 {
			hostLabels := make([]string, 0, len(gs.Hosts))
			for _, h := range gs.Hosts {
				lbl := h.Label
				if h.Active {
					lbl += a.tr(" · 已开", " · ON")
				}
				hostLabels = append(hostLabels, lbl)
			}
			idx := qs.selectedHost
			if idx < 0 || idx >= len(gs.Hosts) {
				idx = 0
			}
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, a.tr("目标工具", "Host")).FontSize(11).TextColor(t.TextMuted).SingleLine().Shrink(0)
				if ui.Segmented(c.Key("qs-guard-host"), &idx, hostLabels...).Label("Guard Host").Changed() {
					qs.selectedHost = idx
					qs.guardNotice = ""
					qs.guardNoticeErr = false
				}
			})
			cur := gs.Hosts[idx]
			ui.Text(c, a.tr(
				fmt.Sprintf("作用文件：%s（仅本项目旁路配置，绝不修改全局宿主设置）", cur.ConfigFile),
				fmt.Sprintf("Sidecar file: %s (project-local only; never modifies global host settings)", cur.ConfigFile),
			)).FontSize(11).TextColor(t.TextMuted)
		}

		ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(4, 0).Children(func() {
			if active {
				if ui.Button(c.Key("qs-guard-toggle"), a.tr("一键无痕关闭", "Turn Off & Restore")).Clicked() {
					qs.toggleGuard()
				}
			} else {
				if ui.PrimaryButton(c.Key("qs-guard-toggle"), a.tr("开启防改坏守卫", "Enable Guard")).Clicked() {
					qs.toggleGuard()
				}
			}
			ui.Text(c, a.tr(
				"开启前自动备份 · 关闭后逐字节原样恢复",
				"Auto-backed up before enable · Byte-exact restore on off",
			)).FontSize(11).TextColor(t.TextMuted)
		})
		if qs.guardNotice != "" {
			col := semanticCompliant(c)
			if qs.guardNoticeErr {
				col = semanticViolated(c)
			}
			ui.Text(c, qs.guardNotice).FontSize(11).TextColor(col)
		}
	})
}

func (a *app) quickstartSkillsCard(c *ui.Context, qs *quickstartState) {
	t := c.Theme()
	sk := qs.skillsState
	warnBadge := a.tr("体积健康", "Healthy")
	warnCol := semanticCompliant(c)
	if len(sk.Warnings) > 0 {
		warnBadge = a.tr(
			fmt.Sprintf("%d 个超长预警", len(sk.Warnings)),
			fmt.Sprintf("%d size alert(s)", len(sk.Warnings)),
		)
		warnCol = semanticViolated(c)
	}

	ui.Column(c).Background(t.Surface).Radius(10).Padding(16, 18).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, a.tr("③ 技能健康与一键回滚", "3. Skill Health & Rollback")).FontSize(15).Bold().Grow(1)
			ui.Text(c, warnBadge).FontSize(12).Bold().TextColor(warnCol)
		})

		if len(sk.Warnings) > 0 {
			ui.Text(c, a.tr(
				fmt.Sprintf("已缓存 %d 个上游技能，以下技能接近或超过宿主 20K 上下文截断线：", sk.CachedCount),
				fmt.Sprintf("%d cached skill(s); the following approach or exceed the 20K host compaction cliff:", sk.CachedCount),
			)).FontSize(12)
			limit := len(sk.Warnings)
			if limit > 3 {
				limit = 3
			}
			for i := 0; i < limit; i++ {
				w := sk.Warnings[i]
				ui.Text(c, a.tr(
					fmt.Sprintf("  • %s/%s（%d / %d 字节）", w.Upstream, w.Skill, w.Bytes, w.Limit),
					fmt.Sprintf("  • %s/%s (%d / %d bytes)", w.Upstream, w.Skill, w.Bytes, w.Limit),
				)).FontSize(11).TextColor(semanticViolated(c))
			}
		} else {
			ui.Text(c, a.tr(
				fmt.Sprintf("已缓存 %d 个上游技能，全部处于 20K 安全体积内，无上下文截断风险。", sk.CachedCount),
				fmt.Sprintf("%d cached skill(s), all safely under the 20K host compaction limit.", sk.CachedCount),
			)).FontSize(12).TextColor(t.TextMuted)
		}

		hairline(c)

		if len(sk.RecentApplies) == 0 {
			ui.Text(c, a.tr(
				"近期技能改动：暂无写入记录（所有分析均为只读，只有你确认后才会写入）。",
				"Recent skill edits: none yet (all analysis stays read-only until you explicitly approve).",
			)).FontSize(12).TextColor(t.TextMuted)
		} else {
			ui.Text(c, a.tr("近期已应用的技能改动：", "Recently applied skill changes:")).FontSize(12).Bold()
			limit := len(sk.RecentApplies)
			if limit > 3 {
				limit = 3
			}
			for i := 0; i < limit; i++ {
				e := sk.RecentApplies[i]
				ui.Textf(c, "  • %s  %s", e.Date, e.Skill).FontSize(11).TextColor(t.TextMuted)
			}
		}

		if sk.LatestStamp != "" {
			ui.Row(c).AlignItems(ui.Center).Gap(10).Padding(4, 0).Children(func() {
				if qs.confirmUndo {
					ui.Text(c, a.tr(
						fmt.Sprintf("确认撤销最近一次改动（%s）？", sk.LatestStamp),
						fmt.Sprintf("Confirm rollback of %s?", sk.LatestStamp),
					)).FontSize(12).TextColor(semanticViolated(c))
					if ui.PrimaryButton(c.Key("qs-undo-confirm"), a.tr("确认撤销", "Confirm Rollback")).Clicked() {
						qs.confirmRollback(func() {
							a.snap = LoadSnapshot(a.home)
						})
					}
					if ui.Button(c.Key("qs-undo-cancel"), a.tr("取消", "Cancel")).Clicked() {
						qs.cancelUndo()
					}
				} else {
					if ui.Button(c.Key("qs-undo-req"), a.tr("撤销最近一次改动", "Undo Latest Change")).Clicked() {
						qs.requestUndo()
					}
					ui.Text(c, a.tr(
						"按历史快照逐字节还原，手动编辑过的文件会自动跳过保护",
						"Restores backup byte-for-byte; hand-edited files are automatically skipped",
					)).FontSize(11).TextColor(t.TextMuted)
				}
			})
		}

		if strings.TrimSpace(qs.undoNotice) != "" {
			col := semanticCompliant(c)
			if qs.undoNoticeErr {
				col = semanticViolated(c)
			}
			ui.Text(c, qs.undoNotice).FontSize(11).TextColor(col)
		}
	})
}
