package tests

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestMessageKeysConfigValidation(t *testing.T) {
	work := t.TempDir()
	valid := ai18n.Config{
		SchemaVersion: 1,
		SourceLocale:  "en-US",
		Generate: []ai18n.CodegenTarget{
			{Language: "locale_json_keyed", Output: "i18n/entry.json", MessageKeys: "entry.*,core.login.submit"},
			{Language: "locale_json_keyed", Output: "i18n/all.json", MessageKeys: "*"},
		},
	}
	cfgPath := filepath.Join(work, "valid.json")
	if err := ai18n.SaveConfig(cfgPath, valid); err != nil {
		t.Fatalf("SaveConfig(valid message_keys): %v", err)
	}
	loaded, err := ai18n.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig(valid message_keys): %v", err)
	}
	if len(loaded.Generate) != 2 || loaded.Generate[0].MessageKeys != "entry.*,core.login.submit" || loaded.Generate[1].MessageKeys != "*" {
		t.Fatalf("loaded message_keys = %+v", loaded.Generate)
	}

	invalid := ai18n.Config{
		SchemaVersion: 1,
		SourceLocale:  "en-US",
		Generate: []ai18n.CodegenTarget{
			{Language: "locale_json_keyed", Output: "i18n/bad.json", MessageKeys: "entry.*,,core.login.submit"},
		},
	}
	err = ai18n.SaveConfig(filepath.Join(work, "bad-empty.json"), invalid)
	if err == nil || !strings.Contains(err.Error(), "generate[0]: message_keys contains an empty entry") {
		t.Fatalf("SaveConfig(empty message_keys entry) = %v", err)
	}
	invalid.Generate[0].MessageKeys = "entry.["
	err = ai18n.SaveConfig(filepath.Join(work, "bad-pattern.json"), invalid)
	if err == nil || !strings.Contains(err.Error(), "generate[0]: invalid message_keys pattern") {
		t.Fatalf("SaveConfig(invalid message_keys pattern) = %v", err)
	}

	root := libNewRoot(t)
	m := ai18n.New(root)
	for _, tc := range []struct {
		keys string
		want string
	}{
		{"entry.*,,core.login.submit", "message_keys contains an empty entry"},
		{"entry.[", "invalid message_keys pattern"},
	} {
		_, err := m.Generate(ai18n.CodegenOptions{
			Language: "locale_json_keyed", Output: "i18n/out.json", Locale: "zh-CN", MessageKeys: tc.keys,
		})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("Generate(message_keys=%q) error = %v, want %q", tc.keys, err, tc.want)
		}
	}
}

func TestMessageKeysEntrySubsetWithoutMovingKeys(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	if _, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Login title", Key: "entry.login.title", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "登录标题"}},
		{Source: "Submit", Key: "core.login.submit", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "提交"}},
		{Source: "Save", Key: "core.save", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "保存"}},
		{Source: "Other", Key: "other.dashboard", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "其他"}},
		{Source: "Backend", Key: "api.ready", Namespace: "core", Scope: "backend", Translations: map[string]string{"zh-CN": "后端"}},
		{Source: "Other namespace", Key: "core.otherns", Namespace: "other", Scope: "frontend", Translations: map[string]string{"zh-CN": "其他命名空间"}},
		{Source: "Bare message", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "裸消息"}},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	beforeRaw := libReadFile(t, m.Paths().Manifest)
	m.CodegenTargets = []ai18n.CodegenTarget{
		{
			Language: "locale_json_keyed", Output: "i18n/entry.zh-CN.json", Locale: "zh-CN",
			MessageNamespace: "core", MessageScope: "frontend",
			MessageKeys: "entry.*,core.login.submit",
		},
	}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if afterRaw := libReadFile(t, m.Paths().Manifest); afterRaw != beforeRaw {
		t.Fatalf("generation changed manifest namespace/key metadata:\nbefore=%s\nafter=%s", beforeRaw, afterRaw)
	}
	var got map[string]string
	if err := json.Unmarshal([]byte(libReadFile(t, filepath.Join(root, "i18n/entry.zh-CN.json"))), &got); err != nil {
		t.Fatalf("parse entry subset locale_json_keyed: %v", err)
	}
	want := map[string]string{
		"entry.login.title": "登录标题",
		"core.login.submit": "提交",
	}
	if len(got) != len(want) {
		t.Fatalf("entry subset keys = %+v, want %+v", got, want)
	}
	for key, value := range want {
		if got[key] != value {
			t.Fatalf("entry subset[%q] = %q, want %q (all=%+v)", key, got[key], value, got)
		}
	}
	firstOutput := libReadFile(t, filepath.Join(root, "i18n/entry.zh-CN.json"))
	// Update is idempotent for filtered targets as well.
	if _, err := m.Update(); err != nil {
		t.Fatalf("second Update: %v", err)
	}
	if again := libReadFile(t, filepath.Join(root, "i18n/entry.zh-CN.json")); again != firstOutput {
		t.Fatalf("filtered locale output changed between updates:\nfirst=%s\nagain=%s", firstOutput, again)
	}
	libCheckClean(t, m, "message_keys entry subset")
}

func TestMessageKeysMatchingSemantics(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	report, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Login title", Key: "entry.login.title", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "登录标题"}},
		{Source: "Submit", Key: "core.login.submit", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "提交"}},
		{Source: "Save", Key: "core.save", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "保存"}},
		{Source: "Other", Key: "other.dashboard", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "其他"}},
		{Source: "Backend", Key: "api.ready", Namespace: "core", Scope: "backend", Translations: map[string]string{"zh-CN": "后端"}},
		{Source: "Bare message", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "裸消息"}},
	}, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatal(err)
	}
	tags := map[string]string{}
	for _, item := range report.Items {
		name := item.Key
		if name == "" {
			name = item.Source
		}
		tags[name] = item.Tag
	}
	bareTag := tags["default.bare_message"]
	if bareTag == "" {
		t.Fatalf("missing derived default.bare_message key in %+v", tags)
	}
	gen := func(name string, opts ai18n.CodegenOptions) map[string]string {
		t.Helper()
		out := "i18n/" + name + ".json"
		opts.Language = "locale_json_keyed"
		opts.Output = out
		opts.Locale = "zh-CN"
		path, err := m.Generate(opts)
		if err != nil {
			t.Fatalf("Generate(%s): %v", name, err)
		}
		var values map[string]string
		if err := json.Unmarshal([]byte(libReadFile(t, path)), &values); err != nil {
			t.Fatalf("parse generated %s: %v", name, err)
		}
		return values
	}
	equalMap := func(name string, got, want map[string]string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s = %+v, want %+v", name, got, want)
		}
		for k, v := range want {
			if got[k] != v {
				t.Fatalf("%s[%q] = %q, want %q (all=%+v)", name, k, got[k], v, got)
			}
		}
	}

	// Exact semantic key.
	equalMap("exact key", gen("exact-key", ai18n.CodegenOptions{MessageKeys: "core.save"}), map[string]string{"core.save": "保存"})
	// Exact semantic key via glob.
	equalMap("glob key", gen("glob-key", ai18n.CodegenOptions{MessageKeys: "entry.*"}), map[string]string{"entry.login.title": "登录标题"})
	// Exact stable tag matches a keyed message and still outputs its semantic key.
	equalMap("exact tag of keyed message", gen("tag-keyed", ai18n.CodegenOptions{MessageKeys: tags["core.save"]}), map[string]string{"core.save": "保存"})
	// Tag fallback filter matches an unkeyed message keyed by tag in output.
	equalMap("auto-keyed bare message", gen("tag-bare", ai18n.CodegenOptions{MessageKeys: bareTag}), map[string]string{"default.bare_message": "裸消息"})
	// "*" selects every message in the namespace/scope slice, same as no key filter.
	star := gen("star", ai18n.CodegenOptions{MessageKeys: "*", MessageNamespace: "core", MessageScope: "frontend"})
	all := gen("all", ai18n.CodegenOptions{MessageNamespace: "core", MessageScope: "frontend"})
	equalMap("star equals unfiltered slice", star, all)
	if len(star) != 5 {
		t.Fatalf("frontend core slice = %+v, want 5 entries (entry.login.title, core.login.submit, core.save, other.dashboard, bare tag)", star)
	}
	if _, ok := star["default.bare_message"]; !ok {
		t.Fatalf("frontend core slice missing auto-derived bare_message key: %+v", star)
	}
	// Columns combine with AND.
	and := gen("and", ai18n.CodegenOptions{
		MessageKeys: "core.*,entry.*,api.ready", MessageNamespace: "core", MessageScope: "backend",
	})
	equalMap("AND namespace/scope/keys", and, map[string]string{"api.ready": "后端"})
	// Multiple patterns union within message_keys.
	union := gen("union", ai18n.CodegenOptions{MessageKeys: "core.save,other.*"})
	equalMap("union patterns", union, map[string]string{"core.save": "保存", "other.dashboard": "其他"})
}

func TestMessageKeysConfigGenerateAll(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	if _, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Login title", Key: "entry.login.title", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "登录标题"}},
		{Source: "Submit", Key: "core.login.submit", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "提交"}},
		{Source: "Other", Key: "core.dashboard", Namespace: "core", Scope: "frontend", Translations: map[string]string{"zh-CN": "其他"}},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	cfg := ai18n.Config{
		SchemaVersion: 1,
		SourceLocale:  "en-US",
		Generate: []ai18n.CodegenTarget{
			{
				Language: "locale_json_keyed", Output: "i18n/entry.zh-CN.json", Locale: "zh-CN",
				MessageNamespace: "core", MessageScope: "frontend", MessageKeys: "entry.*",
			},
		},
	}
	cfgPath := filepath.Join(root, ".ai18n.json")
	if err := ai18n.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	loaded, err := ai18n.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if err := m.ApplyConfig(loaded); err != nil {
		t.Fatalf("ApplyConfig: %v", err)
	}
	paths, err := m.GenerateAll()
	if err != nil {
		t.Fatalf("GenerateAll: %v", err)
	}
	if len(paths) != 2 || paths[1] != filepath.Join(root, "i18n/entry.zh-CN.json") {
		t.Fatalf("GenerateAll paths = %v", paths)
	}
	var got map[string]string
	if err := json.Unmarshal([]byte(libReadFile(t, filepath.Join(root, "i18n/entry.zh-CN.json"))), &got); err != nil {
		t.Fatalf("parse config-driven locale_json_keyed: %v", err)
	}
	if len(got) != 1 || got["entry.login.title"] != "登录标题" {
		t.Fatalf("config-driven message_keys output = %+v", got)
	}
	libCheckClean(t, m, "config-driven message_keys")
}
