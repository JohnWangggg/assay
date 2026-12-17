package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestLearnVerifyOutcomes(t *testing.T) {
	var b loopRecord
	if json.Unmarshal([]byte(loopTemplate), &b) != nil {
		t.Fatal("bad template")
	}
	b.Baseline = loopWindow{"2025-12-01", "2025-12-14"}
	b.Trial = loopWindow{}
	b.Tasks = []loopTask{{ID: "a", Phase: "baseline", Eligibility: "eligible", Shown: new("no"), Failure: new("yes"), Rework: new("yes")}, {ID: "b", Phase: "baseline", Eligibility: "eligible", Shown: new("no"), Failure: new("no"), Rework: new("no")}}
	data, _ := json.Marshal(b)
	r := &learnReport{baselineData: data, Review: &fitReport{Minimum: 2, Budget: new(uint32(5)), FollowUp: 7, Reduction: 25, Plan: practicePlan{Practice: "test_first"}, Baseline: fitCounts{Eligible: 2, Known: 2, Matched: 1}}}
	project := t.TempDir()
	body := observationForProject(t, sourceOMP, project)
	start := sourceTime(sourceRequestTime).Add(-time.Hour)
	e := learnEvent{At: start, Action: "try", Days: 4, Snapshot: learnSnapshot{Version: "v"}}
	s := practiceSheet{Version: "v1", Start: start, Review: "v", Event: 1, AsOf: start.AddDate(0, 0, 14)}
	var o verifyOptions
	o.project = project
	for _, id := range []string{"third", "fourth"} {
		log := strings.Replace(body, `"id":"demo"`, `"id":"`+id+`"`, 1)
		o.logs = append(o.logs, loopInput(t, log))
		s.Tasks = append(s.Tasks, practiceTask{ID: id, At: sourceTime(sourceRequestTime), Source: "omp", Digest: methodHash([]byte(log)), Shown: "yes", Eligibility: "eligible", Minutes: new(uint32(5)), Rework: "no", Submitted: new(start.Add(2 * time.Hour))})
	}
	checkOutcomes(t, o, r, s, e)
	checkVerifyCLI(t, o, s, b, data, start)
}

func checkOutcomes(t *testing.T, o verifyOptions, r *learnReport, s practiceSheet, e learnEvent) {
	for _, name := range []string{"complete", "early", "no-submission", "mature-boundary", "pending", "unshown", "cost", "missing", "harm", "stopped", "future", "no-tasks"} {
		q := s
		q.Tasks = append([]practiceTask{}, s.Tasks...)
		events := []learnEvent{e}
		opts := o
		want := "insufficient_evidence"
		switch name {
		case "complete":
			want = "observed_threshold"
		case "early":
			q.AsOf = q.Tasks[0].Submitted.AddDate(0, 0, 7).Add(-time.Nanosecond)
		case "no-submission":
			q.Tasks[0].Submitted = nil
		case "mature-boundary":
			q.AsOf = q.Tasks[0].Submitted.AddDate(0, 0, 7)
			want = "observed_threshold"
		case "pending":
			q.Tasks[1].Rework = "pending"
		case "unshown":
			q.Tasks[0].Shown = "no"
		case "cost":
			q.Tasks[0].Minutes = new(uint32(6))
			want = "criteria_not_met"
		case "missing":
			q.Tasks[0].Minutes = nil
		case "harm":
			events = append(events, learnEvent{Action: "feedback", Reason: "harm", At: e.At.Add(time.Hour), Minutes: new(uint32(0))})
			want = "criteria_not_met"
		case "stopped":
			events = append(events, learnEvent{Action: "undo", At: e.At.AddDate(0, 0, 2)})
		case "future":
			events = append(events, learnEvent{Action: "undo", At: q.AsOf.Add(time.Hour)})
			want = "observed_threshold"
		case "no-tasks":
			q.Tasks = []practiceTask{}
			opts.logs = nil
		}
		v := opts.compare(r, q, events)
		if v == nil || v.Benefit != want {
			t.Fatal(name, v)
		}
		if name == "complete" && (v.Reduction == nil || *v.Reduction != 50 || v.Behavior != "more_matches" || v.Minutes != 10 || v.Mature != 2) {
			t.Fatal("wrong comparison")
		}
		if name == "early" && (v.Mature != 0 || v.Worst == nil || *v.Worst != 2 || v.Behavior != "more_matches") {
			t.Fatal("immature outcome counted or behavior lost")
		}
		if name == "stopped" && (!v.Interrupted || v.Reduction != nil) {
			t.Fatal("counted interrupted trial")
		}
	}
}

func checkVerifyCLI(t *testing.T, o verifyOptions, s practiceSheet, b loopRecord, data []byte, start time.Time) {
	home := t.TempDir()
	t.Setenv("ASSAY_HOME", home)
	p := observability(readObservation(learnGuide, methodLimit), b.Revision, 17).Plans[0]
	profile, _ := json.Marshal(fitInput{Version: "v1", Plan: p.Digest, Evidence: methodHash(data), SourceRef: b.Source, Relevance: "relevant", Compatibility: "compatible", Minimum: 2, Budget: new(uint32(5)), Estimate: new(uint32(2)), FollowUp: b.FollowUp, Metric: "same_defect_rework", Reduction: 25})
	opt := learnOptions{focus: 1, line: 17, revision: b.Revision, profile: loopInput(t, string(profile)), evidence: loopInput(t, string(data))}
	r := opt.run([]string{learnGuide})
	if r == nil || r.Review.Decision != "experiment" {
		t.Fatal("expected trial")
	}
	c := learnChanges{track: "private-review"}
	v := c.record(home, r, start)
	c.decision, c.reason, c.days, c.expect = "try", "test", 4, v.Expect
	if c.record(home, r, start) == nil {
		t.Fatal("trial refused")
	}
	s.Track, s.Review = v.ID, v.Version
	body, _ := json.Marshal(s)
	args := []string{"learn", "--json", learnGuide, "--line", "17", "--revision", b.Revision, "--profile", opt.profile, "--evidence", opt.evidence, "--track", c.track, "--verify", "--observations", loopInput(t, string(body)), "--project", o.project, "--log", o.logs[0], "--log", o.logs[1]}
	if got := verifyRun(t, args...); got.Benefit != "observed_threshold" || got.Later.Matched != 2 {
		t.Fatal("end to end score")
	}
	trackingRefuse(t, args[:len(args)-2]...)
	args[len(args)-5] = t.TempDir()
	trackingRefuse(t, args...)
}

func TestLearnVerifyLogOrder(t *testing.T) {
	at := sourceTime(sourceRequestTime)
	project := t.TempDir()
	omp := observationForProject(t, sourceOMP, project)
	lines := strings.Split(observationForProject(t, observeDemo, project), "\n")
	for i, s := range lines {
		lines[i] = `{"timestamp":"` + at.Add(time.Duration(i)*time.Second).Format(time.RFC3339) + `",` + s[1:]
	}
	native := strings.Join(lines, "\n")
	for _, tc := range []struct{ source, body, want string }{
		{"omp", omp, "matched"},
		{"omp", strings.Replace(omp, `"parentId":"b"`, `"parentId":"u"`, 1), "reversed"},
		{"claude-code", native, "matched"},
		{"claude-code", strings.Replace(native, `"timestamp":"2026-01-02T03:04:07Z",`, "", 1), "unknown"},
	} {
		task := practiceTask{At: at, Source: tc.source, Digest: methodHash([]byte(tc.body))}
		path := loopInput(t, tc.body)
		v := &practiceResult{Start: at.Add(-time.Second), AsOf: at.Add(time.Hour)}
		read := func() verifyLogs {
			return verifyLogs{paths: []string{path, path}, project: project, remaining: 1 << 20, seen: map[string]bool{}}
		}
		logs := read()
		if got, ok := logs.order(task, v); !ok || got != tc.want {
			t.Fatal(tc.source, tc.want, got, ok)
		}
		if _, ok := logs.order(task, v); ok {
			t.Fatal("duplicate session counted")
		}
		logs = read()
		v.End = new(at.Add(6 * time.Second))
		if got, ok := logs.order(task, v); !ok || got != "unknown" {
			t.Fatal("late action counted")
		}
		logs = read()
		task.Digest = learnHash("changed")
		if _, ok := logs.order(task, v); ok {
			t.Fatal("wrong digest accepted")
		}
	}
}
