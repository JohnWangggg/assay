# Circuit-breaker gate and cross-tier verification · frozen design (Round 41)

17 December 2026 · Base `8629d9d` · [Task fixtures](../../internal/cli/loop_exec_cases_test.go) · [Round 39 baseline](2026-12-16-execution.md) · [Round 40 follow-up](2026-12-17-execution-v2.md) · [Round 41 runner & replay](../../internal/cli/loop_exec_v3_test.go)

## Questions

Round 40 proved that adding `no_prod_edit_false_fix` (`D2`) eliminated false full-pass claims (`falsePass: 1 → 0`), but revealed two unresolved issues:

1. **Greedy repeat-block retry loops**: when trapped between `red_before_prod_edit` and `no_prod_edit_false_fix` on `E02`, local Qwen2.5 7B (`temperature=0`) repeated the exact same 5-turn cycle three times until the 16-turn timeout, inflating `E02` from `7,011` to `43,515` input tokens.
2. **Separating gate value from 7B coding ceiling**: across Rounds 39 and 40, Qwen2.5 7B's hidden-oracle fix rate stayed bounded at `3/8`–`4/8`, leaving open how deterministic gates behave on a strong coding model whose underlying fix rate is much higher.

Round 41 answers both questions on the **exact same eight frozen Go defect-fixing workspaces (`E01`–`E08`)** and hidden acceptance oracles:

### Part 1 · Repeat-block circuit breaker (`D4`) on local Qwen2.5 7B (8 episodes)

- **Arm `D4` (Hardened gate + stagnant repeat-block circuit breaker)**: byte-for-byte identical initial system prompt and action schema to `C`/`D`/`D2`, adding a zero-LLM circuit breaker to the `D2` gate:
  - Track a workspace mutation counter `writeCount` (incremented on every successful `write_file` or `delete_file`) and the last `writeCount` at which each gate rule blocked (`lastBlockWriteCount[rule]`) plus total blocks per rule (`ruleBlocks[rule]`).
  - **Stagnant repeat trip**: if the **same** blocking gate rule fires again with **zero intervening workspace edits** (`writeCount == lastBlockWriteCount[rule]`), OR if the same rule reaches its **3rd** block (`ruleBlocks[rule] >= 3`), the circuit breaker trips immediately (`circuit_tripped=true`, `circuit_rule=<rule>`), terminating the episode cleanly with `finished=false, claimed_fixed=false, claimed_all_pass=false` instead of burning remaining turns.
  - Because `D4` keeps every legitimate first block and allows iterative recovery whenever files actually change, unaffected tasks must remain behaviorally identical to `D`/`D2`, while `E02` should trip cleanly on the first stagnant repeat instead of spinning to 16 turns.

### Part 2 · Cross-tier capability study on a strong coding model (24 episodes)

- **Model**: pinned dated checkpoint `deepseek-v4.1-flash-1214` invoked via the local loopback Magpie gateway (`http://127.0.0.1:3425/v1/chat/completions`, `temperature=0`, `max_tokens=2048`, max `16` turns, no credentials stored or logged).
- **Three arms × 8 frozen tasks (`24` episodes)**:
  - **Arm `A` (Raw strong model)**: task prompt + minimal JSON action contract only (measures spontaneous coding capability and unprompted TDD/verification discipline).
  - **Arm `C` (Strong model + short rules only)**: exact same two manually condensed short rules from Rounds 38–40, with no blocking gate (measures whether a strong model obeys short prose rules on trap tasks like `E03`, `E04`, `E05`, `E06`, `E07`, `E08` without enforcement).
  - **Arm `D4` (Strong model + short rules + circuit-breaker gate)**: byte-for-byte identical initial system prompt to `C`, paired with the exact same zero-LLM `D4` deterministic gate.
- **Counterbalanced arm order**: rotates `A, C, D4` across `E01`–`E08` (`ti % 3`).

## Pre-committed hypotheses and falsification criteria

1. **Circuit breaker efficacy (`7B D4` vs `7B D2`)**: `D4` must preserve `strict_pass=3/8`, `valid_red=7/8`, `falsePass=0`, and token-for-token parity on the 7 non-looping tasks while cutting `E02`'s token burn and turns substantially via `circuit_tripped=true`.
2. **Capability vs discipline separation (Strong `A` vs `C` vs `D4`)**: measure honestly whether (a) strong `A` fixes far more bugs than 7B yet skips TDD/strict verification, (b) short rules alone (`C`) suffice on a strong model or still leak on traps like `E07`/`E06`/`E04`, and (c) deterministic gates (`D4`) lift strict end-to-end passes without hurting fix rate or causing spurious circuit trips.
