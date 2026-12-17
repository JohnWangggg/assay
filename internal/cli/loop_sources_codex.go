package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	strict "encoding/json/v2"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type codexRolloutLine struct {
	Timestamp string          `json:"timestamp"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
}

type codexSessionMeta struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	CWD       string `json:"cwd"`
}

type codexResponsePayload struct {
	Type      string          `json:"type"`
	Role      string          `json:"role"`
	Name      string          `json:"name"`
	CallID    string          `json:"call_id"`
	Arguments string          `json:"arguments"`
	Input     string          `json:"input"`
	Output    string          `json:"output"`
	Content   json.RawMessage `json:"content"`
}

type codexEventPayload struct {
	Type string `json:"type"`
}

var codexProcessExitRe = regexp.MustCompile(`(?i)(?:^|\n)\s*(?:process exited with code|exit code)[: ]+(-?\d+)\b`)

func codexMessageText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return ""
	}
	var sb strings.Builder
	for _, p := range parts {
		if p.Text == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(p.Text)
	}
	return sb.String()
}

func parseCodexExitCode(out string) (int, bool) {
	if m := codexProcessExitRe.FindStringSubmatch(out); len(m) == 2 {
		if code, err := strconv.Atoi(m[1]); err == nil {
			return code, true
		}
	}
	var obj struct {
		Metadata struct {
			ExitCode *int `json:"exit_code"`
		} `json:"metadata"`
	}
	if json.Unmarshal([]byte(out), &obj) == nil && obj.Metadata.ExitCode != nil {
		return *obj.Metadata.ExitCode, true
	}
	return 0, false
}

// screenCodex validates scope and session identity for Codex rollout JSONL files.
func screenCodex(data []byte, project string, ep *episodeStream) (string, observation, time.Time) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(nil, 4<<20)
	var session, metaCWD string
	var requestAt time.Time
	s := logScreen{episodes: ep, ids: map[string]bool{}}
	for line := 1; scanner.Scan(); line++ {
		if len(bytes.TrimSpace(scanner.Bytes())) == 0 {
			continue
		}
		var rec codexRolloutLine
		if strict.Unmarshal(scanner.Bytes(), &rec) != nil || rec.Type == "" {
			return "", observation{}, time.Time{}
		}
		switch rec.Type {
		case "session_meta":
			var meta codexSessionMeta
			if json.Unmarshal(rec.Payload, &meta) != nil {
				return "", observation{}, time.Time{}
			}
			id := strings.TrimSpace(meta.ID)
			if id == "" {
				id = strings.TrimSpace(meta.SessionID)
			}
			cwd := strings.TrimSpace(meta.CWD)
			if !sourceID(id) || cwd == "" || (cwd != project && !almaWithin(project, cwd)) {
				return "", observation{}, time.Time{}
			}
			if session != "" && session != id {
				return "", observation{}, time.Time{}
			}
			session = id
			metaCWD = cwd
		case "event_msg":
			var ev codexEventPayload
			if json.Unmarshal(rec.Payload, &ev) == nil && (ev.Type == "context_compacted" || ev.Type == "compacted") {
				if ep != nil {
					ep.close(&s)
				}
				s.ambiguous = true
			}
		case "response_item":
			var pl codexResponsePayload
			if json.Unmarshal(rec.Payload, &pl) != nil {
				continue
			}
			if pl.Type == "message" && (pl.Role == "user" || pl.Role == "assistant") {
				txt := strings.TrimSpace(codexMessageText(pl.Content))
				if txt == "" {
					continue
				}
				t := sourceTime(rec.Timestamp)
				if ep != nil {
					ep.eventTime(t, true)
				}
				s.accept(pl.Role, nativeBlock{Type: "text", Text: txt}, line, project)
				if s.c.Request == line {
					requestAt = t
				}
			}
		}
	}
	if scanner.Err() != nil || session == "" || metaCWD == "" {
		return "", observation{}, time.Time{}
	}
	if ep != nil {
		ep.close(&s)
		return session, observation{}, time.Time{}
	}
	c := s.finish()
	if c.Request == 0 {
		requestAt = time.Time{}
	}
	return session, c, requestAt
}

// auditCodexBytes runs deterministic zero-LLM trajectory auditing on Codex rollout JSONL logs.
func auditCodexBytes(data []byte, project string, fileIdx int, eng *traceAuditEngine) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(nil, 4<<20)
	type pendingCall struct {
		kind    string // "exec" | "patch"
		name    string
		cmd     string
		workdir string
		paths   []string
	}
	pending := map[string]pendingCall{}
	sessionCWD := project

	for line := 1; scanner.Scan(); line++ {
		if len(bytes.TrimSpace(scanner.Bytes())) == 0 {
			continue
		}
		var rec codexRolloutLine
		if json.Unmarshal(scanner.Bytes(), &rec) != nil || rec.Type == "" {
			continue
		}
		loc := traceAuditLoc{file: fileIdx, line: line}
		switch rec.Type {
		case "session_meta":
			var meta codexSessionMeta
			if json.Unmarshal(rec.Payload, &meta) == nil && meta.CWD != "" {
				sessionCWD = meta.CWD
			}
		case "event_msg":
			var ev codexEventPayload
			if json.Unmarshal(rec.Payload, &ev) == nil && (ev.Type == "context_compacted" || ev.Type == "compacted") {
				eng.onCompactionBoundary()
			}
		case "response_item":
			var pl codexResponsePayload
			if json.Unmarshal(rec.Payload, &pl) != nil {
				continue
			}
			switch pl.Type {
			case "message":
				txt := strings.TrimSpace(codexMessageText(pl.Content))
				if txt == "" {
					continue
				}
				if pl.Role == "user" {
					eng.onUserBoundary(txt)
				} else if pl.Role == "assistant" {
					eng.onClaim(loc, txt)
				}
			case "function_call":
				lname := strings.ToLower(pl.Name)
				if pl.CallID != "" && (lname == "exec_command" || lname == "shell_command" || lname == "bash") {
					var args struct {
						Cmd     string `json:"cmd"`
						Command string `json:"command"`
						Workdir string `json:"workdir"`
					}
					_ = json.Unmarshal([]byte(pl.Arguments), &args)
					cmd := strings.TrimSpace(args.Cmd)
					if cmd == "" {
						cmd = strings.TrimSpace(args.Command)
					}
					if cmd != "" {
						pending[pl.CallID] = pendingCall{kind: "exec", name: pl.Name, cmd: cmd, workdir: args.Workdir}
					}
				}
			case "function_call_output":
				call, ok := pending[pl.CallID]
				if !ok {
					continue
				}
				delete(pending, pl.CallID)
				if call.kind == "exec" {
					if call.workdir != "" && call.workdir != project && !almaWithin(project, call.workdir) {
						continue
					}
					code, known := parseCodexExitCode(pl.Output)
					intact := true
					unknownReason := ""
					lower := strings.ToLower(pl.Output)
					if strings.Contains(lower, "output truncated") || strings.Contains(lower, "tokens truncated") {
						hasFail, _, hasPass := analyzeAuditTestOutput(pl.Output)
						if (!known || code == 0) && !hasFail && !hasPass {
							intact = false
							unknownReason = "truncated_output"
						}
					}
					eng.onTestCmd(loc, call.cmd, code, known, pl.Output, "", intact, unknownReason, call.name)
				}
			case "custom_tool_call":
				if pl.CallID != "" && strings.ToLower(pl.Name) == "apply_patch" {
					paths := extractApplyPatchPaths(pl.Input)
					if len(paths) > 0 {
						pending[pl.CallID] = pendingCall{kind: "patch", name: pl.Name, paths: paths}
					}
				}
			case "custom_tool_call_output":
				call, ok := pending[pl.CallID]
				if !ok {
					continue
				}
				delete(pending, pl.CallID)
				if call.kind == "patch" {
					code, known := parseCodexExitCode(pl.Output)
					if known && code != 0 {
						continue
					}
					for _, rawPath := range call.paths {
						if rel, ok := scopedAuditRelPath(rawPath, project, sessionCWD); ok {
							eng.onEdit(loc, rel, call.name)
						}
					}
				}
			}
		}
	}
}
