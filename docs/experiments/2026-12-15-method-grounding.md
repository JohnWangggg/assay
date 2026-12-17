# Can we point to both actions in the original sentence?

15 December 2026 · Baseline `6a4d2aa` · [Role study](2026-12-15-method-roles.md) · [CLI](../reference.en.md#locate-both-actions-in-a-proposal)

**Use numbered clauses for optional inspection.** The local reader selected both exact reference spans on 14 of 16 positive examples. The verifier kept nine, including only one of eight paraphrases. No public proposal passed. Neither a selected pair nor a passing check authorizes adoption.

## What was compared

The [synthetic suite](../examples/method-grounding.json) contains 32 single-line instructions, evenly split between Chinese and English. Eight state the actions directly and eight use paraphrases. The remaining 16 test missing actions, wrong actors, counterexamples and similar but different actions, four each. Each positive has two unique, non-overlapping verbatim spans. The test wraps counterexamples in a bad-example section and all other rows in a workflow section. One wrong-actor row, number 21, is classified as a qualifier by the existing index and cannot enter proposal review. It remains in the denominator and is never credited as a rejection.

The suite was authored separately from the implementation. The numbered variant and the actor fix were developed after inspecting initial results. Treat the whole set as development data. There is no independent human adjudication. Fixture SHA-256 `543e8bfa478a406b63ea3b07d483792cbea9e631a6e7a9aac79b7e74b9d026d3`.

The lexical baseline requires one match for each proposed event on the first line. It does not check order or actors. The first model experiment requested verbatim text. The second supplied a bounded menu of clauses and requested their IDs or an abstention. In both runs the same model saw the anchor, nearest preceding heading and definitions of the two proposed actions. The prompt contained no reference quotes or gold category field. For each protocol, raw and checked results share a single response. The checked arm verifies exact, unique, non-overlapping quotations, role, polarity, actor cues, action vocabulary and order. Its semantic checks are heuristics. They can miss paraphrases and do not establish that the actions happened.

| Reading | Direct pairs /8 | Paraphrase pairs /8 | Both spans exactly match /16 | Unsupported pairs /15 eligible negatives |
|---|---:|---:|---:|---:|
| Lexical matches | 3 | 0 | 1 | 2 |
| Model copying text | 7 | 5 | 0 | 7 |
| Copied text after checks | 1 | 0 | 0 | 0 |
| Model selecting IDs | 8 | 8 | 14 | 10 |
| Selected IDs after checks | 8 | 1 | 9 | 0 |

A positive pair counts a proposed order even if the cited words differ. Exact credit requires both original substrings to match the annotated boundaries in event order. The lexical arm uses the existing first regex hits. A raw positive response with an inaccurate quote can count as a pair but cannot receive exact credit. The copied-text experiment produced 15 non-verbatim replies, nine invalid replies, three abstentions and four locatable pairs. Technical failures do not count as successful rejections.

## What does segmentation alone explain?

A fixed baseline always picked IDs 1 and 2 in text order, then used the same checks. On the new set it also found 14 exact pairs and kept nine after checks (eight direct and one paraphrase). Before checking it nominated all 15 eligible negatives, compared with ten for the model. Both ended at zero unsupported pairs after checking. This set alone gives no evidence that the model improved final pair counts over the fixed selector.

Across the earlier 96 controls, fixed selection kept 21 and model selection kept 40 after checking. These are retained counts, without independent exact-span labels. Neither selector retained any of the 23 public proposals after checks. For the fixed replay, run `COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" go test ./internal/cli -run '^TestGroundFirstTwo' -count=1 -v`. No gateway is used.

## Where the verifier helped and hurt

On the first numbered run an assistant correcting a user's mistake passed as a user correcting the assistant. Requiring an explicit user subject and screening for a user object removed that error. The final numbered run held all ten unsupported selections, including three wrong actors, three counterexamples and four near misses. The four missing-action negatives received abstentions. The other abstention was a counterexample. Seven genuine paraphrases were also withheld by the meaning check. On the 16 positive rows, five exact pairs were lost after verification.

To isolate the heading effect, a second test placed the same 16 positive sentences under a bad-example heading. The model selected ten pairs and abstained on six. The role check withheld all ten. This is a paired perturbation of existing cases, not another independent test set.

The [three supplied proposals](../examples/facts-orders.json) illustrate why the check matters. In the [source note](../examples/facts-practice.md), lines 5 and 13 yielded two plausible action spans each. On line 9 the reader selected the introductory bug-fix scope as the first action. The verifier returned `meaning` and preserved the original candidate for review.

## Earlier cases and public sources

| Material | Lexical pairs | Raw copied pairs | Checked copied pairs | Raw numbered pairs | Checked numbered pairs |
|---|---:|---:|---:|---:|---:|
| Earlier 96 positive anchor controls | 21 | 72 | 12 | 89 | 40 |
| Fixed 23 public proposals | 0 | 0 | 0 | 3 | 0 |

The 96 older controls test whether a pair can be located in its anchor, independent of restrictions elsewhere. They do not have reference span boundaries. One anchor remained unmapped. The copied results were recorded before the actor fix. The actor fix reduced the earlier numbered result from 41 to 40. That additional loss warrants inspection. The free-text control had 16 invalid replies and six unavailable responses. Numbered selection had six abstentions.

The pinned cache verified 107 entries and admitted 41. On 23 existing proposals from 13 public documents, the copied-text run returned 12 abstentions, ten invalid replies and one unavailable response. The numbered run issued 16 calls. Seven lines did not yield a usable menu, 13 produced abstentions and three returned pairs, all held for meaning review (rows 8, 13 and 14). These materials lack human labels. No conclusion about actual usefulness or absence of a rule follows. The public group failed in the first combined selection run, then passed separately and again in the complete final run.

## Cost and reproduction

Single local Qwen2.5 7B Instruct Q4_K_M, 16,384 context tokens, 384 output tokens, constrained JSON, one attempt per eligible candidate, with a 25-second ceiling. The CLI exposes only numbered selection. Copying remains available as an experimental control. The two protocols use different prompts and output formats, so the measured difference cannot be assigned to token counts alone.

| Group | Copy calls / tokens | Numbered calls / tokens | Numbered seconds |
|---|---:|---:|---:|
| New 32 | 31 / 8,745 | 31 / 6,201 | 9.02 |
| Earlier 96 | 95 / 25,674 | 95 / 20,613 | 28.80 |
| Public 23 | 23 / 5,978 | 16 / 3,704 | 5.04 |

```bash
go test ./internal/cli -run '^TestGround(Labels|FirstTwo|ActorDirection|Spans|Choices|Requests)$' -count=1
COLLIDER_GROUND_LABELED="$critic" go test ./internal/cli -run '^TestGround(Live|Selection|Counterfactual)$' -count=1 -v -timeout=30m
COLLIDER_GROUND_CORPUS="$critic" COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" \
  go test ./internal/cli -run '^TestGround(Live|Selection)$/^public$' -count=1 -v -timeout=15m
```

The first command is offline. The others require an explicitly configured, trusted, non-forwarding local gateway. The last command also requires the pinned cache. Use `anchor_line` and the half-open UTF-8 byte offsets within that physical line to inspect citations. Do not treat byte offsets as character indices.

Next, collect independent action and actor spans for the public proposals. Compare a missing action with a paraphrase, and grade each span separately before changing admission. Keep human review, task receipts and the existing gap checks in place.
