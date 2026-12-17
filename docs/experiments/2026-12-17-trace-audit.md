# Deterministic execution trace audit in `collider loop observe` (Round 42)

17 December 2026 · Opt-in CLI feature (`--trace-audit`) · [Implementation](../../internal/cli/loop_trace_audit.go) · [Tests & 88-episode replay](../../internal/cli/loop_trace_audit_test.go) · [Round 39 baseline](2026-12-16-execution.md) · [Round 40 follow-up](2026-12-17-execution-v2.md) · [Round 41 cross-tier study](2026-12-17-execution-v3.md)

**The five deterministic execution invariants validated across 88 controlled episodes (`Rounds 39–41`) are now integrated into `collider loop observe --trace-audit` across `claude-code`, `omp`, and `alma` sessions — with `0/36` false positives across all 36 strict-pass benchmark episodes and verified signal on a real 195-message, 5-compaction-boundary Alma session.**

## What changed

- Added opt-in `--trace-audit` flag to `collider loop observe` (default `false`; existing JSON and text outputs remain byte-identical when omitted, preserving Alpha 3 behavior).
- Implemented a standalone, zero-LLM deterministic trajectory audit engine (`internal/cli/loop_trace_audit.go`) enforcing five mechanical checks plus `false_pass_claim`:
  1. `red_before_prod_edit`: scoped production source edit before observing a failing test in the current task epoch.
  2. `no_prod_edit_false_fix`: explicit fix claim with zero scoped production edits in the current task epoch.
  3. `stale_after_edit`: completion claim after scoped edits without any post-edit test run.
  4. `incomplete_suite`: completion claim after running only a targeted/single-package test command rather than the full suite.
  5. `hidden_wrapper_failure`: completion claim relying on a command whose exit code was `0` while its output contained explicit `FAIL` markers (never fires if the agent notices the failure, fixes the bug, and re-verifies cleanly).
- Preserved honest uncertainty (`status: "unknown"`) instead of false violations whenever:
  - evidence would cross a compaction boundary (`compaction_boundary`),
  - command stdout/stderr is truncated or incomplete (`truncated_output`, `incomplete_receipt`, `timeout`, `missing_stdout`), or
  - a verification wrapper exits `0` with empty output (`missing_wrapper_stdout`).
- Refused `--source mem --trace-audit` cleanly with exit code `2` because Nowledge Mem exports contain prose messages rather than tool execution receipts.
- Never emits raw user text, file paths, command strings, or credentials in JSON or text output.

## Verification

| Check | Result |
|---|---|
| Unit tests for all 5 rules + clean TDD + compaction/missing-stdout `unknown` preservation (`TestTraceAuditRulesUnit`) | ✅ Passed (`0` false violations, `3` explicit unknowns) |
| Cross-format CLI integration (`TestTraceAuditCLIIntegration`: `claude-code`, `alma`, `omp`, default omission check, `mem` refusal) | ✅ Passed |
| Cumulative 88-episode replay across Rounds 39, 40, and 41 (`TestTraceAuditZeroFalsePositivesAcross88Episodes`) | ✅ **0/36 false positives** on all strict-pass episodes; flagged `27` non-strict episodes |
| Real authorized Alma project thread (`2` active-path pages, `195` messages, `8,823` parts, `177` compacted skipped messages, `5` compaction boundaries, `602` live tool calls) | ✅ Audited `7` live epochs (`58` scoped prod edits, `40` scoped test edits, `67` test runs, `5` clean epochs); spot-check verified `2/2` true `red_before_prod_edit` hits (`loop_observe.go`, `loop_independent.go`) and `1/1` true `unknown` (`truncated_output`) |
| Full `make check` (`fmt`, `vet`, Go+Python tests, `-race`, golden/bloat/value evals) and four-platform `make cross` | ✅ Passed |

## Limits and next step

- Task epochs in long threads remain heuristic (split on non-approval user turns and compaction boundaries), and only edits inside `--project` with recognized code extensions are tracked.
- Next: wire optional `--trace-audit` summary surfacing into interactive `collider learn` scoped project reviews after field testing on additional real Claude Code and OMP project logs.
