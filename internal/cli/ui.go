package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/johnwangggg/assay/internal/appui"
	"github.com/johnwangggg/assay/internal/upstream"
)

// newUiCmd opens the native desktop window. It starts on the three-card
// quickstart home (health check, project-local guard toggle, skill health &
// one-click rollback) while keeping the read-only evidence views available
// under the collapsible sidebar section.
func newUiCmd() *cobra.Command {
	var project, lang string
	cmd := &cobra.Command{
		Use:   "ui",
		Short: "Open the native desktop window (3-card quickstart + evidence views)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUICmd(cmd, project, lang)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Optional project directory to pre-select in the quickstart cards")
	cmd.Flags().StringVar(&lang, "lang", "auto", "UI language: auto, zh, or en")
	return cmd
}

func runUICmd(cmd *cobra.Command, project, lang string) error {
	home, err := resolveHome(cmd)
	if err != nil {
		return err
	}
	backend := buildUIBackend(home, project)
	return appui.RunWithOptions(home, lang, backend, Version)
}

func launchedFromAppBundle() bool {
	if os.Getenv("COLLIDER_APP_BUNDLE") == "1" {
		return true
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return strings.Contains(filepath.ToSlash(exe), ".app/Contents/MacOS/")
}

func buildUIBackend(home, explicitProject string) *appui.QuickstartBackend {
	userHome, _ := os.UserHomeDir()
	cleanUserHome := ""
	if userHome != "" {
		cleanUserHome = filepath.Clean(userHome)
	}
	cleanExplicit := strings.TrimSpace(explicitProject)
	if cleanExplicit != "" {
		if abs, err := filepath.Abs(cleanExplicit); err == nil {
			cleanExplicit = abs
		}
	}

	projectDisplayName := func(p string) string {
		c := filepath.Clean(p)
		if cleanUserHome != "" && c == cleanUserHome {
			return "~"
		}
		return filepath.Base(c)
	}

	resolveUIProject := func(projectPath string) string {
		if strings.TrimSpace(projectPath) != "" {
			return filepath.Clean(projectPath)
		}
		if cleanExplicit != "" {
			return cleanExplicit
		}
		return ""
	}

	return &appui.QuickstartBackend{
		ListProjects: func() []appui.QuickstartProject {
			candidates := discoverLocalSessions()
			seen := map[string]bool{}
			var out []appui.QuickstartProject
			if cleanExplicit != "" {
				seen[cleanExplicit] = true
				src := ""
				age := ""
				for _, c := range candidates {
					if c.Project == cleanExplicit {
						src = friendlySourceName(c.Source)
						age = friendlyAge(c.ModTime, true)
						break
					}
				}
				out = append(out, appui.QuickstartProject{
					Name:   projectDisplayName(cleanExplicit),
					Source: src,
					Age:    age,
					Path:   cleanExplicit,
				})
			}
			for _, c := range candidates {
				if seen[c.Project] {
					continue
				}
				seen[c.Project] = true
				out = append(out, appui.QuickstartProject{
					Name:   c.ProjectName,
					Source: friendlySourceName(c.Source),
					Age:    friendlyAge(c.ModTime, true),
					Path:   c.Project,
				})
				if len(out) >= 5 {
					break
				}
			}
			return out
		},

		RunCheck: func(projectPath string, zh bool) appui.QuickstartCheckResult {
			candidates := discoverLocalSessions()
			target := resolveUIProject(projectPath)
			var chosen *discoveredSession
			if target != "" {
				for i := range candidates {
					c := candidates[i]
					// A nested workspace can use a different host and its own guard.
					if c.Project == target {
						chosen = &c
						break
					}
				}
			}
			if chosen == nil {
				if zh {
					return appui.QuickstartCheckResult{
						Status:      "no_sessions",
						ProjectName: projectDisplayName(resolveUIProject(target)),
						Badge:       "暂无会话",
						Severity:    "muted",
						Headline:    "暂未在该项目发现本机 Claude Code / Codex / OMP 会话记录。",
						NextHint:    "可先使用 AI 助手编写一段代码，或在终端运行 `assay learn` 体验演示案例。",
					}
				}
				return appui.QuickstartCheckResult{
					Status:      "no_sessions",
					ProjectName: projectDisplayName(resolveUIProject(target)),
					Badge:       "No sessions",
					Severity:    "muted",
					Headline:    "No local Claude Code, Codex, or OMP sessions found for this project yet.",
					NextHint:    "Run a coding session first, or try `assay learn` in a terminal for a built-in demo.",
				}
			}
			warnings := scanCachedSkillCompactionWarnings(home)
			rep := evaluateDiscoveredSession(home, *chosen, warnings, zh)
			return checkReportToUI(rep, zh)
		},

		GuardStatus: func(projectPath string) appui.QuickstartGuardState {
			proj := resolveUIProject(projectPath)
			if !validUIGuardProject(proj, cleanUserHome) {
				return appui.QuickstartGuardState{}
			}
			return buildGuardUIState(proj, projectDisplayName)
		},

		GuardToggle: func(projectPath, target string, enable, zh bool) (appui.QuickstartGuardState, string, error) {
			proj := resolveUIProject(projectPath)
			if strings.TrimSpace(projectPath) == "" || !validUIGuardProject(proj, cleanUserHome) ||
				(target != "claude-code" && target != "codex" && target != "omp") {
				if zh {
					return appui.QuickstartGuardState{}, "", fmt.Errorf("未识别到目标项目目录")
				}
				return appui.QuickstartGuardState{}, "", fmt.Errorf("could not resolve target project directory")
			}
			tgt, err := resolveGuardTarget(proj, target)
			if err != nil {
				return buildGuardUIState(proj, projectDisplayName), "", err
			}
			// A project-local config directory may itself link to a shared host config.
			for p := filepath.Join(proj, guardConfigRelPath(tgt)); p != proj; p = filepath.Dir(p) {
				fi, statErr := os.Lstat(p)
				if os.IsNotExist(statErr) {
					continue
				}
				if statErr != nil || fi.Mode()&os.ModeSymlink != 0 {
					if zh {
						return appui.QuickstartGuardState{}, "", fmt.Errorf("配置路径不可访问或包含符号链接，未修改")
					}
					return appui.QuickstartGuardState{}, "", fmt.Errorf("config path inaccessible or symlinked; no changes made")
				}
			}
			if enable {
				rep, err := enableGuardCore(home, proj, tgt, "assay", 2)
				if err != nil {
					return buildGuardUIState(proj, projectDisplayName), "", err
				}
				var msg string
				if zh {
					msg = fmt.Sprintf("已为「%s」开启 %s 防改坏守卫（写入 %s，已自动备份原文件）。",
						projectDisplayName(proj), friendlySourceName(tgt), rep.ConfigFile)
				} else {
					msg = fmt.Sprintf("Enabled %s guardrail for %q (wrote %s with automatic pre-guard backup).",
						friendlySourceName(tgt), projectDisplayName(proj), rep.ConfigFile)
				}
				return buildGuardUIState(proj, projectDisplayName), msg, nil
			}
			rep, err := disableGuardCore(home, proj, tgt)
			if err != nil {
				return buildGuardUIState(proj, projectDisplayName), "", err
			}
			var msg string
			if zh {
				msg = fmt.Sprintf("已关闭「%s」的 %s 防改坏守卫并无痕恢复 %s。",
					projectDisplayName(proj), friendlySourceName(tgt), rep.ConfigFile)
				if rep.Action == "already_off" {
					msg = fmt.Sprintf("「%s」的 %s 防改坏守卫当前本就是关闭状态。",
						projectDisplayName(proj), friendlySourceName(tgt))
				}
			} else {
				msg = fmt.Sprintf("Disabled %s guardrail for %q and cleanly restored %s.",
					friendlySourceName(tgt), projectDisplayName(proj), rep.ConfigFile)
				if rep.Action == "already_off" {
					msg = fmt.Sprintf("%s guardrail for %q is already off.",
						friendlySourceName(tgt), projectDisplayName(proj))
				}
			}
			return buildGuardUIState(proj, projectDisplayName), msg, nil
		},

		SkillsState: func() appui.QuickstartSkillsState {
			cachedCount := countCachedSkills(home)
			rawWarnings := scanCachedSkillCompactionWarnings(home)
			warnings := make([]appui.QuickstartSkillWarning, 0, len(rawWarnings))
			for _, w := range rawWarnings {
				warnings = append(warnings, appui.QuickstartSkillWarning{
					Upstream: w.Upstream,
					Skill:    w.Skill,
					Bytes:    w.Bytes,
					Limit:    w.Limit,
				})
			}

			applied := readJSONL[appliedEntry](filepath.Join(home, "state", "applied.jsonl"))
			recent := make([]appui.QuickstartAppliedEntry, 0, 3)
			for i := len(applied) - 1; i >= 0 && len(recent) < 3; i-- {
				date := applied[i].At
				if len(date) >= 10 {
					date = date[:10]
				}
				recent = append(recent, appui.QuickstartAppliedEntry{
					Skill: applied[i].Skill,
					Date:  date,
				})
			}

			return appui.QuickstartSkillsState{
				CachedCount:   cachedCount,
				Warnings:      warnings,
				RecentApplies: recent,
				LatestStamp:   latestUIRollbackStamp(home),
			}
		},

		RollbackLatest: func(stamp string, zh bool) (string, error) {
			if strings.TrimSpace(stamp) == "" {
				if zh {
					return "", fmt.Errorf("当前没有可回滚的历史快照")
				}
				return "", fmt.Errorf("no rollback history stamp available")
			}
			release, err := lockRun(home, false)
			if err != nil {
				return "", err
			}
			defer release()
			// Another apply may have committed since the user saw this stamp.
			if stamp != latestUIRollbackStamp(home) {
				if zh {
					return "", fmt.Errorf("回滚历史已变化，未作修改。请刷新后重新确认")
				}
				return "", fmt.Errorf("rollback history changed; no changes made. Please refresh and confirm again")
			}
			var out bytes.Buffer
			if err := rollbackStamp(&out, home, stamp, false); err != nil {
				return "", err
			}
			if zh {
				return fmt.Sprintf("已按历史快照 %s 完成回滚。", stamp), nil
			}
			return fmt.Sprintf("Rolled back cleanly using history stamp %s.", stamp), nil
		},
	}
}

func latestUIRollbackStamp(home string) string {
	stamps := listBackupStamps(home)
	for i := len(stamps) - 1; i >= 0; i-- {
		if m, err := readManifest(home, stamps[i]); err == nil && len(m.Files) > 0 {
			return stamps[i]
		}
	}
	return ""
}

// Never let a missing selection turn into the launch directory or a global config.
func validUIGuardProject(project, userHome string) bool {
	if !filepath.IsAbs(project) || filepath.Dir(project) == project || project == userHome {
		return false
	}
	resolved, err := filepath.EvalSymlinks(project)
	if err != nil || filepath.Dir(resolved) == resolved {
		return false
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return false
	}
	homeInfo, err := os.Stat(userHome)
	return err == nil && !os.SameFile(info, homeInfo)
}

func buildGuardUIState(proj string, nameFn func(string) string) appui.QuickstartGuardState {
	state := appui.QuickstartGuardState{
		ProjectName:   "",
		ProjectPath:   proj,
		DefaultTarget: "claude-code",
		Hosts:         make([]appui.QuickstartGuardHost, 0, 3),
	}
	if proj != "" {
		state.ProjectName = nameFn(proj)
		if def, err := resolveGuardTarget(proj, "auto"); err == nil && def != "" {
			state.DefaultTarget = def
		}
	}
	for _, tgt := range []string{"claude-code", "codex", "omp"} {
		active := proj != "" && guardTargetActive(proj, tgt)
		if active {
			state.AnyActive = true
		}
		state.Hosts = append(state.Hosts, appui.QuickstartGuardHost{
			Target:     tgt,
			Label:      friendlySourceName(tgt),
			Active:     active,
			ConfigFile: filepath.ToSlash(guardConfigRelPath(tgt)),
		})
	}
	return state
}

func checkReportToUI(rep checkReport, zh bool) appui.QuickstartCheckResult {
	pick := func(z, e string) string {
		if zh {
			return z
		}
		return e
	}
	out := appui.QuickstartCheckResult{
		Status:      rep.Status,
		ProjectName: rep.ProjectName,
		SourceLabel: friendlySourceName(rep.Source),
		NextHint:    rep.NextHint,
	}
	if rep.Status == "unreadable" {
		out.Badge = pick("安全跳过", "Skipped safely")
		out.Severity = "muted"
		out.Headline = pick(
			"该会话包含跨项目写入或未完成的日志结构，已按安全边界跳过。",
			"This session included out-of-project writes or an incomplete log structure and was safely skipped.",
		)
		return out
	}
	if rep.TraceAudit == nil {
		out.Badge = pick("暂无会话", "No data")
		out.Severity = "muted"
		out.Headline = pick(
			"本次会话暂无可分析的代码改动轨迹。",
			"No analyzable code-edit trajectory in this session.",
		)
		return out
	}
	s := rep.TraceAudit.Summary
	out.Full, out.Targeted = s.VerifiedProdEpochs, s.TargetedOnlyProdEpochs
	out.Unverified, out.Unknowns = s.UnverifiedProdEpochs, s.Unknowns
	if s.Unknowns > 0 {
		out.Detail = pick(fmt.Sprintf("另有 %d 条记录无法判定。", s.Unknowns), fmt.Sprintf("%d observations could not be classified.", s.Unknowns))
	}
	if s.ProdEpochs == 0 {
		out.Badge = pick("无源码改动", "No edits")
		out.Severity = "muted"
		out.Headline = pick(
			fmt.Sprintf("本次会话未检测到源码修改（共观察 %d 个任务周期，%d 次测试运行）。", s.Epochs, s.TestRuns),
			fmt.Sprintf("No source code edits observed (%d task epoch(s), %d test run(s)).", s.Epochs, s.TestRuns),
		)
		return out
	}
	if out.Full+out.Targeted+out.Unverified != s.ProdEpochs {
		out.Badge = pick("证据不全", "Incomplete")
		out.Severity = "muted"
		out.Headline = pick("改动记录不完整，无法统计验证结果。", "Incomplete edit history. Verification totals unavailable.")
		out.Full, out.Targeted, out.Unverified = 0, 0, 0
		return out
	}
	if out.Full == s.ProdEpochs && s.Violations == 0 && s.Unknowns == 0 {
		out.Badge = pick("全量通过", "Full suite passed")
		out.Severity = "good"
		out.Headline = pick(
			fmt.Sprintf("%d 个源码改动周期全部通过全套测试收尾（共运行 %d 次测试）。", s.ProdEpochs, s.TestRuns),
			fmt.Sprintf("All %d code-edit epoch(s) finished with full-suite tests passing (%d test run(s)).", s.ProdEpochs, s.TestRuns),
		)
		return out
	}
	out.Badge = pick("需关注", "Needs review")
	out.Severity = "warn"
	out.Headline = pick(
		fmt.Sprintf("%d 轮改动中，%d 轮有全量测试通过记录。", s.ProdEpochs, out.Full),
		fmt.Sprintf("%d of %d edit cycles have a passing full suite.", out.Full, s.ProdEpochs),
	)
	if s.Violations > 0 {
		out.Detail = strings.TrimSpace(pick(
			fmt.Sprintf("修改前未见失败测试：%d 轮。", s.Violations),
			fmt.Sprintf("No failing test observed before %d edits.", s.Violations),
		) + " " + out.Detail)
	}
	return out
}

func countCachedSkills(home string) int {
	if strings.TrimSpace(home) == "" {
		return 0
	}
	seen := map[string]bool{}
	for _, kind := range []string{"fetched", "bases"} {
		root := filepath.Join(home, "cache", kind)
		ups, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, up := range ups {
			if !up.IsDir() {
				continue
			}
			sks, err := os.ReadDir(filepath.Join(root, up.Name()))
			if err != nil {
				continue
			}
			for _, sk := range sks {
				if !sk.IsDir() {
					continue
				}
				key := up.Name() + "/" + sk.Name()
				if seen[key] {
					continue
				}
				p := filepath.Join(root, up.Name(), sk.Name(), upstream.SkillFileName)
				if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() {
					seen[key] = true
				}
			}
		}
	}
	return len(seen)
}
