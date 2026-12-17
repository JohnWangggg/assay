package cli

import "strings"

type methodItem struct {
	methodOrder
	BeforeLocation *almaLocation `json:"before_location,omitempty"`
	AfterLocation  *almaLocation `json:"after_location,omitempty"`
	Task           int           `json:"task"`
	Request        int           `json:"request_message"`
	Order          string        `json:"order"`
	Reason         string        `json:"reason"`
}

type methodObservation struct {
	ReviewDigest string       `json:"review_digest"`
	Scope        string       `json:"scope"`
	Before       string       `json:"before"`
	After        string       `json:"after"`
	Tasks        int          `json:"tasks"`
	InScope      int          `json:"in_scope"`
	OutOfScope   int          `json:"out_of_scope"`
	ScopeUnknown int          `json:"scope_unknown"`
	Observable   int          `json:"observable"`
	Observed     int          `json:"observed"`
	Reversed     int          `json:"reversed"`
	Unknown      int          `json:"unknown"`
	Truncated    bool         `json:"truncated"`
	Items        []methodItem `json:"items,omitempty"`

	current methodItem
	events  int
	blocked bool
}

func readMethodObservation(o observeOptions, remaining *int64) *methodObservation {
	if len(o.rules) != 1 || len(o.methodSources) != 1 || o.rules[0] == "-" || o.methodSources[0] == "-" {
		return nil
	}
	data := readObservation(o.rules[0], min(*remaining, methodLimit))
	*remaining -= int64(len(data))
	source := readObservation(o.methodSources[0], min(*remaining, methodLimit))
	*remaining -= int64(len(source))
	r, ok := checkedMethodRule(data, source)
	if !ok {
		return nil
	}
	return &methodObservation{ReviewDigest: r.ReviewDigest, Scope: r.Scope, Before: r.Before, After: r.After}
}

func (m *methodObservation) begin(text string, request int, overlaps bool) {
	if m == nil {
		return
	}
	m.current = methodItem{Task: m.Tasks + 1, Request: request}
	m.events, m.blocked = 0, overlaps
	if m.Scope == "fix_request" && !independentFix(text) {
		if reviewReason(text) != "" {
			m.current.Order, m.current.Reason = "unknown", "ambiguous_request"
		} else {
			m.current.Order, m.current.Reason = "out_of_scope", "not_fix_request"
		}
	}
}

// Count recognized events within the task, independently of the summary cap.
func (m *methodObservation) event(kind string, loc almaLocation) {
	if m == nil || m.current.Request == 0 || m.current.Order != "" {
		return
	}
	m.events++
	m.current.add(m.Before, m.After, kind, m.events)
	if m.current.Before == m.events {
		m.current.BeforeLocation = &loc
	}
	if m.current.After == m.events {
		m.current.AfterLocation = &loc
	}
}

func (m *methodObservation) tool(e almaEvent) {
	if m == nil {
		return
	}
	switch e.Status {
	case "passed":
		m.event("check_passed", e.almaLocation)
	case "failed":
		// A successful Go summary alone conflicts with the failing exit.
		// A mixed package run can legitimately contain both ok and FAIL.
		if strings.HasPrefix(e.command, "go test") && !strings.Contains(e.output, "FAIL") &&
			(e.output == "PASS" || strings.HasPrefix(e.output, "ok ") || strings.HasPrefix(e.output, "ok\t")) {
			m.blocked = true
			return
		}
		m.event("check_failed", e.almaLocation)
	case "changed":
		kind := "change"
		switch {
		case strings.HasSuffix(e.path, "_test.go"):
			kind = "go_test_edit"
		case strings.HasSuffix(e.path, ".go"):
			kind = "go_non_test_edit"
		}
		m.event(kind, e.almaLocation)
	}
}

func (m *methodObservation) finish(blocked bool) {
	if m == nil || m.current.Request == 0 {
		return
	}
	item := m.current
	m.current = methodItem{}
	m.Tasks++
	switch item.Order {
	case "out_of_scope":
		m.OutOfScope++
	case "unknown":
		m.ScopeUnknown++
	default:
		m.InScope++
		item.Order, item.Reason = item.result()
		if blocked || m.blocked {
			item.Order, item.Reason = "unknown", "excluded_or_overlapping_tool"
		}
	}
	switch item.Order {
	case "observed":
		m.Observed++
		m.Observable++
	case "reversed":
		m.Reversed++
		m.Observable++
	case "unknown":
		m.Unknown++
	}
	if len(m.Items) < reviewLimit {
		m.Items = append(m.Items, item)
	} else {
		m.Truncated = true
	}
}
