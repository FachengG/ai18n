#!/usr/bin/env bash
# Example combination matrix + optional dependency self-upgrade check.
#
# Always runs (fast path, no npm/pip installs; Go build/tests may use the Go
# module cache or network on a cold cache): generate/check/scan strict for all
# four examples, Vue/React/Angular catalog parity, backend unit tests, and
# generated and example README relative-link validation. With --with-deps it also installs each example's
# frontend/backend dependencies, runs full frontend builds and backend suites,
# then removes newly created dependency/build paths and restores pre-existing
# outputs/dependency paths on exit. Use --upgrade to refresh the example Go
# module dependencies first.
set -euo pipefail
export PYTHONDONTWRITEBYTECODE=1
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WITH_DEPS=0
UPGRADE=0
for arg in "$@"; do
  case "$arg" in
    --with-deps|--deps) WITH_DEPS=1 ;;
    --upgrade) UPGRADE=1 ;;
    -h|--help)
      cat <<'USAGE'
usage: scripts/ai/example_matrix.sh [--with-deps] [--upgrade]
  --with-deps  install example frontend/backend dependencies, build/test them,
               restore pre-existing outputs/dependency paths and remove newly
               created dependency/build artifacts on exit
  --upgrade    refresh example Go module dependencies (go get -u + tidy) first;
               kept on success, restored if a later step fails
USAGE
      exit 0
      ;;
    *) echo "unknown option: $arg" >&2; exit 2 ;;
  esac
done

TMP="$(mktemp -d "${TMPDIR:-/tmp}/ain-example-matrix.XXXXXX")"
BIN="$TMP/bin/ain"
BACKUP_DIR="$TMP/backup"
CREATED_PATHS=()
RESTORE_PATHS=()
TRACKED_PATHS=()
UPGRADE_SAVED=0
PREVIEW_PID=""
CLEANUP_DONE=0
find "$ROOT/examples" -type d -name __pycache__ -print >"$TMP/pycache-before" 2>/dev/null || true
# Snapshot existing bytecode files too: cleanup removes any newly created .pyc
# even inside a pre-existing __pycache__ directory.
find "$ROOT/examples" -type f \( -name '*.pyc' -o -name '*.pyo' \) -print >"$TMP/pyc-before" 2>/dev/null || true
# locations.sqlite is intentionally not touched: the matrix does not run
# `update`, so any existing local index belongs to the developer.

# Snapshot a path before the matrix can modify it. Paths that exist beforehand
# (including dangling symlinks) are backed up as-is and restored on exit; paths
# absent beforehand are recorded so cleanup removes anything created there.
track() {
  local path rel backup existing seen
  for path in "$@"; do
    seen=0
    for existing in "${TRACKED_PATHS[@]:-}"; do
      if [[ -n "$existing" && "$existing" == "$path" ]]; then
        seen=1
        break
      fi
    done
    if [[ "$seen" == "1" ]]; then
      continue
    fi
    TRACKED_PATHS+=("$path")
    rel="${path#"$ROOT"/}"
    if [[ "$rel" == "$path" || "$rel" == /* || "$rel" == ../* || "$rel" == */../* ]]; then
      echo "track: refusing path outside repository root: $path" >&2
      exit 1
    fi
    if [[ -e "$path" || -L "$path" ]]; then
      backup="$BACKUP_DIR/$rel"
      mkdir -p "$(dirname "$backup")"
      cp -a "$path" "$backup"
      RESTORE_PATHS+=("$path")
      # Detach a pre-existing symlink so commands write a fresh path instead of
      # following the link and mutating its target; cleanup restores the link.
      if [[ -L "$path" ]]; then
        rm -f "$path"
      fi
    else
      CREATED_PATHS+=("$path")
    fi
  done
}

stop_preview() {
  local pid="$PREVIEW_PID"
  PREVIEW_PID=""
  [[ -n "$pid" ]] || return 0
  if kill -0 "$pid" 2>/dev/null; then
    kill -TERM "$pid" 2>/dev/null || true
    local i
    for i in $(seq 1 50); do
      kill -0 "$pid" 2>/dev/null || break
      sleep 0.1
    done
    if kill -0 "$pid" 2>/dev/null; then
      kill -KILL "$pid" 2>/dev/null || true
    fi
  fi
  wait "$pid" 2>/dev/null || true
}

cleanup() {
  local status=$?
  if [[ "$CLEANUP_DONE" == "1" ]]; then
    return 0
  fi
  CLEANUP_DONE=1
  set +e
  stop_preview
  local path rel backup pyc_file cache_dir
  if [[ "$status" -ne 0 && "$UPGRADE_SAVED" == "1" ]]; then
    if [[ -f "$TMP/go.mod.bak" && -f "$TMP/go.sum.bak" ]]; then
      cp -p "$TMP/go.mod.bak" "$ROOT/examples/vue/backend/go.mod"
      cp -p "$TMP/go.sum.bak" "$ROOT/examples/vue/backend/go.sum"
      echo "restored example Go module files after failed run" >&2
    fi
  fi
  for path in "${CREATED_PATHS[@]:-}"; do
    [[ -n "$path" ]] || continue
    if [[ -e "$path" || -L "$path" ]]; then
      rm -rf "$path"
    fi
  done
  for path in "${RESTORE_PATHS[@]:-}"; do
    [[ -n "$path" ]] || continue
    rel="${path#"$ROOT"/}"
    backup="$BACKUP_DIR/$rel"
    if [[ -e "$backup" || -L "$backup" ]]; then
      rm -rf "$path"
      mkdir -p "$(dirname "$path")"
      if ! mv "$backup" "$path" 2>/dev/null; then
        cp -a "$backup" "$path" || echo "warning: failed to restore $path from backup" >&2
        rm -rf "$backup"
      fi
    else
      echo "warning: backup missing for $path" >&2
    fi
  done
  if [[ -f "$TMP/pyc-before" ]]; then
    while IFS= read -r pyc_file; do
      [[ -n "$pyc_file" ]] || continue
      if ! grep -Fqx "$pyc_file" "$TMP/pyc-before"; then
        rm -f "$pyc_file"
      fi
    done < <(find "$ROOT/examples" -type f \( -name '*.pyc' -o -name '*.pyo' \) -print 2>/dev/null || true)
  fi
  if [[ -f "$TMP/pycache-before" ]]; then
    while IFS= read -r cache_dir; do
      [[ -n "$cache_dir" && -d "$cache_dir" ]] || continue
      if ! grep -Fqx "$cache_dir" "$TMP/pycache-before"; then
        rm -rf "$cache_dir"
      fi
    done < <(find "$ROOT/examples" -type d -name __pycache__ -print 2>/dev/null || true)
  fi
  rm -rf "$TMP"
}
trap cleanup EXIT

mkdir -p "$TMP/bin"
( cd "$ROOT" && CGO_ENABLED=0 go build -trimpath -o "$BIN" ./cmd/ain )

if [[ "$UPGRADE" == "1" ]]; then
  echo "== refresh example Go module dependencies =="
  cp -p "$ROOT/examples/vue/backend/go.mod" "$TMP/go.mod.bak"
  cp -p "$ROOT/examples/vue/backend/go.sum" "$TMP/go.sum.bak"
  UPGRADE_SAVED=1
  ( cd "$ROOT/examples/vue/backend" && go get -u ./... && go mod tidy )
  if command -v git >/dev/null 2>&1 && git -C "$ROOT" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    git -C "$ROOT" diff --stat -- examples/vue/backend/go.mod examples/vue/backend/go.sum || true
  fi
fi

# Snapshot generated outputs before generation; cleanup restores pre-existing
# contents and removes new outputs. README products are snapshotted in the loop
# after their freshness check reads them (but before regeneration).
for path in \
  "$ROOT/examples/vue/backend/i18n/generated" \
  "$ROOT/examples/vue/frontend/src/i18n" \
  "$ROOT/examples/vue/backend/i18n/messages_gen.go" \
  "$ROOT/examples/react/backend/i18n/generated" \
  "$ROOT/examples/react/backend/app/i18n/messages.py" \
  "$ROOT/examples/react/frontend/src/i18n" \
  "$ROOT/examples/angular/backend/i18n/generated" \
  "$ROOT/examples/angular/backend/server/messages.mjs" \
  "$ROOT/examples/angular/frontend/src/i18n"; do
  track "$path"
done

echo "== example matrix: generate / check / scan --strict =="
for ex in vue react angular readme; do
  if [[ "$ex" == "readme" ]]; then
    # README outputs are tracked products: verify freshness before any
    # regeneration so a stale committed README fails instead of being masked.
    "$BIN" --root "$ROOT/examples/$ex" check
    for path in \
      "$ROOT/README.md" \
      "$ROOT/docs/readme/README.zh-CN.md" \
      "$ROOT/docs/readme/README.ja.md" \
      "$ROOT/docs/readme/README.ko.md" \
      "$ROOT/docs/readme/README.es.md"; do
      track "$path"
    done
  fi
  "$BIN" --root "$ROOT/examples/$ex" generate >/dev/null
  "$BIN" --root "$ROOT/examples/$ex" check
  "$BIN" --root "$ROOT/examples/$ex" scan --strict
done

echo "== backend unit tests (stdlib/no optional deps) =="
( cd "$ROOT/examples/vue/backend" && go test ./... -count=1 )
PYTHONPATH="$ROOT/examples/react/backend" python3 -m unittest discover -s "$ROOT/examples/react/backend/tests"
node --test "$ROOT/examples/angular/backend/server/test.mjs"

echo "== Vue/React/Angular catalog parity =="
python3 - "$ROOT" <<'PY'
import json
import sys
from pathlib import Path

root = Path(sys.argv[1])
examples = ("vue", "react", "angular")


def message_fields(example):
    manifest = json.loads((root / "examples" / example / "backend/i18n/manifest.json").read_text())
    return [(m.get("tag"), m.get("key"), m.get("source")) for m in manifest.get("messages", [])]


baseline_name = examples[0]
baseline = message_fields(baseline_name)
for name in examples[1:]:
    current = message_fields(name)
    if current == baseline:
        continue
    limit = min(len(baseline), len(current))
    index = next((i for i in range(limit) if baseline[i] != current[i]), limit)
    print(
        f"catalog parity mismatch: examples/{baseline_name} vs examples/{name} at message {index}",
        file=sys.stderr,
    )
    if index < len(baseline):
        print(f"  {baseline_name}: {baseline[index]!r}", file=sys.stderr)
    if index < len(current):
        print(f"  {name}: {current[index]!r}", file=sys.stderr)
    if index == limit and len(baseline) != len(current):
        print(f"  message counts: {baseline_name}={len(baseline)} {name}={len(current)}", file=sys.stderr)
    raise SystemExit(1)
print(f"catalog parity checked: {len(baseline)} messages match across {', '.join(examples)}")
PY

echo "== generated and example README link validation =="
python3 - "$ROOT" <<'PY'
import re, sys
from pathlib import Path
root = Path(sys.argv[1])
generated = [root / "README.md", *sorted((root / "docs/readme").glob("README.*.md"))]
example_readmes = [root / "examples/README.md", *sorted((root / "examples").glob("*/README.md"))]
files = [*generated, *example_readmes]
checked = 0
for md in files:
    text = md.read_text()
    # Generated READMEs must have no unresolved template placeholders; the
    # examples/readme README documents the {{...}} syntax literally.
    if md in generated and "{{" in text and "}}" in text:
        raise SystemExit(f"unresolved template placeholder in {md}")
    # Ignore fenced code blocks so documentation examples can show Markdown
    # template snippets without being treated as real links.
    visible = []
    in_fence = False
    for line in text.splitlines():
        if line.lstrip().startswith(("```", "~~~")):
            in_fence = not in_fence
            continue
        if not in_fence:
            visible.append(line)
    for match in re.finditer(r"\]\(([^)]+)\)", "\n".join(visible)):
        target = match.group(1).strip()
        if not target or target.startswith("#") or re.match(r"^[A-Za-z][A-Za-z0-9+.-]*:", target):
            continue
        path = target.split("#", 1)[0]
        if not path:
            continue
        if not (md.parent / path).resolve().exists():
            raise SystemExit(f"broken README link in {md}: {target}")
        checked += 1
print(f"README links checked: {len(files)} files, {checked} relative links")
PY

if [[ "$WITH_DEPS" == "1" ]]; then
  echo "== full example dependency installs/builds =="
  for frontend in vue react angular; do
    dir="$ROOT/examples/$frontend/frontend"
    track "$dir/node_modules" "$dir/package-lock.json" "$dir/dist" "$dir/.angular" "$dir/.vite"
    echo "-- $frontend frontend: npm install + build --"
    ( cd "$dir" && npm install --no-audit --no-fund && npm run build )
  done

  echo "-- angular frontend: preview local server smoke --"
  preview_port="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()')"
  ( cd "$ROOT/examples/angular/frontend" && exec env PORT="$preview_port" node preview.mjs ) >"$TMP/angular-preview.log" 2>&1 &
  PREVIEW_PID=$!
  preview_ready=0
  for _ in $(seq 1 50); do
    if ! kill -0 "$PREVIEW_PID" 2>/dev/null; then
      break
    fi
    if curl -fsS "http://127.0.0.1:$preview_port/" >"$TMP/angular-preview.html" 2>/dev/null; then
      preview_ready=1
      break
    fi
    sleep 0.1
  done
  if [[ "$preview_ready" != "1" ]] || ! grep -q "<app-root" "$TMP/angular-preview.html"; then
    cat "$TMP/angular-preview.log" >&2 || true
    exit 1
  fi
  preview_asset="$(grep -o 'src="[^"]*\.js"' "$TMP/angular-preview.html" | head -n 1 | sed 's/^src="//; s/"$//')"
  if [[ -n "$preview_asset" ]]; then
    curl -fsS -o /dev/null "http://127.0.0.1:$preview_port/${preview_asset#/}"
  fi
  stop_preview

  dir="$ROOT/examples/angular/backend"
  track "$dir/node_modules" "$dir/package-lock.json"
  echo "-- angular backend: npm install + tests --"
  ( cd "$dir" && npm install --no-audit --no-fund && node --test server/test.mjs )

  dir="$ROOT/examples/react/backend"
  track "$dir/.venv"
  echo "-- react backend: venv + requirements + tests --"
  ( cd "$dir" && python3 -m venv .venv && .venv/bin/python -m pip install -q -r requirements.txt && .venv/bin/python -m unittest discover -s tests )
fi

echo "example matrix: PASS"
