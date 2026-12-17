package cli

import (
	"encoding/json"
	"slices"
)

func manualOrder(t practiceTask, p practicePlan) (string, bool) {
	if t.Entries == nil {
		return "unknown", true
	}
	idx := receiptIndex{Version: "v1", Digest: p.Digest, Cases: []receiptCase{{Task: 1, Subject: 1, Entries: t.Entries}}}
	data, _ := json.Marshal(idx)
	c := reviewReceipts(p, data)
	if c == nil {
		return "", false
	}
	if c.Ordered == 1 {
		return "matched", true
	}
	if c.Reversed == 1 {
		return "reversed", true
	}
	return "unknown", true
}

// Only test the declared local lookup sequence. Other changes need a different proxy.
func (v *practiceResult) checkAdjustment(t practiceTask, row *practiceRow) bool {
	if t.Context == nil && t.CheckedAt == nil && !t.Complete {
		return true
	}
	if v.Practice != "clarify" || t.Context == nil || v.Adjustment != "change-order" {
		return false
	}
	action := clarificationActionFor(*t.Context)
	if action == "" || t.CheckedAt != nil && *t.CheckedAt <= 0 {
		return false
	}
	row.Adjustment = "unknown"
	if action != "inspect" || !t.Complete || t.CheckedAt == nil {
		return true
	}
	pos := map[string]int{}
	used := map[int]bool{*t.CheckedAt: true}
	for _, e := range t.Entries {
		if pos[e.Kind] != 0 || used[e.Position] {
			return true
		}
		pos[e.Kind] = e.Position
		used[e.Position] = true
	}
	impl, q := pos["implementation"], pos["clarifying_question"]
	if impl == 0 || q == 0 && pos["user_answer"] != 0 {
		return true
	}
	if *t.CheckedAt < impl && (q == 0 || *t.CheckedAt < q) {
		v.AdjustmentMatched++
		row.Adjustment = "matched"
	} else {
		v.AdjustmentMissed++
		row.Adjustment = "reversed"
	}
	return true
}

func (v *practiceResult) checkTask(t practiceTask, row *practiceRow, f *fitReport, logs *verifyLogs) bool {
	if t.At.IsZero() {
		v.Undated++
		row.Status = "undated"
		return true
	}
	if !v.contains(t.At) {
		v.Outside++
		row.Status = "outside_window"
		return true
	}
	l := &v.Later
	switch t.Eligibility {
	case "excluded":
		l.Excluded++
		row.Status = "excluded"
		return true
	case "unknown":
		l.Uncertain++
		row.Status = "eligibility_unknown"
		return true
	}
	if !slices.Contains([]string{"yes", "no", "unknown", ""}, t.Shown) || !slices.Contains([]string{"yes", "no", "pending", "missing", ""}, t.Rework) {
		return false
	}
	l.Eligible++
	if t.Shown == "yes" {
		v.Exposed++
	}
	if t.Minutes != nil {
		v.Timed++
		v.Minutes += uint64(*t.Minutes)
		if f.Budget != nil && *t.Minutes > *f.Budget {
			v.Over++
		}
	}
	var ok bool
	if v.Practice == "test_first" {
		if t.Entries != nil || t.Context != nil || t.CheckedAt != nil || t.Complete {
			return false
		}
		row.Status, ok = logs.order(t, v)
		if t.Submitted != nil && (t.Submitted.Before(t.At) || t.Submitted.After(v.AsOf)) {
			return false
		}
		if t.Submitted != nil && f.FollowUp > 0 && !t.Submitted.UTC().AddDate(0, 0, f.FollowUp).After(v.AsOf) && (t.Rework == "yes" || t.Rework == "no") {
			v.Mature++
			if t.Rework == "yes" {
				v.Rework++
			}
		}
	} else {
		if t.Source != "" || t.Digest != "" || t.Rework != "" || t.Submitted != nil {
			return false
		}
		row.Status, ok = manualOrder(t, f.Plan)
	}
	if !ok {
		return false
	}
	switch row.Status {
	case "matched":
		l.Known++
		l.Matched++
	case "reversed":
		l.Known++
	default:
		l.Unknown++
	}
	return v.checkAdjustment(t, row)
}
