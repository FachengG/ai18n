package tests

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

var randomPlainSeedPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

func TestV106RandomSeedAndConfigPersistence(t *testing.T) {
	first, err := ai18n.RandomSeed()
	if err != nil {
		t.Fatal(err)
	}
	second, err := ai18n.RandomSeed()
	if err != nil {
		t.Fatal(err)
	}
	if !randomPlainSeedPattern.MatchString(first) || !randomPlainSeedPattern.MatchString(second) || first == second {
		t.Fatalf("RandomSeed plain format = %q / %q", first, second)
	}
	codec, err := ai18n.NewTagCodec(first)
	if err != nil || codec.Seed() != first {
		t.Fatalf("NewTagCodec(random plain seed) err=%v seedmatch=%v", err, codec != nil && codec.Seed() == first)
	}
	tag := codec.TagForSlot(1)
	if slot, ok := codec.SlotForTag(tag); !ok || slot != 1 || codec.TagForSlot(1) != tag {
		t.Fatalf("random plain seed tag roundtrip tag=%q slot=%d ok=%v", tag, slot, ok)
	}

	work := t.TempDir()
	root := t.TempDir()
	res := cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--random-seed")
	seed := cliManifestSeed(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	if !randomPlainSeedPattern.MatchString(seed) {
		t.Fatalf("manifest random seed = %q, want 32 lowercase hex chars", seed)
	}
	if !strings.Contains(res.Stdout, "seed="+seed) {
		t.Fatalf("init stdout should display the short plain seed: %s", res.Stdout)
	}
	cfg := cliLoadConfig(t, filepath.Join(root, ai18n.ConfigFile))
	if cfg.Seed != seed {
		t.Fatalf("config seed = %q, want manifest seed %q", cfg.Seed, seed)
	}
	if strings.Contains(res.Stderr, seed) || !strings.Contains(res.Stderr, "project config seed field and manifest.json") {
		t.Fatalf("custom seed warning should not repeat full seed: stderr=%q", res.Stderr)
	}
	if chk := cliRunOK(t, work, "", "--root", root, "check"); !strings.Contains(chk.Stdout, "ai18n: ok") {
		t.Fatalf("check immediately after init failed: %s", chk.Stdout)
	}
	if strings.Contains(res.Stdout, "(full seed stored in config and manifest)") {
		t.Fatalf("init stdout has unexpected full-seed hint for short seed: %s", res.Stdout)
	}
	for _, cmd := range []string{"doctor", "status"} {
		out := cliRunOK(t, work, "", "--root", root, cmd, "--json")
		var payload struct {
			Seed        string `json:"seed"`
			SeedDisplay string `json:"seed_display"`
		}
		if err := json.Unmarshal([]byte(out.Stdout), &payload); err != nil {
			t.Fatalf("%s --json parse: %v", cmd, err)
		}
		if payload.Seed != seed || payload.SeedDisplay != seed {
			t.Fatalf("%s --json seed fields = %q / %q", cmd, payload.Seed, payload.SeedDisplay)
		}
	}
	// Default init also records the stable seed in the config so the catalog
	// and config stay aligned.
	defRoot := t.TempDir()
	cliInitProject(t, defRoot)
	defCfg := cliLoadConfig(t, filepath.Join(defRoot, ai18n.ConfigFile))
	if defCfg.Seed != ai18n.DefaultSeed {
		t.Fatalf("default config seed = %q, want %q", defCfg.Seed, ai18n.DefaultSeed)
	}
	// A config seed mismatch is fail-closed.
	defCfg.Seed = first
	cliSaveConfig(t, filepath.Join(defRoot, ai18n.ConfigFile), defCfg)
	bad := cliRun(t, work, "", "--root", defRoot, "check", "--json")
	if bad.Code != 1 || !strings.Contains(bad.Stdout, "does not match manifest seed") {
		t.Fatalf("config seed mismatch check code=%d stdout=%q stderr=%q", bad.Code, bad.Stdout, bad.Stderr)
	}
	// Invalid config seed is rejected.
	badCfg := ai18n.Config{SchemaVersion: 1, SourceLocale: "en-US", Seed: "bad.HIDSEED1.bad.bad"}
	if err := ai18n.SaveConfig(filepath.Join(work, "bad-seed.yaml"), badCfg); err == nil || !strings.Contains(err.Error(), "invalid seed") || !strings.Contains(err.Error(), "Structured Seeds are not supported") {
		t.Fatalf("invalid config seed validation = %v", err)
	}
	// Random seeds use handyid Basic mode (4..12 chars, Basic capacity).
	readable, err := ai18n.NewTagCodec(seed)
	if err != nil || readable.MinLength() != 4 || readable.MaxLength() != 12 || readable.TotalSlots() != 4311578947360000 {
		t.Fatalf("random seed codec err=%v bounds=%d..%d slots=%d", err, readable.MinLength(), readable.MaxLength(), readable.TotalSlots())
	}
	for slot := int64(1); slot <= 64; slot++ {
		tag := readable.TagForSlot(slot)
		if len(tag) < 4 || len(tag) > 12 {
			t.Fatalf("slot %d tag %q outside 4..12", slot, tag)
		}
		if back, ok := readable.SlotForTag(tag); !ok || back != slot {
			t.Fatalf("slot %d tag %q roundtrip = %d,%v", slot, tag, back, ok)
		}
	}
}

func TestV106MetadataCommentModesAndSetRefresh(t *testing.T) {
	work := t.TempDir()
	modes := []string{"off", "duplicates", "compact", "all"}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			cliInitProject(t, root, "--locale-format", "i18n", "--locale-layout", "bundle", "--metadata-comments", mode)
			batch := filepath.Join(work, "batch-"+mode+".json")
			cliWriteFile(t, batch, `[
  {"source":"Status","key":"a.status","context":"tab badge","translations":{"zh-CN":"状态"}},
  {"source":"Status","key":"b.status","context":"rule status","translations":{"zh-CN":"规则状态"}},
  {"source":"Unique","key":"c.unique","namespace":"common","scope":"frontend","translations":{"zh-CN":"唯一"}}
]`)
			cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch, "--no-prompt", "--no-generate")
			bundle := libReadFile(t, filepath.Join(root, "backend", "i18n", "locales", "all.i18n"))
			switch mode {
			case "off":
				if strings.Contains(bundle, "# ai18n") {
					t.Fatalf("metadata_comments=off still emitted comments:\n%s", bundle)
				}
			case "duplicates":
				// duplicates is a legacy alias for compact: every metadata entry
				// is annotated, including unique entries.
				if !strings.Contains(bundle, `# ai18n key="a.status" context="tab badge"`) || !strings.Contains(bundle, `# ai18n key="b.status"`) || !strings.Contains(bundle, `# ai18n key="c.unique"`) {
					t.Fatalf("duplicates mode missing compact single-line metadata:\n%s", bundle)
				}
				if strings.Contains(bundle, "# ai18n key: ") {
					t.Fatalf("duplicates mode should use compact single-line metadata:\n%s", bundle)
				}
				if lines := countLinesWithPrefix(bundle, "# ai18n "); lines != 3 {
					t.Fatalf("duplicates metadata lines = %d, want 3:\n%s", lines, bundle)
				}
			case "compact":
				if !strings.Contains(bundle, `# ai18n key="a.status" context="tab badge"`) {
					t.Fatalf("compact mode missing single-line metadata:\n%s", bundle)
				}
				if strings.Contains(bundle, "# ai18n key: ") {
					t.Fatalf("compact mode unexpectedly used multi-line metadata:\n%s", bundle)
				}
				if lines := countLinesWithPrefix(bundle, "# ai18n "); lines != 3 {
					t.Fatalf("compact metadata lines = %d, want 3:\n%s", lines, bundle)
				}
			case "all":
				if !strings.Contains(bundle, "# ai18n key: c.unique") || !strings.Contains(bundle, "# ai18n namespace: common") {
					t.Fatalf("all mode missing unique metadata:\n%s", bundle)
				}
			}
			// Rewriting via set must remain idempotent for comments.
			cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--key", "a.status", "--text", "新状态")
			rewritten := libReadFile(t, filepath.Join(root, "backend", "i18n", "locales", "all.i18n"))
			if strings.Count(rewritten, "a.status") != strings.Count(bundle, "a.status") {
				t.Fatalf("metadata comments duplicated after set in mode %s:\n%s", mode, rewritten)
			}
		})
	}
	if err := ai18n.SaveConfig(filepath.Join(work, "bad-metadata.yaml"), ai18n.Config{SchemaVersion: 1, MetadataComments: "loud"}); err == nil || !strings.Contains(err.Error(), "metadata_comments") {
		t.Fatalf("invalid metadata_comments validation = %v", err)
	}

	// set refreshes configured codegen targets automatically.
	root := t.TempDir()
	cliInitProject(t, root)
	cfgPath := filepath.Join(root, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	cfg.Generate = []ai18n.CodegenTarget{{Language: "locale_json", Output: "gen/zh-CN.json", Locale: "zh-CN"}}
	cliSaveConfig(t, cfgPath, cfg)
	cliRunOK(t, work, "", "--root", root, "add", "Status", "--key", "a.status", "--translation", "zh-CN=状态", "--no-prompt")
	out := filepath.Join(root, "gen", "zh-CN.json")
	if got := cliReadJSONMap(t, out)["DrFj"]; got != "状态" {
		t.Fatalf("generated locale_json before set = %q", got)
	}
	cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--key", "a.status", "--text", "新状态")
	if got := cliReadJSONMap(t, out)["DrFj"]; got != "新状态" {
		t.Fatalf("set did not refresh configured codegen target: %q", got)
	}
	check := cliRunOK(t, work, "", "--root", root, "check")
	if !strings.Contains(check.Stdout, "ai18n: ok") {
		t.Fatalf("check after set = %s", check.Stdout)
	}
}

func TestV106DynamicTernarySharedRuntimeAndScopedGoOutput(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.FrontendSourceDirs = []string{"frontend/src"}
	translations := map[string]string{"zh-CN": "译"}
	report, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "One", Key: "a.one", Namespace: "admin", Scope: "frontend", Translations: translations},
		{Source: "Two", Key: "a.two", Namespace: "admin", Scope: "frontend", Translations: translations},
		{Source: "Three", Key: "a.three", Namespace: "admin", Scope: "frontend", Translations: translations},
		{Source: "Object key", Key: "obj.key", Namespace: "admin", Scope: "frontend", Translations: translations},
	}, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatal(err)
	}
	_ = report
	libWriteFile(t, filepath.Join(root, "frontend/src/App.ts"), `const cond = true;
const value = cond ? 'a.one' : 'a.two';
const catalog = { 'obj.key': 'Object key' };
const meta = { key: 'a.three' };
void value; void catalog; void meta;
`)
	libWriteFile(t, filepath.Join(root, "frontend/src/View.vue"), `<template>
  <button :title="t(cond ? 'a.one' : 'a.two')">OK</button>
</template>
`)
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "vue_runtime", Output: "frontend/src/i18n/runtime.ts"},
		{Language: "vue", Output: "frontend/src/i18n/admin.ts", MessageNamespace: "admin", MessageScope: "frontend", RuntimeImport: "./runtime"},
		{Language: "key_map", Output: "frontend/src/i18n/keyMap.ts"},
	}
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll shared runtime: %v", err)
	}
	chk, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if len(chk.Violations) != 0 {
		t.Fatalf("check violations = %+v", chk.Violations)
	}
	if chk.FrontendDynamicUsages != 5 || chk.FrontendUsed != 3 || chk.Unused != 1 {
		t.Fatalf("dynamic ternary report = %+v (want dynamic=5 used=3 unused=1)", chk)
	}
	runtime := libReadFile(t, filepath.Join(root, "frontend/src/i18n/runtime.ts"))
	for _, want := range []string{
		"Symbol.for(\"ai18n\")",
		"Symbol.for(\"ai18n:reactive\")",
		"export function createReactiveI18n",
		"export function createVueI18nCompat",
		"export const I18nT = defineComponent",
	} {
		libContains(t, runtime, want, "shared vue_runtime output")
	}
	libNotContains(t, runtime, "export const EN_", "vue_runtime has no message constants")
	libNotContains(t, runtime, "export const messageKeys = {", "vue_runtime has no messageKeys map")
	admin := libReadFile(t, filepath.Join(root, "frontend/src/i18n/admin.ts"))
	libContains(t, admin, `export * from "./runtime";`, "vue runtime_import re-export")
	libContains(t, admin, `export const messageKeys = {`, "vue namespace keeps messageKeys")
	libNotContains(t, admin, "defineComponent(", "vue runtime_import does not inline runtime")
	libNotContains(t, admin, "Symbol.for(\"ai18n\")", "vue runtime_import does not inline symbols")
	// runtime_import is rejected for non-vue targets.
	if err := ai18n.SaveConfig(filepath.Join(root, "bad-runtime.yaml"), ai18n.Config{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{Language: "react", Output: "x.ts", RuntimeImport: "./runtime"}}}); err == nil || !strings.Contains(err.Error(), "runtime_import") {
		t.Fatalf("runtime_import non-vue validation = %v", err)
	}

	// Scoped go_output embeds only matching messages.
	goRoot := libNewRoot(t)
	gm := ai18n.New(goRoot)
	gm.GoOutputScope = "backend"
	if _, err := gm.AddBatch([]ai18n.MessageInput{
		{Source: "Frontend", Key: "ui.front", Namespace: "ui", Scope: "frontend", Translations: translations},
		{Source: "Backend", Key: "api.backend", Namespace: "api", Scope: "backend", Translations: translations},
		{Source: "Shared", Key: "common.shared", Namespace: "common", Scope: "shared", Translations: translations},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	goRaw := libReadFile(t, gm.Paths().GoOutput)
	libContains(t, goRaw, "api.backend", "scoped go_output backend key")
	libContains(t, goRaw, "common.shared", "scoped go_output shared key")
	libNotContains(t, goRaw, "ui.front", "scoped go_output excludes frontend key")
	libNotContains(t, goRaw, "Frontend", "scoped go_output excludes frontend message")
	if rep, err := gm.Check(); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("scoped go_output check err=%v report=%+v", err, rep)
	}
	// Config validation/load for go_output_scope/go_output_namespace.
	cfgPath := filepath.Join(goRoot, "go-scope.yaml")
	if err := ai18n.SaveConfig(cfgPath, ai18n.Config{SchemaVersion: 1, GoOutputScope: "backend", GoOutputNamespace: "api,common"}); err != nil {
		t.Fatal(err)
	}
	loaded := ai18n.New(goRoot)
	if err := loaded.ApplyConfig(cliLoadConfig(t, cfgPath)); err != nil || loaded.GoOutputScope != "backend" || loaded.GoOutputNamespace != "api,common" {
		t.Fatalf("go_output config apply err=%v scope=%q ns=%q", err, loaded.GoOutputScope, loaded.GoOutputNamespace)
	}
	// Behavioral namespace filter: only matching namespaces are emitted.
	nsRoot := libNewRoot(t)
	nm := ai18n.New(nsRoot)
	nm.GoOutputNamespace = "api"
	if _, err := nm.AddBatch([]ai18n.MessageInput{
		{Source: "Api one", Key: "api.one", Namespace: "api", Scope: "backend", Translations: translations},
		{Source: "Api two", Key: "api.two", Namespace: "api", Scope: "shared", Translations: translations},
		{Source: "Common one", Key: "common.one", Namespace: "common", Scope: "backend", Translations: translations},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	nsGo := libReadFile(t, nm.Paths().GoOutput)
	libContains(t, nsGo, "api.one", "go_output namespace includes api key")
	libContains(t, nsGo, "api.two", "go_output namespace includes second api key")
	libNotContains(t, nsGo, "common.one", "go_output namespace excludes common key")
	libNotContains(t, nsGo, "Common one", "go_output namespace excludes common message")
	if err := ai18n.SaveConfig(filepath.Join(goRoot, "bad-go-scope.yaml"), ai18n.Config{SchemaVersion: 1, GoOutputScope: "mobile"}); err == nil || !strings.Contains(err.Error(), "go_output_scope") {
		t.Fatalf("bad go_output_scope validation = %v", err)
	}
}

func TestV106NamespaceManifestCanonicalHash(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	if _, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "A & B < C", Key: "alpha", Namespace: "common", Translations: map[string]string{"zh-CN": "A & B < C\nline2"}},
		{Source: "Second", Key: "beta", Namespace: "common", Translations: map[string]string{"zh-CN": "Second"}},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	path, err := m.Generate(ai18n.CodegenOptions{Language: "namespace_manifest", Output: "namespaces.json"})
	if err != nil {
		t.Fatal(err)
	}
	raw := libReadFile(t, path)
	if !strings.Contains(raw, `"locale_hash_format": "ai18n-cjson-v1"`) {
		t.Fatalf("namespace manifest missing locale_hash_format:\n%s", raw)
	}
	var payload struct {
		HashFormat string `json:"locale_hash_format"`
		Namespaces []struct {
			Name         string                       `json:"name"`
			Locales      map[string]map[string]string `json:"locales"`
			LocaleHashes map[string]string            `json:"locale_hashes"`
		} `json:"namespaces"`
	}
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.HashFormat != "ai18n-cjson-v1" || len(payload.Namespaces) != 1 {
		t.Fatalf("namespace manifest payload = %+v", payload)
	}
	ns := payload.Namespaces[0]
	wantHashes := map[string]string{
		"en-US": "03d28f2d6362483f50771c9c170fa14cac897ea736ea1ccb20dceb204f300647",
		"zh-CN": "8c6cf2fffcca5b9063677d6bfab480fa42ebdd55092512f2d28b860cf991cca9",
	}
	for locale, want := range wantHashes {
		if got := ns.LocaleHashes[locale]; got != want {
			t.Fatalf("locale_hash %s = %q, want %q (canonical %+v)", locale, got, want, ns.Locales[locale])
		}
	}
	// The canonical hash above deliberately differs from Go's default
	// json.Marshal HTML-escaped bytes for the en-US slice (& and < present).
	escaped, _ := json.Marshal(ns.Locales["en-US"])
	if !strings.Contains(string(escaped), `\u003c`) {
		t.Fatalf("expected HTML-escaped json.Marshal fixture, got %s", escaped)
	}
}

func countLinesWithPrefix(text, prefix string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), prefix) {
			count++
		}
	}
	return count
}

func TestV106ScanAllowlistAndHTMLFreeI18nWriter(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.FrontendSourceDirs = []string{"frontend/src"}
	if _, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Admin & <Users> \"quoted\"", Key: "html.message", Translations: map[string]string{"zh-CN": "管理 & <用户>"}},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	libWriteFile(t, filepath.Join(root, "frontend/src/View.vue"), `<template><div title="Acme"></div></template>
`)
	scan, err := m.Scan()
	if err != nil || len(scan.Warnings) != 1 || scan.Warnings[0].Text != "Acme" {
		t.Fatalf("baseline scan err=%v warnings=%+v", err, scan.Warnings)
	}
	m.ScanAllowlist = []string{"Acme"}
	scan, err = m.Scan()
	if err != nil || len(scan.Warnings) != 0 {
		t.Fatalf("allowlisted scan err=%v warnings=%+v ignored=%d", err, scan.Warnings, scan.Ignored)
	}
	if err := ai18n.SaveConfig(filepath.Join(root, "bad-scan-allow.yaml"), ai18n.Config{SchemaVersion: 1, ScanAllowlist: []string{"  "}}); err == nil || !strings.Contains(err.Error(), "scan_allowlist") {
		t.Fatalf("empty scan_allowlist validation = %v", err)
	}

	// .i18n source writers keep HTML characters literal for human review.
	work := t.TempDir()
	iroot := t.TempDir()
	cliInitProject(t, iroot, "--locale-format", "i18n", "--locale-layout", "bundle")
	cliRunOK(t, work, "", "--root", iroot, "add", "Admin & <Users>", "--key", "html.message", "--translation", `zh-CN=管理 & <用户> "引号"`, "--no-prompt")
	bundlePath := filepath.Join(iroot, "backend", "i18n", "locales", "all.i18n")
	bundle := libReadFile(t, bundlePath)
	for _, want := range []string{`"Admin & <Users>"`, `"管理 & <用户> \"引号\""`} {
		libContains(t, bundle, want, "literal HTML characters in .i18n")
	}
	for _, unwanted := range []string{`\u0026`, `\u003c`, `\u003e`} {
		libNotContains(t, bundle, unwanted, "no HTML escapes in .i18n")
	}
	if rep, err := ai18n.New(iroot).Check(); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("check after HTML literal i18n write err=%v violations=%+v", err, rep)
	}
	// Generated JSON targets keep HTML characters literal too (and match
	// canonical parsed-value semantics).
	m2 := ai18n.New(iroot)
	for _, tc := range []struct{ lang, locale, out string }{
		{"locale_json", "en-US", "gen/en-US.json"},
		{"locale_json", "zh-CN", "gen/zh-CN.json"},
		{"locale_json_keyed", "en-US", "gen/keyed-en-US.json"},
		{"namespace_manifest", "", "gen/namespaces.json"},
	} {
		path, err := m2.Generate(ai18n.CodegenOptions{Language: tc.lang, Locale: tc.locale, Output: tc.out})
		if err != nil {
			t.Fatalf("generate %s: %v", tc.lang, err)
		}
		raw := libReadFile(t, path)
		for _, unwanted := range []string{`\u0026`, `\u003c`, `\u003e`} {
			libNotContains(t, raw, unwanted, tc.lang+" HTML-free JSON")
		}
		if tc.lang != "namespace_manifest" {
			libContains(t, raw, "&", tc.lang+" literal ampersand")
		}
	}
}
