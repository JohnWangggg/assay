# Can a recorded check support a completion report?

16 December 2026 · Baseline `2a93026` · Read-only replay · [中文参考](../reference.zh.md) · [English reference](../reference.en.md)

## Reproduce

Use the [in-memory page producer](2026-12-15-alma-pages.md) for one authorized thread. Replace the command after the pipe with the following invocation.

```bash
collider loop observe --source alma --episodes --thread "$ID" \
  --workspace "$WORKSPACE" --project "$PROJECT" \
  --review-receipts --json -
```

Add `--include-archived` only to inspect eligible original records in the validated compacted prefix. The two sections have separate task and job state. Summary text supplies no evidence. Existing input, paging, compaction and path restrictions still apply. The observer reads the provided input without executing recorded commands or retrieving more records.

For a fictional positive example and controls, run `go test ./internal/cli -run '^TestAlmaReceipt' -count=1`. The first test on the baseline failed with exit 2 because the new review option did not exist. A separate replay checked whether the original strict report changed. The fictional positive yields one linked lead and zero strict verifications.

## How to read the output

- `starts` counts recognized project checks, including foreground commands. `paired` counts background starts with an associated terminal record. An acceptable exit, complete streams and exactly one standalone `check: all gates passed` marker are required for `passed`. `failed` records a nonzero command exit. `unknown` covers incomplete, conflicting or missing results. These three outcomes sum to `starts`.
- The grammar covers `make check` and a limited set of surrounding commands. A relative `cd` requires an explicit workspace. A filtered pipeline requires `pipefail`. Raw shell text, arbitrary pipelines and other test runners are outside this review. `filtered` means only a filtered command result was visible. `tree_matched` compares a recorded expected tree with the final output of that command. Subsequent commits require separate confirmation.
- `claims` counts the first recognized completion lead within each task. The heading detector checks the opening and the next nonempty line for qualifications. Later caveats can be missed. `unscoped_claims` counts additional leads lacking a reliable request. A brief approval following a claim or a multi-paragraph reply of at least 512 bytes cannot supply a fresh task by itself.
- `linked` requires a prior positive check in the same task with no observed intervening change or unresolved activity since launch. `blocked_claims` flags those barriers. `edit_kind` classifies the last identified project edit at `barrier`. Its extension says nothing about other files or the impact on correctness.
- Each section shows up to 20 items, with one-based message and part locations. Totals cover the entire section even if `truncated` is true. No raw path, job ID, command, tool output or claim text is included in the review. The strict observation, learning decisions and ordinary-work baseline stay separate.

## What the replay established

An authorized 168-message snapshot contained 137 compacted messages. The active section had seven successful background checks. Three completion leads had task context. All three had a Markdown edit after launch. Another four leads lacked a clear task. None qualified for automatic linkage. One command also had matching recorded tree evidence. Check success alone cannot establish what a later delivery contained.

The separate archived section found 22 recognized starts, 18 paired results, 17 passes, one nonzero exit and four unknowns. It found eight scoped and eight unscoped leads. No archived lead qualified for linkage. The detail list reached its cap. These are counts of recorded events in one snapshot. They provide no estimate of personal performance, time saved or defect reduction.
