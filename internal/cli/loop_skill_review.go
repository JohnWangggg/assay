package cli

import (
	strict "encoding/json/v2"
	"strings"
	"time"
)

// A tool returning a skill, a reader returning file content and a change in
// behavior are different observations. Nothing here feeds the scoring path.
type skillReview struct {
	Live         skillSection  `json:"live"`
	Archived     *skillSection `json:"archived,omitempty"`
	FileSelected bool          `json:"file_selected"`
	Causality    string        `json:"causality"`
	Limits       []string      `json:"limitations"`
}
type skillOrders struct {
	Repairs   int `json:"repairs"`
	FailFirst int `json:"fail_edit_pass"`
	EditFirst int `json:"edit_pass"`
	Unknown   int `json:"unknown"`
}

type skillSection struct {
	opportunities []practiceOpportunity
	After         skillOrders `json:"after_invocation"`
	ReadOnly      skillOrders `json:"read_only"`
	NoInvocation  skillOrders `json:"no_visible_invocation"`
	Unassigned    skillOrders `json:"unassigned"`
	Calls         int         `json:"visible_skill_calls"`
	Reads         int         `json:"visible_reads"`
	Invoked       int         `json:"invoked"`
	Attempts      int         `json:"unconfirmed_calls"`
	FileReads     int         `json:"file_reads"`
	Mentions      int         `json:"path_mentions"`
	Cache         int         `json:"cache_mentions"`
	ReadAttempts  int         `json:"unconfirmed_reads"`
	Tasks         int         `json:"tasks_with_invocation"`
	Followed      int         `json:"followed_by_action"`
	Before        int         `json:"action_before_invocation"`
	Incomplete    int         `json:"unresolved_order"`
	Truncated     bool        `json:"truncated"`
	Items         []skillItem `json:"items"`
}
type skillItem struct {
	Signal   string         `json:"signal"`
	At       almaLocation   `json:"at"`
	Request  *almaLocation  `json:"request,omitempty"`
	Action   *almaLocation  `json:"action,omitempty"`
	Kind     string         `json:"action_kind,omitempty"`
	Reason   string         `json:"reason,omitempty"`
	Barrier  *almaLocation  `json:"barrier,omitempty"`
	Relation string         `json:"relation"`
	Sequence []almaLocation `json:"sequence,omitempty"`
}

func validSkillReview(o observeOptions) bool {
	if o.skill == "" {
		return o.skillFile == ""
	}
	if o.source != "alma" || !o.episodes || !guideSlug(o.skill) || len(o.rules)+len(o.methodSources)+len(o.contexts) > 0 || o.report != "" || o.gap != "" {
		return false
	}
	f := o.skillFile
	return f == "" || (isCrossAbs(f) && cleanAlmaPath(f) && crossBase(f) == "SKILL.md" && crossBase(crossDir(f)) == o.skill)
}

func reviewSkills(rows []almaRow, o observeOptions, skip int) *skillReview {
	r := &skillReview{FileSelected: o.skillFile != "", Causality: "unknown", Limits: []string{"explicit_tools_only", "invocation_is_thread_scoped", "file_read_is_not_invocation", "project_actions_are_temporal_only", "no_injection_or_benefit_inferred", "excluded_from_scores"}}
	r.Live = scanSkillSection(rows[skip:], skip, o)
	if o.archive {
		a := scanSkillSection(rows[:skip], 0, o)
		r.Archived = &a
	}
	return r
}

// Only the first returned invocation within one request may get an action.
// All further signals are still counted. The same action cannot supply two
// apparent opportunities. Unknown activity invalidates the sequence.
type skillTask struct {
	opportunity *practiceOpportunity
	request     *almaLocation
	signal      *skillItem
	read        *skillItem
	action      *almaLocation
	kind        string
	repair      bool
	reason      string
	barrier     *almaLocation
	screen      logScreen
	positions   []almaLocation
}

func (t *skillTask) block(reason string, loc almaLocation) {
	if t.reason == "" {
		t.reason = reason
		t.barrier = &loc
	}
}

func (t *skillTask) finish(s *skillSection) {
	if t.repair {
		defer t.countRepair(s)
	}
	if t.signal == nil {
		return
	}
	i := t.signal
	switch {
	case t.reason != "" || t.action == nil:
		s.Incomplete++
		i.Relation = "unknown"
		i.Reason = t.reason
		i.Barrier = t.barrier
		if i.Reason == "" {
			i.Reason = "no_project_action"
		}
	case t.action.Message < i.At.Message || t.action.Message == i.At.Message && t.action.Part < i.At.Part:
		s.Before++
		i.Relation = "action_first"
		i.Action = t.action
		i.Kind = t.kind
	default:
		s.Followed++
		i.Relation = "action_after"
		i.Action = t.action
		i.Kind = t.kind
	}
}

func (t *skillTask) countRepair(s *skillSection) {
	group := &s.Unassigned
	var i *skillItem
	switch {
	case t.reason != "" || t.action == nil:
	case t.signal != nil:
		if t.signal.Relation == "action_after" {
			group = &s.After
			i = t.signal
		}
	case t.read != nil:
		r, a := t.read.At, t.action
		if r.Message < a.Message || r.Message == a.Message && r.Part < a.Part {
			group = &s.ReadOnly
			i = t.read
		}
	default:
		group = &s.NoInvocation
	}
	group.Repairs++
	var c observation
	if group != &s.Unassigned {
		c = t.screen.finish()
	}
	if v := t.opportunity; v != nil {
		v.Order = "unknown"
		v.Group = "unassigned"
		switch group {
		case &s.After:
			v.Group = "direct"
		case &s.ReadOnly:
			v.Group = "read_only"
		case &s.NoInvocation:
			v.Group = "unverified"
		}
		if group != &s.Unassigned {
			v.Order = c.Order
			if m := testCommand.FindStringSubmatch(t.screen.command); m != nil {
				v.target = methodHash([]byte(m[1]))
			}
			for n := 0; n < len(c.Evidence); n += 2 {
				v.Sequence = append(v.Sequence, t.positions[c.Evidence[n]-1])
			}
		}
		s.opportunities = append(s.opportunities, *v)
	}
	if group == &s.Unassigned {
		group.Unknown++
		return
	}
	switch c.Order {
	case "fail_first":
		group.FailFirst++
	case "edit_first":
		group.EditFirst++
	default:
		group.Unknown++
		return
	}
	if i == nil && group == &s.NoInvocation {
		if len(s.Items) >= reviewLimit {
			s.Truncated = true
			return
		}
		s.Items = append(s.Items, skillItem{Signal: "none_observed", At: *t.request, Request: t.request, Action: t.action, Kind: t.kind, Relation: "no_visible_invocation"})
		i = &s.Items[len(s.Items)-1]
	}
	if i != nil {
		for n := 0; n < len(c.Evidence); n += 2 {
			i.Sequence = append(i.Sequence, t.positions[c.Evidence[n]-1])
		}
	}
}

func (t *skillTask) observe(e almaEvent) {
	if t.request == nil {
		return
	}
	switch e.Status {
	case "read_only":
		return
	case "changed", "passed", "failed":
		if t.action == nil {
			t.action = &e.almaLocation
			t.kind = e.Status
		}
	default:
		reason := "unverified_tool"
		if e.Status == "outside_project" {
			reason = "outside_project"
		}
		t.block(reason, e.almaLocation)
		return
	}
	if !t.repair {
		return
	}
	t.positions = append(t.positions, e.almaLocation)
	index := len(t.positions)
	t.screen.useLine = index
	if e.Status == "changed" {
		if !strings.HasSuffix(e.path, ".go") {
			t.screen.ambiguous = true
			return
		}
		t.screen.recordEdit(e.path, index)
	} else {
		t.screen.recordTest(e.command, e.output, e.Status == "failed", index)
	}
}

func scanSkillSection(rows []almaRow, offset int, o observeOptions) skillSection {
	s := skillSection{Items: make([]skillItem, 0, reviewLimit)}
	var task skillTask
	var lastEnd int64
	var exposed bool
	closeTask := func() { task.finish(&s); task = skillTask{} }
	for n, row := range rows {
		line := offset + n + 1
		if row.Metadata.Indicator || row.Metadata.Steering || row.Depth == nil || *row.Depth != line-1 {
			closeTask()
			continue
		}
		user := row.Message.Role == "user"
		if user {
			closeTask()
		}
		var text []string
		var request *almaLocation
		for j, raw := range row.Message.Parts {
			loc := almaLocation{line, j + 1}
			var p almaPart
			if strict.Unmarshal(raw, &p) != nil {
				task.block("invalid_receipt", loc)
				continue
			}
			tool := strings.HasPrefix(p.Type, "tool-")
			if p.Hidden || p.Visible != nil && !*p.Visible || p.Truncated && !tool {
				if tool || p.Type == "text" {
					task.block("invalid_receipt", loc)
				}
				continue
			}

			if p.Type == "text" && p.Text != nil {
				msg := strings.TrimSpace(*p.Text)
				if msg == "" {
					continue
				}
				if user {
					if request == nil {
						request = &loc
					}
					text = append(text, msg)
				} else if receiptClaim(msg) || completion.MatchString(msg) || claim.MatchString(msg) || len(msg) >= 512 && strings.Contains(msg, "\n\n") {
					closeTask()
				}
				continue
			}
			if user || !tool {
				continue
			}
			if p.Type == "tool-Skill" {
				s.Calls++
			}
			if p.Type == "tool-Read" {
				s.Reads++
			}
			if !skillIntact(raw) || (p.Output.Kind() == '{' && !skillIntact(p.Output)) || (p.Input.Kind() == '{' && !skillIntact(p.Input)) {
				p.Truncated = true
			}
			start, end, ok := receiptTime(p, row.Timestamp)
			if !ok {
				task.block("invalid_receipt", loc)
			} else if start < lastEnd {
				task.block("overlap", loc)
			}
			lastEnd = max(lastEnd, end)
			sig := skillSignal(p, o.skill, o.skillFile, o.workspace)
			if sig != "" {
				exposed = true
			}
			if sig == "" {
				if ok {
					task.observe(p.event(loc, o.project, o.workspace, end-start))
					if task.opportunity != nil && task.screen.green != 0 && task.opportunity.Day == "" {
						task.opportunity.Day = time.UnixMilli(end).UTC().Format(time.DateOnly)
					}
				}
				continue
			}
			item := &skillItem{At: loc, Signal: sig, Request: task.request, Relation: "unconfirmed"}
			if len(s.Items) < reviewLimit {
				s.Items = append(s.Items, *item)
				item = &s.Items[len(s.Items)-1]
			} else {
				s.Truncated = true
			}
			switch sig {
			case "path_mention", "cache_mention":
				if sig == "path_mention" {
					s.Mentions++
				} else {
					s.Cache++
				}
				item.Relation = "mention_only"
				task.block("unverified_tool", loc)
			case "invoked":
				s.Invoked++
				switch {
				case task.request == nil:
					item.Relation = "unscoped"
				case task.signal != nil:
					item.Relation = "repeat"
				default:
					task.signal = item
					s.Tasks++
				}
			case "read":
				if task.request != nil && task.read == nil {
					task.read = item
				}
				s.FileReads++
				item.Relation = "read_only"
			case "attempt":
				s.Attempts++
				task.block("invalid_receipt", loc)
			case "read_attempt":
				s.ReadAttempts++
				task.block("invalid_receipt", loc)
			}
		}
		if user {
			msg := strings.Join(text, "\n")
			prior := exposed
			prompt := o.independent && practicePrompt(msg, o.skill)
			if prompt {
				exposed = true
			}
			if msg != "" && !strings.HasPrefix(msg, "<system-reminder>") && !approval.MatchString(msg) && !correction.MatchString(msg) && !recurrence.MatchString(msg) {
				task.request = request
				task.repair = independentFix(msg)
				if o.independent && task.repair {
					task.opportunity = &practiceOpportunity{Request: line, Prior: prior, Prompt: prompt}
				}
				task.screen.c.Request = line
				if lastEnd > row.Timestamp.UnixMilli() {
					task.block("overlap", *request)
				}
			}
		}
	}
	closeTask()
	return s
}
