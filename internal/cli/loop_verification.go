package cli

import "regexp"

var completion = regexp.MustCompile(`(?i)^(?:done|completed|finished|task completed|implementation complete|已(?:经)?完成(?:了)?|完成了|已实现)[.!。！]*$`)

type verificationItem struct {
	Request almaLocation  `json:"request"`
	Check   *almaLocation `json:"check,omitempty"`
	Claim   *almaLocation `json:"claim,omitempty"`
	Order   string        `json:"order"`
}

type verificationReport struct {
	Practice  string             `json:"practice"`
	Tasks     int                `json:"tasks"`
	Claims    int                `json:"claims"`
	Verified  int                `json:"verified"`
	Unknown   int                `json:"unknown"`
	Unclaimed int                `json:"unclaimed"`
	Truncated bool               `json:"truncated"`
	Items     []verificationItem `json:"items,omitempty"`

	method  *methodObservation
	current verificationItem
	fresh   *almaLocation
	blocked bool
}

// One first claim per user task. A later run cannot repair a premature claim.
func (v *verificationReport) complete(loc almaLocation) {
	if v.current.Request.Message == 0 || v.current.Claim != nil {
		return
	}
	v.method.event("completion", loc)
	v.current.Claim = &loc
	v.current.Check = v.fresh
}

func (v *verificationReport) tool(e almaEvent) {
	v.method.tool(e)
	switch e.Status {
	case "passed":
		v.fresh = &e.almaLocation
	case "failed", "changed":
		v.fresh = nil
	case "read_only":
	default:
		v.blocked = true
	}
}

func (v *verificationReport) close() {
	v.method.finish(v.blocked)
	item := v.current
	// A later part can reveal a concurrent call spanning the claim.
	if v.blocked {
		item.Check = nil
	}
	v.current, v.fresh, v.blocked = verificationItem{}, nil, false
	if item.Request.Message == 0 {
		return
	}
	v.Tasks++
	if item.Claim == nil {
		item.Order = "unclaimed"
		v.Unclaimed++
	} else {
		v.Claims++
		if item.Check == nil {
			item.Order = "unknown"
			v.Unknown++
		} else {
			item.Order = "verified_before_claim"
			v.Verified++
		}
	}
	if len(v.Items) < reviewLimit {
		v.Items = append(v.Items, item)
	} else {
		v.Truncated = true
	}
}
