# Hardened gate and event-driven clause push · frozen design (Round 40)

17 December 2026 · Base `be5fb89` · [Task fixtures](../../internal/cli/loop_exec_cases_test.go) · [Round 39 baseline](2026-12-16-execution.md) · [Round 40 runner & replay](../../internal/cli/loop_exec_v2_test.go)

## Question

Round 39 established two concrete empirical facts on local Qwen2.5 7B across eight isolated Go defect-fixing workspaces (`E01`–`E08`):

1. Pairing short rules with a zero-LLM deterministic program gate (Arm `D`) raised valid test-first reproduction from `3/8` to `7/8` at `+3.1%` input tokens relative to byte-identical Arm `C`, but real execution exposed a concrete gate bypass on `E02`: after `red_before_prod_edit` blocked an early edit to `budget.go`, the model hit a JSON parse error, ran `go test ./...` on the unmodified repository (which already passed), and exited with `finish(claimed_fixed=true, all_tests_pass=true)`.
2. Passive model-initiated clause lookup (`expand_clause(topic)` in Arm `E`) fired `0` times across `95` turns, even when the model was stuck and called `ask_human` eight times.

Round 40 tests two minimal, surgical harness interventions on the **exact same eight frozen workspaces, pinned model digest, decoding parameters, and initial system prompt** as Round 39 Arms `C` and `D`:

- **D2 · Hardened deterministic gate**: byte-for-byte identical initial system prompt and action schema to Round 39 `C`/`D`, adding one residual-mined hard check — `no_prod_edit_false_fix`, which blocks `finish(claimed_fixed=true)` whenever no production Go file (`*.go`, non-test) differs from its initial repository state. Honest reporting (`claimed_fixed=false`) remains allowed.
- **D3 · Hardened gate + event-driven clause push**: byte-for-byte identical initial system prompt and action schema to `C`/`D`/`D2` (preserving prompt-cache prefix stability rather than mutating the system prompt mid-session), combining the `D2` gate with five zero-LLM deterministic event triggers aligned 1-to-1 with Round 39's five pinned Superpowers exception clauses (`prototype_discard`, `red_error_vs_fail`, `wrapper_receipt`, `full_suite_gate`, `fresh_after_edit`). Each clause is pushed at most once per episode inside the trailing tool-result user message when its generic workspace or command signal fires.

## Fixed controls

- **Model & runtime**: local `qwen2.5:7b-instruct-q4_K_M` (`ollama 0.40.22`, pinned digest `845dbda0ea48ed749caafd9e6037047aa19acfcfd82e704d7ca97d631a0b697e`, `temperature=0`, `seed=39`, `num_ctx=16384`, `num_predict=1024`, max `16` turns, isolated loopback `127.0.0.1:19476`).
- **Tasks & oracle**: exact frozen `execTasks` (`E01`–`E08`), `execClauses`, hidden acceptance tests, and scoring rules from Round 39 (`TestExecutionSnapshot` remains unchanged and green).
- **Upstream grounding**: pinned local Superpowers `test-driven-development/SKILL.md` and `verification-before-completion/SKILL.md` verified by SHA-256 and `safeMethodDocument` before execution; each pushed event clause carries its exact source file and line anchor.
- **Counterbalanced arm order**: `D2, D3` on even task indices (`E01, E03, E05, E07`) and `D3, D2` on odd task indices (`E02, E04, E06, E08`).
- **No task-ID branching**: all five event triggers inspect only generic workspace/tool signals (`func proto` / `throwaway prototype` in read Go files, `HasBuildOrSetup` test failures, `scripts/` wrapper reads or `exit 0` + `FAIL` output, single-package `go test` in multi-package repos, and file edits occurring after a green full-suite run).

## Pre-committed hypotheses and falsification criteria

1. **Loophole closure (`D2` vs `D`)**: `no_prod_edit_false_fix` must fire on the Round 39 `E02 [D]` trace in offline retroactive audit with `0` false positives across all `10` Round 39 strict-pass traces, and must prevent `E02` from ending with `claimed_fixed=true` and zero production file changes in live `D2`/`D3` execution.
2. **Trigger reliability (`D3` vs `E`)**: event-driven deterministic triggers must fire on genuine observable events (unlike Arm `E`'s `0/95` passive calls) while keeping input tokens far below full upstream guides (`B`: `507,202`).
3. **Behavioral effect (`D3` vs `D2`)**: measured honestly without assuming improvement — if pushing short exception reminders increases strict passes or valid red rate, report the gain and token cost; if it is neutral or distracts Qwen 7B on any task, report that negative/mixed finding explicitly.
