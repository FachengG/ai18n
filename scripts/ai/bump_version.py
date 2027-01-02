#!/usr/bin/env python3
"""Bump current-version references in tracked repository files.

Usage: python3 scripts/ai/bump_version.py <old-version> <new-version>

Updates current release metadata version strings (npm package/catalog headings) while keeping install commands at @latest
files while preserving historical sections in docs/CHANGELOG.md.
"""
import subprocess
import sys
from pathlib import Path

if len(sys.argv) != 3:
    raise SystemExit("usage: bump_version.py <old-version> <new-version>")
old, new = sys.argv[1].lstrip("v"), sys.argv[2].lstrip("v")
root = Path(__file__).resolve().parents[2]
files = subprocess.check_output(["git", "ls-files"], cwd=root, text=True).splitlines()
skip_prefixes = ("docs/CHANGELOG.md", "suggestions-from-other-agents/", "plans/", "go.mod", "go.sum")
changed = []
for rel in files:
    if rel.startswith(skip_prefixes):
        continue
    p = root / rel
    try:
        text = p.read_text()
    except (UnicodeDecodeError, IsADirectoryError, FileNotFoundError):
        continue
    if old not in text:
        continue
    updated = text.replace(f"v{old}", f"v{new}").replace(old, new)
    if updated != text:
        p.write_text(updated)
        changed.append(rel)
print(f"updated {len(changed)} files: {old} -> {new}")
for rel in changed:
    print(f"  {rel}")
