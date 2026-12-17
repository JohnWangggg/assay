# What a quote can prove

14 December 2026 · Local v0.8 development experiment · [Six-pack source baseline](2026-12-14-method-corpus.md) · [Rule format](../METHODOLOGY_OBSERVATION.md)

**Keep interpretation under review.** On the final unseen set, the checker agreed with 9 of 16 labels. It recognized two of six supported orders. The extractor got two of the six event pairs, directions and scopes exactly right, but the checker could not support those two readings. No positive case passed both steps. No practice was approved or installed.

## Questions and evidence

A digest establishes which source was used. A quote establishes that a passage exists. `loop method check` now also reports `semantics.status` and `semantics.reason`. The checker looks for the proposed actions, an explicit order, a compatible task scope, negation and qualifications. It uses a bounded English and Chinese vocabulary, checks the quote line and limited adjacent context, and returns `insufficient` when the evidence is unclear. It can miss paraphrases or remote exceptions. Its result is an advisory reading, separate from the existing review declaration and from the task replay contract.

`loop method evaluate` uses one labeled proposition per row. Each independent authoring run received the vocabulary and schema without the implementation or predictions. The labels are synthetic and have not received independent human review. They assess the stated proposition, not every possible interpretation of the passage. All three sets are distinct under case folding, Unicode NFKC normalization and punctuation removal for both source and anchor. This does not exclude semantic similarities.

| Stage | Three-way agreement | True support / labeled support | False support / remaining rows |
|---|---:|---:|---:|
| [Development](../examples/method-evaluation.json), first run | 15/24 | 3/9 | 0/15 |
| [First holdout](../examples/method-holdout.json), first run | 8/16 | 2/6 | 1/10 |
| Development, final regression | 23/24 | 9/9 | 0/15 |
| First holdout, final regression | 16/16 | 6/6 | 0/10 |
| [New transfer set](../examples/method-transfer.json), frozen final checker | **9/16** | **2/6** | **0/10** |

The first holdout exposed a false positive on the phrase “don’t have to wait”. After correcting that interpretation and improving role and file distinctions, both earlier sets became regression tests. The last row is the only untouched test of that revision. Its six insufficient cases were correctly left unresolved. Four supported orders and three contradictions were also left unresolved. The remaining three cases were two true supports and one correctly identified contradiction. The perfect 2/2 precision on this sample says little about broader performance.

## Extraction is measured separately

The optional client used local Qwen2.5 7B Instruct Q4_K_M with temperature zero, 16,384 context tokens and a 384-token reply limit. No task logs or labels were sent. The extractor saw each source individually, then the ordinary draft validator required a verbatim anchor and a valid event tuple. The semantic checker separately examined the model's actual quote. The two counts can differ because the supplied and generated quotes can differ.

| First run by set | Calls | Empty object | Invalid | Drafts | Pair / directed / scope / exact on positives | Exact and supported |
|---|---:|---:|---:|---:|---|---:|
| Development | 24 | 3 | 3 | 18 | 4 / 4 / 7 / 3 of 9 | 0/9 |
| First holdout | 16 | 4 | 0 | 12 | 4 / 3 / 5 / 3 of 6 | 1/6 |
| Transfer | 16 | 6 | 1 | 9 | 2 / 2 / 4 / 2 of 6 | 0/6 |

No local call failed in these three runs. An empty object is an abstention. A response rejected by the draft validator is invalid. Client errors, including errors parsing the reply envelope, are reported as unavailable. Pair matching ignores order. Directed matching requires both action names in the specified order. Scope is checked independently. Exact requires both direction and scope. On non-positive examples the extractor repeated the rejected tuple 2, 3 and 0 times respectively. Alternative proposals for those rows have no gold label, so are left unscored. Results depend on the local model and service.

## Source review and community comparison

The opt-in test verified the selected 107-entry snapshot. We reconstructed 19 past problem cases using their pack, file, full anchor line, direction and scope. The previous experiment did not retain the exact model-supplied substrings. All 19 were classified as insufficient. This is a targeted negative regression, not evidence that the checker understands all documents.

We also reconstructed the seven narrower review proposals from the previous source review. Four were set aside for scope mismatch and three for qualified context. **Zero were eligible to compare.** That leaves actual cross-community agreement unknown. These single-line proxies cannot preserve all the surrounding conditions that made the longer passages worth reviewing.

The [five fictional inputs](../reference.en.md#source-semantics-and-community-comparison) exercise an independent comparison path. Four supported readings make six cross-community pairs, comprising one overlap, two possible conflicts and three scope differences. The release-specific statement is excluded. No pair establishes independent authorship, a defect in the current workflow or a reason to adopt a rule. The community label is supplied by the caller. The same source bytes under different labels are rejected. Among supported readings, repeated source, scope and direction count once even across revisions. Different documents in the same community cannot provide a cross-community pair.

## Reproduction

Run these commands from the development checkout. The default benchmark is deterministic. The optional model run needs an explicitly named, trusted loopback service that does not forward prompts.

```bash
for suite in evaluation holdout transfer; do
  go run ./cmd/collider loop method evaluate "docs/examples/method-$suite.json"
done
go run ./cmd/collider loop method evaluate docs/examples/method-transfer.json --local-model "$gateway"
COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" go test ./internal/cli -run '^TestMethodCorpusHistory$' -count=1 -v
```

The first two first-run scores are historical measurements from development. Present code reproduces their final regression scores. SHA-256 fingerprints of the inputs are listed below.

| Artifact | SHA-256 |
|---|---|
| Development | `8ab0033594a3910944287a2ad54f249e4463945c2bfab92f2cb76082ab1bf161` |
| First holdout | `5ae791d4b93393a73f3b529a456ce38d54c0a4a331a4f014260ee131820f7a96` |
| Transfer | `736e9f7904e74085f30a39d747bdf5ad2dfff943b1bd6d01d14e55606532e915` |
| Frozen semantic checker | `e732aaff07a6be5ae8eb755c95f012441f97ba8647b31751e1897f6509bf6a8f` |

**Next decision.** Keep comparison exploratory. Ask reviewers to label independently sourced passages with explicit conditions and counterexamples. Test on a new set after any further change. Do not select rules based on the number of sources that appear to agree.
