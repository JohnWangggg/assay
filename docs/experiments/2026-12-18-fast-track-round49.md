# Round 49 · Fast-Track Inward × Outward Convergence: Cross-Tool Auto-Artifact Hygiene (`assay check --artifacts`)

**Date:** 2026-12-18 · **Track:** D-006 Fast-Track (48–72h falsifiable real-data cycle; reported separately from asynchronous `P0` longitudinal bug-rework outcomes)

## 1. Outward Scan (Track B — Ecosystem & Upstream Calibration)

We surveyed late-2026 open-source agent memory/rule hygiene practices and live commits across Assay's subscribed upstream packs (`2026-12-09` → `2026-12-18`):

- **Claude Code Auto-Memory (`MEMORY.md`):** Silently truncates everything past **200 lines or 25,000 bytes** (whichever hits first) without warning; community best practice is keeping `MEMORY.md` as a 1-line-per-entry index and offloading deep details into linked topic files or scoped `.claude/rules/`.
- **Cursor Project Rules (`.cursor/rules/*.mdc` & `.cursorrules`):** Setting `alwaysApply: true` without explicit `globs:` causes global scope leak across unrelated files; keeping legacy `.cursorrules` alongside `.cursor/rules/` or `AGENTS.md` creates conflicting directives.
- **Root Guides (`AGENTS.md` / `CLAUDE.md`):** Exceeding ~200 lines degrades instruction-following and competes with task context.
- **Subscribed Upstream Packs (`2026-12-09` → `2026-12-18`):**
  - `mattpocock/skills` (`1fffdf0c54d9` → `61703f8f71d6`): renamed a skill (`chief-of-staff` → `ea`, `#1612`), removed fragile symlink setup (`#1616`), and added explicit anti-ambiguity blockers (`#1620`, `#1621`).
  - `obra/superpowers` (`22f0b463e7a5` → `522986dabe61`, `v7.1.0`): tuned skills to survive compaction while `executing-plans` (`19,928 B`) and `subagent-driven-development` (`19,980 B`) sit right under the 20K cliff.
  - `trailofbits/skills` (`149d7b21f406` → `c8b882174a4a`): added migration skill (`#552`).

## 2. Inward Prototype (Track A — Zero-LLM Deterministic `internal/hygiene`)

Without adding any net-new top-level command (preserving `D-005`), we implemented `internal/hygiene` and wired it into `assay check --artifacts [--snapshot-dir <dir>] [--retired <names>] [--json] [--lang zh|en]`.

Seven zero-LLM deterministic detectors run strictly read-only with zero raw home-path exposure:
1. `compaction_overflow` — skills `>= 18K / 20K B`, Claude Code `MEMORY.md > 180/200 lines` or `22K/25K B`, root `AGENTS.md` / `CLAUDE.md > 200 lines`.
2. `context_bundle_bloat` — always-on active rule stack `>= 8K / 16K B`.
3. `global_scope_leak` — global/default-space rules or candidate skills carrying generic single-project/errand structural cues (UI hex colors, hardcoded ports, reverse-DNS bundle IDs, relative source/config paths, pinned versions/phases, CLI flags, narrow domain tags, or personal medical errands).
4. `stale_or_retired_ref` — retired identifier references (`--retired`), broken skill symlinks, or formal crystals stale for `>= 21` days.
5. `frequency_template_noise` — generic platform nouns (`github`, `gpt`, etc.) with empty checklists, or recurring cron/check-in template false positives.
6. `cursor_scope_leak` — `.cursor/rules/*.mdc` with `alwaysApply: true` and no `globs:`, or legacy `.cursorrules` coexisting with `.cursor/rules/` or `AGENTS.md`.
7. `cross_tool_duplication` — identical skill names across independent host stores or high-overlap (`>= 38%` token Jaccard) enabled skill pairs.

## 3. Falsifiable Real-Data Benchmark (Zero Private Overfitting)

Evaluated strictly with generic public detectors (zero private project names in source code) against our frozen pre-cleanup workstation snapshot (`157` real artifacts) and post-cleanup live workstation (`205` real artifacts):

| Metric | BEFORE Snapshot (`157` artifacts) | AFTER Live (`205` artifacts) | Delta / Accuracy |
|---|---:|---:|---|
| Critical findings | `22` | `0` | **`-100%`** |
| Warn findings | `17` | `3` (`2` near-20K cached skills + `1` intentional router symlink) | **`-82.4%`** |
| Info findings | `2` | `0` | **`-100%`** |
| Active rule stack bytes | `39,150 B` | `941 B` | **`-97.6%`** (rule text) / **`-85.9%`** (full Context Bundle) |
| Rule scope-leak Precision vs. human ground truth | `0/4` false positives on kept global rules | — | **`100.0%` precision** |
| Rule scope-leak Recall vs. human ground truth | `29/45` single-project/errand rules flagged deterministically | — | **`64.4%` zero-LLM recall** |
| `>20K` personal skills caught | `2/2` | `0` remaining | **`100%` recall** |
| Noise/template crystals caught | `4/4` | `0` active remaining | **`100%` recall** |

## 4. Honest Limits

- Zero-LLM structural cues caught **`64.4%` (`29/45`)** of single-project rules at **`100%` precision** (`0` false positives). The remaining `16/45` single-project rules used domain prose without structural anchors (no ports, hex codes, file paths, or pinned versions); catching those without false positives requires optional scoped LLM review or explicit project-space metadata.
- This is a **context-hygiene & scope-leak verification result**, strictly separate from `P0`'s longitudinal 7-day bug-rework observation.
