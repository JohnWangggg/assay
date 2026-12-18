package appui

import "strings"

// QuickstartProject is one auto-discovered local project candidate shown in the
// minimal home view. Path stays internal to the backend callback and is never
// rendered verbatim in the window.
type QuickstartProject struct {
	Name   string
	Source string
	Age    string
	Path   string
}

// QuickstartCheckResult is the plain-language summary rendered inside Card 1.
type QuickstartCheckResult struct {
	Full, Targeted, Unverified, Unknowns int
	Status                               string // "ok" | "no_sessions" | "unreadable"
	ProjectName                          string
	SourceLabel                          string
	Badge                                string // e.g. "稳健"/"Healthy" | "需关注"/"Needs review" | ...
	Severity                             string // "good" | "warn" | "muted"
	Headline                             string
	Detail                               string
	NextHint                             string
}

// QuickstartGuardHost reports one host's project-local guardrail state.
type QuickstartGuardHost struct {
	Target     string // "claude-code" | "codex" | "omp"
	Label      string // "Claude Code" | "Codex" | "OMP"
	Active     bool
	ConfigFile string // relative sidecar path only
}

// QuickstartGuardState is the project-scoped guard status rendered in Card 2.
type QuickstartGuardState struct {
	ProjectName   string
	ProjectPath   string
	AnyActive     bool
	DefaultTarget string
	Hosts         []QuickstartGuardHost
}

// QuickstartSkillWarning is one cached skill near/over the 20K compaction limit.
type QuickstartSkillWarning struct {
	Upstream string
	Skill    string
	Bytes    int
	Limit    int
}

// QuickstartAppliedEntry is one applied skill patch from the append-only ledger.
type QuickstartAppliedEntry struct {
	Stamp string
	Skill string
	Date  string
}

// QuickstartSkillsState is the skill-health and rollback summary rendered in Card 3.
type QuickstartSkillsState struct {
	CachedCount   int
	Warnings      []QuickstartSkillWarning
	RecentApplies []QuickstartAppliedEntry
	LatestStamp   string
}

// QuickstartBackend connects the three-card home view to the CLI's real
// zero-LLM check, reversible project-local guard toggle, and rollback engines
// without creating a package import cycle.
type QuickstartBackend struct {
	ListProjects   func() []QuickstartProject
	RunCheck       func(projectPath string, zh bool) QuickstartCheckResult
	GuardStatus    func(projectPath string) QuickstartGuardState
	GuardToggle    func(projectPath, target string, enable, zh bool) (QuickstartGuardState, string, error)
	SkillsState    func() QuickstartSkillsState
	RollbackLatest func(stamp string, zh bool) (string, error)
}

type quickstartState struct {
	backend        *QuickstartBackend
	zh             bool
	projects       []QuickstartProject
	selectedProj   int
	checkResult    QuickstartCheckResult
	hasChecked     bool
	guardState     QuickstartGuardState
	selectedHost   int
	guardNotice    string
	guardNoticeErr bool
	skillsState    QuickstartSkillsState
	pendingGuard   *guardIntent
	pendingStamp   string
	confirmUndo    bool
	expanded       bool
	undoNotice     string
	undoNoticeErr  bool
}

func newQuickstartState(backend *QuickstartBackend, zh bool) *quickstartState {
	s := &quickstartState{backend: backend, zh: zh}
	s.refresh()
	return s
}

type guardIntent struct {
	path, target, config string
	enable               bool
}

func (s *quickstartState) setLang(zh bool) {
	if s.zh == zh {
		return
	}
	s.zh = zh
	s.undoNotice, s.undoNoticeErr = "", false
	s.loadForSelectedProject(s.currentHostTarget())
}

func (s *quickstartState) currentProjectPath() string {
	if s.selectedProj < 0 || s.selectedProj >= len(s.projects) {
		return ""
	}
	return s.projects[s.selectedProj].Path
}

func (s *quickstartState) host() QuickstartGuardHost {
	if s.selectedHost < 0 || s.selectedHost >= len(s.guardState.Hosts) {
		return QuickstartGuardHost{}
	}
	return s.guardState.Hosts[s.selectedHost]
}

func (s *quickstartState) currentHostTarget() string { return s.host().Target }
func (s *quickstartState) currentHostActive() bool   { return s.host().Active }

// A refresh can reorder hosts. Never carry an index across snapshots.
func (s *quickstartState) syncHost(preferred string) {
	s.selectedHost = 0
	for i, h := range s.guardState.Hosts {
		if preferred != "" && h.Target == preferred {
			s.selectedHost = i
			return
		}
	}
	for i, h := range s.guardState.Hosts {
		if h.Active {
			s.selectedHost = i
			return
		}
		if h.Target == s.guardState.DefaultTarget {
			s.selectedHost = i
		}
	}
}

func (s *quickstartState) selectHost(idx int) {
	if idx < 0 || idx >= len(s.guardState.Hosts) || idx == s.selectedHost {
		return
	}
	s.cancelUndo()
	s.selectedHost = idx
	s.guardNotice, s.guardNoticeErr = "", false
}

func (s *quickstartState) refresh() {
	s.cancelUndo()
	if s.backend == nil {
		return
	}
	prev, target := s.currentProjectPath(), s.currentHostTarget()
	if s.backend.ListProjects != nil {
		s.projects = s.backend.ListProjects()
	}
	s.selectedProj = 0
	for i, p := range s.projects {
		if p.Path == prev {
			s.selectedProj = i
			break
		}
	}
	if prev != s.currentProjectPath() {
		target = ""
	}
	s.loadForSelectedProject(target)
	s.refreshSkills()
}

func (s *quickstartState) refreshSkills() {
	s.expanded = false
	s.undoNotice, s.undoNoticeErr = "", false
	if s.backend != nil && s.backend.SkillsState != nil {
		s.skillsState = s.backend.SkillsState()
	}
}

func (s *quickstartState) selectProject(idx int) {
	if idx < 0 || idx >= len(s.projects) || idx == s.selectedProj {
		return
	}
	s.selectedProj = idx
	s.loadForSelectedProject("")
}

func (s *quickstartState) loadForSelectedProject(preferred string) {
	s.cancelUndo()
	s.guardNotice, s.guardNoticeErr = "", false
	s.guardState = QuickstartGuardState{}
	s.checkResult, s.hasChecked = QuickstartCheckResult{}, false
	if s.backend == nil {
		return
	}
	proj := s.currentProjectPath()
	if s.backend.RunCheck != nil {
		s.checkResult = s.backend.RunCheck(proj, s.zh)
		s.hasChecked = true
	}
	// The backend can resolve a blank path to the working directory. That
	// fallback is not consent to edit a project the user cannot see.
	if strings.TrimSpace(proj) != "" && s.backend.GuardStatus != nil {
		s.guardState = s.backend.GuardStatus(proj)
		s.syncHost(preferred)
	}
}

func (s *quickstartState) runCheckNow() {
	s.loadForSelectedProject(s.currentHostTarget())
	s.refreshSkills()
}

func (s *quickstartState) intent() (guardIntent, bool) {
	path, h := s.currentProjectPath(), s.host()
	if strings.TrimSpace(path) == "" || strings.TrimSpace(h.Target) == "" || h.Target == "auto" ||
		(s.guardState.ProjectPath != "" && s.guardState.ProjectPath != path) {
		return guardIntent{}, false
	}
	return guardIntent{path, h.Target, h.ConfigFile, !h.Active}, true
}

func (s *quickstartState) requestGuard() {
	s.cancelUndo()
	if action, ok := s.intent(); ok && s.backend != nil && s.backend.GuardToggle != nil {
		s.pendingGuard = &action
		s.guardNotice, s.guardNoticeErr = "", false
	}
}

func (s *quickstartState) toggleGuard() {
	pending := s.pendingGuard
	s.cancelUndo()
	action, ok := s.intent()
	if !ok || pending == nil || *pending != action || s.backend == nil || s.backend.GuardToggle == nil {
		return
	}
	next, msg, err := s.backend.GuardToggle(action.path, action.target, action.enable, s.zh)
	if err != nil {
		s.guardNotice, s.guardNoticeErr = err.Error(), true
		return
	}
	s.guardState = next
	s.syncHost(action.target)
	s.guardNotice, s.guardNoticeErr = msg, false
}

func (s *quickstartState) requestUndo() {
	s.cancelUndo()
	if strings.TrimSpace(s.skillsState.LatestStamp) == "" || s.backend == nil || s.backend.RollbackLatest == nil {
		return
	}
	s.pendingStamp = s.skillsState.LatestStamp
	s.confirmUndo = true
	s.undoNotice, s.undoNoticeErr = "", false
}

// Navigation calls this shared exit point for both inline confirmations.
func (s *quickstartState) cancelUndo() {
	s.pendingGuard = nil
	s.pendingStamp, s.confirmUndo = "", false
}

func (s *quickstartState) confirmRollback(onReload func()) {
	stamp, armed := s.pendingStamp, s.confirmUndo
	s.cancelUndo()
	if !armed || stamp == "" || stamp != s.skillsState.LatestStamp || s.backend == nil || s.backend.RollbackLatest == nil {
		return
	}
	msg, err := s.backend.RollbackLatest(stamp, s.zh)
	if err != nil {
		s.undoNotice, s.undoNoticeErr = err.Error(), true
		return
	}
	s.refreshSkills()
	s.undoNotice, s.undoNoticeErr = msg, false
	if onReload != nil {
		onReload()
	}
}
