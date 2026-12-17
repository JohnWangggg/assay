package cli

// Positions are one-based. Freeze the first pair, but allow a fresh check
// to replace stale proof before the second event occurs.
type methodOrder struct {
	Before int `json:"before_event,omitempty"`
	After  int `json:"after_event,omitempty"`
	stale  bool
}

func methodEventMatches(want, event string) bool {
	return want == event || want == "change" && (event == "go_test_edit" || event == "go_non_test_edit")
}

func (o *methodOrder) add(before, after, event string, position int) {
	if o.Before == 0 && methodEventMatches(before, event) {
		o.Before = position
	}
	if o.After == 0 && methodEventMatches(after, event) {
		o.After = position
	}
	if before == "check_passed" && o.After == 0 && o.Before != 0 {
		switch {
		case methodEventMatches("change", event), event == "check_failed", event == "correction":
			o.stale = true
		case event == "check_passed":
			if o.stale {
				o.Before, o.stale = position, false
			}
		}
	}
}

func (o methodOrder) result() (string, string) {
	switch {
	case o.Before == 0 && o.After == 0:
		return "unknown", "missing_both"
	case o.Before == 0:
		return "unknown", "missing_before"
	case o.After == 0:
		return "unknown", "missing_after"
	case o.stale:
		return "unknown", "stale_check"
	case o.Before == o.After:
		return "unknown", "ambiguous_order"
	case o.Before < o.After:
		return "observed", "before_first"
	default:
		return "reversed", "after_first"
	}
}
