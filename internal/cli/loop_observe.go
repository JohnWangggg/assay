package cli

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	strict "encoding/json/v2"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type observation struct {
	firstClaim    int
	requestDigest string
	*episodeLocation
	TimeSource   string `json:"time_source,omitempty"`
	ProjectMatch string `json:"project_match,omitempty"`
	Window       string `json:"window,omitempty"`
	Number       int    `json:"case"`
	File         int    `json:"file"`
	Candidate    bool   `json:"candidate"`
	Request      int    `json:"request_line,omitempty"`
	Order        string `json:"order"`
	Evidence     []int  `json:"tool_lines,omitempty"`
	Corrections  []int  `json:"corrections,omitempty"`
	Claim        int    `json:"claim_line,omitempty"`
	Rework       bool   `json:"rework_candidate"`
}

type observationReport struct {
	// Non-serialized scope binding for a single guided export.
	sessionDigest string
	Independent   *independentReport `json:"independent_review,omitempty"`
	Skills        *skillReview       `json:"skill_review,omitempty"`
	Receipts      *receiptReview     `json:"receipt_review,omitempty"`
	TraceAudit    *traceAuditReport  `json:"trace_audit,omitempty"`
	*episodeCounts
	Method           *methodObservation  `json:"method_observation,omitempty"`
	Alma             *almaCoverage       `json:"alma_coverage,omitempty"`
	Verification     *verificationReport `json:"verification,omitempty"`
	Paired           *pairedContext      `json:"paired_context,omitempty"`
	Source           string              `json:"source"`
	Follow           *followReport       `json:"follow_up,omitempty"`
	Candidates       int                 `json:"candidates"`
	ReworkCandidates int                 `json:"rework_candidates"`
	Stats            loopStats           `json:"stats"`
	Cases            []observation       `json:"cases"`
	Limits           []string            `json:"limitations"`
}

func newObserveCmd() *cobra.Command {
	var o observeOptions
	var asJSON, practiceTemplate bool
	refuse := func(cmd *cobra.Command) error {
		if asJSON {
			if err := json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{"error": "invalid_input"}); err != nil {
				return err
			}
		}
		return withCode(2, "loop observe: invalid input or scope")
	}
	cmd := &cobra.Command{Use: "observe <file...>", Short: "Screen explicit session files offline (mem, alma: use - alone for stdin)", RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		flags := cmd.Flags()
		if flags.Changed("practice-template") && (!practiceTemplate || !o.independent || o.skillFile == "" || o.sheet != "" || o.receipts) {
			return refuse(cmd)
		}
		var r *observationReport
		if flags.Changed("independent") == o.independent && flags.Changed("practice-sheet") == (o.sheet != "") &&
			flags.Changed("review-skill") == (o.skill != "") && flags.Changed("skill-file") == (o.skillFile != "") && flags.Changed("thread") == (o.source == "alma") && flags.Changed("retro") == flags.Changed("gap") && (!flags.Changed("retro") || o.report != "") &&
			(!flags.Changed("workspace") || o.workspace != "") &&
			(!flags.Changed("space") || o.source == "mem" || len(o.contexts) != 0) &&
			(len(o.contexts) == 0 || flags.Changed("source")) && (!flags.Changed("project") || o.project != "") {
			r = observeFiles(args, o, cmd.InOrStdin())
		}
		if r == nil {
			return refuse(cmd)
		}
		if practiceTemplate {
			if r.Independent == nil || r.Independent.Status != "needs_review" {
				return refuse(cmd)
			}
			encoder := json.NewEncoder(out)
			encoder.SetIndent("", "  ")
			return encoder.Encode(r.Independent.template())
		}
		if asJSON {
			return json.NewEncoder(out).Encode(r)
		}
		var b strings.Builder
		if o.episodes {
			fmt.Fprintf(&b, "sessions %d episodes %d autonomous %d\n", r.Sessions, r.Episodes, r.Autonomous)
			r.Review.writeText(&b)
			if r.Alma != nil {
				for _, section := range []any{r.Alma, r.Verification} {
					if err := json.NewEncoder(&b).Encode(section); err != nil {
						return err
					}
				}
			}
			if r.Skills != nil {
				b.WriteString("skill_review ")
				if err := json.NewEncoder(&b).Encode(r.Skills); err != nil {
					return err
				}
			}
			if r.Independent != nil {
				b.WriteString("independent_review ")
				if err := json.NewEncoder(&b).Encode(r.Independent); err != nil {
					return err
				}
			}
			if r.Receipts != nil {
				b.WriteString("receipt_review ")
				if err := json.NewEncoder(&b).Encode(r.Receipts); err != nil {
					return err
				}
			}
			if r.Method != nil {
				b.WriteString("method_observation ")
				if err := json.NewEncoder(&b).Encode(r.Method); err != nil {
					return err
				}
			}
			if m := r.MemCoverage; m != nil {
				fmt.Fprintf(&b, "mem_coverage messages %d timestamped_messages %d invalid_time_sessions %d space_only_sessions %d no_episode_sessions %d\n",
					m.Messages, m.TimestampedMessages, m.InvalidTimeSessions, m.SpaceOnlySessions, m.NoEpisodeSessions)
			}
		}
		fmt.Fprintf(&b, "candidates %d; rework candidates %d; %s\n%s\n", r.Candidates, r.ReworkCandidates, strings.Join(r.Limits, "; "), r.Stats.text())
		if r.Paired != nil {
			b.WriteString("paired_context ")
			if err := json.NewEncoder(&b).Encode(r.Paired); err != nil {
				return err
			}
		}
		if r.Follow != nil {
			fmt.Fprintln(&b, r.Follow.text())
		}
		if r.TraceAudit != nil {
			fmt.Fprintln(&b, r.TraceAudit.text())
		}
		for _, c := range r.Cases {
			if o.episodes {
				fmt.Fprintf(&b, "episode %d lines %d-%d kind %s continuations %v ", c.Episode, c.Start, c.End, c.Kind, c.Continuations)
			}
			if c.Window != "" {
				fmt.Fprintf(&b, "%s ", c.Window)
			}
			if c.TimeSource != "" {
				fmt.Fprintf(&b, "time_source %s project_match %s ", c.TimeSource, c.ProjectMatch)
			}
			fmt.Fprintf(&b, "case %d file %d candidate %t request %d order %s tools %v corrections %v claim %d rework_candidate %t\n", c.Number, c.File, c.Candidate, c.Request, c.Order, c.Evidence, c.Corrections, c.Claim, c.Rework)
		}
		_, err := io.WriteString(out, b.String())
		return err
	}}
	cmd.SetFlagErrorFunc(func(cmd *cobra.Command, _ error) error { return refuse(cmd) })
	cmd.Flags().BoolVar(&practiceTemplate, "practice-template", false, "Print an unfilled JSON sheet for --independent with --skill-file")
	cmd.Flags().BoolVar(&o.independent, "independent", false, "Review live test-first opportunities with --review-skill (no action taken)")
	cmd.Flags().StringVar(&o.sheet, "practice-sheet", "", "Optional reviewer labels for --independent, bound to a single live snapshot")
	cmd.Flags().StringVar(&o.skill, "review-skill", "", "Review one exact skill slug in Alma episodes, without inferring causality")
	cmd.Flags().StringVar(&o.skillFile, "skill-file", "", "Exact absolute SKILL.md path to match in Read records only. Does not open the file")
	cmd.Flags().BoolVar(&o.receipts, "review-receipts", false, "Review scoped Alma check receipts and completion leads separately")
	cmd.Flags().BoolVar(&o.traceAudit, "trace-audit", false, "Run deterministic execution trace checks on claude-code, omp or alma sessions")
	cmd.Flags().BoolVar(&o.archive, "include-archived", false, "Also review original skipped Alma receipts in an isolated section (requires --review-receipts or --review-skill)")
	cmd.Flags().StringVar(&o.source, "source", "claude-code", "Session format: claude-code, omp, mem or alma")
	cmd.Flags().StringArrayVar(&o.rules, "rule", nil, "One reviewed JSON rule (alma --episodes with --method-source)")
	cmd.Flags().StringArrayVar(&o.methodSources, "method-source", nil, "Original source text file for --rule")
	cmd.Flags().StringVar(&o.thread, "thread", "", "Exact thread ID (alma --episodes only)")
	cmd.Flags().StringVar(&o.space, "space", "", "Exact space ID (required for mem or --mem-context)")
	cmd.Flags().StringArrayVar(&o.contexts, "mem-context", nil, "One scoped Mem JSON file or - for stdin (native --episodes only)")
	cmd.Flags().StringVar(&o.report, "retro", "", "Offline retro --json report (requires --gap)")
	cmd.Flags().StringVar(&o.gap, "gap", "", "1-based structural gap index (requires --retro)")
	cmd.Flags().StringVar(&o.workspace, "workspace", "", "Clean absolute non-root ancestor of project (or project itself) for relative Alma Edit/Write paths")
	cmd.Flags().StringVar(&o.project, "project", "", "Exact absolute project directory")
	cmd.Flags().BoolVar(&o.episodes, "episodes", false, "Preview task episodes instead of whole sessions")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print one JSON document")
	return cmd
}

type observeOptions struct {
	independent                                            bool
	sheet                                                  string
	skill, skillFile                                       string
	receipts, archive, traceAudit                          bool
	rules, methodSources                                   []string
	contexts                                               []string
	episodes                                               bool
	source, project, workspace, space, report, gap, thread string
}

func observeFiles(paths []string, o observeOptions, stdin io.Reader) *observationReport {
	if o.sheet != "" && (!o.independent || o.sheet == "-" || o.skillFile == "") || o.independent && (o.skill == "" || o.archive) {
		return nil
	}
	if !validSkillReview(o) || o.archive && !o.receipts && o.skill == "" || o.receipts && (o.source != "alma" || !o.episodes) || o.traceAudit && o.source == "mem" {
		return nil
	}
	if len(paths) == 0 || len(paths) > 64 {
		return nil
	}
	if slices.Contains(paths, "-") && (len(paths) != 1 || o.source != "mem" && o.source != "alma") {
		return nil
	}
	paired := len(o.contexts) != 0
	if paired && (len(o.contexts) != 1 || o.contexts[0] == "" || !o.episodes || len(paths) != 1 || o.source == "mem" || !sourceID(o.space)) {
		return nil
	}
	if o.source != "alma" && (o.thread != "" || o.workspace != "") {
		return nil
	}
	switch o.source {
	case "alma":
		if w := o.workspace; w != "" && (!cleanAlmaPath(w) || !isCrossAbs(w) || isCrossRoot(w) || !almaWithin(w, o.project)) {
			return nil
		}
		if !o.episodes || paired || o.space != "" || !almaID.MatchString(o.thread) || !sourceID(o.project) || isCrossRoot(o.project) {
			return nil
		}
	case "claude-code", "omp", "codex":
		if o.project == "" || !paired && o.space != "" {
			return nil
		}
	case "mem":
		if o.space == "" || strings.TrimSpace(o.space) != o.space || strings.ContainsAny(o.space, "\x00\r\n") {
			return nil
		}
	default:
		return nil
	}
	if p := o.project; p != "" && (!isCrossCleanAbs(p) || strings.ContainsRune(p, 0)) {
		return nil
	}
	r := &observationReport{Limits: []string{"candidate_cohort_only", "heuristic_order", "outcome_unverified", "no_benefit_inferred"}}
	seen := map[string][32]byte{}
	remaining := int64(32 << 20)
	if len(o.rules)+len(o.methodSources) != 0 {
		if o.source != "alma" || o.report != "" || o.gap != "" {
			return nil
		}
		r.Method = readMethodObservation(o, &remaining)
		if r.Method == nil {
			return nil
		}
	}
	r.Source = o.source
	if o.episodes {
		r.episodeCounts = &episodeCounts{}
		if o.source == "mem" {
			r.MemCoverage = &memCoverage{}
		}
		r.Cases = []observation{}
		r.Limits = append(r.Limits, "heuristic_episodes", "autonomous_not_requested")
	}
	if o.report != "" {
		index, err := strconv.Atoi(o.gap)
		if err != nil || index < 1 || strconv.Itoa(index) != o.gap {
			return nil
		}
		data := readObservation(o.report, remaining)
		remaining -= int64(len(data))
		scope := o
		if paired {
			scope.source = "mem" // Require the report to bind the same space.
		}
		r.Follow = readFollow(data, index, scope)
		if r.Follow == nil {
			return nil
		}
		r.Limits = append(r.Limits, "report_not_reverified", "no_adoption_inferred")
	}
	if o.source == "alma" {
		var pages [][]byte
		for _, path := range paths {
			data := observationInput(path, remaining, stdin)
			if len(data) == 0 {
				return nil
			}
			remaining -= int64(len(data))
			pages = append(pages, data)
		}
		if !observeAlma(pages, o, r, &episodeStream{}) {
			return nil
		}
		r.Stats.finish()
		return r
	}
	var auditEng *traceAuditEngine
	if o.traceAudit {
		auditEng = newTraceAuditEngine()
	}
	for i, path := range paths {
		data := observationInput(path, remaining, stdin)
		if len(data) == 0 {
			return nil
		}
		remaining -= int64(len(data))
		var ep *episodeStream
		if o.episodes {
			ep = &episodeStream{}
		}
		space := o.space
		if paired {
			space = ""
		}
		id, c, when := decodeSource(data, o.source, o.project, space, ep)
		if paired && id != "" {
			mem := observationInput(o.contexts[0], remaining, stdin)
			r.Paired = pairEpisodes(data, mem, id, o, ep, r.Follow)
			if r.Paired == nil {
				return nil
			}
		}
		if len(paths) == 1 && ep != nil {
			r.sessionDigest = learnHash(id)
		}
		id = followSession(id)
		if id == "" {
			return nil
		}
		digest := sha256.Sum256(data)
		if prev, ok := seen[id]; ok {
			if prev != digest {
				return nil
			}
			r.Stats.Duplicates++
			continue
		}
		seen[id] = digest
		if auditEng != nil {
			switch o.source {
			case "claude-code":
				auditClaudeCodeBytes(data, o.project, i+1, auditEng)
			case "omp":
				auditOMPBytes(data, o.project, i+1, auditEng)
			case "codex":
				auditCodexBytes(data, o.project, i+1, auditEng)
			}
		}
		if ep == nil {
			r.addCase(i+1, id, when, c)
			continue
		}
		r.Sessions++
		ep.publish(r, i+1, id)
	}
	if auditEng != nil {
		r.TraceAudit = auditEng.finish()
	}
	r.Stats.finish()
	return r
}

func (r *observationReport) addCase(file int, id string, when time.Time, c observation) {
	c.Number = len(r.Cases) + 1
	c.File = file
	if c.Candidate && r.Follow != nil {
		c.Window = r.Follow.record(id, when, c)
	}
	r.Cases = append(r.Cases, c)
	// Eligibility here means membership of the provisional screening cohort only.
	t := loopTask{Eligibility: "unknown"}
	if c.Candidate {
		r.Candidates++
		shown, failure, outcome := "unknown", "unknown", "missing"
		if c.Order == "fail_first" {
			failure = "yes"
		} else if c.Order == "edit_first" {
			failure = "no"
		}
		t = loopTask{Eligibility: "eligible", Shown: &shown, Failure: &failure, Rework: &outcome}
		if n := uint32(len(c.Corrections)); n > 0 {
			t.Corrections = &n
		}
		if c.Rework {
			r.ReworkCandidates++
		}
	}
	r.Stats.add(t)
}

func observationInput(path string, remaining int64, stdin io.Reader) []byte {
	if path != "-" {
		return readObservation(path, remaining)
	}
	data, err := io.ReadAll(io.LimitReader(stdin, remaining+1))
	if err != nil || int64(len(data)) > remaining {
		return nil
	}
	return data
}

func readObservation(path string, remaining int64) []byte {
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Size() > remaining {
		return nil
	}
	f, err := openObservation(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(before, info) {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(f, remaining+1))
	if err != nil || int64(len(b)) != before.Size() {
		return nil
	}
	return b
}

type nativeRecord struct {
	Subtype   json.RawMessage `json:"subtype"`
	Type      string          `json:"type"`
	Session   string          `json:"sessionId"`
	CWD       string          `json:"cwd"`
	Sidechain bool            `json:"isSidechain"`
	Agent     string          `json:"agentId"`
	Meta      bool            `json:"isMeta"`
	Summary   bool            `json:"isCompactSummary"`
	Timestamp time.Time       `json:"timestamp"`
	UUID      string          `json:"uuid"`
	Parent    string          `json:"parentUuid"`
	Message   *struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type nativeBlock struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Input struct {
		Command string `json:"command"`
		Path    string `json:"file_path"`
		Old     string `json:"old_string"`
		New     string `json:"new_string"`
		Content string `json:"content"`
	} `json:"input"`
	Ref     string          `json:"tool_use_id"`
	Error   bool            `json:"is_error"`
	Content json.RawMessage `json:"content"`
}

func nativeBlocks(raw json.RawMessage) ([]nativeBlock, bool) {
	if len(raw) > 0 && raw[0] == '"' {
		var text string
		err := strict.Unmarshal(raw, &text)
		return []nativeBlock{{Type: "text", Text: text}}, err == nil
	}
	var bs []nativeBlock
	if strict.Unmarshal(raw, &bs) != nil || len(bs) == 0 {
		return nil, false
	}
	return bs, true
}

func screenLog(data []byte, project string, ep *episodeStream) (string, observation) {
	s := logScreen{episodes: ep}
	s.ids = map[string]bool{}
	var session, lastUUID string
	var lastTime time.Time
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(nil, 1<<20)
	for line := 1; scanner.Scan(); line++ {
		var e nativeRecord
		if strict.Unmarshal(scanner.Bytes(), &e) != nil || e.Type == "" || e.Sidechain || e.Agent != "" {
			return "", observation{}
		}
		if e.Session != "" {
			if strings.TrimSpace(e.Session) != e.Session || session != "" && session != e.Session {
				return "", observation{}
			}
			session = e.Session
		}
		if e.CWD != "" && e.CWD != project && !almaWithin(project, e.CWD) {
			return "", observation{}
		}
		if e.Type != "assistant" && e.Type != "user" {
			if e.Message != nil {
				return "", observation{}
			}
			switch e.Type {
			case "system":
				if e.Session == "" || e.CWD == "" {
					return "", observation{}
				}
				if ep != nil {
					var subtype string
					if len(e.Subtype) > 0 && strict.Unmarshal(e.Subtype, &subtype) != nil {
						return "", observation{}
					}
					if subtype == "compact_boundary" || e.Summary {
						ep.close(&s)
					}
				}
			case "progress", "attachment":
				if e.Session == "" || e.CWD == "" {
					return "", observation{}
				}
			case "queue-operation", "permission-mode", "ai-title", "last-prompt":
				if e.Session == "" {
					return "", observation{}
				}
			case "file-history-snapshot":
				// Modern Claude Code file snapshot metadata may omit sessionId and cwd.
			default:
				return "", observation{}
			}
			continue
		}
		if e.Session == "" || e.CWD == "" {
			return "", observation{}
		}
		if e.Message == nil || e.Message.Role != e.Type {
			return "", observation{}
		}
		if ep != nil {
			ep.eventTime(e.Timestamp, false)
			if e.Parent != "" && lastUUID != "" && e.Parent != lastUUID {
				ep.brokenChain = true
			}
		}
		if !lastTime.IsZero() && !e.Timestamp.After(lastTime) || e.Parent != "" && lastUUID != "" && e.Parent != lastUUID {
			s.ambiguous = true
		}
		lastTime, lastUUID = e.Timestamp, e.UUID
		bs, ok := nativeBlocks(e.Message.Content)
		if !ok {
			return "", observation{}
		}
		if e.Meta || e.Summary {
			if ep != nil {
				ep.close(&s)
			}
			s.ambiguous = true
			continue
		}
		for _, b := range bs {
			s.accept(e.Type, b, line, project)
		}
	}
	if scanner.Err() != nil || s.messages == 0 {
		return "", observation{}
	}
	if ep != nil {
		ep.close(&s)
		return session, observation{}
	}
	return session, s.finish()
}
