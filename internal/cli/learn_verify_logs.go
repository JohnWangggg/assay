package cli

import (
	"bufio"
	"bytes"
	strict "encoding/json/v2"
	"time"
)

func (v *practiceResult) contains(at time.Time) bool {
	return at.After(v.Start) && !at.After(v.AsOf) && (v.End == nil || at.Before(*v.End))
}

func (v *practiceResult) claudeWindow(data []byte) bool {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		var e nativeRecord
		if strict.Unmarshal(scanner.Bytes(), &e) != nil {
			return false
		}
		if (e.Type == "assistant" || e.Type == "user") && !v.contains(e.Timestamp) {
			return false
		}
	}
	return scanner.Err() == nil
}

type verifyLogs struct {
	project   string
	paths     []string
	remaining int64
	seen      map[string]bool
}

func (l *verifyLogs) order(t practiceTask, v *practiceResult) (string, bool) {
	if t.Source == "" && t.Digest == "" {
		return "unknown", true
	}
	if (t.Source != "omp" && t.Source != "claude-code") || len(l.paths) == 0 || l.paths[0] == "-" || !learnDigest.MatchString(t.Digest) {
		return "", false
	}
	data := readObservation(l.paths[0], l.remaining)
	if len(data) == 0 || methodHash(data) != t.Digest {
		return "", false
	}
	l.paths = l.paths[1:]
	l.remaining -= int64(len(data))
	var id string
	var c observation
	var at time.Time
	if t.Source == "omp" {
		id, c, at = screenOMPWithin(data, l.project, nil, v.contains)
	} else {
		id, c, at = screenSource(data, t.Source, l.project, "")
		if !v.claudeWindow(data) {
			c.Order = "unknown"
		}
	}
	key := followSession(id)
	if key == "" || l.seen[key] {
		return "", false
	}
	l.seen[key] = true
	if !c.Candidate || at.IsZero() {
		return "unknown", true
	}
	if !at.Equal(t.At) {
		return "", false
	}

	switch c.Order {
	case "fail_first":
		return "matched", true
	case "edit_first":
		return "reversed", true
	default:
		return "unknown", true
	}
}
