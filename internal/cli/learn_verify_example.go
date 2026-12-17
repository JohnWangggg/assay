package cli

import (
	"time"

	"github.com/johnwangggg/assay/docs/examples"
)

// Replay the same assessment and scoring code without opening a local journal.
func verifyExample() *practiceResult {
	read := func(path string, _ int64) []byte { data, _ := examples.Learn.ReadFile(path); return data }
	src := read("observability-guide.md", methodLimit)
	opts := learnOptions{focus: 1, line: 5, revision: "demo-1", profile: "learn-trial-profile.json", evidence: "learn-trial-receipts.json"}
	c := comparePracticeSources([][]byte{src}, []string{"single"}, nil)
	if c == nil {
		return nil
	}
	report := opts.assess(&learnReport{Comparison: c}, src, read)
	if report == nil {
		return nil
	}
	e := learnEvent{Action: "modify", Adjustment: "change-order", Reason: "local-fit", At: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Snapshot: snapshotFor(report)}
	sheet := practiceSheet{Version: "v1", Event: 1, Review: e.Snapshot.Version, Start: e.At, AsOf: e.At.AddDate(0, 0, 12)}
	for i, id := range []string{"third", "fourth", "fifth"} {
		task := practiceTask{ID: id, At: e.At.AddDate(0, 0, i+1), Eligibility: "eligible", Shown: "yes", Context: &fitQuestion{Material: "yes", Answer: "local_source", Permission: "not_needed"}}
		if i < 2 {
			task.Entries = []manualReceipt{{"clarifying_question", 2}, {"user_answer", 4}, {"implementation", 5}}
			task.Complete = true
			task.CheckedAt = new(1 + 2*i)
			task.Minutes = new(uint32(2 + 4*i))
		}
		sheet.Tasks = append(sheet.Tasks, task)
	}
	v := (verifyOptions{}).compare(report, sheet, []learnEvent{e})
	if v != nil {
		v.Demo = true
	}
	return v
}
