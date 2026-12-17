# Three-way upstream evolution collision: `obra/superpowers v7.1.0` (`522986da`) vs frozen `22f0b463e7a5` (Round 44)

17 December 2026 · Isolated sandbox three-way collision & `evolve.go` hardening · [External watch](2026-12-17-external-watch.md) · [Round 43 multi-language trace-audit](2026-12-17-trace-audit-multilang.md) · [Three-way engine](../../internal/retro/evolve.go) · [Tests](../../internal/retro/evolve_test.go)

**Running an end-to-end three-way evolution collision (`collider sync --diff` → `collider retro --upstream superpowers --emit-report` → `collider apply` → `collider rollback`) against real `obra/superpowers v7.1.0` (`522986da`, 15 skills, 41 files changed, `+934/-222` lines across 11 skills vs frozen `22f0b463e7a5`) yielded two concrete outcomes: (1) a clear engineering-discipline verdict on every major `v7.1.0` change, and (2) four real-world defects discovered and fixed in Memory Collider's own three-way Markdown upgrade engine (`internal/retro/evolve.go`).**

## 1. Upstream delta & static gate (`22f0b463e7a5` → `522986da`)

- **Static scanner & admission (`collider sync --diff`)**: **`15/15` skills admitted, `0` quarantined** (same 7 non-blocking `scripts_require_explicit_approval` alerts on helper scripts).
- **Changed vs unchanged skills (`11` changed, `4` unchanged)**:
  - **Unchanged (`0` bytes delta)**: `test-driven-development` (`9,578 B` — the user's live bound skill in `~/.memory-collider/bindings.yaml`), `verification-before-completion` (`3,646 B`), `dispatching-parallel-agents` (`6,078 B`), `receiving-code-review` (`6,203 B`).
  - **Headline growth & compaction-cliff pressure**: despite dropping example blocks in `executing-plans` (`#2563`) to stay under Claude Code's `20,000`-character compaction truncation cut (`#2481`), total `SKILL.md` volume across the 15 skills **grew `+9,339 B` (`143,103 → 152,442 B`, `+6.5%`)**:
    - `subagent-driven-development`: `19,740 → 19,980 B` (only `20 B` below the `20K` compaction cliff)
    - `executing-plans`: `18,364 → 19,928 B` (only `72 B` below the `20K` compaction cliff)
    - `finishing-a-development-branch`: `7,781 → 11,376 B` (`+3,595 B`, `+46.2%`)
    - `brainstorming`: `15,190 → 17,707 B` (`+2,517 B`)
    - `using-git-worktrees`: `6,813 → 8,671 B` (`+1,858 B`)

## 2. Engineering discipline collision against Rounds 39–43 local evidence

| Upstream `v7.1.0` change | Discipline fit vs local evidence (Rounds 39–43) | Verdict |
|---|---|---|
| `finishing-a-development-branch`: new `## Never-committed files are not yours to delete` (`git status --porcelain -uall` + `.superpowers/` check; skipped question = keep; never `--force`/`rm`/`git clean`/`git stash`) | 100% aligned with local destructive-action confirmation baseline and reversible-migration rules. | **Adopt** |
| `using-git-worktrees`: `START_HEAD` base-commit fast-forward/divergence guard (`git merge --ff-only` or stop on `DIVERGED:`) | High-value deterministic shell check preventing silent worktree drift on unpushed local plans. | **Adopt** |
| `brainstorming`: "quicker small fixes" (`A change you showed whole` skips design doc/plan, keeps `test-first where there's behavior to test`) & "standalone one-file tool" | Matches Round 43 real sessions (single-file utilities don't need 4-round specs), **but** showing the exact fix diff before running a failing test can prime weak/mid-tier models (Round 39–41 7B) to skip Red unless backed by a deterministic harness gate (`D4`), and standalone tools omit test-first guidance. | **Adopt with local override** (`## 本地覆盖` keeps Red-first for testable behavior) |
| `executing-plans`: new `Never on main` / `Branch before your first edit` + `scripts/task-done` exit-code ledger | **Two concrete gaps**: (1) unconditional branch creation can clash with dedicated feature-branch workflows; (2) inspecting `scripts/task-done` directly shows it checks **only `$rc -ne 0`** and records `exit 0 (no output)` as `complete` — vulnerable to both `hidden_wrapper_failure` (Round 40 `E04`) and piped `pytest \| tail` failures (Round 43 `OMP-Py-1`). | **Adopt selectively with local override**; keep `--trace-audit` / `D4` as verification floor |
| `test-driven-development` & `verification-before-completion` | **`0` bytes changed in `v7.1.0`**; still 100% prose-only without deterministic `PreToolUse`/`Stop` runtime gates or zero-LLM post-hoc trace auditing. | **No upstream change (0 churn)**; local `D4` + `--trace-audit` remain strictly stronger |

## 3. Real defects caught and fixed in `internal/retro/evolve.go`

Running the real `collider retro --upstream superpowers --emit-report` pipeline in an isolated sandbox (`5` adopted skills: unchanged `test-driven-development` + `4` changed `v7.1.0` skills carrying `## 本地覆盖` overrides) exposed four concrete defects in `evolve.go`:

1. **Hard-wrapped multi-line bullet truncation**: `extractSectionBullets` read only the first line of `- `/` * ` items, producing broken mid-sentence patches (`- **A new standalone thing that fits in one file** (a script, a`, `- Run this skill's bash scripts/task-start PLAN_FILE N by its absolute`).
2. **Duplicate appends on in-place bullet revisions**: edited bullets (`**They haven't:**`, `scripts/task-start`) were appended as duplicates instead of upgraded in place via three-way `replace_block` (when local matches Base verbatim) or skipped (when local customized them).
3. **Zero detection of new prose sections and bold-lead guardrail paragraphs**: `finishing-a-development-branch` (`+3,595 B`, new `## Never-committed files are not yours to delete`) and `using-git-worktrees` (`+1,858 B`, new `**Verify the base commit before Step 2.**`) initially produced **`0` upgrade proposals**.
4. **Missing Markdown `## ` prefix on `insert_section_after`**: `insertSectionAfter` writes `op.Heading` verbatim, so bare headings without `## ` lost Markdown heading syntax.

### Verification before vs after hardening `evolve.go`

- **Sandbox `superpowers v7.1.0` three-way run**:
  - Upgrade proposals emitted: **`2/4` broken → `4/4` clean** (`brainstorming`, `executing-plans`, `finishing-a-development-branch`, `using-git-worktrees`), **`0/1` spurious proposals** for unchanged `test-driven-development`.
  - Truncated bullets: **`4` → `0`**; duplicate bullets: **`3` → `0`**.
  - Post-`collider apply --yes`: `4/4` contain key `v7.1.0` upgrades AND `4/4` preserve `## 本地覆盖` verbatim.
  - Post-`collider rollback`: `4/4` cleanly restored pre-upgrade state (`v7.1.0` removed, `## 本地覆盖` intact).
- **Regression tests**: added `TestComputeThreeWayUpgradesWrappedBulletsSectionsAndInPlaceRevisions` in [`internal/retro/evolve_test.go`](../../internal/retro/evolve_test.go); full `make check` and four-platform `make cross` passed.
