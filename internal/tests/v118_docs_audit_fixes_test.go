package tests

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
	_ "modernc.org/sqlite"
)

func TestV118LocationsFingerprintInvalidatesOldSnakeCaseRows(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Currency Market",
		"--scope", "backend", "--translation", "zh-CN=货币市场",
		"--no-prompt", "--no-generate")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	msg := cliManifestMessageFor(t, manifestPath, "Currency Market")
	if msg.Key != "currency_market" {
		t.Fatalf("auto-derived key = %q, want currency_market", msg.Key)
	}
	cliWriteFile(t, filepath.Join(root, "backend", "fields.go"), "package backend\n\nvar fieldName = \"currency_market\"\n")
	cliRunOK(t, work, "", "--root", root, "update")

	// Simulate an index written by the older extraction version where an
	// ordinary snake_case string literal was cached as a semantic-key usage
	// under the previous fingerprint.
	dbPath := filepath.Join(root, "backend", "i18n", "locations.sqlite")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open locations db: %v", err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if _, err := tx.Exec(`UPDATE index_meta SET value = ? WHERE key = ?`, "legacy-semantic-keys-v2", "semantic_keys"); err != nil {
		t.Fatalf("tamper fingerprint: %v", err)
	}
	if _, err := tx.Exec(`INSERT INTO message_locations(tag, variable, source, file, line, start_byte, end_byte) VALUES(?, ?, ?, ?, ?, ?, ?)`,
		msg.Tag, "key:currency_market", "Currency Market", "backend/fields.go", 3, 16, 32); err != nil {
		t.Fatalf("insert stale row: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	cliRunOK(t, work, "", "--root", root, "update")
	doc := cliReadManifest(t, manifestPath)
	for _, m := range doc.Messages {
		if m.Key == "currency_market" && len(m.Locations) != 0 {
			t.Fatalf("stale snake_case locations survived fingerprint upgrade: %v", m.Locations)
		}
	}
	locRes := cliRunOK(t, work, "", "--root", root, "locations", "--json")
	var rows []struct {
		Variable string `json:"variable"`
	}
	if err := json.Unmarshal([]byte(locRes.Stdout), &rows); err != nil {
		t.Fatalf("parse locations JSON: %v\n%s", err, locRes.Stdout)
	}
	for _, row := range rows {
		if row.Variable == "key:currency_market" {
			t.Fatalf("stale location row kept after fingerprint upgrade: %+v", rows)
		}
	}
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var report struct {
		Violations []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &report); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, checkRes.Stdout)
	}
	if len(report.Violations) != 0 {
		t.Fatalf("check violations after fingerprint upgrade: %v", report.Violations)
	}
}

func TestV118InitI18nBundleCheckPasses(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--locale-format", "i18n", "--locale-layout", "bundle")
	res := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var report struct {
		Locales    []string `json:"locales"`
		Messages   int      `json:"messages"`
		Violations []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, res.Stdout)
	}
	if len(report.Violations) != 0 || report.Messages != 0 || len(report.Locales) != 1 || report.Locales[0] != "en-US" {
		t.Fatalf("empty i18n bundle check report = %+v", report)
	}
}

func TestV118FrontendScanSkipsGeneratedProtoFiles(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.FrontendSourceDirs = []string{"frontend/src"}
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Hello", Key: "greeting", Scope: "frontend",
		Translations: map[string]string{"zh-CN": "你好"},
	}); err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	libWriteFile(t, filepath.Join(root, "frontend", "src", "api_pb.ts"), `export const stale = EN_XXXX_missing;
export const staleKey = messageKeys["missing.key"];
`)
	libWriteFile(t, filepath.Join(root, "frontend", "src", "api_pb.js"), `export const stale = EN_XXXX_missing;
export const staleKey = messageKeys["missing.key"];
`)
	report, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Violations) != 0 {
		t.Fatalf("generated _pb files were scanned: %v", report.Violations)
	}
}

func TestV118ReactAngularRuntimeAcceptsKeyedCatalogs(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Hello", Key: "greeting",
		Translations: map[string]string{"zh-CN": "你好"},
	}); err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	for _, tc := range []struct {
		lang, out, want string
	}{
		{"react", "frontend/src/react/messages.ts", "ctx.catalogs[ctx.locale]?.[resolveMessageKey(key)] ?? ctx.catalogs[ctx.locale]?.[key]"},
		{"angular", "frontend/src/angular/messages.ts", "this.catalogs[this.locale]?.[resolveMessageKey(key)] ?? this.catalogs[this.locale]?.[key]"},
	} {
		if _, err := m.Generate(ai18n.CodegenOptions{Language: tc.lang, Output: tc.out}); err != nil {
			t.Fatalf("generate %s: %v", tc.lang, err)
		}
		content := libReadFile(t, filepath.Join(root, tc.out))
		if !strings.Contains(content, tc.want) {
			t.Fatalf("%s runtime missing raw-key catalog fallback:\nwant substring: %s\n%s", tc.lang, tc.want, content)
		}
	}
}

func TestV118LocaleTagPrimarySubtagRequiresLetters(t *testing.T) {
	for _, locale := range []string{"12-US", "e1-US"} {
		if _, err := ai18n.New(t.TempDir()).InitWithSeed(locale, "ai18n"); err == nil || !strings.Contains(err.Error(), "invalid locale tag") {
			t.Fatalf("InitWithSeed(%q) err = %v, want invalid locale tag", locale, err)
		}
	}
	for _, locale := range []string{"en-US", "zh-Hans-CN", "en-419"} {
		if _, err := ai18n.New(t.TempDir()).InitWithSeed(locale, "ai18n"); err != nil {
			t.Fatalf("InitWithSeed(%q): %v", locale, err)
		}
	}
}
