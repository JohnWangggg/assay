# Why did we revise this practice?

15 December 2026 · Baseline `81bd795` · [中文参数](../reference.zh.md#collider-learn) · [English reference](../reference.en.md#collider-learn)

## Replay a decision

```bash
go run ./cmd/collider learn --timeline --lang zh
go run ./cmd/collider learn --timeline --details --lang en
```

The built-in fictional review tests whether to ask for clarification. One respondent reports a benefit at two extra minutes. Another supplies a counterexample at six minutes, exceeding a five-minute budget. The reviewer cites event 3 and requests narrower scope. A second version is deferred. The program cannot establish that the author implemented the request or reduced misunderstandings.

For an existing track, `collider learn --timeline --track demo-clarify --json` replays that journal only. The command needs neither the original files nor a model. It refuses unknown aliases and incompatible input or write flags. Keep the report private. Digests, times and counts may be linkable.

## Reading the record

`#` marks the original event number. A `v` number marks a distinct review digest in order of first appearance within this track. Reopening the same review restores its original number. A new digest can reflect inputs or formatting alone. Compare `changes` and the recorded counts before drawing conclusions. The plan digest covers the source, revision and selected line. A changed plan and a changed source can therefore reflect one edit. Keep the input documents to inspect the exact text.

JSON groups outcomes and additional minutes by trial, then gives totals over the full recorded history, including withdrawn trials. An unknown outcome stays unknown. With zero reports the actual cost is unknown. `state` is the most recent decision, even after the recorded deadline. Deadlines are UTC review dates. Revisions, reviewer intent and implementation are separate facts. No longitudinal effectiveness score is inferred.

## Compatibility check

An isolated replay used the previous development binary to write a trial and two reports. The new binary preserved the original bytes and confirmation on read, then cited the third event in a change request. Withdrawal retained all five events. Optional new fields remain absent when unused. Older builds reject unfamiliar fields, so use this build to continue a track with citations or adjustments. No automatic migration or second journal is created.

## Cite a counterexample

Follow the [fictional trial](2026-12-15-learn-decisions.md) through both feedback calls. In that same isolated shell, before withdrawing, use the following commands. Replace `SECOND_FEEDBACK_DIGEST` with the latest confirmation from the second feedback result.

```bash
review_example --decision modify --reason too-broad --because 3 \
  --adjustment narrow-scope --expect SECOND_FEEDBACK_DIGEST
go run ./cmd/collider learn --track demo-clarify --timeline --lang zh
```

`--because` identifies one existing feedback event from the current trial using its number in the whole track. Previous trials, decision numbers and future events are ineligible. Omission leaves the link unknown even if the timing looks persuasive. `--adjustment` describes a request to narrow scope, add an exception, change order or reduce cost.
