# The Learning Loop

**Design proposal · December 14, 2026** — [North Star](NORTH_STAR.md) / [Delivery order](ROADMAP.md) / [Current CLI](reference.en.md#go-cli-reference)

A developer can borrow one step from a hundred-page playbook, never install the playbook, and get better results. That should count as success. Installing the entire playbook and following it perfectly while wasting an hour a week should not.

The field trial below has not started. Use the [methodology observation engine](METHODOLOGY_OBSERVATION.md) for a source-bound rule, an Alma task replay and a separately reviewed outcome comparison. The existing `loop template` and `loop score` remain available for test-first field notes.

The offline preflight also reads explicitly scoped Claude Code and OMP logs or Nowledge Mem exports. `--retro` and `--gap` keep discovery examples separate from later requests. Report generation does not establish trial consent. Flat messages alone cannot establish execution order. A reviewer assigns eligibility, phase and follow-up maturity. See the [retrospective preflight](experiments/2026-12-14-test-first.md).

With `loop observe --episodes`, request boundaries and paired tools provide review leads, not automatic enrollment. An unrequested reproduction is separate from a user request. When the original time or scope is missing, preserve the uncertainty. [Try the offline preview](reference.en.md#go-cli-reference).

### When the records disagree

Use `loop observe --episodes --mem-context` for a native record and its own scoped Mem export. A passing test and a subsequent objection are compatible: the test can pass without covering the reported problem. Compare the two positions in private, verify the task boundary and confirm whether the objection concerns the same defect. Never import an objection into another episode. A failed match leaves the effect unknown. See the [paired example](reference.en.md#go-cli-reference).

### A second practice: verification before completion

For an authorized Alma page, ask whether the first explicit completion claim followed a successful check after the most recent change. Unlike test-first this needs neither a bug request nor a failing test. Report tasks with no recognized claim separately from claims with insufficient evidence. Compare `verified` to `claims` only when claims exist. This is an offline observation, not evidence that a suggestion caused a change. [Example](examples/loop-alma.json) · [Input contract](reference.en.md#go-cli-reference).

## Where the current evidence stops

[Local context transfer](experiments/2026-12-16-transfer.md) compares two sets of synthetic next decisions. Keep recognition, performed actions and later field outcomes separate. The fresh-context control establishes a repeatability check only.

[Local execution study](experiments/2026-12-16-execution.md) tests the same local 7B model across eight isolated Go bug-fixing sandboxes under five conditions (`40` multi-turn episodes). Adding a deterministic pre-edit/pre-finish gate to short rules raised valid pre-edit test failure from `3/8` to `7/8` at `+3.1%` input tokens (`-74.8%` vs full guides) and exposed a concrete `no-edit` completion loophole, while self-initiated on-demand clause expansion triggered `0` times and defect fix counts remained bounded by 7B coding ability (`3/8`–`4/8`).

[A skill replay](experiments/2026-12-16-skill-evidence.md) can identify the same action sequence with an explicit call, a read or no visible signal. Establish a comparable task and an independent outcome before drawing conclusions about a skill.

The [independent practice check](experiments/2026-12-16-independent-practice.md) preserves uncertainty about reminders, carryover and automatic injection. Count separate targets and dates of actual reruns. A repeated observation alone does not settle whether to keep or change a skill.

The [first review](experiments/2026-12-16-first-review.md) shows scoped work, check outcomes and comparable repairs separately. A selected guide and a log can be reused during the same session. A reviewer still decides which cases belong in a baseline.

A [personal review](experiments/2026-12-16-personal-review.md) can recommend keeping an observed order in a small sample. That label is advisory. It does not register `keep`, alter the baseline or establish that the practice saved time.

A [return review](experiments/2026-12-16-return-review.md) measures change against the last explicitly saved view. An unchanged view alone says nothing about adoption or benefit. Do not compare counts across different compacted prefixes.

The [Alpha field notes](experiments/2026-12-16-alpha-fieldwork.md) preserve the original baseline, add a separate screened snapshot and distinguish direct skill invocation from changed behavior.

| v0.7 capability | What it can tell us | What it cannot establish |
|---|---|---|
| `retro --upstream` | A practice might fit. A structural gap needs a specific contrast, at least two distinct grounded local evidence keys and an external anchor. | A triage entry alone need not pass that stronger evidence threshold. Neither classification proves benefit. |
| `adopt`, `apply`, `history` | A reviewed skill or patch reached configured files. | An agent read it, used it or improved the result. |
| `trial` and audit verdicts | A rule was observed being followed or violated. | Following it was worth the time. An installed skill is not automatically a measured trial. |
| `outcome` | A verified collision of the same skill/type recurred in later work. | How many comparable opportunities occurred, or what would have happened without the change. |
| `retro --emit-report` | An upstream delta may be relevant after comparison with local rules and practice. | A change in local behavior when the upstream text did not change. |
| OKF export and peer diff | A selected slice can be transferred and compared in a sandbox. | Another person made a better decision because of it. |

See [evidence checks](../internal/retro/gate.go), [upstream comparison](../internal/retro/evolve.go), [trial decisions](../internal/trial/decide.go) and [outcome records](../internal/cli/outcome.go). We will keep these engineering signals separate from claims about real work.

## Six steps, one decision

1. **Find a reference.** Start with a scanned, pinned pack or an approved peer slice. Record source, revision, exact passage and prerequisites. In future, a technical article, official guide or public project could contribute a method with the same provenance. No new crawler is required for the first trial.
2. **Reconstruct the local method.** Look at successful work as well as errors. What was done, in which order, with how much repetition or human intervention? Distinguish a preference from a hard constraint, a habit from a capability gap. Ask when ambiguous.
3. **Compare actions, not filenames.** Cluster equivalent recommendations across packs. Deduplicate the underlying tasks, including summaries derived from the same session. Look for counterexamples. A popular rule is a hypothesis, not authority.
4. **Offer the smallest reversible change.** Show why now, the local evidence, the source, a one-step change, exclusions, effort limit, review date and undo plan. Ask the user to try it once, scope it to a project, decline or correct the premise. Silence is not consent.
5. **Observe later opportunities.** Separate eligibility, whether the suggestion was shown, whether the behavior occurred and what followed. Distinguish observed non-use from missing data. Never use the discovery example as a later success.
6. **Decide with the user.** Compare outcomes and overhead against the agreed baseline. Keep, narrow, revise, retire or continue observing. Preserve the reason for rejection and what would justify reconsideration. A revised intervention starts a new version, not a rewritten history.

### The local method can win

| Finding | Example | Decision |
|---|---|---|
| Outside practice fills a gap | Test coverage exists, but there is no failing reproduction before some fixes. | Try one new step. |
| Local method is better for the task | A project already has a verified release checklist; an extra ledger duplicates it. | Keep the local method and record why. |
| Each side contributes something | A React playbook has a useful artifact check for a Vue project. | Borrow the check, not the stack. |
| Context determines the answer | A reproducible bug and a throwaway prototype need different feedback cycles. | Split by task type. |
| Evidence is incomplete | Only the final commit is visible. | Do not infer edit order. Ask or wait. |
| The original constraint disappeared | A newer tool now enforces a check. | Propose retiring the duplicate after verification. |

These are decision examples, not six new CLI categories. Four-way pack triage remains a discovery aid.

## First field trial

Start with [the offline learning report](experiments/2026-12-15-learn.md). It distinguishes external leads from an assessment of one local practice and never starts an intervention.

[Ordinary-work baseline](experiments/2026-12-15-ordinary-baseline.json) opened on 15 December 2026 with one excluded feature. The [decision record](experiments/2026-12-15-method-applicability.md) separates baseline observation from a future trial. No intervention has begun.

**Question:** Does proving a reproducible bug before editing the implementation reduce corrective work enough to justify the extra effort?

The [example report](examples/sample-outputs.md) suggests a sequencing gap. A stale UI assertion after a deliberate rename is **not** itself an eligible logic bug. The Go testing and two test-first recommendations point to a useful distinction; none of them establishes causality.

### Copy this trial sheet into a private project note

| Decide before starting | Fill in locally |
|---|---|
| Scope and owner | One consenting project and one reviewer. Identify the relevant existing rule, pack revisions and any previous exposure to TDD. |
| Eligibility | All consecutive, independently reproducible logic bugs with a test harness. Exclude planned behavior changes, purely visual edits, exploratory work and unrelated flaky failures. Log exclusions with reasons before seeing outcomes. |
| Baseline | Fix a preceding comparison window, project, task class and review process. Match complexity where possible. If historical order or cost is unavailable, observe normal practice prospectively first. Do not disable existing protections for a control group. |
| Intervention | Write one regression test. Observe failure for the intended reason on the unfixed implementation. Make the fix and rerun the same test. No unrelated new rules. |
| Time boundary | Record start and end dates. Review after 14 days. Allow the same follow-up period for every fix, for example seven days after first submission. Mark immature cases pending. |
| Primary outcome | A fix sent back or reopened for the same defect within that period. Count a task once, even if it needed multiple corrections. Exclude scope changes. |
| Cost and stopping rule | Agree on a minimum number of comparable observed tasks per period, tolerable extra minutes per task, and a minimum worthwhile improvement **before** starting. Stop immediately on privacy, safety or user objection. |
| Evidence and undo | Keep local pointers to the failing and passing runs, edit order, later review and time spent. Agree how to remove a trial instruction; record a rollback stamp if a managed write occurs. |

If any entry is unresolved, the trial is **not ready**. A task can be eligible even when its trace is incomplete. Record the missing observation rather than removing the task from the population.

### Scorecard — leave blank until observed

| Measure | Baseline | Trial |
|---|---:|---:|
| Eligible tasks / all tasks screened | — | — |
| Tasks with observable order / eligible | — | — |
| Correct pre-fix failure / tasks with observable order | — | — |
| Same-defect rework / eligible tasks with known, mature outcomes | — | — |
| Pending or missing outcomes / eligible | — | — |
| Human corrections / observed tasks | — | — |
| Median preparation time and number timed | — | — |

Use the whole eligible cohort for outcome follow-up, not just the tasks where the agent complied. Show raw counts and exceptions alongside rates. A zero denominator means **unknown**, never 0%. If follow-up is incomplete, show how the result would change if every missing outcome involved rework. Compare like with like; changes in model, tools, reviewer or task difficulty can explain a difference. A before/after observation supports a local decision, not a general causal claim.

**Review prompt:** What changed in the work? What did it cost? Which case contradicted the advice? Would you choose it again? Keep only if the agreed benefit and cost criteria hold and the user confirms. Narrow if the benefit depends on context. Retire if costly or harmful. With sparse, conflicting or incomparable evidence, record uncertainty and set a review condition instead of auto-promoting.

Next candidates, one at a time: **differential review** (missed downstream effects and review time) and **guided setup** (repeated human explanations and completion errors). Do not start all three together.

## What needs to persist

The [learning radar](experiments/2026-12-15-learn-radar.md) replays validated journals on request. Keep acknowledgement separate from withdrawal. Count each reported case once per track and keep verified task counts separate from feedback. Saving a bookmark or a summary requires its own confirmation.

The [guided review](experiments/2026-12-15-learn-guide.md) keeps selected filenames and later task rows in memory during the session. Reviewers may save a baseline and criteria separately from the journal. Confirming a decision binds the reviewed version. Feedback uses the selected trial snapshot. A local model can prioritize verified review questions without changing an assessment.

The [read-only follow-up](experiments/2026-12-15-learn-verify.md) compares a pinned baseline with later tasks. A trial stops at the first subsequent decision or the deadline, whichever comes first. Time to outcome starts with the first submission. Preserve unknowns and include all eligible tasks in the worst-case rework bound. A local lookup before a question is assessed separately from asking before implementation.

A [practice timeline](experiments/2026-12-15-learn-timeline.md) groups feedback by trial and compares consecutive reviews. Preserve the exact event cited by the reviewer. When no event was cited, leave the reason code alone. A requested local change and a later source revision remain separate facts until implementation can be verified.

The [local review journal](experiments/2026-12-15-learn-decisions.md) covers decisions, bounded trial intent, reported costs, counterexamples and withdrawal. Formal field consent, measured exposure and independent outcome review remain separate.

A small, local **history of decisions**, not a second transcript database. Reuse existing records and link them with a stable change ID. The following is a proposed contract, not the current file format.

| Record | Minimum information |
|---|---|
| Hypothesis | Change ID and revision, parent decision, task scope, local constraint, evidence references, source revision and method fragment. |
| Consent | Approved change, project, duration, cost limit, comparison plan, reviewer, prior exposure and withdrawal state. |
| Opportunity | Deduplicated task ID, eligibility reason, observability, exposure, action, outcome, time, follow-up maturity and confounders. |
| Decision | Counts, limits, contrary examples, user choice and rationale, revisit condition, local transaction reference and any separately approved external action. |

Keep raw evidence behind the original access boundary. Store only necessary references, support withdrawal and deletion, and make missing sources explicit. Replaying the same window must not create another observation. A new version must not silently inherit the old version’s results.

## When to reconsider

[Read-only practice discovery](experiments/2026-12-15-learn-discover.md) screens repeated order differences in selected work, including tasks without a recorded correction. It preserves matching cases and unknown orders. Its two-task threshold is a review heuristic. Eligibility, independence, costs and outcomes require separate checks before a trial.

| Trigger | Question | Expected behavior |
|---|---|---|
| Upstream changed | What changed since the pinned base? | Compare the delta against local edits, protected sections and real work. |
| A friction pattern recurs | Did the practice fail, or was it never invoked? | Check exposure and exceptions before proposing more prose. |
| Smooth work repeats | Is there a costly step we keep taking for granted? | Sample relevant external alternatives, not the full catalog. |
| Trial evidence matures | Is the result worth its cost? | Present a decision, including evidence against keeping it. |
| The environment changes | Did a model, tool or project change invalidate a former constraint? | Reassess necessity even without an upstream update. |

A scheduler should check for changed evidence first. If nothing material changed, stay quiet. Unknown scopes stay private; a failure to isolate them blocks the affected run. A stale snapshot is not proof that upstream stood still. Never use the learning loop to silently install a skill, loosen permissions or transmit a report.

## What can travel

Nowledge Mem can enrich a comparison with communities, crystals and relationships. With an explicitly verified binding and approval, a proposal and a suggested check can also go back for evaluation. Sending a proposal is not a returned evaluation. Local-only users should be able to make the same decision without that integration.

A peer should eventually receive a **method with its boundaries**: the task, what changed, when it helped, where it failed, the costs, the version and how to undo it. Compare that sanitized slice with the bare skill text. If it changes no decision for a second practitioner, say so. A successful export alone is not evidence of learning.
