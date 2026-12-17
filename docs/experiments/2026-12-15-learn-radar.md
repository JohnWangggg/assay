# Returning to a practice

15 December 2026 · Baseline `4cdff74` · [中文参数](../reference.zh.md#collider-learn) · [English flags](../reference.en.md#collider-learn)

```bash
go run ./cmd/collider learn --radar --lang zh
go run ./cmd/collider learn --radar --changes-only --json
go run ./cmd/collider learn --guide --lang en
```

`--radar` reads local journals under `state/learn` in the selected home. Empty homes remain empty. No scheduler runs. In the guide, press `r` to open this wider view. Select a number from the current list. The numbers may change between runs. The program resolves each selection to the original journal and checks for stale writes.

## Optional recovery

Older journals keep digests only. You can view their history, report feedback or acknowledge an alert without supplying an alias. To reopen a full assessment later, open it once through option 3 of the [guide](2026-12-15-learn-guide.md). Use an existing profile and baseline or save the generated inputs. After recording a decision, choose `b` and confirm with `SAVE`. This places the absolute paths, source revision and line in a local private bookmark. It contains no raw source document or task transcript. Protect that file as sensitive. Reopening requires `READ` and a matching review version.

After option 5, choose `v` and `SAVE` to replace the latest summary for the current decision. The summary retains counts and controlled verdicts. It excludes input paths, raw observations and log content. A new decision supersedes the visible summary. A saved result requesting human review or counterexample review can raise an alert. Acknowledgement stays separate from the original history. Damaged optional metadata cannot silence due reminders. Invalid journals count as unavailable. The reader refuses directories over 4,096 entries or journal sets over 64 MiB.

## Discover sources

Choose `s` to check local configuration, Claude Code and OMP directory presence, and the availability of the Mem and Alma command-line tools. This does not run those tools, contact a server or enumerate conversations. Pick an explicit file and supply its project, space or thread. Type `READ` to authorize that single inspection. No persistent grant is created. Availability alone does not establish that a source contains any relevant evidence.

## Actions after selecting a track

| Key | Action |
|---|---|
| `t` | View the [timeline](2026-12-15-learn-timeline.md) without original files. |
| `f` | Report one outcome on the recorded version of a live trial. |
| `a` | Type `SAVE` to acknowledge current alerts. The decision and deadline stay intact. |
| `o` | Enter `READ` to reopen bookmarked inputs. Changed or missing inputs require reassessment. |
| `c` | Enter `READ` to compare the local source with the reviewed bytes. Choose `SAVE` to remember a changed comparison. A byte change alone cannot show a different recommendation. |
| `x` | Type `SAVE` to remove stored paths and the source-change marker. |

A new counterexample, harmful result, excess cost or due date can reopen a reviewed track. Helpful feedback within budget keeps the same warning quiet. The changes-only view filters rows while retaining totals over all valid journals. Cost and outcome totals include withdrawn trials. Counted reports are unique within a track. The same real task could contribute to different tracks. The radar cannot infer causal benefit, coverage or actual installation.
