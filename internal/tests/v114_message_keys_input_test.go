package tests

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func v114MessageKeysProject(t *testing.T) (*ai18n.Manager, string) {
	t.Helper()
	root := libNewRoot(t)
	m := ai18n.New(root)
	if _, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Login title", Key: "entry.login.title", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "登录标题"}},
		{Source: "Submit", Key: "core.login.submit", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "提交"}},
		{Source: "Save", Key: "core.save", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "保存"}},
		{Source: "Other", Key: "other.dashboard", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "其他"}},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	return m, root
}

func v114ReadKeyed(t *testing.T, path string) map[string]string {
	t.Helper()
	var got map[string]string
	if err := json.Unmarshal([]byte(libReadFile(t, path)), &got); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return got
}

func TestV114MessageKeysYAMLListAndJSONArray(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	if _, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Login title", Key: "entry.login.title", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "登录标题"}},
		{Source: "Submit", Key: "core.login.submit", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "提交"}},
		{Source: "Save", Key: "core.save", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "保存"}},
		{Source: "Other", Key: "other.dashboard", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "其他"}},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	yamlPath := filepath.Join(root, "ai18n.yaml")
	libWriteFile(t, yamlPath, `schema_version: 1
source_locale: en-US
generate:
  - language: locale_json_keyed
    output: i18n/entry.zh-CN.json
    locale: zh-CN
    message_keys:
      - entry.*
      - core.login.submit
      - core.save
`)
	loaded, err := ai18n.LoadConfig(yamlPath)
	if err != nil {
		t.Fatalf("LoadConfig(YAML list): %v", err)
	}
	if len(loaded.Generate) != 1 || string(loaded.Generate[0].MessageKeys) != "entry.*,core.login.submit,core.save" {
		t.Fatalf("YAML list message_keys = %+v", loaded.Generate)
	}
	if err := m.ApplyConfig(loaded); err != nil {
		t.Fatalf("ApplyConfig: %v", err)
	}
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll: %v", err)
	}
	got := v114ReadKeyed(t, filepath.Join(root, "i18n/entry.zh-CN.json"))
	want := map[string]string{"entry.login.title": "登录标题", "core.login.submit": "提交", "core.save": "保存"}
	if len(got) != len(want) {
		t.Fatalf("YAML list output = %+v, want %+v", got, want)
	}
	for key, value := range want {
		if got[key] != value {
			t.Fatalf("YAML list output[%q] = %q, want %q (all=%+v)", key, got[key], value, got)
		}
	}
	libCheckClean(t, m, "YAML list message_keys")

	// SaveConfig roundtrip keeps the same filter semantics (string serialization).
	roundPath := filepath.Join(root, "roundtrip.yaml")
	if err := ai18n.SaveConfig(roundPath, loaded); err != nil {
		t.Fatalf("SaveConfig(roundtrip): %v", err)
	}
	reloaded, err := ai18n.LoadConfig(roundPath)
	if err != nil {
		t.Fatalf("LoadConfig(roundtrip): %v", err)
	}
	if len(reloaded.Generate) != 1 || string(reloaded.Generate[0].MessageKeys) != "entry.*,core.login.submit,core.save" {
		t.Fatalf("roundtrip message_keys = %+v", reloaded.Generate)
	}

	// JSON config accepts an array as well.
	jsonPath := filepath.Join(t.TempDir(), "ai18n.json")
	libWriteFile(t, jsonPath, `{
  "schema_version": 1,
  "source_locale": "en-US",
  "generate": [
    {
      "language": "locale_json_keyed",
      "output": "i18n/json.zh-CN.json",
      "locale": "zh-CN",
      "message_keys": ["entry.*", "core.save"]
    }
  ]
}`)
	jsonCfg, err := ai18n.LoadConfig(jsonPath)
	if err != nil {
		t.Fatalf("LoadConfig(JSON array): %v", err)
	}
	if string(jsonCfg.Generate[0].MessageKeys) != "entry.*,core.save" {
		t.Fatalf("JSON array message_keys = %q", jsonCfg.Generate[0].MessageKeys)
	}
	jsonOut, err := m.Generate(ai18n.CodegenOptions{
		Language: "locale_json_keyed", Output: "i18n/json.zh-CN.json", Locale: "zh-CN",
		MessageKeys: string(jsonCfg.Generate[0].MessageKeys),
	})
	if err != nil {
		t.Fatalf("generate JSON array config: %v", err)
	}
	got = v114ReadKeyed(t, jsonOut)
	if len(got) != 2 || got["entry.login.title"] != "登录标题" || got["core.save"] != "保存" {
		t.Fatalf("JSON array output = %+v", got)
	}

	// Invalid list entries are rejected.
	badYAML := filepath.Join(t.TempDir(), "bad.yaml")
	libWriteFile(t, badYAML, `schema_version: 1
generate:
  - language: locale_json_keyed
    output: out.json
    message_keys:
      - entry.*
      - 42
`)
	if _, err := ai18n.LoadConfig(badYAML); err == nil {
		t.Fatal("LoadConfig(YAML list with non-string entry) succeeded")
	}
	badJSON := filepath.Join(t.TempDir(), "bad.json")
	libWriteFile(t, badJSON, `{"schema_version":1,"generate":[{"language":"locale_json_keyed","output":"out.json","message_keys":["entry.*",42]}]}`)
	if _, err := ai18n.LoadConfig(badJSON); err == nil {
		t.Fatal("LoadConfig(JSON array with non-string entry) succeeded")
	}
}

func TestV114MessageKeysFileConfigAndFreshness(t *testing.T) {
	m, root := v114MessageKeysProject(t)
	keysPath := filepath.Join(root, "i18n", "keys.txt")
	libWriteFile(t, keysPath, `# entry allowlist
entry.*, core.login.submit

core.save
`)
	cfg := ai18n.Config{
		SchemaVersion: 1,
		SourceLocale:  "en-US",
		Generate: []ai18n.CodegenTarget{
			{
				Language: "locale_json_keyed", Output: "i18n/entry.zh-CN.json", Locale: "zh-CN",
				MessageKeysFile: "i18n/keys.txt",
			},
		},
	}
	if err := ai18n.SaveConfig(filepath.Join(root, ".ai18n.json"), cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	if err := m.ApplyConfig(cfg); err != nil {
		t.Fatalf("ApplyConfig: %v", err)
	}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got := v114ReadKeyed(t, filepath.Join(root, "i18n/entry.zh-CN.json"))
	want := map[string]string{"entry.login.title": "登录标题", "core.login.submit": "提交", "core.save": "保存"}
	if len(got) != len(want) {
		t.Fatalf("message_keys_file output = %+v, want %+v", got, want)
	}
	for key, value := range want {
		if got[key] != value {
			t.Fatalf("message_keys_file output[%q] = %q, want %q", key, got[key], value)
		}
	}
	libCheckClean(t, m, "message_keys_file config")

	// Changing the keys file makes the generated output stale; Update regenerates it.
	libWriteFile(t, keysPath, "entry.*\n")
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check after keys file change: %v", err)
	}
	joined := strings.Join(report.Violations, "\n")
	if !strings.Contains(joined, "stale or missing") {
		t.Fatalf("Check after keys file change = %v, want stale violation", report.Violations)
	}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update after keys file change: %v", err)
	}
	got = v114ReadKeyed(t, filepath.Join(root, "i18n/entry.zh-CN.json"))
	if len(got) != 1 || got["entry.login.title"] != "登录标题" {
		t.Fatalf("output after keys file shrink = %+v", got)
	}
	libCheckClean(t, m, "after keys file shrink")

	// Missing, empty, empty-entry, and invalid-pattern files fail clearly.
	badRoot := libNewRoot(t)
	badM := ai18n.New(badRoot)
	if _, err := badM.AddMessage(ai18n.MessageInput{
		Source: "Login title", Key: "entry.login.title", Translations: map[string]string{"zh-CN": "登录标题"},
	}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		content string
		want    string
	}{
		{"missing", "", "message_keys_file missing.txt"},
		{"empty", "# only comments\n\n", "message_keys_file empty.txt contains no patterns"},
		{"empty-entry", "entry.*,,core.save\n", "message_keys_file empty-entry.txt: message_keys contains an empty entry"},
		{"invalid", "entry.[\n", "invalid message_keys pattern"},
	} {
		file := tc.name + ".txt"
		if tc.name != "missing" {
			libWriteFile(t, filepath.Join(badRoot, file), tc.content)
		}
		_, err := badM.Generate(ai18n.CodegenOptions{
			Language: "locale_json_keyed", Output: "i18n/bad.json", Locale: "zh-CN", MessageKeysFile: file,
		})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("Generate(message_keys_file=%s) error = %v, want %q", file, err, tc.want)
		}
	}
	// Check surfaces missing keys files as a codegen violation.
	badM.CodegenTargets = []ai18n.CodegenTarget{{
		Language: "locale_json_keyed", Output: "i18n/bad.json", Locale: "zh-CN", MessageKeysFile: "absent.txt",
	}}
	if badReport, err := badM.Check(); err != nil || len(badReport.Violations) == 0 || !strings.Contains(strings.Join(badReport.Violations, "\n"), "message_keys_file absent.txt") {
		t.Fatalf("Check missing keys file report=%+v err=%v", badReport.Violations, err)
	}

	// message_keys and message_keys_file are mutually exclusive in config and options.
	bothCfg := ai18n.Config{
		SchemaVersion: 1,
		SourceLocale:  "en-US",
		Generate: []ai18n.CodegenTarget{{
			Language: "locale_json_keyed", Output: "out.json", MessageKeys: "entry.*", MessageKeysFile: "i18n/keys.txt",
		}},
	}
	if err := ai18n.SaveConfig(filepath.Join(t.TempDir(), "both.json"), bothCfg); err == nil || !strings.Contains(err.Error(), "generate[0]: message_keys and message_keys_file cannot be used together") {
		t.Fatalf("SaveConfig(both message_keys fields) = %v", err)
	}
	if _, err := badM.Generate(ai18n.CodegenOptions{
		Language: "locale_json_keyed", Output: "i18n/both.json", MessageKeys: "entry.*", MessageKeysFile: "empty.txt",
	}); err == nil || !strings.Contains(err.Error(), "message_keys and message_keys_file cannot be used together") {
		t.Fatalf("Generate(both message_keys fields) = %v", err)
	}
}

func TestV114CLIMessageKeysFileFlag(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	for _, msg := range []struct{ key, source, zh string }{
		{"entry.login.title", "Login title", "登录标题"},
		{"core.login.submit", "Submit", "提交"},
		{"core.save", "Save", "保存"},
		{"other.dashboard", "Other", "其他"},
	} {
		cliRunOK(t, work, "", "--root", root, "add", msg.source, "--key", msg.key,
			"--translation", "zh-CN="+msg.zh, "--no-prompt", "--no-generate")
	}
	keysRel := "i18n/keys.txt"
	cliWriteFile(t, filepath.Join(root, keysRel), "# entry\nentry.*\ncore.save\n")

	res := cliRunOK(t, work, "", "--root", root, "generate",
		"--language", "locale_json_keyed", "--out", "i18n/entry.zh-CN.json",
		"--locale", "zh-CN", "--message-keys-file", keysRel)
	if !strings.Contains(res.Stdout, "generated locale_json_keyed interface") {
		t.Fatalf("CLI generate --message-keys-file stdout = %q", res.Stdout)
	}
	got := v114ReadKeyed(t, filepath.Join(root, "i18n/entry.zh-CN.json"))
	if len(got) != 2 || got["entry.login.title"] != "登录标题" || got["core.save"] != "保存" {
		t.Fatalf("CLI --message-keys-file output = %+v", got)
	}

	both := cliRun(t, work, "", "--root", root, "generate",
		"--language", "locale_json_keyed", "--out", "i18n/nope.json",
		"--message-keys", "entry.*", "--message-keys-file", keysRel)
	if both.Code != 2 || both.Stdout != "" || !strings.Contains(both.Stderr, "--message-keys and --message-keys-file cannot be used together") {
		t.Fatalf("CLI both keys flags code=%d stdout=%q stderr=%q", both.Code, both.Stdout, both.Stderr)
	}

	help := cliRunOK(t, work, "", "help", "generate")
	if !strings.Contains(help.Stdout, "--message-keys-file") {
		t.Fatalf("help generate missing --message-keys-file:\n%s", help.Stdout)
	}

	cliWriteFile(t, filepath.Join(root, "bad-keys.txt"), "entry.[\n")
	bad := cliRun(t, work, "", "--root", root, "generate",
		"--language", "locale_json_keyed", "--out", "i18n/bad.json",
		"--message-keys-file", "bad-keys.txt")
	if bad.Code != 1 || bad.Stdout != "" || !strings.HasPrefix(bad.Stderr, "ai18n: ") || !strings.Contains(bad.Stderr, "invalid message_keys pattern") {
		t.Fatalf("CLI invalid keys file code=%d stdout=%q stderr=%q", bad.Code, bad.Stdout, bad.Stderr)
	}
	missing := cliRun(t, work, "", "--root", root, "generate",
		"--language", "locale_json_keyed", "--out", "i18n/missing.json",
		"--message-keys-file", "no-such-keys.txt")
	if missing.Code != 1 || missing.Stdout != "" || !strings.HasPrefix(missing.Stderr, "ai18n: ") || !strings.Contains(missing.Stderr, "message_keys_file no-such-keys.txt") {
		t.Fatalf("CLI missing keys file code=%d stdout=%q stderr=%q", missing.Code, missing.Stdout, missing.Stderr)
	}
}
