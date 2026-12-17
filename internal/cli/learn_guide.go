package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

func runGuide(cmd *cobra.Command, l learnLanguage) error {
	home, err := resolveHome(cmd)
	if err != nil {
		return withCode(2, "learn: home unavailable")
	}
	g := learnGuideSession{learnLanguage: l, cmd: cmd, in: bufio.NewScanner(cmd.InOrStdin()), out: cmd.OutOrStdout(), home: home}
	g.say("Assay · 学习引导\n只读取选定的材料，保存前需确认。输入 q 退出。", "Assay · Guided learning\nChoose records explicitly. Confirm before saving. Enter q to quit.")
	g.first = guideTerminal(cmd)
	for !g.done {
		if g.first {
			g.homeStep()
			continue
		}
		g.dashboard()
		g.say("[1] 探索方法  [2] 观察任务  [3] 评估与决定  [4] 快速反馈\n[5] 验证变化  [6] 时间线    [7] 本机解释    [d] 虚构演示\n[r] 学习雷达  [s] 数据源    [b] 保存书签    [v] 保存复核摘要\n[p] 主动碰撞  [n] 比较变化  [e] 证据  [h] 首页  [q] 退出", "[1] Explore  [2] Observe work  [3] Assess and decide  [4] Feedback\n[5] Verify   [6] Timeline      [7] Local explanation  [d] Demo\n[r] Radar    [s] Sources       [b] Bookmark           [v] Save check\n[p] Discover [n] Changes [e] Evidence [h] Home [q] Quit")
		choice := g.ask("选择", "Choose")
		if g.done {
			break
		}
		if !g.step(choice) {
			g.say("操作未完成。请检查输入、资料范围或当前状态。", "Not completed. Check inputs, scope or current state.")
		}
	}
	if g.in.Err() != nil {
		return withCode(2, "learn: invalid guide input")
	}
	return nil
}

func guideTerminal(cmd *cobra.Command) bool {
	out, ok := cmd.OutOrStdout().(*os.File)
	return ok && isTerminal(cmd) && (isatty.IsTerminal(out.Fd()) || isatty.IsCygwinTerminal(out.Fd()))
}

func guideAllowedFlags(cmd *cobra.Command) int {
	n := 0
	for _, k := range []string{"guide", "lang", "home"} {
		if cmd.Flags().Changed(k) {
			n++
		}
	}
	return n
}

type learnGuideSession struct {
	learnLanguage
	cmd           *cobra.Command
	in            *bufio.Scanner
	out           io.Writer
	home          string
	done          bool
	report        *learnReport
	tracks        []string
	topics        int
	observed      *observationReport
	explored      *convergenceReport
	reload        func() *learnReport
	track         string
	result        *practiceResult
	book          *radarBook
	resultHead    string
	first         bool
	guides        []string
	lastDiscovery *discoveryReport
	reviewScope   string
	shortcut      learnShortcut
}

func (g *learnGuideSession) say(zh, en string, args ...any) {
	if g.done {
		return
	}
	if _, err := fmt.Fprintf(g.out, g.pick(zh, en)+"\n", args...); err != nil {
		g.done = true
	}
}

func (g *learnGuideSession) ask(zh, en string) string {
	if g.done || g.cmd.Context().Err() != nil {
		g.done = true
		return ""
	}
	if _, err := fmt.Fprint(g.out, g.pick(zh, en), " > "); err != nil || !g.in.Scan() {
		g.done = true
		return ""
	}
	s := strings.TrimSpace(g.in.Text())
	if g.cmd.Context().Err() != nil || strings.EqualFold(s, "q") {
		g.done = true
		return ""
	}
	return s
}

func (g *learnGuideSession) number(zh, en string, minVal, maxVal int) int {
	n, err := strconv.Atoi(g.ask(zh, en))
	if err != nil || n < minVal || n > maxVal {
		return -1
	}
	return n
}

func (g *learnGuideSession) step(choice string) bool {
	switch choice {
	case "n":
		g.returnReview(true)
		return true
	case "h":
		g.first = true
		return true
	case "i", "m":
		g.personal(choice == "m")
		return true
	case "e":
		g.evidence()
		return true
	case "p":
		return g.practiceDiscovery()
	case "r":
		return g.radar()
	case "s":
		return g.discover()
	case "b":
		return g.pin()
	case "v":
		return g.saveCheck()
	case "1":
		return g.explore()
	case "2":
		return g.observe()
	case "3":
		return g.assess(nil)
	case "t":
		return g.assessFinding()
	case "4":
		return g.feedback()
	case "5":
		return g.verify()
	case "6":
		return g.timeline()
	case "7":
		return g.explain()
	case "d":
		demo := verifyExample()
		if demo == nil {
			return false
		}
		// This demo belongs to verification, not the preceding personal review.
		g.clearShortcutInputs()
		g.result = demo
		g.say("%s", "%s", demo.text(g.learnLanguage, true))
		return true
	case "":
		g.done = true
		return true
	}
	return false
}

func (g *learnGuideSession) dashboard() {
	var active, due, negative, unavailable int
	now := time.Now().UTC()
	for i, alias := range g.tracks {
		v := (learnChanges{track: alias, history: true}).record(g.home, &learnReport{}, now)
		if v == nil {
			unavailable++
			continue
		}
		if v.State == "try" && v.Until != nil && now.Before(*v.Until) {
			active++
		}
		if v.Prompt && v.State != "undo" {
			due++
		}
		negative += v.Counterexamples
		g.say("  #%d %s · %s · %s", "  #%d %s · %s · %s", i+1, g.label(v.History[0].Snapshot.Practice), g.label(v.State), g.label(v.Trigger))
	}
	g.say("\n本次查看 · 主题 %d · 试用中 %d · 待复核 %d · 负面反馈 %d · 无法读取 %d", "\nSession · Topics %d · Active trials %d · Review %d · Negative reports %d · Unavailable %d", g.topics, active, due, negative, unavailable)
	if g.observed != nil {
		g.say("最近观察 · 候选任务 %d · 顺序可见 %d", "Last observation · Candidates %d · Known order %d", g.observed.Candidates, g.observed.Stats.Observable)
	}
}

func guideSlug(s string) bool { return methodCommunity.MatchString(s) && methodText(s, false) }
