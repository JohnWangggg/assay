package cli

import (
	"encoding/json/jsontext"
	"fmt"
	"regexp"
	"strings"
)

// Observations are retained only for this replay. The request index is the
// join key. Dates, prompt text, aliases and skill names stay out of the output.
type practiceOpportunity struct {
	Request  int    `json:"request"`
	Group    string `json:"signal"`
	Order    string `json:"order"`
	Prior    bool   `json:"prior_signal"`
	Prompt   bool   `json:"prompt_hint"`
	Day      string `json:"-"`
	target   string
	Sequence []almaLocation `json:"sequence,omitempty"`
	Reason   string         `json:"reason"`
}
type independentReport struct {
	Status          string                `json:"status"`
	Digest          string                `json:"review_sha256"`
	Screened        int                   `json:"screened"`
	Direct          int                   `json:"direct"`
	ReadOnly        int                   `json:"read_only"`
	Unverified      int                   `json:"unverified"`
	Excluded        int                   `json:"excluded"`
	Exceptions      int                   `json:"exceptions"`
	High            int                   `json:"high_risk"`
	Prompted        int                   `json:"prompted"`
	Independent     int                   `json:"independent"`
	Contrary        int                   `json:"edit_before_test"`
	Unknown         int                   `json:"unknown"`
	Days            int                   `json:"distinct_days"`
	Minimum         int                   `json:"minimum,omitempty"`
	MinimumDays     int                   `json:"minimum_days,omitempty"`
	Internalization string                `json:"internalization"`
	Action          string                `json:"action"`
	Items           []practiceOpportunity `json:"items"`
	Limits          []string              `json:"limitations"`
}

var practiceReminder = regexp.MustCompile(`(?i)\b(tdd|test[- ]first|red[- ]green|failing test|write (?:a |the )?tests? first|before (?:editing|implementing))\b|测试先行|测试驱动|先(?:写|补|跑|运行|做|添加).{0,12}(?:测试|用例)|先复现|先失败|先看红灯`)

func practicePrompt(msg, skill string) bool {
	return strings.Contains(strings.ToLower(msg), skill) || practiceReminder.MatchString(msg)
}

func independentSnapshot(messages []jsontext.Value, o observeOptions, a *almaCoverage, items []practiceOpportunity) *independentReport {
	// The published control uses sample-practice. Other methods need their own outcome detector.
	switch o.skill {
	case "test-driven-development", "test-first", "tdd", "sample-practice":
	default:
		if o.sheet != "" {
			return nil
		}
		return &independentReport{Status: "unsupported_practice", Internalization: "unknown", Action: "keep_support", Items: []practiceOpportunity{}, Limits: []string{"live_go_repair_screen_only"}}
	}
	// Bind labels to every live input row, the project, the observation method
	// and the selected file. Do not digest the hidden archive as task evidence.
	fields := []string{"test-first-v1", o.thread, o.project, o.workspace, o.skill, o.skillFile, fmt.Sprint(a.SkippedCompactedMessages)}
	for _, raw := range messages[a.SkippedCompactedMessages:] {
		fields = append(fields, methodHash(raw))
	}
	return assessIndependent(items, learnHash(fields), o.skillFile != "", o.sheet)
}

func assessIndependent(items []practiceOpportunity, digest string, fileSelected bool, path string) *independentReport {
	r := &independentReport{Status: "needs_review", Digest: digest, Screened: len(items), Internalization: "unknown", Action: "keep_support", Items: []practiceOpportunity{}, Limits: []string{"live_go_repair_screen_only", "human_attestation_required", "no_skill_version_or_injection_inferred", "no_causal_or_retirement_decision"}}
	var sheet *independentSheet
	if path != "" {
		if !fileSelected {
			return nil
		}
		requests := make([]int, len(items))
		for n, v := range items {
			requests[n] = v.Request
		}
		sheet = readIndependentSheet(path, digest, requests)
		if sheet == nil {
			return nil
		}
		r.Minimum, r.MinimumDays = sheet.Minimum, sheet.Days
	}
	days := map[string]bool{}
	targets := map[string]bool{}
	priorAssistance := false
	for n, v := range items {
		switch v.Group {
		case "direct":
			r.Direct++
		case "read_only":
			r.ReadOnly++
		case "unverified":
			r.Unverified++
		}
		var label independentRow
		if sheet != nil {
			label = sheet.Rows[n]
		}
		v.Prior = v.Prior || priorAssistance
		if label.Reminded == "yes" || label.Injected == "yes" {
			priorAssistance = true
		}
		repeated := v.target != "" && targets[v.target]
		if v.target != "" {
			targets[v.target] = true
		}
		switch {
		case label.Eligible == "no":
			v.Reason = "excluded"
			r.Excluded++
		case label.Risk == "high":
			v.Reason = "high_risk"
			r.High++
		case label.Exception == "yes":
			v.Reason = "exception"
			r.Exceptions++
		case v.Group == "direct" || v.Group == "read_only":
			v.Reason = v.Group
			r.Prompted++
		case label.Reminded == "yes" || label.Injected == "yes" || v.Prompt:
			v.Reason = "prompt_or_injection"
			r.Prompted++
		case v.Prior:
			v.Reason = "possible_carryover"
			r.Unknown++
		case v.Group != "unverified" || v.Order == "unknown" || v.Day == "":
			v.Reason = "order_unverified"
			r.Unknown++
		case !fileSelected:
			v.Reason = "read_path_missing"
			r.Unknown++
		case sheet == nil:
			v.Reason = "review_required"
			r.Unknown++
		case label.Eligible != "yes":
			v.Reason = "eligibility_unknown"
			r.Unknown++
		case label.Risk != "ordinary":
			v.Reason = "risk_unknown"
			r.Unknown++
		case label.Exception != "no":
			v.Reason = "exception_unknown"
			r.Unknown++
		case label.Comparable == "no":
			v.Reason = "not_comparable"
			r.Unknown++
		case label.Comparable != "yes":
			v.Reason = "comparability_unknown"
			r.Unknown++
		case label.Reminded != "no":
			v.Reason = "reminder_unknown"
			r.Unknown++
		case label.Injected != "no":
			v.Reason = "injection_unknown"
			r.Unknown++
		case v.Order == "edit_first":
			v.Reason = "edit_before_test"
			r.Contrary++
		case repeated:
			v.Reason = "repeated_target"
			r.Unknown++
		case v.Order == "fail_first":
			v.Reason = "reviewed_unprompted"
			r.Independent++
			days[v.Day] = true
		default:
			v.Reason = "order_unverified"
			r.Unknown++
		}
		if len(r.Items) < 128 {
			r.Items = append(r.Items, v)
		}
	}
	r.Days = len(days)
	switch {
	case len(items) == 0:
		r.Status = "no_opportunity"
	case len(items) > 128:
		r.Status = "too_many_requests"
	case sheet == nil:
	case r.High > 0:
		r.Status = "retain_high_risk"
	case r.Contrary > 0:
		r.Status = "counterexample"
	case r.Unknown > 0:
		r.Status = "incomplete"
	case r.Exceptions > 0:
		r.Status = "check_exceptions"
	case r.Independent >= r.Minimum && r.Days >= r.MinimumDays:
		r.Status = "repeated_observation"
	default:
		r.Status = "insufficient_sample"
	}
	return r
}

func (r independentReport) template() independentSheet {
	s := independentSheet{Version: "v1", Digest: r.Digest, Minimum: 3, Days: 2}
	for _, v := range r.Items {
		s.Rows = append(s.Rows, independentRow{Request: v.Request, Case: fmt.Sprintf("case-%d", v.Request), Eligible: "unknown", Reminded: "unknown", Injected: "unknown", Comparable: "unknown", Risk: "unknown", Exception: "unknown"})
	}
	return s
}

func (r independentReport) text(l learnLanguage) string {
	if r.Status == "unsupported_practice" {
		return l.pick("独立实践复核目前只支持 Go 缺陷修复中的测试先行。此技能仍可核对调用证据。", "Independent practice covers test-first Go repairs only. This skill still has a call review.")
	}
	var b strings.Builder
	line := func(zh, en string, args ...any) { fmt.Fprintf(&b, l.pick(zh, en)+"\n", args...) }
	line("独立实践复核 · Go 修复 · 活动区 %d 项", "Independent practice · Live Go repairs %d", r.Screened)
	line("调用后 %d · 只见文件 %d · 未见直接信号 %d", "After invocation %d · Read only %d · Unverified %d", r.Direct, r.ReadOnly, r.Unverified)
	line("人工核实无提醒且先复现 %d 项 · 跨 %d 天 · 修改在前 %d 项", "Reviewed unprompted sequences %d · Days %d · Edit first %d", r.Independent, r.Days, r.Contrary)
	line("提示或加载线索 %d · 高风险 %d · 例外 %d · 未知 %d · 排除 %d", "Assistance %d · High risk %d · Exceptions %d · Unknown %d · Excluded %d", r.Prompted, r.High, r.Exceptions, r.Unknown, r.Excluded)
	if r.Minimum > 0 {
		line("本次复核条件 · 至少 %d 项，分布在 %d 个 UTC 日期。", "Review thresholds · %d tasks across %d UTC dates.", r.Minimum, r.MinimumDays)
	}
	reasons := map[string][2]string{
		"eligibility_unknown":   {"适用条件未核实", "Eligibility unknown"},
		"risk_unknown":          {"风险未核实", "Risk unknown"},
		"exception_unknown":     {"例外未核实", "Exceptions unknown"},
		"not_comparable":        {"任务不可比", "Tasks differ"},
		"comparability_unknown": {"可比性未核实", "Comparability unknown"},
		"reminder_unknown":      {"人工提醒情况未知", "Human reminders unknown"},
		"injection_unknown":     {"自动注入情况未知", "Automatic injection unknown"},
		"possible_carryover":    {"可能沿用前文提示或技能材料", "Prior context may carry over"},
		"repeated_target":       {"同名测试已出现，不能当作新机会", "Same test name appeared earlier"},
		"prompt_or_injection":   {"发现提醒或自动注入线索", "Prompt or injection indicated"},
		"order_unverified":      {"缺少可核验的完整顺序", "Order not verified"},
		"read_path_missing":     {"未提供手册路径", "Guide path missing"},
		"review_required":       {"需核对适用性、提醒与可比性", "Review scope, reminders and comparability"},
		"edit_before_test":      {"先修改后通过，未见相应的失败复现", "Edit and pass without a verified prior failure"},
		"exception":             {"请复核例外", "Check exception"},
		"high_risk":             {"高风险，保留检查", "High risk, retain checks"},
	}
	shown := 0
	for _, v := range r.Items {
		if reason, ok := reasons[v.Reason]; ok {
			if shown == 3 {
				line("更多请求见 JSON 明细。", "More requests in JSON.")
				break
			}
			line("请求 %d · %s", "Request %d · %s", v.Request, l.pick(reason[0], reason[1]))
			shown++
		}
	}
	switch r.Status {
	case "no_opportunity":
		line("未识别可比修复请求，无法判断独立实践。", "No qualifying repair requests detected.")
	case "too_many_requests":
		line("超过 128 个请求，本次不接受抽样标注。", "More than 128 requests. Partial labels refused.")
	case "retain_high_risk":
		line("存在高风险任务，保留现有提醒和检查。", "High-risk task present. Preserve reminders and checks.")
	case "counterexample":
		line("有修改在前的反例，请核对原始顺序。", "Counterexample found. Review the recorded order.")
	case "check_exceptions":
		line("请先核对例外是否合理。", "Review exceptions before generalizing.")
	case "repeated_observation":
		line("样本内多次观察到无提醒实践，仍需独立复核。", "Repeated unprompted practice in this sample. Review independently.")
	case "insufficient_sample":
		line("样本数或天数不足，继续观察。", "Too few cases or days. Keep observing.")
	default:
		line("请核实提醒、上下文沿用、自动注入及任务可比性。", "Review prompting, prior context, injection and comparability.")
	}
	line("是否内化仍未知。未更改任何技能。", "Internalization unknown. No skills changed.")
	return strings.TrimSpace(b.String())
}
