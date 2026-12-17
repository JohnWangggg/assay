package cli

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

type memCoverage struct {
	Messages            int `json:"messages"`
	TimestampedMessages int `json:"timestamped_messages"`
	InvalidTimeSessions int `json:"invalid_time_sessions"`
	SpaceOnlySessions   int `json:"space_only_sessions"`
	NoEpisodeSessions   int `json:"no_episode_sessions"`
}

type episodeCounts struct {
	MemCoverage *memCoverage   `json:"mem_coverage,omitempty"`
	Review      *episodeReview `json:"review,omitempty"`
	Sessions    int            `json:"sessions"`
	Episodes    int            `json:"episodes"`
	Autonomous  int            `json:"autonomous"`
}

const reviewLimit = 20

// Lexical leads only: neither requests, confirmed misses nor human labels.
type episodeReview struct {
	Total             int          `json:"total"`
	IsolatedApprovals int          `json:"isolated_approvals"`
	Truncated         bool         `json:"truncated"`
	Items             []reviewItem `json:"items,omitempty"`
}

type reviewItem struct {
	File   int    `json:"file"`
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

func (v *episodeReview) writeText(b *strings.Builder) {
	if v == nil {
		return
	}
	fmt.Fprintf(b, "review total %d isolated_approvals %d truncated %t; lexical leads only, not requests, confirmed misses or human labels\n", v.Total, v.IsolatedApprovals, v.Truncated)
	for _, item := range v.Items {
		fmt.Fprintf(b, "review file %d line %d reason %s\n", item.File, item.Line, item.Reason)
	}
}

var (
	repairWords  = regexp.MustCompile(`(?i)修复|修一下|修好|\b(?:fix|fixes|fixed|fixing|repair(?:s|ed|ing)?)\b`)
	symptomWords = regexp.MustCompile(`(?i)报错|崩溃|失败|故障|出错|错误|缺陷|异常|\b(?:bugs?|errors?|crash(?:es|ed|ing)?|fail(?:s|ed|ing|ures?)?|broken|defects?|regressions?|panics?)\b`)
	quotedWords  = regexp.MustCompile("(?m)^\\s*>|[\"`“”「」『』]|'[^'\\n]+'")
)

func reviewReason(text string) string {
	repair := repairWords.MatchString(text)
	switch {
	case !repair && !symptomWords.MatchString(text):
		return ""
	case quotedWords.MatchString(text):
		return "quoted"
	case multiple.MatchString(text):
		return "compound"
	case repair:
		return "repair_wording"
	default:
		return "symptom_mention"
	}
}

// Text blocks for a physical message arrive together. Wait for all of them
// before counting: a later block can contain an already recognized request.
type reviewLine struct {
	line              int
	reason            string
	matched, approval bool
}

func (e *episodeStream) flushReview() {
	p := e.pending
	e.pending = reviewLine{}
	if p.matched {
		return
	}
	if p.reason != "" {
		e.review.Total++
		if len(e.review.Items) < reviewLimit {
			e.review.Items = append(e.review.Items, reviewItem{Line: p.line, Reason: p.reason})
		}
	} else if p.approval {
		e.review.IsolatedApprovals++
	}
}

func (e *episodeStream) publishReview(r *observationReport, file int) {
	e.flushReview()
	if e.review.Total == 0 && e.review.IsolatedApprovals == 0 {
		return
	}
	if r.Review == nil {
		r.Review = &episodeReview{}
	}
	v := r.Review
	v.Total += e.review.Total
	v.IsolatedApprovals += e.review.IsolatedApprovals
	for _, item := range e.review.Items {
		if len(v.Items) == reviewLimit {
			break
		}
		item.File = file
		v.Items = append(v.Items, item)
	}
	v.Truncated = v.Total > len(v.Items)
}

type episodeLocation struct {
	Episode       int    `json:"episode"`
	Start         int    `json:"start_line"`
	End           int    `json:"end_line"`
	Kind          string `json:"kind"`
	Continuations []int  `json:"continuations,omitempty"`
}

var (
	approval   = regexp.MustCompile(`(?i)^(?:继续(?:吧)?|可以(?:的)?|好(?:的|吧)?|行|按你的建议来|就这么做|ok(?:ay)?|yes|continue|go ahead|please continue|proceed)[.。!！]*$`)
	taskPrefix = regexp.MustCompile(`(?i)^(?:(?:另外|接下来|再|另一个任务|下一个任务|换个话题|新任务)[，,:： ]*|(?:also|next|then|another task|new task)[,: ]+)`)
	anotherFix = regexp.MustCompile(`(?i)^(fix )another `)
)

func independentFix(text string) bool {
	text = taskPrefix.ReplaceAllString(text, "")
	text = anotherFix.ReplaceAllString(text, "fix a ")
	return bugRequest.MatchString(text) && !multiple.MatchString(text)
}

type timedEpisode struct {
	c    observation
	when time.Time
}

// Stage episodes until the entire source has passed validation and deduplication.
// A later timestamp contradiction invalidates earlier dates as well.
type episodeStream struct {
	review                      episodeReview
	pending                     reviewLine
	memMessages, memTimestamped int
	rows                        []timedEpisode
	current, previous, start    time.Time
	projectMatch                string
	invalidTime, brokenChain    bool
}

func (e *episodeStream) eventTime(at time.Time, required bool) {
	e.current = at
	if at.IsZero() {
		if required {
			e.brokenChain = true
		}
		return
	}
	if at.Before(e.previous) || at.Equal(e.previous) {
		e.invalidTime = true
	}
	e.previous = at
}

// Return true to feed a block to the existing serial evidence matcher.
func (e *episodeStream) accept(s *logScreen, role string, b nativeBlock, line int) bool {
	if role == "user" && b.Type == "text" {
		if e.pending.line != line {
			e.flushReview()
			e.pending.line = line
		}
		text := strings.TrimSpace(b.Text)
		switch {
		case approval.MatchString(text):
			if s.c.episodeLocation != nil {
				s.c.End = line
				s.c.Continuations = append(s.c.Continuations, line)
			} else {
				e.pending.approval = true
			}
			return false
		case recurrence.MatchString(text) || correction.MatchString(text):
			if s.c.episodeLocation == nil {
				if e.pending.reason == "" {
					e.pending.reason = reviewReason(text)
				}
				return false
			}
			e.pending.matched = true
			s.c.End = line
			return true
		default:
			e.close(s)
			if independentFix(text) {
				s.c.episodeLocation = &episodeLocation{Kind: "fix_request", Start: line, End: line}
				s.c.Request = line
				s.c.requestDigest = methodHash([]byte(text))
				e.start = e.current
				e.pending.matched = true
			} else if e.pending.reason == "" {
				e.pending.reason = reviewReason(text)
			}
			return false
		}
	}
	if s.c.episodeLocation == nil && b.Type == "tool_use" {
		s.c.episodeLocation = &episodeLocation{Kind: "autonomous_reproduction", Start: line}
	}
	if s.c.episodeLocation != nil {
		s.c.End = line
	}
	return true
}

func (e *episodeStream) close(s *logScreen) {
	if s.c.episodeLocation != nil {
		c := s.finish()
		if c.Candidate || c.Order == "fail_first" {
			e.rows = append(e.rows, timedEpisode{c, e.start})
		}
	}
	// Never carry a pending call, command, assertion or claim across a boundary.
	// Call IDs, on the other hand, must stay unique across the session.
	*s = logScreen{episodes: e, ids: s.ids, messages: s.messages}
	e.start = time.Time{}
}

func (e *episodeStream) publish(r *observationReport, file int, id string) {
	e.publishReview(r, file)
	n := 0
	for _, row := range e.rows {
		c, when := row.c, row.when
		c.ProjectMatch = e.projectMatch
		if c.ProjectMatch == "" {
			c.ProjectMatch = "cwd"
		}
		if e.invalidTime || e.brokenChain {
			c.Order, c.Evidence = "unknown", nil
		}
		switch {
		case !c.Candidate:
			c.TimeSource = "not_applicable"
			if c.Order != "fail_first" {
				continue
			}
			r.Autonomous++
		case e.invalidTime:
			when, c.TimeSource = time.Time{}, "invalid"
		case when.IsZero():
			c.TimeSource = "missing"
		default:
			c.TimeSource = "message_timestamp"
		}
		n++
		c.Episode = n
		r.Episodes++
		r.addCase(file, id, when, c)
	}
	if m := r.MemCoverage; m != nil {
		m.Messages += e.memMessages
		m.TimestampedMessages += e.memTimestamped
		if e.invalidTime {
			m.InvalidTimeSessions++
		}
		if e.projectMatch == "space_only" {
			m.SpaceOnlySessions++
		}
		if n == 0 {
			m.NoEpisodeSessions++
		}
	}
}
