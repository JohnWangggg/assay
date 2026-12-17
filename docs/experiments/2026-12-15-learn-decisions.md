# Local decisions and trial feedback

15 December 2026 · Development baseline `1b7b141` · [中文参数](../reference.zh.md#collider-learn) · [English flags](../reference.en.md#collider-learn)

## What is recorded

Use one stable `--track` alias per project and suggestion. Reusing an alias for another practice is refused. Two similar suggestions within the same practice need distinct aliases. The name is local and caller-selected. A track has no automatic connection to another project, Mem proposal or installed rule.

| Decision | Meaning |
|---|---|
| `reject`, `keep`, `modify` | Decline, keep current practice, or request a revision. Review the revised source separately. |
| `defer`, `try` | Set `--days 1` through `--days 365`. A trial record requires an open `experiment` or `adapt_candidate` review. |
| `adopt` | Record the user's choice on an open `adopt_candidate` review. Negative feedback or excess cost blocks adoption during that trial. |
| `undo` | Withdraw the active decision. Use `--history` without source files if they have moved. |

Choose a reason from `wrong-evidence`, `already-covered`, `too-broad`, `too-narrow`, `disagree`, `cost`, `timing`, `test`, `local-fit`, `withdraw`, `outcome`. For trial feedback choose `helpful`, `neutral`, `harm`, `counterexample` or `unknown`. Supply extra minutes including zero and a case alias unique across this track. Each alias starts with a lowercase letter or digit, permits lowercase letters, digits and hyphens, and has at most 63 characters. Use non-sensitive names. Feedback requires the exact trial version before its UTC deadline. The latest decision and its feedback belong to `decision_version` even when the preview's `version` changes.

## When to review again

On the next explicit run the tool checks the selected instruction, heading and marker with normalized whitespace, counts of known and mature tasks, matched orders and the measured difference when available. A revised evidence file can reopen a decision at the same sample size if measured findings changed. Formatting or a cost estimate alone does not reopen it. Counts can hide individual corrections that cancel out. Wording changes can still trigger a review without a change in meaning.

An expired deadline, harm, a counterexample or a single over-budget case prompts a check. The original recommendation stays hidden for those prompts. `--history` includes the recorded reason and evidence digests. Local files under `state/learn/` contain controlled choices, counts, dates, duration, budget and digests. Keep them private. Hashes can be guessed for small inputs. The event chain detects accidental changes and offers no independent authentication. Writes use the shared lock and atomic replacement. Each track allows 1,024 events including a reserved withdrawal slot, within 2 MiB.

## Replay evidence

The [pinned six packs](2026-12-14-method-corpus.md) supplied 107 entries. The 41 admitted documents produced four leads. All four eligible historical repairs had unknown order. The isolated replay refused a trial and suppressed the same review after a simulated deferral. This checks decision handling only. No field benefit was measured.

```bash
COLLIDER_METHOD_CORPUS="$HOME/.memory-collider/cache/fetched" go test ./internal/cli -run '^Test(Tracking|Learn)' -count=1 -v
```

## Try the fictional case

Run from the development checkout with Bash or Zsh. Use an empty, dedicated home for these simulated choices. The first command only previews the report. Copy the full `--expect` value from the **latest** result into the next command. A confirmation only applies to one track, review version and history head.

```bash
export MEMORY_COLLIDER_HOME="$PWD/.learn-example"
e=docs/examples
review_example() {
  go run ./cmd/collider learn "$e/observability-guide.md" --revision demo-1 --line 5 \
    --profile "$e/learn-trial-profile.json" --evidence "$e/learn-trial-receipts.json" \
    --track demo-clarify "$@"
}
review_example --details --lang zh
review_example --decision try --reason test --days 7 --expect PREVIEW_DIGEST
review_example --feedback helpful --case example-one --minutes 2 --expect TRIAL_DIGEST
review_example --feedback counterexample --case example-two --minutes 6 --expect FIRST_FEEDBACK_DIGEST
go run ./cmd/collider learn --track demo-clarify --history --json
go run ./cmd/collider learn --track demo-clarify --history --decision undo --reason withdraw --expect HISTORY_DIGEST
unset MEMORY_COLLIDER_HOME
```

The two fictional reports total eight extra minutes. The second exceeds the five-minute per-task ceiling and supplies a counterexample. Review both before acting. Withdrawal closes feedback and leaves all four events available. It never undoes a file installation. No scheduler, agent, external service or rule change is started by these commands.
