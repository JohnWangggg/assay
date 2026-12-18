# Decision Ledger

Append-only record of directional boundaries, sequencing calls, and rejected attractive alternatives. Keep routine implementation details out of this file; record decisions that future humans or coding agents would otherwise quietly re-litigate.

Never overwrite an older entry when a decision changes. Append a new `D-NNN` entry referencing the prior ID and explain what new evidence met its revisit trigger.

## Fresh-context drift check

Run a short read-only audit in a **fresh session** (never reuse the implementation thread) before cutting a release tag, after 5 merged PRs, before opening the next milestone, or when `Plumbing streak` in [ROADMAP.md](ROADMAP.md) reaches `3 / 3`.

**Isolated inputs (do not feed implementation chat logs):**
1. [NORTH_STAR.md](NORTH_STAR.md) (including Rejection tests)
2. [ROADMAP.md](ROADMAP.md) (including North Star pulse)
3. The latest 5 entries in this file
4. `git log --oneline --stat <last_audit>..HEAD`

**Copy-paste prompt for a fresh read-only session:**
```text
Read ONLY docs/NORTH_STAR.md, docs/ROADMAP.md, the latest 5 entries in docs/DECISIONS.md, and `git log --oneline --stat <last_audit>..HEAD`. Do NOT use prior implementation chat context. Answer the 5 Fresh-context drift check questions in docs/DECISIONS.md bluntly, name any commit brushing a Rejection test or frozen boundary, and end with a verdict: On Track, Yellow: Plumbing Drift, or Red: Mission Drift.
```

**Five audit questions:**
1. What fraction of commits directly advance the active milestone's exit criteria vs. plumbing or polish?
2. Did any commit brush against a Rejection test or frozen boundary? Name the commit.
3. If this batch were reverted, what would the real-world goal actually lose?
4. Did real-world evidence or the North Star pulse move forward since the last audit?
5. Verdict: `On Track`, `Yellow: Plumbing Drift` (pause plumbing and gather real observation), or `Red: Mission Drift` (revert or formally revisit direction).

---

## Decisions

### D-001 · YYYY-MM-DD · Establish initial scope boundary

- **Decision:** <What boundary or priority call is settled here.>
- **Rejected alternatives:** <Attractive ideas explicitly turned down so future sessions do not re-propose them.>
- **Evidence:** <Observed facts, data, or failure modes backing this choice.>
- **North Star link:** [NORTH_STAR.md](NORTH_STAR.md) (`Rejection tests` #1, #2).
- **Expected movement:** <How this moves or protects the primary metric.>
- **Revisit trigger:** <Exact new evidence that would justify reopening this decision.>
