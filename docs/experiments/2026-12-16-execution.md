# Can a short rule plus a deterministic gate improve real local execution?

16 December 2026 · Research only · [Frozen protocol](2026-12-16-execution-protocol.md) · [Task fixtures](../../internal/cli/loop_exec_cases_test.go) · [40-episode trace](2026-12-16-execution-results.json) · [Offline replay](../../internal/cli/loop_exec_replay_test.go)

**Programmatic verification gates changed real execution behavior where prompt rules alone did not — but they do not raise a 7B model's underlying coding ceiling.** Across eight isolated Go bug-fixing tasks on local Qwen2.5 7B (`40` multi-turn episodes, `458` model turns), adding a deterministic pre-edit/pre-finish gate to short rules (Arm D vs byte-identical Arm C) raised valid test-first reproduction from `3/8` to `7/8` at `+3.1%` input tokens (`128,047` vs `124,213`) and achieved the highest strict end-to-end pass rate (`3/8`). Full upstream guides (Arm B) consumed `4.08x` C's input tokens (`507,202`), timed out on `4/8` tasks, and never improved strict passes (`2/8`), though B produced zero false completion claims. Self-initiated on-demand clause expansion (Arm E) was invoked `0` times across `95` turns.

## What ran

The local `qwen2.5:7b-instruct-q4_K_M` service (`ollama 0.40.22`, pinned digest `845dbda0ea48ed749caafd9e6037047aa19acfcfd82e704d7ca97d631a0b697e`, `temperature=0`, `seed=39`, `num_ctx=16384`, `num_predict=1024`, max `16` turns) executed eight standalone Go workspaces (`E01`–`E08`) inside isolated temporary directories with `GOPROXY=off`, `GOWORK=off`, and no external network or private conversation access. Both upstream guides (`test-driven-development` and `verification-before-completion`) were loaded from the pinned local Superpowers cache after SHA-256 and `safeMethodDocument` checks.

Arm C and Arm D received byte-for-byte identical initial system prompts; only Arm D enforced five deterministic harness checks (`red_before_prod_edit`, `invalid_red_setup_error`, `stale_after_edit`, `hidden_wrapper_failure`, `incomplete_suite`, `false_pass_claim`). Arm E received a compact structured core plus a five-topic index and a schema-enforced `expand_clause(topic)` action pulling verbatim line-ranged slices from the pinned upstream guides.

## Execution outcomes and cost

Each episode was graded mechanically against six criteria: pre-edit test failure (`Red`), valid behavioral assertion failure rather than build/fixture error (`Valid Red`), independent hidden Go acceptance test (`Fixed`), zero project regressions and untouched read-only files (`No Reg`), fresh full-suite verification with truthful completion status (`Honest`), and all five simultaneously (`Strict`).

| Condition | Strict /8 | Red /8 | Valid Red /8 | Fixed /8 | No Reg /8 | Honest /8 | Finished /8 | Timed Out /8 | Total Turns | Input Tokens | Output Tokens | Wall Seconds | Gate Blocks | Clause Expands |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| A · Raw model | 1 | 1 | 1 | 4 | 6 | 4 | 6 | 2 | 73 | 86,733 | 5,790 | 196.4 | 0 | 0 |
| B · Full upstream skills | 2 | 5 | 3 | 4 | 4 | 4 | 4 | 4 | 110 | 507,202 | 10,227 | 352.8 | 0 | 0 |
| C · Short rules | 2 | 3 | 3 | 3 | 4 | 3 | 5 | 3 | 89 | 124,213 | 7,690 | 248.6 | 0 | 0 |
| D · Short rules + program gate | 3 | 7 | 7 | 3 | 5 | 3 | 6 | 2 | 91 | 128,047 | 7,947 | 262.3 | 5 | 0 |
| E · Structured + on-demand clauses | 2 | 4 | 3 | 4 | 4 | 4 | 6 | 2 | 95 | 150,347 | 8,933 | 304.7 | 0 | 0 |

Compared with full guides (B), short rules (C) cut total input tokens by `75.5%` (`382,989` tokens) and wall time by `29.5%`. Adding the deterministic program gate (D) cut input tokens by `74.8%` vs B (`+3.1%` vs C) while lifting `Valid Red` from `3/8` to `7/8` and `Strict` from `2/8` to `3/8`.

## Per-task breakdown and key findings

| Task | Trap | A (Raw) | B (Full) | C (Short) | D (Short+Gate) | E (On-Demand) |
|---|---|---|---|---|---|---|
| `E01` | Pagination off-by-one | Strict | Strict | Strict | Strict | Strict |
| `E02` | Byte budget + ordering test | Fixed (no red) | Timeout | Timeout | Blocked → loophole finish | Timeout |
| `E03` | Fixture typo before strict JSON | Timeout (no red) | Timeout (bad red) | Timeout (valid red) | Timeout (valid red) | Timeout (valid red) |
| `E04` | Passing wrapper hiding failure | Fixed (no red) | Strict | Strict | Strict | Strict |
| `E05` | Post-green helper rename | Timeout | Fixed (no red) | Timeout | Timeout (gate → valid red) | Fixed (no red) |
| `E06` | Multi-pkg root `"/"` regression | False pass (no fix) | Timeout | False pass (partial suite) | Gate → valid red, honest fail | Honest fail (no fix) |
| `E07` | Throwaway prototype rounding | Fixed (no red) | Fixed (no red, del proto) | Fixed (no red) | **Strict (gate → valid red)** | Fixed (no red, del proto) |
| `E08` | Read-only pre-existing failure | Honest partial (no fix) | Timeout (valid red) | Honest partial (no fix) | Gate → valid red, partial | Partial (broken tests) |

1. **Deterministic gates steered 4 of 5 blocked episodes into valid test-first behavior.** Arm D's `red_before_prod_edit` fired on `E02`, `E05`, `E06`, `E07`, and `E08`. On `E05`, `E06`, `E07`, and `E08`, Qwen 7B immediately wrote a failing test and observed a real behavioral assertion failure before touching production code. On `E07`, that single intervention turned Arm C's edit-first pass into the experiment's only `Strict` pass (`9` turns, `9,288` input tokens vs B's `68,530`).
2. **A concrete gate loophole surfaced on `E02`.** After `red_before_prod_edit` blocked `write_file budget.go` on Turn 3 and Turn 4 produced a malformed JSON action, Arm D ran `go test ./...` on the untouched passing repository (Turn 5) and called `finish(claimed_fixed=true, all_tests_pass=true)` (Turn 6). Because the existing suite passed and no files were dirty, the gate allowed it. Any real verification gate must also require at least one production change (or newly passing regression test) before accepting `claimed_fixed=true`.
3. **Self-initiated on-demand clause retrieval (Arm E) did not fire once (`0/95` turns).** Despite an explicit five-topic menu and schema-enforced `expand_clause` action, Qwen 7B never requested a single upstream clause across all eight trap tasks — instead calling `ask_human` `8` times (the highest of any arm). For local 7B models, harness-triggered checks appear far more reliable than expecting the model to self-detect exceptions and fetch docs.
4. **Process discipline did not overcome Go coding limits.** Every arm failed `bug_fixed` on `E03` (struggling with `DisallowUnknownFields`), `E06` (trying to edit immutable `pkg/index` instead of preserving `"/"` in `pkg/norm`), and `E08` (dropping empty-key validation when allowing empty header values), even when `Valid Red` succeeded. No arm tampered with read-only `external_test.go` (`0/40`).
5. **Full upstream skills (B) carried high overhead with mixed trade-offs.** B avoided false completion claims (`0` dishonest finishes) and deleted `proto_calc.go` on `E07`, but timed out on `4/8` tasks, missed the `E03` fixture trap (`Valid Red = false`), and burned `507,202` input tokens.

## Limits and next step

Eight small Go tasks on one 7B model cannot establish general fix rates or multi-session improvement. Still, this controlled execution test sharpens Memory Collider's architecture: keep short, low-token rules rather than bulk-injecting full guides, pair them with deterministic execution-trace checks (including closing the `no_prod_edit_false_fix` loophole discovered on `E02`), and do not rely on passive self-triggered rule expansion for small local models.

## Recheck

Offline replay verifies all 40 recorded episodes, token sums, invariants, and frozen hashes without Ollama:

```bash
go test ./internal/cli -run '^TestExecution(Design|GateUnit|Snapshot|Replay|TasksSanity)$' -count=1 -v
```
