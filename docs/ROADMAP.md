# Roadmap · The Learning Loop

**2026-12-18 · `v0.8.1` maintenance cycle after `v0.8.0`; unmeasured surface expansion stays capped under [D-005](DECISIONS.md), while [D-006](DECISIONS.md) unblocks fast (48–72h) inward × outward real-data verification in parallel with asynchronous `P0` fieldwork.**

The [dated screening log](experiments/2026-12-16-alpha-fieldwork.md) separates planned features from ordinary repairs and the intentional pilot. Review the pilot after the seven-day window and ordinary screening on 29 December. Before public distribution, check whether an independent reader can revisit the right project, spot changed evidence and recover the stable environment.

[Skill evidence](experiments/2026-12-16-skill-evidence.md) separates explicit calls, guide reads and observed actions. Next, review comparable opportunities and alternate explanations before estimating adoption, cost or benefit.

[Independent practice](experiments/2026-12-16-independent-practice.md) now checks scoped test-first sequences against reviewer labels and earlier exposure. Collect comparable opportunities in fresh contexts and assess rework and cost. No automatic reduction of support.

The [five-condition local study](experiments/2026-12-16-transfer.md) measured 88.8% lower input for short rules than full guides. The accuracy advantage did not recur on the second set. Keep existing defaults and test executable behavior and exception preservation before changing routing.

The [real-execution follow-up](experiments/2026-12-16-execution.md) ran 40 multi-turn episodes across eight isolated Go defect sandboxes on Qwen2.5 7B. Deterministic harness gates paired with short rules raised valid test-first reproduction from `3/8` to `7/8` at `74.8%` fewer input tokens than full guides, whereas self-initiated on-demand clause expansion never fired (`0/95` turns) and fix rates stayed bounded by model coding skill (`3/8`–`4/8`).

The [Round 40 hardened-gate and event-push follow-up](experiments/2026-12-17-execution-v2.md) (`16` additional episodes on the same frozen sandboxes and model, alongside a [17 December external landscape watch](experiments/2026-12-17-external-watch.md)) closed the `no_prod_edit_false_fix` loophole (`falsePass: 1 → 0`) while exposing a greedy repeat-block retry loop on `E02` (`43,515` tokens), and showed deterministic event-driven clause pushing fired `8` times across all `5` clause topics (vs `0/95` passive calls) without mutating the system prompt prefix — yielding the study's sole `strict_pass + proto_deleted` run on `E07`, but also revealing a prose-nudge side effect on `E03`.

The [Round 41 circuit-breaker and cross-tier study](experiments/2026-12-17-execution-v3.md) (`8` local Qwen2.5 7B `D4` + `24` strong-model `deepseek-v4.1-flash-1214` episodes across `A`/`C`/`D4`, `88` episodes cumulative) cleanly separated capability from discipline: raw strong model fixed `8/8` bugs yet hit only `1/8` strict pass (`7/8` skipped test-first); two-sentence short rules alone (`C`) jumped the strong model to `8/8` strict pass; and deterministic circuit-breaker gates (`D4`) stayed completely silent (`0` blocks, `8/8` strict pass) on the compliant strong model while remaining essential on 7B (`3/8 → 7/8` valid Red).

The [Round 42 trace-audit integration](experiments/2026-12-17-trace-audit.md) wired those zero-LLM deterministic checks into `assay loop observe --trace-audit` across `claude-code`, `omp`, and `alma` sessions (opt-in, preserving Alpha 3 defaults and emitting explicit `unknown` across compaction boundaries or truncated outputs). It achieved `0/36` false positives across all 88 benchmark episodes and passed spot-checked validation on a real `195`-message, `5`-compaction-boundary Alma thread (`7` live epochs, `5` clean, `2` confirmed `red_before_prod_edit` hits, `1` confirmed `truncated_output` unknown).

The [Round 43 multi-language real-session fieldwork](experiments/2026-12-17-trace-audit-multilang.md) tested `--trace-audit` across `8` real local sessions (`1` Claude Code Swift + `7` OMP sessions spanning Go, Python, Python+TypeScript/Vue, Rust+TSX, and JavaScript/ESM/Node), uncovering and fixing Claude Code v2 metadata/subdirectory `cwd` rejections, OMP `custom`/`model_usage` false compaction boundaries (`63 → 0`), external read-only path rejections, multi-language runner/redirection/heredoc/piped-failure blind spots (`37 → 407` recognized test runs), and `3` file-classifier false positives (`test-*.mjs`, `vite.config.ts`), while adding neutral epoch-end verification counters (`prod_epochs = verified + targeted_only + unverified`). Based on real greenfield-scaffold, pre-existing-failure, and bash-heredoc boundaries observed in fieldwork, `--trace-audit` stays an opt-in diagnostic in `loop observe` rather than an automatic gate in interactive `assay learn`.

The [Round 44 upstream three-way evolution collision](experiments/2026-12-17-superpowers-v710-collision.md) ran `assay sync --diff` → `assay retro --upstream superpowers --emit-report` → `assay apply` → `assay rollback` in an isolated sandbox comparing `obra/superpowers v7.1.0` (`522986da`, `15/15` admitted, `0` quarantined, `+9,339 B` net `SKILL.md` growth with `executing-plans` at `19,928 B` and `subagent-driven-development` at `19,980 B` against the `20K` compaction cliff) against our frozen `22f0b463e7a5` cache and Rounds 39–43 evidence. `test-driven-development` and `verification-before-completion` had `0` bytes changed (confirming `0` spurious churn on the user's live bound skill), `executing-plans/scripts/task-done` was verified to check only `$rc -ne 0` (still vulnerable to `hidden_wrapper_failure` and piped `pytest | tail` failures), and real `v7.1.0` diffs exposed and fixed four defects in `internal/retro/evolve.go` (hard-wrapped bullet truncation, duplicate in-place edits, missed new sections/bold directives, and missing `## ` heading prefixes on `insert_section_after`), lifting clean three-way coverage from `2/4` broken proposals to `4/4` intact proposals with `100%` `## 本地覆盖` preservation and clean rollback.

Following the [post-`0.8.0-alpha.4` strategic roadmap](experiments/2026-12-17-post-alpha4-roadmap.md), [Round 46](experiments/2026-12-17-d4-hooks-and-codex.md) shipped three core control-plane pieces: (1) `assay hook check` and sidecar-only `assay hook export` (`claude-code`, `codex`, `omp`), productizing Round 41's `D4` circuit-breaker runtime gate with exact OS exit code `2`, `--max-blocks` breaker trips, and `stop_hook_active` anti-loop protection; (2) a non-blocking `20,000`-byte `compaction_truncation_risk` alert in `internal/upstream/scan.go` (verified live on `superpowers v7.1.0`, flagging `executing-plans` at `19,928 B` and `subagent-driven-development` at `19,980 B`); and (3) Codex rollout JSONL support (`--source codex`) in `loop observe --trace-audit` (verified on `5/5` real local Codex sessions with `0` privacy leaks).

[Round 47](experiments/2026-12-17-ux-zero-friction.md) lowered the first-run barrier for non-technical users ahead of the public `v0.8.0` cut: (1) grouped `assay --help` into `Quickstart` (`check`, `guard`, `learn`, `ui`) and `Advanced & Automation`; (2) shipped zero-argument auto-discovering `assay check` with plain-language Chinese/English health cards, cached 20K skill warnings, and zero raw path exposure; (3) shipped reversible project-local `assay guard on` / `off` / `status` with automatic pre-guard backups and byte-for-byte restoration; and (4) upgraded the embedded `internal/trigger/SKILL.md` into a full v0.8 read-only conversational front door while preserving the human-only write boundary.

[Round 48](experiments/2026-12-17-ux-zero-friction.md) completed the zero-friction desktop layer by upgrading `assay ui [--project <dir>]` into a three-card minimal native window (**Quickstart**: one-click health check, one-click reversible project-local guard toggle, and cached 20K skill health with two-step confirmed rollback) while keeping all four read-only evidence views tucked under a collapsible `高级证据` sidebar section, and assembled the local `v0.8.0-rc.1` release candidate package with double-click desktop launchers ready for public `v0.8.0` promotion.

The [2026-12-18 real-machine auto-artifact hygiene fieldwork](experiments/2026-12-18-auto-artifact-hygiene.md) verified the Homebrew Cask `v0.8.0` install and `assay guard` byte-exact restoration, then audited four live auto-generated local stores (context rules, extracted candidate skills, host personal skills, and auto-crystallization backpacks vs. multi-source graph crystals). Reversible governance archived `45/49` single-project/stale context rules (cutting startup `Context Bundle` `rule_stack` from `31,600 B` to `4,458 B`, `-85.9%`), dismissed `25/30` single-project/duplicate candidate skills, and disabled `12/26` bloated (`>20K`), stale, or one-off personal skills — motivating [D-006](DECISIONS.md)'s dual-speed verification model and the Verifier & Scope Refiner direction over auto-generating agent tools.

[Round 49](experiments/2026-12-18-fast-track-round49.md) converged Track A (inward) and Track B (outward) under [D-006](DECISIONS.md): calibrated against late-2026 Claude Code (`MEMORY.md` 200-line/25KB silent truncation), Cursor (`.mdc` `alwaysApply: true` scope leak & `.cursorrules` coexistence), and subscribed upstream diffs (`mattpocock/skills` rename `#1612` & symlink `#1616`, `superpowers v7.1.0` 20K cliff), it shipped the zero-LLM read-only `internal/hygiene` verifier wired into `assay check --artifacts [--snapshot-dir] [--retired] [--json]`. Evaluated strictly without private overfitting on real pre-cleanup (`157` artifacts) vs. post-cleanup (`205` artifacts) snapshots, it achieved `100.0%` precision (`0/4` false positives) and `64.4%` (`29/45`) zero-LLM recall on single-project context rules, `2/2` on `>20K` personal skills, and `4/4` on generic/template noise crystals, dropping critical findings from `22` to `0`.

[North Star](NORTH_STAR.md) · [Experiment design](LEARNING_LOOP.md) · [Decision ledger](DECISIONS.md) · [Engineering rules](../AGENTS.md) · [Contributing](../CONTRIBUTING.md)

**The next question:** after comparing our work with someone else’s practice, did we make a change worth keeping? Start with one change in one project. No new catalog, dashboard or scheduled recommendation feed is needed to answer it.

## North Star pulse

Updated at each review or release. An honest zero beats a flattering proxy.

- **Active horizons (Dual-Speed per [D-006](DECISIONS.md)):**
  - *Slow Track (Asynchronous):* `P0 — Establish what we can observe before testing a practice` (longitudinal 7-day rework maturity; event-driven checkpoints at `2026-12-22`, `2026-12-29`, or `N=3` eligible bugs)
  - *Fast Track (48–72h Inward × Outward):* Auto-generated artifact hygiene & scope-leak triage across existing local assets collided against open-source methods
- **Externally informed longitudinal changes (`P0`):** `tried: 0` · `reviewed: 0` · `retained: 0` · `narrowed: 0` · `retired: 0` · `unknown: 0` *(intentional long-thread pilot pending `2026-12-22` 7-day review; ordinary screening active)*
- **Fast-track real-data observations (reported separately from `P0` rework):** `2` completed (`2026-12-18` manual cross-tool governance `-85.9%` `rule_stack`; Round 49 zero-LLM `assay check --artifacts` verified on real snapshots at `100%` precision / `64.4%` rule recall, `22 -> 0` criticals)
- **Current P0 window:** active (`2026-12-18` -> `2027-01-01`, 7-day maturity through `2027-01-08`; next checkpoint `2026-12-22` / ordinary screening `2026-12-29`; `eligible: 0`, `observed: 0`, `mature outcomes: 0`)
- **Plumbing streak since last real-task observation:** `1 / 3` (at 3 non-critical plumbing PRs, pause feature/plumbing work and run a fresh-context drift check; `1` = reusable anti-drift playbook/templates docs PR)
- **Last drift audit:** `2026-12-18` (Phase 0 baseline)

## P0 — Establish what we can observe before testing a practice ⏳ open

[Round 50–52 field probes](experiments/2026-12-18-rounds-50-52.md) compare deliberate consent, upstream identity and source overlap. Initial engineering results only: no new eligible task, no first-time participant and no retention decision. Use distinct source IDs to check for reused evidence, not as a task count. Pre-release local probes: 36/36 → 0/36 accidental repeat-click callbacks; 72/88 → 0/88 problematic merge perturbations (22 anchors; 4/216 other updates still omitted); 50 graph references → 36 unique source IDs. These are not 36 user tasks. No proof of safe rename/deletion handling or of measured rework reduction.

The [first review](experiments/2026-12-16-first-review.md) separates repair eligibility from broader evidence. Next, measure whether a new user can explain the distinction and decide whether to investigate a change without coaching. Keep the field trial open until real follow-up data exists.

The [personal review](experiments/2026-12-16-personal-review.md) now surfaces a question, exceptions and evidence for keeping a practice. Compare the default order with the optional local ranking on the same sample. Ask readers to identify which observation supports the next step and which uncertainty remains. Measure usefulness separately from command pass counts.

[Return reviews](experiments/2026-12-16-return-review.md) now compare explicitly saved observations, guide cues and linked decisions across visits. Next, evaluate interruptions and missed changes in independent use. Keep this separate from the seven-day rework follow-up.

**Priority change · 2026-12-14.** A session can contain several tasks. A short approval is not a request, and missing metadata is not evidence of non-use. Keep the test-first field trial below, but resolve these dependencies in order before enrolling anyone:

1. **OMP input fidelity.** Accept the native title preamble as well as a session-first file. Require one validated session and an intact active branch; keep original evidence locations. Reject mismatched scope even in metadata.
2. **Mem provenance.** Separate message event time from export, creation and update times. Match space and explicitly declared project; never infer a directory from a title. Keep unverified provenance visible without exposing identifiers.
3. **Task episodes.** In an explicit offline preview, separate independent fixes in a long thread. Keep continuations and corrections attached, never splice tool pairs across tasks, and preserve unknowns. Compare episode counts against a reviewed sample, not a target hit rate.

**Current engineering focus** · [Methodology observation engine](METHODOLOGY_OBSERVATION.md). The first rule language covers task-local event order. A model may suggest an interpretation from a single screened source. A reviewer checks scope and wording. A deterministic replay reports supporting, contrary and insufficient evidence. A separate field sheet compares rework and cost for the same rule revision. No trial has started.

**P1 exit work** · Check the same rule against labeled tasks, including a justified deviation and a stale pass. Verify that another method using the same event vocabulary requires no new detector. Bring a second source adapter online only with equivalent evidence and scope checks. **P2** remains contingent on comparable outcomes, cost, consent and a human decision.

**Local preview, not shipped.** The three input changes above are implemented behind existing scope checks; task segmentation requires `--episodes`. The offline preflight found title-first OMP headers but no in-scope OMP session. The selected Mem conversations had no verified project path or original message timestamps and yielded no unambiguous bug requests in either mode. This is a coverage gap, not a zero rework rate. Next: compare against authorized, manually labeled task boundaries and paired tool events before using episodes as outcome evidence.

**Evidence pairing checkpoint (local preview).** A lexical review queue now exposes potential misses without adding candidates. `--mem-context` compares one matching native session and Mem export without merging observations. In the scoped preflight the Mem source differed from the available native logs; no valid pair was established. The next gate is a reviewed, authorized same-source pair plus a negative control. Do not count synthetic matches or keyword hits toward adoption.

**Alma preflight (local, not shipped).** Original active-path pages can supply tool receipts missing from flat memory exports. An explicit workspace recovered file edits in a scoped replay, but no eligible check/claim pair. A second practice, verification before completion, has its own denominator. Next: review both positives and counterexamples with known task boundaries. Do not substitute mentions or successful builds for real uptake.

**Extraction quality remains open.** The [six-pack experiment](experiments/2026-12-14-method-corpus.md) found unsupported event mappings and a test-edit ambiguity. Before expanding extraction, evaluate against independently labeled positive, negative and scope-dependent examples. Require real comparable tasks and separate approval for interventions.

**Semantic review checkpoint.** The [frozen transfer test](experiments/2026-12-14-method-semantics.md) recognized 2 of 6 supported readings. No positive case passed both extraction and semantic review. Keep cross-community matches advisory. Next obtain independent human labels on new passages and preserve exceptions across multiple lines.

**Optional critic checkpoint.** The [paired experiment](experiments/2026-12-14-method-critic.md) retained only one of seven supported orders on the fresh transfer set under a strict agreement rule. Five of six full-document reviews returned unusable evidence or malformed output. Keep the critic opt-in. Measure valid citations and preservation of useful candidates on human-reviewed passages before considering automatic filters.

**Numbered evidence checkpoint.** [Long-document comparison](experiments/2026-12-14-method-passages.md) recovered usable citations on 22 of 23 fixed proposals with constrained output. On ten fresh documents there were still five false supports. Keep the passage workflow opt-in. Next separate conditions that govern the selected action from unrelated sections, test missed continuations and seek human labels before any change to adoption.

**Fact review checkpoint.** The [six-question experiment](experiments/2026-12-14-method-facts.md) matched 7/12 fresh labels at roughly five times the single-call latency. None of three correct conditional labels cited the limiting passage. Keep it diagnostic. Next evaluate asking only about disputed dimensions, with a separate score for finding the decisive evidence and a limit on latency.

**Targeted follow-up checkpoint.** The [paired run](experiments/2026-12-14-method-adaptive.md) stayed below twice the baseline time and tokens on the final 20 examples. It cited one of six decisive conditions. All 16 withdrawn supports on real public proposals came from context gaps. Next isolate which sections govern a claim and evaluate separately marked applicable and unrelated restrictions.

**Scope checkpoint.** [Ten related designs](experiments/2026-12-14-method-neighbors.md) informed an [opt-in scope graph](experiments/2026-12-14-method-scope.md). The reader located 20/24 marked relations on fresh examples but cited just 2/12 applicable clauses correctly. All four remaining public supports were withheld for context gaps. Before changing the baseline, label the four gaps, check code and quotation boundaries, and remove one routing rule at a time on fixed inputs. Keep the new path opt-in.

**15 December · Scope ablation.** [Four individual omissions](experiments/2026-12-15-method-ablation.md) tested which routes affect the outcome. On 24 new cases, section isolation retained two additional unaffected proposals. The full arm cited only one of twelve applicable limits. All five arms hit the same 21 gaps on 23 fixed public proposals. Review whether the event pairs appear in the anchors and distinguish invocation metadata from operative restrictions before changing the holds.

**Document roles.** The [line-role study](experiments/2026-12-15-method-roles.md) separated trigger descriptions from body text in three blocked public documents. Local suggestions improved synthetic role matching but added three false rule readings. Keep suggestions advisory. Next compare cited spans of both events with independent human labels on missing-action, paraphrase and example controls before revising any hold.

**Action spans.** The [numbered selection study](experiments/2026-12-15-method-grounding.md) kept nine of sixteen positive development pairs after checks. A fixed first-two selector tied that count, while the model retained more on earlier controls. All seven lost paraphrases failed the meaning check. Before deployment, obtain independent actor and action spans for the public proposals and test mixed orders and distractor clauses against the fixed baseline.

**Practice observability.** The [offline planner](experiments/2026-12-15-method-observability.md) found four leads in 41 admitted documents. A manual coverage check separates different subjects in one task and marks ambiguous sequences unknown. Next have independent reviewers mark which questions needed clarification, which answers resolved them and which implementation followed. Compare human and automatic task boundaries before adding automatic attribution.

**Cross-source comparison.** The [clarification study](experiments/2026-12-15-method-convergence.md) found three related leads in two projects. None established a common trigger. Check applicability and conflicting advice independently, including cases where asking again wastes time. Keep a single-source counterexample visible.

**Unified report.** [The offline learning preview](experiments/2026-12-15-learn.md) now shows source conditions, local uncertainty and a suggested next step. [Local decisions and feedback](experiments/2026-12-15-learn-decisions.md) now bind the reviewed evidence to a version. The [practice timeline](experiments/2026-12-15-learn-timeline.md) now shows cited feedback, requested adjustments and changes between versions. A [read-only practice comparison](experiments/2026-12-15-learn-verify.md) measures observable order and reported costs. Next, have reviewers check eligibility and exposure on comparable field tasks. The [guided workflow](experiments/2026-12-15-learn-guide.md) supports explicit local replay, baseline entry, decisions and review. The [learning radar](experiments/2026-12-15-learn-radar.md) restores recorded trials, review alerts and optional verification summaries. Check whether people can resume and complete the sequence during ordinary work. The observation threshold for a field intervention remains open.

[Practice discovery](experiments/2026-12-15-learn-discover.md) now compares selected task episodes with external guidance. Next, have reviewers assess proposed differences on comparable real repairs and record false positives, including apparently smooth work.

The [long-thread repair](experiments/2026-12-15-alma-pages.md) is an intentional test-first pilot with a pending follow-up. Keep it separate from ordinary fixes.

### Field trial: test first on one kind of bug

The [applicability preflight](experiments/2026-12-15-method-applicability.md) opened a manual ordinary-work baseline on 15 December 2026. One planned feature was excluded. No eligible fixes have been recorded yet. Keep the five historical cases separate and agree on a reviewer and minimum worthwhile change before any intervention.

**Development checkpoint:** [Retrospective preflight](experiments/2026-12-14-test-first.md) screened five fixes. Four were reproducible; the original edit order was unknown for all four. `loop template` and `loop score` support manual notes offline. `loop observe` screens explicit Claude Code or OMP logs and scoped Nowledge Mem exports. `--retro` and `--gap` link one test-first suggestion to later candidate requests, excluding discovery evidence. Synthetic replay is not evidence of effectiveness. Human review, prospective baseline, consent and outcome follow-up remain open. No trial is running.

**First deliverable:** a human-reviewed, sanitized field note, before automating the experiment. Use the [trial sheet](LEARNING_LOOP.md#first-field-trial). Do not collect raw sessions in this repository.

- Revisit the six-pack comparison. Group proposals by behavior, not package name. Record overlap, contrary evidence and where the local workflow already wins. Two packs citing the same task give us one local observation.
- Test one claim: for a reproducible logic bug, seeing a test fail for the intended reason before the fix may reduce rework. Exclude exploratory prototypes and cosmetic edits. Document the baseline, evaluation window and acceptable effort **before** the trial. If the skill is already installed, distinguish exposure from use.
- Ask permission to try the change in one project. At the two-week review, count eligible tasks, observed opportunities, actual use, rework and overhead. A quiet fortnight is not a success signal.

**Exit:** publish the protocol and a sanitized decision with denominators, counterexamples and limits. Keep, narrow or retire only with evidence and human review. An inconclusive run is reportable but cannot justify promotion or expansion. Check observability before collecting more data. Differential review and guided manual setup are queued alternatives, not simultaneous interventions.

## P1 — Attribute tool evidence and external suggestions to the right task ⏳ open

The [receipt review](experiments/2026-12-16-alma-receipts.md) exposes time, scope and edit conflicts for manual inspection. Check the last observed edit against the delivered tree before drawing conclusions about a completion claim. Keep attribution open where user intent is unclear.

**Depends on P0:** use the first field note to identify what existing records cannot answer. Extend `retro`, `trial` and `outcome` rather than building another memory store.

- Link source versions, local evidence and constraints, one scoped hypothesis, consent, observed tasks, cost, decisions and undo references by a stable change ID. Keep local-only evidence local. Do not infer use from installation, compliance from silence or benefit from compliance.
- Support a no-Mem path. Separately test an explicitly authorized Nowledge Mem improvement proposal and check with a verified binding, and distinguish submission from a returned evaluation. Do not bind by name alone.

**Exit:** trace one real proposal through later tasks to a human decision and an undo path. Replay overlapping sources without double counting. Test no eligible tasks, missing data, compliant-but-costly behavior and a rejected proposal. Unknown remains unknown. A synthetic pass proves plumbing only.

## P2 — Track outcomes and costs before expanding patrol ⏳ open

First compare eligible baseline and trial tasks with equal follow-up, measured rework, human corrections, overhead and unknowns. Require a reviewed outcome and a withdrawal path. Do not treat a repeat observation as a new task.

**Sequence:** reproducible reliability or privacy defects may be fixed now. Integrate observation only after P1. Do not silently turn on new remote processing.

- Diagnose scheduled Git/TLS failures against an interactive baseline; do not assume a proxy cause or relax certificate validation. Identify stale snapshots and never report failed sync as unchanged upstream.
- For unattended runs, isolate unknown projects only when exclusion is provable across sessions, graph context, derived data and outbound requests. Otherwise refuse the affected run. Preserve manual confirmation; do not authorize, consume or mark withheld work as processed. Summarize pending approvals locally.
- Prioritize active experiments and changed evidence, including smooth work. Replace default catalog rotation only after targeted observation covers active trials. Keep explicit diagnostics. Honor budgets, deduplication, quiet periods and manual invocation.

**Exit:** mixed-scope tests show zero unauthorized egress, no lost work and no false success when all inputs are withheld. Replay one smooth eligible task and one unchanged window; the latter produces no duplicate advice. Verify a scheduled run on a real host. No automatic adoption or remote write-back.

## P3 — Reconsider a practice even when upstream stands still ⏳ open

**Depends on P1.** Separate version updates from local learning. Compare the previous baseline, current upstream, local edits and actual work. Revisit an old decision only for a meaningful change in the evidence, method or environment.

**Exit:** exercise upstream-only, local-only and conflicting changes. Include a local win, a stale rule and an intentional rejection. Preserve protected sections, show why a proposal resurfaced, and verify review and rollback across configured targets. A local experiment is not an `upstream_upgrade`. Record a real upgrade separately when one occurs; do not manufacture one for a milestone.

## P4 — Share a practice with its limits ⏳ open

**Depends on a reviewed field result.** Export one consented, sanitized OKF domain slice with the method, applicability, trade-offs, provenance and a counterexample. Compare against the same skill text alone. Let a second practitioner decide what to adapt, reject or test.

**Exit:** document what changed in the recipient’s decision and what happened on a later task, or report that the extra context added nothing. Verify privacy, selective import and undo. A clean sandbox round trip is compatibility evidence, not evidence of transfer.

## Release discipline

P0 and P1 are the first slice. P2–P4 describe the order of follow-up work, not a promise that all will ship in v0.8. Ship working software and report demonstrated benefits separately. A negative result can close an investigation; it cannot become a positive product claim.

Read the [agent guardrails](../AGENTS.md) first. Select the earliest unblocked open item. Verify against sanitized real examples and regression fixtures, run `make check`, `make cross`, `./scripts/check_public_hygiene.sh` and `git diff --check`, and update both CLI references when the interface changes. Mark shipped work with its actual release version. Retired work needs a written conclusion and evidence.

## History and stop rules

- [v0.7 milestones and retired experiments](archive/ROADMAP-v0.7.md) · [v0.6](archive/ROADMAP-v0.6.md) · [v0.5](archive/ROADMAP-v0.5.md) · [Drift audit](archive/v0.5-drift-audit.md)
- Keep full-catalog rotation expansion, automatic pruning for non-use, flat global preference harvesting, a heavy desktop dashboard and scheduled rule spam frozen. Do not revive an inward-only prompt product or raw PR-to-lint generation without new evidence and explicit maintainer approval.
