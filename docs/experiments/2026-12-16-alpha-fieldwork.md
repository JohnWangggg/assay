# Alpha field notes · 16 December 2026

[Try the local candidate](../ALPHA.md) · [Study protocol](../LEARNING_LOOP.md) · [Original worksheet](2026-12-15-ordinary-baseline.json) · [Updated screening](2026-12-16-ordinary-screening.json) · [Bound criteria](2026-12-16-screening-profile.json)

## Separate the samples

The initial screening sheet remains frozen for reproduction. This update reviews the 13 development changes from `006f812` through `b9d93cd`. The first entry comes from the original sheet. The later classifications were reconstructed on 16 December from commits and their accompanying experiments. Count each parent task once. A fix inside a feature before its delivery does not automatically create another independent task. This backfill describes the reviewed changes only and does not establish that every defect was observed.

| Evidence | Status | Next review |
|---|---|---|
| Historical repair replay | Four eligible repairs with unknown original order. No causal inference. | [Historical record](2026-12-14-test-first.md) |
| Ordinary work | Twelve planned feature changes excluded, one deliberate repair pilot excluded, zero eligible ordinary repairs. | First window ends 28 December. Review on 29 December. |
| [Practice Case 001](2026-12-15-alma-pages.md) | A failing test reproduced rejection of complete 100+1 pages. The implementation changed and the test passed after a harness correction. | Review on 22 December only after seven full days from delivery. Until then leave recurrence and extra cost unknown. |
| Check coverage | Compare the checked tree with the delivered tree. Identify intervening changes and review the affected checks. | At each local handoff record tree equality, failed checks and extra work. |
| Repeat suggestions | [One repeated prompt disappeared on two replays](2026-12-16-return-review.md). | Ask whether the reader missed a useful warning or wanted a repeated reminder. |

The local acceptance work for this candidate is still in progress at the cutoff. It is outside this dated worksheet. Future entries require the original request, scope, order evidence, follow-up maturity and any known extra minutes. Keep an independent defect discovered in the field distinct from a deliberately induced failure. A successful rerun of the pilot test does not prove seven days free of recurrence.

## Three installed skills

A local binding and both base and cached source files were present for all three skills. At this snapshot, all three cached source files matched their adoption bases byte for byte. No live upstream update was established. A structured search of one authorized development thread found no exact direct invocation of these three skills among 33 explicit skill calls. The scope was the exported active path of 179 messages, including historical records in the export. Only tool names and relevant input fields were inspected for this count. Shell reads, other agents, automatic injection and other sessions are outside this check.

| Skill | Look for in the next real task | Current conclusion |
|---|---|---|
| `test-driven-development` | Independent reproduction before the repair and same-defect return within seven days | The deliberate pilot demonstrates the order. Direct skill activation and benefit remain unknown. |
| `golang-concurrency` | A relevant review catches a missing cancellation or a goroutine lifetime problem | No verified activation, changed review or benefit yet. |
| `differential-review` | A real change review identifies a missed consequence, followed by a concrete revision | No verified activation, changed review or benefit yet. |

On the next genuine update compare base, local and new upstream. Record whether protected local overrides survived and whether a reviewer accepted, edited or rejected the proposed diff. Separately exercise the existing fixture tests for [protected sections](../../internal/retro/evolve_test.go) and [apply and rollback](../../internal/cli/p2_evolution_test.go). No simulated acceptance may be counted as user consent.

## Reproduce the screening

```bash
d=docs/experiments
go run ./cmd/collider loop score "$d/2026-12-16-ordinary-screening.json" --json
s="$HOME/.memory-collider/cache/fetched/superpowers/test-driven-development/SKILL.md"
go run ./cmd/collider loop method applicability "$s" --revision 22f0b463e7a5 --line 10 \
  --profile "$d/2026-12-16-screening-profile.json" --evidence "$d/2026-12-16-ordinary-screening.json"
```

The second command requires the pinned guide. Preserve unknown cost and rework. Agree on a reviewer, a minimum useful change, a time budget and explicit participation before any ordinary-work intervention. This record creates no recurring task or automatic data collection.
