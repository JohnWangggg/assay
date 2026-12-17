# Should this practice change how we work?

15 December 2026 · Development baseline `60a84d8` · [CLI](../reference.en.md#personal-applicability) · [Field protocol](../LEARNING_LOOP.md#first-field-trial)

**Current project decision: insufficient evidence.** The four eligible historical fixes lack original test order. The first prospective entry is a planned feature, outside the defect cohort. We cannot estimate a test-first rate or a rework improvement. No intervention, automatic collection, installation or publication has started.

## Six dimensions

The command recomputes a source-bound [observation plan](2026-12-15-method-observability.md) for one physical line. It reads one explicit local profile and, optionally, a pinned evidence file. It does not search private records. Reviewers provide the relevance and compatibility labels. The other dimensions use the evidence and declared criteria below. There is no overall score.

| Dimension | Reading |
|---|---|
| Relevance | `relevant`, `irrelevant` or `unknown` for the selected task class |
| Novelty | `observed_routine`, `partial_practice` or `observed_gap` only for a complete baseline meeting the minimum, otherwise `unknown` |
| Compatibility | `compatible`, `adapt`, `blocked` or `unknown` for local preferences and constraints |
| Evidence | Distinct eligible tasks with known order, matches, missing order, exclusions and uncertain eligibility. Artifacts require judgment. Latent abilities lack a direct proxy. |
| Cost | Estimated per-task minutes against the declared cap. For a complete test-first comparison, check every reported trial cost. Even one excess blocks a recommendation. |
| Falsifiability | A named metric, a positive minimum reduction in percentage points and a positive follow-up period define a review threshold. A zero threshold means unset. |

## What the seven decisions mean

A hard constraint yields `conflict`. An irrelevant practice or excess cost yields `defer`. Missing applicability, unreliable evidence, too few observations or incomplete eligibility yield `insufficient_evidence`. A manual hypothesis cannot establish adoption. A complete, fully matching ordinary sample can yield `already_practiced` without proving benefit.

For a change to existing practice, incomplete cost or stopping criteria hold the decision. A complete comparison below the criteria yields `defer`. Where local adjustment is necessary, `adapt_candidate` proposes reviewing a narrower variant. With adequate baseline information and no trial results, `experiment` proposes agreeing on a trial. No decision triggers one.

Only a complete test-first comparison with `comparison_reviewed` declared true can yield `adopt_candidate`. Both periods must meet the minimum, with known eligibility, observable order and mature outcomes for all eligible tasks. No baseline task may have seen the intervention. Every eligible trial task must have seen it and have a reported duration. The share of tasks using the practice must increase, and the baseline rework rate minus the trial rate must reach the declared reduction. The reviewer must still decide whether to keep it. A before-and-after comparison cannot establish causality.

Use `version` of `v1`, `minimum_tasks` from 2 to 10,000, nonnegative `max_extra_minutes` and `expected_extra_minutes` or null for unknowns. Set `metric` to `misunderstanding`, `unnecessary_questions`, `same_defect_rework` or `unknown`. `min_reduction_pp` accepts 0 to 100 and `follow_up_days` accepts 0 to 3650. For a test-first sheet, use `same_defect_rework`, matching revision, `source_ref` and follow-up days. Pin the plan and evidence bytes as described in the CLI. The digest detects changed inputs. It does not authenticate a reviewer, validate historical labels or prove that thresholds were selected before outcomes were seen.

## Clarification is a separate decision

The [three external guides](2026-12-15-method-convergence.md) mention clarification under different conditions. The [example profile](../examples/applicability-clarify.json) is a fictional local interpretation of the [guide](../examples/observability-guide.md), not a user history. Five [subject groups](../examples/observability-clarify.json) collapse to four distinct tasks. One matches, one runs in reverse and two remain unknown. Multiple subjects cannot supply missing steps across the same task. The overall recommendation stays `insufficient_evidence`. The current question can still receive `inspect` because a local source is available.

When `question` is supplied for a clarification plan, first check `permission`. `required` yields `confirm` and `unknown` yields `unknown`. With `granted` or `not_needed`, prefer an answer already `provided` or a `prior_decision`. An immaterial issue (`material` = `no`) needs no question. Inspect a `local_source` first. Ask only for a material (`yes`) issue whose answer is `user_only`. Otherwise keep uncertainty explicit. These labels are entered by the caller. No action is performed.

The [12 bilingual scenarios](../examples/clarification-actions.json) are author-written tests of structured inputs, not a blind evaluation of language understanding. All 12 matched the expected action. The suite also checks permission and questioning invariants across all 60 input combinations. The comparison tests exercise all seven outcomes with synthetic controls. No measured improvement in user burden follows from these checks.

## First project use

Replaying the [historical sheet](2026-12-14-test-first.json) with the [preflight profile](2026-12-15-applicability-preflight.json) and the pinned Superpowers note at line 10 found four eligible fixes and one exclusion. All four orders were unknown and no follow-up was mature. Keep those records out of the prospective comparison.

The [new ordinary-work sheet](2026-12-15-ordinary-baseline.json) and [baseline profile](2026-12-15-applicability-baseline.json) start with one screened and excluded task, the planned applicability feature. The eligible denominator is zero. The initial window is 15–28 December 2026 inclusive, with a proposed first review on 29 December. A seven-day follow-up must mature separately for each eligible fix. Ten comparable tasks per period and five extra minutes per task are provisional planning values. The reviewer and minimum worthwhile reduction remain undecided. Zero on the reduction field keeps that threshold unset. No intervention is ready or scheduled. These checked-in files are a sanitized opening snapshot. Keep later observations local and update their digest after review.

```bash
d=docs/experiments
s="$HOME/.memory-collider/cache/fetched/superpowers/test-driven-development/SKILL.md"
go run ./cmd/collider loop score "$d/2026-12-15-ordinary-baseline.json" --json
go run ./cmd/collider loop method applicability "$s" --revision 22f0b463e7a5 --line 10 \
  --profile "$d/2026-12-15-applicability-baseline.json" --evidence "$d/2026-12-15-ordinary-baseline.json"
COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" go test ./internal/cli -run '^TestFit' -count=1 -v
```

The last two commands require the pinned public cache. No private messages or model calls were used. The next useful check is the first eligible, independently reproducible logic defect. Preserve its original failure, implementation change, rerun, time spent and same-defect follow-up, with missing observations kept unknown.
