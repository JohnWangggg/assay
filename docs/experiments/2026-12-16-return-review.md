# What changed since the last review?

16 December 2026 · Development baseline `cce3775` · [中文参考](../reference.zh.md#collider-learn) · [English reference](../reference.en.md#collider-learn)

## Try two visits

Start `go run ./cmd/collider learn --lang en` from this checkout in an interactive terminal. The Chinese menu uses `--lang zh`.

1. Choose `2` and enter `docs/examples/observability-guide.md`. Choose `1` and enter `docs/examples/loop-alma.json`, `/demo | app`, `example`, then `READ` on Unix. These are fictional files. The guide treats explicitly selected files as user inputs. The built-in `d` demo cannot be saved.
2. Press `n` for the comparison preview. Press Enter to leave it read-only. Type `SAVE` to retain a local checkpoint of this loaded snapshot. Exit with `q`.
3. Restart and select the same guide and observation. A quiet return omits the previous question and assessment invitation. `i` opens the [complete personal review](2026-12-16-personal-review.md) and `e` opens the evidence. `n` compares again without rereading the source. Reopen the source to pick up edits. Save again only after reviewing the changes. An unacknowledged change will appear again.
4. To return to full results, use `n`, `RESET`, then `SAVE`. This clears only this comparison. Decision history, bookmarks, verification summaries and [radar alerts](2026-12-15-learn-radar.md) remain intact.

For a thread alone, use `1` then `n`. A thread alone and the same thread with a guide have separate checkpoints. For other formats use `a`, `p`, `1` to select guides and a log, then `n`. Commands without the interactive guide retain their existing behavior. No watcher, scheduler or model runs on return.

## Include a decision

After a guide comparison, enter `n`, `LINK`, the existing project/practice alias and `SAVE`. The reviewer chooses the project alias. The tool checks the practice, source content digest and advice digest against the current journal decision at link time. The journal alone cannot prove which project the person intended. Each checkpoint can follow one explicit track. A different document, a changed instruction or an unrelated practice cannot establish a new link. An existing link follows its journal so later changes are visible.

A prior rejection or keep decision retains its reason. Trial feedback, extra minutes, overruns and negative reports belong to the current decision window. The review shows a due transition and newly saved verification counts. Later decisions restart the counters. A second overrun or counterexample after an acknowledged one still appears. Reading or updating this comparison never acknowledges the radar, creates a trial, saves a decision or changes a rule.

## What counts as a change

- The comparison key hashes the adapter, project, workspace, space, session or thread identity and ordered absolute guide paths. Moving the guide or changing that scope starts another comparison. A new export of the same session may reuse the checkpoint. Different sessions in one project remain separate.
- Local evidence covers screened repair requests, order, claim and correction positions, and visible check outcomes. A replacement request at the same location can change the digest without changing the totals. A newly supported pattern that crosses two different orders prompts a review question. A change in the excluded prefix suspends comparisons of work counts. New failures and incomplete checks remain visible. Capped detail cannot establish that hidden rows stayed the same.
- For each supported discovery practice, an advice digest covers normalized wording, stance, conditions, the enclosing heading and marker. Byte changes outside those cues do not revive the suggestion. A change in detected support or scope shows the old and new counts plus a current example location when available. This is a comparison of recognized cues, not a semantic diff of arbitrary prose. New wording can still require manual interpretation.
- The local file under `state/learn` uses a hashed name ending in `.checkpoint.json`. It contains controlled counters, categories, digests and optional verification totals. No raw conversation, guide, path, alias or task text is copied into it. The file is private on Unix (0600). Its checksum detects accidental corruption. It is neither encryption nor authentication. A locked revision check rejects stale updates and resets. Missing or invalid linked history and damaged checkpoints leave the ordinary findings visible.

## Reproduction and limits

Run `go test -race ./internal/cli -run '^TestLearn(Return|CheckpointStore)' -count=3`. The original behavior repeated both the practice question and the receipt prompt. Tests check the rendered text on successive visits, source changes, shifted observation windows, duplicate input, replacement tasks, repeated negative feedback, scope mismatch, concurrency and reset.

A local three-process walkthrough used one authorized 177-message thread and the same verification guide. The current prefix excluded 168 messages. Two full-check receipts passed. The prompt to review edits and the delivered version appeared once on the initial visit and zero times on each of two subsequent visits. The complete report and two evidence locations were still accessible. The checkpoint bytes and modification time stayed unchanged during replays. These counts describe one snapshot. The previous observation excluded 137 messages, so its higher check count cannot be compared as a trend. No field evidence yet shows that fewer prompts reduce rework or make the product more useful over time.
