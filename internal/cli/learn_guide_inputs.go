package cli

import (
	"strconv"
	"strings"
)

func (g *learnGuideSession) testBaseline(n int, rev string, x *guideInputs) bool {
	start := g.ask("基线开始 YYYY-MM-DD", "Baseline start YYYY-MM-DD")
	end := g.ask("基线结束 YYYY-MM-DD", "Baseline end YYYY-MM-DD")
	b := &loopRecord{ChangeID: x.Profile.Plan, Source: "guided/test-first", Revision: rev, Method: "Observe failure before editing", Difference: "Compare reported order with the selected source", Scope: "One declared track of reproducible defects", Baseline: loopWindow{Start: start, End: end}, FollowUp: x.Profile.FollowUp}
	if !b.Baseline.valid() || b.FollowUp == 0 {
		return false
	}
	g.say("逐项回答：资格 eligible/excluded/unknown、是否展示 yes/no/unknown、先失败 yes/no/unknown、成熟返工 yes/no/pending/missing。非合格项仅填资格。", "Enter eligibility eligible/excluded/unknown, shown yes/no/unknown, failure first yes/no/unknown, mature rework yes/no/pending/missing. For other rows enter only eligibility.")
	for i := 1; i <= n; i++ {
		id := "base-" + strconv.Itoa(i)
		parts := strings.Fields(g.ask(id, id))
		if len(parts) != 1 && len(parts) != 4 {
			return false
		}
		row := loopTask{ID: id, Phase: "baseline", Eligibility: parts[0]}
		if len(parts) == 4 {
			row.Shown, row.Failure, row.Rework = &parts[1], &parts[2], &parts[3]
		} else {
			row.Reason = new("Manual screening")
		}
		if !row.valid() {
			return false
		}
		b.Tasks = append(b.Tasks, row)
	}
	x.Sheet = b
	x.Profile.SourceRef = b.Source
	x.Profile.Evidence = learnHash(b)
	return true
}

func (g *learnGuideSession) positions(p practicePlan) ([]manualReceipt, bool) {
	g.say("按事件顺序填写位置编号，空格分隔，0 表示未知 · %s", "Event positions separated by spaces, 0 for unknown · %s", strings.Join(p.Required, " / "))
	parts := strings.Fields(g.ask("位置", "Positions"))
	if len(parts) != len(p.Required) {
		return nil, false
	}
	entries := []manualReceipt{}
	for i, s := range parts {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return nil, false
		}
		if n > 0 {
			entries = append(entries, manualReceipt{Kind: p.Required[i], Position: n})
		}
	}
	return entries, true
}

func (g *learnGuideSession) baseline(p practicePlan, rev string, x *guideInputs) bool {
	n := g.number("基线任务数 1–128，每项一个对象", "Baseline task count 1–128, one subject each", 1, 128)
	if n < 1 {
		return false
	}
	if p.Practice == "test_first" {
		return g.testBaseline(n, rev, x)
	}
	x.Receipts = &receiptIndex{Version: "v1", Digest: p.Digest}
	for i := 1; i <= n; i++ {
		g.say("基线 #%d", "Baseline #%d", i)
		entries, ok := g.positions(p)
		if !ok {
			return false
		}
		x.Receipts.Cases = append(x.Receipts.Cases, receiptCase{Task: i, Subject: 1, Entries: entries})
	}
	x.Profile.Evidence = learnHash(x.Receipts)
	return true
}

func (g *learnGuideSession) buildInputs(p practicePlan, rev string, x *guideInputs) bool {
	if p.Practice != "test_first" && p.Mode != "manual_order" {
		g.say("这条建议需要人工审查。", "This recommendation requires human review.")
		return false
	}
	g.say("%s · 与项目是否相关？", "%s · Relevant to the project?", g.label(p.Practice))
	f := &x.Profile
	f.Version, f.Plan = "v1", p.Digest
	f.Relevance = g.choose([]string{"relevant", "irrelevant", "unknown"})
	if f.Relevance == "" {
		return false
	}
	g.say("与现行约束是否兼容？", "Compatible with local constraints?")
	f.Compatibility = g.choose([]string{"compatible", "adapt", "blocked", "unknown"})
	if f.Compatibility == "" {
		return false
	}
	f.Minimum = g.number("每组最少任务数 2–128", "Minimum tasks per group 2–128", 2, 128)
	if f.Minimum < 2 {
		return false
	}
	budget := g.number("每项分钟上限", "Per-task minute limit", 0, 1000000)
	estimate := g.number("每项预计额外分钟", "Estimated extra minutes per task", 0, 1000000)
	if budget < 0 || estimate < 0 {
		return false
	}
	f.Budget, f.Estimate = new(uint32(budget)), new(uint32(estimate))
	f.Metric = "misunderstanding"
	if p.Practice == "test_first" {
		f.Metric = "same_defect_rework"
	}
	f.Reduction = g.number("目标降幅（误解率或同缺陷返工率，百分点，0 表示未定）", "Target reduction in misunderstanding or same-defect rework (pp, 0 if unset)", 0, 100)
	f.FollowUp = g.number("随访天数 0–3650，0 表示未定", "Follow-up days 0–3650, 0 if unset", 0, 3650)
	if f.Reduction < 0 || f.FollowUp < 0 {
		return false
	}
	return g.baseline(p, rev, x)
}
