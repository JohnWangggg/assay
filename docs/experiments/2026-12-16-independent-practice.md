# Independent practice · What can a replay establish?

16 December 2026 · Local preview based on `19758bd` · [Skill evidence](2026-12-16-skill-evidence.md) · [Field protocol](2026-12-16-alpha-fieldwork.md)

## 中文体验

在仓库根目录启动 `collider learn --lang zh`。按 `1`，依次输入 `docs/examples/independent-practice.json`、`/demo | app`、`example`、`READ`。按 `k` 输入 `sample-practice` 和 `/demo/sample-practice/SKILL.md`，回车只选活动区，输入 `READ` 后按 `v`。路径仅用于比对日志。此时三个修复任务都缺人工核实，独立实践计数为零。

在标注表提示处输入 `docs/examples/independent-checked.json`，可看到三项、两个 UTC 日期的虚构阳性对照。再次选择 `k` 重放，用 `docs/examples/independent-unknown.json` 替换标注表。只改了第 5 条请求的自动注入判断，结果应降为两项、一个 UTC 日期，且标出哪个条件缺证据。

个人真实记录必须另做标注。确认使用此前已经约定的复核条件，无法核实的项保留 `unknown`。任何结果都不会更改技能或自动减少提醒。

## Reproduce from a checkout on Unix

```bash
set -- docs/examples/independent-practice.json --source alma --episodes \
  --thread example --workspace /demo --project /demo/app \
  --review-skill sample-practice --skill-file /demo/sample-practice/SKILL.md \
  --independent --json
go run ./cmd/collider loop observe "$@"
go run ./cmd/collider loop observe "$@" --practice-template
go run ./cmd/collider loop observe "$@" --practice-sheet docs/examples/independent-checked.json
go run ./cmd/collider loop observe "$@" --practice-sheet docs/examples/independent-unknown.json
```

`--practice-template` prints a blank JSON worksheet to stdout. `--practice-sheet` reads one explicitly selected local worksheet. The program never writes to the source, journal or profile. Do not paste real logs, paths or worksheet digests into public issues. The existing dashboard stays on its original snapshot. In the interactive flow, select `v` at the live `k` result and optionally supply a completed worksheet. No extra fetch occurs at `v`.

| Fictional control | Counted tasks | Distinct UTC dates | Interpretation |
|---|---:|---:|---|
| [Three different targets](../examples/independent-practice.json), no worksheet | 0 | 0 | All three need review |
| [All three reviewed](../examples/independent-checked.json) | 3 | 2 | Repeated observation within the sample |
| [Last injection unknown](../examples/independent-unknown.json) | 2 | 1 | Incomplete, see request 5 |
| [Earlier call and read in the same thread](../examples/skill-evidence.json) | 0 | 0 | Earlier exposure may still matter in the third request |

## Scope and reviewer decisions

The tested behavior is a focused Go test failing with assertion evidence, an implementation edit and a passing rerun. Select `test-driven-development`, `tdd` or `test-first` for this hypothesis. `sample-practice` exercises the fictional fixture. The skill name is a selector and does not verify a document revision. Other skills keep their call review and return `unsupported_practice` for this specific test. Do not judge concurrency design or review quality by test order.

The live scope is one complete authorized export for one thread and project. Archived messages are excluded. Do not combine `--include-archived` with `--independent`. The detector only screens recognizable repair requests. Natural language wrappers, task changes and informal prompts can escape detection. Treat earlier context, other agents, implicit rules and compaction summaries as potential sources of help. Unknown exposure must stay unknown.

Use one label row per screened request in the original order. Retain excluded and uncertain rows. The worksheet binds the live message bytes, scope, selected skill, file and method version with SHA-256. Regenerate it for changed input or formatting. This catches accidental reuse and cannot authenticate reviewer honesty. `case` must be a unique safe local slug. A reviewer must also check that two names do not refer to the same defect. Repeated Go test names cannot supply extra positive observations in one snapshot. This conservative rule may also merge separate defects that use one test name.

| Field | Review question |
|---|---|
| `eligible` | Was this a real independent repair with a harness and an opportunity to use the method? |
| `reminded` | Did someone request the behavior, including in earlier instructions? |
| `injected` | Was equivalent guidance available through the host, skills, earlier context or another channel? |
| `comparable` | Are project, environment, task difficulty and review conditions comparable? |
| `risk` | Choose `ordinary`, `high` or `unknown`. Keep support for high-risk work. |
| `exception` | Did a justified exception apply? Review it separately. |

Use `yes`, `no` or `unknown` for the five other fields. Only eligible, comparable ordinary cases with no exception, no reminder, no injection and a verified failure/edit/pass order can contribute. Explicit calls, reads, recognized prompt hints and preceding signals block a positive classification even when labels say otherwise. A recorded edit and pass without a preceding qualifying failure calls for review. It cannot prove that a test was never run elsewhere.

`minimum` is the number of observations to review, `days` counts distinct UTC dates of the passing test receipt. The example values of three and two illustrate the feature. Set them before observation. They are not a statistical threshold or authorization to reduce prompts. Accepted ranges are 2–128 and 2–`minimum`. At most 128 requests may be labeled. Above the limit the report retains counts, shows up to 128 rows and refuses partial worksheets. Zero opportunities, incomplete evidence, counterexamples, high risk and exceptions cannot yield a positive generalization. Every outcome retains `internalization=unknown` and `action=keep_support`.

## First live check

The scoped project replay covered two original pages with 183 message rows. It excluded 168 compacted rows and found no qualifying repair request in the live section. The 7 visible skill calls there included no explicit test-driven-development return. This gives no usable denominator for independent adoption. The earlier [deliberate repair pilot](2026-12-15-alma-pages.md) stays separate. Its seven-day follow-up, ordinary screening and the impact of removing reminders remain open. No skill or protection was disabled for this study.

## Follow-up during acceptance · Dense two-page thread

During acceptance the same live thread grew past 8,192 parts without adding a page. Both Alpha 2 and the initial Alpha 3 build rejected the export. At 06:31:34 UTC only `TestAlmaDenseChain` had changed. The two-page 8,192 control passed while 8,193, 8,199 and 65,536 failed. The old page-dependent budget was documented, so this is a capacity change discovered during acceptance. Keep it separate from the historical 100+1 pagination repair and from ordinary-work outcomes.

After changing the page-dependent part budget, the boundary test passed at 06:32:02 UTC, including rejection at 65,537. Two builds received the same 8,211-part, 21,276,988-byte original input. The earlier build returned exit 2 and the revised build returned exit 0 with the correct total. The 32 MiB input cap, 1 MiB part cap, 1,024 parts per message, shared 65,536-part cap and complete page and identity checks remain in force. Dense inputs may use more CPU and memory than previously accepted short exports.
