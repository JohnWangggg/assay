package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// A read never advances the reviewed marker or edits a journal.
type learningRadar struct {
	Status      string         `json:"status"`
	Tracks      int            `json:"tracks"`
	Active      int            `json:"active_trials"`
	Due         int            `json:"due"`
	Pending     int            `json:"pending"`
	Unavailable int            `json:"unavailable"`
	ChangesOnly bool           `json:"changes_only"`
	Totals      timelineTotals `json:"reported_totals"`
	Decisions   map[string]int `json:"latest_decisions"`
	Items       []radarItem    `json:"items"`
}

type radarItem struct {
	Practice                        string         `json:"practice"`
	State                           string         `json:"state"`
	Latest                          time.Time      `json:"latest"`
	Until                           *time.Time     `json:"until,omitempty"`
	Due                             bool           `json:"due"`
	Active                          bool           `json:"active"`
	Pending                         bool           `json:"pending"`
	Negative                        int            `json:"negative"`
	Over                            bool           `json:"over_budget"`
	Signals                         []string       `json:"signals"`
	Totals                          timelineTotals `json:"reported_totals"`
	Saved                           bool           `json:"saved_inputs"`
	Summary                         *radarSummary  `json:"verification,omitempty"`
	id, head, signal, meta, version string
}

func readRadar(home string, only bool) *learningRadar {
	return radarAt(home, only, time.Now().UTC())
}

func radarAt(home string, only bool, now time.Time) *learningRadar {
	if !learnStateSafe(home) {
		return nil
	}
	r := &learningRadar{Status: "radar", ChangesOnly: only, Items: []radarItem{}, Decisions: map[string]int{}, Totals: timelineTotals{Outcomes: map[string]int{}}}
	dir := filepath.Join(home, "state", "learn")
	f, err := os.Open(dir)
	if os.IsNotExist(err) {
		return r
	}
	if err != nil {
		return nil
	}
	defer f.Close()
	names, err := f.Readdirnames(4097)
	if err != nil && err != io.EOF || len(names) > 4096 {
		return nil
	}
	sort.Strings(names)
	remaining := int64(64 << 20)
	for _, name := range names {
		id, ok := strings.CutSuffix(name, ".json")
		if !ok || !learnDigest.MatchString(id) {
			continue
		}
		path := filepath.Join(dir, name)
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() || info.Size() > learnFileLimit {
			r.Unavailable++
			continue
		}
		remaining -= info.Size()
		if remaining < 0 {
			return nil
		}
		j := loadLearnJournal(path, id)
		if j == nil || len(j.Events) == 0 || !r.include(home, j, now) {
			r.Unavailable++
		}
	}
	sort.SliceStable(r.Items, func(i, k int) bool {
		a, b := r.Items[i], r.Items[k]
		if a.Pending != b.Pending {
			return a.Pending
		}
		if a.Due != b.Due {
			return a.Due
		}
		return a.Latest.After(b.Latest)
	})
	return r
}

func (r *learningRadar) include(home string, j *learnJournal, now time.Time) bool {
	line := buildTimeline(j.Events, false)
	if line == nil {
		return false
	}
	t := line.Timeline
	last := j.Events[j.current()]
	v := j.view(last.Snapshot, now)
	meta := loadRadarMeta(home, j.ID)
	if meta == nil {
		// A broken optional bookmark must never suppress a journal alert.
		r.Unavailable++
		meta = &radarMeta{ID: j.ID}
	}
	x := radarItem{id: j.ID, head: j.Head, meta: learnHash(meta), version: v.Version, Practice: t.Practice, State: v.State, Latest: j.Events[len(j.Events)-1].At, Until: v.Until, Negative: v.Counterexamples, Over: v.OverBudget, Totals: t.Totals, Signals: []string{}}
	if v.Until != nil {
		x.Due = !now.Before(*v.Until)
		x.Active = v.State == "try" && !x.Due
	}
	if x.Negative > 0 {
		x.Signals = append(x.Signals, "negative_feedback")
	}
	if x.Over {
		x.Signals = append(x.Signals, "cost_exceeded")
	}
	if x.Due {
		x.Signals = append(x.Signals, "review_due")
	}
	if meta.Book != nil && meta.Book.Version == v.Version {
		x.Saved = true
		if meta.Changed != "" && v.State != "undo" {
			x.Signals = append(x.Signals, "radar_source_changed")
		}
	}
	if meta.Summary != nil && meta.Summary.Event == j.current()+1 && meta.Review == v.Version {
		x.Summary = meta.Summary
		if x.Summary.Result == "review_counterexamples" || x.Summary.Result == "human_decision" {
			x.Signals = append(x.Signals, x.Summary.Result)
		}
	}
	// Harmless feedback must not revive a previously acknowledged warning.
	var alerts []int
	for i, e := range j.Events[j.current()+1:] {
		if e.Reason == "harm" || e.Reason == "counterexample" || last.Snapshot.Budget != nil && *e.Minutes > *last.Snapshot.Budget {
			alerts = append(alerts, i)
		}
	}
	x.signal = learnHash([]any{learnHash(last), x.Signals, alerts, x.Summary, meta.Changed})
	x.Pending = len(x.Signals) > 0 && meta.Seen != x.signal
	r.add(x)
	return true
}

func (r *learningRadar) add(x radarItem) {
	r.Tracks++
	r.Decisions[x.State]++
	if x.Active {
		r.Active++
	}
	if x.Due {
		r.Due++
	}
	if x.Pending {
		r.Pending++
	}
	r.Totals.Count += x.Totals.Count
	r.Totals.Minutes += x.Totals.Minutes
	r.Totals.OverBudget += x.Totals.OverBudget
	for key, n := range x.Totals.Outcomes {
		r.Totals.Outcomes[key] += n
	}
	if !r.ChangesOnly || x.Pending {
		r.Items = append(r.Items, x)
	}
}

func (r learningRadar) text(l learnLanguage) string {
	var b strings.Builder
	fmt.Fprintf(&b, l.pick("个人学习雷达 · 跟踪 %d · 试用中 %d · 到期 %d · 新提醒 %d · 无法读取 %d\n", "Learning radar · Tracks %d · Active %d · Due %d · New alerts %d · Unavailable %d\n"), r.Tracks, r.Active, r.Due, r.Pending, r.Unavailable)
	for i, x := range r.Items {
		mark := " "
		if x.Pending {
			mark = "*"
		}
		fmt.Fprintf(&b, "%s %d  %s · %s · %s", mark, i+1, l.label(x.Practice), l.label(x.State), x.Latest.UTC().Format(time.DateOnly))
		if x.Until != nil {
			fmt.Fprint(&b, l.pick(" · 复核 ", " · Due "), x.Until.UTC().Format(time.RFC3339))
		}
		for _, k := range x.Signals {
			if k == "radar_source_changed" {
				fmt.Fprint(&b, l.pick(" · 上次检查发现来源变化", " · Source changed at last check"))
				continue
			}
			fmt.Fprint(&b, " · ", l.label(k))
		}
		if x.Totals.Count > 0 {
			fmt.Fprintf(&b, l.pick(" · 历次反馈 %d 条，共 %d 分钟", " · %d reports, %d extra minutes"), x.Totals.Count, x.Totals.Minutes)
		}
		if x.Saved {
			fmt.Fprint(&b, l.pick(" · 已存书签", " · Bookmarked"))
		}
		fmt.Fprintln(&b)
		if x.Summary != nil {
			s := x.Summary
			fmt.Fprintf(&b, l.pick("    最近验证 · 合格 %d · 符合 %d · 未知 %d · %s\n", "    Latest check · Eligible %d · Matched %d · Unknown %d · %s\n"), s.Eligible, s.Matched, s.Unknown, l.label(s.Behavior))
		}
	}
	return b.String() + r.recap(l)
}

func (r learningRadar) recap(l learnLanguage) string {
	t := r.Totals
	if t.Count == 0 {
		return l.pick("暂无反馈，实践成本和收益未知。\n", "No feedback. Cost and benefit unknown.\n")
	}
	return fmt.Sprintf(l.pick("全部历史 · 反馈 %d · 有帮助 %d · 反例 %d · 负面 %d · 额外 %d 分钟 · 超预算 %d 次\n人工反馈不能证明长期收益。\n", "All history · Reports %d · Helpful %d · Counterexamples %d · Harm %d · Extra minutes %d · Overruns %d\nSelf-reports cannot establish lasting benefit.\n"), t.Count, t.Outcomes["helpful"], t.Outcomes["counterexample"], t.Outcomes["harm"], t.Minutes, t.OverBudget)
}

func radarFlags(cmd *cobra.Command) bool {
	n := 0
	for _, name := range []string{"home", "radar", "lang", "changes-only", "json"} {
		if cmd.Flags().Changed(name) {
			n++
		}
	}
	return n == cmd.Flags().NFlag()
}
