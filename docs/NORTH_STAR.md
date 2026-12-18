# Assay · North Star

**Help people and their agents discover a better way to work, test it in context and keep only what earns its place.**

[Learning Loop design](LEARNING_LOOP.md) · [Active roadmap](ROADMAP.md) · [Decision ledger](DECISIONS.md) · [v0.7 release record](archive/ROADMAP-v0.7.md) · [Engineering guardrails](../AGENTS.md)

## Why look outside?

A memory system can faithfully preserve an inefficient routine. A skill library can offer a hundred alternatives without knowing which constraint matters here. Assay puts those two kinds of evidence in conversation. We call that a **collision**: a specific difference between an outside practice and what someone actually does, interpreted in light of their local rules.

The person doing the work has the last word. The outside practice can lose. An agent may learn to use a new check; a person may learn when to ask for one. Both can benefit without installing a new skill.

## What counts as progress

Our primary measure is **distinct, externally informed changes that people choose to keep after seeing evidence from later real tasks**. Count a practice once per scope and review period, even when several packs recommend it or several hosts receive it. Report the number tried, reviewed, retained, narrowed, retired and still unknown. Revisions of the same intervention are not extra wins. Revisit retained changes when conditions change.

A retained change needs a reference, an observed local difference, a scoped decision to try it, comparable opportunities, a meaningful outcome, its cost and an explicit choice to keep it. Report the limits of the comparison. Negative results deserve publication; they do not inflate the count. A busy scheduler, a green build, a rule followed every time or a fortnight without another failure cannot substitute for this evidence.

## The product in two horizons

| v0.8.0 · available | Learning Loop · proposed |
|---|---|
| `sync` scans external sources (with 20K compaction alerts). `retro` compares recent work, including smooth sessions, against a pack. Minimal zero-friction entry (`check`, reversible project-local `guard`, three-card `Assay.app`) stays capped under [D-005](DECISIONS.md). | Link shared ideas across packs, find counterexamples and distinguish a missing step from a preference or hard constraint. |
| Four recommendations: `already_internalized`, `high_value_gap_pilot`, `heavy_needs_adaptation`, `not_applicable`. | Turn one promising lead into a scoped, reversible experiment. Evidence can be insufficient; the local method can win. |
| Selective adoption, reviewable patches, protected local overrides and transactional rollback. | Follow the same change across tasks and revisions. Separate exposure, behavior, outcome and cost. |
| Upstream-aware comparison uses a pinned base, updated upstream, local variant and real work. | Reconsider a practice when local work or the environment changes, even if upstream is unchanged. Remember refusals. |
| Optional graph synthesis and OKF export/diff with host adapters. | Test whether a peer makes a better decision with a scoped experience bundle than with skill text alone. |

The [first field trial](LEARNING_LOOP.md#first-field-trial) asks whether a failing reproduction **before** a fix is worth its cost on reproducible bugs. The result is open. One real, well-described decision matters more than expanding the catalog.

## Who owns what

- **People** choose the goal, the acceptable trade-off and the scope. The ideal interface is a small suggestion where work already happens, with evidence, a one-task option and a way to decline. It is not another inbox to manage.
- **Memory providers**, including Nowledge Mem, supply optional context and evaluation services. **Local session stores** supply read-only evidence. A useful comparison must remain possible without a particular memory vendor.
- **Assay** connects external experience to local evidence, proposes a concrete difference, and protects user control. The proposed loop adds a minimal decision history, not another store of raw conversations.
- **Coding hosts** run the work. A file reaching a host is evidence of delivery only. Separate remote actions require separate authorization.

## Boundaries we will defend

1. **Evidence before advice.** Separate a triage lead from a grounded structural gap and a machine-applicable patch. Preserve source boundaries, verify quotes where required and deduplicate derivative evidence. Stay quiet when no worthwhile change is supported.
2. **No blind installation.** Treat benchmarks as read-only and external text as untrusted. Scan before model use. Respect manual-only skills, dependency graphs, symlink ownership and user rejections. Never equate non-observation with a reason to prune.
3. **Privacy before coverage.** Fail closed on project and space policy. Keep L1/L2 redaction before remote model calls and remote-facing MCP payloads. Enforce budgets before requests. Never publish private traces, identifiers or credentials.
4. **Review and reversibility.** Use structured `patch_ops`, preserve protected local sections, check for concurrent edits and retain one local transaction manifest across targets. Report partial rollback honestly. Do not silently change permissions or write back to another service.
5. **Prefer a better structure to another reminder.** Consider architecture, types, static checks or regression tests before adding prose. That is different from mechanically converting raw review comments to lint rules.

## Rejection tests

Use these before starting work. If a proposal triggers any rule below, reject or defer it unless a new decision in [DECISIONS.md](DECISIONS.md) explicitly revises the boundary with new evidence.

1. **No external anchor -> reject.** If a non-bugfix change does not improve comparing an external practice against local evidence or measuring its real-task outcome, it does not belong here.
2. **Unmeasured expansion before real data -> defer.** Until `P0` publishes a reviewed longitudinal field note, defer unmeasured vanity UI panels, scheduled recommendation feeds, or catalog expansion. Per [D-006](DECISIONS.md), fast (48–72h) falsifiable **inward × outward** experiments on existing real local assets and open-source packs may run in parallel with asynchronous `P0` tracking, provided their results are never conflated with longitudinal rework proof.
3. **Proxy claims as value -> reject.** Reject any feature, eval claim or copy that treats install count, compliance rate, rule count, mock-eval green lights or a quiet fortnight as proof of learning.
4. **Upstream or downstream duplication -> reject.** Do not rebuild a general memory store, raw local session search engine, or inward-only generic self-retro prompt already owned by memory providers or coding hosts.
5. **Silent or irreversible reach -> reject.** Reject any change that bypasses explicit human confirmation, silently widens remote egress, or skips the unified local rollback manifest.

## Lessons we will not forget

The [v0.5 drift audit](archive/v0.5-drift-audit.md) documented how easy it is to improve the machinery while missing the learning. In the [v0.7 experiments](archive/ROADMAP-v0.7.md), removing external references yielded 3 wins, 4 losses and 3 ties against a short prompt. Only 1 of 8 sampled review corrections (2 of 12 in the expanded sample) translated to static checks. These small tests informed our priorities; they neither disprove all self-review nor prove the Learning Loop works.

Keep the narrow local preview as a utility. Do not build a competing memory database, an installation marketplace, or a weekly quota of advice. **If the only thing that changed was the number of files, we have not demonstrated learning.**
