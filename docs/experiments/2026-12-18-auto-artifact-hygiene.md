# Fieldwork: Auto-Generated Artifact Hygiene & Real-Machine `v0.8.0` Verification (2026-12-18)

> **Sanitized public record.** All private project names, local file paths, and personal identifiers have been generalized for public-repository hygiene. Full pre-change backups remain local and reversible.

## 1. Real-Machine `v0.8.0` Installation & Safety Verification

Before auditing local agent artifacts, we verified the fresh-install user path on macOS (Apple Silicon):

- **Homebrew Cask install:** `brew install --cask johnwangggg/tap/assay` succeeded cleanly (`assay version 0.8.0`).
- **Zero-config discovery:** `assay check` discovered recent local OMP sessions without `assay init` and flagged **7 cached upstream skills** approaching or exceeding the `20,000`-byte compaction cliff (`claude-api` `114,980 B`, `skill-creator` `33,168 B`, `pptx` `28,365 B`, `algorithmic-art` `19,769 B`, `subagent-driven-development` `19,740 B`, `codeql` `18,600 B`, `executing-plans` `18,364 B`).
- **Reversible guard roundtrip:** `assay guard on` → `status` → `off` enforced interactive confirmation on both enable and disable and restored an existing `.claude/settings.local.json` **byte-for-byte** (identical SHA256 before and after).
- **Home migration:** Copying legacy local state into `~/.assay` passed zero-argument `assay doctor` with `12 ok, 7 warn, 0 fail`.

## 2. Empirical Audit Across Four Auto-Generated Local Stores

Modern AI coding hosts and memory tools increasingly auto-generate **memories, crystals, candidate skills, and always-on context rules** from daily usage. Auditing four live local stores on a real developer workstation surfaced stark signal-to-noise degradation:

| Auto-Generated Store | Before Audit | Core Findings | Reversible Action Taken | Measured After |
|---|---|---|---|---|
| **Always-on Context Rules** (local memory store) | `49` rules (`27` active + `22` draft); startup `Context Bundle` `rule_stack = 31,600 B`, `rendered_markdown = 16,364 B` | **`45/49` (`91.8%`)** were single-project implementation details (ports, UI hex codes, domain-specific test rules), retired repo names, or one-off personal notes sitting in the default global space | Backed up full JSON; retained `2` + enabled `2` cross-project rules (`4` active total); reversibly archived `45` (`status=archived`) | `rule_stack = 4,458 B` (**`-85.9%`**), `rendered_markdown = 4,229 B` (**`-74.2%`**) |
| **Auto-Extracted Candidate Skills** (local memory store) | `31` real non-test items (`2` promotable, `28` candidate, `1` zero-evidence draft) | **`25/30` (`83.3%`)** were single-project workflows or overlapped existing canonical/upstream skills; `1` draft had `0` evidence | Dismissed `25` with explicit audit rationale; archived `1` unproven draft; kept `5` genuinely cross-project candidates for on-demand validation | `5` cross-project candidates retained; `0` unproven skills pushed globally |
| **Host Personal Skills** (desktop assistant skills dir) | `26` enabled personal skills | **`12/26` (`46.2%`)** degraded context or quality: `2` exceeded the `20,000 B` compaction cliff (`23,823 B`, `22,362 B`), `3` targeted a retired repo name, `1` duplicated a leaner read-only audit skill (`9,063 B` vs `4,565 B`), `6` were one-off/single-project workflows | Reversibly disabled `12` via host API (`enabled: false`, files preserved on disk); retained `14` core/reusable skills | `14` active personal skills (`0` over `20,000 B`) |
| **Host Auto-Crystallization Backpack vs. Multi-Source Graph Crystals** | Host backpack: `9` items (`3` formal, `6` candidate); Graph crystals: `8` records (`5` unique themes + `3` versioned predecessors) | Host frequency-based crystallization produced `2` generic-word noise candidates, `1` recurring check-in template false positive (`formal`), and `1` stale single-project snapshot (`formal`). In contrast, multi-source graph crystals that stay out of the startup prompt were high quality (`5/5` themes) | Refined and confirmed `1` mature rule crystal; refreshed `1` active entity; set `5` stale/ambiguous items `dormant`; cancelled `2` generic-word noise candidates; kept all `8` graph crystals intact | `2` active formal host crystals; `5/5` graph crystal themes preserved |

## 3. Five Systemic Failure Modes of Auto-Generators

1. **Global Scope Leak:** Single-project details (hardcoded ports, UI colors, narrow test rules, one-off personal notes) silently promote into global/default spaces and bloat every future session.
2. **Frequency / Template False Positives:** Term-frequency triggers crystallize generic platform nouns or recurring cron check-in prompts as if they were actionable domain knowledge.
3. **Silent 20K Compaction Overflow:** Auto-generated personal skills accumulate prose past host compaction limits (`>20,000 B`) with no size gate.
4. **Rename & Stale-Snapshot Decay:** Renaming a repository or closing a sprint leaves zombie rules, skills, and stale status snapshots active indefinitely.
5. **Cross-Tool Duplication:** Separate hosts each maintain isolated candidate pools, re-proposing procedures already covered by canonical skills or upstream community packs.

## 4. Product Implication & Strict Claim Boundary

- **Strategic clarity:** Other tools are increasingly capable **generators** of memories, crystals, skills, and rules. Assay's durable advantage is serving as the **cross-tool Verifier & Scope Refiner** above them — auditing auto-generated artifacts against real traces, scope boundaries, size limits, and external benchmarks so only practices that earn their place survive.
- **Honest separation of claims:** This fieldwork demonstrates immediate, measurable **context-hygiene and scope-leak reduction** (`-85.9%` startup rule payload) on real local artifacts. It does **not** claim or substitute for `P0`'s longitudinal 7-day bug-rework outcome, which remains tracked separately in [ROADMAP.md](../ROADMAP.md#north-star-pulse).
