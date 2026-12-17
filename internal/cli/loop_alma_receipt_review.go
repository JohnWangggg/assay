package cli

import (
	strict "encoding/json/v2"
	"regexp"
	"strings"
	"time"
)

// Deliberately narrow. A heading is a review lead, never a strict claim.
var reportOpening = regexp.MustCompile(`(?i)^(?:(?:(?:assay |memory collider )?v[0-9.]+\s*)?第\s*[0-9一二三四五六七八九十百]+\s*(?:轮|个开发快照)\s*(?:已)?完成了?|已完成(?:本次)?(?:修改|修复|实现)|(?:task|implementation|fix) (?:is )?(?:complete|completed|finished)|implemented it)(?:[。.!！,，:：]|\s+·\s+|$)`)
var qualifiedOpening = regexp.MustCompile(`(?i)[?？]|尚未|未完成|没完成|未通过|未验证|失败|仍在|如果|计划|可能|假设|示例|假如|\b(if|not|failed|example|pending|would|maybe|incomplete)\b`)

func receiptClaim(text string) bool {
	line, rest, _ := strings.Cut(strings.TrimSpace(text), "\n")
	line = strings.TrimSpace(strings.TrimLeft(line, "#* "))
	next, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
	return reportOpening.MatchString(line) && !qualifiedOpening.MatchString(line) && !qualifiedOpening.MatchString(next)
}

type checkAttempt struct {
	receiptItem
	shape      checkShape
	id         string
	started    time.Time
	command    string
	epoch      int
	generation int
}

type receiptScan struct {
	opts              observeOptions
	section           *receiptSection
	attempts          []*checkAttempt
	jobs              map[string]*checkAttempt
	seen              map[string]bool
	request           *almaLocation
	claimed           bool
	longReport        bool
	epoch, generation int
	lastEnd           int64
	latest            *checkAttempt
	barrier, edit     *almaLocation
	editGeneration    int
	editKind          string
}

func scanReceipts(rows []almaRow, offset int, o observeOptions) receiptSection {
	section := receiptSection{Items: []receiptItem{}}
	s := receiptScan{opts: o, section: &section, jobs: map[string]*checkAttempt{}, seen: map[string]bool{}}
	for i, row := range rows {
		if row.Metadata.Indicator || row.Depth == nil || *row.Depth != offset+i || row.Metadata.Steering {
			s.boundary(nil)
			continue
		}
		var user []string
		var request *almaLocation
		for j, raw := range row.Message.Parts {
			var p almaPart
			if strict.Unmarshal(raw, &p) != nil {
				s.boundary(nil)
				continue
			}
			loc := almaLocation{offset + i + 1, j + 1}
			if p.Hidden || p.Visible != nil && !*p.Visible || p.Truncated {
				if strings.HasPrefix(p.Type, "tool-") || p.Type == "text" {
					s.boundary(nil)
				}
				continue
			}
			if p.Type == "text" && p.Text != nil {
				text := strings.TrimSpace(*p.Text)
				if text == "" {
					continue
				}
				if row.Message.Role == "user" {
					if request == nil {
						request = &loc
					}
					user = append(user, text)
				} else {
					if receiptClaim(text) || completion.MatchString(text) || claim.MatchString(text) {
						s.report(loc)
					}
					// A long formatted reply may close a task without any completion claim.
					if len(text) >= 512 && strings.Contains(text, "\n\n") {
						s.longReport = true
					}
				}
			} else if strings.HasPrefix(p.Type, "tool-") && row.Message.Role == "assistant" {
				s.tool(p, loc, row.Timestamp)
			}
		}
		if row.Message.Role == "user" {
			text := strings.Join(user, "\n")
			switch {
			case approval.MatchString(text):
				if s.claimed || s.longReport {
					s.boundary(nil)
				}
			case strings.HasPrefix(text, "<system-reminder>"):
				s.boundary(nil)
			default:
				s.boundary(request)
			}
		}
	}
	s.finish()
	return section
}

func (s *receiptScan) boundary(req *almaLocation) {
	s.epoch++
	s.request = req
	s.claimed, s.longReport = false, false
	s.latest = nil
}

func (s *receiptScan) tool(p almaPart, loc almaLocation, ts time.Time) {
	before := s.generation
	defer func() {
		if s.generation != before {
			s.barrier = &loc
		}
	}()
	start, end, ok := receiptTime(p, ts)
	if !ok {
		if p.Type == "tool-BashOutput" {
			var in receiptFields
			if strict.Unmarshal(p.Input, &in) == nil {
				if a := s.jobs[in.ID]; a != nil && a.epoch == s.epoch {
					a.Status, a.Reason, a.TreeMatched = "unknown", "invalid_time", false
				}
			}
		}
		s.generation++
		return
	}
	overlap := start < s.lastEnd
	s.lastEnd = max(s.lastEnd, end)
	if overlap {
		s.generation++
	}
	switch p.Type {
	case "tool-Read", "tool-Grep", "tool-Glob":
		return
	case "tool-Edit", "tool-Write":
		s.generation++
		if e := p.event(loc, s.opts.project, s.opts.workspace, end-start); e.Status == "changed" {
			s.editGeneration, s.edit = s.generation, &loc
			switch {
			case strings.HasSuffix(e.path, "_test.go"):
				s.editKind = "go_test"
			case strings.HasSuffix(e.path, ".go"):
				s.editKind = "go_source"
			case strings.HasSuffix(e.path, ".md"):
				s.editKind = "markdown"
			default:
				s.editKind = "other"
			}
		}
		return
	case "tool-Bash", "tool-BashOutput":
	default:
		s.generation++
		return
	}
	var in, out receiptFields
	if strict.Unmarshal(p.Input, &in) != nil || strict.Unmarshal(p.Output, &out) != nil || !in.intact() || !out.intact() {
		if a := s.jobs[in.ID]; p.Type == "tool-BashOutput" && a != nil && a.epoch == s.epoch {
			a.Status, a.Reason, a.TreeMatched = "unknown", "incomplete", false
		}
		s.generation++
		return
	}
	if p.Type == "tool-BashOutput" {
		s.receive(in, out, loc, end)
		return
	}
	s.generation++
	if out.ID != "" {
		if s.seen[out.ID] {
			if prev := s.jobs[out.ID]; prev != nil {
				prev.Status, prev.Reason = "unknown", "duplicate_job"
				prev.Result = nil
				prev.TreeMatched = false
			}
			return
		}
		s.seen[out.ID] = true
	}
	shape, ok := scopedCheck(in.Command, out.CWD, s.opts)
	if !ok || in.Async == nil || out.Background == nil || *in.Async != *out.Background || out.Command != "" && in.Command != out.Command {
		return
	}
	a := &checkAttempt{receiptItem: receiptItem{Start: &loc, Request: s.request, Status: "unknown", Reason: "missing_result", Compound: shape.compound, Filtered: shape.filtered}, shape: shape, epoch: s.epoch, generation: s.generation}
	s.latest = nil
	s.attempts = append(s.attempts, a)
	if overlap {
		a.Reason = "overlap"
		return
	}
	if *in.Async {
		if !almaID.MatchString(out.ID) || out.Command != in.Command || out.Status != "running" || out.Completed == nil || *out.Completed ||
			out.Started.UnixMilli() < start || out.Started.UnixMilli() > end || out.Exit != nil || out.Timeout != nil && *out.Timeout ||
			!out.Finished.IsZero() || out.Running != nil && !*out.Running || len(out.Signal) > 0 && string(out.Signal) != "null" {
			return
		}
		a.id, a.started, a.command = out.ID, out.Started, in.Command
		s.jobs[out.ID] = a
		return
	}
	if out.CWD == "" || out.ID != "" || out.Complete == nil || out.ErrComplete == nil || out.Duration == nil || *out.Duration < 0 || *out.Duration > end-start {
		return
	}
	a.record(loc, out)
	s.latest = a
}

func (a *checkAttempt) record(loc almaLocation, out receiptFields) {
	a.Result = &loc
	a.Status, a.Reason = out.outcome(a.shape)
	a.TreeMatched = a.shape.tree != "" && a.Status == "passed"
}

func (s *receiptScan) receive(in, out receiptFields, loc almaLocation, end int64) {
	a := s.jobs[in.ID]
	if a == nil || a.epoch != s.epoch || a.Reason == "duplicate_job" {
		return
	}
	if in.ID != out.ID || !a.started.Equal(out.Started) || len(in.Filter) > 0 || out.Running == nil ||
		out.CWD != "" && out.CWD != s.opts.project || out.Command != "" && out.Command != a.command ||
		out.Completed != nil && *out.Completed == *out.Running || out.Status != "" && !(*out.Running && out.Status == "running" || !*out.Running && out.Status == "completed") {
		a.Status, a.Reason, a.TreeMatched = "unknown", "conflicting_receipt", false
		return
	}
	if a.Result != nil {
		a.Status, a.Reason = "unknown", "duplicate_terminal"
		a.TreeMatched = false
		return
	}
	if *out.Running {
		if out.Exit != nil || !out.Finished.IsZero() || out.Timeout == nil || *out.Timeout || string(out.Signal) != "null" {
			a.Reason = "conflicting_receipt"
		}
		return
	}
	if a.Reason != "missing_result" {
		return
	}
	if string(out.Signal) != "null" || out.OutCut == nil || out.ErrCut == nil || out.Finished.Before(a.started) || out.Finished.UnixMilli() > end {
		a.Reason = "invalid_terminal"
		return
	}
	a.record(loc, out)
	s.latest = a
}

func (s *receiptScan) report(loc almaLocation) {
	if s.claimed {
		return
	}
	s.claimed = true
	if s.request == nil {
		s.section.Unscoped++
		s.attempts = append(s.attempts, &checkAttempt{receiptItem: receiptItem{Claim: &loc, Status: "unlinked", Reason: "missing_task"}})
		return
	}
	s.section.Claims++
	a := s.latest
	if a == nil || a.epoch != s.epoch {
		s.attempts = append(s.attempts, &checkAttempt{receiptItem: receiptItem{Request: s.request, Claim: &loc, Status: "unlinked", Reason: "no_prior_receipt"}})
		return
	}
	a.Claim = &loc
	if a.Status == "passed" && a.generation != s.generation {
		a.Reason, a.Barrier = "intervening_activity", s.barrier
		if s.editGeneration > a.generation {
			a.Reason, a.Barrier, a.EditKind = "intervening_edit", s.edit, s.editKind
		}
	}
}

func (s *receiptScan) finish() {
	for _, a := range s.attempts {
		if a.Start != nil {
			s.section.Starts++
			if a.id != "" && a.Result != nil {
				s.section.Paired++
			}
			switch a.Status {
			case "passed":
				s.section.Passed++
			case "failed":
				s.section.Failed++
			default:
				s.section.Unknown++
			}
		}
		if a.Claim != nil && a.Status == "passed" && a.Reason == "" {
			s.section.Linked++
		}
		if a.Claim != nil && a.Barrier != nil {
			s.section.Blocked++
		}
		if len(s.section.Items) < reviewLimit {
			s.section.Items = append(s.section.Items, a.receiptItem)
		} else {
			s.section.Truncated = true
		}
	}
}

func reviewAlmaReceipts(rows []almaRow, o observeOptions, skip int) *receiptReview {
	r := &receiptReview{Limits: []string{"review_only", "recorded_order_only", "no_claim_coverage_inferred", "not_used_for_scores"}}
	r.Live = scanReceipts(rows[skip:], skip, o)
	if o.archive {
		a := scanReceipts(rows[:skip], 0, o)
		r.Archived = &a
	}
	return r
}
