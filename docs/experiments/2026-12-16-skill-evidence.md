# Did a skill run before the work changed?

16 December 2026 · Local preview based on `08f413f` · [中文参考](../reference.zh.md#collider-learn) · [English reference](../reference.en.md#collider-learn)

## Try the three controls

From this checkout on Unix, run the following offline example. The file path after `--skill-file` is a string to compare with the export. The command never opens that path.

```bash
go run ./cmd/collider loop observe docs/examples/skill-evidence.json \
  --source alma --episodes --thread example --workspace /demo --project /demo/app \
  --review-skill sample-practice --skill-file /demo/sample-practice/SKILL.md --json
```

To try it interactively, open `collider learn`, choose `1`, enter `docs/examples/skill-evidence.json`, `/demo | app`, `example` and `READ`. Press `k`, type `sample-practice`, enter `/demo/sample-practice/SKILL.md`, leave archive selection blank and enter `READ` again. Press `e` at the result to see message and part positions. An explicit export is checked against the earlier digest. A live thread is fetched again and may have grown. The original dashboard, journal, shortcuts, model payload and checkpoints keep their previous state. The prompt accepts `ARCHIVE` only for a separate review of original rows in a validated compacted prefix.

Each [fictional repair](../examples/skill-evidence.json) has the same failing assertion, implementation edit and passing rerun. The first has an explicit skill result at 2/1. The second has a text read at 4/1. The last has neither signal. Their action sequences start at 2/2, 4/2 and 6/1 respectively. Each group contains one `fail_edit_pass` outcome. The same behavior can arise with different visible evidence. `causality` stays `unknown`.

## How to read the counts

- The unit for `invoked` is a visible `tool-Skill` result with the exact input slug, the matching first-line skill header and a nonempty body. An unsuccessful or clipped matching attempt is separate. A returned body does not establish that the whole skill entered the working context, that a particular revision ran, or that anyone followed it.
- `file_reads` requires a `tool-Read` result with text and the exact selected absolute path. Relative input paths need a declared workspace. Omit the path to skip read matching. An excerpt can satisfy the text check. Paths are compared lexically. The tool cannot verify the contents or follow aliases.
- A literal selected path in a shell command contributes one `path_mentions` event. Otherwise a matching `.memory-collider/cache/fetched/<pack>/<slug>/SKILL.md` fragment contributes one `cache_mentions` event. Even an echo or a command that failed can contain the string. These are search leads only. No command is executed or expanded. A cache entry can come from another pack with the same slug.
- The unit for `tasks_with_invocation` is a recognized request with a matching result. Repeats within a request do not count again. The first project edit or recognized check may be earlier or later. Unscoped calls, missing timing, overlapping actions, unverifiable tools and out-of-project operations prevent a positive association. Visible tool evidence is scoped to the thread. Only the subsequent action is checked against the project.
- For explicit independent repair requests, `after_invocation`, `read_only`, `no_visible_invocation` and `unassigned` are exclusive groups. The Go order detector checks a focused test and its assertion, a source change and a rerun of the same command. `edit_pass` means no earlier qualifying failure was observed. Unrecognized order stays unknown. No measure here establishes training, review quality, defect identity or savings.
- Each new user row ends the previous association. Approvals and corrections do not introduce a new repair. Completion statements, long formatted replies, steering, attachment boundaries and compaction break the chain. The optional archive is isolated from live evidence. Each section shows up to 20 item locations. Totals include later items. The output contains controlled codes and numeric positions, without the supplied name, raw paths, commands or conversation text. The existing verification and repair counts remain separate.

## Local replay

One authorized 181-message active-path export had two pages, a 168-message compressed prefix and four compaction indicators. This was a structured tool-field review. It did not examine every sentence or other conversations. A separate current registry check found all three pilots enabled via the Claude Code source. Each installed copy in the two checked target directories matched its local canonical file. Present-day availability cannot establish historical exposure.

| Measurement | Live | Archived original records |
|---|---:|---:|
| Visible skill calls | 6 | 28 |
| Confirmed calls for a known positive control | 6 | 28 |
| Visible direct Read tools | 22 | 269 |
| Confirmed calls for any of the three pilots | 0 | 0 |
| Direct reads matching the nine selected file paths | 0 | 0 |
| Commands mentioning the cached test-first guide | 1 | 13 |

The 14 cache references also appeared in an independent check of the first 179 messages, before this investigation. All referenced commands contained learning or method-review terms. No such command established activation. The positive control confirmed that explicit invocations were observable. In live records, five control requests had an out-of-scope shell operation as their first barrier and one invocation lacked a scoped request. No eligible repair denominator was established. A per-opportunity invocation rate cannot be computed.

[Practice Case 001](2026-12-15-alma-pages.md) still supplies manually reviewed evidence of a test-first action. A combined command exited successfully while one subtest still failed. A later rerun followed the harness correction. The case cannot be attributed to the skill on that evidence. The new observation path is intentionally stricter about command output and explicit repair requests.

## Next observation

For each new authorized opportunity, record the requested task, why a guide would apply, how it was made available, and whether invocation was prompted. Look for a changed review decision, cancellation or goroutine-lifetime correction, or independent test-first reproduction. Keep prompted exercises separate from ordinary use. Ask a reviewer to check alternative explanations, additional time and subsequent rework. The broader [field protocol](2026-12-16-alpha-fieldwork.md) remains open.
