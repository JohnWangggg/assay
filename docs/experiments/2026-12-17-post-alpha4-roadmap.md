# Post-`0.8.0-alpha.4` Strategic Roadmap (2026-12-17)

17 December 2026 · Grounded in live ecosystem audit (`2026-12-17`) and Rounds 38–45 empirical results · [External watch](2026-12-17-external-watch.md) · [Round 43 multi-language trace-audit](2026-12-17-trace-audit-multilang.md) · [Round 44 superpowers v7.1.0 collision](2026-12-17-superpowers-v710-collision.md)

## 1. Live landscape snapshot (`2026-12-17`)

- **Mega skill & methodology packs (saturated 140k–350k★ space)**: `mattpocock/skills` (`349,981★`), `obra/superpowers` (`339,328★`, `v7.1.0`), `affaan-m/ECC` (`324,044★`), `garrytan/gstack` (`144,478★`, *"PRs that carry their own evidence"* + destructive-command guards).
- **Automated text-space skill optimizers**: `microsoft/SkillOpt` (`20,029★`) and `NousResearch/hermes-agent-self-evolution` (`5,989★`, DSPy + GEPA).
- **Native host hooks & verification (December 2026 releases)**: `anthropics/claude-code` (`v2.1.351`, Dec 16), `openai/codex` (`rust-v0.178.0`, Dec 15 — native hooks + `codex exec` footprints), `anomalyco/opencode` (`process-daemon-v0.6.1`, `233,653★`).
- **Research convergence (`2026-12-15`–`16`)**: prefix-cache economics (`Frames`, `arXiv:2612.25352v1`), local residual-failure runtime controllers (`AnchorOpt`, `arXiv:2612.25069v1`), Pareto hook optimization (`NavRSI`, `arXiv:2612.25663v1`), lossless transcript/storage auditing (`arXiv:2612.25039v1`), and *certain answers* with explicit `unknown` (`CertMem`, `arXiv:2612.24625v1`).

## 2. Positioning decision

**Do not compete in:**
1. Authoring another mega skill catalog (`300k★` red ocean).
2. Black-box LLM rewriting of `SKILL.md` (crowded by `SkillOpt`/GEPA; risks prompt-cache churn and clobbering local overrides).
3. Endless offline synthetic benchmark rounds once core laws are established (`88` controlled episodes + `8` multi-language real sessions + `superpowers v7.1.0` collision already proved them).

**Own the uncrowded, vendor-neutral control plane:**
1. **Zero-LLM, cross-host, honest-`unknown` execution trace auditing (`loop observe --trace-audit`)** across Claude Code, Codex, OMP, and Alma.
2. **Safe three-way upstream skill evolution (`sync --diff` + `retro --upstream` + `rollback`)** that protects `## 本地覆盖` / preserve zones and warns on `20,000`-byte host compaction cliffs (`#2481`).
3. **Exportable deterministic circuit-breaker hooks (`collider hook`)**: productizing Round 41's proven `D4` controller (`3/8 → 7/8` Red-first on 7B, `0` false blocks on compliant strong models, `75%` fewer input tokens, byte-stable system prompt prefix).

## 3. Execution plan (Rounds 46–48)

### Phase 1 · Round 46 (Immediate): Runtime Hook Productization + Compaction-Cliff Alert + Codex Audit
1. **`collider hook check` & `collider hook export`**:
   - Zero-LLM deterministic `PreToolUse` / `PostToolUse` / `Stop` checker enforcing `D4` (`red_before_prod_edit`, `stale_after_edit`, `incomplete_suite`, `hidden_wrapper_failure`) with an explicit `--max-blocks` circuit breaker (default `2`) and `stop_hook_active` anti-loop guard, reusing Round 43's multi-language classifiers.
   - `collider hook export --target claude-code|codex|omp` generates transparent, reviewable, sidecar-only config snippets without mutating live host settings.
2. **20K compaction-cliff static alert (`compaction_truncation_risk`)**:
   - Non-blocking alert in `internal/upstream/scan.go` (`collider sync --diff`) whenever `SKILL.md` reaches `>= 18,000` bytes (warning zone toward the `20,000`-character compaction truncation cut empirically exposed in `superpowers v7.1.0`).
3. **Codex rollout JSONL support (`--source codex`) in `loop observe --trace-audit`**:
   - Parse real Codex `session_meta`, `response_item` (`message`, `function_call` `exec_command`, `custom_tool_call` `apply_patch`), and compaction events with strict scope checks and zero-leak output.

### Phase 2 · Round 47: Public `v0.8.0` Release & Empirical Write-up
- Merge `feat/v08-learning-loop` cleanly into `main`, cut `v0.8.0` (updating public GitHub from `v0.7.0`, Dec 11), and publish grounded empirical write-ups backed by Rounds 39–46 data.

### Phase 3 · 7-Day Field Dogfooding (Review Window: 29 December 2026)
- Run exported `D4` hooks and `--trace-audit` on real daily projects for 7 days; measure false-block rate and real bug catches; expand three-way upstream validation to `garrytan/gstack` and `affaan-m/ECC`.
