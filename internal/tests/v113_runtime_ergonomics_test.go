package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestV113GoRuntimeSourceAlias(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source:       "Hello",
		Key:          "greeting",
		Translations: map[string]string{"zh-CN": "你好"},
	}); err != nil {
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

func TestRuntimeErgonomics(t *testing.T) {
	key := MessageKey{source: "Hello", tag: "DrFj"}
	if got := M(key); got != "DrFj" {
		t.Fatalf("M(key) = %q, want stable tag", got)
	}
	if got := Text(key); got != "Hello" {
		t.Fatalf("Text(key) = %q, want canonical source", got)
	}
	if got := Source(key); got != "Hello" {
		t.Fatalf("Source(key) = %q, want canonical source", got)
	}
	if got := TKey("zh-CN", key, nil); got != "你好" {
		t.Fatalf("TKey(zh-CN) = %q", got)
	}
	if got := TranslateTag("zh-CN", "DrFj"); got != "你好" {
		t.Fatalf("TranslateTag(zh-CN) = %q", got)
	}
	if got := Translate("en", "DrFj"); got != "Hello" {
		t.Fatalf("Translate(en) = %q", got)
	}
	if got := Interpolate("Hi {name}", map[string]string{"name": "A"}); got != "Hi A" {
		t.Fatalf("Interpolate = %q", got)
	}
}
`)
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = modDir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated go_runtime ergonomics test failed: %v\n%s", err, out)
	}
}

func TestV113VueRuntimeGlobalFallbackAndPlugin(t *testing.T) {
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
	libWriteFile(t, filepath.Join(root, "node_modules", "vue", "package.json"),
		`{"name":"vue","version":"0.0.0","type":"module","main":"index.js"}`+"\n")
	libWriteFile(t, filepath.Join(root, "node_modules", "vue", "index.js"), `
export const computed = (fn) => ({ get value() { return fn(); } });
export const defineComponent = (options) => options;
export const h = (tag, _props, children) => ({ tag, children });
export let __injected = new Map();
export const __setInjected = (entries) => { __injected = entries ?? new Map(); };
export const inject = (key, fallback) => (__injected.has(key) ? __injected.get(key) : fallback ?? null);
export const provide = (key, value) => { __injected.set(key, value); };
export const shallowRef = (value) => ({ value });
`)
	libWriteFile(t, filepath.Join(root, "runtime_ergonomics.test.mts"), `
import assert from "node:assert/strict";
import {
  I18nT,
  I18nInjectionKey,
  clearGlobalI18n,
  createI18n,
  createI18nPlugin,
  createReactiveI18n,
  createVueI18nCompat,
  setGlobalI18n,
  useI18n,
  useReactiveI18n,
} from "./frontend/src/i18n/runtime.ts";
import { __setInjected } from "vue";

const catalogs = {
  "en-US": { DrFj: "Hello" },
  "zh-CN": { DrFj: "你好" },
};
const props = { i18nKey: "DrFj", keypath: "", params: {}, tag: "span" };
const renderText = () => {
  const vnode = (I18nT as any).setup(props, { slots: {} })() as { children: unknown[] };
  return vnode.children.join("");
};

assert.throws(() => useI18n(), /^Error: ai18n: provideI18n\(\) must be called in a parent component/);
assert.throws(() => useReactiveI18n(), /provideI18n\(\) must be called in a parent component/);
assert.throws(() => renderText(), /provideI18n\(\) must be called in a parent component/);

const reactive = createReactiveI18n("en", catalogs, "en-US");
setGlobalI18n(reactive);
assert.equal(useReactiveI18n(), reactive);
assert.equal(useI18n().locale, "en-US");
assert.equal(useI18n().t("DrFj"), "Hello");
assert.equal(renderText(), "Hello");
reactive.setLocale("zh");
assert.equal(useI18n().locale, "zh-CN");
assert.equal(useI18n().t("DrFj"), "你好");
assert.equal(renderText(), "你好");

// Setting a plain global clears the reactive fallback.
const plain = createI18n("en", catalogs, "en-US");
setGlobalI18n(plain);
assert.equal(useI18n(), plain);
assert.equal(useI18n().t("DrFj"), "Hello");
const wrapped = useReactiveI18n();
assert.equal(wrapped.locale.value, "en-US");
assert.equal(wrapped.t("DrFj"), "Hello");
plain.setLocale("zh");
assert.equal(useI18n().locale, "zh-CN");
assert.equal(useReactiveI18n().locale.value, "zh-CN");
assert.equal(useReactiveI18n().t("DrFj"), "你好");

clearGlobalI18n();
assert.throws(() => useI18n(), /provideI18n\(\) must be called/);
assert.throws(() => renderText(), /provideI18n\(\) must be called/);

// Plugin install provides injection keys and $t/$i18n global properties.
const provided = new Map<unknown, unknown>();
const globalProperties: Record<string, unknown> = {};
const fakeApp = {
  provide(key: unknown, value: unknown) {
    provided.set(key, value);
  },
  config: { globalProperties },
};
(createI18nPlugin(reactive) as any).install(fakeApp);
assert.equal(provided.size, 2);
assert.equal(typeof globalProperties.$t, "function");
assert.equal((globalProperties.$t as (key: string) => string)("DrFj"), "你好");
assert.equal(globalProperties.$i18n, reactive);

provided.clear();
const plainProperties: Record<string, unknown> = {};
const plainApp = {
  provide(key: unknown, value: unknown) {
    provided.set(key, value);
  },
  config: { globalProperties: plainProperties },
};
(createI18nPlugin(plain) as any).install(plainApp);
assert.equal(provided.size, 1);
assert.equal(typeof plainProperties.$t, "function");
assert.equal((plainProperties.$t as (key: string) => string)("DrFj"), "你好");
assert.equal(plainProperties.$i18n, plain);

// Injected plain provider wins over a configured global reactive fallback.
const globalReactive = createReactiveI18n("en", catalogs, "en-US");
const injectedPlain = createI18n("zh", catalogs, "en-US");
setGlobalI18n(globalReactive);
__setInjected(new Map([[I18nInjectionKey, injectedPlain]]));
assert.equal(useI18n(), injectedPlain);
assert.equal(useI18n().t("DrFj"), "你好");
const fromInjected = useReactiveI18n();
assert.equal(fromInjected.locale.value, "zh-CN");
assert.equal(fromInjected.t("DrFj"), "你好");
assert.equal(renderText(), "你好");
assert.notEqual(useReactiveI18n(), globalReactive);
__setInjected(new Map());
clearGlobalI18n();

const compat = createVueI18nCompat(reactive);
assert.deepEqual(compat.global.getLocaleMessage("en-US"), { DrFj: "Hello" });
console.log("vue runtime ergonomics ok");
`)
	if probe := exec.Command(nodePath, "--experimental-strip-types", "-e", ""); probe.Run() != nil {
		t.Skip("node with TypeScript type stripping required (Node >= 22.6)")
	}
	cmd := exec.Command(nodePath, "--experimental-strip-types", filepath.Join(root, "runtime_ergonomics.test.mts"))
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated vue_runtime ergonomics test failed: %v\n%s", err, out)
	}
	if string(out) == "" {
		t.Fatal("vue runtime ergonomics test produced no output")
	}
}
