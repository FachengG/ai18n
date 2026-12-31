package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func v121MixedScopesProject(t *testing.T) (*ai18n.Manager, string, map[string]string) {
	t.Helper()
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	batch := []ai18n.MessageInput{
		{Source: "Web Save", Key: "web.save", Namespace: "web", Scope: "frontend", Translations: map[string]string{"zh-CN": "网页保存"}},
		{Source: "Native Title", Key: "macapp.title", Namespace: "macapp", Scope: "shared", Translations: map[string]string{"zh-CN": "原生标题"}},
		{Source: "Backend error", Key: "api.error", Namespace: "api", Scope: "backend", Translations: map[string]string{"zh-CN": "后端错误"}},
	}
	report, err := m.AddBatch(batch, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatal(err)
	}
	tags := map[string]string{}
	for _, item := range report.Items {
		tags[item.Key] = item.Tag
	}
	return m, root, tags
}

func TestExcludeSharedGeneratesStrictFrontendTargets(t *testing.T) {
	m, root, tags := v121MixedScopesProject(t)
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "vue", Output: "web/i18n/loose.ts", MessageScope: "frontend"},
		{Language: "vue", Output: "web/i18n/strict.ts", MessageScope: "frontend", ExcludeShared: true},
		{Language: "locale_json", Output: "web/i18n/strict.en-US.json", Locale: "en-US", MessageScope: "frontend", ExcludeShared: true},
		{Language: "locale_json_keyed", Output: "api/i18n/strict.backend.json", Locale: "en-US", MessageScope: "backend", ExcludeShared: true},
	}
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll: %v", err)
	}

	loose := libReadFile(t, filepath.Join(root, "web/i18n/loose.ts"))
	libContains(t, loose, "web.save", "loose frontend includes web")
	libContains(t, loose, "macapp.title", "frontend scope includes shared by default")

	strict := libReadFile(t, filepath.Join(root, "web/i18n/strict.ts"))
	libContains(t, strict, "web.save", "strict frontend includes web")
	libNotContains(t, strict, "macapp.title", "exclude_shared removes shared from frontend target")
	libNotContains(t, strict, tags["macapp.title"], "exclude_shared removes shared tag from frontend target")

	strictLocale := libReadFile(t, filepath.Join(root, "web/i18n/strict.en-US.json"))
	var values map[string]string
	if err := json.Unmarshal([]byte(strictLocale), &values); err != nil {
		t.Fatalf("decode strict locale json: %v", err)
	}
	if len(values) != 1 || values[tags["web.save"]] != "Web Save" {
		t.Fatalf("strict locale_json = %v, want only web.save", values)
	}

	strictBackend := libReadFile(t, filepath.Join(root, "api/i18n/strict.backend.json"))
	var backendValues map[string]string
	if err := json.Unmarshal([]byte(strictBackend), &backendValues); err != nil {
		t.Fatalf("decode strict backend json: %v", err)
	}
	if len(backendValues) != 1 || backendValues["api.error"] != "Backend error" {
		t.Fatalf("strict backend locale_json_keyed = %v, want only api.error", backendValues)
	}

	// Config round-trip persists both new target fields.
	cfgPath := filepath.Join(t.TempDir(), "ai18n.yaml")
	cfg := ai18n.Config{
		SchemaVersion: 1,
		Generate: []ai18n.CodegenTarget{{
			Language: "vue", Output: "web/i18n/strict.ts", MessageScope: "frontend", ExcludeShared: true, AllowEmpty: true,
		}},
	}
	if err := ai18n.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	loaded, err := ai18n.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if len(loaded.Generate) != 1 || !loaded.Generate[0].ExcludeShared || !loaded.Generate[0].AllowEmpty {
		t.Fatalf("loaded target = %+v, want ExcludeShared + AllowEmpty", loaded.Generate)
	}
}

func TestEmptyFilteredTargetFailsUnlessAllowEmpty(t *testing.T) {
	m, root, _ := v121MixedScopesProject(t)
	m.CodegenTargets = []ai18n.CodegenTarget{{
		Language: "swift", Output: "macapp/Sources/I18n.swift", MessageScope: "shared", ExcludeShared: true,
	}}
	if _, err := m.GenerateAll(); err == nil || !strings.Contains(err.Error(), "selected 0 messages") || !strings.Contains(err.Error(), "allow_empty: true") {
		t.Fatalf("GenerateAll empty filter err = %v, want selected 0 messages hint", err)
	}
	if _, err := os.Stat(filepath.Join(root, "macapp/Sources/I18n.swift")); !os.IsNotExist(err) {
		t.Fatalf("empty filtered target should not be written: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(report.Violations, "\n")
	if !strings.Contains(joined, "selected 0 messages") {
		t.Fatalf("Check violations = %v, want empty filtered target violation", report.Violations)
	}

	// allow_empty explicitly permits an intentionally empty filtered target.
	m.CodegenTargets[0].AllowEmpty = true
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll allow_empty: %v", err)
	}
	raw := libReadFile(t, filepath.Join(root, "macapp/Sources/I18n.swift"))
	libContains(t, raw, "public enum Messages", "allow_empty still writes valid Swift shell")
	clean, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if len(clean.Violations) != 0 {
		t.Fatalf("Check with allow_empty violations = %v", clean.Violations)
	}
}

func TestCheckReportListsUnusedTagsAndKeys(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	batch := []ai18n.MessageInput{
		{Source: "Unused B", Key: "unused.b", Scope: "frontend", Translations: map[string]string{"zh-CN": "未用B"}},
		{Source: "Unused A", Key: "unused.a", Scope: "frontend", Translations: map[string]string{"zh-CN": "未用A"}},
	}
	added, err := m.AddBatch(batch, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatal(err)
	}
	tags := map[string]string{}
	for _, item := range added.Items {
		tags[item.Key] = item.Tag
	}
	report, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if report.Unused != 2 || len(report.UnusedTags) != 2 || len(report.UnusedKeys) != 2 {
		t.Fatalf("unused report = %+v, want 2 tags + 2 keys", report)
	}
	wantTags := []string{tags["unused.a"], tags["unused.b"]}
	if wantTags[0] > wantTags[1] {
		wantTags[0], wantTags[1] = wantTags[1], wantTags[0]
	}
	if report.UnusedTags[0] != wantTags[0] || report.UnusedTags[1] != wantTags[1] {
		t.Fatalf("UnusedTags = %v, want %v", report.UnusedTags, wantTags)
	}
	if report.UnusedKeys[0] != "unused.a" || report.UnusedKeys[1] != "unused.b" {
		t.Fatalf("UnusedKeys = %v, want sorted unused.a, unused.b", report.UnusedKeys)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"unused_tags"`, `"unused_keys"`} {
		if !strings.Contains(string(encoded), field) {
			t.Fatalf("check JSON missing %s: %s", field, encoded)
		}
	}
}

func TestCLIExcludeSharedAndAllowEmptyFlags(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--locale-format", "json")
	batch := filepath.Join(work, "batch.json")
	cliWriteFile(t, batch, `[
  {"source":"Web Only","key":"web.only","namespace":"web","scope":"frontend","translations":{"zh-CN":"仅网页"}},
  {"source":"Native Shared","key":"native.title","namespace":"macapp","scope":"shared","translations":{"zh-CN":"原生标题"}}
]`)
	cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch, "--no-prompt", "--no-generate")

	cliRunOK(t, work, "", "--root", root, "generate", "--language", "locale_json_keyed", "--locale", "en-US",
		"--out", "gen/strict.json", "--message-scope", "frontend", "--exclude-shared", "--json")
	strict := cliReadJSONMap(t, filepath.Join(root, "gen/strict.json"))
	if len(strict) != 1 || strict["web.only"] != "Web Only" {
		t.Fatalf("--exclude-shared output = %v, want only web.only", strict)
	}

	bad := cliRun(t, work, "", "--root", root, "generate", "--language", "locale_json_keyed", "--locale", "en-US",
		"--out", "gen/empty.json", "--message-scope", "shared", "--exclude-shared")
	if bad.Code != 1 || !strings.Contains(bad.Stderr, "selected 0 messages") || !strings.Contains(bad.Stderr, "allow_empty") {
		t.Fatalf("empty filter CLI code=%d stdout=%q stderr=%q", bad.Code, bad.Stdout, bad.Stderr)
	}
	cliRunOK(t, work, "", "--root", root, "generate", "--language", "locale_json_keyed", "--locale", "en-US",
		"--out", "gen/empty.json", "--message-scope", "shared", "--exclude-shared", "--allow-empty", "--json")
	if _, err := os.Stat(filepath.Join(root, "gen/empty.json")); err != nil {
		t.Fatalf("--allow-empty output missing: %v", err)
	}
	help := cliRunOK(t, work, "", "help", "generate")
	for _, want := range []string{"--exclude-shared", "--allow-empty"} {
		if !strings.Contains(help.Stdout, want) {
			t.Fatalf("help generate missing %q", want)
		}
	}
}

func TestGoOutputEmptyFilterFails(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "backend/i18n/messages_gen.go"
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Web Only", Key: "web.only", Scope: "frontend", Translations: map[string]string{"zh-CN": "仅网页"},
	}); err != nil {
		t.Fatal(err)
	}
	m.GoOutputScope = "backend"
	if err := os.Remove(filepath.Join(root, "backend/i18n/messages_gen.go")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := m.GenerateAll(); err == nil || !strings.Contains(err.Error(), "go_output filter selected 0 messages") {
		t.Fatalf("GenerateAll empty go_output filter err = %v, want selected 0 messages", err)
	}
	if _, err := os.Stat(filepath.Join(root, "backend/i18n/messages_gen.go")); !os.IsNotExist(err) {
		t.Fatalf("empty go_output filter wrote messages_gen.go: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(report.Violations, "\n"), "go_output filter selected 0 messages") {
		t.Fatalf("Check violations = %v, want go_output empty filter violation", report.Violations)
	}
	// Clearing the filter restores generation.
	m.GoOutputScope = ""
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll after clearing filter: %v", err)
	}
}
