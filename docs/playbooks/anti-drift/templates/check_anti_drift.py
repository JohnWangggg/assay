#!/usr/bin/env python3
"""Zero-dependency CI contract check for the 4-File Anti-Drift Protocol.

Usage:
    python3 check_anti_drift.py [repo_root]
"""

from __future__ import annotations

import pathlib
import re
import sys

REQUIRED_DECISION_FIELDS = (
    "**Decision:**",
    "**Rejected alternatives:**",
    "**Evidence:**",
    "**North Star link:**",
    "**Revisit trigger:**",
)


def read_text(root: pathlib.Path, rel: str) -> str:
    p = root / rel
    if not p.is_file():
        raise SystemExit(f"FAIL: missing required file {rel}")
    return p.read_text(encoding="utf-8")


def check_anchors(root: pathlib.Path) -> list[str]:
    errors: list[str] = []
    north_star = read_text(root, "docs/NORTH_STAR.md")
    if "## Rejection tests" not in north_star:
        errors.append("docs/NORTH_STAR.md is missing '## Rejection tests'")

    roadmap = read_text(root, "docs/ROADMAP.md")
    if "## North Star pulse" not in roadmap:
        errors.append("docs/ROADMAP.md is missing '## North Star pulse'")
    if "Plumbing streak" not in roadmap:
        errors.append("docs/ROADMAP.md is missing 'Plumbing streak' counter")
    return errors


def check_decisions(root: pathlib.Path) -> list[str]:
    errors: list[str] = []
    lines = read_text(root, "docs/DECISIONS.md").splitlines()
    id_re = re.compile(r"^### (D-\d+)\b")
    seen: set[str] = set()
    count = 0

    for i, line in enumerate(lines):
        m = id_re.match(line)
        if not m:
            continue
        count += 1
        did = m.group(1)
        if did in seen:
            errors.append(f"duplicate decision ID {did} in docs/DECISIONS.md")
        seen.add(did)

        end = len(lines)
        for j in range(i + 1, len(lines)):
            if lines[j].startswith("### ") or lines[j].startswith("## "):
                end = j
                break
        block = lines[i + 1 : end]
        for field in REQUIRED_DECISION_FIELDS:
            found = False
            for bl in block:
                idx = bl.find(field)
                if idx >= 0 and bl[idx + len(field) :].strip():
                    found = True
                    break
            if not found:
                errors.append(f"{line!r} in docs/DECISIONS.md is missing non-empty {field}")

    if count == 0:
        errors.append("docs/DECISIONS.md has no '### D-NNN' entries")
    return errors


def main() -> int:
    root = pathlib.Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else pathlib.Path.cwd()
    errors = check_anchors(root) + check_decisions(root)
    if errors:
        for err in errors:
            print(f"FAIL: {err}", file=sys.stderr)
        return 1
    print("OK: anti-drift anchors and decision ledger contracts intact")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
