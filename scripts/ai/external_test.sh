#!/usr/bin/env bash
# Validate ai18n against sibling projects without leaving artifacts behind.
# Usage: scripts/ai/external_test.sh <project-dir> [project-dir...]
# Modes are detected from project layout:
#   - modules: frontend/src/i18nCatalog/*.ts + internal/i18n/manifest.json
#   - legacy:  internal/i18n/manifest.json + frontend/src/i18n/{en-US,zh-CN}.ts
# Legacy mode resolves the catalog seed from the manifest seed when present,
# else the I18NStructuredSeed backtick constant in
# internal/handyidcfg/handyidcfg.go, else AI18N_LEGACY_SEED; if none exists it
# fails with a clear message.
set -euo pipefail
if [[ $# -lt 1 ]]; then
  echo "usage: scripts/ai/external_test.sh <project-dir> [project-dir...]" >&2
  exit 2
fi
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
HELPERS="$ROOT/scripts/ai/external"
TMP="$ROOT/tmp"
mkdir -p "$TMP/bin"
BIN="$TMP/bin/ain"
CGO_ENABLED=0 go build -trimpath -o "$BIN" "$ROOT/cmd/ain"

declare -a TARGETS=()
for raw in "$@"; do
  if [[ ! -d "$raw" ]]; then
    echo "not a directory: $raw" >&2
    exit 2
  fi
  abs="$(cd "$raw" && pwd)"
  TARGETS+=("$abs")
done

cleanup_target() {
  local target="$1"
  rm -f "$target/.ai18n-test.yaml"
  rm -rf "$target/ai18n-test"
  rm -rf "$target/frontend/ai18n-test"
}
cleanup() {
  local target
  for target in "${TARGETS[@]}"; do
    cleanup_target "$target"
  done
}
trap cleanup EXIT

for dir in "${TARGETS[@]}"; do
  name="$(basename "$dir")"
  if [[ -e "$dir/.ai18n-test.yaml" || -e "$dir/ai18n-test" || -e "$dir/frontend/ai18n-test" ]]; then
    echo "[$name] refusing: test artifacts already exist (.ai18n-test.yaml, ai18n-test, or frontend/ai18n-test)" >&2
    exit 1
  fi
  before="$(cd "$dir" && git status --porcelain 2>/dev/null || true)"
  mode=""
  if [[ -d "$dir/frontend/src/i18nCatalog" && -f "$dir/internal/i18n/manifest.json" ]]; then
    mode="modules"
  elif [[ -f "$dir/internal/i18n/manifest.json" && -f "$dir/frontend/src/i18n/en-US.ts" && -f "$dir/frontend/src/i18n/zh-CN.ts" ]]; then
    mode="legacy"
  else
    echo "[$name] unsupported layout (need i18nCatalog or legacy TS catalogs)" >&2
    exit 2
  fi
  echo "== [$name] mode=$mode =="
  if [[ "$mode" == "modules" ]]; then
    node "$HELPERS/prep_catalog_modules.mjs" "$dir"
    (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml init --source-locale en-US --locale-format i18n --locale-layout bundle --manifest ai18n-test/catalog/manifest.json --locales ai18n-test/catalog/locales --locations-db none >/dev/null)
    (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml add --batch-file ai18n-test/batch.ndjson --no-prompt --no-generate --json > ai18n-test/add-report.json)
    (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml generate > ai18n-test/generate.log)
  else
    node "$HELPERS/prep_legacy_catalog.mjs" "$dir"
    prefix="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("tag_prefix",""))' "$dir/ai18n-test/backend/i18n/manifest.json")"
    seed=""
    if [[ -f "$dir/ai18n-test/seed.txt" ]]; then
      seed="$(cat "$dir/ai18n-test/seed.txt")"
    fi
    if [[ -z "$seed" ]]; then
      echo "[$name] legacy seed resolution failed (manifest seed, I18NStructuredSeed, or AI18N_LEGACY_SEED)" >&2
      exit 2
    fi
    convert_args=(--to i18n --layout bundle --strip-tag-prefix "$prefix" --scope backend --replace --rename-map ai18n-test/rename-map.json --seed "$seed" --json)
    (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml convert "${convert_args[@]}" > ai18n-test/convert-report.json)
    (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml migrate ai18n-test/legacy-frontend.json --scope frontend --no-generate --mapping-out ai18n-test/frontend-mapping.json --json > ai18n-test/migrate-report.json)
    (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml update > ai18n-test/update.log)
    (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml generate > ai18n-test/generate.log)
    python3 "$HELPERS/verify_rename_map.py" "$dir" "$dir/ai18n-test"
    python3 - "$dir/ai18n-test/migrate-report.json" <<'PY'
import json, sys
r = json.load(open(sys.argv[1]))
groups = r.get("source_collisions", [])
conflicts = sum(1 for g in groups if g.get("conflicts"))
print(f"migrate: added={r.get('added')} existing={r.get('existing')} collisions={len(groups)} conflict_groups={conflicts} mappings={len(r.get('mappings', []))}")
PY
  fi

  # Validation, scan, generated Go runtime, and TypeScript/Vue SSR runtime checks.
  (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml check --json > ai18n-test/check.json)
  (cd "$dir" && "$BIN" --root . --config .ai18n-test.yaml scan --json > ai18n-test/scan.json)
  python3 - "$dir/ai18n-test/check.json" "$dir/ai18n-test/scan.json" <<'PY'
import json, sys
c = json.load(open(sys.argv[1]))
s = json.load(open(sys.argv[2]))
if c.get("violations"):
    raise SystemExit(f"check violations: {c['violations'][:5]}")
if s.get("errors"):
    raise SystemExit(f"scan errors: {s['errors'][:5]}")
print(f"check: messages={c['messages']} frontend_usages={c.get('frontend_usages',0)} dynamic={c.get('frontend_dynamic_usages',0)} frontend_used={c.get('frontend_used',0)} unused={c.get('unused',0)}")
print(f"scan: files={s['files']} errors=0 warnings={len(s.get('warnings',[]))}")
PY
  python3 - "$dir" "$mode" <<'PY2'
import json, re, sys
from pathlib import Path
repo = Path(sys.argv[1]); mode = sys.argv[2]
manifest = repo / ("ai18n-test/catalog/manifest.json" if mode == "modules" else "ai18n-test/backend/i18n/manifest.json")
doc = json.loads(manifest.read_text())
expected = sum(1 for m in doc.get("messages", []) if m.get("scope") in ("backend", "shared"))
go_file = repo / "ai18n-test/backend/i18n/messages_gen.go"
if not go_file.exists():
    raise SystemExit("scoped go_output file missing")
count = len(re.findall(r"= MessageKey\{", go_file.read_text()))
if count != expected:
    raise SystemExit(f"go_output scope filter mismatch: {count} != {expected}")

def read_yaml_seed(text):
    match = re.search(r"^seed\s*:[ \t]*(.*)$", text, re.M)
    if not match:
        return None
    raw = match.group(1).strip()
    if not raw or raw.startswith("#"):
        return ""
    if raw.startswith('"'):
        try:
            value, _ = json.JSONDecoder().raw_decode(raw)
            return str(value)
        except Exception:
            return raw.strip('"')
    if raw.startswith("'"):
        body = raw[1:]
        if body.endswith("'"):
            body = body[:-1]
        return body.replace("''", "'")
    return re.sub(r"[ \t]+#.*$", "", raw).strip().strip("\"'")

config_seed = read_yaml_seed((repo / ".ai18n-test.yaml").read_text())
manifest_seed = doc.get("seed")
if not manifest_seed:
    raise SystemExit("manifest seed missing after convert")
if config_seed != manifest_seed:
    raise SystemExit(f"config seed does not match manifest seed: config={config_seed!r} manifest={manifest_seed!r}")
print(f"go_output scope filter: {count} messages; config seed persisted")
# Also verify namespace_manifest canonical hashes with an independent Python implementation.
manifest_path = repo / ("ai18n-test/server/namespaces.json" if mode == "modules" else "ai18n-test/backend/namespaces.json")
ns_doc = json.loads(manifest_path.read_text())
if ns_doc.get("locale_hash_format") != "ai18n-cjson-v1":
    raise SystemExit("namespace_manifest missing locale_hash_format")
def canon_str(text):
    out = ['"']
    for ch in text:
        o = ord(ch)
        if ch == '"': out.append('\\"')
        elif ch == '\\': out.append('\\\\')
        elif o < 0x20: out.append('\\u%04x' % o)
        else: out.append(ch)
    out.append('"')
    return ''.join(out)
def canon_slice(values):
    return '{' + ','.join(canon_str(k) + ':' + canon_str(values[k]) for k in sorted(values)) + '}'
import hashlib
checked = 0
for ns in ns_doc.get("namespaces", []):
    for locale, values in ns.get("locales", {}).items():
        got = ns.get("locale_hashes", {}).get(locale)
        want = hashlib.sha256(canon_slice(values).encode("utf-8")).hexdigest()
        if got != want:
            raise SystemExit(f"python canonical hash mismatch {ns.get('name')}/{locale}: {got} != {want}")
        checked += 1
print(f"python canonical hashes verified: {checked}")
PY2
  "$HELPERS/run_go_runtime_test.sh" "$dir/ai18n-test/backend/i18n"
  echo "[$name] go runtime tests: ok"

  tsc="$dir/frontend/node_modules/.bin/tsc"
  if [[ -x "$tsc" ]]; then
    mkdir -p "$dir/frontend/ai18n-test"
    if [[ "$mode" == "modules" ]]; then
      include='"i18n/*.ts"'
    else
      include='"i18n/messages.ts", "i18n/keyMap.ts"'
    fi
    cat > "$dir/frontend/ai18n-test/tsconfig.json" <<EOF
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "moduleResolution": "bundler",
    "strict": true,
    "skipLibCheck": true,
    "outDir": "dist",
    "rootDir": "i18n"
  },
  "include": [$include]
}
EOF
    (cd "$dir/frontend" && "$tsc" -p ai18n-test/tsconfig.json)
    echo "[$name] TypeScript strict compile: ok"
    if [[ -d "$dir/frontend/node_modules/@vue/server-renderer" && -d "$dir/frontend/node_modules/vue" ]]; then
      cp "$HELPERS/verify_vue_runtime.mjs" "$dir/frontend/ai18n-test/verify_vue_runtime.mjs"
      printf '{"type":"module"}\n' > "$dir/frontend/ai18n-test/package.json"
      (cd "$dir/frontend" && node ai18n-test/verify_vue_runtime.mjs "$dir" "$mode")
    fi
  else
    echo "[$name] TypeScript compiler not installed; skipped tsc/Vue runtime smoke"
  fi

  cleanup_target "$dir"
  if [[ -e "$dir/.ai18n-test.yaml" || -e "$dir/ai18n-test" || -e "$dir/frontend/ai18n-test" ]]; then
    echo "[$name] cleanup left test artifacts behind" >&2
    exit 1
  fi
  after="$(cd "$dir" && git status --porcelain 2>/dev/null || true)"
  if [[ "$before" != "$after" ]]; then
    echo "[$name] working tree status changed after cleanup:" >&2
    diff <(printf '%s\n' "$before") <(printf '%s\n' "$after") >&2 || true
    exit 1
  fi
  echo "[$name] PASS (cleaned)"
done
