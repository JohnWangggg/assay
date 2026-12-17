package cli

import (
	"encoding/json/jsontext"
	strict "encoding/json/v2"
	"strings"
)

type almaMetadata struct {
	Steering  bool           `json:"steering"`
	Compacted bool           `json:"isCompacted"`
	Indicator bool           `json:"isCompactionIndicator"`
	Count     jsontext.Value `json:"compactedMessageCount"`
	IDs       jsontext.Value `json:"compactedMessageIds"`
}

type almaCompactionCoverage struct {
	SkippedCompactedMessages int `json:"skipped_compacted_messages,omitzero"`
	CompactionBoundaries     int `json:"compaction_boundaries,omitzero"`
}

// Each indicator attests to the next disjoint slice of one contiguous prefix.
// An older indicator can itself lie in a later compacted slice.
func (a *almaCoverage) validateCompaction(raw []jsontext.Value, rows []almaRow, replay, paged bool) bool {
	for i, data := range raw {
		row := &rows[i]
		if strict.Unmarshal(data, row) != nil {
			return false
		}
		// Only the outer record can attest to compaction, even for false flags.
		for key := range row.Message.Metadata {
			switch key {
			case "isCompacted", "isCompactionIndicator", "compactedMessageCount", "compactedMessageIds":
				return false
			}
		}
		m := row.Metadata
		if !m.Indicator {
			if len(m.Count) != 0 || len(m.IDs) != 0 {
				return false
			}
			continue
		}
		var n int
		var ids []string
		if !paged && (!replay || a.CompactionBoundaries != 0) || i == 0 || i == len(rows)-1 || row.Depth == nil || *row.Depth != 0 ||
			row.Message.Role != "assistant" || len(row.Message.Parts) != 1 || !almaIndicatorText(row.Message.Parts[0]) ||
			strict.Unmarshal(m.Count, &n) != nil || n <= 0 || n > i-a.SkippedCompactedMessages || strict.Unmarshal(m.IDs, &ids) != nil || len(ids) != n {
			return false
		}
		for j, id := range ids {
			if rows[a.SkippedCompactedMessages+j].ID != id {
				return false
			}
		}
		a.SkippedCompactedMessages += n
		a.CompactionBoundaries++
	}
	for i, row := range rows {
		if row.Metadata.Compacted != (i < a.SkippedCompactedMessages) {
			return false
		}
	}
	return true
}

// An allowlist rejects even null or unfamiliar tool fields on the summary.
func almaIndicatorText(raw jsontext.Value) bool {
	var p struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	return len(raw) <= 1<<20 && strict.Unmarshal(raw, &p, strict.RejectUnknownMembers(true)) == nil &&
		p.Type == "text" && strings.TrimSpace(p.Text) != ""
}

// Skipped calls still reserve their identities across the whole page.
func (p almaPart) validSkippedPart(role string, calls map[string]bool, timestamp int64) bool {
	if p.Truncated || p.Type == "text" && p.Text == nil {
		return false
	}
	if !strings.HasPrefix(p.Type, "tool-") {
		return true
	}
	if role != "assistant" || !almaID.MatchString(p.Call) || calls[p.Call] {
		return false
	}
	var start, duration int64
	if strict.Unmarshal(p.Start, &start) != nil || strict.Unmarshal(p.Duration, &duration) != nil ||
		start <= 0 || start < timestamp || start > 253402300799999 || duration <= 0 || duration > 86400000 {
		return false
	}
	// Inspect integrity flags only. Never classify skipped commands or results.
	for _, raw := range []jsontext.Value{p.Input, p.Output} {
		if raw.Kind() != '{' {
			continue
		}
		var flags struct {
			Truncated       bool `json:"truncated"`
			SourceTruncated bool `json:"sourceTextTruncated"`
			OutputTruncated bool `json:"outputTruncated"`
			StdoutTruncated bool `json:"stdoutTruncated"`
			StderrTruncated bool `json:"stderrTruncated"`
		}
		if strict.Unmarshal(raw, &flags) != nil || flags.Truncated || flags.SourceTruncated || flags.OutputTruncated || flags.StdoutTruncated || flags.StderrTruncated {
			return false
		}
	}
	calls[p.Call] = true
	return true
}
