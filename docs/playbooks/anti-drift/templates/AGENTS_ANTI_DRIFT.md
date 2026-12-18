<!-- Drop this snippet into your repository's AGENTS.md (or CLAUDE.md) -->

## Mandatory Reading Order (Two-Tier)

**Tier 1 — 30-second mandatory core (before any planning, multi-turn brainstorming, or coding):**
1. `docs/NORTH_STAR.md#rejection-tests` (hard reject/defer boundaries)
2. `docs/ROADMAP.md#north-star-pulse` (active milestone, honest-zero counts, plumbing streak)
3. Latest 5 entries in `docs/DECISIONS.md` (settled boundaries, rejected alternatives, revisit triggers)

**Tier 2 — Deep context (before creating a branch or opening a PR):**
4. Full `docs/NORTH_STAR.md` & active milestone in `docs/ROADMAP.md`
5. Project contributing/testing rules

## Alignment Gate (Planning AND Pre-Coding)

**Discussion-stage devil's-advocate rule:** Most mission drift happens during multi-turn brainstorming before any code is written. Whenever a new idea, side-track, or scope shift comes up in conversation, check it against `docs/NORTH_STAR.md#rejection-tests` and `docs/DECISIONS.md` immediately. If it triggers a rule, raise an explicit Yellow/Red flag and recommend rejecting or deferring — even if the proposal sounds exciting — unless the maintainer explicitly appends a new `D-NNN` entry with new evidence.
