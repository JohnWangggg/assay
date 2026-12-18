package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/johnwangggg/assay/internal/hygiene"
	"github.com/johnwangggg/assay/internal/upstream"
)

// discoveredSession represents one local coding-agent session candidate found
// during zero-argument `assay check` auto-discovery. Raw paths stay internal
// and are never printed in default reports or JSON output.
type discoveredSession struct {
	Source      string
	Project     string
	ProjectName string
	Path        string
	ModTime     time.Time
	Size        int64
}

type checkSkillWarning struct {
	Upstream string `json:"upstream"`
	Skill    string `json:"skill"`
	Bytes    int    `json:"bytes"`
	Limit    int    `json:"limit"`
}

type checkReport struct {
	Status        string              `json:"status"` // "ok" | "no_sessions" | "unreadable"
	Source        string              `json:"source,omitempty"`
	ProjectName   string              `json:"project_name,omitempty"`
	GuardActive   bool                `json:"guard_active"`
	TraceAudit    *traceAuditReport   `json:"trace_audit,omitempty"`
	SkillWarnings []checkSkillWarning `json:"skill_warnings"`
	NextHint      string              `json:"next_hint,omitempty"`
}

func newCheckCmd() *cobra.Command {
	var project, lang, snapshotDir, retired string
	var last, yes, asJSON, artifacts bool
	cmd := &cobra.Command{
		Use:     "check",
		GroupID: "quickstart",
		Short:   "One-step health check for your latest AI coding session or auto-generated artifacts",
		Long: "Auto-discover recent Claude Code, Codex, or OMP sessions for the current project " +
			"(or let you pick from recent projects), run a read-only zero-LLM execution audit, " +
			"check cached upstream skills for 20K compaction risk, and print a plain-language summary.\n\n" +
			"With --artifacts, run a read-only zero-LLM hygiene audit across local auto-generated " +
			"rules, skills, crystals, Claude Code MEMORY.md, Cursor .mdc rules, and AGENTS.md.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if artifacts {
				return runCheckArtifactsCmd(cmd, project, lang, snapshotDir, retired, asJSON)
			}
			return runCheckCmd(cmd, project, lang, last, yes, asJSON)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Optional absolute project directory to check (default auto-detect)")
	cmd.Flags().BoolVar(&last, "last", false, "Check the most recent matching session without interactive selection")
	cmd.Flags().BoolVar(&yes, "yes", false, "Skip interactive read-only confirmation prompt")
	cmd.Flags().StringVar(&lang, "lang", "auto", "Output language: auto, zh, or en")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print one JSON health-check document")
	cmd.Flags().BoolVar(&artifacts, "artifacts", false, "Run read-only hygiene audit across local auto-generated rules, skills, crystals, and instruction docs")
	cmd.Flags().StringVar(&snapshotDir, "snapshot-dir", "", "Optional offline backup snapshot directory for deterministic --artifacts replay")
	cmd.Flags().StringVar(&retired, "retired", "", "Comma-separated retired repo/tool identifiers to flag during --artifacts audit")
	return cmd
}

func runCheckArtifactsCmd(cmd *cobra.Command, project, lang, snapshotDir, retired string, asJSON bool) error {
	zh := learnChinese(lang)
	proj := strings.TrimSpace(project)
	if proj == "" && strings.TrimSpace(snapshotDir) == "" {
		if cwd, err := os.Getwd(); err == nil {
			proj = cwd
		}
	}
	var retiredTerms []string
	for _, part := range strings.Split(retired, ",") {
		if t := strings.TrimSpace(part); t != "" {
			retiredTerms = append(retiredTerms, t)
		}
	}
	snap := hygiene.CollectLocal(hygiene.CollectOptions{
		ProjectDir:  proj,
		SnapshotDir: strings.TrimSpace(snapshotDir),
	})
	rep := hygiene.AnalyzeAll(snap, hygiene.Options{
		RetiredTerms: retiredTerms,
	})
	return emitArtifactsReport(cmd.OutOrStdout(), rep, zh, asJSON)
}

func emitArtifactsReport(w io.Writer, rep hygiene.Report, zh, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(rep)
	}
	pick := func(z, e string) string {
		if zh {
			return z
		}
		return e
	}

	fmt.Fprintln(w, pick(
		"Assay · 跨工具自生成资产只读体检（零 LLM · 绝不改写文件）",
		"Assay · Cross-Tool Auto-Generated Artifact Hygiene Check (zero-LLM, read-only)",
	))
	fmt.Fprintf(w, pick(
		"  📊 扫描汇总：共检查 %d 项资产 | 严重 %d · 警告 %d · 提示 %d",
		"  📊 Summary: %d artifact(s) scanned | %d critical · %d warn · %d info",
	), rep.Summary.TotalScanned, rep.Summary.Critical, rep.Summary.Warn, rep.Summary.Info)
	if rep.Summary.ActiveRuleBytes > 0 {
		fmt.Fprintf(w, pick(" | 活跃规则栈 %d B\n", " | active rules %d B\n"), rep.Summary.ActiveRuleBytes)
	} else {
		fmt.Fprintln(w)
	}

	if len(rep.Findings) == 0 {
		fmt.Fprintln(w, pick(
			"  🟢 全部健康：未发现作用域泄漏、20K/200 行截断风险、过时引用或跨工具重复。",
			"  🟢 All clear: no scope leaks, 20K/200-line truncation risks, stale references, or cross-tool duplicates found.",
		))
		return nil
	}

	limit := len(rep.Findings)
	if limit > 15 {
		limit = 15
	}
	for i := 0; i < limit; i++ {
		f := rep.Findings[i]
		icon := "ℹ️ "
		switch f.Severity {
		case hygiene.SeverityCritical:
			icon = "🔴"
		case hygiene.SeverityWarn:
			icon = "🟡"
		}
		metric := ""
		if f.Metric != "" {
			metric = " [" + f.Metric + "]"
		}
		fmt.Fprintf(w, "  %s (%s) %s%s — %s\n", icon, f.Category, f.Artifact, metric, f.Summary)
	}
	if len(rep.Findings) > limit {
		fmt.Fprintf(w, pick(
			"  … 另有 %d 条结果，运行 `assay check --artifacts --json` 查看完整清单。\n",
			"  … %d more finding(s); run `assay check --artifacts --json` for the complete list.\n",
		), len(rep.Findings)-limit)
	}
	return nil
}

func runCheckCmd(cmd *cobra.Command, project, lang string, last, yes, asJSON bool) error {
	zh := learnChinese(lang)
	pick := func(z, e string) string {
		if zh {
			return z
		}
		return e
	}

	home, _ := resolveHome(cmd)
	skillWarnings := scanCachedSkillCompactionWarnings(home)

	candidates := discoverLocalSessions()
	targetProj := strings.TrimSpace(project)
	if targetProj != "" {
		targetProj = filepath.Clean(targetProj)
	}
	cwd, _ := os.Getwd()
	if cwd != "" {
		cwd = filepath.Clean(cwd)
	}

	// Filter by explicit --project if given.
	projectMatches := func(c discoveredSession, dir string) bool {
		if c.Project == dir {
			return true
		}
		if c.ProjectName == "~" {
			return false
		}
		return almaWithin(dir, c.Project) || almaWithin(c.Project, dir)
	}
	var matched []discoveredSession
	if targetProj != "" {
		for _, c := range candidates {
			if projectMatches(c, targetProj) {
				matched = append(matched, c)
			}
		}
	} else {
		// Prefer sessions matching current working directory.
		if cwd != "" {
			for _, c := range candidates {
				if projectMatches(c, cwd) {
					matched = append(matched, c)
				}
			}
		}
		if len(matched) == 0 {
			matched = candidates
		}
	}

	if len(matched) == 0 {
		rep := checkReport{
			Status:        "no_sessions",
			SkillWarnings: skillWarnings,
			NextHint: pick(
				"尚未发现本机 Claude Code / Codex / OMP 会话记录；可先运行 `assay learn` 体验演示案例。",
				"No local Claude Code, Codex, or OMP sessions found yet; run `assay learn` to try the built-in demo.",
			),
		}
		return emitCheckReport(cmd.OutOrStdout(), rep, zh, asJSON)
	}

	chosen := matched[0]
	interactive := !asJSON && !last && guideTerminal(cmd)
	if interactive && targetProj == "" && len(matched) > 1 && (cwd == "" || !projectMatches(matched[0], cwd)) {
		limit := len(matched)
		if limit > 5 {
			limit = 5
		}
		fmt.Fprintln(cmd.OutOrStdout(), pick(
			"Assay · 一键项目体检（只读本地检查，绝不上传或改写文件）",
			"Assay · One-step Health Check (read-only local scan, zero upload)",
		))
		for i := 0; i < limit; i++ {
			c := matched[i]
			fmt.Fprintf(cmd.OutOrStdout(), "  [%d] %s  (%s · %s)\n", i+1, c.ProjectName, friendlySourceName(c.Source), friendlyAge(c.ModTime, zh))
		}
		fmt.Fprint(cmd.OutOrStdout(), pick(
			fmt.Sprintf("选择项目编号 [1-%d]（回车默认 1，输入 q 退出）> ", limit),
			fmt.Sprintf("Pick project [1-%d] (Enter for 1, q to quit) > ", limit),
		))
		sc := bufio.NewScanner(cmd.InOrStdin())
		if !sc.Scan() {
			return nil
		}
		ans := strings.TrimSpace(sc.Text())
		if strings.EqualFold(ans, "q") {
			return nil
		}
		if ans != "" {
			idx, err := strconv.Atoi(ans)
			if err != nil || idx < 1 || idx > limit {
				return withCode(2, "check: invalid selection")
			}
			chosen = matched[idx-1]
		}
	} else if interactive && !yes {
		fmt.Fprintf(cmd.OutOrStdout(), pick(
			"即将只读体检「%s」（%s · %s），不上传也不改写任何文件。继续？[Y/n] > ",
			"Ready to run read-only check on %q (%s · %s); zero upload or file writes. Continue? [Y/n] > ",
		), chosen.ProjectName, friendlySourceName(chosen.Source), friendlyAge(chosen.ModTime, zh))
		sc := bufio.NewScanner(cmd.InOrStdin())
		if sc.Scan() {
			ans := strings.ToLower(strings.TrimSpace(sc.Text()))
			if ans == "n" || ans == "no" || ans == "q" {
				return nil
			}
		}
	}

	rep := evaluateDiscoveredSession(home, chosen, skillWarnings, zh)
	return emitCheckReport(cmd.OutOrStdout(), rep, zh, asJSON)
}

func evaluateDiscoveredSession(home string, chosen discoveredSession, skillWarnings []checkSkillWarning, zh bool) checkReport {
	pick := func(z, e string) string {
		if zh {
			return z
		}
		return e
	}
	obs := observeFiles([]string{chosen.Path}, observeOptions{
		source:     chosen.Source,
		project:    chosen.Project,
		traceAudit: true,
	}, nil)

	guardActive := isAnyGuardActive(chosen.Project)
	if obs == nil || obs.TraceAudit == nil {
		return checkReport{
			Status:        "unreadable",
			Source:        chosen.Source,
			ProjectName:   chosen.ProjectName,
			GuardActive:   guardActive,
			SkillWarnings: skillWarnings,
			NextHint: pick(
				"该会话包含跨项目写入或未完成的日志结构，已按安全边界跳过；可在目标项目目录运行 `assay guard on` 开启运行期保护。",
				"This session included out-of-project writes or an incomplete log structure and was safely skipped; run `assay guard on` inside your project to enable runtime protection.",
			),
		}
	}

	hint := ""
	s := obs.TraceAudit.Summary
	if !guardActive && (s.UnverifiedProdEpochs > 0 || s.TargetedOnlyProdEpochs > 0 || s.Violations > 0) {
		hint = pick(
			"建议：在项目目录运行 `assay guard on` 开启防改坏守卫（随时可 `assay guard off` 一键无痕关闭）。",
			"Tip: run `assay guard on` in this project to enable automatic verification guardrails (removable anytime via `assay guard off`).",
		)
	} else if !guardActive {
		hint = pick(
			"表现很稳！如需在后续开发中自动提醒防漏测，可随时运行 `assay guard on`。",
			"Looking solid! Run `assay guard on` anytime if you want automatic test-verification guardrails on future edits.",
		)
	}

	return checkReport{
		Status:        "ok",
		Source:        chosen.Source,
		ProjectName:   chosen.ProjectName,
		GuardActive:   guardActive,
		TraceAudit:    obs.TraceAudit,
		SkillWarnings: skillWarnings,
		NextHint:      hint,
	}
}

func emitCheckReport(w io.Writer, rep checkReport, zh, asJSON bool) error {
	if rep.SkillWarnings == nil {
		rep.SkillWarnings = []checkSkillWarning{}
	}
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(rep)
	}
	pick := func(z, e string) string {
		if zh {
			return z
		}
		return e
	}

	if rep.Status == "no_sessions" {
		fmt.Fprintln(w, pick("Assay · 项目体检", "Assay · Health Check"))
		fmt.Fprintln(w, "  ℹ️  "+rep.NextHint)
		printSkillWarningsCard(w, rep.SkillWarnings, zh)
		return nil
	}

	fmt.Fprintf(w, pick(
		"Assay · 项目体检：%s（%s）\n",
		"Assay · Health Check: %s (%s)\n",
	), rep.ProjectName, friendlySourceName(rep.Source))

	if rep.Status != "ok" || rep.TraceAudit == nil {
		fmt.Fprintln(w, "  ⚠️  "+rep.NextHint)
		printSkillWarningsCard(w, rep.SkillWarnings, zh)
		return nil
	}

	s := rep.TraceAudit.Summary
	// 1. Post-edit test verification summary (plain language).
	if s.ProdEpochs == 0 {
		fmt.Fprintf(w, pick(
			"  🔵 代码验证：本次会话未检测到源码修改（共观察 %d 个任务周期，%d 次测试运行）。\n",
			"  🔵 Verification: no production source edits detected (%d task epoch(s), %d test run(s)).\n",
		), s.Epochs, s.TestRuns)
	} else if s.UnverifiedProdEpochs == 0 && s.TargetedOnlyProdEpochs == 0 {
		fmt.Fprintf(w, pick(
			"  🟢 代码验证：非常稳！全部 %d 个源码改动周期都在收尾时跑通了全套测试（共 %d 次测试）。\n",
			"  🟢 Verification: solid! All %d code-edit epoch(s) finished with a passing full test suite (%d test run(s)).\n",
		), s.ProdEpochs, s.TestRuns)
	} else {
		fmt.Fprintf(w, pick(
			"  🟡 代码验证：%d 个源码改动周期中，%d 个收尾跑通全套，%d 个仅跑了局部测试，%d 个改完未通过/未跑全套。\n",
			"  🟡 Verification: across %d code-edit epoch(s), %d finished full-suite green, %d ran targeted tests only, %d ended unverified/failing.\n",
		), s.ProdEpochs, s.VerifiedProdEpochs, s.TargetedOnlyProdEpochs, s.UnverifiedProdEpochs)
	}

	// 2. Discipline & honest uncertainty summary.
	if s.Violations == 0 && s.Unknowns == 0 {
		fmt.Fprintln(w, pick(
			"  🟢 开发纪律：未发现跳过先复现测试或虚假宣称通过的情况。",
			"  🟢 Discipline: no skipped test-first steps or unverified pass claims detected.",
		))
	} else {
		if s.Violations > 0 {
			redCount := s.ByRule["red_before_prod_edit"]
			other := s.Violations - redCount
			if redCount > 0 && other == 0 {
				fmt.Fprintf(w, pick(
					"  🟡 流程提醒：有 %d 个周期在未先看到失败测试前就修改了源码（若属新建功能脚手架可忽略，若属修 Bug 建议先写失败测试）。\n",
					"  🟡 Workflow note: %d epoch(s) edited source code before seeing a failing test (normal for greenfield scaffolding; for bugfixes, prefer Red-first).\n",
				), redCount)
			} else {
				fmt.Fprintf(w, pick(
					"  🟡 流程提醒：检出 %d 条纪律提醒（先改后测 %d 条，其他验证提醒 %d 条）。\n",
					"  🟡 Workflow note: %d finding(s) (%d edit-before-red, %d other verification checks).\n",
				), s.Violations, redCount, other)
			}
		}
		if s.Unknowns > 0 {
			fmt.Fprintf(w, pick(
				"  ℹ️  诚实留白：有 %d 处因会话压缩或输出截断无法追溯，已标为“未知”，未做猜测误判。\n",
				"  ℹ️  Honest uncertainty: %d check(s) crossed compaction or truncated output and were marked unknown instead of guessed.\n",
			), s.Unknowns)
		}
	}

	// 3. Guard status.
	if rep.GuardActive {
		fmt.Fprintln(w, pick(
			"  🛡️  防改坏守卫：已开启（可随时 `assay guard off` 一键关闭）。",
			"  🛡️  Runtime guard: ON (disable anytime via `assay guard off`).",
		))
	} else {
		fmt.Fprintln(w, pick(
			"  🛡️  防改坏守卫：未开启。",
			"  🛡️  Runtime guard: OFF.",
		))
	}

	// 4. Upstream 20K compaction cliff warnings.
	printSkillWarningsCard(w, rep.SkillWarnings, zh)

	if rep.NextHint != "" {
		fmt.Fprintln(w, "  💡 "+rep.NextHint)
	}
	return nil
}

func printSkillWarningsCard(w io.Writer, warnings []checkSkillWarning, zh bool) {
	if len(warnings) == 0 {
		return
	}
	if zh {
		fmt.Fprintf(w, "  ⚠️  技能体积预警：发现 %d 个缓存技能接近/超过宿主 20K 压缩截断上限：\n", len(warnings))
		for _, sw := range warnings {
			fmt.Fprintf(w, "      - %s/%s（%d / %d 字节）\n", sw.Upstream, sw.Skill, sw.Bytes, sw.Limit)
		}
	} else {
		fmt.Fprintf(w, "  ⚠️  Skill size warning: %d cached skill(s) near/over the 20K host compaction limit:\n", len(warnings))
		for _, sw := range warnings {
			fmt.Fprintf(w, "      - %s/%s (%d / %d bytes)\n", sw.Upstream, sw.Skill, sw.Bytes, sw.Limit)
		}
	}
}

func scanCachedSkillCompactionWarnings(home string) []checkSkillWarning {
	if strings.TrimSpace(home) == "" {
		return nil
	}
	seen := map[string]bool{}
	var out []checkSkillWarning
	for _, kind := range []string{"fetched", "bases"} {
		root := filepath.Join(home, "cache", kind)
		upEntries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, up := range upEntries {
			if !up.IsDir() {
				continue
			}
			skEntries, err := os.ReadDir(filepath.Join(root, up.Name()))
			if err != nil {
				continue
			}
			for _, sk := range skEntries {
				if !sk.IsDir() {
					continue
				}
				key := up.Name() + "/" + sk.Name()
				if seen[key] {
					continue
				}
				p := filepath.Join(root, up.Name(), sk.Name(), upstream.SkillFileName)
				info, err := os.Stat(p)
				if err != nil || !info.Mode().IsRegular() {
					continue
				}
				seen[key] = true
				if int(info.Size()) >= upstream.CompactionWarnBytes {
					out = append(out, checkSkillWarning{
						Upstream: up.Name(),
						Skill:    sk.Name(),
						Bytes:    int(info.Size()),
						Limit:    upstream.CompactionLimitBytes,
					})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Skill < out[j].Skill
	})
	return out
}

func discoverLocalSessions() []discoveredSession {
	userHome, _ := os.UserHomeDir()
	claudeDir := os.Getenv("ASSAY_CLAUDE_DIR")
	if claudeDir == "" && userHome != "" {
		claudeDir = filepath.Join(userHome, ".claude", "projects")
	}
	ompDir := os.Getenv("ASSAY_OMP_DIR")
	if ompDir == "" && userHome != "" {
		ompDir = filepath.Join(userHome, ".omp", "agent", "sessions")
	}
	codexDir := os.Getenv("ASSAY_CODEX_DIR")
	if codexDir == "" && userHome != "" {
		codexDir = filepath.Join(userHome, ".codex", "sessions")
	}

	bestByKey := map[string]discoveredSession{}
	consider := func(source, path string, info fs.FileInfo) {
		if info == nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > (32<<20) {
			return
		}
		proj := peekSessionProject(source, path)
		if proj == "" || isEphemeralTempPath(proj) {
			return
		}
		proj = filepath.Clean(proj)
		projName := filepath.Base(proj)
		if userHome != "" && proj == filepath.Clean(userHome) {
			projName = "~"
		}
		key := source + "\x00" + proj
		prev, exists := bestByKey[key]
		if !exists || info.ModTime().After(prev.ModTime) {
			bestByKey[key] = discoveredSession{
				Source:      source,
				Project:     proj,
				ProjectName: projName,
				Path:        path,
				ModTime:     info.ModTime(),
				Size:        info.Size(),
			}
		}
	}

	scanFlat2 := func(source, root string) {
		if root == "" {
			return
		}
		dirs, err := os.ReadDir(root)
		if err != nil {
			return
		}
		for _, d := range dirs {
			if !d.IsDir() {
				continue
			}
			files, err := os.ReadDir(filepath.Join(root, d.Name()))
			if err != nil {
				continue
			}
			for _, f := range files {
				if f.IsDir() || !strings.HasSuffix(f.Name(), ".jsonl") {
					continue
				}
				full := filepath.Join(root, d.Name(), f.Name())
				info, err := os.Lstat(full)
				if err == nil {
					consider(source, full, info)
				}
			}
		}
	}

	scanFlat2("claude-code", claudeDir)
	scanFlat2("omp", ompDir)
	if codexDir != "" {
		_ = filepath.WalkDir(codexDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".jsonl") {
				return nil
			}
			info, err := os.Lstat(path)
			if err == nil {
				consider("codex", path, info)
			}
			return nil
		})
	}

	out := make([]discoveredSession, 0, len(bestByKey))
	for _, s := range bestByKey {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		iHome := out[i].ProjectName == "~"
		jHome := out[j].ProjectName == "~"
		if iHome != jHome {
			return !iHome
		}
		return out[i].ModTime.After(out[j].ModTime)
	})
	return out
}

func isEphemeralTempPath(p string) bool {
	if os.Getenv("ASSAY_ALLOW_TEMP_DISCOVERY") == "1" {
		return false
	}
	slash := filepath.ToSlash(filepath.Clean(p))
	return strings.HasPrefix(slash, "/tmp/") ||
		slash == "/tmp" ||
		strings.HasPrefix(slash, "/private/tmp/") ||
		strings.HasPrefix(slash, "/private/var/folders/") ||
		strings.HasPrefix(slash, "/var/folders/")
}

func peekSessionProject(source, path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for i := 0; i < 64 && sc.Scan(); i++ {
		line := sc.Bytes()
		switch source {
		case "claude-code":
			var rec struct {
				CWD string `json:"cwd"`
			}
			if json.Unmarshal(line, &rec) == nil && filepath.IsAbs(rec.CWD) {
				return rec.CWD
			}
		case "omp":
			var rec struct {
				Type string `json:"type"`
				CWD  string `json:"cwd"`
			}
			if json.Unmarshal(line, &rec) == nil && rec.Type == "session" && filepath.IsAbs(rec.CWD) {
				return rec.CWD
			}
		case "codex":
			var rec struct {
				Type    string `json:"type"`
				Payload struct {
					CWD string `json:"cwd"`
				} `json:"payload"`
			}
			if json.Unmarshal(line, &rec) == nil && rec.Type == "session_meta" && filepath.IsAbs(rec.Payload.CWD) {
				return rec.Payload.CWD
			}
		}
	}
	return ""
}

func friendlySourceName(source string) string {
	switch source {
	case "claude-code":
		return "Claude Code"
	case "omp":
		return "OMP"
	case "codex":
		return "Codex"
	case "alma":
		return "Alma"
	default:
		return source
	}
}

func friendlyAge(t time.Time, zh bool) string {
	d := time.Since(t)
	if d < 0 {
		d = 0
	}
	switch {
	case d < 2*time.Minute:
		if zh {
			return "刚刚"
		}
		return "just now"
	case d < time.Hour:
		m := int(d.Minutes())
		if zh {
			return fmt.Sprintf("%d 分钟前", m)
		}
		return fmt.Sprintf("%dm ago", m)
	case d < 24*time.Hour:
		h := int(d.Hours())
		if zh {
			return fmt.Sprintf("%d 小时前", h)
		}
		return fmt.Sprintf("%dh ago", h)
	default:
		days := int(d.Hours() / 24)
		if zh {
			return fmt.Sprintf("%d 天前", days)
		}
		return fmt.Sprintf("%dd ago", days)
	}
}
