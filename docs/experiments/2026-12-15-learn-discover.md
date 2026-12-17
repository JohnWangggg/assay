# Can an uneventful task still teach us something?

15 December 2026 · Development baseline `e02f00f` · [中文参数](../reference.zh.md#collider-learn) · [English reference](../reference.en.md#collider-learn)

## Interpretation

A candidate requires at least two distinct task episodes with a visible order difference and a supporting external line. This threshold is a screening choice. Independent evidence and relevance require human review. One discrepancy stays visible without promotion. Exact duplicate sessions and mirrored documents cannot supply a second observation. Conflicting data for one session key rejects the batch. Distinct exports with changed identifiers may still overlap.

The log path screens independent defect requests. It compares focused Go test and implementation order, then examines the first recognized completion claim against a passing check in the same usable sequence. Claims with missing checks and ties remain unknown. A correction or later recurrence is a separate signal. Neither proves failure. The log filter withholds recognized conditional cues in the line or nearest heading. It cannot resolve every nested condition or infer an undocumented exception. Read the surrounding source. Possible exceptions in the report are review prompts. Recorded matching tasks appear alongside the differences under `--details`.

Use one adapter per invocation, 1–64 named guides and up to 64 log files totaling at most 32 MiB. Supply one `--community` per guide when using multiple guides. Provide one clean absolute non-root `--project` directory. Specify the Mem space or Alma thread where applicable. Mem text alone cannot establish tool order. The guide additionally allows explicit space-only screening for Mem. Do not pool such records across projects. File numbers follow input order. For native logs the positions are lines, for exports they are message ordinals. The supplied files define the sample. The command does not search for recent sessions.

## Manual orders

For clarification, reading before editing or checking compatibility, use a receipt index bound to a selected plan. Only include tasks whose conditions the reviewer has checked. Multiple subjects must agree within each task. The example retains the conflicting guidance and yields one difference among four tasks, with two unknown orders. No candidate is emitted. Positions are one-based receipt row numbers. The sheet cannot determine correction history.

```bash
e=docs/examples
go run ./cmd/collider learn --discover "$e/observability-guide.md" "$e/convergence-team.md" \
  --community guide --community team --focus 1 --line 5 --revision demo-1 \
  --evidence "$e/observability-clarify.json" --details --lang zh
```

## Run the comparison

```bash
go run ./cmd/collider learn --discover --lang zh --details
e=docs/examples
go run ./cmd/collider learn --discover "$e/observability-guide.md" \
  --source claude-code --project /demo --log "$e/learn-discover.jsonl" --json
```

The [fictional log](../examples/learn-discover.jsonl) contains three repair requests. Two show an edit followed by a passing check without a prior observed failure. One received a correction, one did not. The remaining task shows a failure before the edit. All three passing checks precede the first recognized completion claim. The report asks one question about test order. Removing the only correction still yields that question.

The same fictional log was compared against the [pinned public guides](2026-12-14-method-corpus.md). Of 107 entries, 41 passed admission. The one candidate referenced document 34, line 10 in the test-driven development guide. Its surrounding scope still needs human review. This exercise establishes the evidence links only. It provides no estimate of a user's habits or the benefit of changing them.

```bash
COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" go test ./internal/cli -run '^TestLearnDiscover' -count=1 -v
```

In the guide or [radar](2026-12-15-learn-radar.md), press `p`. Use `d` for the fictional example, `1` to select guides and authorize a single log with `READ`, or `2` to compare the latest guides and observation selected in this session. Discovery never records decisions, installs skills, starts a model or schedules collection.
