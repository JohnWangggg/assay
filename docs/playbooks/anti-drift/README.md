# The 4-File Anti-Drift Protocol for Multi-Session AI Coding

[简体中文](README.zh.md) · [Portable Skill](skills/anti-drift-audit/SKILL.md) · [Starter Templates](templates/) · [Assay Repo](../../../README.md)

> **Spec-Driven Development (`Spec Kit`, `OpenSpec`) keeps code aligned with the spec. Execution graphs (`Beads`) keep tasks from getting lost across sessions. Neither stops your specs and multi-turn decisions from quietly drifting away from your North Star.**

Modern AI coding agents are remarkably good at staying consistent *within* a single pull request. Every PR passes tests, matches its local spec, and feels productive. Yet across 15–30 multi-turn sessions, an insidious failure mode shows up: **strategic / mission drift**.

In the real build-out of [Assay](https://github.com/JohnWangggg/assay), we hit this head-on:
- Between `v0.5.21` and `v0.5.52`, we shipped **32 consecutive micro-releases** with **1,000+ passing tests** and strong security/privacy hygiene — and **0 real cognitive-lift gains**.
- Across 11 real runs, **100% (8/8)** of applied patches were single-project defensive rule appends, and **94.5% (1,309/1,385)** of audit verdicts were `unobserved`.
- Later, in blind `v0.7` experiments, inward-only self-retro tied/lost **`3–4–3`** against a 15-line plain prompt, and only **12.5%–16.7%** (`1/8` and `2/12`) of raw PR review comments converted into static lint checks.

Even *after* we wrote a North Star document, multi-turn planning conversations still drifted — because long chat threads build a **self-justification bubble**, and coding agents naturally optimize for local smoothness and whatever you sound excited about right now.

This playbook is the minimal, zero-dependency protocol we extracted to stop that drift — without turning governance into enterprise theater.

---

## Why `AGENTS.md` + a North Star Doc Alone Fails

1. **Aspirational prose is non-falsifiable.** An agent can rationalize almost any shiny feature as "supporting the North Star."
2. **Long chats reward local momentum.** Drift happens during multi-turn brainstorming *before* any branch or PR exists.
3. **Vanity metrics hide zero real progress.** Green CI, test count, and release cadence all go up while real user outcomes sit at `0`.
4. **Settled rejections get re-litigated.** Three sessions later, a fresh agent (or a tired human) proposes the exact idea you killed last week, wearing a new name.
5. **Same-thread self-audits are biased.** Asking the agent that just spent 20 turns building Feature X whether Feature X aligns with the mission almost always returns "Yes, here's why."

---

## The 4-File Protocol (+ 1 Mechanical Test)

Add four short Markdown files (or sections) and one 40-line CI check. No daemon, no SaaS, no new framework lock-in.

### 1. Falsifiable `## Rejection tests` in `docs/NORTH_STAR.md`
Translate your mission from a slogan into **5 hard `if -> reject / defer` rules**. If a proposal trips any rule, the default answer is **no** unless a formal decision entry explicitly revises the boundary with new evidence.

Examples:
- `No core-problem anchor -> reject.`
- `Automation before observation -> defer.` (No new dashboards, feeds, or commands until real-world baseline evidence exists.)
- `Proxy claims as value -> reject.` (Never treat test count, install count, or mock green lights as proof of user outcome.)

### 2. Honest-Zero `## North Star pulse` + `Plumbing streak` in `docs/ROADMAP.md`
Pin a 5-line dashboard at the top of your roadmap. **An honest zero beats a flattering proxy.**

```markdown
## North Star pulse

Updated at each review or release. An honest zero beats a flattering proxy.

- **Active horizon:** `<current milestone>`
- **Primary real-world outcome:** `tried: 0` · `reviewed: 0` · `retained: 0` · `retired: 0`
- **Plumbing streak since last real-world observation:** `0 / 3` (at `3 / 3`, pause plumbing and run a fresh-context drift check)
- **Last drift audit:** `YYYY-MM-DD`
```

When `Plumbing streak` hits `3 / 3`, stop polishing machinery and gather real-world observation.

### 3. Append-Only `docs/DECISIONS.md` + `Fresh-context drift check`
Record only **directional boundaries and rejected attractive alternatives** — never routine code details. Never overwrite old entries; append a new `D-NNN` referencing the prior ID when evidence meets its revisit trigger.

Every `### D-NNN` entry MUST contain five non-empty fields:
- `**Decision:**`
- `**Rejected alternatives:**`
- `**Evidence:**`
- `**North Star link:**`
- `**Revisit trigger:**` (what concrete new evidence would justify reopening this)

Include the **Fresh-context drift check** trigger (before a release tag, every 5 merged PRs, before opening the next phase, or at `Plumbing streak: 3 / 3`):
- Open a **brand-new read-only session** (never reuse the implementation chat).
- Feed **only 4 isolated inputs**: `NORTH_STAR.md`, `ROADMAP.md`, latest 5 entries in `DECISIONS.md`, and `git log --oneline --stat <last_audit>..HEAD`.
- Answer 5 blunt questions and end with one verdict: `On Track`, `Yellow: Plumbing Drift`, or `Red: Mission Drift`.

### 4. Two-Tier Reading + Discussion-Stage Devil's Advocate in `AGENTS.md`
Long reading lists get skipped under context pressure. Split `AGENTS.md` into:
- **Tier 1 (30-second mandatory core — before any planning, brainstorming, or coding):** `NORTH_STAR.md#rejection-tests`, `ROADMAP.md#north-star-pulse`, and the latest 5 entries in `DECISIONS.md`.
- **Tier 2 (before coding / PRs):** full roadmap block, contributing rules, test gates.

Add a **Discussion-Stage Devil's Advocate rule**: whenever a new idea or side-track arises in chat, the agent must check `Rejection tests` immediately and raise an explicit Yellow/Red flag — *even if the user sounds excited about it*.

### 5. One Mechanical CI Contract Check
Docs rot unless CI protects their structure. Add one tiny test (see `templates/check_anti_drift.py` or Assay's `internal/cli/roadmap_test.go`) that fails CI if:
- Any `### D-NNN` entry in `docs/DECISIONS.md` is missing `Decision`, `Rejected alternatives`, `Evidence`, `North Star link`, or `Revisit trigger`, or duplicates an ID.
- `docs/NORTH_STAR.md` drops `## Rejection tests`.
- `docs/ROADMAP.md` drops `## North Star pulse` or `Plumbing streak`.

---

## Adopt in 10 Minutes

1. Copy the 4 starter files from `templates/` into your repo (`docs/NORTH_STAR.md`, `docs/ROADMAP.md`, `docs/DECISIONS.md`, plus the `AGENTS_ANTI_DRIFT.md` snippet into your `AGENTS.md` / `CLAUDE.md`).
2. Add `templates/check_anti_drift.py` (zero external dependencies) to your CI test step.
3. Install the single portable read-only skill `skills/anti-drift-audit/SKILL.md` into your agent's skill directory (e.g. `.claude/skills/anti-drift-audit/SKILL.md` or `~/.agents/skills/anti-drift-audit/SKILL.md`).
4. Next time you finish 3 plumbing PRs or start a new planning session, invoke the skill in a **fresh session** and let it audit your repo cold.

---

## Honest Limits (What This Does NOT Do)

- It does **not** replace code-level specs (`Spec Kit` / `OpenSpec`), task graphs (`Beads`), or unit/integration tests. It sits **one layer above them** to guard product direction and decision boundaries.
- It cannot force a human to be honest. If you keep editing `Plumbing streak` back to `0` or ignoring `Red: Mission Drift` verdicts, no file will save you.
- Keep it tiny. If maintaining your anti-drift system starts taking more energy than observing real users, your anti-drift system has itself become drift.

---

*Extracted from real-world fieldwork building [Assay](https://github.com/JohnWangggg/assay) — MIT licensed, fork/copy freely.*
