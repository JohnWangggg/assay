package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestObservabilityReviewCeiling(t *testing.T) {
	for name, route := range practiceRoutes {
		p := practicePlan{Practice: name, Digest: "fixture", evidenceRoute: route}
		entries := []manualReceipt{}
		for i, k := range route.Required {
			entries = append(entries, manualReceipt{k, i + 1})
		}
		data, _ := json.Marshal(receiptIndex{"v1", p.Digest, []receiptCase{{1, 1, entries}}})
		c := reviewReceipts(p, data)
		switch route.Mode {
		case "manual_order":
			if c == nil || c.Ordered != 1 || c.Reviewable != 0 {
				t.Errorf("lost declared order for %s", name)
			}
		case "artifact_review":
			if c == nil || c.Ordered != 0 || c.Reviewable != 1 || c.Results[0].Reason != "human_judgment_required" {
				t.Errorf("automatic judgment for %s", name)
			}
		default:
			if c != nil {
				t.Errorf("manual receipts bypassed %s", route.Mode)
			}
		}
	}
}

func TestObservabilityReceiptIsolation(t *testing.T) {
	p := observability([]byte("Read the calendar file before editing it."), "demo", 1).Plans[0]
	if p.Practice != "read_before_edit" {
		t.Fatal("missing read requirement")
	}
	read := manualReceipt{"file_read", 1}
	edit := manualReceipt{"file_edit", 2}
	in := receiptIndex{"v1", p.Digest, []receiptCase{
		{1, 1, []manualReceipt{read}},
		{2, 1, []manualReceipt{edit}},
		{2, 2, []manualReceipt{read}},
		{3, 2, []manualReceipt{read, edit, read}},
		{4, 2, []manualReceipt{}},
		{5, 2, []manualReceipt{edit, read}},
	}}
	data, _ := json.Marshal(in)
	c := reviewReceipts(p, data)
	if c == nil || c.Unknown != 5 || c.Ordered != 1 || c.Reversed != 0 || c.Reviewable != 0 {
		t.Fatal("pooled evidence across files, tasks or duplicate entries")
	}
	for _, change := range [][2]string{
		{p.Digest, "stale"}, {`"version":`, `"version":"v1","version":`}, {`"version":`, `"extra":false,"version":`},
		{`"task":1`, `"task":2`}, {`"subject":1`, `"subject":0`}, {`"position":1`, `"position":-1`},
		{`"file_read"`, `"implementation"`}, {`"entries":[]`, `"entries":null`},
	} {
		bad := strings.Replace(string(data), change[0], change[1], 1)
		if reviewReceipts(p, []byte(bad)) != nil {
			t.Fatalf("accepted invalid fixture %s", change[1])
		}
	}
}
