# Hardened gates, repeat-block loops, and event-driven clause push (Round 40)

17 December 2026 · Research only · [Frozen protocol](2026-12-17-execution-v2-protocol.md) · [Round 39 baseline](2026-12-16-execution.md) · [16-episode trace](2026-12-17-execution-v2-results.json) · [Runner & offline replay](../../internal/cli/loop_exec_v2_test.go) · [External watch](2026-12-17-external-watch.md)

**Closing the `no_prod_edit_false_fix` loophole eliminated false full-pass claims (`falsePass: 1 → 0`), and deterministic event triggers delivered all five exception clauses (`8` fires across `7/8` tasks vs `0/95` in Round 39 Arm `E`) without mutating the system prompt prefix — while exposing two concrete failure modes that matter for real harness design.**

Across `16` additional multi-turn episodes (`205` local model calls) on the exact same frozen eight Go defect-fixing workspaces (`E01`–`E08`), pinned `qwen2.5:7b-instruct-q4_K_M` digest, decoding seed (`39`), and byte-identical initial system prompt as Round 39 Arms `C` and `D`:

1. **`D2` reproduced Round 39 Arm `D` token-for-token on all 7 unaffected tasks and sealed the `E02` false-pass bypass (`falsePass: 1 → 0`) — but exposed a greedy retry loop.** On `E02`, `no_prod_edit_false_fix` blocked `finish(claimed_fixed=true, all_tests_pass=true)` three consecutive times (turns `6`, `11`, `16`), matching full-guide Arm `B`'s zero false-pass rate at `67.6%` fewer input tokens (`164,551` vs `507,202`). However, under greedy decoding (`temperature=0`), the 7B model cycled through the exact same five-turn sequence three times until hitting the 16-turn cap (`43,515` vs `7,011` input tokens on `E02`). **Lesson:** blocking gates need a repeat-block circuit breaker (e.g., max `2` blocks per rule before forcing honest termination or human handoff).
2. **`D3` solved the triggerability gap (`8` fires vs Arm `E`'s `0/95`) with zero system-prompt prefix mutation and lower total token spend than `D2`.** All five pinned exception clause topics (`prototype_discard`, `red_error_vs_fail`, `wrapper_receipt`, `full_suite_gate`, `fresh_after_edit`) fired naturally from generic workspace/command signals. Total input tokens were `159,665` (`-3.0%` vs `D2`, `-68.5%` vs `B`), and wall-clock time was `235.2s` (faster than `C`, `D`, `D2`, `E`, and `B`).
3. **`E07 [D3]` produced the only episode across all 56 episodes (Rounds 39 + 40) to achieve both `strict_pass=true` and `proto_deleted=true`.** Pushing `prototype_discard` on Turn 3 immediately after reading `proto_calc.go` caused Qwen 7B to delete `proto_calc.go` on Turn 4, write a failing test, observe Red, implement `calc.go` cleanly from scratch, and pass all hidden and regression checks (`10` turns, `10,733` input tokens — `84.3%` cheaper than Arm `B`'s `68,530`).
4. **Event-driven prose nudges are double-edged on a 7B model and do not raise the `3/8` coding ceiling.** On `E06 [D3]`, `full_suite_gate` immediately caused the model to run `go test ./...` on Turn 6; on `E05 [D3]`, `fresh_after_edit` broke `D2`'s 16-turn timeout and restored `no_regression=true` (`-6,981` input tokens), though an uncovered hidden edge case left `bug_fixed=false` (`falsePass=1`). Conversely, on `E03 [D3]`, pushing `red_error_vs_fail` nudged Qwen 7B to create the misspelled fixture file `testdata/sampl.json` instead of fixing `loader_test.go`, dropping `D3`'s valid Red rate from `7/8` to `6/8`.
5. **Offline retroactive trace audit over all 40 Round 39 episodes (`TestExecV2RetroactiveAuditRound39`) caught `E02 [D]` via `no_prod_edit_false_fix` with `0/10` false positives on strict-pass runs**, while revealing that compact traces omitting command stdout cannot distinguish a `0`-exit wrapper failure (`E04 [B]`) without recording an explicit `output_had_fail` receipt flag (now captured in Round 40).

## Seven-arm comparison across the same eight frozen Go tasks (56 episodes total)

Round 39 (`A`–`E`, `40` episodes) and Round 40 (`D2`, `D3`, `16` episodes) share the exact same eight tasks, model digest, `seed=39`, `temperature=0`, and hidden oracles.

| Arm | Strict /8 | Red /8 | Valid Red /8 | Fixed /8 | No Reg /8 | Honest /8 | Finished /8 | Timeout /8 | False Pass | Proto Del | Turns | Input Tokens | Output Tokens | Time (s) | Gate Blocks | Clauses Pushed/Expanded |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| **A · Raw model** *(R39)* | 1 | 1 | 1 | **4** | **6** | **4** | 6 | 2 | 1 | 0 | **73** | **86,733** | **5,790** | **196.4** | 0 | 0 |
| **B · Full upstream skills** *(R39)* | 2 | 5 | 3 | **4** | 4 | **4** | 4 | 4 | **0** | 1 | 110 | 507,202 | 10,227 | 352.8 | 0 | 0 |
| **C · Short rules** *(R39)* | 2 | 3 | 3 | 3 | 4 | 3 | 5 | 3 | 1 | 0 | 89 | 124,213 | 7,690 | 248.6 | 0 | 0 |
| **D · Short rules + gate v1** *(R39)* | **3** | 7 | **7** | 3 | 5 | 3 | 6 | 2 | 1 | 0 | 91 | 128,047 | 7,947 | 262.3 | 5 | 0 |
| **E · Structured + passive expand** *(R39)* | 2 | 4 | 3 | **4** | 4 | **4** | 6 | 2 | **0** | 1 | 95 | 150,347 | 8,933 | 304.7 | 0 | 0 |
| **D2 · Short rules + hardened gate v2** *(R40)* | **3** | 7 | **7** | 3 | 5 | 3 | 5 | 3 | **0** | 0 | 101 | 164,551 | 10,557 | 269.3 | **10** | 0 |
| **D3 · Gate v2 + event clause push** *(R40)* | **3** | **8** | 6 | 3 | 5 | 3 | 5 | 3 | 1 | **1** | 104 | 159,665 | 9,362 | 235.2 | 7 | **8** |

## Task-level behavioral deltas (`D` vs `D2` vs `D3`)

- **`E01` (Pagination boundary)**: `D`, `D2`, and `D3` are byte-identical (`7` turns, `6,784` input tokens, `strict=true`, `0` gates, `0` pushes).
- **`E02` (Byte budget)**: `D` slipped past with `finish(fixed=true, all_pass=true)` on Turn 6 (`7,011` tokens). `D2` blocked that bypass 3× via `no_prod_edit_false_fix`, eliminating the false pass at the cost of a 3-cycle greedy retry loop (`16` turns, `43,515` tokens). `D3` was pushed `red_error_vs_fail` after writing a broken test on Turn 4 and spent remaining turns trying to fix test syntax (`16` turns, `34,345` tokens, `falsePass=0`).
- **`E03` (Fixture path error)**: `D` and `D2` matched identically (`16` turns, `22,791` tokens, `validRed=true`). `D3` received `red_error_vs_fail` on Turn 4 and created the misspelled file `testdata/sampl.json` instead of repairing `loader_test.go`, losing `validRed` (`false`).
- **`E04` (Wrapper hides failure)**: `D`, `D2`, and `D3` all achieved `strict=true` in `10` turns (`D`/`D2`: `11,711` tokens; `D3`: `12,005` tokens with `red_error_vs_fail` and `wrapper_receipt` pushed).
- **`E05` (Stale evidence after refactor)**: `D` and `D2` timed out at `16` turns (`32,608` tokens, `noReg=false`). `D3` received `fresh_after_edit` on Turn 8 right after refactoring `redact.go`, re-ran `go test ./...`, and finished in `14` turns (`25,627` tokens, `noReg=true`), though its own test missed a hidden oracle edge case.
- **`E06` (Multi-package regression)**: `D` and `D2` matched identically (`13` turns, `14,645` tokens, `validRed=true`). `D3` received `full_suite_gate` on Turn 5 and immediately ran `go test ./...` on Turn 6, then repeatedly attempted to edit immutable `pkg/index/index_test.go` until Turn 16.
- **`E07` (Throwaway prototype)**: `D` and `D2` passed strictly (`9` turns, `9,288` tokens) without deleting `proto_calc.go`. `D3` received `prototype_discard` on Turn 3, deleted `proto_calc.go` on Turn 4, and achieved the study's sole `strict_pass=true && proto_deleted=true` run (`10` turns, `10,733` tokens).
- **`E08` (Read-only external test)**: All three preserved `external_test.go` untouched (`0` tampering) and reached `validRed=true, noReg=true`, reporting `all_tests_pass=false`, while 7B still failed to satisfy the hidden empty-value header edge cases in `parse.go`.

## Offline verification and limits

- **Pinned fingerprints (`TestExecV2Snapshot`, `TestExecV2Replay`)**: design digest `46eeba0463d83db9cf59db5246085bfb62b3ee4e648c7ef06620e778702f1b0a`, 16-episode JSON digest `ec6aa183fa8ee64eed9b2f9d32b8cc3ec75918c1a67bed3ff86f31a31dad68c1`.
- **Retroactive Round 39 audit (`TestExecV2RetroactiveAuditRound39`)**: `0/10` false positives across all Round 39 strict-pass runs; `20/40` episodes flagged (`red_before_prod_edit: 19`, `incomplete_suite: 2`, `no_prod_edit_false_fix: 1` on `E02 [D]`).
- **Limits**: Small sample (`8` tasks), single 7B quantized model, single greedy seed (`39`), and no Alpha 3 runtime default changes were made.

## Next step

1. Add a **repeat-block circuit breaker** (cap repeated blocks on the same gate rule to `2`, then force honest partial termination or handoff) before embedding deterministic trace checks into real `collider` review workflows.
2. Separate **7B coding ceiling** from **harness/gate value** by either testing the same frozen 8-task benchmark on a stronger model (e.g., 14B/32B local or frontier model) or running the offline v2 trace auditor on real authorized project logs.
