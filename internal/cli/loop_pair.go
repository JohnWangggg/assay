package cli

import (
	"bytes"
	strict "encoding/json/v2"
	"regexp"
	"strings"
)

// Only successful joins expose episode-local clues. Neither input text nor a
// stable surrogate for it belongs in the report.
type pairedContext struct {
	NativeRequests int           `json:"native_requests"`
	MemRequests    int           `json:"mem_requests"`
	Aligned        int           `json:"aligned"`
	Requests       []requestPair `json:"requests"`
}

type requestPair struct {
	NativeLine int    `json:"native_request_line"`
	MemLine    int    `json:"mem_request_line,omitempty"`
	Status     string `json:"status"`
	*pairClues
}

type pairClues struct {
	NativeCorrections int  `json:"native_corrections"`
	MemCorrections    int  `json:"mem_corrections"`
	NativeRework      bool `json:"native_rework_candidate"`
	MemRework         bool `json:"mem_rework_candidate"`
}

var pairUUID = regexp.MustCompile(`(?i)[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}`)

// Unlike discovery exclusion, positive identity cannot use a lossy key.
func pairIdentity(data []byte, source, native, thread string) bool {
	type binding struct {
		Source  *string `json:"source"`
		Session *string `json:"session_id"`
		Camel   *string `json:"sessionId"`
	}
	var provenance struct {
		binding
		Messages []binding `json:"messages"`
	}
	if strict.Unmarshal(data, &provenance) != nil || provenance.Source == nil || !sourceID(native) || strings.ContainsAny(native, "/\\") {
		return false
	}
	strip := func(id string) string {
		for _, sep := range []string{"-", ":"} {
			if rest, ok := strings.CutPrefix(id, source+sep); ok {
				return rest
			}
		}
		return id
	}
	base := strip(native)
	if !sourceID(base) || len(pairUUID.FindAllString(base, 2)) > 1 {
		return false
	}
	for _, prefix := range []string{"alma-", "alma:", "mem-", "mem:", "omp-", "omp:", "claude-code-", "claude-code:"} {
		if strings.HasPrefix(strings.ToLower(base), prefix) {
			return false
		}
	}
	uuid := len(base) == 36 && pairUUID.MatchString(base)
	matches := func(id string) bool {
		if id == native {
			return true
		}
		id = strip(id)
		return base == native && id == native || uuid && strings.EqualFold(id, base)
	}
	valid := func(b binding) bool {
		return (b.Source == nil || *b.Source == source) && (b.Session == nil || matches(*b.Session)) && (b.Camel == nil || matches(*b.Camel))
	}
	if !matches(thread) || !valid(provenance.binding) {
		return false
	}
	for _, b := range provenance.Messages {
		if !valid(b) {
			return false
		}
	}
	return true
}

// Read only request lines selected by the native parser (including OMP's
// active branch). A single block from a composite turn is not a full request.
func nativeRequests(data []byte, ep *episodeStream) map[int]string {
	texts := map[int]string{}
	for _, row := range ep.rows {
		if row.c.Candidate {
			texts[row.c.Request] = ""
		}
	}
	line := 0
	for raw := range bytes.Lines(data) {
		line++
		if _, wanted := texts[line]; !wanted {
			continue
		}
		var record nativeRecord
		if strict.Unmarshal(raw, &record) == nil && record.Message != nil {
			blocks, ok := nativeBlocks(record.Message.Content)
			if ok && len(blocks) == 1 && blocks[0].Type == "text" {
				texts[line] = blocks[0].Text
			}
		}
	}
	return texts
}

func pairEpisodes(data, mem []byte, id string, o observeOptions, native *episodeStream, follow *followReport) *pairedContext {
	page := parseMem(mem, o.project, o.space)
	if page == nil || !pairIdentity(mem, o.source, id, *page.ID) {
		return nil
	}
	var context episodeStream
	if key, _, _ := page.screen(o.project, &context); key == "" {
		return nil
	}
	if follow != nil && follow.seen[followSession(*page.ID)] {
		follow.seen[followSession(id)] = true
	}
	result := &pairedContext{Requests: []requestPair{}}
	texts := nativeRequests(data, native)
	counts := map[string]int{}
	for _, text := range texts {
		counts[text]++
	}
	index := map[string]*timedEpisode{}
	for i, row := range context.rows {
		if row.c.Candidate {
			result.MemRequests++
			text := page.Messages[row.c.Request-1].Content
			if _, exists := index[text]; exists {
				index[text] = nil
			} else {
				index[text] = &context.rows[i]
			}
		}
	}
	last, reversed := 0, false
	for _, row := range native.rows {
		if !row.c.Candidate {
			continue
		}
		result.NativeRequests++
		p := requestPair{NativeLine: row.c.Request}
		text := texts[p.NativeLine]
		m, found := index[text]
		switch {
		case text == "" || counts[text] != 1 || found && m == nil || o.source == "claude-code" && native.brokenChain:
			p.Status = "ambiguous"
		case !found:
			p.Status = "unmatched"
		case native.invalidTime || context.invalidTime || !row.when.IsZero() && !m.when.IsZero() && !row.when.Equal(m.when):
			p.Status = "conflict"
		default:
			if m.c.Request <= last {
				reversed = true
			}
			last = m.c.Request
			p.Status, p.MemLine = "exact", last
			p.pairClues = &pairClues{len(row.c.Corrections), len(m.c.Corrections), row.c.Rework, m.c.Rework}
			result.Aligned++
		}
		result.Requests = append(result.Requests, p)
	}
	if reversed {
		for i, p := range result.Requests {
			if p.Status == "exact" {
				result.Requests[i] = requestPair{NativeLine: p.NativeLine, Status: "conflict"}
			}
		}
		result.Aligned = 0
	}
	return result
}
