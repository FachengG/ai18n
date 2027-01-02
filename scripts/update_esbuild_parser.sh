#!/usr/bin/env bash
#
# Vendors the esbuild JavaScript/TypeScript/JSX/TSX parser package closure
# into internal/thirdparty/esbuild/.
#
# Usage:
#   scripts/update_esbuild_parser.sh [VERSION]
#   scripts/update_esbuild_parser.sh --verify [VERSION]
#
# VERSION defaults to v0.28.2 and can also be set via ESBUILD_VERSION.
# The script never modifies go.mod or go.sum: the upstream module is fetched
# into a temporary module directory with `go mod download -json`.
#
# Prerequisites: bash, go (module proxy access), perl, python3, diff/find.
#
set -euo pipefail

DEFAULT_VERSION="v0.28.2"
VERSION="${ESBUILD_VERSION:-$DEFAULT_VERSION}"
VERIFY=0

usage() {
  cat <<'EOF'
Usage: scripts/update_esbuild_parser.sh [--verify] [VERSION]

  VERSION   esbuild module version to vendor (default: v0.28.2, or $ESBUILD_VERSION)
  --verify  regenerate into a temp dir and compare against the working tree;
            exits 0 if identical, non-zero with a diff summary otherwise
EOF
}

for arg in "$@"; do
  case "$arg" in
    --verify)
      VERIFY=1
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    -*)
      echo "unknown option: $arg" >&2
      usage >&2
      exit 2
      ;;
    *)
      VERSION="$arg"
      ;;
  esac
done

case "$VERSION" in
  v*) ;;
  *) VERSION="v$VERSION" ;;
esac

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEST_REL="internal/thirdparty/esbuild"
TARGET="$ROOT/$DEST_REL"
IMPORT_FROM="github.com/evanw/esbuild/internal/"
IMPORT_TO="github.com/FachengG/ai18n/internal/thirdparty/esbuild/"

# Package closure needed to compile internal/js_parser, verified with
# `go list -deps ./internal/js_parser`. Keep this list in sync with
# internal/thirdparty/esbuild/UPSTREAM.md.
PACKAGES=(
  ast
  compat
  config
  css_ast
  css_lexer
  fs
  helpers
  js_ast
  js_lexer
  js_parser
  logger
  renamer
  runtime
  sourcemap
)

TMPDIR_WORK="$(mktemp -d "${TMPDIR:-/tmp}/update-esbuild-parser.XXXXXX")"
trap 'rm -rf "$TMPDIR_WORK"' EXIT

# Fetch module metadata in an isolated temporary module so the repository's
# go.mod/go.sum are never touched.
FETCH_DIR="$TMPDIR_WORK/fetch"
mkdir -p "$FETCH_DIR"
printf 'module esbuild-fetch\n\ngo 1.21\n' > "$FETCH_DIR/go.mod"

echo "Fetching github.com/evanw/esbuild@$VERSION ..."
(
  cd "$FETCH_DIR"
  GOWORK=off go mod download -json "github.com/evanw/esbuild@$VERSION" > "$TMPDIR_WORK/module.json"
)

json_field() {
  python3 -c 'import json,sys
d = json.load(open(sys.argv[1]))
for key in sys.argv[2].split("."):
    if not isinstance(d, dict):
        d = ""
        break
    d = d.get(key, "")
print(d if isinstance(d, str) else "")' "$TMPDIR_WORK/module.json" "$1"
}

UPSTREAM_DIR="$(json_field Dir)"
MODULE_SUM="$(json_field Sum)"
MODULE_GOMOD_SUM="$(json_field GoModSum)"
ORIGIN_HASH="$(json_field Origin.Hash || true)"
if [ -z "$ORIGIN_HASH" ]; then
  ORIGIN_HASH="unknown"
fi

if [ -z "$UPSTREAM_DIR" ] || [ ! -d "$UPSTREAM_DIR" ]; then
  echo "error: failed to download github.com/evanw/esbuild@$VERSION" >&2
  cat "$TMPDIR_WORK/module.json" >&2 || true
  exit 1
fi

echo "Upstream Dir: $UPSTREAM_DIR"
echo "Module Sum:   $MODULE_SUM"
echo "GoMod Sum:    $MODULE_GOMOD_SUM"
echo "Origin Hash:  $ORIGIN_HASH"

# Sanity check: the upstream version.txt should match the requested version.
UPSTREAM_VERSION_FILE="$UPSTREAM_DIR/version.txt"
if [ -f "$UPSTREAM_VERSION_FILE" ]; then
  UPSTREAM_VERSION="v$(tr -d '[:space:]' < "$UPSTREAM_VERSION_FILE")"
  if [ "$UPSTREAM_VERSION" != "$VERSION" ]; then
    echo "error: version mismatch: requested $VERSION but upstream version.txt is $UPSTREAM_VERSION" >&2
    exit 1
  fi
fi

STAGE="$TMPDIR_WORK/stage"
mkdir -p "$STAGE"

# Copy only non-test .go files from the package closure.
COPIED_FILES=0
for pkg in "${PACKAGES[@]}"; do
  src="$UPSTREAM_DIR/internal/$pkg"
  if [ ! -d "$src" ]; then
    echo "error: upstream package missing: $src" >&2
    exit 1
  fi
  mkdir -p "$STAGE/$pkg"
  for f in "$src"/*.go; do
    [ -e "$f" ] || continue
    case "$(basename "$f")" in
      *_test.go) continue ;;
    esac
    cp "$f" "$STAGE/$pkg/"
    COPIED_FILES=$((COPIED_FILES + 1))
  done
done

# Upstream module cache files are read-only; make the staged copies writable.
chmod -R u+rwX "$STAGE"

# Rewrite upstream internal import paths to this repository's vendored paths.
find "$STAGE" -name '*.go' -exec perl -pi -e "s#\Q${IMPORT_FROM}\E#${IMPORT_TO}#g" {} +

# Format deterministically.
gofmt -w "$STAGE"

# Copy upstream license.
cp "$UPSTREAM_DIR/LICENSE.md" "$STAGE/LICENSE.md"

# Generate provenance documentation.
PKG_LIST_MD=""
for pkg in "${PACKAGES[@]}"; do
  PKG_LIST_MD="${PKG_LIST_MD}- \`${pkg}\`"$'\n'
done

cat > "$STAGE/UPSTREAM.md" <<EOF
# Vendored esbuild parser

This directory contains a vendored subset of the official
[esbuild](https://github.com/evanw/esbuild) Go source tree, restricted to the
JavaScript/TypeScript/JSX/TSX parser package closure.

It is vendored so the project can ship a pure-Go, CGO-free single binary
(including \`GOOS=js GOARCH=wasm\`) without adding esbuild to \`go.mod\`.

## Provenance

- Upstream repository: https://github.com/evanw/esbuild
- Upstream version: \`${VERSION}\`
- Upstream tag commit: \`${ORIGIN_HASH}\`
- Go module path: \`github.com/evanw/esbuild\`
- Module Sum (\`go mod download -json\`): \`${MODULE_SUM}\`
- GoMod Sum (\`go mod download -json\`): \`${MODULE_GOMOD_SUM}\`
- License: MIT (see \`LICENSE.md\`, copied verbatim from upstream)

## Vendored packages

Located under \`internal/thirdparty/esbuild/\`:

${PKG_LIST_MD}
All non-test \`.go\` files from these packages are copied. The only source
transformation applied is rewriting upstream imports of the form
\`github.com/evanw/esbuild/internal/<pkg>\` to
\`github.com/FachengG/ai18n/internal/thirdparty/esbuild/<pkg>\`, followed by
\`gofmt -w\`. Upstream code is otherwise unmodified.

## Excluded

- All test files (\`*_test.go\`).
- Packages outside the parser closure: \`bundler\`, \`bundler_tests\`,
  \`cache\`, \`cli_helpers\`, \`css_parser\`, \`css_printer\`, \`graph\`,
  \`js_printer\`, \`linker\`, \`resolver\`, \`test\`, \`xxhash\`, \`api_helpers\`,
  \`pkg/*\`, \`cmd/*\`, and the rest of the upstream repository (docs, npm,
  scripts, etc.).
- The \`test\` package is not needed: no non-test file in the closure imports
  it.

## External dependencies

The vendored packages import \`golang.org/x/sys/unix\` in a few
platform-specific files (\`fs/modkey_unix.go\` on darwin/freebsd/linux, and
\`logger/logger_darwin.go\` / \`logger/logger_linux.go\`). That module is a
direct dependency in this repository's \`go.mod\`/\`go.sum\` (it was already
present indirectly via \`github.com/mattn/go-isatty\` and was promoted by
\`go mod tidy\` because vendored code imports it); it is not vendored here.
On other platforms (windows, js/wasm, etc.) those files are excluded by build
tags and the stdlib is used instead.

## Regeneration

Regenerate from the official module source:

\`\`\`sh
scripts/update_esbuild_parser.sh            # default version ${DEFAULT_VERSION}
scripts/update_esbuild_parser.sh v0.28.2   # explicit version
\`\`\`

Verify the working tree matches a fresh regeneration without modifying it:

\`\`\`sh
scripts/update_esbuild_parser.sh --verify
\`\`\`

The script fetches \`github.com/evanw/esbuild@<version>\` with
\`go mod download -json\` inside a temporary module directory, so it never
modifies this repository's \`go.mod\` or \`go.sum\`.
EOF

if [ "$VERIFY" -eq 1 ]; then
  if [ ! -d "$TARGET" ]; then
    echo "FAIL: $DEST_REL does not exist" >&2
    exit 1
  fi
  # Compare the working tree with the fresh staging tree. Module VCS origin
  # metadata is unavailable on some hosts, so ORIGIN_HASH may be "unknown"
  # there; only in that case normalize the single UPSTREAM.md tag-commit
  # metadata line on both sides. When origin metadata is available the
  # tag-commit hash is compared exactly. Every other difference (including
  # added/removed files, binary differences and diff errors) fails verify.
  COMPARE_TARGET="$TARGET"
  PROVENANCE_NOTE=""
  if [ "$ORIGIN_HASH" = "unknown" ]; then
    VERIFY_TARGET="$TMPDIR_WORK/verify-target"
    cp -R "$TARGET" "$VERIFY_TARGET"
    chmod -R u+wX "$VERIFY_TARGET"
    normalize_upstream_tag_commit() {
      local file="$1/UPSTREAM.md"
      if [ -f "$file" ]; then
        perl -pi -e 's/^- Upstream tag commit: .*$/- Upstream tag commit: <normalized>/' "$file"
      fi
    }
    normalize_upstream_tag_commit "$VERIFY_TARGET"
    normalize_upstream_tag_commit "$STAGE"
    COMPARE_TARGET="$VERIFY_TARGET"
    PROVENANCE_NOTE="; origin metadata unavailable, tag-commit line not compared"
  fi
  DIFF_FILE="$TMPDIR_WORK/verify.diff"
  if diff -ru "$COMPARE_TARGET" "$STAGE" > "$DIFF_FILE"; then
    echo "OK: $DEST_REL matches regeneration of github.com/evanw/esbuild@$VERSION ($COPIED_FILES Go files$PROVENANCE_NOTE)"
    exit 0
  else
    status=$?
    echo "FAIL: $DEST_REL differs from regeneration of github.com/evanw/esbuild@$VERSION" >&2
    echo "--- diff (first 200 lines) ---" >&2
    head -n 200 "$DIFF_FILE" >&2 || true
    exit "$status"
  fi
fi

mkdir -p "$(dirname "$TARGET")"
rm -rf "$TARGET"
cp -R "$STAGE" "$TARGET"
echo "Vendored github.com/evanw/esbuild@$VERSION into $DEST_REL ($COPIED_FILES Go files, ${#PACKAGES[@]} packages)"
