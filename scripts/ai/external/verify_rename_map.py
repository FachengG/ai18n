#!/usr/bin/env python3
"""Verify a convert --rename-map covers legacy Go generated variable refs."""
import json, re, sys
from pathlib import Path

if len(sys.argv) != 3:
    raise SystemExit("usage: verify_rename_map.py <project-dir> <test-dir>")
repo = Path(sys.argv[1])
test = Path(sys.argv[2])
old_gen = (test / "legacy-original/messages_gen.go").read_text()
var_to_old = {}
for m in re.finditer(r'// (\S+) is .*\(([^()]+)\)\.\s*$', old_gen, re.M):
    var_to_old[m.group(1)] = m.group(2).strip()
if not var_to_old:
    raise SystemExit("verify_rename_map: no generated variables parsed from legacy messages_gen.go")
rename = json.loads((test / "rename-map.json").read_text())
tag_map = rename.get("tag_map", {})
var_by_tag = {x["new_tag"]: x["new_variable"] for x in rename.get("mappings", [])}
pat = re.compile(r'i18n\.([A-Za-z_][A-Za-z0-9_]*)')
seen = {}
for base in ("internal", "cmd"):
    root = repo / base
    if not root.exists():
        continue
    for p in root.rglob("*.go"):
        text = p.read_text(errors="ignore")
        for m in pat.finditer(text):
            name = m.group(1)
            if name in var_to_old:
                seen[name] = seen.get(name, 0) + 1
if not seen:
    raise SystemExit("verify_rename_map: no legacy generated refs found in Go sources")
missing = []
for name, count in seen.items():
    old = var_to_old[name]
    new = tag_map.get(old)
    new_var = var_by_tag.get(new) if new else None
    if not new_var:
        missing.append((name, old, new))
new_gen = test / "backend/i18n/messages_gen.go"
absent = []
if new_gen.exists():
    gen_text = new_gen.read_text()
    for name in seen:
        new = tag_map.get(var_to_old[name])
        nv = var_by_tag.get(new) if new else None
        if nv and (nv + " = MessageKey") not in gen_text:
            absent.append(nv)
if missing or absent:
    raise SystemExit(f"verify_rename_map: unresolved={missing[:5]} absent_from_generated={absent[:5]}")
print(f"rename map covers {sum(seen.values())} refs across {len(seen)} unique legacy vars (map entries={len(rename.get('mappings', []))})")
