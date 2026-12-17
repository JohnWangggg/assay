package cli

import (
	"slices"
	"strconv"
	"time"
)

func (g *learnGuideSession) cost(t *practiceTask) bool {
	t.Shown = g.ask("展示过建议？yes / no / unknown", "Shown? yes / no / unknown")
	raw := g.ask("额外分钟，未知留空", "Extra minutes, blank if unknown")
	if raw != "" {
		n, err := strconv.ParseUint(raw, 10, 32)
		if err != nil {
			return false
		}
		t.Minutes = new(uint32(n))
	}
	return !g.done
}

func (g *learnGuideSession) laterLog(t practiceTask, o *verifyOptions) (practiceTask, bool) {
	t.Source = g.ask("日志类型 omp / claude-code，无日志留空", "Log type omp / claude-code, blank if unavailable")
	if t.Source == "" {
		raw := g.ask("请求时间 RFC3339，未知留空", "Request time RFC3339, blank if unknown")
		t.At = sourceTime(raw)
		if t.At.IsZero() {
			return t, raw == "" && !g.done
		}
		ok := g.cost(&t)
		return t, ok
	}
	if o.project == "" {
		o.project = g.ask("精确项目绝对路径", "Exact absolute project directory")
	}
	if !isCrossCleanAbs(o.project) || isCrossRoot(o.project) {
		return t, false
	}
	if t.Source != "omp" && t.Source != "claude-code" {
		return t, false
	}
	path := g.ask("日志文件路径", "Log file path")
	if path == "" || path == "-" {
		return t, false
	}
	data := readObservation(path, 32<<20)
	id, _, at := screenSource(data, t.Source, o.project, "")
	if id == "" || at.IsZero() {
		return t, false
	}
	t.At, t.Digest = at, methodHash(data)
	o.logs = append(o.logs, path)
	if !g.cost(&t) {
		return t, false
	}
	stamp := g.ask("首次提交 RFC3339，未知留空", "First submission RFC3339, blank if unknown")
	if stamp != "" {
		x := sourceTime(stamp)
		if x.IsZero() {
			return t, false
		}
		t.Submitted = &x
	}
	t.Rework = g.ask("同缺陷返工 yes / no / pending / missing", "Same-defect rework yes / no / pending / missing")
	return t, !g.done
}

func (g *learnGuideSession) compare(o verifyOptions, s practiceSheet, v *learnTracking) bool {
	if g.done {
		return false
	}
	fresh := g.reload()
	latest := g.history(g.track)
	if fresh == nil || latest == nil || latest.Expect != v.Expect || snapshotFor(fresh).Version != s.Review {
		return false
	}
	s.AsOf = time.Now().UTC()
	// Only in-window rows consume a log in the shared verifier.
	end := s.AsOf.Add(time.Nanosecond)
	event := latest.History[s.Event-1]
	if expiry := s.Start.AddDate(0, 0, event.Days); event.Days > 0 && expiry.Before(end) {
		end = expiry
	}
	for _, next := range latest.History[s.Event:] {
		if next.Action != "feedback" && next.At.Before(end) {
			end = next.At
			break
		}
	}
	paths := o.logs
	o.logs = nil
	for _, row := range s.Tasks {
		if row.Digest == "" {
			continue
		}
		if len(paths) == 0 {
			return false
		}
		if row.At.After(s.Start) && row.At.Before(end) {
			o.logs = append(o.logs, paths[0])
		}
		paths = paths[1:]
	}
	result := o.compare(fresh, s, latest.History)
	if result == nil {
		return false
	}
	g.result = result
	g.resultHead = latest.Expect
	g.say("%s", "%s", result.text(g.learnLanguage, true))
	return true
}

func (g *learnGuideSession) laterTask(e learnEvent, o *verifyOptions) (practiceTask, bool) {
	t := practiceTask{ID: g.ask("唯一任务代号", "Unique task slug")}
	if !guideSlug(t.ID) {
		return t, false
	}
	for !g.done {
		t.Eligibility = g.ask("资格 eligible / excluded / unknown", "Eligibility eligible / excluded / unknown")
		if slices.Contains([]string{"eligible", "excluded", "unknown"}, t.Eligibility) {
			break
		}
		g.say("请输入 eligible、excluded 或 unknown。", "Enter eligible, excluded or unknown.")
	}
	if t.Eligibility == "eligible" && e.Snapshot.Practice == "test_first" {
		return g.laterLog(t, o)
	}
	at := g.ask("请求时间 RFC3339，未知留空", "Request time RFC3339, blank if unknown")
	t.At = sourceTime(at)
	if at != "" && t.At.IsZero() {
		return t, false
	}
	if t.Eligibility != "eligible" || t.At.IsZero() {
		return t, !g.done
	}
	if !g.cost(&t) {
		return t, false
	}
	var ok bool
	t.Entries, ok = g.positions(g.report.Review.Plan)
	if !ok {
		return t, false
	}
	if e.Adjustment == "change-order" && e.Snapshot.Practice == "clarify" {
		n := g.number("仅当应先查本地且记录完整，填查阅位置，否则填 0", "Lookup position only if required and complete, otherwise 0", 0, 1000000)
		if n < 0 {
			return t, false
		}
		if n > 0 {
			t.CheckedAt = &n
			t.Complete = true
			t.Context = &fitQuestion{Material: "yes", Answer: "local_source", Permission: "not_needed"}
		}
	}
	return t, true
}

func (g *learnGuideSession) verify() bool {
	if g.report == nil {
		g.say("请先用 3 打开原评估，选择决定时留空即可。", "Open the original assessment with 3 first. Leave the decision blank.")
		return true
	}
	v := g.history(g.track)
	if v == nil {
		return false
	}
	version := snapshotFor(g.report).Version
	var ids []int
	for i, e := range v.History {
		if e.Snapshot.Version == version && (e.Action == "try" || e.Action == "modify") {
			g.say("#%d %s · %s", "#%d %s · %s", i+1, g.label(e.Action), e.At.Format(time.RFC3339))
			ids = append(ids, i+1)
		}
	}
	if len(ids) == 0 {
		return false
	}
	id := g.number("选择以上决定编号", "Select a decision number above", 1, v.Count)
	if !slices.Contains(ids, id) {
		return false
	}
	e := v.History[id-1]
	s := practiceSheet{Version: "v1", Track: v.ID, Review: version, Event: id, Start: e.At, Tasks: []practiceTask{}}
	n := g.number("后续任务数 0–64", "Later tasks 0–64", 0, 64)
	if n < 0 {
		return false
	}
	var o verifyOptions
	for i := 0; i < n; i++ {
		g.say("后续任务 #%d", "Later task #%d", i+1)
		row, ok := g.laterTask(e, &o)
		if !ok {
			return false
		}
		s.Tasks = append(s.Tasks, row)
	}
	return g.compare(o, s, v)
}
