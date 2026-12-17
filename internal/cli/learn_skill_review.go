package cli

import (
	"bytes"
	"fmt"
	"strings"
)

// Recheck only the previously selected source. Never replace the dashboard's
// snapshot, checkpoint, journal or model input with the diagnostic replay.
func (g *learnGuideSession) reviewSkill() {
	if g.observed == nil || g.observed.Alma == nil || g.shortcut.Source == "" {
		g.say("请先选择一条 Alma 记录。", "Select an Alma record first.")
		return
	}
	s := g.shortcut
	o := observeOptions{source: "alma", episodes: true, project: s.Project, thread: s.Thread, workspace: s.Workspace}
	o.skill = g.ask("技能代号，回车取消", "Exact skill slug, Enter to cancel")
	if o.skill == "" || g.done {
		return
	}
	if !validSkillReview(o) {
		g.say("请输入精确的小写技能代号。", "Enter a valid lowercase skill slug.")
		return
	}
	o.skillFile = g.ask("可选 · 要匹配的 SKILL.md 绝对路径，只对照记录，不打开文件", "Optional absolute SKILL.md path to match in records only")
	if !validSkillReview(o) {
		g.say("请选择对应技能目录下的 SKILL.md 绝对路径。", "Use an absolute SKILL.md path under the named skill.")
		return
	}
	archive := g.ask("回车只查活动区。另查压缩前原始记录请输入 ARCHIVE", "Enter for live only. Type ARCHIVE to include original compacted rows")
	if g.done || archive != "" && archive != "ARCHIVE" {
		return
	}
	o.archive = archive == "ARCHIVE"
	if s.Source == "@alma" {
		g.say("将重新获取同一线程。原报告仍保留之前的快照。", "Refresh this thread once. The prior report keeps its own snapshot.")
	} else {
		g.say("将核对同一份导出文件及其摘要。", "Recheck the same export against its saved digest.")
	}
	if g.ask("输入 READ 仅本次复核，回车取消", "READ to recheck once, Enter to cancel") != "READ" || g.done {
		g.cancelRead()
		return
	}
	var data []byte
	if s.Source == "@alma" {
		data = selectedThread(g.cmd.Context(), s.Thread, threadPage)
	} else {
		data = readObservation(s.Source, 32<<20)
		if methodHash(data) != s.Digest {
			data = nil
		}
	}
	o.independent = !o.archive
	r := observeFiles([]string{"-"}, o, bytes.NewReader(data))
	if r == nil || r.Skills == nil {
		g.say("材料已变化或不完整。请重新选择来源。", "Changed or incomplete source. Select the source again.")
		return
	}
	g.say("技能证据 · 只读 · %d 条消息，压缩前缀 %d 条", "Skill evidence · Read-only · Messages %d, compacted prefix %d", r.Alma.Messages, r.Alma.SkippedCompactedMessages)
	g.say("%s", "%s", r.Skills.text(g.learnLanguage, false))
	zh, en := "输入 e 查看本次位置，回车返回", "Enter e for locations, blank to return"
	if o.independent {
		zh, en = "e 查看位置，v 复核独立实践，回车返回", "e Locations, v Independent practice, Enter to return"
	}
	choice := g.ask(zh, en)
	if choice == "v" && r.Independent != nil {
		review := r.Independent
		g.say("%s", "%s", review.text(g.learnLanguage))
		if review.Status != "needs_review" {
			return
		}
		if o.skillFile == "" {
			g.say("请重新选择技能并提供文件路径，才能核对读取。", "Select a skill file to check reads before labeling.")
			return
		}
		g.say("本次摘要 %s", "Review digest %s", review.Digest)
		file := g.ask("可选 · 读取与本次匹配的人工标注表，回车返回", "Optional matching reviewer sheet path, Enter to return")
		if file == "" || g.done {
			return
		}
		assessed := assessIndependent(r.Skills.Live.opportunities, review.Digest, true, file)
		if assessed == nil {
			g.say("标注表与本次记录或范围不符，未计入。", "Sheet or scope mismatch. No labels applied.")
			return
		}
		g.say("%s", "%s", assessed.text(g.learnLanguage))
	} else if choice == "e" {
		g.say("%s", "%s", r.Skills.text(g.learnLanguage, true))
	}
}

func skillLabel(l learnLanguage, key string) string {
	words := map[string][2]string{
		"cache_mention": {"命令含同名缓存路径", "Cache path in command"},
		"path_mention":  {"命令含路径", "Path in command"}, "mention_only": {"未证实读取", "Read unconfirmed"},
		"overlap": {"操作时间重叠", "Overlapping operations"}, "invalid_receipt": {"记录不完整、不可见或时间无效", "Incomplete, hidden or untimed record"}, "outside_project": {"项目范围不符", "Outside project"}, "no_project_action": {"未见可确认的项目操作", "No confirmed project action"}, "unverified_tool": {"操作无法核实", "Unverified operation"},
		"invoked": {"明确调用", "Invocation"}, "attempt": {"尝试调用", "Call attempted"}, "read": {"文件返回文本", "File returned text"}, "read_attempt": {"尝试读取", "Read attempted"}, "none_observed": {"未见目标信号", "No target signal"},
		"action_after": {"先调用后操作", "Invocation first"}, "action_first": {"操作在前", "Action first"}, "unknown": {"顺序未知", "Unknown order"}, "unconfirmed": {"未确认", "Unconfirmed"}, "unscoped": {"无法归属请求", "No clear request"}, "repeat": {"同一请求重复调用", "Repeat in same request"}, "read_only": {"仅为读取证据", "Read evidence only"}, "no_visible_invocation": {"仅见任务顺序", "Task order only"},
		"passed": {"检查通过", "Check passed"}, "changed": {"文件已改", "File changed"}, "failed": {"检查失败", "Check failed"},
	}
	w := words[key]
	return l.pick(w[0], w[1])
}

func (r skillReview) text(l learnLanguage, details bool) string {
	var b strings.Builder
	line := func(zh, en string, args ...any) { fmt.Fprintf(&b, l.pick(zh, en)+"\n", args...) }
	for n, s := range []*skillSection{&r.Live, r.Archived} {
		if s == nil {
			continue
		}
		if n == 0 {
			line("活动区", "Live")
		} else {
			line("归档区 · 单独复核", "Archived · Separate review")
		}
		if details {
			for _, item := range s.Items {
				line("%d/%d · %s · %s", "%d/%d · %s · %s", item.At.Message, item.At.Part, skillLabel(l, item.Signal), skillLabel(l, item.Relation))
				if item.Reason != "" {
					line("  原因 · %s", "  Reason · %s", skillLabel(l, item.Reason))
				}
				if v := item.Barrier; v != nil {
					line("  阻断位置 %d/%d", "  Barrier %d/%d", v.Message, v.Part)
				}
				if item.Request != nil {
					line("  请求 %d/%d", "  Request %d/%d", item.Request.Message, item.Request.Part)
				}
				if item.Action != nil {
					line("  首个项目操作 %d/%d · %s", "  First project action %d/%d · %s", item.Action.Message, item.Action.Part, skillLabel(l, item.Kind))
				}
				for j, v := range item.Sequence {
					line("  步骤 %d · %d/%d", "  Step %d · %d/%d", j+1, v.Message, v.Part)
				}
			}
			if len(s.Items) == 0 {
				line("没有目标工具位置。", "No target tool locations.")
			}
			if s.Truncated {
				line("仅列前 20 条，计数覆盖全部。", "First 20 shown. Totals cover all signals.")
			}
			continue
		}
		line("可见技能调用 %d · 目标成功返回 %d · 未确认 %d", "Visible calls %d · Invoked %d · Unconfirmed %d", s.Calls, s.Invoked, s.Attempts)
		if s.Cache > 0 {
			line("%d 条命令提到同名缓存手册，实际读取未确认。", "%d commands mention a matching cached guide. Reads unconfirmed.", s.Cache)
		}
		if r.FileSelected {
			if s.Mentions > 0 {
				line("命令含完整路径 %d 次，仅为文字线索。", "Literal path in %d commands. Reading unconfirmed.", s.Mentions)
			}
			line("目标文件读取 %d · 未确认 %d，不能据此判定技能已调用。", "File reads %d · Unconfirmed %d. Reading alone cannot establish invocation.", s.FileReads, s.ReadAttempts)
		} else {
			line("未指定文件，未核对手册读取。", "No file selected. Read matching skipped.")
		}
		if s.Invoked == 0 {
			line("未见明确调用。自动加载和其他工具入口仍未知。", "No confirmed invocation. Automatic loading and other routes remain unknown.")
		} else {
			line("可定位请求 %d · 调用后有操作 %d · 操作在前 %d · 顺序未知 %d", "Scoped tasks %d · Later action %d · Earlier action %d · Unknown %d", s.Tasks, s.Followed, s.Before, s.Incomplete)
		}
		if s.After.Repairs+s.ReadOnly.Repairs+s.NoInvocation.Repairs+s.Unassigned.Repairs == 0 {
			line("无可比较的独立修复请求。", "No comparable independent repairs.")
		}
		for i, c := range []skillOrders{s.After, s.ReadOnly, s.NoInvocation, s.Unassigned} {
			if c.Repairs == 0 {
				continue
			}
			name := l.pick([]string{"调用后", "只见文件读取", "未见调用或指定读取", "无法归组"}[i], []string{"After invocation", "Read only", "No signal seen", "Unassigned"}[i])
			line("%s · 修复 %d · 失败后修改再通过 %d · 修改后通过 %d · 未知 %d", "%s · Repairs %d · Fail/edit/pass %d · Edit/pass %d · Unknown %d", name, c.Repairs, c.FailFirst, c.EditFirst, c.Unknown)
		}
	}
	line("只报告可见先后顺序。行为改变与技能收益仍未知。", "Effect unknown. Recorded order alone cannot establish cause or benefit.")
	return strings.TrimSpace(b.String())
}
