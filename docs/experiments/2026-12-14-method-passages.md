# Can a small local model cite passages reliably?

14 December 2026 · Development experiment based on `70fee17` · [Previous critic study](2026-12-14-method-critic.md) · [Source inventory](2026-12-14-method-corpus.md)

**Use the new view to locate evidence and disagreements. Keep the existing review decision with a person.** With the same 23 candidate orders, constrained generation made 22 citations usable. A second prompt kept that count but changed the critic's support count from zero to twenty. A valid reference tells a reviewer where to look. It does not validate the interpretation.

## Design

All runs used the same local Qwen2.5 7B Instruct Q4_K_M installation (`845dbda0ea48`), a 16,384-token context, temperature zero, a 384-token output limit and a 25-second deadline per logical model call. Extraction and review used separate requests to the same model. No private work logs, remote inference, installation or intervention were involved. The same six local pack fingerprints matched the earlier 107-entry selection. The full-document safety gate admitted 41 entries and withheld 66 before segmentation.

We compared four procedures. Only the first two numbered variants use the same wording. Only the comparison on the fixed 23 positions isolates output constraints on the same candidates. Document-level runs can produce different candidates, so their citation rates alone cannot establish an improvement in meaning.

| Procedure | Documents with candidates / 41 | Multiple candidates | Candidates | Usable critic citations | Joint support |
|---|---:|---:|---:|---:|---:|
| Whole document, verbatim quote | 6 | 0 | 6 | 1 | 0 |
| A. Numbered, ordinary JSON | 13 | 10 | 23 | 0 | 0 |
| B. Same instructions, constrained JSON | 24 | 0 | 24 | 23 | 0 |
| C. Revised instructions, constrained JSON | 10 | 7 | 19 | 18 | 0 |

The directory contained 3,021 units, including headings and qualifications. The selector nominated 205 target positions across 35 documents. Six documents had no target under these limits. The other document counts were 3 empty and 19 refused or failed in A, 3 and 8 in B, and 14 and 11 in C. A refused batch cannot be read as a deliberate abstention. The old single-draft path had 19 abstentions and 16 invalid responses. Counting outputs as distinct practices would reward repetition.

A returned 22 invalid critic responses and one failed call. B returned 21 insufficient judgments, two contradictions and one invalid response. Of its 24 proposals, 22 matched the single example event pair in the extraction prompt. C removed that example and clarified order and reasons in the critic prompt. It produced 17 supports, one insufficient judgment and one invalid response. The deterministic check withheld support for all 19. There are no human gold labels for these generated candidates. Keep all such disagreements visible.

## Matched comparisons

**23 fixed proposals.** Take every source position and tuple from A, reconstruct its original first-line anchor against the verified snapshot, and change only the review path. A's ordinary JSON gave 0/23 usable citations. B gave 22/23, consisting of 19 insufficient and three contradictory judgments. C again gave 22/23, with 20 supportive, one insufficient and one contradictory judgment. Each constrained run had one unusable response. These are repeated readings of the same material, not 69 independent recommendations.

**Six older proposals.** Reconstruct the scope and order at the six original single-draft lines. Two are context-only units and three lack an eligible opening line. One is eligible for numbered review. The old reader returned one citation on a different row. B and C each returned one usable citation out of the original six. The other five stayed in the denominator. This comparison cannot demonstrate improved coverage of the old claims. The fixed tests use the complete source line because the previous log did not retain exact model substrings.

**Independent synthetic labels.** The [12 new bilingual documents](../examples/method-passage-transfer.json) include four conditions outside the quoted paragraph. We also replayed 36 older regression rows. After trying C, we evaluated [10 separately authored documents](../examples/method-passage-check.json) once with the frozen instructions. Source and anchor strings had no normalized exact overlap with earlier sets. Labels were generated independently of the implementation and predictions and have not been adjudicated by a human. A valid citation requires an accepted verdict and a reference to an eligible displayed unit. A correct verdict requires an exact three-way match with the label. Invalid, unmapped and unavailable rows stay in the total.

| Set and reader | Cited | Correct | True supports | False supports | Conditional rows correct |
|---|---:|---:|---:|---:|---:|
| 12 new, verbatim | 12 | 7 | 5 | 4 | 1/4 |
| 12 new, A | 0 | 0 | 0 | 0 | 0/4 |
| 12 new, B | 9 | 4 | 0 | 0 | 4/4 |
| 12 reused, C | 11 | 7 | 5 | 4 | 1/4 |
| 36 earlier rows, verbatim | 34 | 16 | 12 | 8 | 0/7 |
| 36 earlier rows, C | 24 | 15 | 12 | 9 | 2/7 |
| 10 fresh, verbatim | 8 | 3 | 2 | 5 | 0/3 |
| 10 fresh, C | 10 | 4 | 3 | 5 | 1/3 |

On the final ten, the three-way score moved from 3/10 to 4/10. Both readers incorrectly supported five proposals. Only one of four true positives survived strict agreement with the local checker in each arm. Matching an evidence ID does not prove the critic selected the decisive exception. This small paired result does not establish broad accuracy, adoption or a change in rework.

## Inspect a disagreement offline

```bash
e=docs/examples
go run ./cmd/collider loop method passages "$e/passage-practices.md" --revision demo-1
go run ./cmd/collider loop method passages "$e/passage-practices.md" --revision demo-1 --proposal "$e/passage-orders.json"
```

The [handbook](../examples/passage-practices.md) and [three explicit proposals](../examples/passage-orders.json) bind to identical bytes. Proposals 1 and 3 point to units 3 and 7 and have reversed event orders. Unit 6 restricts the preview. Unit 8 excludes public releases. Both proposals are retained with `conflict` and reciprocal `opposes_candidates` indices. These indices refer to candidate positions, not source IDs. The critic's validated `critic_evidence_id` maps to `critic.evidence_line`. Empty arrays and invalid evidence IDs may be absent. In a live constrained run the model extracted only two candidates by itself and omitted the preview rule. The successful three-candidate demonstration used the offline proposal file.

## Reproduction and limits

Set the gateway names to explicitly trusted, non-forwarding local endpoints. Choose a dedicated configuration via `MEMORY_COLLIDER_HOME` if necessary. The tests never start a model. They skip unless explicitly enabled. The old full-document test and new tests use the same pinned corpus.

```bash
export COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched"
COLLIDER_METHOD_EXTRACTOR="$extractor" COLLIDER_METHOD_CRITIC="$critic" \
  go test ./internal/cli -run '^TestMethodPairedCorpus$' -timeout 15m -count=1 -v
COLLIDER_PASSAGE_EXTRACTOR="$extractor" COLLIDER_PASSAGE_CRITIC="$critic" \
COLLIDER_PASSAGE_CITATIONS="$critic" COLLIDER_PASSAGE_FIXED="$critic" \
COLLIDER_PASSAGE_LABELED="$critic" COLLIDER_PASSAGE_CONSTRAINED=1 \
  go test ./internal/cli -run '^TestPassage(Corpus|FixedCitations|FixedDrafts|LabeledPairs)$' -timeout 35m -count=1 -v
```

The checked-in instructions are C. Unset `COLLIDER_PASSAGE_CONSTRAINED` for ordinary JSON with the current instructions. A and B were development runs with earlier wording. Results can change by gateway, model and decoding. The source fingerprint covers all bytes including line endings. Candidate IDs are deterministic for a given document, revision and parser. Re-index changed sources and check the ID and line mapping before reusing a proposal.

The Markdown reader is deliberately limited. It recognizes ordinary headings, list items, conditions, exceptions and paragraphs. A rule split across lines, a nested list, an indented step or an example inside a code fence may never become a primary target. Only the first line can anchor an order. Cues in other sections can conservatively withhold agreement even when unrelated. Filtering, context budgets, model output validation and interpretation each lose different evidence. Review the original source and skipped positions before drawing a conclusion.
