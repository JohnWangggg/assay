package cli

import (
	"bytes"
	"encoding/json"
	strict "encoding/json/v2"
	"strings"
	"time"
)

// screenSource only sees the supplied bytes. Never substitute session creation,
// last activity or filesystem times for the request's own timestamp.
func screenSource(data []byte, source, project, space string) (string, observation, time.Time) {
	return decodeSource(data, source, project, space, nil)
}

func decodeSource(data []byte, source, project, space string, ep *episodeStream) (string, observation, time.Time) {
	if source == "mem" && sourceID(space) {
		return screenMem(data, project, space, ep)
	}
	if sourceID(project) && space == "" {
		switch source {
		case "claude-code":
			id, c := screenLog(data, project, ep)
			var request nativeRecord
			if c.Request > 0 {
				line := bytes.SplitN(data, []byte{'\n'}, c.Request+1)[c.Request-1]
				if strict.Unmarshal(line, &request) != nil {
					return "", observation{}, time.Time{}
				}
			}
			return id, c, request.Timestamp
		case "omp":
			if isCrossCleanAbs(project) {
				return screenOMP(data, project, ep)
			}
		case "codex":
			if isCrossCleanAbs(project) {
				return screenCodex(data, project, ep)
			}
		}
	}
	return "", observation{}, time.Time{}
}

func sourceID(value string) bool {
	return value != "" && strings.TrimSpace(value) == value && !strings.ContainsAny(value, "\x00\r\n")
}

func sourceTime(value string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}
	}
	return t
}

type memScope struct {
	Thread  *string `json:"thread_id"`
	Space   *string `json:"space_id"`
	Project *string `json:"project"`
	Hint    *string `json:"project_hint"`
	Path    *string `json:"project_path"`
	CWD     *string `json:"cwd"`
}

// CLI threads show uses id/index; MCP thread_fetch_messages uses
// thread_id/order_index. Neither format turns prose into execution evidence.
type memPage struct {
	memScope
	ID       *string `json:"id"`
	Total    *int    `json:"total_messages"`
	Count    *int    `json:"message_count"`
	Offset   int     `json:"offset"`
	HasMore  bool    `json:"has_more"`
	Messages []struct {
		memScope
		Role      string          `json:"role"`
		Content   string          `json:"content"`
		Timestamp json.RawMessage `json:"timestamp"`
		Index     *int            `json:"index"`
		Order     *int            `json:"order_index"`
	} `json:"messages"`
	projectMatch string
}

func parseMem(data []byte, project, space string) *memPage {
	var page memPage
	if strict.Unmarshal(data, &page) != nil || page.Space == nil || *page.Space != space || len(page.Messages) == 0 {
		return nil
	}
	// A partial export can hide a correction or the original request.
	n := len(page.Messages)
	if page.HasMore || page.Offset != 0 || (page.Total != nil && *page.Total != n) || (page.Count != nil && *page.Count != n) {
		return nil
	}
	id := page.ID
	if id == nil {
		id = page.Thread
	}
	if id == nil || !sourceID(*id) {
		return nil
	}
	page.projectMatch = "space_only"
	var declared string
	matches := func(scope memScope) bool {
		if scope.Thread != nil && *scope.Thread != *id || scope.Space != nil && *scope.Space != space {
			return false
		}
		for _, field := range []struct {
			name string
			path *string
		}{
			{"project", scope.Project}, {"project_hint", scope.Hint},
			{"project_path", scope.Path}, {"cwd", scope.CWD},
		} {
			path := field.path
			if path != nil {
				if !isCrossCleanAbs(*path) || declared != "" && declared != *path {
					return false
				}
				if project != "" && declared == "" {
					page.projectMatch = field.name
				}
				declared = *path
			}
		}
		return true
	}
	if !matches(page.memScope) || project != "" && declared != project {
		return nil
	}
	page.ID = id
	indexed := page.Messages[0].Index != nil || page.Messages[0].Order != nil
	for i, msg := range page.Messages {
		if !matches(msg.memScope) || msg.Role == "" {
			return nil
		}
		index := msg.Index
		if index == nil {
			index = msg.Order
		}
		if (index != nil) != indexed || indexed && (*index != i || msg.Order != nil && *msg.Order != i) {
			return nil
		}
	}
	return &page
}

// Only the request can supply event time. Other dated messages can
// invalidate chronology, but cannot fill a gap in the request.
func (p *memPage) eventTimes() ([]time.Time, bool) {
	times := make([]time.Time, len(p.Messages))
	var previous time.Time
	for i, msg := range p.Messages {
		if len(msg.Timestamp) == 0 {
			continue
		}
		var value string
		if strict.Unmarshal(msg.Timestamp, &value) != nil {
			return nil, false
		}
		if value == "" {
			continue
		}
		at := sourceTime(value)
		if at.IsZero() || at.Before(previous) {
			return nil, false
		}
		previous, times[i] = at, at
	}
	return times, true
}

func screenMem(data []byte, project, space string, ep *episodeStream) (string, observation, time.Time) {
	page := parseMem(data, project, space)
	if page == nil {
		return "", observation{}, time.Time{}
	}
	return page.screen(project, ep)
}

func (page *memPage) screen(project string, ep *episodeStream) (string, observation, time.Time) {
	times, valid := page.eventTimes()
	if ep != nil {
		ep.memMessages = len(page.Messages)
		ep.projectMatch = page.projectMatch
		ep.invalidTime = !valid
	}
	s := logScreen{episodes: ep}
	for i, msg := range page.Messages {
		if ep != nil && valid {
			ep.current = times[i]
			if !ep.current.IsZero() {
				ep.memTimestamped++
			}
		}
		if msg.Role == "user" || msg.Role == "assistant" {
			s.accept(msg.Role, nativeBlock{Type: "text", Text: msg.Content}, i+1, project)
		} else if ep != nil {
			ep.close(&s)
		}
	}
	if s.messages == 0 {
		return "", observation{}, time.Time{}
	}
	if ep != nil {
		ep.close(&s)
		return *page.ID, observation{}, time.Time{}
	}
	c := s.finish()
	var when time.Time
	status := "missing"
	if !valid {
		status = "invalid"
	} else if c.Request != 0 {
		when = times[c.Request-1]
		if !when.IsZero() {
			status = "message_timestamp"
		}
	}
	c.TimeSource, c.ProjectMatch = status, page.projectMatch
	return *page.ID, c, when
}
