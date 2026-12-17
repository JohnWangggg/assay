package cli

import (
	"encoding/json/jsontext"
	strict "encoding/json/v2"
	"strings"
	"time"
)

// The review is a projection of already validated original rows. It never
// feeds the strict verification, method, order or follow-up counters.
type receiptReview struct {
	Live     receiptSection  `json:"live"`
	Archived *receiptSection `json:"archived,omitempty"`
	Limits   []string        `json:"limitations"`
}

type receiptSection struct {
	Starts    int           `json:"starts"`
	Paired    int           `json:"paired"`
	Passed    int           `json:"passed"`
	Failed    int           `json:"failed"`
	Unknown   int           `json:"unknown"`
	Claims    int           `json:"claims"`
	Unscoped  int           `json:"unscoped_claims"`
	Blocked   int           `json:"blocked_claims"`
	Linked    int           `json:"linked"`
	Truncated bool          `json:"truncated"`
	Items     []receiptItem `json:"items"`
}

type receiptItem struct {
	Request     *almaLocation `json:"request,omitempty"`
	Start       *almaLocation `json:"start,omitempty"`
	Result      *almaLocation `json:"result,omitempty"`
	Claim       *almaLocation `json:"claim,omitempty"`
	Barrier     *almaLocation `json:"barrier,omitempty"`
	EditKind    string        `json:"edit_kind,omitempty"`
	Status      string        `json:"status"`
	Reason      string        `json:"reason,omitempty"`
	Compound    bool          `json:"compound,omitempty"`
	Filtered    bool          `json:"filtered,omitempty"`
	TreeMatched bool          `json:"tree_matched,omitempty"`
}

func (f receiptFields) intact() bool {
	return !f.Truncated && !f.SourceCut && !f.OutputCut && !f.IsError && (len(f.Error) == 0 || string(f.Error) == "null") && (f.OutCut == nil || !*f.OutCut) && (f.ErrCut == nil || !*f.ErrCut) && (f.Complete == nil || *f.Complete) && (f.ErrComplete == nil || *f.ErrComplete)
}

func (f receiptFields) outcome(s checkShape) (string, string) {
	if f.Timeout == nil || *f.Timeout || f.Exit == nil || f.Stdout == nil || f.Stderr == nil || !f.intact() {
		return "unknown", "incomplete"
	}
	if len(f.Signal) > 0 && string(f.Signal) != "null" || f.Running != nil && *f.Running || f.Completed != nil && !*f.Completed || f.Status != "" && f.Status != "completed" {
		return "unknown", "conflicting_receipt"
	}
	if *f.Exit != 0 {
		return "failed", "nonzero_exit"
	}
	text := strings.TrimSpace(strings.ReplaceAll(*f.Stdout, "\r\n", "\n"))
	if *f.Stderr != "" || strings.Contains(text, "FAIL") || strings.Contains(text, "alma compacted") || strings.Contains(strings.ToLower(text), "truncated") {
		return "unknown", "conflicting_output"
	}
	lines := strings.Split(text, "\n")
	found := 0
	for _, line := range lines {
		if line == "check: all gates passed" {
			found++
		}
	}
	if found != 1 {
		return "unknown", "missing_gate_marker"
	}
	if s.tree != "" && lines[len(lines)-1] != s.tree {
		return "unknown", "tree_mismatch"
	}
	return "passed", ""
}

func receiptTime(p almaPart, row time.Time) (int64, int64, bool) {
	var start, duration int64
	if p.State != "output-available" || p.Truncated || strict.Unmarshal(p.Start, &start) != nil || strict.Unmarshal(p.Duration, &duration) != nil || start <= 0 || start < row.UnixMilli() || start > 253402300799999 || duration <= 0 || duration > 86400000 {
		return 0, 0, false
	}
	return start, start + duration, true
}

type receiptFields struct {
	ID          string         `json:"bash_id"`
	Command     string         `json:"command"`
	CWD         string         `json:"cwd"`
	Filter      jsontext.Value `json:"filter"`
	Async       *bool          `json:"run_in_background"`
	Background  *bool          `json:"background"`
	Completed   *bool          `json:"completed"`
	Status      string         `json:"status"`
	Started     time.Time      `json:"startedAt"`
	Finished    time.Time      `json:"finishedAt"`
	Running     *bool          `json:"running"`
	Timeout     *bool          `json:"timedOut"`
	Exit        *int           `json:"exitCode"`
	Signal      jsontext.Value `json:"signal"`
	Stdout      *string        `json:"stdout"`
	Stderr      *string        `json:"stderr"`
	OutCut      *bool          `json:"stdoutTruncated"`
	ErrCut      *bool          `json:"stderrTruncated"`
	Complete    *bool          `json:"stdoutComplete"`
	ErrComplete *bool          `json:"stderrComplete"`
	Duration    *int64         `json:"durationMs"`
	Truncated   bool           `json:"truncated"`
	SourceCut   bool           `json:"sourceTextTruncated"`
	OutputCut   bool           `json:"outputTruncated"`
	Error       jsontext.Value `json:"error"`
	IsError     bool           `json:"isError"`
}
