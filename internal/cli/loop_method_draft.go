package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	strict "encoding/json/v2"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/johnwangggg/assay/internal/config"
	"github.com/johnwangggg/assay/internal/redact"
	"github.com/johnwangggg/assay/internal/skill"
	"github.com/johnwangggg/assay/internal/upstream"
)

const methodLimit = 64 << 10

type methodRule struct {
	Version      string `json:"version"`
	SourceSHA256 string `json:"source_sha256"`
	Anchor       string `json:"anchor"`
	Revision     string `json:"revision"`
	Rationale    string `json:"rationale"`
	Scope        string `json:"scope"`
	Before       string `json:"before"`
	After        string `json:"after"`
	Review       string `json:"review"`
	ReviewDigest string `json:"review_digest"`
}

func checkedMethodRule(ruleJSON, source []byte) (methodRule, bool) {
	r, _ := parseMethodRule(ruleJSON, source)
	if r.Review != "reviewed" {
		return methodRule{}, false
	}
	return r, true
}

func methodHash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

// Review is a human declaration. Bind the other eight fields in fixed order
// so formatting or reordering a JSON file cannot change the review target.
func (r methodRule) digest() string {
	b, _ := json.Marshal([8]string{r.Version, r.SourceSHA256, r.Anchor, r.Revision, r.Rationale, r.Scope, r.Before, r.After})
	return methodHash(b)
}

var (
	methodRevision   = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
	methodCredential = regexp.MustCompile(`(?i)(?:bearer\s+|(?:api[_ -]?key|secret|token|password|passwd|authorization|credential|private[_ -]?key)[\w.-]*["']?\s*[:=]|\b(?:sk-|gh[pousr]_|github_pat_|xox[baprs]-)[a-z0-9_-]{5,}|-----BEGIN [^\n]*PRIVATE KEY|://[^/\s]+@)`)
	methodDisabled   = regexp.MustCompile(`(?i)disable[-_ ]?model[-_ ]?invocation["']?\s*:\s*["']?(?:true|yes|on|1)\b`)
)

func methodText(s string, document bool) bool {
	if !utf8.ValidString(s) || strings.TrimSpace(s) == "" || methodCredential.MatchString(s) {
		return false
	}
	for _, c := range s {
		if document && (c == '\n' || c == '\r' || c == '\t') {
			continue
		}
		if !unicode.IsPrint(c) {
			return false
		}
	}
	_, stats := redact.RedactL1(s)
	return stats.Total() == 0
}

type methodDecision string

const methodAccepted methodDecision = "accepted"

func safeMethodDocument(source []byte) bool {
	return methodDocumentDecision(source) == methodAccepted
}

// Report only the first failed gate. Never expose scanner details or YAML errors.
func methodDocumentDecision(source []byte) methodDecision {
	if len(source) == 0 {
		return "empty"
	}
	if len(source) > methodLimit {
		return "oversize"
	}
	text := string(source)
	entry := upstream.Skill{Content: map[string]string{upstream.SkillFileName: text}}
	alerts, err := upstream.ScanSkills(upstream.Fetched{Skills: []upstream.Skill{entry}}, config.UpstreamGuard{})
	if err != nil {
		return "scan_error"
	}
	for _, alert := range alerts {
		if !alert.Blocking {
			continue
		}
		// ScanSkills emits findings in rule order for this single file.
		switch kind := alert.Kind; kind {
		case "privilege_escalation", "hidden_unicode", "pipe_to_shell", "secret_exfil", "prompt_override":
			return methodDecision("scan_" + kind)
		default:
			return "scan_other"
		}
	}
	if methodDisabled.MatchString(text) {
		return "manual_only"
	}
	if !methodText(text, true) {
		return "sensitive_or_unprintable"
	}
	// Parse YAML too: aliases and merge keys can carry a manual-only flag.
	meta, _, err := skill.ParseExternal(strings.TrimLeft(text, " \t\r\n"))
	if err != nil {
		return "invalid_frontmatter"
	}
	if meta.DisableModelInvocation {
		return "manual_only"
	}
	return methodAccepted
}

func methodEvent(s string) (tool, valid bool) {
	switch s {
	case "change", "go_test_edit", "go_non_test_edit", "check_passed", "check_failed":
		return true, true
	case "completion", "correction":
		return false, true
	}
	return false, false
}

func (r methodRule) anchorLine(source []byte) int {
	a, okA := methodEvent(r.Before)
	b, okB := methodEvent(r.After)
	if !okA || !okB || !(a || b) || methodEventMatches(r.Before, r.After) || methodEventMatches(r.After, r.Before) ||
		(r.Scope != "any_task" && r.Scope != "fix_request") ||
		!methodRevision.MatchString(r.Revision) || !methodText(r.Revision, false) ||
		len(r.Anchor) > 1024 || len(r.Rationale) > 2048 || !methodText(r.Anchor, false) || !methodText(r.Rationale, false) {
		return 0
	}
	i := bytes.Index(source, []byte(r.Anchor))
	if i < 0 {
		return 0
	}
	return 1 + bytes.Count(source[:i], []byte("\n"))
}

func parseMethodRule(data, source []byte) (methodRule, int) {
	var r methodRule
	if len(data) > methodLimit || strict.Unmarshal(data, &r, strict.RejectUnknownMembers(true)) != nil ||
		r.Version != "v1" || (r.Review != "draft" && r.Review != "reviewed") || !safeMethodDocument(source) ||
		r.SourceSHA256 != methodHash(source) || r.ReviewDigest != r.digest() {
		return methodRule{}, 0
	}
	line := r.anchorLine(source)
	if line == 0 {
		return methodRule{}, 0
	}
	return r, line
}
