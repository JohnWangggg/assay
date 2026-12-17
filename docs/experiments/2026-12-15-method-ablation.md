# Which routing decisions earn their place?

15 December 2026 · From `d4e7e6c` · [Previous scope study](2026-12-14-method-scope.md) · [External comparisons](2026-12-14-method-neighbors.md) · [Offline CLI](../reference.en.md#offline-scope-ablation)

**Keep the four routing rules in the optional scope reader.** On 24 new synthetic documents, excluding unrelated sections preserved two additional unaffected recommendations. Flagging vague references held three additional ambiguous proposals for review. Only one of twelve genuinely applicable qualifications received a correct answer with its actual citation. On the 23 fixed public-source proposals, none of the four omissions changed a verdict. Evidence coverage still limits the value of routing.

## Comparison design

[SkillOpt-Sleep's single-edit replay](https://github.com/microsoft/SkillOpt/blob/002710aaaaa7ba86391c615ea4d40b06b45c551a/docs/sleep/README.md#L38-L47) suggested a test. For each row, hold the source bytes, anchor, event order, admissibility screen and first reading fixed. Remove one routing rule per run. No omission is available in the normal review command.

| Omitted rule | Exact change |
|---|---|
| `reference` | Do not resolve a named section reference. Fall back to hierarchy. |
| `inheritance` | Separate ancestor limits and inherited exception sections. Keep explicit references and general rules. |
| `ambiguity` | Disable the explicit vague-reference decision. Duplicate heading protection and other safeguards remain. |
| `isolation` | Treat graph edges otherwise classified as separate as local candidates for inspection. |

The offline command scores the edge to the annotated physical line. A label of `applies` expects `local`, `separate` expects `separate`, and `unknown` expects `unresolved`. It leaves missing or unmapped evidence in the denominator. `changed_rows` records changes in classification, even where neither answer matches. Inspect `full_gains` and `full_losses` separately. The categories have different numbers of relevant cases. Their scores do not establish a general ranking of importance or measure interactions between rules.

The optional paired test uses the same local Qwen2.5 7B Instruct Q4_K_M weights (`845dbda0ea48`), 16,384 context tokens, zero temperature, a 384-token output ceiling and 25 seconds per call. One initial reading is shared across the five arms. Each may ask one question. The order rotates by row. Every arm includes the shared reading in reported calls and tokens. Do not sum the columns to estimate actual service use. The model never sees the gold label or its line number as an answer key. Labels are synthetic and have not had independent human adjudication.

## New set, first run

The [24 new documents](../examples/method-scope-ablation.json) were authored without access to previous answers, source code or fixtures. None of their normalized whole texts or anchors matched the earlier 286 examples. SHA-256 `418cdbe08ae16a2a97e67170c46a2d702791ef26e004034f50d4f4ae3b08dc1c`. The set has four cases of each of six relation types, split equally across English and Chinese. We did not tune on this set.

| Policy | Links /24 | Verified limits /12 | Unaffected supports /8 | Ambiguous held /4 | Unrelated questions | Context gaps | Calls | Tokens |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Full | 18 | 1 | 7 | 3 | 0 | 6 | 36 | 13,395 |
| Omit reference | 14 | 1 | 7 | 3 | 0 | 4 | 36 | 13,303 |
| Omit inheritance | 15 | 0 | 7 | 3 | 0 | 4 | 37 | 13,558 |
| Omit ambiguity | 15 | 1 | 7 | 0 | 0 | 4 | 39 | 14,030 |
| Omit isolation | 13 | 1 | 5 | 3 | 2 | 9 | 35 | 13,251 |

A verified limit requires an actual follow-up, a valid `conditional` or `present` answer, an insufficient verdict and the exact marked line. An unrelated question targets a line marked separate. Neither arm needed to issue a wrong adverse citation for that question to waste effort. On this new set no arm applied an unrelated clause through a verified citation. Holding an ambiguous row means reporting insufficient evidence. That can happen because the context is incomplete. It does not prove the model understood the ambiguity.

Removing named references lost four graph matches but did not change the number of verified limits. Removing isolation reduced calls by one while increasing context gaps by three. Fewer calls alone would reward a reader for stopping before it could ask useful questions.

## All labeled rows, including regressions

These totals combine the new 24 with the previous [development](../examples/method-scope-check.json), [transfer](../examples/method-scope-transfer.json) and [holdout](../examples/method-scope-holdout.json) groups. Transfer row 10 remains unmapped. This is descriptive regression coverage, not a fresh accuracy estimate.

| Policy | Links /96 | Verified /48 | Unaffected supports /32 | Ambiguous held /16 | Unrelated questions | Wrong adverse citations | Failures | Gaps | Calls | Tokens |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Full | 85 | 11 | 26 | 14 | 0 | 0 | 2 | 17 | 150 | 55,370 |
| Omit reference | 69 | 9 | 26 | 14 | 0 | 0 | 2 | 11 | 152 | 55,436 |
| Omit inheritance | 72 | 6 | 26 | 14 | 0 | 0 | 1 | 11 | 154 | 55,927 |
| Omit ambiguity | 71 | 11 | 26 | 1 | 0 | 0 | 2 | 13 | 162 | 57,903 |
| Omit isolation | 58 | 11 | 14 | 15 | 13 | 2 | 5 | 32 | 143 | 54,354 |

Failures include invalid or unavailable opinions and unresolved follow-ups. A retained first opinion can still carry an unresolved flag. The full graph scored 27 more correct links than the no-isolation arm even though 28 classifications changed. Earlier holdout row 22 changed from one incorrect answer to another. Contributions are conditional on the other rules remaining present. The numbers cannot be added as independent causal effects.

## Four public gaps, three source documents

The [six-pack fingerprint test](2026-12-14-method-corpus.md) checked 107 entries and admitted 41. In each arm the 23 fixed proposals produced 21 context gaps, one other insufficient reading and one invalid result. All five had zero supports and zero follow-ups. Each arm accounts for the same 23 first calls and 19,576 tokens. This test supplies no public gold labels. None of the four omissions resolved the evidence bottleneck.

The rows below are 1-based proposal positions in `fixedCitationRows`. The table records a source inspection, without declaring that an exception applies. Candidate rows 7 and 8 come from the same document. They are not independent observations of a recurring problem.

| Row | Public skill and anchor line | First blocking reason | Source inspection |
|---|---|---|---|
| 2 | `web-artifacts-builder` 43 | `outside_window` | Line 14 is a real optional testing step outside the window. A file-edit instruction does not by itself establish the proposed Go edit and completion sequence. Front matter at line 3 is another cue. |
| 7, 8 | `pr` 160 and 164 | `unindexed_cue` | Line 3 describes when to use the skill. Lines 28, 32, 47, 66 and 137 are fenced templates or examples. They do not independently establish which check ran before a completion claim. |
| 12 | `diagnosing-superpowers` 116 | `unindexed_cue` | The only excluded cue is the description at line 3. The anchor discusses missing user input. It does not independently establish a passing software check before completion. |

The three unindexed cases share a front-matter cue. Only two also have fenced cues. No quote or indentation cue appeared in these four cases. We tested quotation, indentation, CRLF, nested fence lengths and an open fence with synthetic input. File metadata may carry meaningful scope, and fenced examples can describe important counterexamples. The current reader keeps all holds. Inspect `scope_graph.omitted_cues` for region and physical line number. Those entries have no passage IDs, cannot serve as evidence and never send the omitted text to the model.

## Reproduce

```bash
go run ./cmd/collider loop method ablate docs/examples/method-scope-ablation.json
go test ./internal/cli -run '^Test(Ablate.*|ScopeOmission.*)$' -count=1
COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" \
  go test ./internal/cli -run '^TestScopeGapLocations$' -count=1 -v
COLLIDER_ABLATION_LABELED="$critic" go test ./internal/cli \
  -run '^TestScopeAblationLive$' -timeout 32m -count=1 -v
COLLIDER_ABLATION_CORPUS="$critic" COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" \
  go test ./internal/cli -run '^TestScopeAblationPublic$' -timeout 10m -count=1 -v
```

The first two commands are offline. The third requires the pinned local public cache. The last two require the name of an explicitly configured trusted, non-forwarding local gateway with constrained JSON support. No private task logs were used. No rule was installed or approved.

**Next decision.** Before experimenting with weaker holds, have a reviewer independently mark whether each proposed event pair is stated at all, and whether each omitted cue is about invoking the skill, an example, or a real condition on that pair. Keep an explicit insufficient-evidence option. Test cue classification against human labels before changing which passages a reader can see. Actual rework savings require a separately consented field trial.
