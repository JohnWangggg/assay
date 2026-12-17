# Did the practice change?

15 December 2026 · Development baseline `a9c4f76` · [中文参数](../reference.zh.md#collider-learn) · [English flags](../reference.en.md#collider-learn)

## Read a fictional comparison

```bash
go run ./cmd/collider learn --verify --lang zh --details
go run ./cmd/collider learn --verify --json
```

Two of three later tasks show a question, answer and implementation in that order. Only one shows the requested local lookup before asking. The other lookup came too late. One task has insufficient records. Two recorded durations sum to eight extra minutes and one exceeds the five-minute budget. Neither a general change in behavior nor a benefit can be established.

## Test-first evidence

Start with the original baseline-only test-first sheet. Its final day must precede the decision's UTC date. In each eligible follow-up row replace manual entries and lookup fields with `source` (`omp` or `claude-code`), `log_sha256` of the exact file, `submitted_at` for the first submission and `rework` (`yes`, `no`, `pending` or `missing`). Supply `--project` with the exact non-root absolute directory. Repeat `--log` in the order of in-window eligible rows with a digest, up to 64 files and 32 MiB total. Omit both source and digest if the order is unknown.

The tool checks session identity, project and the original request timestamp against `at`. It rejects duplicate session keys and conflicting digests. OMP follows the active branch. Matching requires an observed failure, edit and successful check. An edit followed by a passing check without a prior observed failure counts as the reverse. Missing times, ambiguous sequences and actions outside the window prevent a positive match. A reviewer must still establish the defect identity, completeness, project-to-track mapping and comparability of tasks.

A direction requires the original sample minimum in both cohorts, known eligibility and order, and exposure on all later tasks. The test-first baseline must have known zero exposure. An interrupted trial cannot establish a change. The rework comparison additionally requires a completed trial, mature outcomes for every eligible task and complete later costs. Follow-up runs from first submission in UTC. Missing results contribute to the upper bound. The threshold requires increased order matching, the predeclared reduction, no negative feedback and no budget overruns. Journal costs and observed task costs stay separate to avoid counting the same task twice. These descriptive checks confer no permission to install a rule.

## Compare one local decision

Use `collider learn --track demo-clarify --history --json` to locate a `try` or `modify` event. Use the original source arguments, revision, profile, evidence file and alias. Verification reads only explicitly named inputs and the selected journal. It adds no events and never applies a change. Leave the baseline untouched. See the [practice journal walkthrough](2026-12-15-learn-decisions.md).

```bash
e=docs/examples
collider learn "$e/observability-guide.md" --line 5 --revision demo-1 \
  --profile "$e/learn-trial-profile.json" --evidence "$e/learn-trial-receipts.json" \
  --track demo-clarify --verify --observations follow-up.json --details
```

The following sheet illustrates a `modify` decision with `change-order`. Replace the placeholders and dates with the actual history and observations. Copy `tracking.id`, the selected event's `snapshot.version`, its one-based number and exact `at`. Set `as_of` to the last review instant, after the decision and no later than now.

```json
{
  "version": "v1",
  "track_id": "TRACK_DIGEST",
  "review_version": "REVIEW_DIGEST",
  "event": 1,
  "started_at": "2026-12-01T00:00:00Z",
  "as_of": "2026-12-13T00:00:00Z",
  "tasks": [{
    "id": "third", "at": "2026-12-02T09:00:00Z",
    "eligibility": "eligible", "shown": "yes", "extra_minutes": 2,
    "context": {"material": "yes", "answer": "local_source", "permission": "not_needed"},
    "complete": true, "checked_position": 1,
    "entries": [
      {"kind": "clarifying_question", "position": 2},
      {"kind": "user_answer", "position": 3},
      {"kind": "implementation", "position": 4}
    ]
  }]
}
```

Use one task per row with a unique lowercase slug, distinct from baseline IDs. `eligibility` accepts `eligible`, `excluded` or `unknown`. `shown` accepts `yes`, `no` or `unknown`. Missing cost remains unknown. The task must start strictly after the decision, no later than `as_of` and before the earlier of the next decision and the trial deadline. Missing timestamps and out-of-window rows are counted separately. A modification has no fixed deadline. Verification accepts at most 1,024 rows in 1 MiB.

Manual orders use one subject per task and the event names from the plan. For a clarification order adjustment, declare `complete` only when the relevant sequence is fully covered. `checked_position` records when local material was inspected. Missing or ambiguous positions cannot establish a match. Other adjustments remain unassessed. Position evidence alone cannot show that a question was necessary or that misunderstandings decreased.
