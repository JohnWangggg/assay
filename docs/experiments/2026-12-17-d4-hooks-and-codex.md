# D4 circuit-breaker hooks, 20K compaction-cliff scanner, and Codex trace-audit (Round 46)

17 December 2026 · Phase 1 of [post-`0.8.0-alpha.4` roadmap](2026-12-17-post-alpha4-roadmap.md) · [Hook implementation](../../internal/cli/hook.go) · [Codex adapter](../../internal/cli/loop_sources_codex.go) · [Scanner](../../internal/upstream/scan.go) · [Tests](../../internal/cli/hook_test.go)

**Round 46 closes the loop between runtime enforcement, upstream skill hygiene, and cross-host trace auditing: (1) productizing Round 41's proven `D4` circuit-breaker gate into `collider hook check` and sidecar-only `collider hook export` (`claude-code`, `codex`, `omp`), (2) adding a non-blocking `20,000`-byte host compaction-cliff alert (`compaction_truncation_risk`) to `collider sync --diff`, and (3) extending `collider loop observe --trace-audit` to Codex rollout JSONL logs (`--source codex`).**

## What shipped

1. **`collider hook check` & `collider hook export`** ([`internal/cli/hook.go`](../../internal/cli/hook.go)):
   - Zero-LLM deterministic runtime hook evaluator (`--event pre-tool|post-tool|stop`, `--state`, `--project`, `--max-blocks 2`, `--json`), reusing Round 43's multi-language classifiers (`Go`, `Python`, `JS/TS`, `Rust`, `Swift`, piped `pytest | tail` Red detection, and Codex `apply_patch` path extraction).
   - Enforces `red_before_prod_edit` on `pre-tool` and `hidden_wrapper_failure` / `stale_after_edit` / `incomplete_suite` / `false_pass_claim` on `stop` using exact OS exit code `2` (quiet `exitError` in [`root.go`](../../internal/cli/root.go) so stderr stays clean for host harnesses).
   - **D4 circuit breaker**: after `--max-blocks` (default `2`) blocks on a rule, subsequent attempts trip the breaker (`circuit_breaker_tripped: true`, exit `0`) so weak models never burn tokens in infinite retry loops. Compliant models and `stop_hook_active: true` pass silently (`exit 0`, `0` blocks).
   - **`collider hook export --target claude-code|codex|omp`** emits transparent sidecar-only configs (stdout or `--out <dir>`) with explicit uninstall notes, never modifying `~/.claude/settings.json` or `~/.codex/hooks.json`.
2. **20K compaction-cliff scanner (`compaction_truncation_risk`)** ([`internal/upstream/scan.go`](../../internal/upstream/scan.go)):
   - Non-blocking alert emitted by `ScanSkills` / `collider sync --diff` whenever an upstream `SKILL.md` reaches `>= 18,000` bytes toward the `20,000`-byte host compaction truncation limit (`#2481`).
3. **Codex rollout JSONL support (`--source codex`)** ([`internal/cli/loop_sources_codex.go`](../../internal/cli/loop_sources_codex.go)):
   - Parses real Codex rollout JSONL (`session_meta`, `response_item` messages, `function_call` `exec_command`/`shell_command`, `custom_tool_call` `apply_patch`, and `event_msg` `context_compacted`/`compacted`) with strict project scope enforcement and zero privacy leaks.

## Verification

| Check | Result |
|---|---|
| `collider hook check` unit + live CLI binary test | ✅ Clean TDD silent (`0` blocks); `red_before_prod_edit` blocks twice with OS exit `2`, 3rd attempt trips D4 breaker (`exit 0`); `stale_after_edit`/`incomplete_suite`/`stop_hook_active` & Codex `apply_patch` all verified |
| `collider hook export` (`claude-code`, `codex`, `omp`) | ✅ Valid JSON (`715 B` / `761 B`) and ESM (`630 B`); invalid target rejected with exit `2` |
| Live `obra/superpowers v7.1.0` (`522986da`) `collider sync --diff --json` | ✅ Flagged **exactly `2/15`** skills non-blockingly: `executing-plans` (`19,928 B`, within `72 B`) and `subagent-driven-development` (`19,980 B`, within `20 B`) |
| Live local Codex rollout sessions (`~/.codex/sessions/2026/.../*.jsonl`) | ✅ **`5/5` parsed cleanly** with `--source codex --trace-audit`, `0` privacy leaks; synthetic Codex TDD + compaction + out-of-scope refusal integration tests passed |
| `TestReferenceDocumentsTheCommandSurface`, `make check`, `make cross`, `check_public_hygiene.sh` | ✅ All gates passed |
