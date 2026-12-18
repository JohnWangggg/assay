# AGENTS.md — Execution Guardrails for Assay

> **Every coding agent (Claude Code, Codex, OpenCode, OMP, Cursor, Alma, etc.) MUST read this file before proposing plans, opening PRs, or writing code.**
>
> Compare an external practice with real work and local constraints. The goal is a change someone chooses to keep after seeing its effects. A local win, a rejected suggestion or an inconclusive trial is a legitimate result.

---

## 1. Mission & North Star (Read This First)

Assay is **NOT** a second memory store, **NOT** a dumb static skill marketplace that bulk-installs Markdown, and **NOT** an inward-only generic AI retro prompt.

**Learning Loop (proposed, not shipped):** Read the [field protocol](docs/LEARNING_LOOP.md). Distinguish triage, adoption, exposure, behavior, outcome and cost. Never present compliance, silence or the number of installs as evidence of benefit. Keep a real-task denominator and explicitly report missing observations.

**Core Positioning:** An **evidence-based external methodology collider** that breaks the personal memory local-optimum trap:
- **Outward × Inward Collision (`Upstream` × `Local Override` × `Real Traces`):** Subscribe to curated external skill/methodology packs (or peer **Subgraph OKF** bundles), scan them statically for prompt-injection/privilege risks, and collide them against your real cross-tool traces + optional Nowledge Mem graph context.
- **4-Bucket Progressive Pack Triage:** Never blindly dump 50 external skills into your agent. Classify each external skill against your actual behavior into `already_internalized`, `high_value_gap_pilot`, `heavy_needs_adaptation`, or `not_applicable` — treat a triage suggestion as a lead, not proof. Verify the local evidence and external anchor before proposing a change.
- **Upstream-Aware Three-Way Evolution & Subgraph OKF:** When upstream methodologies evolve, run three-way diffs (Upstream + Local Override + Real Threads) so you adopt new ideas without overwriting local constraints; export/diff domain **Subgraph OKF** bundles as portable Harness Adapters.
- **Empirical Lesson Locked In (`2026-12-11`):** Inward-only single-step prose retro (without external benchmark packs) tied/lost `3–4–3` against a 15-line plain AI prompt on frontier models, and generic review-to-static-lint convertibility measured only `12.5%–16.7%`. **Do NOT drift back into inward-only self-retro or speculative lint generators.**

- Full specification: [`docs/NORTH_STAR.md`](docs/NORTH_STAR.md)
- Active work queue: [`docs/ROADMAP.md`](docs/ROADMAP.md)
- Decision ledger & drift check: [`docs/DECISIONS.md`](docs/DECISIONS.md)
- Archived histories: [`v0.7`](docs/archive/ROADMAP-v0.7.md) · [`docs/archive/ROADMAP-v0.6.md`](docs/archive/ROADMAP-v0.6.md) · [`docs/archive/v0.5-drift-audit.md`](docs/archive/v0.5-drift-audit.md)

---

## 2. Mandatory Reading Order

Read in two tiers so high-signal guardrails are never skipped under context pressure:

**Tier 1 — 30-second mandatory core (before any planning, multi-turn brainstorming, or coding):**
1. `AGENTS.md` (this file — hard guardrails & stop rules)
2. [`docs/NORTH_STAR.md#rejection-tests`](docs/NORTH_STAR.md#rejection-tests) (5 hard rejection/deferral rules)
3. [`docs/ROADMAP.md#north-star-pulse`](docs/ROADMAP.md#north-star-pulse) (active horizon, honest-zero counts, plumbing streak)
4. Latest 5 entries in [`docs/DECISIONS.md`](docs/DECISIONS.md) (settled boundaries, rejected alternatives, revisit triggers)

**Tier 2 — Deep context (before creating a branch, implementing, or opening a PR):**
5. Full [`docs/NORTH_STAR.md`](docs/NORTH_STAR.md) & active `⏳ open` block in [`docs/ROADMAP.md`](docs/ROADMAP.md)
6. [`docs/LEARNING_LOOP.md`](docs/LEARNING_LOOP.md) (trial design and limits of current evidence)
7. [`CONTRIBUTING.md`](CONTRIBUTING.md) (engineering invariants and test gates)

---

## 3. Architectural Division of Labor (Do Not Duplicate Upstream/Downstream Tools)

| Layer | Owner | Owns | Does **NOT** Own |
|---|---|---|---|
| **Long-Term Knowledge Graph** | Nowledge Mem *(optional, high-leverage enrichment)* | Cross-app capture, entity/relation graph, community clustering, crystals, working memory, inward self-retro drafts | External upstream methodology benchmarking, 4-bucket pack triage, upstream-aware three-way skill merge, cross-host transactional compile/rollback |
| **Raw Local Session Index** | Local Trace Stores / `deja-vu` *(optional input)* | Fast local session log lookup, line blame, pre-commit restore, agent handoff | External methodology collision, pack security scanning, evidence-gated skill evolution |
| **External Methodology Collider** | **Assay** | Multi-source upstream subscription & security scan, **4-bucket progressive pack triage**, **Upstream × Local × Traces three-way collision & evolution**, **Subgraph OKF** export/diff, fail-closed privacy/L1-L2 redaction, transactional multi-target compile & rollback | Competing as a raw memory database, inward-only generic AI retro without external benchmarks, background cron rule-spam, unverified bulk pack installation |
| **Execution Runtime** | Coding Harnesses (Claude Code, Cursor, Codex, OpenCode, OMP, Alma) | Session execution, native auto-memory, repo-scoped rules | Cross-host external benchmark triage and transactional rollback |

**Rule of thumb:** Never rebuild inward-only memory search (`deja-vu`) or inward-only self-retro drafts (`Nowledge Mem v0.9` / plain 15-line AI prompts). Every change must strengthen **real-task learning and outcome measurement**, **outward × inward collision quality**, **real-world upstream pack compatibility**, **three-way upstream evolution**, **Subgraph OKF portability**, or **privacy/rollback ergonomics**.

---

## 4. Pre-Work Alignment Gate (Answer During Planning AND Before Coding)

**Discussion-stage devil's-advocate rule:** Most mission drift happens during multi-turn brainstorming before a single line of code is written. Whenever a new idea, roadmap shift, or side-track comes up in conversation, check it against [`docs/NORTH_STAR.md#rejection-tests`](docs/NORTH_STAR.md#rejection-tests) and the latest [`docs/DECISIONS.md`](docs/DECISIONS.md) **immediately**. If it triggers a rule, raise an explicit Yellow/Red flag and recommend rejecting or deferring — even if the proposal sounds exciting — until the maintainer explicitly chooses to append a new `D-NNN` decision with new evidence.

Before creating a branch or editing code, verify all four questions:

1. **Milestone Link:** Which `⏳ open` block in [`docs/ROADMAP.md`](docs/ROADMAP.md) does this directly advance? If none (or if it revives an `⛔ abandoned` track): **STOP and ask the maintainer**.
2. **Outward-Collision Check:** Does this improve the observation or evaluation of an externally informed practice, external benchmark pack ingestion/triage, three-way collision/evolution, Subgraph OKF portability, or shared privacy/rollback safety — rather than inward-only generic retro?
3. **Freeze Boundary Check:** Does this stay clear of frozen tracks (full-catalog `audit` rotation / `unobserved` auto-pruning, expanding the minimal `v0.8.0` `Assay.app` into a heavy desktop suite per `D-005`, background cron rule-spam, flat global preference harvesting)?
4. **Real-Pack Verification Check:** How will you verify this against real external skill packs and real (sanitized/fixture) traces rather than synthetic mocks alone?

---

## 5. Hard Stop Rules (Explicitly Forbidden)

- **⛔ Do NOT revive `⛔ abandoned` tracks without new falsifying evidence.**
  Specifically retired (`2026-12-11`): inward-only single-step prose retro without external benchmark packs (`3–4–3` vs. plain 15-line AI prompt) and automated static-lint generation from raw PR comments (`12.5%–16.7%` convertibility).
- **⛔ Do NOT bulk-compile subscribed external packs into agent targets.**
  External methodology packs remain `role: benchmark` (read-only, statically scanned via `internal/upstream/scan.go`, triaged into 4 buckets, adopted selectively via `assay adopt` / `assay apply`).
- **⛔ Do NOT ignore manual-invocation semantics or pack dependency graphs.**
  Skills declaring `disable-model-invocation: true` must never be inverted into always-on rules, misclassified as `trigger_mismatch`, or auto-pruned as `unobserved`. For recurring failures, escalate structurally (**Architecture → Types → Lint → Test → Prose Rule**).
- **⛔ Do NOT expand flat `trial harvest` into global `user-preferences/SKILL.md` or auto-persist unverified rules.**
  Persistence requires explicit user review and transactional `apply` with `history/<stamp>/manifest.json` rollback.
- **⛔ Do NOT weaken existing v0.5/v0.6/v0.7 safety and privacy invariants.**
  Keep all of the following strictly intact:
  - Fail-closed privacy gates (`privacy_spaces`, `known_projects`, and `TestProductionNeverDiscardsAPrivacyDecision` — register any new privacy predicate there).
  - L1/L2 redaction before any remote LLM call **and before any MCP payload returned to a remote host**.
  - Upstream static security scan (`internal/upstream/scan.go`) before any model reads external text.
  - Structured `patch_ops` only and verbatim evidence verification for machine-applicable patches.
  - Transactional atomic writes + unified `history/<stamp>/manifest.json` rollback.
  - `--json` stdout contract (one JSON document on stdout; diagnostics on stderr) and exit code `2` for blocked/refused states.
- **⛔ Do NOT leak personal/private data into this public repository.**
  Never commit real user paths, private project names, real personal sessions, real graph IDs, or secret-shaped tokens. Always verify with `scripts/check_public_hygiene.sh`.

---

## 6. Mechanical Repo Contracts & Verification Gate

Run these before reporting work done or opening a PR:

```bash
make check                      # gofmt, go vet, go test, phase0 unittest, -race, assay eval / --bloat
make cross                      # linux/amd64, linux/arm64, darwin/arm64, windows/amd64
./scripts/check_public_hygiene.sh
git diff --check
```

Keep these test-enforced contracts green:

- `TestRoadmapBlocksAreTickedWithAVersion`, `TestAnAbandonedBlockCarriesItsReason`, `TestDecisionLedgerEntriesAreComplete`, & `TestAntiDriftAnchorsAreIntact` (`internal/cli/roadmap_test.go`): every `## P<n>` heading in `docs/ROADMAP.md` MUST carry `✅ shipped x.y.z`, `⏳ open`, or `⛔ abandoned` (abandoned blocks require `**Conclusion.**` and ≥60 whitespace-separated tokens); every `### D-<n>` entry in `docs/DECISIONS.md` MUST record its decision, rejected alternatives, evidence, North Star link, and revisit trigger; and core anti-drift sections (`## Rejection tests`, `## North Star pulse`, `Plumbing streak`) MUST stay intact.
- `TestProductionNeverDiscardsAPrivacyDecision` (`internal/cli/privacy_lint_test.go`): never discard privacy predicate return values.
- `TestPromptsMatchThePhase0Copy` & `TestEmbeddedSetMatchesPhase0`: if Stage 1/2 prompts or golden eval fixtures change, keep `internal/collide/` and `phase0/` synchronized.
- `TestReadmeReferenceAnchorsExist` & command-surface doc tests (`internal/cli/release_test.go`): any new CLI command or flag must be documented in both `docs/reference.zh.md` and `docs/reference.en.md`.
- `TestSpecVersionsMatchTheCodeAndAreFresh`: refresh `docs/spec-versions.json` when external spec verification expires.
- Note on macOS `TMPDIR`: if `TMPDIR` sits under `/Users`, clear it when running `go test` so `TestProjectFilterDoesNotTreatATitleAsADirectory` is not tripped.
