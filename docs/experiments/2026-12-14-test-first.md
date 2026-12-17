# Does a regression test tell us when it was written?

**2026-12-14 · P0 feasibility note · pending human review.** This is a retrospective observability check, not a trial or a release claim.

Superpowers and Matt Pocock both suggest observing the intended failure before implementing a fix. The Go pack separately recognizes an established testing practice. Those claims can coexist. We checked whether project history alone could distinguish them.

## Selection and replay

Freeze the selection at `89059e5`: `git log 89059e5 --first-parent --grep='^fix' -5 --format='%h %s'`. Screen one row per commit, not per subtest. Exclude test-only fixture changes. For each remaining commit, take one new regression test, run it on the parent with only the test file restored from the fix, then on the fixed revision. A build error, unrelated failure or missing test would not count as a reproduced defect.

| Fix | Test file and test | Parent with new test | Fixed |
|---|---|---|---|
| `038ad1e` | `internal/collide/new_rule_test.go` · `TestNewRuleAcceptsVerbatimFullLineSupersedesBulletlessPrefixAnd250RuneRule` | Full quote and bulletless prefix rejected | Pass |
| `d027d41` | `internal/cli/retro_test.go` · `TestExtractReworkSpansBackfillsSubstantiveReviewContext` | Expected two middle spans, got none | Pass |
| `b062cca` | `internal/cli/retro_test.go` · `TestRetroNarrowPreservesOutcomeWithMessages` | Explicit friction became smooth | Pass |
| `c4639d2` | `internal/audit/audit_test.go` · `TestMultiSkillRulesNeverCollideOnIndex` | Two different rules shared index zero | Pass |
| `8f0e9c4` | Windows YAML path fixture only | Excluded | — |

Reproduce in clean, disposable checkouts, not a working branch. Example for `b062cca`: in a checkout of its parent, run `git restore --source=b062cca -- internal/cli/retro_test.go`. In that checkout and a separate clean checkout of `b062cca`, run `go test -count=1 -v ./internal/cli -run '^TestRetroNarrowPreservesOutcomeWithMessages$'`. Inspect the reason, not just the exit code.

## What we know

- Four of five fixes were eligible. All four selected tests failed for the intended reason on the parent and passed on the fix. This shows test sensitivity under replay, not development order.
- All four commits contain both tests and implementation. Original test order is observable for **0/4**, not evidence that **0/4** used test-first. Exposure, effort and same-defect follow-up are unavailable from this sample. Neither the test-first rate nor the rework rate can be estimated. A worst-case bound is not an observation.
- The [offline sheet](2026-12-14-test-first.json) encodes those unknowns. Run `go run ./cmd/collider loop score docs/experiments/2026-12-14-test-first.json --json` from this development checkout. The unused trial dates are placeholders. No trial tasks were collected.

## Decision requested

Do not use these commits as the effectiveness baseline. For new, independently reproducible logic bugs, record the first relevant test result and its timing relative to the first implementation edit, with an explicit unknown option. Collect ordinary practice first. Before changing anything, agree on the project, reviewer, task minimum, acceptable extra time, minimum useful reduction in rework and follow-up window using the [field protocol](../LEARNING_LOOP.md#first-field-trial). Prior exposure to TDD is not evidence of actual use. Do not start the intervention without consent.
