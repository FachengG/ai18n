package tests

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestGoSemanticKeyLiteralSkipsSnakeCaseFieldLiterals(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliInitProject(t, root, "--locations-db", "none")
	cliRunOK(t, work, "", "--root", root, "add", "Currency Market",
		"--scope", "backend", "--translation", "zh-CN=货币市场",
		"--no-prompt", "--no-generate")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	msg := cliManifestMessageFor(t, manifestPath, "Currency Market")
	if msg.Key != "default.currency_market" {
		t.Fatalf("auto-derived key = %q, want default.currency_market", msg.Key)
	}
	cliWriteFile(t, filepath.Join(root, "backend", "fields.go"), `package backend

import "example.com/i18n"

type Row struct {
	CurrencyMarket string `+"`json:\"currency_market\"`"+`
}

var fieldName = "currency_market"
var statusMap = map[string]string{"field": "currency_market"}

func Label(locale string) string { return i18n.TranslateKey(locale, "default.currency_market") }
`)
	cliRunOK(t, work, "", "--root", root, "update")
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var report struct {
		Messages   int      `json:"messages"`
		Usages     int      `json:"usages"`
		Used       int      `json:"used"`
		Unused     int      `json:"unused"`
		Violations []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &report); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, checkRes.Stdout)
	}
	if len(report.Violations) != 0 || report.Messages != 1 || report.Usages != 1 || report.Used != 1 || report.Unused != 0 {
		t.Fatalf("snake_case key report = %+v (only explicit TranslateKey should count)", report)
	}
}
