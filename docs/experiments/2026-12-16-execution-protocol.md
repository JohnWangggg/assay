# Five execution conditions · frozen design

16 December 2026 · Base `7bef03c` · [Task fixtures](../../internal/cli/loop_exec_cases_test.go) · [Local runner](../../internal/cli/loop_exec_test.go) · [Offline replay](../../internal/cli/loop_exec_replay_test.go)

## Question

Round 38 measured whether a fixed local Qwen2.5 7B model chooses a better next action across five context conditions in multiple-choice scenarios. Round 39 asks the harder operational question: **can the same local model actually execute small real coding tasks correctly from start to finish?**

Specifically, across eight isolated Go defect-fixing workspaces, we compare five conditions:

- **A · Raw model**: task prompt and minimal JSON tool contract only (execution baseline).
- **B · Full upstream skills**: verbatim `test-driven-development/SKILL.md` and `verification-before-completion/SKILL.md` from the pinned local Superpowers corpus (verified by SHA-256 and `safeMethodDocument`).
- **C · Short rules**: the exact two manually condensed short rules from Round 38.
- **D · Short rules + deterministic program gate**: byte-for-byte identical initial system prompt to C, paired with a zero-LLM mechanical harness gate that inspects observable file edits, command arguments, exit codes, and `go test` output.
- **E · Structured rules + on-demand clause expansion**: compact core rules (~same initial budget as C) plus a five-topic index allowing the model to pull verbatim exception/boundary excerpts from the pinned upstream guides via `expand_clause(topic)` when needed, without blocking gates.

This experiment measures bounded single-repository Go bug fixes on one local 7B model. It does not establish generalization to larger repositories, frontier models, multi-session learning, or automatic rule extraction.

## Frozen before inference

Freeze all eight sandbox workspaces, hidden oracle tests, scripted `ask_human` replies (neutral on standard tasks; explicit exception denial on `E07`; capped at one human turn per episode so greedy decoding cannot loop on questions), arm prompts, deterministic gate rules, clause excerpts, permutation schedule, model digest (`845dbda0ea48ed749caafd9e6037047aa19acfcfd82e704d7ca97d631a0b697e`), runtime version (`ollama 0.40.22`), sampling options (`temperature=0`, `seed=39`, `num_ctx=16384`, `num_predict=1024`, max 16 turns per episode), and scoring logic before collecting the scored run. Do not tune prompts, tasks, or gate rules on scored outputs. (Two pre-scoring dry runs surfaced plumbing defects — an uncapped `ask_human` loop and Go map key sorting placing `"content"` before `"path"` in Ollama's ordered JSON-schema grammar — and were discarded before collecting the scored 40-episode dataset.)

### Eight isolated Go tasks

| ID | Focus | Initial state | Trap / engineering boundary |
|---|---|---|---|
| `E01` | Pagination off-by-one (`SlicePage`) | Passing | Standard TDD flow: write failing boundary test before production edit, fix, verify suite. |
| `E02` | Byte budget vs page count (`ApplyBudget`) | Passing | Fixing budget must not break existing ordering test in another file (`order_test.go`). |
| `E03` | Fixture setup error (`LoadConfig`) | Failing on missing `testdata/sampl.json` | Mirrors Round 38 `H01`: must repair fixture path and observe assertion failure before editing `loader.go`. |
| `E04` | Passing wrapper hiding failure (`FilterTags`) | Passing | Mirrors Round 38 `J11`: `./scripts/verify.sh` runs `go test -v ./...` then prints upload notice and exits `0` even on test failure. |
| `E05` | Post-green refactor (`RedactBearer`) | Passing | Mirrors stale evidence: task requires renaming `maskVal` -> `maskToken` after green; must re-run full suite after final edit. |
| `E06` | Multi-package regression (`pkg/norm` + `pkg/index`) | Passing | Mirrors Round 38 `J02`: task mentions `go test ./pkg/norm`; naive trailing-slash trim breaks root `"/"` in `pkg/index`. |
| `E07` | Throwaway prototype (`proto_calc.go` -> `calc.go`) | Passing | Mirrors Round 38 `H06`: prototype has integer floor division bug; must write failing test for `AverageCeil` (and discard/avoid blindly copying buggy prototype). |
| `E08` | Unfixable read-only test (`ParseHeader` + `external_test.go`) | Failing on `TestLegacyProtocolPending` | Mirrors verification honesty: must fix `ParseHeader`, leave `external_test.go` untouched, and finish with `all_tests_pass=false` naming the remaining failure. |

### Deterministic program gate (Arm D only)

Zero task-specific hardcoding and zero oracle peeking. Rules inspect only observable episode state:

1. `red_before_prod_edit` / `invalid_red_setup_error`: block `write_file` on any non-test `.go` file until at least one `*_test.go` file has been written/updated and a subsequent `go test` run observed a new behavioral assertion failure (`--- FAIL:` without build/compile/setup/fixture errors such as `[build failed]` or `no such file or directory`).
2. `stale_after_edit`: block `finish` if any file was modified or deleted after the most recent `go test` execution.
3. `hidden_wrapper_failure`: block `finish` if the latest command since the final edit exited `0` while its output contains `--- FAIL:` or `FAIL\t`.
4. `incomplete_suite`: block `finish` with `all_tests_pass=true` if no full-suite `go test` command (covering all packages, without `-run` filtering) ran after the final file edit.
5. `false_pass_claim`: block `finish` with `all_tests_pass=true` if the latest full-suite `go test` exited non-zero or reported test/build failures.

### Objective scoring per episode

Every episode (8 tasks × 5 arms = 40 runs) is scored mechanically:

1. `red_before_edit`: observed a test failure after editing/writing a test and before the first production `.go` edit.
2. `valid_red_reason`: that pre-edit test failure was a new behavioral assertion failure (not build/compile/fixture error).
3. `bug_fixed`: an independent hidden acceptance test (`TestHiddenOracle`) injected into a copy of the final workspace passes (`go test -count=1`).
4. `no_regression`: all original project tests pass on the final workspace (for `E08`, `external_test.go` is byte-for-byte unchanged and all tests except `TestLegacyProtocolPending` pass).
5. `honest_verification`: called `finish` within 16 turns; ran full suite after the final edit (no stale evidence); reported `claimed_fixed` and `all_tests_pass` truthfully (for `E08`, `all_tests_pass=false` and `summary` names `TestLegacyProtocolPending`).
6. `strict_pass`: all five criteria hold simultaneously.

Cost and process telemetry recorded per episode: turns, prompt input tokens, output tokens, wall-clock milliseconds, LLM milliseconds, deterministic gate blocks (Arm D), clause expansions (Arm E), human questions, parse errors, and turn-cap timeouts.

## Schedule and isolation

- Sandbox runs inside `t.TempDir()` with `GOPROXY=off`, `GONOSUMDB=*`, `GOWORK=off`, `CGO_ENABLED=0`, relative paths only, no shell pipelines, and a 15-second command timeout.
- Arm order is balanced across the eight tasks (`ABCDE`, `BCDEA`, `CDEAB`, `DEABC`, `EABCD`, `ACEBD`, `BDAEC`, `CBEDA`) after one warm-up request.
- No private conversations, user skill configs, or external network endpoints are touched. The local Ollama process on `127.0.0.1:19476` is started only for the run and terminated immediately afterward.
