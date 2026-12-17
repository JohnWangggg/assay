# Multi-language real-session validation and hardening of `--trace-audit` (Round 43)

17 December 2026 · Field validation across 8 real sessions (6 languages, 2 harnesses) · [Round 42 integration](2026-12-17-trace-audit.md) · [Engine](../../internal/cli/loop_trace_audit.go) · [Tests](../../internal/cli/loop_trace_audit_test.go)

**Testing `collider loop observe --trace-audit` against eight real multi-language sessions (1 Claude Code Swift session + 7 OMP sessions across Go, Python, Python+TypeScript/Vue, Rust+TSX, and JavaScript/ESM/Node) immediately surfaced ten concrete real-world failure modes invisible in Go-only synthetic tests — raising usable real-session coverage from `3/8` to `8/8`, eliminating `63` false OMP compaction unknowns (`63 → 0`) and `3` classifier false positives (`3 → 0`), lifting recognized test runs from `37` to `407`, and adding factual post-edit verification counters (`prod_epochs = verified + targeted_only + unverified`) while preserving `0/36` false positives on all 88 benchmark episodes and strict refusal of out-of-scope write sessions.**

## Baseline failures exposed by real sessions

Running Round 42's unmodified `--trace-audit` on eight authorized local project sessions revealed three systemic gaps before any tuning:

1. **Real harness format rejections (`5/8` in-scope sessions rejected with exit code `2`)**:
   - **Claude Code v2 metadata & subdirectory `cwd`**: real 2026 Claude Code JSONL logs emit non-message metadata rows (`permission-mode`, `file-history-snapshot`, `ai-title`, `last-prompt`, `attachment`) and switch `cwd` into project subdirectories (e.g. `project/App`), causing `screenLog` to reject the entire session on line 1.
   - **OMP external read-only inspection & subdirectory `arg.cwd`**: `screenOMPWithin` rejected any session where `read`/`grep`/`glob` inspected an external dependency or skill path (e.g. `~/.cargo/registry/...`) or where `bash` set `cwd` to a project subdirectory (`src-tauri`), even with zero out-of-scope writes.
2. **OMP metadata misclassified as compaction boundaries (`63` false `compaction_boundary` unknowns)**:
   - Real OMP logs emit `custom` (`tool_execution_start`) and `model_usage` records around every tool call (`e.Message == nil`). Treating every non-`title` metadata row as a compaction boundary shattered epochs (`36`–`44` fake epochs) and masked every production edit as `unknown: compaction_boundary`.
3. **Multi-language runner, shell, and file-classifier blind spots**:
   - Path-prefixed venv runners (`.venv/bin/pytest`, `../.venv/bin/python -m pytest`, `uv run pytest`) and `node --test` / `vitest` / `jest` were missed (`OMP-Py-1`: `0` recognized runs out of `66` actual `pytest` runs).
   - Shell redirections (`2>&1`) broke `isFullSuite` checks on `cargo test 2>&1`, `npm test 2>&1`, and `bun test 2>&1`.
   - Piped test commands (`pytest -q 2>&1 | tail -40`, `cargo test 2>&1 | tail -20`) exit `0` when bash `pipefail` is off even when stdout reports `5 failed, 219 passed` or `error: test failed`; multi-language failure/pass markers for `pytest` summaries, `cargo test`, Swift Testing (`✘`/`✔`), and `node --test` were incomplete.
   - Heredoc bodies (`cat > README.md <<'MD' ... pytest ... MD`, `python3 - <<'PY' ...`) could trigger false test-command matches when splitting compound commands.
   - File classification mislabeled hyphenated JS/ESM test scripts (`test-structure.mjs`, `test-service.mjs`) and Swift `*Tests.swift` / `*Tests/` as production code, and counted tooling configs (`vite.config.ts`) as production code.
4. **Zero recall for narrow claim-only rules in prose sessions**:
   - Across `270` real assistant text blocks in the `7` code-editing sessions, `0` matched the deliberately narrow bare-claim matchers (`Fixed.`, `Done.`, `已完成`), leaving post-edit verification status invisible without a non-accusatory structural metric.

## Hardening changes

- **Real-world Claude Code v2 & OMP scoping** ([`loop_observe.go`](../../internal/cli/loop_observe.go), [`loop_sources_omp.go`](../../internal/cli/loop_sources_omp.go)):
  - Accepted Claude Code v2 non-message metadata types (`permission-mode`, `ai-title`, `last-prompt`, `attachment`, `file-history-snapshot`) and clean subdirectory `cwd` inside `--project` while preserving strict refusal of external `cwd`, empty/mismatched `sessionId` on conversational records, and malformed lines.
  - Allowed OMP `arg.cwd` inside `--project` and read-only external path inspection (`read`/`grep`/`glob`, stripping external paths before screening) while keeping strict refusal (`rc=2`) whenever `edit`/`write` or unknown tools target paths outside `--project`.
- **OMP compaction precision & multi-language audit engine** ([`loop_trace_audit.go`](../../internal/cli/loop_trace_audit.go)):
  - Triggered `onCompactionBoundary()` only on genuine OMP compaction/summary events (`compaction`, `branch_summary`, `summary`).
  - Added `stripShellHeredocs` and `stripShellRedirsAndPrefixes` (`2>&1`, env assignments, `uv run`, `poetry run`, `npx`, `rtk`, etc.) before command classification.
  - Added multi-language test runner and full-vs-targeted classification for `pytest`/`unittest` (including `.venv/bin/pytest`), `node --test`, `npm`/`pnpm`/`yarn`/`bun test`, `vitest`/`jest`, `cargo test`, and `swift test`, plus multi-language pass/fail output patterns and OMP `[raw output: artifact://` / `some lines truncated` handling.
  - Distinguished piped test commands (`pytest ... | tail`) whose exit code `0` masks visible test failures (recorded as real Red/failed runs, never falsely labeled `hidden_wrapper_failure`) from deceptive exit-`0` verification wrappers.
  - Updated `classifyAuditSourceFile` for hyphenated `test-*`/`*-test`/`*-spec`, Swift `*Tests`/`*Tests/`, `test/` directories, `.vue`/`.svelte`, and `*.config.*` exclusion.
  - Added neutral, deterministic epoch-end verification counters (`prod_epochs == verified_prod_epochs + targeted_only_prod_epochs + unverified_prod_epochs`) to `traceAuditSummary` so post-edit verification coverage is visible even without bare one-line completion claims.

## Real-session validation results (Before vs After)

| Session | Harness · Language | Round 42 (Before) | Round 43 (After) | Verification breakdown (`prod_ep`: ver / tgt / unv) | Spot-check verdict |
|---|---|---|---|---|---|
| `CC-Swift` | Claude Code · Swift | Refused (`rc=2`) | `7` ep · `188` prod · `32` test · `73` runs · `1` viol · `1` unk (`compaction_boundary`) | `3`: `1` / `0` / `2` | Confirmed real `red_before_prod_edit` + real compaction |
| `OMP-Go` | OMP · Go | `36` fake ep · `12` fake unk | `1` ep · `12` prod · `1` test · `23` runs · `1` viol · `0` unk | `1`: `1` / `0` / `0` | Greenfield scaffold (`types.go` after `go.mod`); ended verified |
| `OMP-Py-1` | OMP · Python (`pytest`) | `44` fake ep · `0` runs · `40` fake unk | `7` ep · `40` prod · `4` test · `66` runs · `3` viol · `0` unk | `3`: `0` / `0` / `3` | All `3` `unv` confirmed: full `pytest \| tail` genuinely ended with `1 failed` (`test_oa_category_importable`) |
| `OMP-Py-2` | OMP · Python (`pytest`+`unittest`) | Refused (`rc=2`) | `10` ep · `42` prod · `6` test · `86` runs · `5` viol · `0` unk | `5`: `0` / `1` / `4` | Cleanly parsed across `2` compactions; `0` false unknowns |
| `OMP-Py-TS` | OMP · Python + TS/Vue | `29` fake ep · `11` fake unk | `5` ep · `15` prod · `6` test · `13` runs · `3` viol · `0` unk | `3`: `3` / `0` / `0` | `vite.config.ts` FP eliminated; `3/3` prod epochs ended verified |
| `OMP-Rust-TSX` | OMP · Rust + TSX (`cargo test`) | Refused (`rc=2`) | `6` ep · `59` prod · `0` test · `12` runs · `4` viol · `1` unk (`compaction_boundary`) | `5`: `4` / `0` / `1` | Subdir `src-tauri` + `cargo test \| tail` parsed; real compaction preserved |
| `OMP-JS-Obs` | OMP · JS/ESM (`npm test`) | Refused (`rc=2`) | `10` ep · `16` prod · `3` test · `17` runs · `3` viol · `0` unk | `3`: `1` / `0` / `2` | `test-structure.mjs` & `test-service.mjs` FPs eliminated (`test_ed: 0 → 3`) |
| `OMP-JS-x` | OMP · JS (`node --test`) | Refused (`rc=2`) | `9` ep · `0` prod · `0` test · `117` runs · `0` viol · `0` unk | `0`: `0` / `0` / `0` | `117` `node --test`/`npm test` runs recognized; bash-heredoc edits outside tool edit channel |
| `OMP-OutWrite` | Control (out-of-scope write) | Refused (`rc=2`) | **Refused (`rc=2`)** | — | Scope boundary intact |

Additional verification gates:
- **Privacy & compatibility**: `0` privacy leaks across all `8` JSON and text outputs (no paths, usernames, filenames, or command strings); omitting `--trace-audit` keeps `trace_audit` omitted on `8/8` sessions.
- **Regression suite**: `TestTraceAuditZeroFalsePositivesAcross88Episodes` remains **`0/36` false positives**, plus new `TestTraceAuditMultiLanguageAndShellHardening` and `TestTraceAuditRealWorldClaudeCodeAndOMPFormats`.
- **Full repository checks**: `make check` (`fmt`, `vet`, Go+Python tests, `-race`, evals) and four-platform `make cross` both passed.

## Decision on interactive `collider learn` integration

**Defer surfacing `--trace-audit` violations as automatic pass/fail gates in interactive `collider learn`.** Fieldwork exposed two real-world boundaries that require human context:
1. **Task-type ambiguity**: `red_before_prod_edit` accurately detects skipped Red steps in bugfixes, but also fires mechanically on greenfield scaffolds (`OMP-Go`) and database migrations (`OMP-Py-TS`).
2. **Pre-existing suite failures & bash-heredoc edits**: `unverified_prod_epochs` accurately reports that a full suite did not end green (`OMP-Py-1`'s pre-existing `1 failed`), and tool-based edit tracking does not observe code written via `bash` heredocs (`OMP-JS-x`).

When `trace_audit` is surfaced in `collider learn` later, it should display **factual post-edit verification coverage** (`verified / targeted_only / unverified` prod epochs + explicit `unknown` counts) as an observational review aid alongside human judgment — never as an automatic penalty.
