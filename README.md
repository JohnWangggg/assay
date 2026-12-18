<p align="center">
  <img src="docs/assets/assay.svg" alt="Assay — Local-first AI coding guard and skill evolution tool" width="100%" />
</p>

<h3 align="center">Assay external methods against real work. Keep only what earns its place.<br/>Local-first health checks, reversible guardrails, and 20K skill alerts for AI coding agents.</h3>

<p align="center">
  <strong>Local-first · Zero cloud upload · Zero token cost for checks &amp; guards · Bilingual (EN / 中文) · MIT</strong>
</p>

<p align="center">
  <a href="README.zh.md">简体中文</a> · <a href="#three-zero-friction-ways-to-start">Quickstart</a> · <a href="docs/reference.en.md#go-cli-reference">CLI Reference</a> · <a href="docs/examples/sample-outputs.md">Sample Reports</a> · <a href="docs/ROADMAP.md">Roadmap</a>
</p>

<p align="center">
  <a href="https://github.com/JohnWangggg/assay/actions/workflows/ci.yml"><img src="https://github.com/JohnWangggg/assay/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="https://github.com/JohnWangggg/assay/releases"><img src="https://img.shields.io/github/v/release/JohnWangggg/assay" alt="Latest release" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT license" /></a>
</p>

> **Works with:** Claude Code · Codex CLI · Cursor · OMP · OpenCode · Devin CLI · optional Nowledge Mem  
> **Current release:** **`v0.8.1`** — native bilingual desktop app (`Assay.app` / `assay ui`), zero-arg `assay check`, reversible `assay guard`, 20K skill truncation alerts, and Codex support.

---

## Why Assay?

| Pain point with AI coding agents | Without guardrails | With Assay (`v0.8.1`) |
|---|---|---|
| Agent skips tests or claims "fixed" without running the suite | You only notice regressions later | **`assay check`** — 5-second zero-LLM health check across recent sessions |
| Upstream `SKILL.md` quietly crosses the 20K compaction cliff | Crucial rules get silently truncated | Automatic **20K size warnings** before context compaction drops them |
| Want runtime test-first guardrails, afraid of breaking global config or looping | Too risky to wire hooks by hand | **`assay guard on`** — project-local sidecar, auto-backup, auto-pauses after 2 blocks, byte-exact restore on `guard off` |
| Upstream skill pack updates overwrite your local tweaks | Painful manual diffs | **`assay retro --upstream`** — 3-way evolution preserving `## Local Overrides` |
| Non-technical teammates bounce off 30-flag CLIs | Nobody adopts it | **Native 3-card macOS Desktop App** (`Assay.app` / `assay ui`) with EN / 中文 toggle |

<p align="center">
  <img src="docs/assets/ui-quickstart-en.png" alt="Assay three-card native desktop Quickstart view" width="92%" />
</p>

---

## Three zero-friction ways to start

### 1. Native Desktop App (Recommended for non-technical users)

Double-click **`Assay.app`** (or run `assay ui` from any terminal) — no flags, no global settings edited. Auto-detects system language (`EN` / `中文`) with a live sidebar switcher:

[Download the Apple Silicon app](https://github.com/JohnWangggg/assay/releases/tag/v0.8.1) (ad-hoc signed, not notarized). The Homebrew cask supplies the CLI: `brew install --cask johnwangggg/tap/assay` or `brew upgrade --cask assay`. The guard requires `assay` on the host PATH. [Report a confusing step](https://github.com/JohnWangggg/assay/issues/new?template=bug_report.md) with the version in Quickstart, not private logs.

1. **Latest session:** choose a project and compare full-suite passes, targeted-only checks and unverified or failing edits. Local, read-only, no model calls.
2. **Project guard:** review the host and file before confirming a change. If you edit the guarded file later, restoration stops for manual review.
3. **Skill cache and history:** distinguish approaching 20K from reaching the threshold. Rollback requires confirmation and applies to the latest global batch, not just this project.

Build `Assay.app` locally on macOS (zero external dependencies):

```bash
bash scripts/package_macos_app.sh --install
open ~/Applications/"Assay.app"
```

### 2. One-line terminal health check

```bash
# Auto-discover recent Claude Code / Codex / OMP sessions (read-only, zero tokens)
assay check

# Turn on reversible project-local guardrails (auto-backed up; never edits global config)
assay guard on

# Remove cleanly and restore pre-guard file byte-for-byte
assay guard off
```

### 3. Conversational check inside Claude Code / Codex / Cursor

```bash
assay trigger install
```

Then simply ask your agent in plain language: *"Check my latest coding session for skipped tests"* or *"Are my guardrails on?"*  
**Hard boundary:** the embedded trigger skill is strictly read-only — an agent is never allowed to run `assay apply`, `assay rollback`, `assay guard on`, or `assay guard off` on itself.

---

## Frequently Asked Questions

- **Will this modify my global `~/.claude/settings.json` or `~/.codex/hooks.json`?**  
  **No.** `assay guard on` writes only project-local sidecar files (`.claude/settings.local.json`, `.codex/hooks.json`, or `.omp/extensions/assay-d4-hook.mjs`), snapshots any existing file first, refuses symlinks, and restores original bytes verbatim on `assay guard off`.
- **Will the guardrail trap my agent in an infinite retry loop?**  
  **No.** Every deterministic hook carries a built-in circuit breaker (`--max-blocks 2` by default) and `stop_hook_active` anti-recursion protection. Compliant agents see **0 blocks**; repeated blocks pause automatically instead of hanging.
- **Does `assay check` or `assay ui` upload my source code or chat logs?**  
  **No.** Health checks, guardrails, 20K skill checks, and the desktop app run 100% locally with zero LLM calls and zero network upload.

---

## Upstream skill evolution & empirical evidence

Assay also compares your real work against community skill packs (such as [obra/superpowers](https://github.com/obra/superpowers), [anthropics/skills](https://github.com/anthropics/skills), and [samber/cc-skills-golang](https://github.com/samber/cc-skills-golang)) so you can borrow only the steps that hold up on real tasks — and keep your `## Local Overrides` intact when upstreams evolve.

<details>
<summary><strong>Upstream diff, 3-way evolution &amp; rollback commands</strong></summary>

```bash
assay doctor
assay sync --diff
assay retro --upstream superpowers --days 7 --out review.md --emit-report upgrades.json

# Only after reviewing a non-empty proposal:
assay apply upgrades.json
assay history
# Undo local writes byte-for-byte using a stamp from history:
# assay rollback <stamp>
```

Adopt a single skill with a dry-run preview first (for nested community metadata, see `--normalize-metadata` in the [CLI reference](docs/reference.en.md#go-cli-reference)):

```bash
assay adopt superpowers/test-driven-development --dry-run
assay adopt superpowers/test-driven-development
```

</details>

<details>
<summary><strong>Build from source or run the zero-config offline learning demo</strong></summary>

From a checkout with the [required Go toolchain](go.mod):

```bash
CGO_ENABLED=0 go build -o bin/assay ./cmd/assay
./bin/assay --version
```

Try the built-in fictional learning demo with zero setup, zero model, and zero personal logs:

```bash
./bin/assay learn --lang en
```

Or run `assay --help` to see the grouped `Quickstart` vs. `Advanced & Automation` command tree.

</details>

<details>
<summary><strong>Empirical validation &amp; research notes (107 community skills · 88 sandbox episodes)</strong></summary>

- **88 multi-turn defect sandbox episodes** across local 7B and frontier models showed that deterministic circuit-breaker gates (`D4`) raised valid test-first reproduction from `3/8` to `7/8` on 7B at `74.8%` fewer input tokens while staying completely silent (`0` blocks, `8/8` strict pass) on compliant runs ([execution study](docs/experiments/2026-12-16-execution.md), [circuit-breaker follow-up](docs/experiments/2026-12-17-execution-v3.md)).
- **Multi-language real-session fieldwork** validated deterministic `--trace-audit` across Swift, Go, Python, TypeScript/Vue, Rust/TSX, JavaScript, and Codex rollouts ([fieldwork notes](docs/experiments/2026-12-17-trace-audit-multilang.md)).
- **107-skill corpus audit** across six community repositories separated adoptable steps (`27`), already-practiced habits (`27`), adapt-first guides (`22`), and out-of-scope packs (`31`) ([pinned replay](docs/experiments/2026-12-14-method-corpus.md), [methods](docs/METHODOLOGY_OBSERVATION.md)).

</details>

---

## Safety & Trust Model

External skill text is treated as untrusted input. Static scanning, project privacy boundaries, redaction, symlink refusal, atomic file writes, and human-only write approval stay enforced across CLI, MCP, and desktop UI.

[Safety guarantees](docs/reference.en.md#key-invariants) · [Four-target compilation contract](docs/reference.en.md#the-four-target-compilation-contract) · [CLI Reference](docs/reference.en.md#go-cli-reference) · [Security Policy](SECURITY.md)

---

## Share a counterexample

When did following a popular AI coding rule make your real work *worse*? [Open a sanitized issue](https://github.com/JohnWangggg/assay/issues/new) with the task, the outside advice, your constraint, and what happened next (no private traces or identifiers).

[North Star](docs/NORTH_STAR.md) · [Roadmap](docs/ROADMAP.md) · [Decision Ledger](docs/DECISIONS.md) · [Anti-Drift Playbook](docs/playbooks/anti-drift/README.md) · [Learning Loop](docs/LEARNING_LOOP.md) · [Contributing](CONTRIBUTING.md) · [Releases](https://github.com/JohnWangggg/assay/releases) · [MIT License](LICENSE)
