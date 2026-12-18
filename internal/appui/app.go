package appui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var (
	iconQuickstart = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>`))
	iconOverview   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="20" x2="12" y2="10"/><line x1="18" y1="20" x2="18" y2="4"/><line x1="6" y1="20" x2="6" y2="16"/></svg>`))
	iconTrials     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="8" y1="6" x2="21" y2="6"/><line x1="8" y1="12" x2="21" y2="12"/><line x1="8" y1="18" x2="21" y2="18"/><line x1="3" y1="6" x2="3.01" y2="6"/><line x1="3" y1="12" x2="3.01" y2="12"/><line x1="3" y1="18" x2="3.01" y2="18"/></svg>`))
	iconVerdicts   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="m9 12 2 2 4-4"/></svg>`))
	iconSignals    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12h4l3-8 4 16 3-8h4"/></svg>`))
)

var iconAssay = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M3 26L15 5H17L29 26H22L16 16L10 26H3Z"/><path d="M14 26H18"/></svg>`))

func skinObsidian() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = ui.Hex("#101722")
	t.Surface = ui.Hex("#192332")
	t.SurfaceHover = ui.Hex("#233246")
	t.SurfacePressed = ui.Hex("#304258")
	t.Border = ui.Hex("#36475D")
	t.Text = ui.Hex("#F1F6FD")
	t.TextMuted = ui.Hex("#AFBFD1")
	t.Accent = ui.Hex("#72E1CC")
	t.AccentText = ui.Hex("#10232B")
	t.AccentHover = ui.Hex("#92EFDA")
	t.AccentPressed = ui.Hex("#51C9B5")
	t.InactiveAccent, t.Focus = t.Accent, t.Accent
	t.Selection = ui.Hex("#234354")
	t.Success, t.Danger, t.Warning = colCompliant, colViolated, ui.Hex("#F6C768")
	return t
}

func skinPaper(accent string) *ui.Theme {
	t := ui.LightTheme()
	t.Dark = false
	t.Background = ui.Hex("#F6F1E7")
	t.Surface = ui.Hex("#FFFDF8")
	t.SurfaceHover = ui.Hex("#EFE8DA")
	t.SurfacePressed = ui.Hex("#E4DAC8")
	t.Border = ui.Hex("#D8CFBD")
	t.Text = ui.Hex("#171713")
	t.TextMuted = ui.Hex("#5B574F")
	if accent == "orange" {
		t.Accent = ui.Hex("#AC490B")
		t.AccentHover = ui.Hex("#943B08")
		t.AccentPressed = ui.Hex("#763304")
	} else {
		t.Background = ui.Hex("#EFF3FA")
		t.Surface = ui.Hex("#FFFFFF")
		t.SurfaceHover = ui.Hex("#E6EEFA")
		t.SurfacePressed = ui.Hex("#D6E3F7")
		t.Border = ui.Hex("#CAD6E8")
		t.Text, t.TextMuted = ui.Hex("#142139"), ui.Hex("#485B76")
		t.Accent = ui.Hex("#2458D8")
		t.AccentHover = ui.Hex("#1F4CC0")
		t.AccentPressed = ui.Hex("#1A42A8")
	}
	t.AccentText = ui.Hex("#FFFFFF")
	t.InactiveAccent, t.Focus = t.Accent, t.Accent
	t.Danger = ui.Hex("#B42318")
	t.Warning = ui.Hex("#855800")
	t.Success = ui.Hex("#067647")
	t.Selection = ui.Hex("#D9E4FF")
	if accent == "orange" {
		t.Selection = ui.Hex("#FFE1CC")
	}
	return t
}

func skinForIndex(index int) *ui.Theme {
	if index < 0 || index >= len(skinOrder) {
		return skinObsidian()
	}
	switch skinOrder[index] {
	case skinPaperBlueName:
		return skinPaper("blue")
	case skinPaperOrangeName:
		return skinPaper("orange")
	default:
		return skinObsidian()
	}
}

// verdict colors, shared by the log and the per-rule evidence chips.
var (
	colCompliant = ui.Hex("#7CDF9B")
	colViolated  = ui.Hex("#FF8888")
	colAdded     = ui.Hex("#90BBFF")
)

func semanticCompliant(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return colCompliant
	}
	return ui.Hex("#096739")
}

func semanticViolated(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return colViolated
	}
	return ui.Hex("#AE2025")
}

func semanticAdded(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return colAdded
	}
	return ui.Hex("#174DAE")
}

func actionColorFor(c *ui.Context, action string) ui.Color {
	switch action {
	case "added", "adopted":
		return semanticAdded(c)
	case "proposed":
		return c.Theme().Warning
	case "rolled_back":
		return semanticViolated(c)
	case "distilled", "promoted":
		return semanticCompliant(c)
	default:
		return c.Theme().TextMuted
	}
}

func verdictLabel(v string) string {
	return verdictLabelFor(v, true)
}

func verdictLabelFor(v string, zh bool) string {
	if !zh {
		switch v {
		case "compliant":
			return "Compliant"
		case "violated":
			return "Violated"
		case "unobserved":
			return "Unobserved"
		default:
			return v
		}
	}
	switch v {
	case "compliant":
		return "合规"
	case "violated":
		return "违规"
	case "unobserved":
		return "未观测"
	default:
		return v
	}
}

func shortDateTime(ts string) string {
	if len(ts) >= 16 && ts[4] == '-' && ts[10] == 'T' {
		return ts[5:10] + " " + ts[11:16]
	}
	return strings.TrimSuffix(strings.TrimPrefix(ts, "20"), "Z")
}

// app is the state the window shows. The snapshot loads once; the view reads
// it on the main thread every frame.
type app struct {
	snap              *Snapshot
	qs                *quickstartState
	page              string
	sections          map[string]bool
	chosen            int
	list              ui.ListState
	vlist             ui.ListState
	filter            string
	trialStatusFilter int
	skinIndex         int
	zh                bool
	savedLang         string
	prefsNotice       string
	version           string
	verdictFilter     int
	projectFilter     string
	home              string
}

func (a *app) tr(zh, en string) string {
	if a.zh {
		return zh
	}
	return en
}

// Run loads the snapshot and opens the window. It blocks until the window
// closes, like any GUI app's main loop. The home comes from the CLI so the
// global --home contract means the same thing on every command.
func Run(home string) error {
	return RunWithOptions(home, "auto", nil, "")
}

// RunWithBackend opens the native desktop window wired to the three-card
// quickstart backend with automatic OS language detection.
func RunWithBackend(home string, backend *QuickstartBackend) error {
	return RunWithOptions(home, "auto", backend, "")
}

// RunWithOptions opens the native desktop window wired to the three-card
// quickstart backend and explicit/auto bilingual (zh/en) localization.
func RunWithOptions(home, lang string, backend *QuickstartBackend, version string) error {
	prefs := loadUIPrefs(home)
	skinIndex := skinIndexFor(prefs.Skin)
	if skinIndex < 0 {
		skinIndex = 0
	}
	zh := ResolveChinese(lang, prefs.Lang)
	startPage := "overview"
	sections := map[string]bool{"quickstart": true, "main": true}
	var qs *quickstartState
	if backend != nil {
		startPage = "quickstart"
		qs = newQuickstartState(backend, zh)
	}
	a := &app{
		snap:      LoadSnapshot(home),
		qs:        qs,
		page:      startPage,
		sections:  sections,
		skinIndex: skinIndex,
		zh:        zh,
		home:      home,
		savedLang: prefs.Lang,
		version:   version,
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Assay",
			Width:   1080,
			Height:  740,
			Content: ui.View(a.view),
		})
	})
	return mygo.App.Run()
}

func (a *app) view(c *ui.Context) {
	ui.Themed(c, skinForIndex(a.skinIndex)).Fill().Children(func() {
		a.body(c)
	})
}

// Keep the radio group’s keyboard navigation and accessible names even when
// the compact language switch uses locale codes instead of full names.
func (a *app) segments(c *ui.Context, selected *int, labels ...string) ui.Element {
	t := c.Theme()
	parts := ui.SegmentedBase(c, selected, len(labels))
	parts.Track.Background(t.Background).Padding(3).Gap(2).Radius(9).Children(func() {
		for i, label := range labels {
			segment := parts.Segment(i).Label(label).Height(27).Radius(6)
			if i == *selected {
				segment.Background(t.Accent).TextColor(t.AccentText)
			} else if segment.Hovered() {
				segment.Background(t.SurfaceHover)
			}
			if label == "中文" && !a.zh {
				label = "ZH"
			}
			segment.Children(func() { ui.Text(c, label).FontSize(12).SingleLine() })
		}
	})
	return parts.Track.FillEqually()
}

func (a *app) body(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Fill().AlignItems(ui.Stretch).Background(t.Background).Children(func() {
		// Sidebar: pages of the evidence machine.
		ui.Column(c).Width(196).Shrink(0).Background(t.Surface).Children(func() {
			ui.Row(c).Padding(20, 16).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Padding(5).Radius(11).Background(t.Accent).Children(func() { ui.Icon(c, iconAssay).Size(26, 26).TextColor(t.AccentText) })
				ui.Text(c, "Assay").FontSize(23).Bold()
			})
			page := a.page
			if ui.Sidebar(c, &page, func() {
				if a.qs != nil {
					qsOpen := a.sections["quickstart"]
					ui.SidebarSection(c, a.tr("常用", "Start"), &qsOpen, func() {
						ui.SidebarItem(c, "quickstart", iconQuickstart, a.tr("快速开始", "Quickstart"))
					})
					a.sections["quickstart"] = qsOpen
				}
				open := a.sections["main"]
				sectionTitle := a.tr("证据", "Evidence")
				if a.qs != nil {
					sectionTitle = a.tr("高级证据", "Evidence")
				}
				ui.SidebarSection(c, sectionTitle, &open, func() {
					ui.SidebarItem(c, "overview", iconOverview, a.tr("总览", "Overview"))
					ui.SidebarItem(c, "signals", iconSignals, a.tr("信号", "Signals"))
					ui.SidebarItem(c, "trials", iconTrials, a.tr("试用规则", "Trial Rules"))
					ui.SidebarItem(c, "verdicts", iconVerdicts, a.tr("裁决记录", "Verdicts"))
				})
				a.sections["main"] = open
			}).Grow(1).Gap(5).Label("Pages").Changed() {
				a.page = page
				if a.qs != nil {
					a.qs.cancelUndo()
				}
			}
			savePrefs := func() {
				if err := saveUIPrefs(a.home, uiPreferences{Skin: skinOrder[a.skinIndex], Lang: a.savedLang}); err != nil {
					a.prefsNotice = a.tr("偏好写入失败: ", "Failed to save prefs: ") + err.Error()
				} else {
					a.prefsNotice = ""
				}
			}
			ui.Column(c).Padding(14).Gap(9).Children(func() {
				ui.Box(c).Height(1).Background(t.Border)
				ui.Text(c, a.tr("语言与外观", "Language & theme")).FontSize(12).TextColor(t.TextMuted)
				langIdx := 1
				if a.zh {
					langIdx = 0
				}
				if a.segments(c.Key("lang"), &langIdx, "中文", "EN").Label("Language").Changed() {
					a.zh = langIdx == 0
					a.savedLang = a.tr("zh", "en")
					if a.qs != nil {
						a.qs.setLang(a.zh)
					}
					savePrefs()
				}
				skin := a.skinIndex
				if a.segments(c.Key("skin"), &skin, a.tr("深色", "Dark"), a.tr("浅蓝", "Blue"), a.tr("暖纸", "Warm")).Label("Skin").Changed() {
					a.skinIndex = skin
					savePrefs()
				}
				if a.prefsNotice != "" {
					ui.Text(c, a.prefsNotice).FontSize(11).TextColor(t.Danger).Wrap()
				}
				footer := a.tr("本地证据 · 只读", "Local evidence · Read only")
				if a.page == "quickstart" {
					footer = a.tr("本地运行", "Runs locally")
					if a.version != "" {
						footer += "  ·  v" + strings.TrimPrefix(a.version, "v")
					}
				}
				ui.Text(c, footer).FontSize(11).TextColor(t.TextMuted)
			})
		})
		// Content.
		ui.Column(c).Grow(1).MinWidth(0).Fill().Padding(0, 20).Children(func() {
			switch a.page {
			case "quickstart":
				a.quickstartView(c)
			case "signals":
				a.signalsView(c)
			case "trials":
				a.trialsView(c)
			case "verdicts":
				a.verdictsView(c)
			default:
				a.overviewView(c)
			}
		})
	})
}

func (a *app) overviewView(c *ui.Context) {
	t := c.Theme()
	active, violated := 0, 0
	for _, r := range a.snap.Rules {
		if r.Action == "added" || r.Action == "adopted" {
			active++
			if r.Violated > 0 {
				violated++
			}
		}
	}
	compliant, viol, unobs := 0, 0, 0
	for _, v := range a.snap.Verdicts {
		switch v.Verdict {
		case "compliant":
			compliant++
		case "violated":
			viol++
		default:
			unobs++
		}
	}

	ui.Scroll(c).Fill().Padding(0, 4).Children(func() {
		a.heading(c, a.tr("总览", "Overview"), a.tr("先核对违规记录，再判断规则是否值得保留。合规不代表有效。", "Review violations in context. Compliance alone does not establish benefit."))
		ui.Row(c).Gap(10).Children(func() {
			a.statCard(c, a.tr("试用中", "Active rules"), fmt.Sprint(active), t.Accent)
			a.statCard(c, a.tr("其中有违规记录", "Active with violations"), fmt.Sprint(violated), semanticViolated(c))
			a.statCard(c, a.tr("全部裁决", "All verdicts"), fmt.Sprint(len(a.snap.Verdicts)), t.Text)
		})
		ui.Column(c).Padding(16, 0).Children(func() {
			ui.Column(c).Background(t.Surface).Radius(14).Padding(20).Gap(8).Children(func() {
				ui.Text(c, a.tr("裁决构成", "Verdict breakdown")).FontSize(17).Bold()
				if len(a.snap.Verdicts) == 0 {
					ui.Text(c, a.tr("暂无可读裁决，无法判断规则执行情况。", "No readable verdicts. Compliance is unknown.")).TextColor(t.Warning).Wrap()
				} else {
					a.verdictBar(c, compliant, viol, unobs)
				}
				ui.Text(c, a.tr("未观测不计作合规或违规。裁决按记录计数，不是独立任务数。", "Unobserved means neither compliant nor violated. Counts are records, not distinct tasks.")).FontSize(13).TextColor(t.TextMuted).Wrap()
			})
		})
		title, hint := a.tr("核对范围", "Review scope"), a.tr("到试用规则查看原文和时间线，再对照真实任务中的返工与成本。", "Check the rule and timeline in Trial Rules, then compare rework and cost on real tasks.")
		if violated > 0 {
			title = a.tr("优先核对违规", "Review violations first")
			hint = a.tr("在裁决记录中筛选「违规」，核对项目、时间和规则适用范围。", "Filter Verdicts by Violated and check the project, date and scope of each rule.")
		} else if active == 0 {
			title = a.tr("暂无可读的在试规则", "No active rules in this snapshot")
			hint = a.tr("试用规则列出已记录的决策。没有试用记录，不能推断做法是否有效。", "Trial Rules shows recorded decisions. Without a trial, the benefit remains unknown.")
		}
		ui.Text(c, title).FontSize(16).Bold()
		ui.Text(c, hint).Padding(8, 0).TextColor(t.TextMuted).Wrap()
		if viol > 0 && ui.Button(c.Key("review-violations"), a.tr("查看全部违规记录", "View all violations")).Clicked() {
			a.page, a.sections["main"] = "verdicts", true
			a.projectFilter, a.verdictFilter = "", 2
			a.vlist.ScrollTo(0, ui.Start)
		}
	})
}

func (a *app) heading(c *ui.Context, title, hint string) {
	t := c.Theme()
	ui.Column(c).Padding(19, 0).Gap(6).Children(func() {
		ui.Text(c, title).FontSize(25).Bold()
		ui.Text(c, hint).FontSize(13).TextColor(t.TextMuted).Wrap()
		if len(a.snap.Warnings) > 0 {
			ui.Text(c, a.tr("部分记录无法读取，统计不完整。", "Some records could not be read. Counts are incomplete.")).TextColor(t.Warning).Wrap()
			if a.page == "overview" {
				for _, w := range a.snap.Warnings {
					ui.Text(c, w).TextColor(t.Warning).FontSize(12).Wrap()
				}
			}
		}
	})
}

func hairline(c *ui.Context) {
	ui.Row(c).Padding(10, 0).Children(func() {
		ui.Box(c).Grow(1).Height(1).Background(c.Theme().Border)
	})
}

func (a *app) statCard(c *ui.Context, label, value string, col ui.Color) {
	t := c.Theme()
	ui.Column(c).Grow(1).Basis(0).MinWidth(0).Background(t.Surface).Radius(12).Padding(14, 12).Gap(6).Children(func() {
		size := float32(26)
		if len(value) > 7 {
			size = 18
		}
		if value == "0" || value == "—" {
			col = t.TextMuted
		}
		ui.Text(c, value).FontSize(size).Bold().TextColor(col)
		ui.Text(c, label).FontSize(12).TextColor(t.TextMuted)
	})
}

func unobservedTrack(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return ui.Hex("#64768F")
	}
	return ui.Hex("#A3ABBA")
}

func (a *app) verdictBar(c *ui.Context, compliant, viol, unobs int) {
	total := compliant + viol + unobs
	if total > 0 {
		ui.Row(c).Padding(8, 0).Gap(2).Children(func() {
			seg := func(n int, col ui.Color) {
				if n > 0 {
					ui.Box(c).Grow(float32(n) / float32(total)).Height(10).Background(col)
				}
			}
			seg(compliant, semanticCompliant(c))
			seg(viol, semanticViolated(c))
			seg(unobs, unobservedTrack(c))
		})
	}
	legend := func(mark string, col ui.Color, label string, n int) {
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			ui.Text(c, mark).FontSize(9).TextColor(col)
			ui.Textf(c, "%s %d", label, n).FontSize(11).TextColor(c.Theme().TextMuted)
		})
	}
	ui.Row(c).Gap(10).Padding(6, 0).Children(func() {
		legend("●", semanticCompliant(c), a.tr("合规", "Compliant"), compliant)
		legend("●", semanticViolated(c), a.tr("违规", "Violated"), viol)
		legend("○", c.Theme().TextMuted, a.tr("未观测", "Unobserved"), unobs)
	})
}

// signalsView is the operating picture: whether patrol spend is buying
// interruptions that matter, where probation rules are stuck, whether verdict
// evidence is thickening, and which skills are hurting now. It aggregates only
// ledgers and reports that already exist; the window remains a reader.
func (a *app) signalsView(c *ui.Context) {
	t := c.Theme()
	p := a.snap.Patrol
	ui.Scroll(c).Fill().Padding(0, 4).Children(func() {
		a.heading(c, a.tr("信号", "Signals"), a.tr("最近 30 份巡逻报告 · 碰撞与复发是复核线索，不代表改进。", "Last 30 patrol reports · Collisions and recurrences are leads, not proof of improvement."))
		if p.Runs == 0 {
			ui.Column(c).Padding(18).Background(t.Surface).Radius(12).Gap(6).Children(func() {
				ui.Text(c, a.tr("暂无可读巡逻报告", "No readable patrol reports")).Bold()
				ui.Text(c, a.tr("无法估算成本或复发次数。下方仍显示可读的规则与裁决。", "Cost and recurrence counts are unknown. Available rules and verdicts are shown below.")).TextColor(t.TextMuted).Wrap()
			})
		} else {
			ui.Row(c).Gap(10).Children(func() {
				a.statCard(c, a.tr("近 30 次报告", "Last 30 reports"), fmt.Sprint(p.Runs), t.Text)
				a.statCard(c, a.tr("待复核报告", "Flagged reports"), fmt.Sprint(p.HighValueRuns), semanticAdded(c))
				a.statCard(c, a.tr("验证碰撞", "Collisions"), fmt.Sprint(p.Collisions), t.Warning)
				a.statCard(c, a.tr("复发", "Recurrences"), fmt.Sprint(p.Recurrences), semanticViolated(c))
			})
			ui.Row(c).Gap(10).Padding(8, 0).Children(func() {
				a.statCard(c, a.tr("网关成本", "Gateway cost"), patrolCostLabelFor(p, a.zh), t.Text)
				a.statCard(c, a.tr("输入 tokens", "Input tokens"), compactNumber(p.InTokens), t.Text)
				a.statCard(c, a.tr("输出 tokens", "Output tokens"), compactNumber(p.OutTokens), t.Text)
				a.statCard(c, a.tr("最近报告", "Latest report"), shortStamp(p.LatestAt), t.Text)
			})
			costNote := a.tr("待复核报告含验证碰撞或复发。成本仅统计已定价调用。", "Flagged reports contain verified collisions or recurrences. Cost includes priced calls only.")
			ui.Text(c, costNote).FontSize(12).TextColor(t.TextMuted).Wrap()
			if p.CostUnknownRuns > 0 {
				ui.Textf(c, a.tr("%d / %d 份报告成本未知，已知金额仅为下限。", "Cost unknown for %d of %d reports. Any priced total is a lower bound."), p.CostUnknownRuns, p.Runs).TextColor(t.Warning).FontSize(12).Wrap()
			}
		}
		hairline(c)
		ui.Text(c, a.tr("规则状态", "Rule status")).FontSize(16).Bold().Padding(4, 0)
		ui.Row(c).Gap(8).Padding(6, 0).Children(func() {
			a.funnelStage(c, a.tr("待审", "Proposed"), a.snap.Funnel.Proposed, t.Warning)
			a.funnelStage(c, a.tr("试用中", "Active"), a.snap.Funnel.Active, semanticAdded(c))
			a.funnelStage(c, a.tr("已晋升", "Promoted"), a.snap.Funnel.Promoted, semanticCompliant(c))
			a.funnelStage(c, a.tr("已回滚", "Rolled back"), a.snap.Funnel.RolledBack, semanticViolated(c))
			a.funnelStage(c, a.tr("已拒绝", "Rejected"), a.snap.Funnel.Rejected, t.TextMuted)
			a.funnelStage(c, a.tr("已蒸馏", "Distilled"), a.snap.Funnel.Distilled, semanticCompliant(c))
		})

		hairline(c)
		ui.Text(c, a.tr("裁决趋势 · 最近 7 个有记录的日期", "Verdict trend · Last 7 recorded days")).FontSize(16).Bold().Padding(4, 0)
		if len(a.snap.Trend) == 0 {
			ui.Text(c, a.tr(
				"还没有裁决趋势——巡逻轮换审计后，这里会显示最近七个有证据的日期",
				"No verdict trend yet — recent active audit dates will appear here after patrol audits run.",
			)).FontSize(12).TextColor(t.TextMuted).Wrap().Padding(8, 0)
		}
		for _, point := range a.snap.Trend {
			a.trendRow(c, point)
		}

		hairline(c)
		ui.Text(c, a.tr("技能热点", "Skill Hotspots")).FontSize(16).Bold().Padding(4, 0)
		if len(a.snap.Skills) == 0 {
			ui.Text(c, a.tr(
				"还没有技能信号——违规、合规或复发出现后，这里会按证据强度排序",
				"No skill signals yet — skills will be ranked by evidence strength once audits record verdicts.",
			)).FontSize(12).TextColor(t.TextMuted).Wrap().Padding(8, 0)
		}
		for _, sig := range a.snap.Skills {
			a.skillSignalRow(c, sig)
		}
	})
}

func (a *app) funnelStage(c *ui.Context, label string, n int, col ui.Color) {
	t := c.Theme()
	ui.Column(c).Grow(1).Background(t.Surface).Radius(8).Padding(10, 12).Gap(2).Children(func() {
		if n == 0 {
			col = t.TextMuted
		}
		ui.Text(c, fmt.Sprint(n)).FontSize(22).Bold().TextColor(col)
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
	})
}

func (a *app) trendRow(c *ui.Context, point VerdictTrendPoint) {
	t := c.Theme()
	total := point.Compliant + point.Violated + point.Unobserved
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(3, 0).Children(func() {
		ui.Column(c).Width(48).Children(func() {
			ui.Text(c, shortDay(point.Day)).FontSize(11).TextColor(t.TextMuted)
		})
		ui.Row(c).Grow(1).Height(8).Gap(1).Children(func() {
			seg := func(n int, col ui.Color) {
				if n > 0 && total > 0 {
					ui.Box(c).Grow(float32(n) / float32(total)).Height(8).Background(col)
				}
			}
			seg(point.Compliant, semanticCompliant(c))
			seg(point.Violated, semanticViolated(c))
			seg(point.Unobserved, unobservedTrack(c))
		})
		ui.Column(c).Width(115).Children(func() {
			ui.Textf(c, "✓%d ✗%d ○%d", point.Compliant, point.Violated, point.Unobserved).FontSize(12).TextColor(t.TextMuted)
		})
	})
}

func (a *app) skillSignalRow(c *ui.Context, sig SkillSignal) {
	t := c.Theme()
	evidence := sig.evidence()
	ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(5, 0).Children(func() {
		ui.Column(c).Width(190).Children(func() {
			ui.Text(c, sig.Label).FontSize(12).SingleLine().Ellipsis("…")
		})
		ui.Row(c).Grow(1).Height(8).Gap(1).Children(func() {
			seg := func(n int, col ui.Color) {
				if n > 0 && evidence > 0 {
					ui.Box(c).Grow(float32(n) / float32(evidence)).Height(8).Background(col)
				}
			}
			seg(sig.Compliant, semanticCompliant(c))
			seg(sig.Violated, semanticViolated(c))
			seg(sig.Unobserved, unobservedTrack(c))
		})
		ui.Column(c).Width(185).Children(func() {
			label := fmt.Sprintf("✓%d ✗%d ○%d", sig.Compliant, sig.Violated, sig.Unobserved)
			if sig.Recurrences > 0 {
				label += fmt.Sprintf(a.tr("  复发 %d", "  Recurred %d"), sig.Recurrences)
			}
			ui.Text(c, label).FontSize(12).TextColor(t.TextMuted)
		})
	})
}

func patrolCostLabel(p PatrolSummary) string {
	return patrolCostLabelFor(p, true)
}

func patrolCostLabelFor(p PatrolSummary, zh bool) string {
	if p.Runs == 0 {
		return "—"
	}
	if p.CostUnknownRuns == 0 {
		return fmt.Sprintf("$%.4f", p.CostUSD)
	}
	if p.CostKnownRuns == 0 {
		if zh {
			return "未知"
		}
		return "Unknown"
	}
	return fmt.Sprintf("≥$%.4f", p.CostUSD)
}

// compactNumber shortens a count for a stat card. The thresholds round-trip: a
// value that would read "1000.0k" is promoted to millions instead, because a
// number nobody would write by hand reads as a bug in the panel.
func compactNumber(n int) string {
	if n >= 999950 {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	}
	return fmt.Sprint(n)
}

func shortStamp(ts string) string {
	if len(ts) >= 10 {
		return ts[:10]
	}
	if ts == "" {
		return "—"
	}
	return ts
}

func shortDay(day string) string {
	if len(day) >= 10 {
		return day[5:10]
	}
	return day
}

func matchesTrialStatusFilter(action string, filter int) bool {
	switch filter {
	case 1:
		return action == "added" || action == "adopted"
	case 2:
		return action == "promoted" || action == "distilled"
	case 3:
		return action == "rolled_back"
	case 4:
		return action == "proposed" || action == "rejected"
	default:
		return true
	}
}

func (a *app) search(c *ui.Context, key string, query *string, hint, label string) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.TextInput(c.Key(key), query).Placeholder(hint).Grow(1).MinWidth(0).Label(label)
		if *query != "" && ui.Button(c.Key(key+"-clear"), a.tr("清空", "Clear")).Clicked() {
			*query = ""
		}
	})
}

func (a *app) emptyResults(c *ui.Context, message string) {
	ui.Column(c).Background(c.Theme().Surface).Padding(22).Radius(12).Children(func() { ui.Text(c, message).FontSize(14).Wrap() })
}

func (a *app) trialsView(c *ui.Context) {
	t := c.Theme()
	rules := a.snap.Rules

	a.heading(c, a.tr("试用规则", "Trial Rules"), a.tr("选择规则核对原文、状态和裁决。晋升含蒸馏，待审含拒绝。", "Select a rule to check its text and history. Promoted includes distilled; Pending includes rejected."))
	oldFilter, oldStatus := a.filter, a.trialStatusFilter
	ui.Column(c).Gap(10).Children(func() {
		st := a.trialStatusFilter
		if a.segments(c.Key("trial-status-filter"), &st,
			a.tr("全部", "All"),
			a.tr("试用中", "Active"),
			a.tr("已晋升", "Promoted"),
			a.tr("已回滚", "Rolled Back"),
			a.tr("待审/拒", "Pending"),
		).Label("Trial status").Changed() {
			a.trialStatusFilter = st
			a.chosen = 0
		}
		a.search(c, "trial-filter", &a.filter, a.tr("搜索规则、项目或技能…", "Search rules, projects or skills…"), "Filter rules")
	})
	hairline(c)

	// Compute filtered slice AFTER reading filter controls so same-frame clicks
	// immediately match the new filter and never drift out of sync.
	var shown []int
	f := strings.ToLower(strings.TrimSpace(a.filter))
	for i, r := range rules {
		if !matchesTrialStatusFilter(r.Action, a.trialStatusFilter) {
			continue
		}
		if f != "" {
			if !strings.Contains(strings.ToLower(r.Text), f) &&
				!strings.Contains(strings.ToLower(shortSkill(r.Skill)), f) &&
				!strings.Contains(strings.ToLower(r.Skill), f) {
				continue
			}
		}
		shown = append(shown, i)
	}

	if len(shown) == 0 {
		a.list.Selected = nil
		a.emptyResults(c, emptyTrialsTextFor(len(rules) == 0, a.zh))
		return
	}
	if a.chosen < 0 || a.chosen >= len(shown) {
		a.chosen = 0
	}
	ui.Row(c).Grow(1).Fill().AlignItems(ui.Stretch).Gap(6).Children(func() {
		ui.Column(c).WidthPercent(43).Shrink(0).AlignItems(ui.Stretch).Children(func() {
			a.list.Selected = &a.chosen
			a.list.SelectionColor = t.Selection
			if oldFilter != a.filter || oldStatus != a.trialStatusFilter {
				a.list.Choose(0)
				a.list.ScrollTo(0, ui.Start)
			}
			a.list.Key = func(i int) any {
				if i < 0 || i >= len(shown) {
					return ""
				}
				return rules[shown[i]].Hash
			}
			a.list.Label = func(i int) string {
				if i < 0 || i >= len(shown) {
					return ""
				}
				return rules[shown[i]].Summary
			}
			ui.List(c, &a.list, len(shown), func(i int) {
				if i < 0 || i >= len(shown) {
					return
				}
				a.trialRow(c, rules[shown[i]])
			}).Grow(1)
			ui.Row(c).Padding(8, 0).Children(func() {
				ui.Text(c, a.tr(
					fmt.Sprintf("%d / %d 条", len(shown), len(rules)),
					fmt.Sprintf("%d / %d rules", len(shown), len(rules)),
				)).FontSize(11).TextColor(t.TextMuted)
			})
		})
		// mygo's ui.List sets *Selected = -1 when the previously selected Key
		// disappears after switching status filters. Clamp again before indexing!
		if len(shown) > 0 && (a.chosen < 0 || a.chosen >= len(shown)) {
			a.chosen = 0
		}
		if len(shown) > 0 && a.chosen >= 0 && a.chosen < len(shown) {
			a.detailView(c, rules[shown[a.chosen]])
		} else {
			ui.Column(c).Grow(1).Padding(16, 20).Children(func() {
				ui.Text(c, a.tr("选择左侧规则查看全文与裁决时间线", "Select a rule on the left to inspect its full text and verdict timeline.")).FontSize(12).TextColor(t.TextMuted)
			})
		}
	})
}

// detailView is the evidence drill-down for one rule: full text, lifecycle
// and the verdict timeline the audits have recorded against it.
func (a *app) detailView(c *ui.Context, r RuleState) {
	t := c.Theme()
	ui.Scroll(c.Key(r.Hash)).Grow(1).Basis(0).MinWidth(0).Background(t.Surface).Radius(12).Padding(14, 16).Children(func() {
		ui.Text(c, a.tr("规则全文", "Full Rule")).FontSize(11).TextColor(t.TextMuted).Padding(4, 0)
		ui.Text(c, r.Text).FontSize(14).Wrap()
		ui.Row(c).Gap(12).Padding(12, 0).AlignItems(ui.Center).Children(func() {
			ui.Text(c, actionLabelFor(r.Action, a.zh)).FontSize(12).Bold().TextColor(actionColorFor(c, r.Action)).SingleLine().Shrink(0)
			if sk := shortSkill(r.Skill); sk != "" {
				ui.Text(c, sk).FontSize(12).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
			}
		})
		if r.Compliant+r.Violated+r.Unobserved > 0 {
			a.verdictBar(c, r.Compliant, r.Violated, r.Unobserved)
		}
		hairline(c)
		ui.Text(c, a.tr("裁决时间线", "Verdict Timeline")).FontSize(11).TextColor(t.TextMuted).Padding(4, 0)
		hist := a.snap.History[r.Hash]
		if len(hist) == 0 {
			ui.Text(c, a.tr(
				"暂无可读裁决，无法判断执行情况。",
				"No readable verdicts for this rule. Compliance is unknown.",
			)).FontSize(13).TextColor(t.TextMuted).Wrap().Padding(4, 0)
		}
		for _, v := range hist {
			col := t.TextMuted
			mark := "○"
			switch v.Verdict {
			case "compliant":
				col, mark = semanticCompliant(c), "●"
			case "violated":
				col, mark = semanticViolated(c), "●"
			}
			ui.Row(c).Gap(8).Padding(3, 0).AlignItems(ui.Center).Children(func() {
				ui.Text(c, mark).FontSize(11).TextColor(col)
				ui.Text(c, shortDateTime(v.TS)).FontSize(11).TextColor(t.TextMuted).SingleLine()
				ui.Text(c, verdictLabelFor(v.Verdict, a.zh)).FontSize(12).Bold().TextColor(col).SingleLine()
			})
		}
	})
}

func (a *app) trialRow(c *ui.Context, r RuleState) {
	t := c.Theme()
	sk := shortSkill(r.Skill)
	ui.Row(c).Padding(13, 9).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, r.Summary).FontSize(13).SingleLine().Ellipsis("…")
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, actionLabelFor(r.Action, a.zh)).FontSize(11).TextColor(actionColorFor(c, r.Action)).SingleLine().Shrink(0)
				if sk != "" {
					ui.Text(c, sk).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
				}
			})
		})
		if r.Compliant > 0 {
			ui.Badge(c, fmt.Sprintf("✓ %d", r.Compliant)).TextColor(semanticCompliant(c)).Shrink(0)
		}
		if r.Violated > 0 {
			ui.Badge(c, fmt.Sprintf("✗ %d", r.Violated)).TextColor(semanticViolated(c)).Shrink(0)
		}
	})
}

func (a *app) verdictsView(c *ui.Context) {
	t := c.Theme()
	vs := a.snap.Verdicts

	a.heading(c, a.tr("裁决记录", "Verdict Log"), a.tr("按规则和项目核对记录。未观测不等于违规，也不能证明合规。", "Check each rule in context. Unobserved is neither a violation nor evidence of compliance."))
	oldFilter, oldKind := a.projectFilter, a.verdictFilter
	ui.Column(c).Gap(10).Children(func() {
		filter := a.verdictFilter
		if a.segments(c.Key("verdict-filter"), &filter,
			a.tr("全部", "All"),
			a.tr("合规", "Compliant"),
			a.tr("违规", "Violated"),
			a.tr("未观测", "Unobserved"),
		).Label("Verdict kind").Changed() {
			a.verdictFilter = filter
		}
		a.search(c, "verdict-project", &a.projectFilter, a.tr("搜索项目、技能或规则…", "Search projects, skills or rules…"), "Filter verdict projects")
	})
	hairline(c)
	needle := strings.ToLower(strings.TrimSpace(a.projectFilter))
	var shown []int
	for i, v := range vs {
		if a.verdictFilter != 0 {
			want := map[int]string{1: "compliant", 2: "violated", 3: "unobserved"}[a.verdictFilter]
			if v.Verdict != want {
				continue
			}
		}
		if needle != "" && !strings.Contains(strings.ToLower(v.Skill+" "+verdictProject(v.Skill)+" "+v.RuleText), needle) {
			continue
		}
		shown = append(shown, i)
	}

	if len(shown) == 0 {
		a.emptyResults(c, emptyVerdictsTextFor(len(vs) == 0, a.zh))
		return
	}
	if oldFilter != a.projectFilter || oldKind != a.verdictFilter {
		a.vlist.ScrollTo(0, ui.Start)
	}
	a.vlist.Key = func(i int) any {
		if i < 0 || i >= len(shown) {
			return ""
		}
		return vs[shown[i]].TS + vs[shown[i]].RuleHash
	}
	a.vlist.Label = func(i int) string {
		if i < 0 || i >= len(shown) {
			return ""
		}
		return vs[shown[i]].RuleText
	}
	ui.List(c, &a.vlist, len(shown), func(i int) {
		if i < 0 || i >= len(shown) {
			return
		}
		a.verdictRow(c, vs[shown[i]])
	}).Grow(1)
	ui.Row(c).Padding(8, 0).Children(func() {
		ui.Text(c, a.tr(
			fmt.Sprintf("%d / %d 条", len(shown), len(vs)),
			fmt.Sprintf("%d / %d rows", len(shown), len(vs)),
		)).FontSize(11).TextColor(t.TextMuted)
	})
}

// verdictProject is the display form of a project-attributed audit row. Skill
// rows have no project; project rows carry project:<absolute path> as their
// skill because that is how the audit ledger joins them.
func verdictProject(skill string) string {
	if !strings.HasPrefix(skill, "project:") {
		return "skills"
	}
	path := strings.TrimPrefix(skill, "project:")
	base := path
	if i := strings.LastIndex(path, "/"); i >= 0 && i+1 < len(path) {
		base = path[i+1:]
	}
	return base
}

func emptyTrialsText(noRules bool) string {
	return emptyTrialsTextFor(noRules, true)
}

func emptyTrialsTextFor(noRules, zh bool) string {
	if !zh {
		if noRules {
			return "No readable trial rules. Reviewed rules appear here after adoption."
		}
		return "No matching trial rules — relax the filter or search text."
	}
	if noRules {
		return "暂无可读的试用规则。经审查并采用的规则会显示在这里。"
	}
	return "没有匹配的试用规则——放宽过滤条件试试"
}

func emptyVerdictsText(noVerdicts bool) string {
	return emptyVerdictsTextFor(noVerdicts, true)
}

func emptyVerdictsTextFor(noVerdicts, zh bool) string {
	if !zh {
		if noVerdicts {
			return "No readable verdicts. Without audit records, compliance is unknown."
		}
		return "No verdicts match this filter — clear the search or switch verdict category."
	}
	if noVerdicts {
		return "暂无可读裁决。没有审计记录，无法判断执行情况。"
	}
	return "当前过滤条件下没有裁决——清空项目过滤或切换类别"
}

func (a *app) verdictRow(c *ui.Context, v VerdictRow) {
	t := c.Theme()
	col := t.TextMuted
	mark := "○"
	switch v.Verdict {
	case "compliant":
		col, mark = semanticCompliant(c), "●"
	case "violated":
		col, mark = semanticViolated(c), "●"
	}
	ui.Row(c).Padding(13, 10).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, mark).TextColor(col).FontSize(13)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, trimTo(v.RuleText, 140)).FontSize(14).SingleLine().Ellipsis("…")
			ui.Row(c).Gap(8).Children(func() {
				ui.Text(c, shortSkill(v.Skill)).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
				ui.Text(c, shortDateTime(v.TS)).FontSize(11).TextColor(t.TextMuted).SingleLine()
			})
		})
		ui.Text(c, verdictLabelFor(v.Verdict, a.zh)).FontSize(11).TextColor(col).SingleLine().Shrink(0)
	})
}

func actionLabel(a string) string {
	return actionLabelFor(a, true)
}

func actionLabelFor(a string, zh bool) string {
	if !zh {
		switch a {
		case "added":
			return "Active"
		case "adopted":
			return "Adopted"
		case "promoted":
			return "Promoted"
		case "rolled_back":
			return "Rolled Back"
		case "distilled":
			return "Distilled"
		case "rejected":
			return "Rejected"
		case "proposed":
			return "Pending"
		}
		return a
	}
	switch a {
	case "added":
		return "试用中"
	case "adopted":
		return "已采用"
	case "promoted":
		return "已晋升"
	case "rolled_back":
		return "已回滚"
	case "distilled":
		return "已蒸馏"
	case "rejected":
		return "已拒绝"
	case "proposed":
		return "待审"
	}
	return a
}

// trimTo collapses whitespace and cuts to at most n runes.
//
// It used to slice bytes, so a Chinese rule text was cut mid-rune and the panel
// rendered a replacement character. `strings.Fields` had already made the string
// valid UTF-8, which is why the damage looked like a font problem rather than a
// slicing bug. Runes, not bytes: every label in this window is user text.
func trimTo(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) > n {
		return string(runes[:n]) + "…"
	}
	return s
}
