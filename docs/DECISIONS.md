# Decision Ledger

Append-only record of directional boundaries, sequencing calls and rejected attractive alternatives for Assay. Keep routine implementation details out of this file; record decisions that future humans or coding agents would otherwise quietly re-litigate.

Never overwrite an older entry when a decision changes. Append a new `D-NNN` entry referencing the prior ID and explain what new evidence met its revisit trigger.

## Fresh-context drift check

Run a short read-only audit in a **fresh session** (never reuse the implementation thread) before cutting a release tag, after 5 merged PRs, before opening the next `P<n>` block, or when `Plumbing streak` in [ROADMAP.md](ROADMAP.md) reaches `3 / 3`.

**Isolated inputs (do not feed implementation chat logs):**
1. [NORTH_STAR.md](NORTH_STAR.md) (including Rejection tests)
2. [ROADMAP.md](ROADMAP.md) (including North Star pulse)
3. The latest 5 entries in this file
4. `git log --oneline --stat <last_audit>..HEAD`

**Copy-paste prompt for a fresh read-only session:**
```text
Read ONLY docs/NORTH_STAR.md, docs/ROADMAP.md, the latest 5 entries in docs/DECISIONS.md, and `git log --oneline --stat <last_audit>..HEAD`. Do NOT use prior implementation chat context. Answer the 5 Fresh-context drift check questions in docs/DECISIONS.md bluntly, name any commit brushing a Rejection test or frozen boundary, and end with a verdict: On Track, Yellow: Plumbing Drift, or Red: Mission Drift.
```

**Five audit questions:**
1. What fraction of commits directly advance the active `P<n>` exit criteria vs. plumbing or polish?
2. Did any commit brush against a Rejection test or frozen boundary? Name the commit.
3. If this batch were reverted, what would the real-task Learning Loop actually lose?
4. Did real-task evidence or the North Star pulse move forward since the last audit?
5. Verdict: `On Track`, `Yellow: Plumbing Drift` (pause plumbing and gather real observation), or `Red: Mission Drift` (revert or formally revisit direction).

---

## Decisions

### D-001 · 2026-12-09 · Reset from skill lifecycle control plane back to external methodology collision

- **Decision:** Stop expanding peripheral CLI control-plane plumbing and re-center the product on colliding scanned external methodology packs against local rules, real traces (including smooth sessions) and optional graph context.
- **Rejected alternatives:** Continuing incremental control-plane hardening (`v0.5.21–v0.5.52` cadence), expanding full-catalog `audit` rotation, and auto-pruning `unobserved` skills.
- **Evidence:** [v0.5 drift audit](archive/v0.5-drift-audit.md) found 32 consecutive micro-releases with zero cognitive-lift gains, 100% (8/8) applied patches were single-project defensive appends, and 94.5% (1,309/1,385) of `audit_verdicts` were `unobserved`.
- **North Star link:** [NORTH_STAR.md](NORTH_STAR.md) (`Why look outside?`, `Rejection tests` #1 and #3).
- **Expected movement:** Unblocks measurable outward-vs-inward collision instead of file-count churn (`plumbing-reset`; real-task count moves once P0 fieldwork concludes).
- **Revisit trigger:** Revisit only if real-task evidence shows catalog-wide rotation or automatic non-use pruning improves retained outcomes without false-pruning manual-only skills.

### D-002 · 2026-12-11 · Retire inward-only prose retro and raw PR-to-lint generation

- **Decision:** Permanently retire inward-only single-step prose retro (without external benchmark packs) and automated static-lint generation from raw PR review comments.
- **Rejected alternatives:** Tuning inward-only self-retro prompts further; expanding heuristic PR-comment-to-lint converters as a headline capability.
- **Evidence:** [v0.7 release record](archive/ROADMAP-v0.7.md) blind comparisons scored 3 wins, 4 losses and 3 ties against a 15-line plain prompt; static-lint convertibility measured only 1/8 (12.5%) in the initial sample and 2/12 (16.7%) in the expanded sample.
- **North Star link:** [NORTH_STAR.md](NORTH_STAR.md) (`Lessons we will not forget`, `Rejection tests` #1 and #4).
- **Expected movement:** Prevents effort drain into non-differentiated inward retro and focuses capacity on externally anchored collisions.
- **Revisit trigger:** Revisit only with a blinded, real-task experiment showing statistically meaningful rework reduction over a plain baseline prompt, or >50% verified static-check convertibility on an uncurated PR sample, plus explicit maintainer approval.

### D-003 · 2026-12-14 · Require human-reviewed P0 field evidence before promoting Learning Loop automation

- **Decision:** Keep `P0` open until one human-reviewed, pre-registered field trial on reproducible logic bugs publishes a sanitized decision with real denominators, counterexamples and overhead, rather than treating sandbox passes or compliance rates as proof of learning.
- **Rejected alternatives:** Promoting automatic patrol recommendations or claiming Learning Loop effectiveness based on offline benchmarks and delivery counts alone.
- **Evidence:** [LEARNING_LOOP.md](LEARNING_LOOP.md) documents that delivery, installation and compliance signals do not establish causal benefit or acceptable overhead on ordinary work.
- **North Star link:** [NORTH_STAR.md](NORTH_STAR.md) (`What counts as progress`, `Rejection tests` #2 and #3).
- **Expected movement:** Moves `tried` and `reviewed` from `0` to `1` on ordinary fieldwork with honest denominators, whether the outcome is `retained`, `narrowed`, `retired` or `inconclusive`.
- **Revisit trigger:** Revisit only after `P0` exits with a reviewed field note, or if a reproducible crash/privacy defect blocks collecting the field evidence.

### D-004 · 2026-12-17 · Keep `--trace-audit` opt-in in `assay loop observe` rather than an automatic gate in `assay learn`

- **Decision:** Keep deterministic `--trace-audit` as an explicit opt-in diagnostic in `assay loop observe`, preserving Alpha 3 defaults and emitting explicit `unknown` across compaction boundaries or truncated outputs instead of gating interactive `assay learn` automatically.
- **Rejected alternatives:** Turning `--trace-audit` on by default inside interactive `assay learn` or treating greenfield scaffolds and pre-existing test failures as automatic violations.
- **Evidence:** [Round 43 multi-language real-session fieldwork](experiments/2026-12-17-trace-audit-multilang.md) surfaced real greenfield-scaffold, pre-existing-failure and bash-heredoc edge boundaries across 8 multi-language local sessions where automatic gating would create false friction.
- **North Star link:** [NORTH_STAR.md](NORTH_STAR.md) (`Boundaries we will defend` #1 and #4, `Rejection tests` #5).
- **Expected movement:** Preserves trustworthy diagnostic precision (`0/36` benchmark false positives) without imposing unreviewed friction during P0 fieldwork.
- **Revisit trigger:** Revisit only after real-task multi-language fieldwork shows negligible false-positive friction on greenfield scaffolds and pre-existing failures under explicit opt-in use.

### D-005 · 2026-12-18 · Cap `v0.8.0` zero-friction entry surfaces and freeze surface expansion until `P0` closes

- **Decision:** Keep the `v0.8.0` entry surfaces (`assay check`, reversible project-local `assay guard`, read-only `assay trigger`, and the minimal three-card `Assay.app`) strictly as a one-time first-run wrapper, and freeze further UI panels, desktop-app expansion, or net-new commands until `P0` publishes a human-reviewed field note.
- **Rejected alternatives:** Continuing to expand `Assay.app` into a full management dashboard, adding background guardrail patrols, or treating CLI/UI adoption polish as a substitute for `P0` real-task outcome evidence.
- **Evidence:** [Rounds 46–48](experiments/2026-12-17-ux-zero-friction.md) and the `v0.8.0` release completed the zero-friction onboarding shell while `North Star pulse` in [ROADMAP.md](ROADMAP.md) remains at `tried: 0 · reviewed: 0 · retained: 0` for `P0` ordinary fieldwork.
- **North Star link:** [NORTH_STAR.md](NORTH_STAR.md) (`What counts as progress`, `Rejection tests` #2 and #3).
- **Expected movement:** Closes the broken-window loophole after `v0.8.0` so post-release effort stays focused on moving `P0` from `0` to reviewed real-task evidence rather than surface polish.
- **Revisit trigger:** Revisit only after `P0` exits with a human-reviewed field note, or if a reproducible crash, privacy defect, or verified onboarding blocker prevents collecting `P0` field evidence.

### D-006 · 2026-12-18 · Run dual-speed (Inward × Outward) real-data verification in parallel with asynchronous `P0` fieldwork

- **Decision:** Amend the blocking cadence of `D-003` and `D-005` without weakening their honesty gates: keep `P0`'s 7-day bug-rework observation running **asynchronously** (using event-driven checkpoints such as `72h` or `N=3` eligible bugs rather than freezing the entire repository for 14–21 calendar days), while unblocking **Fast-Track Inward × Outward experiments** (48–72h falsifiable cycles) that mine existing local assets (sessions, rules, skills, crystals) and collide them against fast-evolving open-source methods and data. Queue **Auto-Generated Artifact Hygiene & Scope-Leak Triage** (positioning Assay as the Verifier & Scope Refiner over auto-generating tools) as the primary Fast-Track / `v0.9` research line.
- **Rejected alternatives:** (1) Keeping a hard 14+7 day repository-wide freeze while AI tooling and auto-memory ecosystems evolve daily; (2) dropping `P0` discipline altogether and returning to unmeasured feature/UI expansion or conflating context-hygiene wins with longitudinal rework proof.
- **Evidence:** [2026-12-18 real-machine auto-artifact hygiene fieldwork](experiments/2026-12-18-auto-artifact-hygiene.md) demonstrated that mining existing local assets yields immediate, falsifiable real-world evidence within hours (`45/49` context rules were single-project/stale leaks; reversible governance cut startup `Context Bundle` `rule_stack` from `31,600 B` to `4,458 B`, `-85.9%`, and flagged `12/26` bloated/stale/duplicate personal skills including `2` over the `20K` cliff), whereas longitudinal 7-day rework maturity is inherently calendar-bound and should run passively rather than acting as a global mutex.
- **North Star link:** [NORTH_STAR.md](NORTH_STAR.md) (`Why look outside?`, `What counts as progress`, `Rejection tests` #1, #2, and #3).
- **Expected movement:** Keeps `P0` longitudinal rework counters strictly honest while enabling rapid, real-data inward×outward progress every 48–72h under explicit claim separation and `Plumbing streak` (`3 / 3`) discipline.
- **Revisit trigger:** Revisit if two consecutive Fast-Track cycles fail to produce falsifiable real-data deltas (or slip into unmeasured UI/command churn), or once `P0` publishes its first reviewed longitudinal field note.
