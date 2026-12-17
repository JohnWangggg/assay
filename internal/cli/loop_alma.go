package cli

import (
	"encoding/json/jsontext"
	strict "encoding/json/v2"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Only the supplied active path is authorized. In particular, neither titles
// nor the presence of one matching command bind a conversation to a project.
var almaID = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:-]{0,255}$`)

type almaPageData struct {
	Messages  []jsontext.Value `json:"messages"`
	Total     int              `json:"total"`
	Scope     string           `json:"scope"`
	Missing   jsontext.Value   `json:"missingMessageIds"`
	Offset    *int             `json:"offset"`
	Limit     int              `json:"limit"`
	More      *bool            `json:"hasMore"`
	Next      jsontext.Value   `json:"nextOffset"`
	Mode      string           `json:"contentMode"`
	Truncated *bool            `json:"sourceTextTruncated"`
}

type almaRow struct {
	ID         string         `json:"id"`
	Thread     string         `json:"threadId"`
	Parent     jsontext.Value `json:"parentId"`
	ParentTool jsontext.Value `json:"parentToolCallId"`
	Depth      *int           `json:"depth"`
	Timestamp  time.Time      `json:"timestamp"`
	Metadata   almaMetadata   `json:"metadata"`
	Message    struct {
		ID       string                    `json:"id"`
		Role     string                    `json:"role"`
		Parts    []jsontext.Value          `json:"parts"`
		Metadata map[string]jsontext.Value `json:"metadata"`
	} `json:"message"`
}

type almaPart struct {
	Type      string         `json:"type"`
	Text      *string        `json:"text"`
	Call      string         `json:"toolCallId"`
	State     string         `json:"state"`
	Start     jsontext.Value `json:"executionStartedAt"`
	Duration  jsontext.Value `json:"executionDurationMs"`
	Input     jsontext.Value `json:"input"`
	Output    jsontext.Value `json:"output"`
	Hidden    bool           `json:"hidden"`
	Visible   *bool          `json:"visible"`
	Truncated bool           `json:"truncated"`
}

type almaLocation struct {
	Message int `json:"message"`
	Part    int `json:"part"`
}

type almaEvent struct {
	almaLocation
	Kind                  string `json:"kind"`
	Status                string `json:"status"`
	command, output, path string
}

type almaCoverage struct {
	Pages                 int `json:"pages,omitempty"`
	SkippedIrregularTools int `json:"skipped_irregular_tools,omitempty"`
	SkippedSteering       int `json:"skipped_steering,omitempty"`
	almaCompactionCoverage
	Messages                int            `json:"messages"`
	Parts                   int            `json:"parts"`
	SkippedAttachments      int            `json:"skipped_attachments"`
	ToolStatusCounts        map[string]int `json:"tool_status_counts"`
	VisibleText             int            `json:"visible_text"`
	Tools                   int            `json:"tools"`
	Matched                 int            `json:"matched_tools"`
	Excluded                int            `json:"excluded_tools"`
	UnmatchedCheckMentions  int            `json:"unmatched_check_mentions"`
	CompletionMentionBlocks int            `json:"completion_mention_blocks"`
	Overlaps                int            `json:"overlaps"`
	Truncated               bool           `json:"locations_truncated"`
	Events                  []almaEvent    `json:"events,omitempty"`
}

func (a *almaCoverage) add(e almaEvent) {
	if len(a.Events) == reviewLimit {
		a.Truncated = true
		return
	}
	a.Events = append(a.Events, almaEvent{almaLocation: e.almaLocation, Kind: e.Kind, Status: e.Status})
}

func observeAlma(data [][]byte, o observeOptions, r *observationReport, ep *episodeStream) bool {
	messages, pages := almaPages(data)
	if pages == 0 {
		return false
	}
	a := &almaCoverage{Messages: len(messages), ToolStatusCounts: make(map[string]int)}
	rows := make([]almaRow, len(messages))
	if pages > 1 {
		a.Pages = pages
	}
	if !a.validateCompaction(messages, rows, r.Method != nil || o.skill != "", pages > 1) {
		return false
	}
	v := &verificationReport{Practice: "verification_before_completion", method: r.Method}
	s := &logScreen{episodes: ep}
	ep.projectMatch = "tools_only"
	outer, inner, calls := map[string]bool{}, map[string]bool{}, map[string]bool{}
	var previous string
	var end int64
	for i, row := range rows {
		var parent string
		// A compacted steering message can be a sibling of the following
		// assistant row. Neither row is ever eligible for observation.
		steered := pages > 1 && i >= 2 && i < a.SkippedCompactedMessages &&
			rows[i-1].Metadata.Steering && rows[i-1].Message.Role == "user" && row.Message.Role == "assistant" &&
			row.Depth != nil && *row.Depth == i-1 && *rows[i-1].Depth == i-1 &&
			!row.Metadata.Indicator && !rows[i-1].Metadata.Indicator
		if steered {
			previous = rows[i-2].ID
			a.SkippedSteering++
		}
		if row.Metadata.Indicator {
			previous = ""
		}
		if row.Thread != o.thread || !almaID.MatchString(row.ID) || outer[row.ID] ||
			strict.Unmarshal(row.Parent, &parent) != nil || parent != previous || (i == 0 || row.Metadata.Indicator) && string(row.Parent) != "null" ||
			row.Depth == nil || string(row.ParentTool) != "null" || row.Timestamp.IsZero() || !row.Timestamp.After(ep.previous) {
			return false
		}
		m := row.Message
		if !almaID.MatchString(m.ID) || m.ID == row.ID || outer[m.ID] || inner[row.ID] || inner[m.ID] || m.Role != "assistant" && m.Role != "user" || len(m.Parts) == 0 || len(m.Parts) > 1024 {
			return false
		}
		attachment := !steered && !row.Metadata.Indicator && *row.Depth != i
		if attachment && (i == 0 || *row.Depth != 0 || m.Role != "assistant") {
			return false
		}
		hasFile := false
		outer[row.ID], inner[m.ID], previous = true, true, row.ID
		ep.eventTime(row.Timestamp, true)
		line := i + 1
		overlaps := end > row.Timestamp.UnixMilli()
		if overlaps {
			s.ambiguous = true
			v.blocked = true
			a.Overlaps++
		}
		var user []string
		var request almaLocation
		for j, rawPart := range m.Parts {
			a.Parts++
			var p almaPart
			if a.Parts > 65536 || len(rawPart) > 1<<20 || strict.Unmarshal(rawPart, &p) != nil || p.Type == "" {
				return false
			}
			// Check even hidden parts before allowing the depth exception.
			if attachment {
				if !p.attachmentPart(rawPart) {
					return false
				}
				hasFile = hasFile || p.Type == "file"
				continue
			}
			if i < a.SkippedCompactedMessages || row.Metadata.Indicator {
				if !p.validSkippedPart(m.Role, calls, row.Timestamp.UnixMilli()) {
					// Archived calls may lack timing or have clipped output. Count
					// them as unusable, reserving the ID across every page.
					if pages == 1 || !row.Metadata.Compacted || p.Truncated || m.Role != "assistant" || !strings.HasPrefix(p.Type, "tool-") || !almaID.MatchString(p.Call) || calls[p.Call] {
						return false
					}
					calls[p.Call] = true
					a.SkippedIrregularTools++
				}
				continue
			}
			if p.Hidden || p.Visible != nil && !*p.Visible {
				if strings.HasPrefix(p.Type, "tool-") {
					if pages > 1 || o.skill != "" {
						if m.Role != "assistant" || !almaID.MatchString(p.Call) || calls[p.Call] {
							return false
						}
						calls[p.Call] = true
						if pages > 1 {
							s.ambiguous, v.blocked = true, true
						}
					}
					if v.method != nil {
						v.method.blocked = true
					}
				}
				continue
			}
			loc := almaLocation{line, j + 1}
			if p.Type == "text" {
				if p.Text == nil || p.Truncated {
					return false
				}
				text := strings.TrimSpace(*p.Text)
				if text == "" {
					continue
				}
				a.VisibleText++
				if m.Role == "user" {
					if len(user) == 0 {
						request = loc
					}
					user = append(user, text)
				} else {
					s.accept(m.Role, nativeBlock{Type: "text", Text: text}, line, o.project)
					if completion.MatchString(text) || claim.MatchString(text) {
						v.complete(loc)
					} else if completionMention.MatchString(text) {
						a.CompletionMentionBlocks++
					}
				}
				continue
			}
			if m.Role != "assistant" || !strings.HasPrefix(p.Type, "tool-") {
				continue
			}
			if !almaID.MatchString(p.Call) || calls[p.Call] {
				return false
			}
			calls[p.Call] = true
			a.Tools++
			var start, duration int64
			validTime := strict.Unmarshal(p.Start, &start) == nil && strict.Unmarshal(p.Duration, &duration) == nil &&
				start > 0 && start >= row.Timestamp.UnixMilli() && start <= 253402300799999 &&
				duration > 0 && duration <= 86400000
			e := p.event(loc, o.project, o.workspace, duration)
			if !validTime {
				e.Status = "unknown_time"
			} else {
				if start < end {
					e.Status = "overlap"
					a.Overlaps++
				}
				end = max(end, start+duration)
			}
			// Only internal status literals are counted, before the location cap.
			a.ToolStatusCounts[e.Status]++
			if e.Status == "passed" || e.Status == "failed" || e.Status == "changed" {
				a.Matched++
			} else {
				a.Excluded++
				if p.mentionsCheck() {
					a.UnmatchedCheckMentions++
				}
			}
			a.add(e)
			v.tool(e)
			if s.c.Request != 0 {
				s.c.End = line
				s.useLine = line
				switch e.Status {
				case "changed":
					if !strings.HasSuffix(e.path, ".go") {
						s.ambiguous = true
					} else {
						s.recordEdit(e.path, line)
					}
				case "passed", "failed":
					s.recordTest(e.command, e.output, e.Status == "failed", line)
				case "read_only":
				default:
					s.ambiguous = true
				}
			}
		}
		if row.Metadata.Indicator {
			ep.flushReview()
			ep.close(s)
			v.close()
			end = 0
			continue
		}
		if i < a.SkippedCompactedMessages && !attachment {
			continue
		}
		if attachment {
			if !hasFile {
				return false
			}
			a.SkippedAttachments++
			ep.close(s)
			v.close()
			continue
		}
		if m.Role == "user" {
			// Never select one fragment of a compound instruction as a request.
			text := strings.Join(user, "\n")
			if text == "" {
				ep.close(s)
				v.close()
				continue
			}
			s.accept("user", nativeBlock{Type: "text", Text: text}, line, o.project)
			if !approval.MatchString(text) && !correction.MatchString(text) && !recurrence.MatchString(text) {
				v.close()
				v.current.Request = request
				v.method.begin(text, line, overlaps)
				a.add(almaEvent{almaLocation: request, Kind: "user_text", Status: "unscoped"})
			} else if !approval.MatchString(text) {
				v.method.event("correction", request)
				v.fresh = nil
			}
		}
	}
	v.close()
	ep.close(s)
	r.Alma, r.Verification, r.Sessions = a, v, 1
	if o.skill != "" {
		r.Skills = reviewSkills(rows, o, a.SkippedCompactedMessages)
		if o.independent {
			r.Independent = independentSnapshot(messages, o, a, r.Skills.Live.opportunities)
			if r.Independent == nil {
				return false
			}
		}
	}
	if o.receipts {
		r.Receipts = reviewAlmaReceipts(rows, o, a.SkippedCompactedMessages)
	}
	if o.traceAudit {
		r.TraceAudit = auditAlmaRows(rows, a.SkippedCompactedMessages, o)
	}
	r.Limits = append(r.Limits, "thread_and_text_not_project_verified", "tool_scope_only", "lines_are_message_ordinals", "claim_order_by_part")
	if a.CompactionBoundaries > 0 {
		r.Limits = append(r.Limits, "compacted_prefix_and_indicator_excluded", "no_evidence_across_compaction")
	}
	if r.Follow != nil {
		r.Follow.ChangeID = ""
	}
	ep.publish(r, 1, followSession(o.thread))
	return true
}

func (p almaPart) attachmentPart(raw jsontext.Value) bool {
	if p.Truncated || !(p.Type == "file" || p.Type == "text" && p.Text != nil) {
		return false
	}
	var fields map[string]jsontext.Value
	if strict.Unmarshal(raw, &fields) != nil {
		return false
	}
	for key := range fields {
		switch key {
		case "toolCallId", "toolName", "state", "input", "output", "executionStartedAt", "executionDurationMs", "parts", "content":
			return false
		}
	}
	return true
}

// Review hints only. Neither parse shell syntax nor infer a result from a mention.
var checkMention = regexp.MustCompile(`\b(?:go[ \t]+test|make[ \t]+check)\b`)
var completionMention = regexp.MustCompile(`(?i)已(?:经)?(?:完成|实现|修复)|完成了|验证通过|全部通过|\b(?:done|completed|finished|implemented|fixed|implementation complete|(?:tests?|checks?|verification|validation|all) passed)\b`)

func (p almaPart) mentionsCheck() bool {
	if p.Type != "tool-Bash" || p.Truncated {
		return false
	}
	var in struct {
		Command         string `json:"command"`
		Truncated       bool   `json:"truncated"`
		SourceTruncated bool   `json:"sourceTextTruncated"`
	}
	return strict.Unmarshal(p.Input, &in) == nil && !in.Truncated && !in.SourceTruncated && checkMention.MatchString(in.Command)
}

func cleanAlmaPath(p string) bool {
	if !sourceID(p) || !utf8.ValidString(p) || strings.IndexFunc(p, unicode.IsControl) >= 0 {
		return false
	}
	if isPOSIXAbs(p) || (!strings.ContainsRune(p, '\\') && strings.ContainsRune(p, '/')) {
		return path.Clean(p) == p && !strings.HasPrefix(p, "//")
	}
	return (filepath.Separator == '\\' || !strings.ContainsRune(p, '\\')) && filepath.Clean(p) == p
}

func almaWithin(base, target string) bool {
	_, ok := crossRelWithin(base, target)
	return ok
}

func almaFile(p, workspace string) string {
	if !cleanAlmaPath(p) {
		return ""
	}
	if isCrossAbs(p) {
		return p
	}
	if workspace == "" || p == "." || !filepath.IsLocal(p) || strings.ContainsRune(p, ':') {
		return ""
	}
	return crossJoin(workspace, p)
}

var simpleCheck = regexp.MustCompile(`^(?:make check|go test(?: -count=1)?(?: \.| \./\.\.\.)?)$`)

func (p almaPart) event(loc almaLocation, project, workspace string, duration int64) almaEvent {
	e := almaEvent{almaLocation: loc, Kind: "other", Status: "unknown"}
	var flags struct {
		Truncated       bool           `json:"truncated"`
		SourceTruncated bool           `json:"sourceTextTruncated"`
		OutputTruncated bool           `json:"outputTruncated"`
		Error           jsontext.Value `json:"error"`
		IsError         bool           `json:"isError"`
		StdoutTruncated bool           `json:"stdoutTruncated"`
		StderrTruncated bool           `json:"stderrTruncated"`
	}
	if p.State != "output-available" {
		e.Status = "unavailable"
		return e
	}
	if p.Truncated || strict.Unmarshal(p.Output, &flags) != nil ||
		flags.Truncated || flags.SourceTruncated || flags.OutputTruncated || flags.StdoutTruncated || flags.StderrTruncated {
		e.Status = "incomplete"
		return e
	}
	if flags.IsError || len(flags.Error) != 0 && string(flags.Error) != "null" {
		e.Status = "unavailable"
		return e
	}
	switch p.Type {
	case "tool-Read", "tool-Grep", "tool-Glob":
		e.Status = "read_only"
	case "tool-Edit", "tool-Write":
		e.Kind = "change"
		var in struct {
			Path    string  `json:"file_path"`
			Old     *string `json:"old_string"`
			New     *string `json:"new_string"`
			Content string  `json:"content"`
		}
		var out struct {
			Path         string `json:"file_path"`
			Changed      bool   `json:"changed"`
			Replacements int    `json:"replacements"`
			Bytes        int    `json:"bytes_written"`
		}
		if strict.Unmarshal(p.Input, &in) != nil || strict.Unmarshal(p.Output, &out) != nil {
			return e
		}
		path := almaFile(in.Path, workspace)
		if path == "" || path != almaFile(out.Path, workspace) {
			return e
		}
		if path == project || !almaWithin(project, path) {
			e.Status = "outside_project"
			return e
		}
		if p.Type == "tool-Edit" && in.Old != nil && *in.Old != "" && in.New != nil && *in.Old != *in.New && out.Changed && out.Replacements > 0 || p.Type == "tool-Write" && in.Content != "" && out.Bytes == len(in.Content) {
			e.path, e.Status = path, "changed"
		}
	case "tool-Bash":
		e.Kind = "bash"
		var in struct {
			Command    string `json:"command"`
			Background *bool  `json:"run_in_background"`
		}
		var out struct {
			CWD         string  `json:"cwd"`
			Stdout      *string `json:"stdout"`
			Stderr      *string `json:"stderr"`
			Complete    bool    `json:"stdoutComplete"`
			ErrComplete bool    `json:"stderrComplete"`
			Background  *bool   `json:"background"`
			Timeout     *bool   `json:"timedOut"`
			Exit        *int    `json:"exitCode"`
			Duration    *int64  `json:"durationMs"`
		}
		if strict.Unmarshal(p.Input, &in) != nil || strict.Unmarshal(p.Output, &out) != nil || out.CWD == "" {
			return e
		}
		if out.CWD != project {
			e.Status = "outside_project"
			return e
		}
		switch {
		case in.Background != nil && *in.Background || out.Background != nil && *out.Background:
			e.Status = "background"
			return e
		case out.Timeout != nil && *out.Timeout:
			e.Status = "timeout"
			return e
		case in.Background == nil || out.Background == nil || out.Timeout == nil || out.Exit == nil || out.Duration == nil || !out.Complete || !out.ErrComplete || out.Stdout == nil || out.Stderr == nil:
			e.Status = "incomplete"
			return e
		case *out.Duration < 0 || *out.Duration > duration || *out.Stderr != "":
			return e
		}
		cmd := in.Command
		if !simpleCheck.MatchString(cmd) {
			match := testCommand.FindStringSubmatch(cmd)
			if match == nil {
				e.Status = "unrecognized"
				return e
			}
			// A targeted invocation must actually have run the named test.
			// testCommand permits one optional quote on each side; require a pair.
			if strings.Count(cmd, "'")%2 != 0 || strings.Count(cmd, `"`)%2 != 0 {
				return e
			}
			status := testStatus.FindAllStringSubmatch(strings.ReplaceAll(*out.Stdout, "\r\n", "\n"), 2)
			if len(status) != 1 || status[0][2] != match[1] || (status[0][1] == "PASS") != (*out.Exit == 0) {
				return e
			}
		}
		e.command = cmd
		e.output = strings.TrimSpace(strings.ReplaceAll(*out.Stdout, "\r\n", "\n"))
		if badRun.MatchString(e.output) || strings.Contains(e.output, "[no test files]") || strings.Contains(strings.ToLower(e.output), "truncated") || strings.Contains(e.output, "alma compacted") {
			return e
		}
		switch *out.Exit {
		case 0:
			if !strings.Contains(e.output, "FAIL") && (e.output != "" || cmd == "make check") {
				e.Status = "passed"
			}
		case 1:
			e.Status = "failed"
		}
	default:
		e.Status = "unrecognized"
	}
	return e
}
