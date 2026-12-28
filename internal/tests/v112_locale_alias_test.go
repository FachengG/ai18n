package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

// TestV112GoRuntimeNormalizeLocaleAlias locks in the Accept-Language contract
// that an app locale such as "en" resolves to the catalog source locale
// "en-US" (and base-language subtags resolve to their matching catalog locale)
// while unknown locales fall back to the primary locale.
func TestV112GoRuntimeNormalizeLocaleAlias(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	info, err := m.AddMessage(ai18n.MessageInput{
		Source:       "Hello",
		Key:          "greeting",
		Translations: map[string]string{"zh-CN": "你好"},
	})
	if err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	if _, err := m.Generate(ai18n.CodegenOptions{
		Language: "go_runtime",
		Output:   "backend/i18n/runtime_gen.go",
		Package:  "i18n",
	}); err != nil {
		t.Fatalf("generate go_runtime: %v", err)
	}
	modDir := filepath.Join(root, "backend", "i18n")
	libWriteFile(t, filepath.Join(modDir, "go.mod"), "module example.com/rt\n\ngo 1.22\n")
	libWriteFile(t, filepath.Join(modDir, "rt_test.go"), `package i18n

import "testing"

func TestLocaleAliasNormalize(t *testing.T) {
	cases := map[string]string{
		"":                     "en-US",
		"en":                   "en-US",
		"en-US":                "en-US",
		"EN":                   "en-US",
		"en-us":                "en-US",
		"en_US":                "en-US",
		"en-GB":                "en-US",
		"en-US,en;q=0.9":       "en-US",
		"en;q=0.9":             "en-US",
		"zh":                   "zh-CN",
		"zh-CN":                "zh-CN",
		"ZH-cn":                "zh-CN",
		"zh_CN":                "zh-CN",
		"fr-FR":                "en-US",
		// Normalize inspects only the first Accept-Language entry; an unknown
		// preferred locale falls back to the primary catalog locale.
		"fr-FR,en;q=0.5":       "en-US",
		"  en-US , en ;q=0.8 ": "en-US",
	}
	for requested, want := range cases {
		if got := Normalize(requested); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", requested, got, want)
		}
	}
	if got := TranslateTag("en", "`+info.Tag+`"); got != "Hello" {
		t.Fatalf("TranslateTag(en) = %q, want source text", got)
	}
	if got := TranslateTag("zh", "`+info.Tag+`"); got != "你好" {
		t.Fatalf("TranslateTag(zh) = %q, want zh-CN translation", got)
	}
	if got := TranslateTag("en-GB", "`+info.Tag+`"); got != "Hello" {
		t.Fatalf("TranslateTag(en-GB) = %q, want base-language fallback", got)
	}
}
`)
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = modDir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated go_runtime locale alias test failed: %v\n%s", err, out)
	}
}

// TestV112VueRuntimeResolveLocaleAlias locks in the Vue runtime parity: app
// locale "en" resolves to catalog source locale "en-US" through
// resolveLocale/normalizeLocale and the I18n context constructors.
func TestV112VueRuntimeResolveLocaleAlias(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available")
	}
	root := libNewRoot(t)
	m := ai18n.New(root)
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source:       "Hello",
		Key:          "greeting",
		Translations: map[string]string{"zh-CN": "你好"},
	}); err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	if _, err := m.Generate(ai18n.CodegenOptions{
		Language: "vue_runtime",
		Output:   "frontend/src/i18n/runtime.ts",
	}); err != nil {
		t.Fatalf("generate vue_runtime: %v", err)
	}
	// Stub the "vue" runtime imports used at module load so the generated
	// TypeScript helper can be executed directly by Node with type stripping.
	libWriteFile(t, filepath.Join(root, "node_modules", "vue", "package.json"),
		`{"name":"vue","version":"0.0.0","type":"module","main":"index.js"}`+"\n")
	libWriteFile(t, filepath.Join(root, "node_modules", "vue", "index.js"), `
export const computed = (fn) => ({ get value() { return fn(); } });
export const defineComponent = (options) => options;
export const h = (tag) => tag;
export const inject = (_key, fallback) => fallback ?? null;
export const provide = () => {};
export const shallowRef = (value) => ({ value });
`)
	libWriteFile(t, filepath.Join(root, "locale_alias.test.mts"), `
import assert from "node:assert/strict";
import {
  resolveLocale,
  normalizeLocale,
  createI18n,
  createReactiveI18n,
  createVueI18nCompat,
} from "./frontend/src/i18n/runtime.ts";

const catalogs = {
  "en-US": { DrFj: "Hello" },
  "zh-CN": { DrFj: "你好" },
};

assert.equal(resolveLocale("en", catalogs, "en-US"), "en-US");
assert.equal(normalizeLocale("en", catalogs, "en-US"), "en-US");
assert.equal(resolveLocale("en-US", catalogs, "en-US"), "en-US");
assert.equal(resolveLocale("EN", catalogs, "en-US"), "en-US");
assert.equal(resolveLocale("en-us", catalogs, "en-US"), "en-US");
assert.equal(resolveLocale("en_US", catalogs, "en-US"), "en-US");
assert.equal(resolveLocale("en-GB", catalogs, "en-US"), "en-US");
assert.equal(resolveLocale("zh", catalogs, "en-US"), "zh-CN");
assert.equal(resolveLocale("zh-CN", catalogs, "en-US"), "zh-CN");
assert.equal(resolveLocale("zh_CN", catalogs, "en-US"), "zh-CN");
assert.equal(resolveLocale("fr-FR", catalogs, "en-US"), "en-US");
assert.equal(resolveLocale("fr-FR", catalogs), "en-US");

const plain = createI18n("en", catalogs, "en-US");
assert.equal(plain.locale, "en-US");
assert.equal(plain.resolveLocale("en"), "en-US");
assert.equal(plain.resolveLocale("en_GB"), "en-US");
assert.equal(plain.t("DrFj"), "Hello");
assert.equal(plain.te("DrFj"), true);
plain.setLocale("zh");
assert.equal(plain.locale, "zh-CN");
assert.equal(plain.t("DrFj"), "你好");
plain.setLocale("en-GB");
assert.equal(plain.locale, "en-US");
assert.equal(plain.t("DrFj"), "Hello");

const reactive = createReactiveI18n("en", catalogs, "en-US");
assert.equal(reactive.locale.value, "en-US");
assert.equal(reactive.resolveLocale("en"), "en-US");
assert.equal(reactive.t("DrFj"), "Hello");
reactive.setLocale("zh");
assert.equal(reactive.locale.value, "zh-CN");
assert.equal(reactive.t("DrFj"), "你好");
reactive.setLocale("en");
assert.equal(reactive.locale.value, "en-US");
assert.equal(reactive.t("DrFj"), "Hello");

const compat = createVueI18nCompat(reactive);
assert.equal(compat.global.locale.value, "en-US");
assert.equal(compat.global.t("DrFj"), "Hello");
assert.equal(compat.global.getLocaleMessage("en-US").DrFj, "Hello");
console.log("vue locale alias ok");
`)
	if probe := exec.Command(nodePath, "--experimental-strip-types", "-e", ""); probe.Run() != nil {
		t.Skip("node with TypeScript type stripping required (Node >= 22.6)")
	}
	args := []string{"--experimental-strip-types", filepath.Join(root, "locale_alias.test.mts")}
	cmd := exec.Command(nodePath, args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated vue_runtime locale alias test failed: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) == "" {
		t.Fatal("vue runtime test produced no output")
	}
}
