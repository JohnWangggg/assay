# Do three guides recommend the same practice?

15 December 2026 · Development baseline `9374a25` · [Command reference](../reference.en.md#compare-practices-across-sources) · [Previous observation study](2026-12-15-method-observability.md)

**The guides share a topic. Each still needs its own applicability check.** The three clarification leads came from two projects. One followed an initial information dump, one depended on a missing format match and one gave no condition on the selected line. None of the three pairs justified a shared rule about when to ask. A fourth lead about testing remained visible as a single-source practice.

## What changed the design

| Source | Design choice |
|---|---|
| [Cochrane Handbook, chapter 4](https://www.cochrane.org/authors/handbooks-and-manuals/handbook/current/chapter-04), section 4.6.2, distinguishes multiple reports of the same study. | Separate document copies, repeated wording and declared origin. A group of guides has no implied number of independent observations. |
| [W3C PROV-O](https://www.w3.org/TR/prov-o/) describes derivation separately from attribution. | Keep a declared upstream origin apart from the community that distributes the file. Neither label is verified. |
| [W3C SKOS Reference](https://www.w3.org/TR/skos-reference/) explains why a close match need not be transitive. | Compare each pair directly. Matching one practice label does not establish that two recommendations are interchangeable. |
| [Cochrane Handbook, chapter 12](https://www.cochrane.org/authors/handbooks-and-manuals/handbook/current/chapter-12) discusses limitations of vote counting in research synthesis. | As a design precaution, do not turn mention frequency into a score for adopting advice. These guides supply no measured treatment effects. |

## Public-source replay

The pinned [six-pack corpus](2026-12-14-method-corpus.md) verified all 107 entries. Only 41 passed admission. The offline comparison found the following four leads. The physical line numbers refer to that snapshot.

| Project and guide | Line | Reading |
|---|---:|---|
| Anthropic `doc-coauthoring` | 90 | Ask clarifying questions after substantial context has been supplied. |
| Anthropic `internal-comms` | 29 | Ask about format when the communication type matches no existing guideline. |
| Superpowers `receiving-code-review` | 36 | Ask clarifying questions. The heading at line 27 covers forbidden responses, but the explicit alternative list starts at line 34. No condition appears on line 36 itself. |
| Superpowers `test-driven-development` | 10 | Observe a failing test before changing code. No second matching guide was found. |

The first two statements share a declared community but use different condition cues. Both comparisons with the third have unresolved scope and unknown independence. All three are `related`. A line without a condition is not evidence of a universal prescription. The heading and local list marker make the third interpretation inspectable. There is no inferred gap in anyone's local practice.

## Controlled comparisons

The fictional [design guide](../examples/convergence-design.md), [team guide](../examples/convergence-team.md) and [preview guide](../examples/convergence-preview.md) yield six clarification leads, 15 pairs and one separate counterevidence lead. Declare the first two guides as sharing an origin. Their English and Chinese ambiguity recommendations form an overlap candidate with shared provenance. Two high-risk recommendations point in opposite directions and form one conflict candidate. A high-risk recommendation and a low-risk objection remain separate for review. The counterevidence lead has no partner and remains visible.

An exact mirror contributes a source entry pointing to the first copy. Adding two renamed mirrors to three documents left the family output unchanged. Two different files repeating the same line with different case or a list prefix kept both contexts and shared one wording identifier. This is lexical normalization only. Reusing a phrase does not establish copying or independence. If identical files carry different declarations, the first file supplies the family attribution. Inspect the source entries before relying on community counts.

## Coverage and limits

The [previous bilingual set](../examples/method-observability-check.json) has 16 relevant practice lines, 12 negative controls and two lines on abstract capabilities outside this comparison. Twelve of the 16 practices were recognized, four were missed and no control or excluded capability produced a lead. These are regression counts. The independent new sample did not finish, so the stance and scope checks use author-written examples. The public passages informed the rules. There are no independent human labels for equivalence, ancestry or conflict.

The command uses bounded, line-level bilingual heuristics. Direct objections are currently recognized only for clarification. `unspecified` and `other_condition` leave applicability unresolved. `different_cues` does not prove disjoint scope. `same_cue` can conceal important differences. No transitive merging, community weighting, remote calls or changes to installed skills occur.

```bash
e=docs/examples
go run ./cmd/collider loop method converge "$e/convergence-design.md" "$e/convergence-team.md" "$e/convergence-preview.md" \
  --community design --community team --community preview --origin shared --origin shared --origin -
go test ./internal/cli -run '^TestConverge' -count=1 -v
COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" go test ./internal/cli -run '^TestConvergePublic$' -count=1 -v
```

The final replay requires the pinned local cache. The next useful test is independent review of the circumstances where asking a question would actually change the decision. Include cases where the answer was already known and asking again would waste the user's time.
