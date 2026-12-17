# What did six smaller questions buy us?

14 December 2026 · Development experiment based on `7edb7fe` · [Numbered passage baseline](2026-12-14-method-passages.md) · [Chinese CLI guide](../reference.zh.md#分项审查实验性)

**Keep this opt-in for diagnosis.** On 12 fresh claims the one-question and six-question readers each matched 7 labels. Six questions reduced false supports from five to zero but lost three of five true supports and both correct contradictions. They took 43.0 seconds against 8.4 seconds on the same local service. Withholding more judgments can look like a safety improvement even when the model has stopped discriminating.

## The experiment

Give each reader the same proposed order, source and evidence position. Run the whole-order reader once. Ask the other reader six questions in separate calls with no previous answer in its context. Alternate which reader goes first by row. Both paths use the same local Qwen2.5 7B Instruct Q4_K_M weights (`845dbda0ea48`), 16,384-token context, temperature zero, 384-token output limit, 25-second call deadline, constrained JSON and full-document admission checks. No real work logs or remote inference were used. This measures the interpretation of supplied proposals, not extraction yield or improvement in actual tasks.

The final six-question reader expands just two event names into short descriptions A and B. It asks for a role, actions, objects, scope, ordering and possible exception. The proposed task range is withheld from the model and checked locally. The correction question asks who disputes a result. Other role questions treat a developer, assistant or imperative addressee as the acting agent. A single role cannot describe every multi-actor workflow.

| Question | Expected evidence and limits |
|---|---|
| Actor | Who performs the action or disputes the result? Watch for a recipient being treated as the author. |
| Action | Are both actions described, including any required pass or failure? Planning a check does not show its result. |
| Object | Are the intended file or check targets present? Generic text does not establish a Go file category. |
| Scope | Is this general guidance, a repair instruction or a narrower prerequisite? |
| Order | Is A earlier than B, later, explicitly forbidden or unclear? |
| Exception | Is there a relevant exception in the displayed context? `not_seen` applies only to the visible evidence. |

Only answers from the allowed vocabulary with an in-view evidence ID count. Affirmative answers must cite the selected ID. Other answers can point elsewhere. A reversal or express prohibition only counts as a contradiction when all other dimensions match and required context is available. Missing answers, malformed replies and unavailable calls are separate from semantic disagreement. The deterministic checker, opposite candidates and detected qualifiers remain visible. No result changes a reviewed rule.

## Iterations and denominators

The new sets were authored separately from implementation and prediction and checked for exact normalized source and anchor overlap with earlier examples. These are synthetic labels without independent human adjudication. We did not revise the labels. Each new set was evaluated only after freezing the corresponding question wording. Subsequent measurements of that set are regressions.

1. The [first 16](../examples/method-facts-holdout.json) all received `action=missing` when the model had to decode the entire vocabulary. Both readers scored 7/16. The split reader called all 16 insufficient. The first build did not yet include the additional missing-context check.
2. On [12 new cases](../examples/method-facts-transfer.json) the expanded A/B descriptions broke that pattern. The model nevertheless returned the equivalent of “other actor” for all 11 addressable cases. Both readers scored 4/12, with one unmapped position kept in the denominator. This led us to ask who acts rather than asking for agreement. We also recognized `editing` after the original boundary calculation, retaining stable positions.
3. The final [12 fresh cases](../examples/method-facts-check.json) were held apart from wording changes. Every row was addressable. The final checker returned two supports and ten insufficient judgments. It selected the assistant on every row and bug repair on ten. It failed to identify either explicit contradiction. The two earlier sets were not counted as fresh evidence for this version.

| Final implementation | Rows | Mapped | Whole correct | Split correct | Whole false supports | Split false supports | Split fully cited |
|---|---:|---:|---:|---:|---:|---:|---:|
| Fresh check | 12 | 12 | 7 | 7 | 5 | 0 | 12 |
| Transfer regression | 12 | 12 | 4 | 4 | 7 | 0 | 11 |
| First-set regression | 16 | 16 | 7 | 5 | 9 | 0 | 11 |
| Earlier passage check | 10 | 10 | 4 | 4 | 5 | 0 | 9 |
| Earlier passage transfer | 12 | 11 | 7 | 4 | 4 | 0 | 11 |

`Correct` counts exact supported, contradicted or insufficient labels. Invalid or unmapped cases earn no credit. A complete set of citations means six valid IDs, not six correct readings. The four regression groups contained **zero** split supports. They should not be used to claim reliable precision.

### A right answer for the wrong reason

In fresh cases 8–10, the test authors placed each decisive restriction on a separate line. The split reader matched all three overall labels, but every scope and exception answer pointed back to the main statement. **None of the three cited the actual limiting passage.** The result now exposes `uncited_qualifier_ids` for detected conditions and exceptions that neither question cites. This list can omit conditions missed by the parser and include unrelated qualifiers. The list helps a person locate the gap. It is not a new scoring rule.

### Real public source passages

We verified the fingerprints of [all 107 selected entries](2026-12-14-method-corpus.md). The existing safeguards admitted 41. We reused the same 23 candidate positions from the earlier numbered extraction instead of generating new proposals. These are not 23 independent tasks or labeled positives. The whole reader returned 22 usable citations, 20 supports, one contradiction, one insufficient result and one invalid response. The split reader produced all six citations for 21 rows, 21 insufficient judgments and two invalid results. It marked an action missing 19 times. Without human labels we cannot say how many errors this avoided.

| Input | Whole calls | Split calls | Whole seconds | Split seconds | Whole tokens | Split tokens |
|---|---:|---:|---:|---:|---:|---:|
| Fresh 12 | 12 | 72 | 8.40 | 43.04 | 5,221 | 17,414 |
| Fixed 23 public candidates | 23 | 138 | 24.70 | 133.49 | 19,576 | 90,709 |

Times measure sequential local calls and validation, excluding test setup. Tokens are gateway-reported input plus output. Caching, load and model choice can affect both. These are paired measurements, not a hardware benchmark.

## Reproduce

The [three repair proposals](../examples/facts-orders.json) refer to this [fictional Go note](../examples/facts-practice.md). A test edit followed by failure and a failure followed by a non-test edit are two claims. Their shared event name does not prove the same test failed, and a later passing check may be unrelated. Inspect `required_task_evidence` to see what each proposed pair would need from a task trace. The command reads only the supplied note and proposals.

```bash
e=docs/examples
go run ./cmd/collider loop method passages "$e/facts-practice.md" --revision demo-1 --proposal "$e/facts-orders.json"
go run ./cmd/collider loop method passages "$e/facts-practice.md" --revision demo-1 --proposal "$e/facts-orders.json" --critic-model "$critic" --constrained --facts
```

The first command needs no model. The second needs a trusted non-forwarding local OpenAI-compatible service with JSON Schema support. The model is not started by Collider. The opt-in tests below rerun the final procedure. Unset their switches for ordinary offline tests.

```bash
COLLIDER_FACTS_LABELED="$critic" go test ./internal/cli -run '^TestMethodFactLabeled$' -timeout 30m -count=1 -v
COLLIDER_FACTS_CORPUS="$critic" COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" \
  go test ./internal/cli -run '^TestMethodFactCorpus$' -timeout 30m -count=1 -v
```

| Frozen input or implementation | SHA-256 |
|---|---|
| First 16 | `a8b9f570eb5b4c3038627529616a0bc1fd1e2db0752eda2fc5857d99cbc5b0a1` |
| Transfer 12 | `09f5521ed578a0bb54285ae13096a69e208020f8286a2d2144f264115f3a7f54` |
| Final 12 | `61d2b81e79fdccab54379fa3beaf4486d5c2b939d2421cead816937b93a57f0e` |
| Final six-question reader | `6b17f7ed222c507403bfcd3a8177dd45154d9ac449de5ecdb687a6d075986acc` |

Next compare targeted follow-up questions on disagreements with the full six-call cost. Require an independently checked limiting quotation before crediting a correct conditional interpretation. Keep adoption and real-world outcome decisions under human review.
