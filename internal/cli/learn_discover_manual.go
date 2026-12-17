package cli

import (
	strict "encoding/json/v2"
	"github.com/spf13/cobra"
)

// A receipt index can cover several subjects in a task. Preserve its row
// numbers for audit, but require agreement before counting one order.
func discoverManual(cmd *cobra.Command, docs []string, c *convergenceReport, o learnOptions) *discoveryReport {
	for _, key := range []string{"log", "source", "project", "thread", "space"} {
		if cmd.Flags().Changed(key) {
			return nil
		}
	}
	if o.focus < 1 || o.focus > len(docs) || o.line <= 0 || o.evidence == "" || o.evidence == "-" || o.revision == "" || c.Sources[o.focus-1].Duplicate != 0 {
		return nil
	}
	raw := readObservation(docs[o.focus-1], methodLimit)
	if methodHash(raw) != c.Sources[o.focus-1].SHA {
		return nil
	}
	plans := observability(raw, o.revision, o.line)
	if plans == nil || len(plans.Plans) != 1 || plans.Plans[0].Mode != "manual_order" {
		return nil
	}
	plan := plans.Plans[0]
	data := readObservation(o.evidence, methodLimit)
	coverage := reviewReceipts(plan, data)
	var idx receiptIndex
	if coverage == nil || strict.Unmarshal(data, &idx, strict.RejectUnknownMembers(true)) != nil {
		return nil
	}
	r := newDiscovery(c, "manual")
	p := discoveryPattern{Practice: plan.Practice, Scope: "same_task_subject"}
	rows := map[int]*discoveryTask{}
	var order []int
	for i, group := range idx.Cases {
		status := "unknown"
		switch coverage.Results[i].Status {
		case "ordered":
			status = "matched"
		case "reversed":
			status = "different"
		}
		row := rows[group.Task]
		if row == nil {
			row = &discoveryTask{Task: len(order) + 1, Order: status}
			rows[group.Task] = row
			order = append(order, group.Task)
		} else if row.Order != status {
			row.Order = "unknown"
		}
		row.Positions = append(row.Positions, i+1)
	}
	for _, k := range order {
		p.add(*rows[k])
	}
	r.Tasks = len(order)
	r.Unclassified = r.Tasks
	r.match(p, o.focus, o.line)
	if len(r.Patterns[0].Anchors) == 0 {
		return nil
	}
	r.Limits = append(r.Limits, "manual_receipt_rows", "no_correction_data")
	return r
}
