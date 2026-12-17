# What evidence could test this practice?

15 December 2026 · Baseline `00cde81` · [Command reference](../reference.en.md#practice-observability) · [Observation engine](../METHODOLOGY_OBSERVATION.md)

An instruction can be useful even when it cannot be expressed as two existing tool events. The offline planner reads one scanned document. Each recognized line gets a suggested evidence route and a limit on what a reviewer could infer. A plan is a hypothesis. It does not show how a person worked.

## Evidence routes

| Practice | Mode | Evidence to seek | What still needs judgment |
|---|---|---|---|
| `test_first` | `event_order` | Failed project check and first change | Whether the failure reproduced the intended defect |
| `verify_before_done` | `event_order` | Fresh passing check and completion claim | Whether the check covered the work |
| `read_before_edit` | `manual_order` | Read and edit of the same file | Whether the reader understood it |
| `clarify` | `manual_order` | Question, user answer and implementation for one issue | Whether clarification was needed and relevant |
| `compatibility` | `manual_order` | Impact analysis and change to the same interface | Actual compatibility |
| `single_responsibility` | `artifact_review` | Change diff and responsibility review | Quality of the decomposition |
| `counterevidence` | `artifact_review` | Opposing evidence and decision rationale | Whether the evidence was weighed fairly |
| `rework` | `longitudinal` | Comparable baseline, intervention and mature follow-up | Any benefit, effort cost or causality |
| `unobservable` | `not_observable` | No reliable direct proxy | A different operational definition is needed |
| `unknown` | `undetermined` | No automatic interpretation | Inspect the original context |

These requirements are proposed ways to assess a practice. A suggestion to ask a question does not imply that the source also required an answer before implementation. The planner makes no inference about eligibility. A reviewer must decide where the practice applies before collecting any evidence.

## Worked example

Inspect line 5 of the [fictional guide](../examples/observability-guide.md) and its [manually labeled index](../examples/observability-clarify.json).

```bash
e=docs/examples
collider loop method observability "$e/observability-guide.md" --revision demo-1
collider loop method observability "$e/observability-guide.md" --revision demo-1 --line 5 --evidence "$e/observability-clarify.json"
```

Five groups represent four tasks. In one group the user answered before implementation. In another the answer came later. Task 3 has two different subjects. Each lacks part of the sequence, even though combining them would produce a plausible order. A tie in the last group leaves the order uncertain. The result is one ordered, one reversed and three unknown groups. No missing record is interpreted as a personal shortcoming.

The manual index uses positive integers within the supplied dataset. A repeated task and subject pair invalidates the index. Empty entries, missing kinds, repeated kinds or tied positions within one group keep that group unknown. A complete artifact pair yields only `reviewable`. The digest binds the entire source, revision, line, role, practice, interpretation origin and evidence route. It cannot authenticate a reviewer or prove a receipt is genuine. The output echoes neither raw text nor the task and subject identifiers.

`--practice` can propose a known interpretation on a single `no_signal` body line. The explicit `manual_hypothesis` origin remains visible. Excluded context, ambiguous text and existing matches cannot be overwritten with this option. Current heuristics can still misread language or miss an example. Check the source before acting.

For event order, continue using a reviewed, source-bound rule with the [existing trace adapter](../METHODOLOGY_OBSERVATION.md#run-a-fictional-review). The two event plans on lines 5 and 6 of the [fictional notes](../examples/method-notes.md) match the event pairs in the existing reproduce and verify rules. Replaying [four tasks](../examples/method-tasks.json) gave 1 observed, 2 reversed and 1 out of scope for reproduce, and 2 observed and 2 unknown for verify. These are two readings of the same four tasks. No trial or automated observation starts when generating a plan.

## Measurements and limits

The [bilingual synthetic set](../examples/method-observability-check.json) has 18 labeled practices and 12 negative controls. Before examining errors, the classifier found 7 of 18 and left all 12 controls unknown. After inspecting those results and revising the rules, 13 of 18 matched, five remained unknown and no negative was routed. The five misses concerned responsibility boundaries, searching for counterevidence, tracking repeat work and abstract reasoning. The set is development data. The author-written calendar tests exercise 15 situations. A separate blind transfer set was not completed. There was no independent human labeling.

For a second check, the [32 earlier action cases](../examples/method-grounding.json) include six positive pairs that correspond to the two existing event routes. Three matched and three were missed. Ten positive pairs were outside that comparison. The initial replay misrouted a guide read followed by a change to a different file and a failure checked by a teammate. After adding object and actor checks, all 16 negatives stayed unknown. This replay also became regression data. Rules cannot reliably resolve arbitrary co-reference or who performed an action.

The [pinned corpus](2026-12-14-method-corpus.md) retained 41 of 107 documents after admission. The first three apparent matches were misleading on inspection, including a user asking for verification and a comparison with a control. The revised run produced four leads in four documents. `doc-coauthoring` line 90, `internal-comms` line 29 and `receiving-code-review` line 36 discuss clarification. `test-driven-development` line 10 describes a failing test before implementation. There were 1,906 context-only and 3,017 unresolved nonblank lines. These counts do not measure practice prevalence, recall, compliance or user benefit. Coverage is sparse and the examples informed the classifier.

```bash
go test ./internal/cli -run '^TestObservability' -count=1 -v
COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" \
  go test ./internal/cli -run '^TestObservabilityPublic$' -count=1 -v
```

The public replay requires the pinned cache. No model or personal session data is required. The next check should use independent annotations for real applicability, task and subject identity, and missing evidence before adding a new automatic adapter.
