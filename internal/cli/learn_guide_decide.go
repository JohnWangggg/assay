package cli

import (
	"time"
)

func (g *learnGuideSession) saved(v *learnTracking, alias string) bool {
	if v == nil || !v.Recorded {
		return false
	}
	g.remember(alias)
	g.result = nil
	g.say("已保存 · %s · %s · 共 %d 条记录", "Saved · %s · %s · %d records", g.label(v.State), g.label(v.Trigger), v.Count)
	return true
}

func (g *learnGuideSession) decide(r *learnReport) bool {
	c := learnChanges{track: g.track, history: true}
	v := c.record(g.home, r, time.Now().UTC())
	if v == nil {
		return false
	}
	if v.Count > 0 {
		g.remember(g.track)
	}
	preview := *r
	preview.Tracking = v
	if !v.Prompt || v.Counterexamples > 0 || v.OverBudget || v.Trigger == "review_due" {
		preview.Review = nil
	}
	g.say("%s · %s · %d 条记录", "%s · %s · %d records", g.label(v.State), g.label(v.Trigger), v.Count)
	if preview.Review != nil {
		g.say("%s · %s", "%s · %s", g.label(r.Review.Decision), g.label(r.Review.Reason))
		b := r.Review.Baseline
		g.say("基线 · 合格 %d · 符合 %d · 顺序未知 %d", "Baseline · Eligible %d · Matched %d · Unknown order %d", b.Eligible, b.Matched, b.Unknown)
	}
	if v.Feedback > 0 {
		for i, e := range v.History {
			if i >= v.Count-v.Feedback {
				g.say("反馈 #%d · %s · %d 分钟", "Feedback #%d · %s · %d min", i+1, g.label(e.Reason), *e.Minutes)
			}
		}
	}
	var actions []string
	for _, action := range []string{"try", "modify", "keep", "reject", "defer", "adopt", "undo"} {
		if action == "try" && (preview.Review == nil || v.State == "try" || r.Review.Decision != "experiment" && r.Review.Decision != "adapt_candidate") {
			continue
		}
		if action == "adopt" && (preview.Review == nil || r.Review.Decision != "adopt_candidate") {
			continue
		}
		if action == "undo" && (v.Count == 0 || v.State == "undo") {
			continue
		}
		if action == v.State && !v.Prompt {
			continue
		}
		actions = append(actions, action)
	}
	c.decision = g.choose(actions)
	if c.decision == "" {
		return true
	}
	return g.finishDecision(c, v)
}

func (g *learnGuideSession) finishDecision(c learnChanges, v *learnTracking) bool {
	c.expect = v.Expect
	g.say("决定原因", "Reason for this decision")
	c.reason = g.choose(learnReasons)
	if c.reason == "" {
		return true
	}
	if c.decision == "try" || c.decision == "defer" {
		c.days = g.number("复核天数 1–365", "Days to review 1–365", 1, 365)
		if c.days < 1 {
			return false
		}
		g.say("%d 天", "%d days", c.days)
	}
	if c.decision == "modify" {
		c.adjustment = g.choose([]string{"narrow-scope", "add-exception", "change-order", "lower-cost"})
		if c.adjustment != "" {
			g.say("调整 · %s", "Adjustment · %s", g.label(c.adjustment))
		}
	}
	if v.State == "try" && v.Feedback > 0 {
		c.because = g.number("引用反馈编号，0 跳过", "Cite feedback number, 0 to skip", 0, v.Count)
		if c.because < 0 {
			return false
		}
	}
	g.say("%s · %s", "%s · %s", g.label(c.decision), g.label(c.reason))
	if !g.confirm(v.Version) {
		return true
	}
	fresh := g.reload()
	if fresh == nil {
		return false
	}
	return g.saved(c.record(g.home, fresh, time.Now().UTC()), c.track)
}

func (g *learnGuideSession) choose(keys []string) string {
	for i, k := range keys {
		g.say("  %d  %s", "  %d  %s", i+1, g.label(k))
	}
	n := g.number("输入编号，留空返回", "Number, blank to return", 1, len(keys))
	if n < 1 {
		return ""
	}
	return keys[n-1]
}

func (g *learnGuideSession) confirm(version string) bool {
	g.say("审核版本 %.12s · 只保存本地记录，不修改规则。", "Review %.12s · Only the local record will change.", version)
	return g.ask("输入 SAVE 确认，其他输入取消", "Type SAVE to confirm, anything else cancels") == "SAVE" && !g.done
}

func (g *learnGuideSession) feedback() bool {
	alias := g.ask("试用跟踪别名", "Trial alias")
	return g.feedbackFor(alias)
}

func (g *learnGuideSession) feedbackFor(alias string) bool {
	v := g.history(alias)
	if v == nil || v.State != "try" || v.Until == nil || !time.Now().Before(*v.Until) {
		return false
	}
	g.say("%s · 反馈将绑定已登记的试用版本，到期 %s", "%s · Feedback for the recorded trial, due %s", g.label(v.History[0].Snapshot.Practice), v.Until.Format(time.RFC3339))
	outcome := g.choose([]string{"helpful", "neutral", "harm", "counterexample", "unknown"})
	if outcome == "" {
		return true
	}
	id := g.ask("唯一任务代号（小写英文、数字、连字符）", "Unique case slug (lowercase letters, digits, hyphens)")
	if !guideSlug(id) {
		return false
	}
	minutes := g.number("额外分钟数，含 0", "Extra minutes including zero", 0, 1000000)
	if minutes < 0 {
		return false
	}
	g.say("%s · %d 分钟", "%s · %d min", g.label(outcome), minutes)
	if !g.confirm(v.Version) {
		return true
	}
	c := learnChanges{history: true, track: alias, expect: v.Expect, feedback: outcome, task: id, minutes: uint32(minutes)}
	return g.saved(c.recordReview(g.home, &learnReport{}, time.Now().UTC(), true), alias)
}
