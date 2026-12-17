# Guided review from a terminal

15 December 2026 · Development baseline `1a60f27` · [中文参数](../reference.zh.md#collider-learn) · [English reference](../reference.en.md#collider-learn)

Start with `go run ./cmd/collider learn --guide --lang zh` or use `--lang en`. On a terminal with interactive input and output, a bare `collider learn` opens the menu. With a pipe it prints the existing report. Explicit `--guide` reads lines even from a pipe. Keep it separate from JSON output, positional files and other modes. Use trusted input only. Terminal echo may display paths you type.

## First review

For the current interactive build, start on the [home page](2026-12-16-first-review.md) and press `a` to reach the numbered steps below. Explicit guide mode with piped input starts at these steps.

1. Enter `d` to see a fictional comparison. Enter `q` to exit. No initialization or model is needed.
2. Choose **1** to compare up to 64 local method documents. Enter a path and community slug for each, then a blank path. Choose **2** to screen one Claude Code or OMP log, Mem export or Alma export. Supply the exact project, Mem space or Alma thread as prompted. Enter `SPACE` only when intentionally screening an entire supplied Mem export within the named space. No source directories are crawled. Candidates still need review.
3. Choose **3** to assess one selected source line. Use a separate lowercase alias per project and practice. Enter the original revision. Choose **1** to generate inputs, **2** for existing profile and evidence files or **3** to reopen saved inputs. The original source, line, revision and alias are needed to reopen a saved baseline.
4. Enter `SAVE` to store generated inputs, or leave blank for the current session only. A second, separate confirmation records a selected decision. Leaving a decision blank returns to the menu with the assessment open. Nothing is installed. A session-only baseline must be recreated exactly for later verification.
5. Choose **4** for quick feedback on an unexpired trial. Confirm the recorded version, unique case slug, outcome and extra minutes. The journal enforces its normal trial deadline, case uniqueness and stale confirmation checks. Choose **6** to read the [timeline](2026-12-15-learn-timeline.md) for a known alias.
6. Choose **5** with an assessment open. Select an earlier trial or revision of that exact version and enter up to 64 later tasks. For manual order, enter event positions in the displayed order, with zero for missing evidence. For test-first tasks, the guide reads request time and calculates the hash from each specified native log. See [verification limits](2026-12-15-learn-verify.md). Follow-up rows stay in memory. The dashboard reports the latest topic and screening counts and only tracks opened during this run.
7. Choose **7** only after a verification or demo. Enter a configured local loopback gateway name to rank up to three review topics. Only nonzero counts and fixed codes are included in the payload. The CLI rejects unexpected output and displays predefined explanations. A model failure leaves the original verdict available.

## Reproduce without personal records

In a disposable home, choose **3**, enter `demo-clarify`, `docs/examples/observability-guide.md`, `demo-1` and line `5`. Select input mode **1**, relevant and compatible. Use two tasks per group, a five-minute budget, two estimated minutes, a ten-point target and seven follow-up days. Enter two baseline rows `2 5 8` and `1 3 2`. The first row has an answer before implementation. The second has the answer too late. This is a fictional example. Press `q` before saving to leave no record.

Generated inputs are private files under `state/learn/` keyed by the alias and plan digests. They include criteria, numbered receipts or a manual test-first sheet with dates and revision. Existing inputs are never replaced. Use a different alias for a separate baseline. Manual scope, task eligibility and cost remain reviewer judgments. A replay cannot establish field effectiveness.
