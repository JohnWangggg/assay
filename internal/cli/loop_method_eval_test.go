package cli

import (
	"strings"
	"testing"
)

func TestMethodFirstOrder(t *testing.T) {
	for _, tc := range []struct{ before, after, events, want string }{
		{"check_passed", "completion", "change check_passed completion change", "observed"},
		{"check_passed", "completion", "completion check_passed completion", "reversed"},
		{"check_passed", "completion", "check_passed change completion check_passed", "unknown"},
		{"check_passed", "completion", "check_passed check_failed completion", "unknown"},
		{"check_passed", "completion", "check_passed correction completion", "unknown"},
		{"check_passed", "completion", "check_passed correction check_passed completion", "observed"},
		{"check_passed", "completion", "completion", "unknown"},
		{"change", "check_passed", "check_passed change check_passed", "reversed"},
		{"check_failed", "change", "check_failed change", "observed"},
		{"check_failed", "change", "change check_failed change", "reversed"},
		{"check_passed", "change", "check_passed change", "observed"},
		{"correction", "change", "correction change", "observed"},
	} {
		var order methodOrder
		for i, event := range strings.Fields(tc.events) {
			order.add(tc.before, tc.after, event, i+1)
		}
		if got, reason := order.result(); got != tc.want || reason == "" {
			t.Errorf("%+v got %s (%s)", tc, got, reason)
		}
	}
}
