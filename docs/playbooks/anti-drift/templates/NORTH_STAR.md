# <Project Name> · North Star

**<One sentence: who you help, what changes in their real work, and how you know it worked.>**

## Why this exists

<2–4 sentences describing the core problem you refuse to lose sight of.>

## What counts as progress

Our primary measure is **<one real-world outcome metric — not test count, LOC, or install count>**.
An honest zero beats a flattering proxy.

## Rejection tests

Use these during planning and before coding. If a proposal triggers any rule below, reject or defer it unless a new entry in [DECISIONS.md](DECISIONS.md) explicitly revises the boundary with new evidence.

1. **No core-problem anchor -> reject.** If a non-bugfix change does not directly improve `<core loop>` or its real-world measurement, it does not belong here.
2. **Automation before observation -> defer.** Until the current milestone publishes real-world baseline evidence, defer net-new commands, dashboards, schedulers, or catalog expansion; prioritize crashes, security/privacy defects, and observation blockers only.
3. **Proxy claims as value -> reject.** Reject any feature, benchmark claim, or copy that treats test count, commit count, install count, or mock green lights as proof of real user value.
4. **Upstream/downstream duplication -> reject.** Do not rebuild capabilities already owned by `<adjacent tool A>` or `<adjacent tool B>`.
5. **Silent or irreversible reach -> reject.** Reject any change that bypasses explicit user confirmation or breaks clean rollback.
