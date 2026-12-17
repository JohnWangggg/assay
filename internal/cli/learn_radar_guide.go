package cli

import (
	strict "encoding/json/v2"
	"path/filepath"
	"strconv"
	"time"
)

func (g *learnGuideSession) pin() bool {
	x := g.currentItem()
	if x == nil || g.book == nil || g.book.Version != x.version {
		g.say("请先打开已有决定的评估。", "Open an assessment with a recorded decision first.")
		return false
	}
	b := *g.book
	if r := b.review(g.home); r == nil || snapshotFor(r).Version != x.version {
		g.say("请先保存并重新打开基线。", "Save and reopen the baseline first.")
		return false
	}
	if g.ask("输入 SAVE 在本机保存或替换来源和评估文件位置、版本及行号", "Type SAVE to store or replace local file paths, revision and line") != "SAVE" {
		return true
	}
	return g.update(*x, func(m *radarMeta) { m.Book = &b; m.Changed = "" })
}

func (g *learnGuideSession) update(x radarItem, f func(*radarMeta)) bool {
	if g.done || g.cmd.Context().Err() != nil || !saveRadarMeta(g.home, x, f) {
		return false
	}
	g.say("雷达已更新，原始历史未改动。", "Radar updated. Original journal unchanged.")
	return true
}

func (g *learnGuideSession) saveCheck() bool {
	v := g.result
	if v == nil || v.Demo {
		return false
	}
	x := g.currentItem()
	if x == nil || v.Review != x.version || learnHash([]string{x.id, x.head, x.version}) != g.resultHead {
		return false
	}
	h := g.history(g.track)
	if h == nil || h.Expect != g.resultHead || v.Event != h.Count-h.Feedback {
		return false
	}
	if g.ask("输入 SAVE 替换本次决定的验证摘要，不保存任务明细", "Type SAVE to replace the latest check for this decision, excluding task rows") != "SAVE" {
		return true
	}
	return g.update(*x, func(m *radarMeta) {
		m.Review = v.Review
		m.Summary = &radarSummary{v.Event, v.Later.Eligible, v.Later.Matched, v.Later.Unknown, v.Behavior, v.Benefit, v.Next}
	})
}

func (g *learnGuideSession) radar() bool {
	r := readRadar(g.home, false)
	if r == nil {
		return false
	}
	g.say("%s", "%s", r.text(g.learnLanguage))
	raw := g.ask("选择跟踪编号，p 主动碰撞，留空返回", "Track number, p for discovery, blank to return")
	if raw == "p" {
		return g.practiceDiscovery()
	}
	if raw == "" {
		return true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > len(r.Items) {
		return false
	}
	x := r.Items[n-1]
	alias := ":" + x.id
	h := g.history(alias)
	if h == nil || h.Expect != learnHash([]string{x.id, x.head, x.version}) {
		return false
	}
	g.say("%s · 上次活动 %s · 共 %d 条记录", "%s · Last activity %s · %d records", g.label(x.Practice), x.Latest.Format(time.RFC3339), h.Count)
	op := g.ask("t 时间线  f 反馈  a 标已读  o 打开书签  c 检查来源  x 移除书签", "t Timeline  f Feedback  a Acknowledge  o Open bookmark  c Check source  x Forget bookmark")
	switch op {
	case "":
		return true
	case "t":
		line := buildTimeline(h.History, false)
		if line == nil {
			return false
		}
		g.say("%s", "%s", line.text(g.learnLanguage, false))
		return true
	case "f":
		return g.feedbackFor(alias)
	case "o":
		return g.openBook(x)
	case "c":
		m := loadRadarMeta(g.home, x.id)
		if !x.Saved || m == nil || m.Book == nil || learnHash(m) != x.meta {
			return false
		}
		if g.ask("输入 READ 检查书签中的本地来源文件", "Type READ to check the bookmarked local source") != "READ" {
			return true
		}
		data := readObservation(m.Book.Source, methodLimit)
		if len(data) == 0 {
			return false
		}
		current := methodHash(data)
		if current == h.History[h.Count-h.Feedback-1].Snapshot.Source {
			current = ""
			g.say("文件与原审核版本一致。", "Source matches the original review.")
		} else {
			g.say("文件内容已变化，是否影响建议仍需复核。", "Source bytes changed. Check whether the advice changed.")
		}
		if current == m.Changed || g.ask("输入 SAVE 更新本次对比状态", "Type SAVE to update this comparison") != "SAVE" {
			return true
		}
		return g.update(x, func(meta *radarMeta) { meta.Changed = current })
	case "a":
		if !x.Pending {
			return true
		}
		if g.ask("输入 SAVE 标记当前提醒已读", "Type SAVE to acknowledge these alerts") != "SAVE" {
			return true
		}
		return g.update(x, func(m *radarMeta) { m.Seen = x.signal })
	case "x":
		if g.ask("输入 SAVE 清除本地路径书签", "Type SAVE to forget saved paths") != "SAVE" {
			return true
		}
		return g.update(x, func(m *radarMeta) { m.Book = nil; m.Changed = "" })
	}
	return false
}

func (g *learnGuideSession) openBook(x radarItem) bool {
	m := loadRadarMeta(g.home, x.id)
	if m == nil || learnHash(m) != x.meta || !x.Saved || m.Book == nil {
		return false
	}
	if g.ask("输入 READ 读取此书签指向的原文与基线", "Type READ to reopen the bookmarked source and baseline") != "READ" {
		return true
	}
	reload := func() *learnReport {
		cur := loadRadarMeta(g.home, x.id)
		if cur == nil || cur.Book == nil || *cur.Book != *m.Book {
			return nil
		}
		r := m.Book.review(g.home)
		if r == nil || snapshotFor(r).Version != x.version {
			return nil
		}
		return r
	}
	r := reload()
	if r == nil {
		g.say("材料已变化或无法读取。请用 3 重新评估。", "Inputs changed or unavailable. Use 3 to reassess.")
		return false
	}
	g.track, g.report, g.book, g.reload, g.result = ":"+x.id, r, m.Book, reload, nil
	g.topics = len(r.Comparison.Families)
	return g.decide(r)
}

func makeRadarBook(alias, path string, o learnOptions, r *learnReport) *radarBook {
	src, err := filepath.Abs(path)
	if err != nil {
		return nil
	}
	s := snapshotFor(r)
	b := &radarBook{Version: s.Version, Source: src, Revision: o.revision, Line: o.line}
	if o.profile == "" {
		b.Inputs = learnHash([]string{"guided-inputs-v1", alias, s.Plan})
	} else {
		b.Profile, err = filepath.Abs(o.profile)
		if err != nil {
			return nil
		}
		b.Evidence, err = filepath.Abs(o.evidence)
		if err != nil {
			return nil
		}
	}
	return b
}

func (b radarBook) review(home string) *learnReport {
	o := learnOptions{focus: 1, line: b.Line, revision: b.Revision, profile: b.Profile, evidence: b.Evidence}
	if b.Inputs == "" {
		return o.run([]string{b.Source})
	}
	if !learnStateSafe(home) || !learnDigest.MatchString(b.Inputs) {
		return nil
	}
	var x guideInputs
	data := readObservation(filepath.Join(home, "state", "learn", b.Inputs+".inputs.json"), 1<<20)
	if strict.Unmarshal(data, &x, strict.RejectUnknownMembers(true)) != nil {
		return nil
	}
	return x.review(b.Source, o)
}

func (g *learnGuideSession) currentItem() *radarItem {
	if g.report == nil || g.track == "" {
		return nil
	}
	id := learnTrackID(g.track)
	if !learnStateSafe(g.home) {
		return nil
	}
	j := loadLearnJournal(filepath.Join(g.home, "state", "learn", id+".json"), id)
	r := learningRadar{Decisions: map[string]int{}, Totals: timelineTotals{Outcomes: map[string]int{}}}
	if j != nil && len(j.Events) > 0 && r.include(g.home, j, time.Now().UTC()) && r.Items[0].version == snapshotFor(g.report).Version {
		return &r.Items[0]
	}
	return nil
}
