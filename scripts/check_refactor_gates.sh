#!/usr/bin/env bash
# Local gate checks for the scanner-engine refactor.
# Usage: scripts/check_refactor_gates.sh [--full]
#   default: gofmt, vet, unit tests, CGO-free build, WASM dependency isolation
#   --full : adds race tests and the example catalog checks
set -euo pipefail

cd "$(dirname "$0")/.."
full=0
if [[ "${1:-}" == "--full" ]]; then
  full=1
fi

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

echo "== gofmt"
unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then
  echo "$unformatted" >&2
  fail "gofmt -l is not empty"
fi

echo "== go vet"
go vet ./...

echo "== go test"
if [[ "$full" == "1" ]]; then
  go test -race ./...
else
  go test ./...
fi

echo "== parser snapshot verification"
bash scripts/update_esbuild_parser.sh --verify

echo "== default seed, attribution and local-only files guard"
seed_out="$(go test ./internal/naming -run '^TestDefaultSeedStable$' -count=1 -v 2>&1)" || {
  echo "$seed_out" >&2
  fail "default seed test failed"
}
if ! grep -q -- '--- PASS: TestDefaultSeedStable' <<<"$seed_out"; then
  echo "$seed_out" >&2
  fail "default seed test did not run"
fi
tracked_local="$(git ls-files -- CLAUDE.md AGENTS.md .claude bin dist)"
if [[ -n "$tracked_local" ]]; then
  echo "$tracked_local" >&2
  fail "local-only/build files must not be tracked"
fi
attribution_pattern='co-authored-by:.*claude|generated[[:space:]]+(with|by)[^[:alnum:]]*\[?claude|claude([[:space:]]+code)?[^[:alnum:]]+(co-?author|author)|anthropic[^[:alnum:]]+(co-?author|author)|noreply@anthropic\.com'
acct_label='Co-Authored-By:'
model_name='Claude'
gen_phrase='Generated with'
code_word='Code'
mail_domain='anthropic'
samples=(
  "${acct_label} ${model_name} <noreply@${mail_domain}.com>"
  "${gen_phrase} [${model_name} ${code_word}](https://claude.com/claude-code)"
  "${model_name} ${code_word} co-author"
  "noreply@${mail_domain}.com"
)
for sample in "${samples[@]}"; do
  if ! grep -Eiq "$attribution_pattern" <<<"$sample"; then
    fail "attribution pattern self-test failed for sample"
  fi
done
attribution_hits="$(git grep -nIiE "$attribution_pattern" -- . || true)"
if [[ -n "$attribution_hits" ]]; then
  unallowed=""
  while IFS= read -r hit; do
    [[ -n "$hit" ]] || continue
    file="${hit%%:*}"
    rest="${hit#*:}"
    line_text="${rest#*:}"
    case "$file" in
      scripts/check_refactor_gates.sh)
        # Only the pattern definition itself quotes every attribution token.
        case "$line_text" in
          attribution_pattern=*) continue ;;
        esac
        ;;
      docs/CONTRIBUTING.md|docs/agents/README.md|docs/agents/templates/AGENTS.md)
        # These documents quote the attribution strings while prohibiting them;
        # allow only explanatory lines, never standalone attribution lines.
        if grep -Eiq 'do not|must not|never add|or similar|or generated-by|no ai attribution|no `|不得|禁止' <<<"$line_text"; then
          continue
        fi
        ;;
    esac
    unallowed+="$hit"$'\n'
  done <<<"$attribution_hits"
  if [[ -n "$unallowed" ]]; then
    printf '%s' "$unallowed" >&2
    fail "AI attribution found"
  fi
fi

echo "== CGO-free build"
CGO_ENABLED=0 go build -o /dev/null ./cmd/ain

echo "== WASM dependency isolation"
wasm_deps="$(GOOS=js GOARCH=wasm go list -deps ./cmd/ai18n-wasm)"
if echo "$wasm_deps" | grep -qE 'internal/(thirdparty/esbuild|scan(/|$)|codegen(/|$)|catalog(/|$))'; then
  echo "$wasm_deps" | grep -E 'internal/(thirdparty/esbuild|scan(/|$)|codegen(/|$)|catalog(/|$))' >&2
  fail "WASM bridge links the parser/scanner engine; isolate it with build tags or package split"
fi
CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -o /dev/null ./cmd/ai18n-wasm

if [[ "$full" == "1" ]]; then
  echo "== examples"
  make example-check
  make example-matrix
fi

echo "OK"
