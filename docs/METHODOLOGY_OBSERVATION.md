# Methodology observation engine

Development preview for v0.8 · [Roadmap](ROADMAP.md) · [Field protocol](LEARNING_LOOP.md) · [中文命令参考](reference.zh.md#go-cli-详细参考)

A team can follow advice precisely and still lose time or reopen more bugs. We therefore ask three separate questions. What does the author recommend? What can a task record actually show? Would a person keep the practice after comparing outcomes and cost?

## Who decides what

| Stage | Input | Output | Boundary |
|---|---|---|---|
| Interpret | One explicit, scanned external document | A quoted passage, rationale, applicability and event pair | A model or person can propose an interpretation. Neither gets a session log from this step. |
| Review | Source and proposed rule | A reviewed rule tied to the source bytes and interpretation | A human checks whether the quote supports the scope, event choice and direction. A digest detects changes. It cannot prove who reviewed them. |
| Observe | Reviewed rule, unchanged source and an authorized task trace | Per-task order and evidence locations | Deterministic code validates the input and checks receipts. It never runs commands found in a trace or rule. |
| Compare | Human-labeled baseline and trial outcomes for the same rule | Counts, missing outcomes, rework and effort | Exposure, eligibility, adoption and same-defect rework require independent evidence. |
| Decide | Local comparison, counterexamples and constraints | A human choice to keep, adapt, retire or defer | No rule installation, automatic enrollment, promotion or background write. |

## Challenge a proposal before review

Use the [applicability review](experiments/2026-12-15-method-applicability.md) to compare one observation plan with declared local constraints, costs and a falsifiable threshold. Inspect incomplete tasks before suggesting a change. A clarification action is scoped to the current question.

Compare [related practices across sources](experiments/2026-12-15-method-convergence.md) before combining recommendations. Read the heading and any alternative-list marker. Review condition differences and shared origins separately, including useful leads from a single document.

Start with [practice observability](experiments/2026-12-15-method-observability.md) to decide what evidence would be meaningful. Two existing event pairs have trace adapters. Three other orders accept manual receipt indexes. Two artifact pairs require review, repeat rework requires follow-up and abstract ability has no reliable proxy here. An unrecognized line carries no conclusion about the person. Try the [example guide](examples/observability-guide.md).

Use [numbered action spans](experiments/2026-12-15-method-grounding.md) to inspect two proposed events on their original line. Verify the actor and actual result, then read the full context. Trigger wording, a queued build and a completion report are different evidence. The optional local reader cannot lift a context hold.

Inspect the [document roles](experiments/2026-12-15-method-roles.md) before using a candidate. Distinguish guidance about when to load a skill from a condition on an action. Inspect the proposed event pair on the original line, then verify both receipts in the same task. An anonymous example or a completion claim alone cannot prove what ran.

Use [single-rule ablations](experiments/2026-12-15-method-ablation.md) to see what changes when a routing rule is removed. Measure the marked link separately from the downstream citation. `scope_graph.omitted_cues` lists line numbers for review without making excluded examples eligible as instructions.

Use the [scope graph](experiments/2026-12-14-method-scope.md) to check which section a proposed restriction might govern. A proposal can point to a clause in another section by name. A duplicate heading or ambiguous reference needs review. The graph does not resolve disagreements between separate source documents. The [external comparison](experiments/2026-12-14-method-neighbors.md) traces which ideas shaped the experiment and which are still proposals.

The [numbered-passage experiment](experiments/2026-12-14-method-passages.md) keeps up to three candidate orders from one document. Try the [fictional handbook](examples/passage-practices.md) with the [offline proposal](examples/passage-orders.json). The source digest, unit IDs and physical line ranges allow local review without copying a long quote. Opposing candidates link to one another. The preview cannot be used as a reviewed rule.

An optional [second reading](experiments/2026-12-14-method-critic.md) asks a separate local invocation to find negation, reversed order, missing conditions and role mismatches. Compare the cited line with its surroundings. A quote verifies provenance. It cannot certify the interpretation. Two roles can share weights and errors. The experiment keeps disagreements, unknowns and technical failures visible. Only a person can approve the interpretation.

## Inspect a reading dimension by dimension

The [targeted review](experiments/2026-12-14-method-adaptive.md) spends at most one extra request on a suspected discrepancy. `critic` preserves the initial opinion. Compare `adaptive.trigger`, `adaptive.focus_id`, `adaptive.evidence_id` and `adaptive.unresolved`. Only the model citation is scored against the independently marked line. A context gap is a program finding, not a model correction.

Use the [six-question experiment](experiments/2026-12-14-method-facts.md) to inspect why a proposal was held for review. The [repair example](examples/facts-practice.md) links two adjacent orders through a failed check and lists a separate completion check. Even two matching orders cannot establish that the same failing test was rerun. A rule's meaning and the action actually taken need separate evidence. [Try the example](reference.en.md#experimental-fact-review).

## The smallest useful rule

The [semantic evaluation](experiments/2026-12-14-method-semantics.md) separates quote integrity from support for a proposed rule. `loop method check` describes both. `loop method compare` only pairs supported candidates across self-declared communities. Reviewed status and the authority to change a project stay separate.

Version `v1` expresses a pair of events within one task. `scope` selects `fix_request` or `any_task`. `before` and `after` must differ. At least one side must be a tool event. A rule contains no code, shell strings to execute, callbacks, regular expressions or dynamic imports.

| Event | Evidence | What is still unknown |
|---|---|---|
| `change` | A matching, in-project edit or write receipt, including tests | Whether the implementation solved the problem |
| `go_test_edit` | The same receipt for a file ending in `_test.go` | Whether the new test covers the defect |
| `go_non_test_edit` | The same receipt for another `.go` file | Whether this is a production change or a helper |
| `check_failed` | A recognized in-project check with a failure result | Whether the failure reproduces the intended defect |
| `check_passed` | A recognized in-project check with a successful result | Whether it covered the defect or represents the same test as an earlier failure |
| `completion` | A recognized standalone completion claim | Whether the work is correct |
| `correction` | A recognized user correction within a task | Whether the change caused rework |

The first adapter consumes complete Alma active-path pages. It validates thread identity and message ancestry, limits project attribution to tool events and uses positions in the source rather than a truncated report. A different method using existing events needs only a new rule. A new kind of evidence still needs a tested adapter. The dedicated Go test-first observer retains its stricter named-test checks.

Each edit occupies one position. A rule can compare the two Go subtypes but cannot pair `change` with either subtype because those sets overlap. All edit types invalidate an earlier passing check. The [six-pack experiment](experiments/2026-12-14-method-corpus.md) explains how a genuine test-first workflow can look reversed when all edits are treated alike.

## Run a fictional review

Use the development checkout on a Unix-like system. The [expert note](examples/method-notes.md), [proposal](examples/method-recovery.proposal.json) and [task page](examples/method-tasks.json) are synthetic. They exercise code paths without starting an experiment.

```bash
e=docs/examples
go run ./cmd/assay loop method draft "$e/method-notes.md" --revision demo-1 --proposal "$e/method-recovery.proposal.json"
```

Read the quoted passage in context. The third proposal asks only whether a failed check appeared before the first passing check on a bug-fix request. A healthy preflight followed by an unrelated failure can reverse that sequence. An expert may reasonably prefer the preflight. Review any contrary example before changing local practice.

`draft` accepts a five-field proposal or an explicitly named `--local-model` gateway. It screens the source before model extraction. Only use a trusted local service that does not forward requests. The command writes JSON to stdout. Keep drafts local because they contain quotations. After checking the scope, quote, reasoning and event direction, a reviewer can change just the `review` field from `draft` to `reviewed`. Re-run `check` against the complete original document. Its SHA-256 covers every byte, including the final newline. The review digest also binds the revision and interpretation.

The following files simulate that review for **fictional notes only**. They do not grant approval for any installed skill, project or intervention.

```bash
e=docs/examples
for name in reproduce verify recovery; do
  rule="$e/method-$name.rule.json"
  go run ./cmd/assay loop method check "$rule" --method-source "$e/method-notes.md"
  go run ./cmd/assay loop observe "$e/method-tasks.json" --source alma --episodes \
    --thread example --workspace /demo --project /demo/app --json \
    --rule "$rule" --method-source "$e/method-notes.md"
done
```

### Four tasks, three interpretations

| Rule | Observed | Reversed | Unknown | Out of scope |
|---|---:|---:|---:|---:|
| [Failed check before change](examples/method-reproduce.rule.json) | 1 | 2 | 0 | 1 |
| [Passing check before completion](examples/method-verify.rule.json) | 2 | 0 | 2 | 0 |
| [Failed check before passing check](examples/method-recovery.rule.json) | 2 | 1 | 0 | 1 |

The fourth task starts with an edit, then a failure and a passing rerun. It reverses the first rule and satisfies the third. A flaky check could do that. On the second task the edit invalidates a prior pass. On the third, a documentation task, a fix-specific rule does not apply. The method detector examines the event sequence regardless of the rule filename. It reports task-local event ordinals, the original request message and, when available, `before_location` and `after_location` as one-based message and part positions. Counts include all tasks even when the first 20 items fill the detail list. `scope_unknown` is included in `unknown`.

### Compacted sessions

Single-page exports retain the original policy. Only reviewed rule replay may admit one verified compaction boundary there. A [complete multi-page export](experiments/2026-12-15-alma-pages.md) can carry several boundaries. Their ordered ID lists must concatenate to exactly the flagged prefix. Each indicator closes the current task. Excluded receipts reserve their call IDs, including archived interruptions and clipped tool outputs counted under `skipped_irregular_tools`. A steering sibling is accepted only inside that verified prefix. Indicators, archived records and attachment-only rows supply no strict verification evidence. Never reconstruct a missing action from a summary.

The optional [receipt review](experiments/2026-12-16-alma-receipts.md) pairs supported background checks by job identity, start time, terminal status and exact project scope. It separates the recorded command outcome from the first completion lead and any intervening edits. Only `--review-receipts --include-archived` opens a separate review of original compacted records. No pairing crosses the archive boundary. Neither section contributes to method scores.

### Local preflight

The offline proposal path matched quotations from the cached Superpowers test-driven development and verification-before-completion documents at revision `22f0b463e7a5`. Both remained drafts. A separate local replay of the three fictional rules on two authorized Alma snapshots yielded no reliable pair for the verification rule. The fix-specific examples were outside the detected task scope. These checks demonstrate source validation and handling of missing evidence. They do not establish model quality, real-world accuracy, adoption or benefit.

## Compare results without deciding for the reviewer

```bash
e=docs/examples
go run ./cmd/assay loop assess "$e/method-comparison.json" \
  --rule "$e/method-recovery.rule.json" --method-source "$e/method-notes.md" --json
```

The [fictional evaluation sheet](examples/method-comparison.json) is a separate five-task cohort, not a conversion of the four-task replay. Baseline rework is 1/2. Trial rework is 0/1 among mature results. One outcome is pending and one is missing. Counting both as rework would put the trial at 2/3. Only two trial tasks were timed, with a median of five extra minutes. The apparent 50 percentage point drop is inconclusive. The example leaves the choice `pending`.

Use one project and change ID per sheet. Copy `review_digest` from the checked rule. Assign non-overlapping baseline and trial dates and one positive `follow_up_days` value. For each unique local task ID, supply a phase and eligibility. `excluded` and `unknown` require a reason. Eligible rows need `shown` (yes, no or unknown), `observed` (observed, reversed or unknown) and `rework` (yes, no, pending or missing). Supply nonnegative `corrections` and `extra_minutes` only when known. Exact duplicates count once. Contradictory duplicates are refused. `correct` counts observations matching the specified order. Only known, mature outcomes enter `rework_rate`. The delta is trial minus baseline. A human may supply `keep`, `adapt` or `retire` with a `decision_reason`. A choice does not establish a benefit.

## Interpreting weak evidence

Only compare steps within a task. Missing steps, excluded tool receipts and stale checks can make order indeterminate. A reversed order records a difference, not a mistake. A non-applicable task is outside the population. Report these categories separately. A phrase in a composite shell command is not an execution receipt.

Keep the field comparison independent of the order detector. Count all eligible tasks, including those with unknown order. Use the same follow-up period in both groups. Report missing and pending outcomes, effort and counterexamples. A lower observed rework rate can reflect a change in task difficulty. A zero denominator leaves the rate unknown.

## What remains a human decision

A reviewer checks the source interpretation before local replay. Trial consent is a separate step. Agree on a project, task class, minimum sample, cost ceiling, useful improvement and follow-up period before intervening. Keep the original local practice if it wins. Narrow an idea when benefits apply only to part of the scope. Retire it when costs or harms outweigh benefits. Leave the decision open if evidence is sparse.

The source digest changes when the document changes. Review the new interpretation before comparing it to old evidence. Do not silently move a decision to a new revision. A reviewer can stop at any stage without changing an installed skill.
