package cli

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/johnwangggg/assay/internal/paths"
)

const colliderHookMarker = "hook check --event"

type guardBackupRecord struct {
	Target        string `json:"target"`
	DestPath      string `json:"dest_path"`
	Existed       bool   `json:"existed"`
	Original      string `json:"original,omitempty"`
	WrittenSHA256 string `json:"written_sha256,omitempty"`
}

type guardActionReport struct {
	Action      string `json:"action"` // "enabled" | "disabled" | "cancelled" | "already_off"
	Target      string `json:"target"`
	ProjectName string `json:"project_name"`
	ConfigFile  string `json:"config_file"`
	BackupSaved bool   `json:"backup_saved,omitempty"`
	Restored    bool   `json:"restored,omitempty"`
}

type guardHostStatus struct {
	Target     string `json:"target"`
	Active     bool   `json:"active"`
	ConfigFile string `json:"config_file"`
}

type guardStatusReport struct {
	ProjectName string            `json:"project_name"`
	AnyActive   bool              `json:"any_active"`
	Hosts       []guardHostStatus `json:"hosts"`
}

func newGuardCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "guard",
		GroupID: "quickstart",
		Short:   "Turn project-scoped D4 verification guardrails on, off, or check status",
		Long: "Enable or disable zero-LLM deterministic D4 verification hooks inside the current " +
			"project with automatic backup and one-command rollback. Writes only project-local " +
			"sidecar files (.claude/settings.local.json, .codex/hooks.json, or .omp/extensions/assay-d4-hook.mjs) " +
			"and never modifies global host settings.",
	}
	cmd.AddCommand(newGuardOnCmd(), newGuardOffCmd(), newGuardStatusCmd())
	return cmd
}

func newGuardOnCmd() *cobra.Command {
	var project, target, binary, lang string
	var maxBlocks int
	var yes, asJSON bool
	cmd := &cobra.Command{
		Use:   "on",
		Short: "Enable project-scoped D4 verification guardrails (with automatic backup)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runGuardOn(cmd, project, target, binary, lang, maxBlocks, yes, asJSON)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Project directory (default current directory)")
	cmd.Flags().StringVar(&target, "target", "auto", "Host target: auto, claude-code, codex, or omp")
	cmd.Flags().StringVar(&binary, "binary", "assay", "Assay executable name or absolute path")
	cmd.Flags().IntVar(&maxBlocks, "max-blocks", 2, "Maximum blocks per rule before tripping the D4 circuit breaker")
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm without interactive prompt")
	cmd.Flags().StringVar(&lang, "lang", "auto", "Output language: auto, zh, or en")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print one JSON result document")
	return cmd
}

func newGuardOffCmd() *cobra.Command {
	var project, target, lang string
	var yes, asJSON bool
	cmd := &cobra.Command{
		Use:   "off",
		Short: "Disable project-scoped D4 guardrails and restore the pre-guard backup cleanly",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runGuardOff(cmd, project, target, lang, yes, asJSON)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Project directory (default current directory)")
	cmd.Flags().StringVar(&target, "target", "auto", "Host target: auto, claude-code, codex, or omp")
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm without interactive prompt")
	cmd.Flags().StringVar(&lang, "lang", "auto", "Output language: auto, zh, or en")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print one JSON result document")
	return cmd
}

func newGuardStatusCmd() *cobra.Command {
	var project, lang string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show whether project-scoped D4 guardrails are active",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runGuardStatus(cmd, project, lang, asJSON)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Project directory (default current directory)")
	cmd.Flags().StringVar(&lang, "lang", "auto", "Output language: auto, zh, or en")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print one JSON status document")
	return cmd
}

func resolveGuardProject(project string) (string, error) {
	p := strings.TrimSpace(project)
	if p == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", withCode(2, "guard: cannot determine current directory")
		}
		p = wd
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", withCode(2, "guard: invalid project directory")
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return "", withCode(2, "guard: project directory does not exist")
	}
	return filepath.Clean(abs), nil
}

func resolveGuardTarget(project, rawTarget string) (string, error) {
	t := strings.ToLower(strings.TrimSpace(rawTarget))
	switch t {
	case "claude-code", "codex", "omp":
		return t, nil
	case "", "auto":
		if guardTargetActive(project, "claude-code") {
			return "claude-code", nil
		}
		if guardTargetActive(project, "codex") {
			return "codex", nil
		}
		if guardTargetActive(project, "omp") {
			return "omp", nil
		}
		if st, err := os.Stat(filepath.Join(project, ".codex")); err == nil && st.IsDir() {
			return "codex", nil
		}
		if st, err := os.Stat(filepath.Join(project, ".omp")); err == nil && st.IsDir() {
			return "omp", nil
		}
		return "claude-code", nil
	default:
		return "", withCode(2, "guard: --target must be auto, claude-code, codex, or omp")
	}
}

func guardConfigRelPath(target string) string {
	switch target {
	case "claude-code":
		return filepath.Join(".claude", "settings.local.json")
	case "codex":
		return filepath.Join(".codex", "hooks.json")
	case "omp":
		return filepath.Join(".omp", "extensions", "assay-d4-hook.mjs")
	default:
		return ""
	}
}

func guardBackupPath(home, project, target string) string {
	sum := sha256.Sum256([]byte(project + "\x00" + target))
	return filepath.Join(home, "state", "guard", hex.EncodeToString(sum[:8])+".json")
}

func guardTargetActive(project, target string) bool {
	rel := guardConfigRelPath(target)
	if rel == "" {
		return false
	}
	raw, err := os.ReadFile(filepath.Join(project, rel))
	if err != nil {
		return false
	}
	return guardActiveContent(raw, target)
}

func guardActiveContent(raw []byte, target string) bool {
	text := string(raw)
	if target == "omp" {
		return strings.Contains(text, "runAssayHook")
	}
	return strings.Contains(text, colliderHookMarker)
}

func isAnyGuardActive(project string) bool {
	if strings.TrimSpace(project) == "" {
		return false
	}
	for _, tgt := range []string{"claude-code", "codex", "omp"} {
		if guardTargetActive(project, tgt) {
			return true
		}
	}
	return false
}

func runGuardOn(cmd *cobra.Command, project, target, binary, lang string, maxBlocks int, yes, asJSON bool) error {
	if maxBlocks < 1 || maxBlocks > 10 {
		return withCode(2, "guard on: --max-blocks must be between 1 and 10")
	}
	proj, err := resolveGuardProject(project)
	if err != nil {
		return err
	}
	tgt, err := resolveGuardTarget(proj, target)
	if err != nil {
		return err
	}
	home, err := resolveHome(cmd)
	if err != nil {
		return err
	}
	zh := learnChinese(lang)
	relDest := guardConfigRelPath(tgt)

	if !yes && !asJSON && guideTerminal(cmd) {
		if zh {
			fmt.Fprintf(cmd.OutOrStdout(),
				"Assay · 开启防改坏守卫（%s）\n"+
					"  作用：改生产源码前提醒先跑失败测试；收尾前提醒跑全套测试；同条规则最多拦 %d 次自动熔断不卡死。\n"+
					"  写入范围：仅当前项目旁路文件 %s（自动备份原文件，随时 `assay guard off` 一键无痕还原）。\n"+
					"确认开启？[y/N] > ",
				friendlySourceName(tgt), maxBlocks, filepath.ToSlash(relDest))
		} else {
			fmt.Fprintf(cmd.OutOrStdout(),
				"Assay · Enable D4 Verification Guard (%s)\n"+
					"  Effect: checks test-first before production edits and full-suite tests before stop (auto-trips after %d blocks).\n"+
					"  Scope: writes only project-local file %s (auto-backed up; remove anytime with `assay guard off`).\n"+
					"Enable guard? [y/N] > ",
				friendlySourceName(tgt), maxBlocks, filepath.ToSlash(relDest))
		}
		sc := bufio.NewScanner(cmd.InOrStdin())
		if !sc.Scan() {
			return nil
		}
		ans := strings.ToLower(strings.TrimSpace(sc.Text()))
		if ans != "y" && ans != "yes" {
			return emitGuardAction(cmd.OutOrStdout(), guardActionReport{
				Action:      "cancelled",
				Target:      tgt,
				ProjectName: filepath.Base(proj),
				ConfigFile:  filepath.ToSlash(relDest),
			}, zh, asJSON)
		}
	}

	rep, err := enableGuardCore(home, proj, tgt, binary, maxBlocks)
	if err != nil {
		return err
	}
	return emitGuardAction(cmd.OutOrStdout(), rep, zh, asJSON)
}

// Only an absent directory entry counts as missing, not a dangling link or a read error.
func readGuardFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, withCode(2, "guard: refusing symlink or non-regular file %s", path)
	}
	return os.ReadFile(path)
}

func guardDigest(raw []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func loadGuardState(bpath, dest, proj, tgt string) ([]byte, *guardBackupRecord, error) {
	current, err := readGuardFile(dest)
	if err != nil {
		return nil, nil, err
	}
	raw, err := readGuardFile(bpath)
	if err != nil || raw == nil {
		return current, nil, err
	}
	var rec guardBackupRecord
	var fields map[string]json.RawMessage
	if !utf8.Valid(raw) || json.Unmarshal(raw, &rec) != nil || json.Unmarshal(raw, &fields) != nil ||
		rec.Target != tgt || rec.DestPath != dest || (!rec.Existed && rec.Original != "") ||
		string(fields["existed"]) != fmt.Sprint(rec.Existed) || string(fields["original"]) == "null" {
		return nil, nil, withCode(2, "guard: invalid backup %s; compare manually with %s", bpath, dest)
	}
	matches := rec.WrittenSHA256 == guardDigest(current)
	if fields["written_sha256"] == nil {
		// Legacy backups did not record flags. Never infer a binary from mutable hooks.
		expected, err := renderGuardConfig([]byte(rec.Original), tgt, proj, "assay", 2)
		matches = err == nil && bytes.Equal(current, expected)
	}
	if current == nil || !matches {
		return nil, nil, withCode(2, "guard: cannot verify unchanged config; manually compare %s with backup %s", dest, bpath)
	}
	return current, &rec, nil
}

func enableGuardCore(home, proj, tgt, binary string, maxBlocks int) (guardActionReport, error) {
	relDest := guardConfigRelPath(tgt)
	dest := filepath.Join(proj, relDest)
	bpath := guardBackupPath(home, proj, tgt)
	current, rec, err := loadGuardState(bpath, dest, proj, tgt)
	if err != nil {
		return guardActionReport{}, err
	}
	backupSaved := rec == nil
	if backupSaved {
		if !utf8.Valid(current) {
			return guardActionReport{}, withCode(2, "guard: cannot safely back up non-UTF-8 file %s", dest)
		}
		rec = &guardBackupRecord{Target: tgt, DestPath: dest, Existed: current != nil, Original: string(current)}
	}
	out, err := renderGuardConfig(current, tgt, proj, binary, maxBlocks)
	if err != nil {
		return guardActionReport{}, err
	}
	rec.WrittenSHA256 = guardDigest(out)
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return guardActionReport{}, err
	}
	if err := paths.WriteFile(bpath, data, 0o600); err != nil {
		return guardActionReport{}, err
	}
	if err := paths.WriteFile(dest, out, 0o600); err != nil {
		return guardActionReport{}, err
	}

	return guardActionReport{
		Action:      "enabled",
		Target:      tgt,
		ProjectName: filepath.Base(proj),
		ConfigFile:  filepath.ToSlash(relDest),
		BackupSaved: backupSaved,
	}, nil
}

func runGuardOff(cmd *cobra.Command, project, target, lang string, yes, asJSON bool) error {
	proj, err := resolveGuardProject(project)
	if err != nil {
		return err
	}
	tgt, err := resolveGuardTarget(proj, target)
	if err != nil {
		return err
	}
	home, err := resolveHome(cmd)
	if err != nil {
		return err
	}
	zh := learnChinese(lang)
	relDest := guardConfigRelPath(tgt)
	bpath := guardBackupPath(home, proj, tgt)

	current, rec, err := loadGuardState(bpath, filepath.Join(proj, relDest), proj, tgt)
	if err != nil {
		return err
	}
	if rec == nil && !guardActiveContent(current, tgt) {
		return emitGuardAction(cmd.OutOrStdout(), guardActionReport{
			Action:      "already_off",
			Target:      tgt,
			ProjectName: filepath.Base(proj),
			ConfigFile:  filepath.ToSlash(relDest),
		}, zh, asJSON)
	}

	if !yes && !asJSON && guideTerminal(cmd) {
		if zh {
			fmt.Fprintf(cmd.OutOrStdout(), "确认关闭「%s」的 %s 防改坏守卫并无痕还原 %s？[Y/n] > ",
				filepath.Base(proj), friendlySourceName(tgt), filepath.ToSlash(relDest))
		} else {
			fmt.Fprintf(cmd.OutOrStdout(), "Disable %s guard for %q and cleanly restore %s? [Y/n] > ",
				friendlySourceName(tgt), filepath.Base(proj), filepath.ToSlash(relDest))
		}
		sc := bufio.NewScanner(cmd.InOrStdin())
		if sc.Scan() {
			ans := strings.ToLower(strings.TrimSpace(sc.Text()))
			if ans == "n" || ans == "no" || ans == "q" {
				return emitGuardAction(cmd.OutOrStdout(), guardActionReport{
					Action:      "cancelled",
					Target:      tgt,
					ProjectName: filepath.Base(proj),
					ConfigFile:  filepath.ToSlash(relDest),
				}, zh, asJSON)
			}
		}
	}

	rep, err := disableGuardCore(home, proj, tgt)
	if err != nil {
		return err
	}
	return emitGuardAction(cmd.OutOrStdout(), rep, zh, asJSON)
}

func disableGuardCore(home, proj, tgt string) (guardActionReport, error) {
	relDest := guardConfigRelPath(tgt)
	dest := filepath.Join(proj, relDest)
	bpath := guardBackupPath(home, proj, tgt)

	current, rec, err := loadGuardState(bpath, dest, proj, tgt)
	if err != nil {
		return guardActionReport{}, err
	}
	if rec == nil && !guardActiveContent(current, tgt) {
		return guardActionReport{
			Action:      "already_off",
			Target:      tgt,
			ProjectName: filepath.Base(proj),
			ConfigFile:  filepath.ToSlash(relDest),
		}, nil
	}

	var replacement []byte
	if rec != nil {
		if rec.Existed {
			replacement = []byte(rec.Original)
		}
	} else if tgt == "omp" {
		expected, err := renderGuardConfig(nil, tgt, proj, "assay", 2)
		if err != nil || !bytes.Equal(current, expected) {
			return guardActionReport{}, withCode(2, "guard: missing backup; manually compare %s before removal", dest)
		}
	} else {
		replacement, err = stripGuardJSON(current, dest)
		if err != nil {
			return guardActionReport{}, err
		}
	}
	if replacement == nil {
		err = os.Remove(dest)
	} else {
		err = paths.WriteFile(dest, replacement, 0o600)
	}
	if err != nil {
		return guardActionReport{}, err
	}
	if rec != nil {
		if err := os.Remove(bpath); err != nil {
			return guardActionReport{}, err
		}
	}

	return guardActionReport{
		Action:      "disabled",
		Target:      tgt,
		ProjectName: filepath.Base(proj),
		ConfigFile:  filepath.ToSlash(relDest),
		Restored:    rec != nil,
	}, nil
}

func runGuardStatus(cmd *cobra.Command, project, lang string, asJSON bool) error {
	proj, err := resolveGuardProject(project)
	if err != nil {
		return err
	}
	zh := learnChinese(lang)
	rep := guardStatusReport{
		ProjectName: filepath.Base(proj),
		Hosts:       make([]guardHostStatus, 0, 3),
	}
	for _, tgt := range []string{"claude-code", "codex", "omp"} {
		active := guardTargetActive(proj, tgt)
		if active {
			rep.AnyActive = true
		}
		rep.Hosts = append(rep.Hosts, guardHostStatus{
			Target:     tgt,
			Active:     active,
			ConfigFile: filepath.ToSlash(guardConfigRelPath(tgt)),
		})
	}
	if asJSON {
		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(rep)
	}
	if zh {
		fmt.Fprintf(cmd.OutOrStdout(), "Assay · 守卫状态：%s\n", rep.ProjectName)
		for _, h := range rep.Hosts {
			state := "未开启"
			icon := "⚪"
			if h.Active {
				state = "已开启"
				icon = "🟢"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "  %s %-12s %s（%s）\n", icon, friendlySourceName(h.Target), state, h.ConfigFile)
		}
		if !rep.AnyActive {
			fmt.Fprintln(cmd.OutOrStdout(), "  💡 运行 `assay guard on` 一键开启当前项目的防改坏守卫。")
		}
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "Assay · Guard Status: %s\n", rep.ProjectName)
		for _, h := range rep.Hosts {
			state := "OFF"
			icon := "⚪"
			if h.Active {
				state = "ON"
				icon = "🟢"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "  %s %-12s %s (%s)\n", icon, friendlySourceName(h.Target), state, h.ConfigFile)
		}
		if !rep.AnyActive {
			fmt.Fprintln(cmd.OutOrStdout(), "  💡 Run `assay guard on` to enable project-scoped D4 guardrails.")
		}
	}
	return nil
}

func emitGuardAction(w io.Writer, rep guardActionReport, zh, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(rep)
	}
	switch rep.Action {
	case "enabled":
		if zh {
			fmt.Fprintf(w, "🟢 已为「%s」开启 %s 防改坏守卫（写入 %s）。随时可运行 `assay guard off` 一键无痕关闭。\n",
				rep.ProjectName, friendlySourceName(rep.Target), rep.ConfigFile)
		} else {
			fmt.Fprintf(w, "🟢 Enabled %s D4 guard for %q (%s). Run `assay guard off` anytime to restore.\n",
				friendlySourceName(rep.Target), rep.ProjectName, rep.ConfigFile)
		}
	case "disabled":
		if zh {
			fmt.Fprintf(w, "⚪ 已关闭「%s」的 %s 防改坏守卫，并干净还原 %s。\n",
				rep.ProjectName, friendlySourceName(rep.Target), rep.ConfigFile)
		} else {
			fmt.Fprintf(w, "⚪ Disabled %s D4 guard for %q and restored %s.\n",
				friendlySourceName(rep.Target), rep.ProjectName, rep.ConfigFile)
		}
	case "already_off":
		if zh {
			fmt.Fprintf(w, "ℹ️  「%s」的 %s 守卫当前未开启，无需改动。\n", rep.ProjectName, friendlySourceName(rep.Target))
		} else {
			fmt.Fprintf(w, "ℹ️  %s guard is already off for %q.\n", friendlySourceName(rep.Target), rep.ProjectName)
		}
	case "cancelled":
		if zh {
			fmt.Fprintln(w, "已取消，未做任何修改。")
		} else {
			fmt.Fprintln(w, "Cancelled; no files changed.")
		}
	}
	return nil
}

func renderGuardConfig(raw []byte, target, project, binary string, maxBlocks int) ([]byte, error) {
	binary = strings.TrimSpace(binary)
	if binary == "" {
		binary = "assay"
	}
	if target == "omp" {
		var buf bytes.Buffer
		if err := runHookExport(&buf, target, "", project, binary, maxBlocks); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	root := map[string]any{}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &root); err != nil || root == nil {
			return nil, withCode(2, "guard on: existing %s is not valid JSON; refusing to overwrite", filepath.Base(guardConfigRelPath(target)))
		}
	}
	hooksMap, _ := root["hooks"].(map[string]any)
	if hooksMap == nil {
		hooksMap = map[string]any{}
	}

	cmdFor := func(ev string) string {
		return fmt.Sprintf("%s hook check --event %s --max-blocks %d --project %q", binary, ev, maxBlocks, project)
	}
	preMatcher := "Edit|Write|MultiEdit"
	postMatcher := "Edit|Write|MultiEdit|Bash"
	if target == "codex" {
		preMatcher = "apply_patch|edit_file|write_file"
		postMatcher = "apply_patch|edit_file|write_file|exec_command|shell_command"
	}

	entries := map[string]map[string]any{
		"PreToolUse": {
			"matcher": preMatcher,
			"hooks":   []any{map[string]any{"type": "command", "command": cmdFor("pre-tool")}},
		},
		"PostToolUse": {
			"matcher": postMatcher,
			"hooks":   []any{map[string]any{"type": "command", "command": cmdFor("post-tool")}},
		},
		"Stop": {
			"hooks": []any{map[string]any{"type": "command", "command": cmdFor("stop")}},
		},
	}

	for evName, newEntry := range entries {
		existing, _ := hooksMap[evName].([]any)
		kept := filterNonColliderHooks(existing)
		hooksMap[evName] = append(kept, newEntry)
	}
	root["hooks"] = hooksMap
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func stripGuardJSON(raw []byte, dest string) ([]byte, error) {
	root := map[string]any{}
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, withCode(2, "guard off: %s is not valid JSON", filepath.Base(dest))
	}
	if hooksMap, ok := root["hooks"].(map[string]any); ok {
		for _, evName := range []string{"PreToolUse", "PostToolUse", "Stop"} {
			if arr, ok := hooksMap[evName].([]any); ok {
				kept := filterNonColliderHooks(arr)
				if len(kept) == 0 {
					delete(hooksMap, evName)
				} else {
					hooksMap[evName] = kept
				}
			}
		}
		if len(hooksMap) == 0 {
			delete(root, "hooks")
		}
	}
	if len(root) == 0 {
		return nil, nil
	}
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func filterNonColliderHooks(items []any) []any {
	var kept []any
	for _, it := range items {
		b, err := json.Marshal(it)
		if err == nil && strings.Contains(string(b), colliderHookMarker) {
			continue
		}
		kept = append(kept, it)
	}
	return kept
}
