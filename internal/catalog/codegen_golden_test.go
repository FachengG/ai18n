package catalog

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FachengG/ai18n/internal/codegen"
)

func goldenCodegenManager(t *testing.T, root string) *Manager {
	t.Helper()
	m := New(root)
	m.GoOutput = "gen/messages_gen.go"
	m.GeneratorVersion = "dev"
	if _, err := m.InitWithSeed("en-US", "ai18n"); err != nil {
		t.Fatalf("InitWithSeed: %v", err)
	}
	msgs := []MessageInput{
		{Source: "Hello world", Key: "app.hello", Namespace: "core", Scope: "shared", Description: "greeting", Translations: map[string]string{"zh-CN": "你好世界", "ja-JP": "こんにちは世界"}},
		{Source: "Save changes", Key: "actions.save", Namespace: "web", Scope: "frontend", Context: "button", Translations: map[string]string{"zh-CN": "保存更改", "ja-JP": "変更を保存"}},
		{Source: "Delete item", Key: "actions.delete", Namespace: "web", Scope: "backend", Translations: map[string]string{"zh-CN": "删除项目", "ja-JP": "項目を削除"}},
	}
	for _, in := range msgs {
		if _, err := m.AddMessage(in); err != nil {
			t.Fatalf("AddMessage: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "tmpl.txt"), []byte("Template says {{ app.hello }} / {{ actions.save }}\n"), 0644); err != nil {
		t.Fatalf("write template: %v", err)
	}
	m.CodegenTargets = []CodegenTarget{
		{Language: "go", Output: "gen/messages.go", Package: "i18n"},
		{Language: "go_runtime", Output: "gen/runtime.go", Package: "i18n"},
		{Language: "namespace_manifest", Output: "gen/ns.json"},
		{Language: "python", Output: "gen/messages.py"},
		{Language: "javascript", Output: "gen/messages.js"},
		{Language: "typescript", Output: "gen/messages.ts"},
		{Language: "react", Output: "gen/messages.tsx"},
		{Language: "vue", Output: "gen/messages-vue.ts"},
		{Language: "vue", Output: "gen/messages-vue-import.ts", RuntimeImport: "./runtime.js"},
		{Language: "vue_runtime", Output: "gen/vue-runtime.ts"},
		{Language: "angular", Output: "gen/messages-angular.ts"},
		{Language: "rust", Output: "gen/messages.rs"},
		{Language: "php", Output: "gen/Messages.php", Namespace: `App\I18n`, Class: "Messages"},
		{Language: "java", Output: "gen/Messages.java", Package: "com.example.i18n", Class: "Messages"},
		{Language: "csharp", Output: "gen/Messages.cs", Namespace: "App.I18n", Class: "Messages"},
		{Language: "ruby", Output: "gen/messages.rb"},
		{Language: "kotlin", Output: "gen/Messages.kt", Package: "com.example.i18n", Class: "Messages"},
		{Language: "swift", Output: "gen/Messages.swift", Class: "Messages"},
		{Language: "apple_strings", Output: "gen/strings/{locale_dir}.lproj/Localizable.strings"},
		{Language: "key_map", Output: "gen/key_map.json"},
		{Language: "locale_json", Output: "gen/locale_{locale}.json"},
		{Language: "locale_json_keyed", Output: "gen/locale_keyed_{locale}.json"},
		{Language: "markdown", Output: "gen/README.md", Template: "tmpl.txt"},
		{Language: "template", Output: "gen/template.txt", Template: "tmpl.txt"},
	}
	return m
}

func TestCodegenGoldenOutputs(t *testing.T) {
	root := t.TempDir()
	m := goldenCodegenManager(t, root)
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll: %v", err)
	}
	goldenRoot := filepath.Join("testdata", "codegen_golden")
	var expected []string
	if err := filepath.Walk(goldenRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(goldenRoot, path)
		if err != nil {
			return err
		}
		rel = strings.TrimSuffix(rel, ".golden")
		expected = append(expected, rel)
		return nil
	}); err != nil {
		t.Fatalf("walk golden: %v", err)
	}
	if len(expected) < 27 {
		t.Fatalf("golden tree incomplete: %d files", len(expected))
	}
	goldenSet := map[string]bool{}
	for _, rel := range expected {
		goldenSet[filepath.ToSlash(rel)] = true
		want, err := os.ReadFile(filepath.Join(goldenRoot, rel+".golden"))
		if err != nil {
			t.Fatalf("read golden %s: %v", rel, err)
		}
		got, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("missing generated output %s: %v", rel, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("generated output %s differs from golden", rel)
		}
	}
	// Fail on extra generated files not covered by the golden tree.
	if err := filepath.Walk(filepath.Join(root, "gen"), func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if !goldenSet[filepath.ToSlash(rel)] {
			t.Errorf("generated file %s has no golden counterpart", filepath.ToSlash(rel))
		}
		return nil
	}); err != nil {
		t.Fatalf("walk generated: %v", err)
	}
	// Every registered canonical target must be exercised by the golden fixture.
	goldenLangs := map[string]bool{}
	for _, target := range m.CodegenTargets {
		if canonical, ok := codegen.Canonical(target.Language); ok {
			goldenLangs[canonical] = true
		}
	}
	for _, def := range codegen.TargetDefs() {
		if !goldenLangs[def.Canonical] {
			t.Errorf("golden fixture does not generate target %q", def.Canonical)
		}
	}
}

func TestCodegenAliasOutputsMatchCanonical(t *testing.T) {
	root := t.TempDir()
	m := goldenCodegenManager(t, root)
	cases := [][2]string{
		{"javascript", "js"}, {"typescript", "ts"}, {"csharp", "cs"}, {"csharp", "c#"},
		{"ruby", "rb"}, {"kotlin", "kt"}, {"go_runtime", "go-runtime"},
		{"namespace_manifest", "namespace-manifest"}, {"vue_runtime", "vue-runtime"},
		{"apple_strings", "apple-strings"}, {"key_map", "key-map"},
		{"locale_json", "locale-json"}, {"locale_json_keyed", "locale-json-keyed"},
	}
	for i, pair := range cases {
		canon, alias := pair[0], pair[1]
		base := CodegenOptions{Output: "gen/alias-" + canon + ".out", Class: "Messages", Package: "i18n", Namespace: "App.I18n", Template: "tmpl.txt"}
		if canon == "apple_strings" {
			base.Output = "gen/alias-strings-{locale_dir}.lproj/Localizable.strings"
		}
		optsA := base
		optsA.Language = canon
		pathA, err := m.Generate(optsA)
		if err != nil {
			t.Fatalf("Generate canonical %s: %v", canon, err)
		}
		optsB := base
		optsB.Language = alias
		optsB.Output = "gen/alias2-" + canon + ".out"
		if canon == "apple_strings" {
			optsB.Output = "gen/alias2-strings-{locale_dir}.lproj/Localizable.strings"
		}
		pathB, err := m.Generate(optsB)
		if err != nil {
			t.Fatalf("Generate alias %s: %v", alias, err)
		}
		rawA, err := os.ReadFile(pathA)
		if err != nil {
			t.Fatal(err)
		}
		rawB, err := os.ReadFile(pathB)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(rawA, rawB) {
			t.Fatalf("alias %q differs from canonical %q (case %d)", alias, canon, i)
		}
	}
}

func TestGenerateRuntimeImportErrorPrecedence(t *testing.T) {
	root := t.TempDir()
	m := New(root)
	if _, err := m.InitWithSeed("en-US", "ai18n"); err != nil {
		t.Fatal(err)
	}
	_, err := m.Generate(CodegenOptions{Language: "cobol", Output: "gen/x.txt", RuntimeImport: "./runtime.js"})
	if err == nil || !strings.Contains(err.Error(), "runtime_import is only supported for vue targets") {
		t.Fatalf("unknown language + runtime_import error = %v", err)
	}
	_, err = m.Generate(CodegenOptions{Language: "cobol", Output: "gen/x.txt"})
	if err == nil || !strings.Contains(err.Error(), `unsupported target language "cobol"`) {
		t.Fatalf("unknown language error = %v", err)
	}
	// apple_strings takes a dedicated write path; it must still reject
	// runtime_import like every non-vue target.
	_, err = m.Generate(CodegenOptions{Language: "apple_strings", Output: "gen/strings", RuntimeImport: "./runtime.js"})
	if err == nil || !strings.Contains(err.Error(), "runtime_import is only supported for vue targets") {
		t.Fatalf("apple_strings + runtime_import error = %v", err)
	}
	_, err = m.Generate(CodegenOptions{Language: "apple-strings", Output: "gen/strings", RuntimeImport: "./runtime.js"})
	if err == nil || !strings.Contains(err.Error(), "runtime_import is only supported for vue targets") {
		t.Fatalf("apple-strings alias + runtime_import error = %v", err)
	}
}

func TestAppleStringsRejectsRuntimeImportAcrossGenerationPaths(t *testing.T) {
	root := t.TempDir()
	m := goldenCodegenManager(t, root)
	m.CodegenTargets = []CodegenTarget{
		{Language: "apple_strings", Output: "gen/strings", RuntimeImport: "./runtime.js"},
	}
	const wantErr = "runtime_import is only supported for vue targets"
	opts := CodegenOptions{Language: "apple_strings", Output: "gen/strings", RuntimeImport: "./runtime.js"}
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"Generate", func() error { _, err := m.Generate(opts); return err }},
		{"GenerateFiles", func() error { _, err := m.GenerateFiles(opts); return err }},
		{"GenerateAll", func() error { _, err := m.GenerateAll(); return err }},
		{"GenerateConfigured", func() error { _, err := m.GenerateConfigured(); return err }},
	} {
		err := tc.run()
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Errorf("%s error = %v, want runtime_import error", tc.name, err)
		}
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	found := false
	for _, violation := range report.Violations {
		if strings.Contains(violation, wantErr) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Check violations = %v, want runtime_import violation", report.Violations)
	}
}
