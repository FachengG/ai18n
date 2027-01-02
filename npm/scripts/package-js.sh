#!/usr/bin/env bash
# Stage the ai18n npm package (CLI launcher + JS/TS WebAssembly API) into
# dist/npm/package and pack it as dist/npm/<scope>-ai18n-<version>.tgz.
# Requires npm/wasm/ai18n.wasm and npm/wasm/wasm_exec.js (run `make wasm` first).
set -euo pipefail
cd "$(dirname "$0")/../.."
VERSION="${VERSION:-$(node -p "require('./npm/package.json').version")}"
VERSION="${VERSION#v}"
if [ ! -f npm/wasm/ai18n.wasm ] || [ ! -f npm/wasm/wasm_exec.js ]; then
  echo "package-js: npm/wasm artifacts missing; run 'make wasm' first" >&2
  exit 1
fi
if [ ! -s npm/README.md ]; then
  echo "package-js: npm/README.md is missing or empty" >&2
  exit 1
fi
STAGE="dist/npm/package"
rm -rf "$STAGE"
rm -f dist/npm/*.tgz
mkdir -p "$STAGE/wasm" "$STAGE/bin"
cp npm/index.mjs npm/index.d.ts npm/README.md "$STAGE/"
cp LICENSE THIRD_PARTY_NOTICES.md "$STAGE/"
cmp -s npm/README.md "$STAGE/README.md" || {
  echo "package-js: staged README.md does not match npm/README.md" >&2
  exit 1
}
cp npm/bin/ain.cjs "$STAGE/bin/ain.cjs"
cp npm/wasm/ai18n.wasm npm/wasm/wasm_exec.js "$STAGE/wasm/"
VERSION="$VERSION" node -e '
const fs = require("fs");
const pkg = JSON.parse(fs.readFileSync("npm/package.json", "utf8"));
pkg.version = process.env.VERSION;
fs.writeFileSync("dist/npm/package/package.json", JSON.stringify(pkg, null, 2) + "\n");
'
if command -v npm >/dev/null 2>&1; then
  (cd dist/npm && npm pack ./package --pack-destination . --ignore-scripts)
else
  (cd dist/npm && tar -czf "ai18n-${VERSION}.tgz" package)
fi
tarball="$(ls dist/npm/*.tgz | head -n 1)"
if command -v tar >/dev/null 2>&1; then
  listing="$(mktemp "${TMPDIR:-/tmp}/ain-npm-tarball.XXXXXX")"
  tar -tzf "$tarball" >"$listing"
  for required in package/README.md package/LICENSE package/THIRD_PARTY_NOTICES.md; do
    if ! grep -qx "$required" "$listing"; then
      rm -f "$listing"
      echo "package-js: npm tarball is missing $required" >&2
      exit 1
    fi
  done
  rm -f "$listing"
fi
echo "==> npm package: $tarball"
