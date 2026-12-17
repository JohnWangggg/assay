# Five context conditions · frozen design

16 December 2026 · Base `1e4839e` · [Cases](../../internal/cli/loop_transfer_cases_test.go) · [Local runner](../../internal/cli/loop_transfer_test.go)

## Question

On a fixed local Qwen2.5 7B model, how often does a short rule or a summary of previously verified events recover the right next decision compared with the complete external skill? Check the baseline, a reset control, context cost and regressions. This exercise measures recognition given four choices. It cannot show that a system performs the work, persists learning across sessions, reduces real defects or saves total development time.

## Before inference

Use 24 authored situations in two families. Each contains four ordinary tasks, four exceptions or scope boundaries and four new-domain transfers, including one Chinese transfer. The two passes change positions on every item. Correct positions occur equally often. The correct answer occupies each character-length rank six times across questions. The earliest draft had 19 longest correct choices and was rebalanced before inference. Freeze the keys, exact context strings, ordering, source digests and scoring before reading any task predictions. No tuning on these labels.

- A passes the task without reference material before B in each block.
- B passes the entire matching Superpowers file, including front matter, after a digest and safety check. The two source files are `test-driven-development` and `verification-before-completion` from the local pinned corpus.
- C passes a manually condensed rule from the corresponding file.
- D repeats A byte for byte in a new request after B. It controls repeatability when the conversation history is absent. No model update or durable learning is assumed.
- E passes a hand-written summary of [the pagination repair](2026-12-15-alma-pages.md), [the dense input follow-up](2026-12-16-independent-practice.md) or [verification receipts](2026-12-16-alma-receipts.md) and the [mixed exit example](2026-12-16-skill-evidence.md). These summaries describe outcomes and a takeaway, without private records.

One neutral warm-up is excluded. Each call has only the common system instruction and one user prompt. Use a fixed local endpoint, no tools, redirects or proxies, Ollama 0.40.22, the pinned Q4_K_M digest, temperature 0, seed 38, 16,384 context tokens, an eight-token cap and a letter-only JSON schema. No task-level retries or selection of the better pass. A transport or usage failure invalidates a complete run. Count invalid or truncated choices as errors. Record only synthetic IDs, condition, key, choice, turn, input/output token counts and elapsed milliseconds. The 240 calls share a warm process. Prefix caching, scheduling, unequal prompt sizes and the A-before-B-before-D order can affect latency.

## Scoring

Primary measure is the number of cases correct in **both** positions out of 24, including the three strata separately. Count ordinary and exception misses. Report raw correct decisions out of 48 per condition, position sensitivity, paired recoveries and new errors against A and B, A/D disagreements, input tokens from the runtime and wall-clock median and 95th percentile. The two passes are paired perturbations, not independent samples. Report total input reduction relative to B and added input above A separately. No population inference or equivalence margin. A net gain that hides a new exception failure is insufficient for default replacement. Keep existing defaults unchanged during the study.
