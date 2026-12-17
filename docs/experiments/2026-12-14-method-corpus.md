# Six skill packs through the observation engine

Local development experiment · 14 December 2026 · engine `f8e5a0e` · [Rule semantics](../METHODOLOGY_OBSERVATION.md)

## What was counted

The unit is a selected `SKILL.md` entry. The six fetched sets contain 107 entries. All 107 matched file bytes in the pinned Git trees. The raw trees contain 110 entry files. Three additional Trail of Bits entries were outside the original six-entry selection. One Anthropic entry (`claude-api`) differs from its older comparison base. Both copies exceed the 64 KiB input limit. This experiment uses the fetched version throughout. It is a replay of the selected inventory, not a byte-for-byte reconstruction of every earlier report.

| Pack | Git revision | Selected | Admitted | Withheld |
|---|---|---:|---:|---:|
| anthropics/skills | `c82f95bc9d46` | 19 | 15 | 4 |
| samber/cc-skills-golang | `545e9d9aaf00` | 46 | 0 | 46 |
| mattpocock/skills | `1fffdf0c54d9` | 20 | 9 | 11 |
| obra/superpowers | `22f0b463e7a5` | 15 | 15 | 0 |
| twostraws/SwiftUI-Agent-Skill | `f2920b639952` | 1 | 1 | 0 |
| trailofbits/skills | `149d7b21f406` | 6 | 1 | 5 |
| **Total** | | **107** | **41** | **66** |

An admission count answers only whether the engine allowed a source document to enter extraction. A blocked document is unassessed. No supporting scripts were run, no external skill was installed and no trial was started. The earlier four-bucket triage measured fit for one workflow. Its pilot count is not a label for event observability.

The first blocking condition accounted for each withheld entry. Tool permission declarations triggered the static scanner for 51 entries (46 Go and 5 Trail of Bits). Eleven Matt Pocock entries specified manual invocation. Three Anthropic documents failed the sensitive or non-printable text check. One exceeded 64 KiB. The permission finding describes the entry's declaration and does not establish malicious intent. We did not remove front matter to make a document pass.

## Method

Keep three records separate. First check the source gate. Next ask the local model for at most one draft per admitted document. Finally check the quote and surrounding conditions against the meaning of the two events. A literal substring can still give the wrong advice. Missing output, unsupported actions and contradictory cases must remain visible.

A candidate order uses one scope and two different events. Repeated tuples are a reason to compare original passages, not evidence of independent agreement. In particular, a test of a particular defect is a stronger requirement than the existence of two check receipts. A task can involve a preflight check and a subsequent intentional failure without the developer doing anything wrong.

## Draft quality

We used local Qwen2.5 7B Instruct Q4_K_M (model prefix `845dbda0ea48`) via Ollama 0.40.22 on loopback with cloud features disabled, 16,384 context tokens, temperature 0, a 384-token output cap and the CLI's 25-second timeout. No trace was sent to the model. One CLI invocation per entry per round, no selecting the best of several answers. A rejected call does not tell us whether the model abstained, the proposal was malformed or the service failed. We count only schema-valid drafts with literal anchors. The iterations reused the same documents, so they are exploratory and cannot estimate performance on unseen packs.

**A · original five-event prompt, 8 drafts from 41 admitted files.** All eight anchors failed a second semantic check. These are source-line checks of public passages, not independent human labels.

| Source | Line | Why the mapping was unsupported |
|---|---:|---|
| anthropic-skills/academy-guide | 50 | Answering a question first does not establish a passing test. |
| anthropic-skills/discernment-nudge | 198 | A suggestion to look again does not record a user correction. |
| anthropic-skills/frontend-design | 11 | A design principle supplies no failing test. |
| mattpocock-skills/codebase-design | 62 | An interface property supplies no test result. |
| mattpocock-skills/domain-modeling | 46 | Clarification about vocabulary is not a software check. |
| mattpocock-skills/prototype | 8 | A throwaway prototype need not fail a check. |
| superpowers/requesting-code-review | 15 | Asking for a review is not itself a user correction. |
| superpowers/subagent-driven-development | 17 | A policy for continuing work does not show a successful check. |

Grouping only by scope and event direction would have turned those eight into three apparent cross-pack groups, with 2, 3 and 3 members respectively. None survived that reading. Similar labels alone would have amplified the error.

**B · explicit event definitions and a negative example, 5 drafts.** Two Anthropic passages concerned slide ordering (pptx L83) and use of helper scripts (webapp-testing L85). A Superpowers branch-finishing passage (L16) concerned a full suite before branch integration, without the proposed bug-fix scope. The other two matched TDD text, but produced opposite directions around `change`. On L36 of Matt Pocock's tdd, the failure precedes implementation. On L10 of Superpowers test-driven-development, a test edit precedes the failure. Both readings can be true of one task. No A or B draft was promoted.

**C · separate Go edit types, 6 drafts.** The model mapped canvas-design L124 to a passing check after editing. Webapp-testing L85, dispatching-parallel-agents L95 and using-git-worktrees L80 acquired Go edit labels without evidence of any Go edit. Systematic-debugging L17 concerns root-cause investigation, not an edit followed by a passing check. Verification-before-completion L17 became a pass followed by a failure, even though the passage is about evidence before a claim. None of the six offered a justified pair with the proposed scope. Adding vocabulary helped deterministic replay but did not fix extraction. Do not enable automatic adoption or claim this revision improves model quality.

| Full-document run | Anthropic | Go | Matt Pocock | Superpowers | SwiftUI | Trail of Bits | Drafts | No draft after admission |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| A | 3 | — | 3 | 2 | 0 | 0 | 8 | 33 |
| B | 2 | — | 1 | 2 | 0 | 0 | 5 | 36 |
| C | 2 | — | 0 | 4 | 0 | 0 | 6 | 35 |

A dash means no eligible input. The same 41 documents recur in all three runs. The 19 draft instances are not 19 distinct methods. No estimate of recall is possible without independent annotations.

**Short-passage control.** With prompt C and the same model, supply a selected passage after the full document passes the gate. Validate the returned JSON against the entire original. Of seven candidate passages and four negative controls, five yielded an empty object, five other responses failed validation, and one produced a draft. It correctly put failure before success in executing-plans L21, but restricted a general plan step to bug fixes without support. The four controls yielded no accepted draft. Shorter inputs alone did not establish reliable scope selection.

Passage line numbers (inclusive) were diagnosing-bugs 114–128, tdd 34–37, test-driven-development 8–12, systematic-debugging 172–189, executing-plans 20–22, verification-before-completion 16–20 and finishing-a-development-branch 14–26. The controls were frontend-design 11–14, prototype 8–10, domain-modeling 45–47 and webapp-testing 83–87. This was a diagnostic subset selected after reading the source, not a held-out evaluation.

## Separate source review

A targeted check of the admitted entries found seven passages worth narrower review. These are seven independently supplied offline proposals accepted as drafts by the CLI, not seven automatically extracted successes or a complete census of everything observable. Each row assigns one primary comparison to avoid counting a document twice. A short anchor locates the passage. The surrounding text, including exceptions, is required for review.

| Group | Public source and lines | Constraint the pair cannot prove |
|---|---|---|
| Failure before implementation | mattpocock-skills/diagnosing-bugs L116–128 | Only when a suitable seam actually reproduces the defect. |
| Failure before implementation | superpowers/test-driven-development L10–34 | Editing a test and editing production code are different steps. |
| Failure before implementation | superpowers/systematic-debugging L172–189 | A failing test does not establish root cause. |
| Failure followed by success | mattpocock-skills/tdd L36–38 | Test identity, minimal steps and task scope require review. |
| Failure followed by success | superpowers/executing-plans L20–22, L185–191 | This applies to steps of a plan. Task granularity is coarser. |
| Verification before a completion claim | superpowers/verification-before-completion L17–20 | Evidence must be fresh and cover the actual claim. |
| Verification before a completion claim | superpowers/finishing-a-development-branch L14–26, L58 | Branch integration has a specific full-suite requirement. |

Two of the three groups span two repositories. The third is a within-pack overlap. Including secondary recommendations would change the grouping. For example, diagnosing-bugs L132–135 also asks for verification before declaring completion, with a documented exception. Repository count is not proof of independent authorship. A broader duplicate count for 107 entries would require comparable labels for the withheld and unreviewed material.

The first pair is particularly fragile. In one task, edit a Go test, see failure, edit a different Go file and see a pass. Generic `change` sees the test edit first. The refined condition can compare `go_test_edit` with failure and failure with `go_non_test_edit`. File suffixes still cannot establish the purpose of code. A passing clean-worktree check may precede both. Keep initial health checks distinct from regression checks. Never translate a workflow disagreement directly into a rule violation.

## Field replay

Three pre-existing fictional reviewed rules were replayed independently over the same two authorized Alma snapshots. They served as proxies for the three questions above. No real proposal was marked reviewed. The two complete pages had 47 and 4 messages. One verified compressed prefix of 23 messages and its marker were excluded. The five retained task segments provided zero explicit fix requests. Both fix-only comparisons therefore had five out-of-scope segments. All five verification comparisons were unknown because tool evidence was excluded or overlapped. The first page had 10 unmatched check mentions and 9 completion mentions. Mentions cannot prove order. There were zero confirmed local differences and **zero comparable pairs**, so the rate is undefined. These snapshots do not establish how often any practice is used, nor whether it reduces rework.

## Reproduce the boundary

Use the pinned, locally fetched selection laid out as `<root>/<pack>/<skill>/SKILL.md`. The opt-in test verifies file-name and content fingerprints as well as the first refusal reason. Without the environment variable it skips. No model is needed for this part.

	authored_root="$HOME/.memory-collider/cache/fetched"
	COLLIDER_METHOD_CORPUS="$authored_root" go test ./internal/cli -run '^TestMethodCorpus$' -count=1 -v

For a trusted, non-forwarding local gateway, use the following invocation once per entry with the corresponding revision. Draft output can contain public excerpts. Review locally. No bulk write or enrollment is required.

	go run ./cmd/collider loop method draft "$entry" --revision "$revision" --local-model "$gateway"

The original prompt is in commit `f8e5a0e`. The intermediate prompt was exploratory and is not in the release tree. The current prompt is in [the extractor](../../internal/cli/loop_method_draft_cmd.go). The [corpus test](../../internal/cli/loop_method_corpus_test.go) pins the inputs independently of model variability.

**Release implication.** Keep model extraction opt-in and drafts unapproved. Before expanding the vocabulary again, test an independently labeled set with unsupported examples and explicit exceptions. Evaluate the event pair, direction and scope separately. Require real comparable observations before estimating a local improvement.
