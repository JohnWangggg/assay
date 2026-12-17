# When is one more question worth asking?

14 December 2026 · Development experiment from `360de37` · [Six-question baseline](2026-12-14-method-facts.md) · [CLI guide](../reference.en.md#optional-targeted-follow-up)

**Keep the feature optional.** On the final 20 synthetic cases, one extra question corrected one false support and retained six true supports. It found the decisive line on just one of six conditional claims. The paired review took 1.64 times the initial reading's time and 1.40 times its tokens. One retained positive had an unresolved follow-up. A person still needs to inspect it.

## What the comparison measures

The unit is an existing proposal with a scope, two events and a source position. Both arms share the exact same first constrained reading. The second arm pays for that reading, deterministic routing, an optional follow-up and validation. No second sampling of the first answer can affect the comparison. Extraction, directory building, fixture loading and model startup are outside both timed intervals. Calls, input plus output tokens and elapsed time are reported independently. A ratio of totals is a ratio of per-proposal averages because both arms use the same proposals. The target was to stay at or below 2× on all three, reduce false support and preserve as many true supports as possible. There was no preset tolerance for lost recall.

The local gateway ran Qwen2.5 7B Instruct Q4_K_M (`845dbda0ea48`), 16,384 context tokens, temperature zero, at most 384 reply tokens, and a 25-second deadline per request. Model startup was warmed with the fictional repair note. Application retries and repair calls were disabled for the two measured steps. A separate optional extraction call retains its own policy. A shared model can repeat the same error. This procedure measures source interpretation without accessing private work logs or changing any installed practice.

## How a follow-up works

1. Keep the initial reading under `critic`. Reject unbound source bytes, unknown positions and malformed evidence. A missing piece of required context or conflicting explicit order can make the result insufficient before another call.
2. Look for a separate exception, condition, inline continuation, task-range mismatch, disputed order, actor, object or ambiguous action. Select at most one concern. For a separate restriction, present the proposed instruction, the possible limiting passage and visible headings. The response can cite either of the two positions. It must cite the limiting passage itself to claim that restriction. A topic heading alone cannot establish the restriction.
3. Compare `adaptive.focus_id` with `adaptive.evidence_id`. The former comes from the selector. The latter is the validated follow-up reference. A reference to the wrong line, a timeout or a failed follow-up leaves the first opinion in place with `unresolved` set. Neither `unknown` evidence nor a technical failure proves a claim false. Missing context, conflicting recommendations and non-supporting answers never promote a candidate. Check `conflict` and `critic.joint` separately. Neither reading grants approval.

## First attempts

The [first 20 cases](../examples/method-adaptive-holdout.json) were authored separately from the implementation. Initial false supports went from 8 to 2, true supports from 7 to 6 and correct labels from 9 to 10. Two additional results became invalid. No conditional claim had both a correct label and the right limiting reference. One regression group took 2.04× baseline time. Those results motivated a narrower question on whether another passage actually limits the instruction.

On the [next 20](../examples/method-adaptive-transfer.json), version two gave 7/20 correct in both arms, dropping false supports from 11 to 4 and true supports from 7 to 5. Five follow-ups failed evidence validation. Counting withheld answers as corrections would have overstated the improvement. Two of six conditions were correctly cited. One normalized anchor, row 18, overlapped an earlier anchor, although its full document was distinct. Excluding that row gives 7/19 correct in both arms, 10 to 3 false supports and 7 to 5 true supports. The checked-in version retains the initial opinion on follow-up failure. It also avoids asking about a Go file subtype when that filename is explicit.

## Frozen check

The [final 20](../examples/method-adaptive-check.json) have no exact normalized source or anchor overlap with the preceding 194 samples. These are independently generated **synthetic** labels without human adjudication. Each new set includes 8 positives, 3 negatives, 6 conditional cases with separate limiting lines and 3 unobservable claims. The `decisive_line` field counts physical lines from 1, including blank lines. It never enters the request. Credit for a condition requires both the expected label and the marked line. Selecting a suspected location without a verified citation earns no such credit.

| Final 20 | One reading | Targeted review |
|---|---:|---:|
| Exact three-way labels | 7 | 8 |
| True supports out of 8 | 6 | 6 |
| False supports out of 12 | 9 | 8 |
| Correctly cited restrictions out of 6 | 0 | 1 |
| Calls | 20 | 35 |
| Tokens | 9,054 | 12,666 |
| Seconds | 13.11 | 21.52 |

The one corrected error was row 9. A procedure for editing dialogue and passing subtitle checks applied only to stereo radio plays. The follow-up cited line 3, the limiting sentence, instead of line 6, the main instruction. Row 4 retained the original positive opinion after an unverified citation. If a reviewer sets that unresolved case aside, five of eight positives remain. Row 19 was invalid at the first call in both arms. The unrelated restrictions on paper copies and rehearsal copies in rows 7 and 14 did not change either verdict. Row 7 was already a missed positive and stayed missed.

## Regressions and cost

The remaining 102 labeled cases are regression material for the final build. One older position could not be addressed and stayed in the denominator. Technical failures do not receive credit as correct abstentions. Original verdicts retained after follow-up failure are counted as they stand. The results below pair the single and final readings in that order.

| Group | Rows | True supports | False supports | Correct | Calls | Tokens | Seconds |
|---|---:|---:|---:|---:|---:|---:|---:|
| Adaptive transfer | 20 | 7 / 7 | 11 / 8 | 7 / 9 | 20 / 36 | 8664 / 12402 | 13.08 / 22.36 |
| Adaptive holdout | 20 | 7 / 7 | 8 / 1 | 9 / 14 | 20 / 34 | 8250 / 11318 | 12.08 / 19.69 |
| Facts check | 12 | 5 / 5 | 5 / 3 | 7 / 8 | 12 / 20 | 5221 / 7115 | 8.60 / 13.40 |
| Facts transfer | 12 | 4 / 3 | 7 / 4 | 4 / 4 | 12 / 22 | 5198 / 7591 | 8.17 / 14.12 |
| Facts holdout | 16 | 6 / 5 | 9 / 6 | 7 / 9 | 16 / 31 | 7016 / 10491 | 7.89 / 15.63 |
| Passage check | 10 | 3 / 3 | 5 / 2 | 4 / 6 | 10 / 19 | 4379 / 6531 | 5.61 / 10.40 |
| Passage transfer | 12 | 5 / 5 | 4 / 3 | 7 / 8 | 11 / 19 | 5316 / 7366 | 8.38 / 12.85 |
| All regressions | 102 | 37 / 35 | 49 / 27 | 45 / 58 | 101 / 181 | 44044 / 62814 | 63.81 / 108.44 |
| With final check | 122 | 43 / 41 | 58 / 35 | 52 / 66 | 121 / 216 | 53098 / 75480 | 76.93 / 129.96 |

Across all labeled rows the adaptive arm used 1.79× calls, 1.42× tokens and 1.69× time. The highest group mean time ratio was 1.98×. The 95 follow-ups included 13 unresolved results. Of 49 positives the first reader found 43 and the adaptive reader retained 41. These totals include reused data and are descriptive. Elapsed time can vary with load. Only the review request count has a hard ceiling.

## What happened on real public sources?

The [pinned inventory](2026-12-14-method-corpus.md) verified 107 entries with 41 admitted. We used the 23 frozen candidate positions from the [passage study](2026-12-14-method-passages.md). These have no gold labels. First and adaptive review took 23 / 27 calls, 19,576 / 20,692 tokens and 21.75 / 24.60 seconds. Of 20 initial supports, 16 were withheld because required context was missing. The four actual follow-ups kept their initial supports. A second attribution run reproduced those counts. One initial contradiction also had a context gap, one case remained insufficient and one was invalid. None of the 16 withdrawals can be credited to improved model reasoning.

In the [repair example](../examples/facts-practice.md), the same documentation exception was applied to all three proposals. The selector can miss which section a caveat governs. Before increasing automatic use, compare an explicit section-aware check against human-marked applicability, including off-topic exceptions and omitted context. This experiment cannot establish effects on adoption or rework.

## Reproduce the final build

Set `critic` to a trusted non-forwarding local gateway name with JSON Schema support. Standard tests skip live inference. The opt-in tests below keep labels and source references out of the prompts. The first two prompt variants were exploratory.

```bash
e=docs/examples
go run ./cmd/collider loop method passages "$e/facts-practice.md" --revision demo-1 --proposal "$e/facts-orders.json" --critic-model "$critic" --constrained --adaptive
COLLIDER_ADAPTIVE_LABELED="$critic" go test ./internal/cli -run '^TestAdaptiveLabeled$' -count=1 -timeout 20m -v
COLLIDER_ADAPTIVE_CORPUS="$critic" COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" \
  go test ./internal/cli -run '^TestAdaptiveCorpus$' -count=1 -timeout 10m -v
```

| Frozen material | SHA-256 |
|---|---|
| First 20 | `e156120f6545191d8b3913c1e2d7e59a6b36608f9746b93faa93ded98a7b5f3c` |
| Transfer 20 | `839fde8f36d3bf86625e6665fb44967f3ad3ba4a4d12144e1d9b631eaf230d00` |
| Final 20 | `2a8417b3405a349ab25eb8751c71bde1011b753fbb6371f99289b35c05b2b150` |
| Final adaptive reader | `7b44b146fb4d0a3860eb30d8c37efde7c6e9e302a1b570c1c163f588f159620a` |
