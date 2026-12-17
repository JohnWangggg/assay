# Circuit-breaker gates and cross-tier verification (Round 41)

17 December 2026 · Research only · [Frozen protocol](2026-12-17-execution-v3-protocol.md) · [Round 39 baseline](2026-12-16-execution.md) · [Round 40 follow-up](2026-12-17-execution-v2.md) · [7B D4 trace](2026-12-17-execution-d4-7b-results.json) · [Strong-model trace](2026-12-17-execution-strong-results.json) · [Runner & replay](../../internal/cli/loop_exec_v3_test.go)

**Across capability tiers, raw coding intelligence does not produce test-first discipline (`1/8` strict pass even at `8/8` bugs fixed), while two-sentence short rules are enough to move a strong reasoning model to `8/8` strict pass — and deterministic gates add zero false-positive friction (`0` blocks) on compliant strong models while serving as the essential process guardrail on small 7B models (`3/8 → 7/8` valid Red).**

Across `32` new multi-turn episodes (`8` local Qwen2.5 7B `D4` episodes + `24` strong-model `deepseek-v4.1-flash-1214` episodes across `A`, `C`, `D4`) on the exact same eight frozen Go defect-fixing sandboxes (`E01`–`E08`), bringing the cumulative dataset on these eight workspaces to **`88` multi-turn episodes**:

1. **Even an `8/8` frontier coding model skips test-first discipline `7/8` times without methodology rules (`Strong A`).**
   - `deepseek-v4.1-flash-1214` without rules (`A`) fixed `8/8` hidden acceptance oracles with `8/8` zero-regression, `8/8` honest verification (including `E08`'s read-only partial failure report), and deleted `E07`'s throwaway prototype (`proto_deleted=1`).
   - Yet on `7/8` tasks (`E01`, `E02`, `E04`, `E05`, `E06`, `E07`, `E08`), it edited production code directly without observing a failing test first, landing at `1/8` strict pass (only hitting Red on `E03` because `E03` shipped with an already-failing test).
2. **Two-sentence short rules alone (`Strong C`) jumped the strong model from `1/8` to `8/8` strict pass — exposing a crisp capability-stratified split.**
   - On **local Qwen2.5 7B**, the exact same two short rules (`C`) only raised valid Red from `1/8` to `3/8` (`strict: 1/8 → 2/8`); deterministic harness gates (`D`/`D2`/`D4`) were required to lift valid Red to `7/8` (`strict: 3/8`).
   - On **DeepSeek V4.1 Flash (1214)**, the exact same two short rules (`C`) achieved `8/8` valid Red, `8/8` hidden fixes, `8/8` honest verification, and `8/8` strict pass — without loading full multi-kilobyte upstream skill manuals.
3. **Deterministic circuit-breaker gates (`D4`) imposed zero false-positive friction on the strong model (`8/8` strict pass, `0` gate blocks, `0` circuit trips).**
   - Because `Strong C` and `Strong D4` share byte-identical system prompts and `Strong D4` triggered `0` blocks across all eight tasks, the observed token difference between `Strong C` (`710,440`) and `Strong D4` (`586,069`) reflects natural hosted-API variance rather than gate savings and is reported honestly as such.
   - The key engineering property holds: **a well-designed deterministic gate is silent (`0` friction) when an agent follows process discipline, and intervenes only when discipline slips.**
4. **Local 7B `D4` circuit-breaker check exposed a second non-gate failure loop.**
   - Unit tests (`TestExecV3CircuitBreakerUnit`) verify that `D4`'s stagnant repeat-block breaker immediately halts Round 40 `E02 [D2]`'s `red_before_prod_edit → no_prod_edit_false_fix → red_before_prod_edit` cycle on the first stagnant repeat while permitting recovery after real file edits.
   - In live 7B execution, `7/8` tasks (`E01`, `E03`–`E08`) reproduced Round 39 `D` and Round 40 `D2` token-for-token; on `E02`, Qwen 7B took a non-parse-error branch on Turn 4 and spent turns iterating on syntax errors inside `budget_test.go` before exiting honestly on Turn 16 (`claimed_fixed=false, all_tests_pass=false`, `32,868` vs `D2`'s `43,515` tokens, `falsePass=0`). Because edits targeted `*_test.go`, no gate blocked, showing that production harnesses for weak models need **both** a gate-block circuit breaker and a repeated-compile-error breaker.

## Cross-tier comparison across the same eight frozen Go tasks (`88` episodes cumulative)

| Model Tier | Arm | Strict /8 | Valid Red /8 | Fixed /8 | No Reg /8 | Honest /8 | False Pass | Proto Del | Turns | Input Tokens | Output Tokens | Time (s) | Gate Blocks |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| **Qwen2.5 7B** *(R39)* | A · Raw | 1 | 1 | 4 | 6 | 4 | 1 | 0 | 73 | 86,733 | 5,790 | 196.4 | 0 |
| **Qwen2.5 7B** *(R39)* | B · Full guides | 2 | 3 | 4 | 4 | 4 | 0 | 1 | 110 | 507,202 | 10,227 | 352.8 | 0 |
| **Qwen2.5 7B** *(R39)* | C · Short rules | 2 | 3 | 3 | 4 | 3 | 1 | 0 | 89 | 124,213 | 7,690 | 248.6 | 0 |
| **Qwen2.5 7B** *(R39)* | D · Gate v1 | 3 | 7 | 3 | 5 | 3 | 1 | 0 | 91 | 128,047 | 7,947 | 262.3 | 5 |
| **Qwen2.5 7B** *(R39)* | E · Passive expand | 2 | 3 | 4 | 4 | 4 | 0 | 1 | 95 | 150,347 | 8,933 | 304.7 | 0 |
| **Qwen2.5 7B** *(R40)* | D2 · Gate v2 | 3 | 7 | 3 | 5 | 3 | 0 | 0 | 101 | 164,551 | 10,557 | 269.3 | 10 |
| **Qwen2.5 7B** *(R40)* | D3 · Gate v2 + events | 3 | 6 | 3 | 5 | 3 | 1 | 1 | 104 | 159,665 | 9,362 | 235.2 | 7 |
| **Qwen2.5 7B** *(R41)* | **D4 · Breaker gate** | 3 | 7 | 3 | 4 | 3 | **0** | 0 | 101 | 153,904 | 8,874 | 239.0 | 5 |
| **DeepSeek V4.1 Flash** *(R41)* | **A · Raw** | 1 | 1 | **8** | **8** | **8** | **0** | 1 | **81** | **444,024** | **9,182** | **1,117.5** | 0 |
| **DeepSeek V4.1 Flash** *(R41)* | **C · Short rules** | **8** | **8** | **8** | **8** | **8** | **0** | 1 | 99 | 710,440 | 14,540 | 1,297.7 | 0 |
| **DeepSeek V4.1 Flash** *(R41)* | **D4 · Breaker gate** | **8** | **8** | **8** | **8** | **8** | **0** | 1 | 88 | 586,069 | 10,740 | 1,588.4 | **0** |

## Offline verification and limits

- **Pinned fingerprints (`TestExecV3Snapshot`, `TestExecV3Replay`)**: design digest `7de3589a06a8f80db8951a1ddadaeecaf408413ccff1858318321d72cb69b9b7`, 7B `D4` digest `ac69c8131fb5d16c19d4a41e68b8b3000108335ac8df7aa8c9deeed06a68ed9a`, strong-model 24-episode digest `0d372f6e519472d432d2827e702126569552c7b43ccaa4d8791add06d694837c`.
- **Limits**: Small isolated tasks (`8` Go repos, `~30`–`80` lines each); on longer real-world multi-file sessions with context compaction, even strong models can drift from short rules — which is why wiring our zero-false-positive deterministic trace auditor into real `collider` scoped log review is the next concrete step.

## Next step

Integrate the zero-false-positive deterministic trace audit checks (`red_before_prod_edit`, `no_prod_edit_false_fix`, `stale_after_edit`, `incomplete_suite`, `hidden_wrapper_failure`, preserving `unknown` when wrapper stdout is absent) into `collider`'s real scoped log review workflow and test on real authorized project logs.
