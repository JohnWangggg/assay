# First review in an 80 × 24 terminal

16 December 2026 · Development baseline `716d8e9` · [中文参考](../reference.zh.md#collider-learn) · [English reference](../reference.en.md#collider-learn)

## Try it without personal records

From this checkout, run `go run ./cmd/collider learn --lang zh` or `go run ./cmd/collider learn --lang en` in a terminal. The development executable also opens this page without arguments. `z` switches languages. `d` shows a fictional comparison and `e` opens its evidence. `q` exits. No configuration, model or account is needed for this example.

To exercise the full path with files, choose `1`, enter `docs/examples/loop-alma.json`, `/demo | app`, `example` and `READ` on a Unix system. Choose `2` and enter `docs/examples/observability-guide.md`. This example has one strict verification and zero comparable repairs. No `make check` command appears. The strict check is visible under `e`. A file you select is treated as supplied data, including when you select a fictional fixture yourself.

## Review one thread

1. Choose `1` and enter a complete Alma export file or `@alma`. Use a single original page or a JSON array of consecutive original pages. Only `@alma` invokes the local `alma` executable on your PATH. Use a trusted installation. No session list is requested.
2. Supply the exact project. `.` selects the launch directory. A clean relative project uses the launch directory as its workspace. `/work | app` resolves edits from `/work` and restricts them to `/work/app`. An absolute project alone leaves the workspace unset. Use the pair form for edits relative to a different workspace. Avoid parent traversal and symbolic links.
3. Enter the exact thread ID and type `READ` once. Enter cancels. The direct reader retrieves only that thread through `alma thread messages`, using original pages of 100 with a 60-second total deadline. The [page limits](2026-12-15-alma-pages.md) apply. Missing, truncated, inconsistent or oversized input yields no partial report. The guide keeps the analysis in memory. It does not store a copy of the conversation. Terminal echo or external shell tooling may retain typed information.
4. Choose `2` and supply a local method document to compare it with the current observation. Replacing the guide reuses the same observation. `e` shows one-based message, part and source locations. `3` opens the radar for previously saved decisions. `a` opens advanced tools, including the other log formats, and `h` returns home.
5. For a single unambiguous review candidate from selected files, `t` reuses the guide and line. The assessment checks the guide digest. Enter the revision, decide scope and fill the baseline independently. The discovery sample is never silently promoted to baseline evidence. `a` then `3` also accepts `#2` for the second selected guide or Enter for the first one. Each intended write requires a separate `SAVE`. No trial is offered from the built-in discovery demo.

The report counts repair candidates separately from all task segments. A successful command may precede an edit. Check the affected files against the version delivered. An edit to documentation alone cannot establish a code defect. The [receipt review](2026-12-16-alma-receipts.md) considers visible records only. Its leads have no effect on verification scores. Review the compacted prefix separately with the explicit observation flags if authorized.

## Measurements and limits

The same operator replayed the development executable in an empty home with a pseudo-terminal, echo enabled and no simulated reading delay. Counts include every submitted response, including blank responses and `READ`, through the result or the final confirmation prompt. They exclude the executable invocation, final `SAVE` and exit. This is an engineering walkthrough. Usability with independent users and downstream benefits remain unmeasured.

| Path | Earlier build | Current walkthrough |
|---|---|---|
| Chinese discovery demo | 2 inputs, 33 terminal rows after the last input | 1 input, 16 rows including menu and echo |
| First scoped Alma review from an existing export | 10 inputs for the old guide comparison with one guide | 5 inputs for observation, 7 including comparison with one guide |
| Selected Claude Code fixture through test-first trial confirmation | 32 inputs | 30 with `p`, `1` and the unique `t` shortcut |

An authorized two-page replay with 172 messages produced eight successful full-check receipts and zero qualifying independent repair requests. Four claims had an intervening activity and four lacked clear task context. Three visible barriers involved Markdown edits. The first scoped result took about 1.27 seconds in one local run, including page retrieval and excluding human thinking time. The conversation can grow during a session.

On the pinned public corpus, 41 of 107 documents passed the existing admission rules. The verification prerequisite in document 37, line 20 now supplies one supporting line. A narrowly defined family of English negative prerequisites is recognized. A heading that restricts the task still requires confirmation. In the [fictional repair log](../examples/learn-discover.jsonl), all three checks precede the claim, so the only candidate remains test order, supported by document 34, line 10. No real trial or benefit follows from those fixtures.
