# Which instruction does this exception govern?

14 December 2026 · From `eefc55a` · [External comparisons](2026-12-14-method-neighbors.md) · [Previous adaptive reader](2026-12-14-method-adaptive.md) · [CLI](../reference.en.md#scope-graph-for-a-single-source)

**Result.** On 24 new documents, the graph matched 20 annotated links. It reduced follow-ups aimed at unrelated clauses from three to zero and kept eight of eight unaffected recommendations. The reader still correctly cited only two of twelve applicable restrictions. On 23 earlier proposals from real public sources, four additional context gaps removed every remaining support. This is an opt-in diagnosis tool. Leave the default path unchanged.

## From an outside idea to a testable change

Catala makes the target of an exception explicit. Its compiler diagnoses ambiguity. Markdown rarely gives us that guarantee. We borrow the question of which definition is affected and preserve uncertainty. SkillOpt-Sleep and skill-creator motivated a comparison with the old path on the same input. GEPA-Curator motivated separate counts for a bad interpretation and a missing observation. [The comparison notes](2026-12-14-method-neighbors.md) link to the actual sources and describe the differences.

The [fictional repair note](../examples/facts-practice.md) contains an exception for documentation-only corrections under the final heading. With [three supplied proposals](../examples/facts-orders.json), unscoped follow-up selected and cited unit 8 for all three. The scoped path retains that reference only for proposal 3. The first two retain the original positive reading. The original source digest and candidate tuples match in both modes. This checks the effect of routing. The third connection still requires semantic review.

| Candidate | Anchor | Relation to unit 8 | Old focus | Scoped focus |
|---|---:|---|---:|---:|
| Edit a Go test before observing failure | 3 | Separate sibling | 8 | none |
| Observe failure before editing Go implementation | 5 | Separate sibling | 8 | none |
| Obtain a passing result before claiming completion | 7 | Same section | 8 | 8 |

In the [preview handbook](../examples/passage-practices.md), the graph marks candidates 1 and 3 as possibly able to coexist. The ordinary conflict check still detects opposite orders. The two other scoped readings are withheld for unindexed cues. This illustrates a remaining false-alarm risk from excluded examples.

## What the graph says

Each node keeps the original passage ID, line range, enclosing section and role. ATX headings have a parent and depth. Root is 0. Each proposal has its own 1-based position. Edges link it to possible conditions and exceptions. Local and inherited text, general rules, recognized references and dedicated exception sections receive separate reasons. A child instruction ordinarily stays in the child. A clause naming a unique parent or another heading can cross a boundary. Recognized ambiguous references and repeated targets remain open. Different sections can contain opposite advice. The graph cannot prove the conditions disjoint.

`local` marks a candidate for examination, `separate` excludes a clause from targeted follow-up, and `unresolved` signals uncertain scope. These statuses have no authority to approve a rule. The optional `--scope-graph` view works locally without a model. Combined with `--adaptive`, it affects the optional second question. It does not rewrite the source, make omitted text citable, or remove the original conflict checks. The first reader still sees its existing bounded context. Graph visibility and first-reader visibility can differ.

## Paired protocol

Each group contains 24 separately authored synthetic documents, twelve Chinese and twelve English. Four examples each cover a same-section condition, inherited parent condition, unrelated sibling, child-only condition, named cross-reference and ambiguous target. The intended relation is applicable in 12 rows, separate in eight and unknown in four. Each document has one designated qualifier line. The scorer counts that edge even when absent or unmapped. Additional edges are not exhaustively labeled. The link score is not precision over all possible edges. Authors did not inspect the implementation or predictions. No independent human labels were collected.

We verified each whole source with the existing safety checks. Both arms share exactly the same first model answer. Follow-up order alternates by row. The baseline is the prior adaptive reader. The new arm adds scope-aware routing, limits misplaced actor questions about recipients, and checks for hidden qualification cues. This is a combined policy comparison. It cannot isolate the contribution of each change. Each arm has at most one additional local request. Local Qwen2.5 7B Instruct Q4_K_M (`845dbda0ea48`), 16,384 context tokens, 384 output tokens, temperature zero, 25 seconds per call, constrained output and no application retries. Timings include the same first call and each arm's follow-up work. They exclude source loading, CLI startup and output serialization.

The [development group](../examples/method-scope-check.json) first scored 16/24. The first [transfer group](../examples/method-scope-transfer.json) measured 14/24 before revisions. Ignoring unrelated questions was promising but one valid recommendation was lost. Further changes covered exemption language, uncertain references and recipients of messages. Both groups are now regressions. One transfer anchor was ineligible in the underlying index and remains in its denominator. The [final holdout](../examples/method-scope-holdout.json) had no normalized exact source or anchor overlap with the previous 262 items. The graph and routing code were frozen for that run. We added reason codes to explain the same gap decisions afterward and replayed the public cases.

## Results on the final 24

| Relation | Correctly classified marked links | What failed |
|---|---:|---|
| Same section | 4/4 | — |
| Parent | 2/4 | Two restrictions used unrecognized wording |
| Sibling | 4/4 | — |
| Child | 3/4 | One restriction was not identified |
| Explicit reference | 4/4 | — |
| Ambiguous | 3/4 | One missing referent was treated as separate |

| Observed output | Adaptive | With scope graph |
|---|---:|---:|
| Follow-ups targeting the right applicable clause | 6/12 | 7/12 |
| Correctly cited applicable restriction with a qualifying answer | 2/12 | 2/12 |
| Follow-ups targeting unrelated clauses | 3/8 | 0/8 |
| Unrelated clauses cited to withhold support | 0/8 | 0/8 |
| Retained support on unaffected proposals | 7/8 | 8/8 |
| Withheld pending clarification on ambiguous cases | 0/4 | 3/4 |
| Withheld support on applicable cases | 3/12 | 5/12 |
| Context gaps | 0 | 2 |
| Follow-up failures | 1 | 0 |
| Calls | 44 | 38 |
| Tokens | 16,171 | 14,343 |
| Seconds | 31.78 | 27.80 |

The reduction in unnecessary questions is real in this set. Neither arm wrongly cited an unrelated qualifier as a valid reason to reject a proposal. Those are different measures. A correct graph link cannot stand in for the answer. Only an `insufficient` reading with a validated follow-up answer of `conditional` or `present` pointing to the marked line earns verified-limit credit. Row 7, for example, had a parent restriction the graph could identify but the first reader had not received. That is a context gap. Rows 1 and 5 were cited correctly in both arms.

| Final build on earlier data | Links | Unrelated focus, old / new | Unaffected supports, old / new | Verified limits, old / new | Unknown held, old / new |
|---|---:|---:|---:|---:|---:|
| Development | 24/24 | 4 / 0 | 4 / 4 | 4 / 4 | 0 / 4 |
| Transfer | 23/24 | 4 / 0 | 6 / 7 | 4 / 4 | 0 / 4 |

## Public-source counterexample

The [pinned corpus](2026-12-14-method-corpus.md) verified 107 entries and admitted 41. We replayed the same 23 [previously proposed orders](2026-12-14-method-passages.md), without new extraction, private histories or gold labels. Ordinary adaptive review returned 4 supports, 18 insufficient judgments and one invalid result. The graph path returned 22 insufficient and one invalid. Context gaps rose from 17 to 21. The four previously supported proposals had no model follow-up in the scoped arm. Lower cost here therefore says nothing favorable about judgment quality.

A second run with diagnostics confirmed 17 `original_context` gaps. Fixed row 2 added `outside_window` and rows 7, 8 and 12 added `unindexed_cue`. One cited candidate can have more than one potential problem. The diagnostics report the first blocking reason. A matching word in code, a quote or another unindexed region can trigger a conservative hold. It may not be a real restriction. No automatic promotion, installation, behavior change or claim of real-world benefit follows.

## Reproduction

```bash
e=docs/examples
go run ./cmd/collider loop method passages "$e/facts-practice.md" --revision demo-1 --proposal "$e/facts-orders.json" --scope-graph
go test ./internal/cli -run '^TestScope(Graph.*|LinkCoverage)$' -count=1 -v
COLLIDER_SCOPE_LABELED="$critic" go test ./internal/cli -run '^TestScopePaired$' -timeout 24m -count=1 -v
COLLIDER_SCOPE_CORPUS="$critic" COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" \
  go test ./internal/cli -run '^TestScopePublic$' -timeout 10m -count=1 -v
```

The final two tests require explicit local gateway names. Use a trusted non-forwarding loopback service with JSON Schema support. The source fingerprints below are SHA-256.

| Material | Fingerprint |
|---|---|
| Development | `852e5db43aeb0c8658ebda62b9b39ba0f0ad4ead32262048de38a4d1ae2797b7` |
| Transfer | `2c852324faa33af24e9362c66f5fcc36fab4d8dcda7841f80bc71988f3895a84` |
| Final | `c6a830658827f3777a88c33558af7c156bcbc08a2566cd9a3ec6e8a83b80fab6` |
| Graph | `85d80ddb387209fa5ccdb6c9d8d092c043acff656a84c08fe7db0805e78cead9` |
| Focus selection | `f6c3f3aeb3f4cc25bbca6e757b571d085d35ca82b5caeae509711d672ed10314` |

The next test should distinguish actual prose restrictions from inert examples in the four newly blocked public cases. Keep full-document safety screening intact. Have a person mark the intended target or explicitly mark insufficient evidence before measuring the change. Reuse the same baseline and retain untouched examples for a later check.
