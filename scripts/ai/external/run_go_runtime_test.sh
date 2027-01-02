#!/usr/bin/env bash
set -euo pipefail
dir="$1" # project/ai18n-test/backend/i18n
cd "$dir"
cat > go.mod <<'EOF'
module ai18n-external-test

go 1.22
EOF
cat > runtime_test.go <<'EOF'
package i18n

import "testing"

func TestExternalGeneratedRuntime(t *testing.T) {
	if len(Messages()) == 0 {
		t.Fatal("embedded messages empty")
	}
	loc := SourceLocale()
	for _, msg := range Messages() {
		if got := TranslateTag(loc, msg.Tag); got == "" {
			t.Fatalf("empty translation for tag %s", msg.Tag)
		}
	}
	if len(CatalogForScope(loc, "backend")) == 0 {
		t.Fatal("backend scope catalog empty")
	}
	if CatalogSHA256(loc) == "" || CatalogForScopeSHA256(loc, "backend") == "" || ServerContractVersion("backend") == "" {
		t.Fatal("hash helpers returned empty")
	}
}
EOF
go test ./... >/dev/null
