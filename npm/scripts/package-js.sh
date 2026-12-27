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
STAGE="dist/npm/package"
rm -rf "$STAGE"
rm -f dist/npm/*.tgz
mkdir -p "$STAGE/wasm" "$STAGE/bin"
cp npm/index.mjs npm/index.d.ts npm/README.md "$STAGE/"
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
echo "==> npm package: $(ls dist/npm/*.tgz)"
