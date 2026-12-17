package cli

import (
	"encoding/json"
	strict "encoding/json/v2"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Only fixed categories, counters and content digests survive the session.
// Keep discovery evidence separate from the independent whole-thread checks.
type returnPattern struct {
	Practice                               string
	Matches, Different, Unknown, Corrected int
	Support, Oppose, Conditional           int
	Cue, Evidence                          string
}

type returnPoint struct {
	Window                                                   string
	Version                                                  int
	Patterns                                                 []returnPattern
	Passed, Failed, Unknown, Blocked, Linked, Unscoped       int
	Claims, Verified, Repairs, Rework, Excluded, Corrections int
	Truncated                                                bool
	Proof, Guide                                             string
	Track                                                    string
	Decision, Reason                                         string
	Feedback, Negative                                       int
	Minutes                                                  uint64
	Overruns                                                 int
	Due                                                      bool
	Journal                                                  string
	Summary                                                  *radarSummary
}

func (g *learnGuideSession) point() (string, returnPoint) {
	var p returnPoint
	o, d := g.observed, g.lastDiscovery
	if o == nil || d == nil && o.Alma == nil || !learnDigest.MatchString(g.reviewScope) || d != nil && (d.Demo || d.observed != o || d.External != g.explored) {
		return "", p
	}
	keys := []string{"return-v1", g.reviewScope}
	p.Version = 1
	p.Repairs, p.Rework = o.Candidates, o.ReworkCandidates
	for _, c := range o.Cases {
		if c.Candidate {
			p.Corrections += len(c.Corrections)
		}
	}
	if a := o.Alma; a != nil {
		p.Excluded = a.SkippedCompactedMessages
	}
	if v := o.Verification; v != nil {
		p.Claims, p.Verified = v.Claims, v.Verified
		p.Truncated = v.Truncated
	}
	if r := o.Receipts; r != nil {
		s := r.Live
		p.Passed, p.Failed, p.Unknown = s.Passed, s.Failed, s.Unknown
		p.Blocked, p.Linked, p.Unscoped = s.Blocked, s.Linked, s.Unscoped
		p.Truncated = p.Truncated || s.Truncated
	}
	// Use locations and outcomes, excluding timestamps and arbitrary tool text.
	var rows []any
	for _, c := range o.Cases {
		if c.Candidate {
			rows = append(rows, []any{c.Request, c.requestDigest, c.Evidence, c.Order, c.Corrections, c.firstClaim})
		}
	}
	if o.Receipts != nil {
		rows = append(rows, o.Receipts.Live.Items)
	}
	if o.Verification != nil {
		for _, item := range o.Verification.Items {
			if item.Claim != nil {
				rows = append(rows, item)
			}
		}
	}
	p.Proof = learnHash(rows)
	if d != nil {
		var sources []string
		for i, path := range g.guides {
			abs, err := filepath.Abs(path)
			if err != nil || i >= len(d.External.Sources) {
				return "", returnPoint{}
			}
			keys = append(keys, abs)
			sources = append(sources, d.External.Sources[i].SHA)
		}
		if len(sources) != len(d.External.Sources) {
			return "", returnPoint{}
		}
		p.Guide = learnHash(sources)
		for _, q := range d.Patterns {
			var cues []string
			for _, ls := range [][]practiceLead{q.Anchors, q.Against, q.Conditional} {
				for _, a := range ls {
					h := d.External.cueHashes[[2]int{a.Source, a.Line}]
					if !learnDigest.MatchString(h) {
						return "", returnPoint{}
					}
					cues = append(cues, h)
				}
			}
			slices.Sort(cues)
			p.Patterns = append(p.Patterns, returnPattern{q.Practice, q.Matches, q.Differences, q.Unknown, q.CorrectedDifferences, len(q.Anchors), len(q.Against), len(q.Conditional), learnHash(cues), learnHash(q.Evidence)})
		}
	}
	return learnHash(keys), p
}

func (p returnPoint) valid() bool {
	if p.Version != 1 || !learnDigest.MatchString(p.Proof) || (p.Guide != "" && !learnDigest.MatchString(p.Guide)) || (p.Guide == "" && len(p.Patterns) != 0) || (p.Guide != "" && len(p.Patterns) != 2) {
		return false
	}
	for i, q := range p.Patterns {
		if q.Practice != []string{"test_first", "verify_before_done"}[i] || !learnDigest.MatchString(q.Cue) || !learnDigest.MatchString(q.Evidence) || q.Matches < 0 || q.Different < 0 || q.Unknown < 0 || q.Matches+q.Different+q.Unknown != p.Repairs || q.Corrected < 0 || q.Corrected > q.Different || q.Support < 0 || q.Oppose < 0 || q.Conditional < 0 {
			return false
		}
	}
	for _, n := range []int{p.Passed, p.Failed, p.Unknown, p.Blocked, p.Linked, p.Unscoped, p.Claims, p.Verified, p.Repairs, p.Rework, p.Excluded, p.Corrections, p.Feedback, p.Negative} {
		if n < 0 {
			return false
		}
	}
	if p.Verified > p.Claims || p.Negative > p.Feedback || p.Overruns < 0 || p.Overruns > p.Feedback {
		return false
	}
	if p.Track != "" && !learnDigest.MatchString(p.Window) {
		return false
	}
	if p.Track == "" {
		return p.Window == "" && p.Decision == "" && p.Reason == "" && p.Journal == "" && p.Summary == nil && p.Feedback == 0 && p.Minutes == 0 && !p.Due
	}
	return learnDigest.MatchString(p.Track) && learnDigest.MatchString(p.Journal) && (p.Summary == nil || p.Summary.valid()) && slices.Contains(learnReasons, p.Reason) && slices.Contains([]string{"reject", "keep", "adopt", "defer", "try", "modify", "undo"}, p.Decision)
}

// A named track is linked by the user and verified against the exact reviewed
// document and advice. Never guess ownership from the practice name.
func (g *learnGuideSession) attachPoint(p *returnPoint, id string, initial bool) bool {
	if !learnDigest.MatchString(id) || g.lastDiscovery == nil {
		return false
	}
	j := loadLearnJournal(filepath.Join(g.home, "state", "learn", id+".json"), id)
	if j == nil || j.current() < 0 {
		return false
	}
	s := j.Events[j.current()].Snapshot
	if initial {
		found := false
		for _, q := range g.lastDiscovery.Patterns {
			if q.Practice == s.Practice {
				for _, a := range q.Anchors {
					if g.explored.Sources[a.Source-1].SHA == s.Source && g.explored.cueHashes[[2]int{a.Source, a.Line}] == s.Cue {
						found = true
					}
				}
			}
		}
		if !found {
			return false
		}
	}
	v := j.view(s, time.Now().UTC())
	if v == nil {
		return false
	}
	meta := loadRadarMeta(g.home, id)
	if meta == nil {
		return false
	}
	p.Window = learnHash(j.Events[j.current()])
	p.Track, p.Journal, p.Decision, p.Reason = id, j.Head, v.State, v.Reason
	p.Due = v.Until != nil && !time.Now().UTC().Before(*v.Until)
	p.Feedback, p.Minutes, p.Negative, p.Overruns = v.Feedback, v.Minutes, v.Counterexamples, 0
	if s.Budget != nil {
		for _, event := range j.Events[j.current()+1:] {
			if *event.Minutes > *s.Budget {
				p.Overruns++
			}
		}
	}
	p.Summary = nil
	if meta.Summary != nil && meta.Review == s.Version && meta.Summary.Event == j.current()+1 {
		p.Summary = meta.Summary
	}
	return true
}

func (g *learnGuideSession) returnReview(explicit bool) bool {
	key, p := g.point()
	if key == "" {
		if explicit {
			g.say("请先读取 Alma 记录或完成手册对照。虚构体验不会保存。", "Choose Alma records or compare a guide first. Demos cannot be saved.")
		}
		return false
	}
	raw, rev, ok := readCheckpoint(g.home, key)
	var old returnPoint
	if !ok || raw != nil && (strict.Unmarshal(raw, &old, strict.RejectUnknownMembers(true)) != nil || !old.valid() || len(old.Patterns) != len(p.Patterns)) || old.Track != "" && !g.attachPoint(&p, old.Track, false) {
		g.say("上次摘要或已关联记录不可用，未隐藏本次发现。", "Previous review or linked history unavailable. Findings remain visible.")
		return false
	}
	if raw == nil && !explicit {
		return false
	}
	if raw == nil {
		g.say("首次对照 · 确认后才会保存本次摘要。", "First comparison · Save explicitly to compare on return.")
	} else {
		g.say("%s", "%s", returnText(old, p, g.learnLanguage))
		for i, q := range p.Patterns {
			if old.Patterns[i].Cue == q.Cue && old.Patterns[i].Conditional == q.Conditional {
				continue
			}
			current := g.lastDiscovery.Patterns[i]
			switch {
			case len(current.Conditional) > 0:
				a := current.Conditional[0]
				g.say("应用前请核对范围 · #%d L%d。暂不按通用建议处理。", "Check scope before applying · #%d L%d. Conditional advice withheld.", a.Source, a.Line)
			case len(current.Against) > 0:
				a := current.Against[0]
				g.say("先核对反对意见 · #%d L%d。", "Check the objection at #%d L%d.", a.Source, a.Line)
			case len(current.Anchors) > 0:
				a := current.Anchors[0]
				g.say("当前支持位置 · #%d L%d · %s。请核对原文。", "Current support · #%d L%d · %s. Review the wording.", a.Source, a.Line, g.label(a.Condition))
			default:
				g.say("原建议已无法定位，请复核手册版本。", "Original advice no longer located. Review the guide version.")
			}
		}
	}
	if !explicit {
		return true
	}
	if p.Track != "" {
		g.say("关联决定 · %s · %s", "Linked decision · %s · %s", g.label(p.Decision), g.label(p.Reason))
	}
	if raw != nil {
		g.say("RESET 可清除此份对照摘要，恢复完整显示。", "RESET clears this comparison and restores the full view.")
	}
	var choice string
	if g.lastDiscovery == nil {
		choice = g.ask("SAVE 保存当前线程摘要，回车只读", "SAVE thread summary, Enter for read-only")
	} else {
		choice = g.ask("SAVE 保存本次摘要，LINK 关联已有决定，回车只读", "SAVE current summary, LINK a decision, Enter for read-only")
	}
	if choice == "RESET" && raw != nil {
		if g.ask("输入 SAVE 确认仅清除此摘要，保留决定和反馈", "Confirm reset with SAVE. Decisions and feedback stay intact") != "SAVE" || g.done || g.cmd.Context().Err() != nil {
			return true
		}
		if resetCheckpoint(g.home, key, rev) {
			g.say("已恢复完整显示。", "Full view restored.")
		} else {
			g.say("摘要已变化或无法清除。", "Comparison changed or reset unavailable.")
		}
		return true
	}
	if choice == "LINK" && g.lastDiscovery != nil {
		alias := g.ask("同项目同建议的跟踪别名", "Track alias for this project and advice")
		if !guideSlug(alias) || !g.attachPoint(&p, learnTrackID(alias), true) {
			g.say("别名、原文版本或建议不匹配，未保存。", "Track, source or advice mismatch. Nothing saved.")
			return true
		}
		g.say("关联决定 · %s · %s", "Linked decision · %s · %s", g.label(p.Decision), g.label(p.Reason))
		choice = g.ask("SAVE 确认关联并保存摘要，回车取消", "SAVE to link and save the summary, Enter to cancel")
	}
	if choice != "SAVE" || g.done || g.cmd.Context().Err() != nil {
		return true
	}
	data, err := json.Marshal(p)
	if err != nil || !p.valid() || !writeCheckpoint(g.home, key, rev, data) {
		g.say("未保存。请重新核对记录与版本。", "Nothing saved. Recheck the records and versions.")
		return true
	}
	g.say("已保存本次摘要，未改动决定或规则。", "Summary saved. Decisions and rules unchanged.")
	return true
}

func returnText(a, b returnPoint, l learnLanguage) string {
	var lines []string
	add := func(zh, en string, args ...any) { lines = append(lines, fmt.Sprintf(l.pick(zh, en), args...)) }
	count := func(zh, en string, x, y int) {
		if x != y {
			add(zh+" %d → %d", en+" %d → %d", x, y)
		}
	}
	shifted := a.Excluded != b.Excluded
	if shifted {
		add("压缩排除 %d → %d 条。范围已变，暂停比较工作表现。", "Compacted prefix %d → %d. Scope changed. No performance comparison.", a.Excluded, b.Excluded)
		add("当前样本 · 检查通过 %d · 失败 %d · 未知 %d · 修复候选 %d", "Current sample · Passed %d · Failed %d · Unresolved %d · Repairs %d", b.Passed, b.Failed, b.Unknown, b.Repairs)
	} else {
		count("失败", "Failed", a.Failed, b.Failed)
		count("检查未知", "Unresolved", a.Unknown, b.Unknown)
		count("检查通过", "Passed", a.Passed, b.Passed)
		count("关联阻碍", "Blocked", a.Blocked, b.Blocked)
		count("可关联", "Linked", a.Linked, b.Linked)
		count("归属不明", "Unscoped", a.Unscoped, b.Unscoped)
		count("独立声明", "Strict claims", a.Claims, b.Claims)
		count("声明前验证", "Verified", a.Verified, b.Verified)
		count("修复候选", "Repair candidates", a.Repairs, b.Repairs)
		count("纠错", "Corrections", a.Corrections, b.Corrections)
		count("疑似返工", "Possible rework", a.Rework, b.Rework)
	}
	if a.Proof != b.Proof && len(lines) == 0 {
		add("计数相同，证据位置或顺序已变，请按 e 核对。", "Counts agree but evidence locations or order changed. Inspect with e.")
	}
	changed := false
	for i, q := range b.Patterns {
		old := a.Patterns[i]
		name := l.label(q.Practice)
		if old.Cue != q.Cue || old.Support != q.Support || old.Oppose != q.Oppose || old.Conditional != q.Conditional {
			changed = true
			add("%s · 建议或上下文有变，支持 %d → %d，反对 %d → %d，条件待查 %d → %d。", "%s · Advice or context changed. Support %d → %d, objections %d → %d, conditional %d → %d.", name, old.Support, q.Support, old.Oppose, q.Oppose, old.Conditional, q.Conditional)
		}
		if shifted {
			continue
		}
		if q.Support > 0 && q.Different >= 2 && (old.Different < 2 || old.Support == 0) {
			add("新问题 · %s", "New question · %s", l.label("ask_"+q.Practice))
		}
		if q.Corrected > old.Corrected && q.Support > 0 {
			add("%s · 出现纠错的差异任务 %d → %d，需核实原因。", "%s · Differences with corrections %d → %d. Review causes.", name, old.Corrected, q.Corrected)
		}
		if old.Evidence != q.Evidence && (old.Support+q.Support > 0) && (old.Matches != q.Matches || old.Different != q.Different || old.Unknown != q.Unknown) {
			add("%s · 符合 %d → %d，差异 %d → %d，未知 %d → %d。", "%s · Matches %d → %d, differences %d → %d, unknown %d → %d.", name, old.Matches, q.Matches, old.Different, q.Different, old.Unknown, q.Unknown)
		}
	}
	if a.Guide != b.Guide && !changed {
		add("文件有变，已识别的建议与条件相同，不重新推荐。", "Guide bytes changed, recognized advice unchanged. No repeat suggestion.")
	}
	if b.Track != "" {
		if a.Window != b.Window || b.Feedback < a.Feedback {
			add("已进入另一决定周期，费用与反馈从本期重新计算。", "Decision window changed. Cost and feedback restart here.")
			a.Feedback, a.Negative, a.Overruns, a.Minutes, a.Due = 0, 0, 0, 0, false
		}
		if a.Decision != b.Decision || a.Reason != b.Reason {
			add("决定变化 · %s · %s", "Decision changed · %s · %s", l.label(b.Decision), l.label(b.Reason))
		}
		if b.Negative > a.Negative {
			add("新反例或负面反馈 %d 条，请重新核对。", "New counterexamples or harm reports · %d. Revisit the evidence.", b.Negative-a.Negative)
		}
		if b.Overruns > a.Overruns {
			add("新增超预算 %d 次。", "Budget exceeded · %d new reports.", b.Overruns-a.Overruns)
		}
		if b.Due && !a.Due {
			add("已到复核时间。", "Review due.")
		}
		if b.Feedback != a.Feedback || b.Minutes != a.Minutes {
			add("当前决定下反馈 %d → %d，额外耗时 %d → %d 分钟。", "Reports %d → %d, extra minutes %d → %d.", a.Feedback, b.Feedback, a.Minutes, b.Minutes)
		}
		if learnHash(b.Summary) != learnHash(a.Summary) {
			if s := b.Summary; s != nil {
				add("最近复核 · 合格 %d · 符合 %d · 未知 %d · 行为 %s · 收益 %s", "Latest check · Eligible %d · Matched %d · Unknown %d · Behavior %s · Benefit %s", s.Eligible, s.Matched, s.Unknown, l.label(s.Behavior), l.label(s.Benefit))
			} else {
				add("当前决定没有可用的效果复核。", "No saved check for this decision.")
			}
		}
		if b.Journal != a.Journal && len(lines) == 0 {
			add("决定历史有更新，请查看时间线。", "History changed. Check the timeline.")
		}
	}
	if b.Truncated || a.Truncated {
		add("回执明细有截断，未展示部分的变化未知。", "Receipt details capped. Changes beyond the visible rows are unknown.")
	}
	if b.Failed+b.Unknown > 0 {
		add("当前仍有 %d 项检查失败或未知，请按 e 核对。", "There are %d unresolved or failed checks. Inspect with e.", b.Failed+b.Unknown)
	}
	if len(lines) == 0 {
		add("暂无实质变化，不重复建议。", "No material changes. No repeat suggestion.")
	}
	if b.Decision == "reject" || b.Decision == "keep" {
		add("保留原决定 · %s · %s", "Prior decision retained · %s · %s", l.label(b.Decision), l.label(b.Reason))
	}
	if b.Decision == "try" || b.Decision == "adopt" {
		add("本期反馈 %d 条 · 反例或负面 %d 条 · 额外 %d 分钟 · 超预算 %d 次。实际收益待验证。", "%d reports · %d negative · %d extra minutes · %d overruns. Benefit remains unproven.", b.Feedback, b.Negative, b.Minutes, b.Overruns)
	}
	add("按 i 看完整报告，e 查证据，n 更新对照。", "Use i for the full review, e for evidence, n to update.")
	return strings.Join(lines, "\n")
}
