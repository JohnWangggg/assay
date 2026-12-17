# Can a reader distinguish instructions from illustrations?

15 December 2026 · Baseline `ed16723` · [Scope ablation](2026-12-15-method-ablation.md) · [CLI examples](../reference.en.md#document-roles-and-anchor-review)

**Keep role suggestions separate from decisions.** On 240 synthetic labels, supplementing unknown body lines with a local reader increased exact matches from 119 to 185. It also increased the number of background lines labeled as steps or principles from four to seven. A role hint cannot approve a rule, resolve a gap or certify that an action happened.

## What the outside work changes here

| Source | Implication for this experiment |
|---|---|
| [Agent Skills specification](https://github.com/agentskills/agentskills/blob/83021e2be457a9b6679148719c1f6074f0ad975e/docs/specification.mdx#L90-L99) describes what a skill does and when to use it. [CommonMark](https://spec.commonmark.org/0.31.2/#fenced-code-blocks) treats fenced contents as literal text. | Record physical region separately from inferred function. A description may suggest when to open a guide. Fences and quotations keep zero evidence IDs. This is a small line-based recognizer with the existing indexer's boundaries, without full Markdown or YAML parsing. |
| Stab and Gurevych, [Parsing Argumentation Structures in Persuasive Essays](https://aclanthology.org/J17-3005/), distinguish argument components and relations. | A principle, a supporting explanation and an illustration may concern the same topic. Assign provisional line roles first. There is no automatic argument graph or claim of entailment. |
| [W3C ODRL Information Model](https://www.w3.org/TR/odrl-model/) distinguishes actions, duties, prohibitions and constraints. | Keep event mentions separate from scope, exceptions and order. Two verbs in a counterexample are still contextual evidence. No ODRL inference engine is involved. |
| [XES standard overview](https://www.tf-pm.org/resources/xes-standard/about-xes) covers event logs. [PM4Py trace representation](https://github.com/process-intelligence-solutions/pm4py/blob/035cf45457d4b6f66d0324111a2350a6fd52ae06/pm4py/objects/log/obj.py#L264-L283) and [alignment diagnostics](https://github.com/process-intelligence-solutions/pm4py/blob/035cf45457d4b6f66d0324111a2350a6fd52ae06/pm4py/conformance.py#L160-L194) make case identity and activity explicit. | Describe the two required receipts and seek them in the same task. Existing episode boundary and stale-check tests were replayed. No PM4Py package, general trace alignment, private session ingestion or field intervention was added. |

## Reading a result

Try the [small guide](../examples/method-role-guide.md). Line 3 describes when to use it. The imperative at line 22 sits inside a bad example. The fenced command on line 31 stays unindexed. The local probe received only line 14 and called the explanation an example. A syntactically valid response can still be wrong.

For supplied proposals, `anchor_review` shows the role of the anchor's first line, one lexical result per proposed event, a review cue and two types of required receipts. Review cues distinguish context, applicability, missing or repeated matches, unresolved order and task evidence. Existing semantic and scope results remain visible, including any conflict with the role hint. No role hint changes candidate identity, eligibility or the adaptive path.

## Paired results

The [first set](../examples/method-roles-check.json) was authored independently of the code. We inspected some examples during development and expanded description recognition, so it became development data. Two independent attempts to create a second set were interrupted. The implementer wrote the [engineering stress set](../examples/method-roles-holdout.json) after freezing the classifiers. Despite its filename it is not a blind holdout. Both sets contain six Chinese and six English documents, with one marked line for each of ten roles per document. There are no human labels. These results describe synthetic cases only.

| Set and reading | Correct /120 | Unknown | Background called a rule /60 | Correct steps /12 | Correct counterexamples /12 |
|---|---:|---:|---:|---:|---:|
| Development, offline | 46 | 73 | 1 | 0 | 0 |
| Development, with local suggestions | 89 | 9 | 3 | 12 | 4 |
| Engineering, offline | 73 | 43 | 3 | 5 | 7 |
| Engineering, with local suggestions | 96 | 7 | 4 | 12 | 8 |

Background here includes metadata, trigger, rationale, example and counterexample. A false rule is any of these five labeled `principle` or `step`. Unknowns stay in the denominator. The hypothetical combined score fills only unknowns. The CLI keeps the two readings separate. Under the combined reading, all 24 marked steps matched, but only 12 of 24 counterexamples matched. The added three false rules were explanations misread as actions or principles.

The loopback Qwen2.5 7B Instruct Q4_K_M run used a 16,384-token context, a 384-token output limit, constrained JSON and a single attempt with a 25-second ceiling. Development consumed 12 calls and 3,559 tokens for 69 target lines. Engineering consumed 12 calls and 2,438 tokens for 36 lines. No reply failed validation or needed repair. No eligible target hit the size or count ceiling. Some unknowns were unindexed and were deliberately excluded.

## Revisit the public cases

The original six-pack fingerprints and 107 entries checked out. Of 41 admitted documents, the 23 fixed proposals refer to 13 distinct documents. Offline review marked 12 anchors for event-pair inspection, one as context only, and ten with uncertain roles. The two existing event expressions both returned `not_matched` on each of the 23 first lines. This cannot establish that those events are absent. On 96 synthetic positive controls from the previous experiment, both event expressions matched exactly once on just 21 rows, with 74 other readings and one unmapped anchor. Rejecting rows by this criterion would discard many useful proposals.

| Fixed proposal | What the role view adds to the earlier gap |
|---|---|
| 2 | Front matter line 3 is a trigger. The optional testing instruction on line 14 still sits outside the window. |
| 7 and 8 | One shared PR document. Its description is a trigger. Five fenced cues retain unknown roles and no evidence ID. |
| 12 | Its description is a trigger. The table row at the proposed anchor is still unclassified. |

There are three distinct descriptions across the four proposals. This run made no model requests on these public cases and did not relax any hold. A reviewer should independently mark the actions and their roles in the source before testing whether to change review behavior. Give missing, ambiguous and paraphrased event mentions their own labels. The next paired test should compare action-span citations on positive, missing-action and misleading example pairs.

## Reproduction

```bash
go run ./cmd/collider loop method passages docs/examples/method-role-guide.md --roles --revision demo-1
go test ./internal/cli -run '^Test(DocumentRoles.*|RoleReviewLabeled|RoleAnchorPositiveControls|RoleProbe.*)$' -count=1 -v
COLLIDER_ROLE_LABELED="$critic" go test ./internal/cli -run '^TestRoleReviewLive$' -count=1 -v -timeout=16m
COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" go test ./internal/cli -run '^Test(RoleReviewPublic|ScopeGapLocations)$' -count=1 -v
```

Use an explicitly configured, trusted local gateway for the third command and the pinned public cache for the fourth. The first two commands require neither.
