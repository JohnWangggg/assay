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

// skinObsidian is the first skin: bowel's flat-on-black language. Pure
// black ground, hairline separators, data as display type, yellow-green
// accent. More skins plug in here later; the window takes one at startup.
func skinObsidian() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = ui.Hex("#000000")
	t.Surface = ui.Hex("#101012")
	t.SurfaceHover = ui.Hex("#18181C")
	t.SurfacePressed = ui.Hex("#202026")
	t.Border = ui.Hex("#232328")
	t.Text = ui.Hex("#F2F2F5")
	t.TextMuted = ui.Hex("#7E7E88")
	t.Accent = ui.Hex("#C6F53F")
	t.AccentText = ui.Hex("#0A0A0A")
	return t
}

// skinPaper is the second skin: warm paper rather than a terminal. It keeps
// the same flat surfaces and hairline borders, but lifts the ground so long
// evidence reads like a document. The accent is deliberately interchangeable —
// blue for the quiet default, orange for people who want the evidence machine
// to feel more industrial.
func skinPaper(accent string) *ui.Theme {
	t := ui.LightTheme()
	t.Dark = false
	t.Background = ui.Hex("#F6F1E7")
	t.Surface = ui.Hex("#FFFDF8")
	t.SurfaceHover = ui.Hex("#EFE8DA")
	t.SurfacePressed = ui.Hex("#E4DAC8")
	t.Border = ui.Hex("#D8CFBD")
	t.Text = ui.Hex("#171713")
	t.TextMuted = ui.Hex("#6F695D")
	if accent == "orange" {
		t.Accent = ui.Hex("#D95F18")
		t.AccentHover = ui.Hex("#C65312")
		t.AccentPressed = ui.Hex("#AE480F")
	} else {
		t.Accent = ui.Hex("#2458D8")
		t.AccentHover = ui.Hex("#1F4CC0")
		t.AccentPressed = ui.Hex("#1A42A8")
	}
	t.AccentText = ui.Hex("#FFFFFF")
	t.InactiveAccent = t.Accent
	t.Danger = ui.Hex("#B42318")
	t.Warning = ui.Hex("#B54708")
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
	colCompliant  = ui.Hex("#3FB950")
	colViolated   = ui.Hex("#F85149")
	colUnobserved = ui.Hex("#8B949E")
	colAdded      = ui.Hex("#58A6FF")
	colMuted      = ui.Hex("#6E7681")
)

func semanticCompliant(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return colCompliant
	}
	return ui.Hex("#1B7F3A")
}

func semanticViolated(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return colViolated
	}
	return ui.Hex("#C62828")
}

func semanticAdded(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return colAdded
	}
	return ui.Hex("#1D5FCC")
}

func actionColorFor(c *ui.Context, action string) ui.Color {
	switch action {
	case "added", "adopted":
		return semanticAdded(c)
	case "rolled_back":
		return semanticViolated(c)
	case "distilled", "promoted":
		return semanticCompliant(c)
	default:
		return colMuted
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
	prefsNotice       string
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
	return RunWithOptions(home, "auto", nil)
}

// RunWithBackend opens the native desktop window wired to the three-card
// quickstart backend with automatic OS language detection.
func RunWithBackend(home string, backend *QuickstartBackend) error {
	return RunWithOptions(home, "auto", backend)
}

// RunWithOptions opens the native desktop window wired to the three-card
// quickstart backend and explicit/auto bilingual (zh/en) localization.
func RunWithOptions(home, lang string, backend *QuickstartBackend) error {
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
		sections["main"] = false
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

func (a *app) body(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Fill().AlignItems(ui.Stretch).Background(t.Background).Children(func() {
		// Sidebar: pages of the evidence machine.
		ui.Column(c).Width(200).Background(t.Surface).Children(func() {
			ui.Text(c, "Assay").FontSize(15).Bold().Padding(18, 16)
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
			}).Grow(1).Label("Pages").Changed() {
				a.page = page
				a.chosen = 0
				if a.qs != nil {
					a.qs.cancelUndo()
				}
			}
			savePrefs := func() {
				langCode := "en"
				if a.zh {
					langCode = "zh"
				}
				if err := saveUIPrefs(a.home, uiPreferences{Skin: skinOrder[a.skinIndex], Lang: langCode}); err != nil {
					a.prefsNotice = a.tr("偏好写入失败: ", "Failed to save prefs: ") + err.Error()
				} else {
					a.prefsNotice = ""
				}
			}
			ui.Text(c, a.tr("语言", "Language")).FontSize(11).TextColor(t.TextMuted).Padding(6, 16)
			langIdx := 1
			if a.zh {
				langIdx = 0
			}
			if ui.Segmented(c.Key("lang"), &langIdx, "中文", "EN").FillEqually().Label("Language").Changed() {
				a.zh = langIdx == 0
				if a.qs != nil {
					a.qs.setLang(a.zh)
				}
				savePrefs()
			}
			ui.Text(c, a.tr("外观", "Theme")).FontSize(11).TextColor(t.TextMuted).Padding(6, 16)
			skin := a.skinIndex
			if ui.Segmented(c.Key("skin"), &skin, a.tr("黑", "Dark"), a.tr("纸蓝", "Blue"), a.tr("纸橙", "Warm")).FillEqually().Label("Skin").Changed() {
				a.skinIndex = skin
				savePrefs()
			}
			if a.prefsNotice != "" {
				ui.Text(c, a.prefsNotice).FontSize(10).TextColor(t.Danger).Padding(6, 16)
			}
			footer := a.tr("只读视图 · 不写证据账本", "Read-only evidence view")
			if a.qs != nil {
				footer = a.tr("本地运行 · 零上传 · 可回滚", "Local · Zero cloud · Reversible")
			}
			ui.Text(c, footer).FontSize(11).TextColor(t.TextMuted).SingleLine().Padding(10, 16)
		})
		// Content.
		ui.Column(c).Grow(1).Fill().Padding(0, 24).Children(func() {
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
		ui.Text(c, a.tr("证据机器", "Evidence Machine")).FontSize(12).TextColor(t.TextMuted).Padding(20, 0)
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, fmt.Sprint(active)).FontSize(52).Bold()
			ui.Text(c, a.tr("条规则在试用中", "rules in probation")).FontSize(15).TextColor(t.TextMuted).Padding(18, 0)
		})
		ui.Text(c, a.tr("巡逻自动测量它们是否被遵守；证据决定晋升还是回滚。", "Patrols measure compliance automatically; evidence decides promotion or rollback.")).FontSize(12).TextColor(t.TextMuted).Padding(6, 0)
		// A window that shows fewer rows than the ledgers hold must say so: "nothing
		// recorded" and "nothing readable" look identical otherwise.
		for _, warning := range a.snap.Warnings {
			ui.Text(c, warning).FontSize(11).TextColor(semanticViolated(c)).Padding(6, 0)
		}

		hairline(c)
		ui.Row(c).Children(func() {
			a.stat(c, a.tr("有违规证据", "With violations"), fmt.Sprint(violated), semanticViolated(c))
			a.stat(c, a.tr("裁决总量", "Total verdicts"), fmt.Sprint(len(a.snap.Verdicts)), t.Text)
			a.stat(c, a.tr("合规", "Compliant"), fmt.Sprint(compliant), semanticCompliant(c))
			a.stat(c, a.tr("违规", "Violated"), fmt.Sprint(viol), semanticViolated(c))
		})

		hairline(c)
		ui.Text(c, a.tr("裁决构成", "Verdict Breakdown")).FontSize(12).TextColor(t.TextMuted).Padding(0, 0)
		a.verdictBar(c, compliant, viol, unobs)
		ui.Text(c, a.tr("证据只在测量后积累：未观测不是违规，是还没轮到。", "Evidence accumulates only after measurement: unobserved is not a violation.")).FontSize(11).TextColor(t.TextMuted).Padding(10, 0)
	})
}

// hairline is bowel's separator: 1px of border color, not a chunky bar.
func hairline(c *ui.Context) {
	ui.Row(c).Padding(10, 0).Children(func() {
		ui.Box(c).Grow(1).Height(1).Background(c.Theme().Border)
	})
}

// stat is one dense column of the grid: big number over a small muted
// label, bowel's data-as-display-type language.
func (a *app) stat(c *ui.Context, label, value string, col ui.Color) {
	ui.Column(c).Grow(1).Gap(2).Padding(8, 0).Children(func() {
		ui.Text(c, value).FontSize(30).Bold().TextColor(col)
		ui.Text(c, label).FontSize(11).TextColor(c.Theme().TextMuted)
	})
}

func (a *app) statCard(c *ui.Context, label, value string, col ui.Color) {
	t := c.Theme()
	ui.Column(c).Grow(1).Background(t.Surface).Radius(10).Padding(14, 16).Gap(4).Children(func() {
		ui.Text(c, value).FontSize(28).Bold().TextColor(col)
		ui.Text(c, label).FontSize(12).TextColor(t.TextMuted)
	})
}

func unobservedTrack(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return ui.Hex("#2A2A30")
	}
	return ui.Hex("#D9D2C3")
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
			seg(compliant, colCompliant)
			seg(viol, colViolated)
			seg(unobs, unobservedTrack(c))
		})
	}
	legend := func(mark string, col ui.Color, label string, n int) {
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			ui.Text(c, mark).FontSize(9).TextColor(col)
			ui.Textf(c, "%s %d", label, n).FontSize(11).TextColor(c.Theme().TextMuted)
		})
	}
	ui.Row(c).Gap(16).Padding(6, 0).Children(func() {
		legend("●", semanticCompliant(c), a.tr("合规", "Compliant"), compliant)
		legend("●", semanticViolated(c), a.tr("违规", "Violated"), viol)
		legend("○", colUnobserved, a.tr("未观测", "Unobserved"), unobs)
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
		ui.Text(c, a.tr("信号面板", "Signals")).FontSize(12).TextColor(t.TextMuted).Padding(20, 0)
		ui.Row(c).Gap(10).Children(func() {
			a.statCard(c, a.tr("近 30 次报告", "Last 30 reports"), fmt.Sprint(p.Runs), t.Text)
			a.statCard(c, a.tr("值得打断", "Actionable"), fmt.Sprint(p.HighValueRuns), semanticAdded(c))
			a.statCard(c, a.tr("验证碰撞", "Collisions"), fmt.Sprint(p.Collisions), semanticCompliant(c))
			a.statCard(c, a.tr("复发", "Recurrences"), fmt.Sprint(p.Recurrences), semanticViolated(c))
		})
		ui.Row(c).Gap(10).Padding(8, 0).Children(func() {
			a.statCard(c, a.tr("网关成本", "Gateway cost"), patrolCostLabelFor(p, a.zh), t.Text)
			a.statCard(c, a.tr("输入 tokens", "Input tokens"), compactNumber(p.InTokens), t.Text)
			a.statCard(c, a.tr("输出 tokens", "Output tokens"), compactNumber(p.OutTokens), t.Text)
			a.statCard(c, a.tr("最近报告", "Latest report"), shortStamp(p.LatestAt), t.Text)
		})
		costNote := a.tr(
			"“值得打断”沿用巡逻通知标准：有验证碰撞或复发。成本只统计已定价调用，缺 pricing 不按零成本猜测。",
			"Actionable runs match the patrol alert bar (verified collision or recurrence). Cost sums priced runs only; unpriced gateways are never shown as $0.",
		)
		if p.CostUnknownRuns > 0 {
			costNote = a.tr(
				fmt.Sprintf("“值得打断”沿用巡逻通知标准：有验证碰撞或复发。%d / %d 次报告成本未知；面板只把已定价部分计入下限。", p.CostUnknownRuns, p.Runs),
				fmt.Sprintf("Actionable runs match the patrol alert bar. %d / %d report(s) have unknown cost; totals reflect priced runs as a lower bound.", p.CostUnknownRuns, p.Runs),
			)
		}
		ui.Text(c, costNote).FontSize(11).TextColor(t.TextMuted).Padding(8, 0)

		hairline(c)
		ui.Text(c, a.tr("试用漏斗", "Probation Funnel")).FontSize(12).TextColor(t.TextMuted).Padding(4, 0)
		ui.Row(c).Gap(8).Padding(6, 0).Children(func() {
			a.funnelStage(c, a.tr("待审", "Proposed"), a.snap.Funnel.Proposed, t.Text)
			a.funnelStage(c, a.tr("试用中", "Active"), a.snap.Funnel.Active, semanticAdded(c))
			a.funnelStage(c, a.tr("已晋升", "Promoted"), a.snap.Funnel.Promoted, semanticCompliant(c))
			a.funnelStage(c, a.tr("已回滚", "Rolled back"), a.snap.Funnel.RolledBack, semanticViolated(c))
			a.funnelStage(c, a.tr("已拒绝", "Rejected"), a.snap.Funnel.Rejected, colMuted)
			a.funnelStage(c, a.tr("已蒸馏", "Distilled"), a.snap.Funnel.Distilled, semanticCompliant(c))
		})

		hairline(c)
		ui.Text(c, a.tr("裁决趋势", "Verdict Trend")).FontSize(12).TextColor(t.TextMuted).Padding(4, 0)
		if len(a.snap.Trend) == 0 {
			ui.Text(c, a.tr(
				"还没有裁决趋势——巡逻轮换审计后，这里会显示最近七个有证据的日期",
				"No verdict trend yet — recent active audit dates will appear here after patrol audits run.",
			)).FontSize(12).TextColor(t.TextMuted).Padding(8, 0)
		}
		for _, point := range a.snap.Trend {
			a.trendRow(c, point)
		}

		hairline(c)
		ui.Text(c, a.tr("技能热点", "Skill Hotspots")).FontSize(12).TextColor(t.TextMuted).Padding(4, 0)
		if len(a.snap.Skills) == 0 {
			ui.Text(c, a.tr(
				"还没有技能信号——违规、合规或复发出现后，这里会按证据强度排序",
				"No skill signals yet — skills will be ranked by evidence strength once audits record verdicts.",
			)).FontSize(12).TextColor(t.TextMuted).Padding(8, 0)
		}
		for _, sig := range a.snap.Skills {
			a.skillSignalRow(c, sig)
		}
	})
}

func (a *app) funnelStage(c *ui.Context, label string, n int, col ui.Color) {
	t := c.Theme()
	ui.Column(c).Grow(1).Background(t.Surface).Radius(8).Padding(10, 12).Gap(2).Children(func() {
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
			seg(point.Compliant, colCompliant)
			seg(point.Violated, colViolated)
			seg(point.Unobserved, unobservedTrack(c))
		})
		ui.Column(c).Width(92).Children(func() {
			ui.Textf(c, "✓%d ✗%d ○%d", point.Compliant, point.Violated, point.Unobserved).FontSize(10).TextColor(t.TextMuted)
		})
	})
}

func (a *app) skillSignalRow(c *ui.Context, sig SkillSignal) {
	t := c.Theme()
	evidence := sig.evidence()
	ui.Row(c).Gap(10).AlignItems(ui.Center).Padding(5, 0).Children(func() {
		ui.Column(c).Width(190).Children(func() {
			ui.Text(c, sig.Label).FontSize(12).SingleLine()
		})
		ui.Row(c).Grow(1).Height(8).Gap(1).Children(func() {
			seg := func(n int, col ui.Color) {
				if n > 0 && evidence > 0 {
					ui.Box(c).Grow(float32(n) / float32(evidence)).Height(8).Background(col)
				}
			}
			seg(sig.Compliant, colCompliant)
			seg(sig.Violated, colViolated)
			seg(sig.Unobserved, unobservedTrack(c))
		})
		ui.Column(c).Width(150).Children(func() {
			label := fmt.Sprintf("✓%d ✗%d ○%d", sig.Compliant, sig.Violated, sig.Unobserved)
			if sig.Recurrences > 0 {
				label += fmt.Sprintf("  复发%d", sig.Recurrences)
			}
			ui.Text(c, label).FontSize(10).TextColor(t.TextMuted)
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

func (a *app) trialsView(c *ui.Context) {
	t := c.Theme()
	rules := a.snap.Rules

	ui.Text(c, a.tr("试用规则", "Trial Rules")).FontSize(12).TextColor(t.TextMuted).Padding(16, 0)
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		st := a.trialStatusFilter
		if ui.Segmented(c.Key("trial-status-filter"), &st,
			a.tr("全部", "All"),
			a.tr("试用中", "Active"),
			a.tr("已晋升", "Promoted"),
			a.tr("已回滚", "Rolled Back"),
			a.tr("待审/拒", "Pending"),
		).Label("Trial status").Changed() {
			a.trialStatusFilter = st
			a.chosen = 0
		}
		ui.TextInputBase(c.Key("trial-filter"), &a.filter).Placeholder(a.tr("搜索规则或项目…", "Search rules or projects…")).Grow(1).Label("Filter rules")
		if strings.TrimSpace(a.filter) != "" {
			if ui.Button(c.Key("trial-filter-clear"), a.tr("清空", "Clear")).Clicked() {
				a.filter = ""
				a.chosen = 0
			}
		}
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

	if a.chosen < 0 || a.chosen >= len(shown) {
		a.chosen = 0
	}
	ui.Row(c).Grow(1).Fill().AlignItems(ui.Stretch).Gap(0).Children(func() {
		ui.Column(c).Width(420).Shrink(0).AlignItems(ui.Stretch).Children(func() {
			if len(shown) > 0 {
				a.list.Selected = &a.chosen
			} else {
				a.list.Selected = nil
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
			}).Grow(1).Children(func() {
				if len(shown) == 0 {
					ui.Text(c, emptyTrialsTextFor(len(rules) == 0, a.zh)).TextColor(t.TextMuted).Padding(16)
				}
			})
			ui.Row(c).Padding(8, 0).Children(func() {
				ui.Text(c, a.tr(
					fmt.Sprintf("%d / %d 条", len(shown), len(rules)),
					fmt.Sprintf("%d / %d rules", len(shown), len(rules)),
				)).FontSize(11).TextColor(t.TextMuted)
			})
		})
		ui.Divider(c)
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
	ui.Scroll(c).Grow(1).Fill().Padding(12, 20).Children(func() {
		ui.Text(c, a.tr("规则全文", "Full Rule")).FontSize(11).TextColor(t.TextMuted).Padding(4, 0)
		ui.Text(c, r.Text).FontSize(13).Wrap()
		ui.Row(c).Gap(12).Padding(12, 0).AlignItems(ui.Center).Children(func() {
			ui.Text(c, actionLabelFor(r.Action, a.zh)).FontSize(12).Bold().TextColor(actionColorFor(c, r.Action)).SingleLine().Shrink(0)
			if sk := shortSkill(r.Skill); sk != "" {
				ui.Text(c, sk).FontSize(12).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
			}
		})
		ui.Row(c).Gap(14).Padding(0, 0).Children(func() {
			chip := func(label string, n int, col ui.Color) {
				ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "●").FontSize(10).TextColor(col)
					ui.Textf(c, "%s %d", label, n).FontSize(12)
				})
			}
			chip(a.tr("合规", "Compliant"), r.Compliant, semanticCompliant(c))
			chip(a.tr("违规", "Violated"), r.Violated, semanticViolated(c))
			chip(a.tr("未观测", "Unobserved"), r.Unobserved, colUnobserved)
		})
		hairline(c)
		ui.Text(c, a.tr("裁决时间线", "Verdict Timeline")).FontSize(11).TextColor(t.TextMuted).Padding(4, 0)
		hist := a.snap.History[r.Hash]
		if len(hist) == 0 {
			ui.Text(c, a.tr(
				"还没有裁决记录——轮换尚未覆盖或证据未出现",
				"No verdicts recorded yet — patrol rotation has not observed this rule yet.",
			)).FontSize(12).TextColor(t.TextMuted).Padding(4, 0)
		}
		for _, v := range hist {
			col := colUnobserved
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
				ui.Text(c, verdictLabelFor(v.Verdict, a.zh)).FontSize(11).TextColor(col).SingleLine()
			})
		}
	})
}

func (a *app) trialRow(c *ui.Context, r RuleState) {
	t := c.Theme()
	sk := shortSkill(r.Skill)
	ui.Row(c).Padding(8, 6).Gap(8).AlignItems(ui.Center).Children(func() {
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

	ui.Text(c, a.tr("裁决记录", "Verdict Log")).FontSize(12).TextColor(t.TextMuted).Padding(16, 0)
	ui.Row(c).Gap(12).AlignItems(ui.Center).Padding(0, 0).Children(func() {
		filter := a.verdictFilter
		if ui.Segmented(c.Key("verdict-filter"), &filter,
			a.tr("全部", "All"),
			a.tr("合规", "Compliant"),
			a.tr("违规", "Violated"),
			a.tr("未观测", "Unobserved"),
		).Label("Verdict kind").Changed() {
			a.verdictFilter = filter
		}
		ui.TextInputBase(c.Key("verdict-project"), &a.projectFilter).Placeholder(a.tr("项目或 skill 过滤…", "Filter by project or skill…")).Width(220).Label("Filter verdict projects")
	})
	hairline(c)

	var shown []int
	for i, v := range vs {
		if a.verdictFilter != 0 {
			want := map[int]string{1: "compliant", 2: "violated", 3: "unobserved"}[a.verdictFilter]
			if v.Verdict != want {
				continue
			}
		}
		if strings.TrimSpace(a.projectFilter) != "" {
			needle := strings.ToLower(strings.TrimSpace(a.projectFilter))
			hay := strings.ToLower(v.Skill + " " + verdictProject(v.Skill))
			if !strings.Contains(hay, needle) {
				continue
			}
		}
		shown = append(shown, i)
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
	}).Grow(1).Children(func() {
		if len(shown) == 0 {
			ui.Text(c, emptyVerdictsTextFor(len(vs) == 0, a.zh)).TextColor(t.TextMuted).Padding(16)
		}
	})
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
			return "No trial rules yet — approved collisions or `trial adopt` rules enter probation here."
		}
		return "No matching trial rules — relax the filter or search text."
	}
	if noRules {
		return "还没有试用规则——碰撞审查或 trial adopt 通过后，规则会先在这里进入试用期"
	}
	return "没有匹配的试用规则——放宽过滤条件试试"
}

func emptyVerdictsText(noVerdicts bool) string {
	return emptyVerdictsTextFor(noVerdicts, true)
}

func emptyVerdictsTextFor(noVerdicts, zh bool) string {
	if !zh {
		if noVerdicts {
			return "No verdicts recorded yet — evidence accumulates here after patrol audits run."
		}
		return "No verdicts match this filter — clear the search or switch verdict category."
	}
	if noVerdicts {
		return "还没有裁决入账——巡逻轮换审计后，证据会在这里积累"
	}
	return "当前过滤条件下没有裁决——清空项目过滤或切换类别"
}

func (a *app) verdictRow(c *ui.Context, v VerdictRow) {
	t := c.Theme()
	col := colUnobserved
	mark := "○"
	switch v.Verdict {
	case "compliant":
		col, mark = semanticCompliant(c), "●"
	case "violated":
		col, mark = semanticViolated(c), "●"
	}
	ui.Row(c).Padding(7, 4).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, mark).TextColor(col).FontSize(13)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, trimTo(v.RuleText, 140)).FontSize(12).SingleLine().Ellipsis("…")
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
