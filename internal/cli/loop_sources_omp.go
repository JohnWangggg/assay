package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	strict "encoding/json/v2"
	"strings"
	"time"
)

type loopOMPEvent struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	Parent    string  `json:"parentId"`
	Session   *string `json:"sessionId"`
	CWD       *string `json:"cwd"`
	Timestamp string  `json:"timestamp"`
	Message   *struct {
		Role    string          `json:"role"`
		Call    string          `json:"toolCallId"`
		Tool    string          `json:"toolName"`
		Error   *bool           `json:"isError"`
		Content json.RawMessage `json:"content"`
		CWD     *string         `json:"cwd"`
	} `json:"message"`
	line int
}

// Only the native metadata fields may precede the session. In particular,
// the preamble cannot declare an identity, link, scope or message.
func ompTitlePreamble(line []byte) bool {
	var fields map[string]any
	if strict.Unmarshal(line, &fields) != nil {
		return false
	}
	for key, value := range fields {
		switch key {
		case "type", "title", "source":
			if _, ok := value.(string); !ok {
				return false
			}
		case "pad", "updatedAt", "v":
			switch value.(type) {
			case string, float64:
			default:
				return false
			}
		default:
			return false
		}
	}
	return fields["type"] == "title" && fields["title"] != nil && fields["pad"] != nil && fields["updatedAt"] != nil && fields["v"] != nil
}

// Unlike the general trace reader, require a session header and backward
// links. A missing link must not silently turn a suffix into a whole task.
func screenOMP(data []byte, project string, ep *episodeStream) (string, observation, time.Time) {
	return screenOMPWithin(data, project, ep, nil)
}

func screenOMPWithin(data []byte, project string, ep *episodeStream, inside func(time.Time) bool) (string, observation, time.Time) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(nil, 1<<20)
	nodes := make(map[string]*loopOMPEvent)
	var session, tip string
	for line := 1; scanner.Scan(); line++ {
		e := &loopOMPEvent{line: line}
		if strict.Unmarshal(scanner.Bytes(), e) != nil || e.Type == "" || e.CWD != nil && *e.CWD != project {
			return "", observation{}, time.Time{}
		}
		if line == 1 && e.Type == "title" && ompTitlePreamble(scanner.Bytes()) {
			continue
		}
		header := session == ""
		if header {
			if e.Type != "session" || !sourceID(e.ID) || e.CWD == nil || e.Parent != "" || e.Message != nil {
				return "", observation{}, time.Time{}
			}
			session = e.ID
		}
		if e.Session != nil && *e.Session != session || (e.Type == "message") != (e.Message != nil) {
			return "", observation{}, time.Time{}
		}
		if header {
			continue
		}
		if (e.Type == "title" || e.Type == "title_change") && e.ID == "" && e.Parent == "" {
			continue
		}
		if e.Type == "session" || !sourceID(e.ID) || e.ID == session || nodes[e.ID] != nil || e.Parent == "" && tip != "" || e.Parent != "" && e.Parent != session && nodes[e.Parent] == nil {
			return "", observation{}, time.Time{}
		}
		if e.Message != nil && e.Message.CWD != nil && *e.Message.CWD != project {
			return "", observation{}, time.Time{}
		}
		nodes[e.ID], tip = e, e.ID
	}
	if scanner.Err() != nil || tip == "" {
		return "", observation{}, time.Time{}
	}
	var chain []*loopOMPEvent
	for e := nodes[tip]; e != nil; e = nodes[e.Parent] {
		chain = append(chain, e)
	}
	s := logScreen{episodes: ep, ids: map[string]bool{}}
	var previous, request time.Time
	for i := len(chain) - 1; i >= 0; i-- {
		e := chain[i]
		if e.Message == nil {
			if e.Type != "title" && e.Type != "title_change" {
				if ep != nil {
					ep.close(&s)
				}
				s.ambiguous = true
			}
			continue
		}
		t := sourceTime(e.Timestamp)
		if ep != nil {
			ep.eventTime(t, true)
		}
		if t.IsZero() || !t.After(previous) || inside != nil && !inside(t) {
			s.ambiguous = true
		}
		previous = t
		if !e.observe(&s, project) {
			return "", observation{}, time.Time{}
		}
		if s.c.Request == e.line {
			request = t
		}
	}
	if s.messages == 0 {
		return "", observation{}, time.Time{}
	}
	if ep != nil {
		ep.close(&s)
		return session, observation{}, time.Time{}
	}
	c := s.finish()
	if c.Request == 0 {
		request = time.Time{}
	}
	return session, c, request
}

func (e *loopOMPEvent) observe(s *logScreen, project string) bool {
	m := e.Message
	switch m.Role {
	case "toolResult":
		if s.pending == nil || m.Error == nil || m.Tool == "" || m.Tool != strings.ToLower(s.pending.Name) {
			s.ambiguous = true
			return true
		}
		s.accept("user", nativeBlock{Type: "tool_result", Ref: m.Call, Error: *m.Error, Content: m.Content}, e.line, project)
		return true
	case "custom", "developer":
		return true // Harness text, not a user turn.
	case "user", "assistant":
	default:
		if s.episodes != nil {
			s.episodes.close(s)
		}
		s.ambiguous = true
		return true
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
		ID   string `json:"id"`
		Name string `json:"name"`
		Args struct {
			Command string  `json:"command"`
			CWD     *string `json:"cwd"`
			Path    string  `json:"path"`
			File    string  `json:"file_path"`
			Old     *string `json:"oldText"`
			New     *string `json:"newText"`
			Content string  `json:"content"`
		} `json:"arguments"`
	}
	if strict.Unmarshal(m.Content, &blocks) != nil || len(blocks) == 0 {
		s.ambiguous = true
		return true
	}
	for _, part := range blocks {
		b := nativeBlock{Type: part.Type, Text: part.Text}
		switch part.Type {
		case "text", "thinking":
		case "toolCall":
			a := part.Args
			if a.CWD != nil && *a.CWD != project && !almaWithin(project, *a.CWD) || a.File != "" && a.Path != "" && a.File != a.Path {
				return false
			}
			if a.Path == "" {
				a.Path = a.File
			}
			readOnly := part.Name == "read" || part.Name == "grep" || part.Name == "glob"
			if a.Path != "" {
				p := a.Path
				if !isCrossAbs(p) {
					p = crossJoin(project, p)
				}
				_, ok := crossRelWithin(project, crossClean(p))
				badSlash := isPOSIXAbs(project) && strings.ContainsRune(a.Path, '\\')
				if !ok || badSlash {
					if !readOnly {
						return false
					}
					a.Path = ""
				}
			}
			b.Type, b.ID = "tool_use", part.ID
			b.Name = map[string]string{"bash": "Bash", "edit": "Edit", "write": "Write", "read": "Read", "grep": "Grep", "glob": "Glob"}[part.Name]
			b.Input.Command, b.Input.Path = a.Command, a.Path
			b.Input.Content = a.Content
			if a.Old != nil && a.New != nil {
				b.Input.Old, b.Input.New = *a.Old, *a.New
			}
			if strings.HasPrefix(a.Command, "go test ") && strings.Contains(a.Command, "../") {
				return false
			}
			if !sourceID(part.ID) || b.Name == "" {
				s.ambiguous = true
			}
		default:
			s.ambiguous = true // Never accept foreign tool_use/tool_result blocks.
			continue
		}
		s.accept(m.Role, b, e.line, project)
	}
	return true
}
