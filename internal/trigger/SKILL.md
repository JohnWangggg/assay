---
name: assay
description: Conversational entry point for Assay. Check your latest coding session for skipped tests or repeated rework, inspect upstream skill updates and 20K compaction risk, check project guardrail status, or run a session collision — all read-only, then hand any config or skill write back to the human in a terminal. Use when the user asks to check their recent session, inspect skills, see if guardrails are on, or learn from repeated errors.
tags: [meta, assay, guardrail, health-check]
---

# Assay

Thin, read-only conversational front door. It runs **read-only** Assay checks and
explains the results in plain language, then hands every write back to the human: the
terminal owns approval and guardrail toggles, because an agent changing or approving its
own guardrails is 球员兼裁判.

## Pick the right read-only path

### 1. Quick session health check (default for "体检 / check my session / 有没有跳过测试")

Run the zero-argument, zero-LLM read-only audit on the most recent matching session:

```bash
assay check --last --yes --json
```

Read the JSON output (`status`, `source`, `project_name`, `guard_active`, `trace_audit`,
`skill_warnings`, `next_hint`) and summarize it in plain, friendly language matching the
user's language:
- how many production edits were verified by tests vs. skipped (`prod_epochs`, `unverified`, `rework_epochs`);
- whether any cached upstream skills exceed the 20 KB compaction budget (`skill_warnings`);
- whether the project guardrail is currently on or off (`guard_active`).

Never print raw filesystem paths from `~/.claude`, `~/.codex`, or `~/.omp` back to the user.

### 2. Upstream skill updates & 20K compaction risk ("检查 skill 更新 / skill 太长")

Run a read-only upstream diff:

```bash
assay sync --diff --json
```

Summarize which upstream skills changed or triggered a `compaction_truncation_risk` (> 20 KB)
warning, without editorializing.

### 3. Project guardrail status ("守卫开了吗 / 开启守卫 / 关闭守卫")

Check status read-only:

```bash
assay guard status --json
```

Report whether the current project's D4 verification guard is ON or OFF. If the user wants
to enable or disable it, stop and hand them the one-line terminal command:

```
Turn on in your terminal:   assay guard on
Turn off (full restore):    assay guard off
```

### 4. Session collision after repeated errors ("刚才反复报错，帮我总结成经验")

1. Find the current session log. For Claude Code it is
   `~/.claude/projects/<encoded-cwd>/<session-id>.jsonl` where `<encoded-cwd>` is
   the working directory with `/` replaced by `-`. If the path is not obvious, ask
   the user for it rather than guessing a file: `assay collide --session` refuses an
   unknown path.

2. Execute the collision for this one session:

   ```bash
   assay collide --session <session.jsonl> --json
   ```

   It exits non-zero when there is nothing worth colliding — that is a pass, not a
   failure. A quiet session must stay quiet (Anti-Fluff).

3. Read the report and summarize for the human, in this order:
   - each accepted collision: `skill_name`, `collision_type`, `confidence`;
   - the one-line `rationale` and the `evidence_refs` it cites;
   - the diff, if any. Do not editorialize.

4. Stop. Tell the human:

   ```
   Review and apply it yourself in a terminal:  assay apply
   ```

## Hard boundary (never cross)

**Never** execute `assay apply`, `assay adopt`, `assay rollback`,
`assay guard on`, or `assay guard off` yourself, and never edit files under
`~/.claude/skills/`, `~/.agents/skills/`, `.claude/settings.local.json`,
`.codex/hooks.json`, `.omp/extensions/`, `AGENTS.md`, `.cursor/rules/`, or Nowledge Mem
directly. Those writes belong exclusively to the human in their own terminal.
