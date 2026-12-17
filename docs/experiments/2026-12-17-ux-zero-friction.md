# Zero-Friction UX Overhaul (Phase 1: Round 47)

**Date:** 2026-12-17  
**Branch:** `feat/v08-learning-loop`  
**Scope:** Lowering the first-run barrier for non-technical users ahead of the public `v0.8.0` release without compromising safety, privacy, or reversible-sidecar guarantees.

## Problem Statement

By `0.8.0-alpha.4` + Round 46, Memory Collider's verification, evolution, and `D4` runtime hook engine was feature-complete, but first-time ergonomics remained developer-heavy:

1. `collider --help` presented a flat 30+ command list with no distinction between everyday commands and automation/pipeline plumbing.
2. Running a session audit required knowing hidden JSONL paths under `~/.claude/projects`, `~/.codex/sessions`, or `~/.omp/agent/sessions` plus `--source`, `--project`, and `--trace-audit` flags.
3. Enabling `D4` hooks required exporting JSON/JS snippets via `collider hook export` and hand-editing `.claude/settings.local.json` or `.codex/hooks.json`.
4. The embedded conversational trigger (`internal/trigger/SKILL.md`) only knew `collider collide --session`, missing the new zero-LLM health check, 20K skill check, and guard-status workflows.

## What Changed in Round 47

### 1. Grouped `--help` (`internal/cli/root.go`)
- Added two Cobra command groups: `Quickstart (Everyday Commands)` (`check`, `guard`, `learn`, `ui`) pinned at the top, and `Advanced & Automation` for the remaining 29 commands.

### 2. Zero-Argument Auto-Discovering Health Check (`collider check`, `internal/cli/check.go`)
- Auto-discovers recent local sessions across Claude Code, Codex, and OMP without requiring any file paths or flags.
- Ranks actual project directories ahead of bare home-directory sessions and sanitizes home-directory names to `~` so usernames and raw paths are never leaked in cards or JSON.
- Performs a read-only zero-LLM `trace-audit`, checks cached upstream skills (`cache/fetched` and `cache/bases`) against the 20 KB compaction cliff, checks whether project-local `D4` guardrails are active, and prints a plain-language Chinese/English summary card (`--lang auto|zh|en`) or one parseable JSON document (`--json`).

### 3. Reversible One-Command Guardrail Toggle (`collider guard on|off|status`, `internal/cli/guard.go`)
- Project-local sidecar writes only: `.claude/settings.local.json` (`claude-code`), `.codex/hooks.json` (`codex`), or `.omp/extensions/collider-d4-hook.mjs` (`omp`). Never touches global host settings.
- Atomic writes via `paths.WriteFile`, symlink refusal with exit code `2`, and automatic pre-guard snapshot saved to `<home>/state/guard/<hash>.json`.
- Merges into existing JSON configs while preserving unrelated user keys and custom hooks; `guard on` is idempotent and preserves the original pre-guard backup.
- `guard off` restores the pre-guard file byte-for-byte (or removes the sidecar file cleanly when none existed prior to `guard on`).

### 4. v0.8 Conversational Entry Point (`internal/trigger/SKILL.md`)
- Upgraded the embedded thin trigger skill so users in Claude Code, Codex, Cursor, or Alma can ask in natural language for a session health check (`collider check --last --yes --json`), upstream skill / 20K size diff (`collider sync --diff --json`), or guard status (`collider guard status --json`), while keeping the `collider collide --session` flow and strictly forbidding agents from executing `collider apply`, `collider adopt`, `collider rollback`, `collider guard on`, or `collider guard off` themselves.

## Phase 2 (Round 48): Three-Card Minimal Native Desktop UI (`collider ui`)

To remove the remaining terminal barrier for non-technical users, Round 48 upgraded `collider ui` (`internal/appui/quickstart.go`, `internal/appui/app.go`, `internal/cli/ui.go`):

1. **Default "快速开始" (Quickstart) Landing Page**:
   - **Card 1 — 一键项目体检**: Auto-discovers up to 4 recent local projects (displaying basenames + host labels only, never raw paths), runs the exact shared zero-LLM `evaluateDiscoveredSession` audit engine from `collider check`, and shows a plain-language Chinese health badge and summary with a one-click re-check button.
   - **Card 2 — 防改坏守卫开关**: Shows project-scoped `D4` guardrail status across `Claude Code`, `Codex`, and `OMP`, displays the exact relative sidecar path, and toggles on/off via the shared `enableGuardCore` / `disableGuardCore` engine (atomic `paths.WriteFile`, pre-guard backup, byte-for-byte restore, symlink refusal, zero global config writes).
   - **Card 3 — 技能健康与一键回滚**: Displays cached upstream skill count (`cache/fetched` + `cache/bases`), highlights any skill nearing/exceeding the `20K` compaction cliff, lists recent applied skill changes, and provides a two-step confirmed one-click rollback (`撤销最近一次改动` -> `确认撤销` / `取消`) backed by the shared `lockRun` + `rollbackStamp` engine.
2. **Progressive Disclosure**: The four existing evidence pages (`总览`, `信号`, `试用规则`, `裁决记录`) stay intact under a collapsible `高级证据` sidebar section.
3. **Native macOS `.app` Application Bundle (`scripts/package_macos_app.sh`)**:
   - `internal/cli/root.go` detects when the binary is launched from inside `.app/Contents/MacOS/` (`launchedFromAppBundle()`) and automatically opens the 3-card native desktop window with zero Terminal popup.
   - `scripts/package_macos_app.sh` builds a self-contained, strictly ad-hoc signed `Memory Collider.app` with `Info.plist`, `PkgInfo`, and a generated high-DPI `AppIcon.icns` (supporting `--install` into `~/Applications/Memory Collider.app` or drag-and-drop into `/Applications`).
4. **Visual Polish & Headless Render Regression Suite (`internal/appui/render_test.go`)**:
   - Co-reviewed with `deepseek-v4.1-flash` and visually verified across Obsidian (dark) and Paper-Blue (light) screenshots rendered via `mygo/ui.NewTester`:
     - Fixed `trialsView` vertical-centering void (`AlignItems(ui.Stretch)` + `Fill()`), replaced chunky 17px `Divider.Padding(8, 0)` bars with 1px `hairline(c)` in `trialsView` and `verdictsView`, sanitized raw path `r.Skill` via `shortSkill` to prevent vertical wrapping of `试用中` and path leakage, added status filter pills (`全部 / 试用中 / 已晋升 / 已回滚 / 待审/拒`) + search clear button, localized verdicts (`合规` / `违规` / `未观测`) and timestamps (`MM-DD HH:MM`), tuned AA light-mode semantic colors, and polished `quickstartView` host selector and single-line sidebar footer.

