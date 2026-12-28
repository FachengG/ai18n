package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestV105NamespaceScopeGenerationAndManifestSlices(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	report, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Status", Key: "diagnostics.status", Namespace: "admin", Scope: "frontend", Translations: map[string]string{"zh-CN": "状态"}},
		{Source: "Status", Key: "security.rules.status", Namespace: "admin", Scope: "frontend", Translations: map[string]string{"zh-CN": "规则状态"}},
		{Source: "Time", Key: "common.time", Namespace: "common", Scope: "frontend", Translations: map[string]string{"zh-CN": "时间"}},
		{Source: "Backend only", Key: "api.ready", Namespace: "api", Scope: "backend", Translations: map[string]string{"zh-CN": "后端就绪"}},
		{Source: "Shared", Key: "common.shared", Namespace: "common", Scope: "shared", Translations: map[string]string{"zh-CN": "共享"}},
	}, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Mappings) != 5 || len(report.SourceCollisions) != 1 {
		t.Fatalf("mapping/collision report = %+v", report)
	}
	tags := map[string]string{}
	for _, info := range report.Items {
		tags[info.Key] = info.Tag
	}

	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "vue", Output: "frontend/src/i18n/admin.ts", MessageNamespace: "admin", MessageScope: "frontend"},
		{Language: "vue", Output: "frontend/src/i18n/common.ts", MessageNamespace: "common", MessageScope: "frontend"},
		{Language: "key_map", Output: "frontend/src/i18n/keyMap.ts"},
		{Language: "locale_json", Output: "i18n/admin.zh-CN.json", Locale: "zh-CN", MessageNamespace: "admin"},
		{Language: "locale_json_keyed", Output: "i18n/admin.en-US.json", Locale: "en-US", MessageNamespace: "admin"},
		{Language: "namespace_manifest", Output: "i18n/namespaces.json"},
		{Language: "go_runtime", Output: "backend/i18n/runtime_gen.go", Package: "i18n", MessageScope: "backend"},
	}
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll: %v", err)
	}

	adminVue := libReadFile(t, filepath.Join(root, "frontend/src/i18n/admin.ts"))
	libContains(t, adminVue, `export const EN_DrFj_diagnostics_status = "`+tags["diagnostics.status"]+`";`, "admin namespace constants")
	libContains(t, adminVue, `export const EN_JF34_security_rules_status = "`+tags["security.rules.status"]+`";`, "duplicate source admin constant")
	libContains(t, adminVue, `"diagnostics.status": "`+tags["diagnostics.status"]+`"`, "admin messageKeys")
	libNotContains(t, adminVue, "common.time", "admin namespace excludes common")
	libNotContains(t, adminVue, tags["common.time"], "admin namespace excludes common tag")
	libContains(t, adminVue, `keypath: { type: String, default: "" }`, "I18nT keypath alias")
	libContains(t, adminVue, "export function createVueI18nCompat", "vue-i18n compatible wrapper")
	libContains(t, adminVue, "export interface I18nOptions", "shared key resolver option")

	commonVue := libReadFile(t, filepath.Join(root, "frontend/src/i18n/common.ts"))
	libContains(t, commonVue, `"common.time": "`+tags["common.time"]+`"`, "common namespace key")
	libNotContains(t, commonVue, "diagnostics.status", "common namespace excludes admin")
	// scope=frontend includes frontend and shared messages in the common namespace,
	// while namespace filtering still excludes admin/backend messages.
	libContains(t, commonVue, "common.shared", "scope includes shared messages")
	libNotContains(t, commonVue, "diagnostics.status", "namespace filter excludes admin")
	libNotContains(t, commonVue, "api.ready", "scope filter excludes backend")

	keyMap := libReadFile(t, filepath.Join(root, "frontend/src/i18n/keyMap.ts"))
	for _, key := range []string{"diagnostics.status", "security.rules.status", "common.time", "api.ready", "common.shared"} {
		libContains(t, keyMap, `"`+key+`": "`+tags[key]+`"`, "full key_map")
	}
	libContains(t, keyMap, "export function resolveMessageKey", "key_map resolver")

	adminZh := libReadFile(t, filepath.Join(root, "i18n/admin.zh-CN.json"))
	var zhValues map[string]string
	if err := json.Unmarshal([]byte(adminZh), &zhValues); err != nil {
		t.Fatalf("parse filtered locale_json: %v", err)
	}
	if len(zhValues) != 2 || zhValues[tags["diagnostics.status"]] != "状态" || zhValues[tags["security.rules.status"]] != "规则状态" {
		t.Fatalf("filtered locale_json = %+v", zhValues)
	}
	libNotContains(t, adminZh, tags["common.time"], "filtered locale_json excludes other namespaces")

	adminKeyed := libReadFile(t, filepath.Join(root, "i18n/admin.en-US.json"))
	var keyed map[string]string
	if err := json.Unmarshal([]byte(adminKeyed), &keyed); err != nil {
		t.Fatalf("parse locale_json_keyed: %v", err)
	}
	if keyed["diagnostics.status"] != "Status" || keyed["security.rules.status"] != "Status" || len(keyed) != 2 {
		t.Fatalf("locale_json_keyed = %+v", keyed)
	}

	var ns struct {
		Namespaces []struct {
			Name         string                       `json:"name"`
			Locales      map[string]map[string]string `json:"locales"`
			LocaleHashes map[string]string            `json:"locale_hashes"`
		} `json:"namespaces"`
	}
	if err := json.Unmarshal([]byte(libReadFile(t, filepath.Join(root, "i18n/namespaces.json"))), &ns); err != nil {
		t.Fatalf("parse namespace manifest: %v", err)
	}
	if len(ns.Namespaces) != 3 {
		t.Fatalf("namespace groups = %+v", ns.Namespaces)
	}
	foundAdmin, foundCommon := false, false
	for _, group := range ns.Namespaces {
		if len(group.LocaleHashes) != 2 {
			t.Fatalf("namespace %s hashes = %+v", group.Name, group.LocaleHashes)
		}
		for _, hash := range group.LocaleHashes {
			if len(hash) != 64 {
				t.Fatalf("namespace %s hash length = %d", group.Name, len(hash))
			}
		}
		switch group.Name {
		case "admin":
			foundAdmin = true
			if group.Locales["zh-CN"][tags["diagnostics.status"]] != "状态" || len(group.Locales["zh-CN"]) != 2 {
				t.Fatalf("admin locale slice = %+v", group.Locales)
			}
		case "common":
			foundCommon = true
			if len(group.Locales["zh-CN"]) != 2 || group.Locales["zh-CN"][tags["common.shared"]] != "共享" {
				t.Fatalf("common locale slice = %+v", group.Locales)
			}
		}
	}
	if !foundAdmin || !foundCommon {
		t.Fatalf("missing namespace groups: %+v", ns.Namespaces)
	}

	runtime := libReadFile(t, filepath.Join(root, "backend/i18n/runtime_gen.go"))
	for _, want := range []string{
		"func TranslateForScope(locale, scope, value string) string",
		"func CatalogForScopeSHA256(locale, scope string) string",
		"func CatalogKeyed(locale string) map[string]string",
		"func ServerContractVersion(scope string) string",
		"unset scope is excluded",
	} {
		libContains(t, runtime, want, "go_runtime helpers")
	}
	libContains(t, runtime, "Backend only", "go_runtime backend scope includes backend message")
	libContains(t, runtime, "Shared", "go_runtime backend scope includes shared message")
	libNotContains(t, runtime, "diagnostics.status", "go_runtime backend scope excludes frontend manifest")
	libNotContains(t, runtime, "Time", "go_runtime backend scope excludes frontend locale data")

	// Compile and execute the generated runtime against the backend scope.
	modDir := filepath.Join(root, "backend/i18n")
	libWriteFile(t, filepath.Join(modDir, "go.mod"), "module example.com/rt\n\ngo 1.22\n")
	libWriteFile(t, filepath.Join(modDir, "rt_test.go"), `package i18n

import "testing"

func TestGeneratedRuntime(t *testing.T) {
	if got := TranslateKey("zh-CN", "api.ready"); got != "后端就绪" { t.Fatalf("key = %q", got) }
	if got := TranslateForScope("zh-CN", "backend", "Backend only"); got != "后端就绪" { t.Fatalf("scope = %q", got) }
	if got := CatalogForScope("zh-CN", "backend")["`+tags["common.shared"]+`"]; got != "共享" { t.Fatalf("shared catalog = %q", got) }
	if _, ok := CatalogForScope("zh-CN", "backend")["`+tags["common.time"]+`"]; ok { t.Fatalf("frontend tag leaked into backend catalog") }
	if CatalogKeyed("zh-CN")["api.ready"] != "后端就绪" { t.Fatalf("keyed catalog = %+v", CatalogKeyed("zh-CN")) }
	if ServerContractVersion("backend") == "" || ServerContractVersion("backend") != ContractVersion("backend") { t.Fatal("contract version") }
	if CatalogSHA256("zh-CN") == "" || CatalogForScopeSHA256("zh-CN", "backend") == "" { t.Fatal("catalog hashes") }
}
`)
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = modDir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated go_runtime failed to compile/run: %v\n%s", err, out)
	}

	// Config validation rejects malformed namespace/scope filters.
	badCfg := ai18n.Config{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{Language: "vue", Output: "x.ts", MessageNamespace: "admin,,common"}}}
	if err := ai18n.SaveConfig(filepath.Join(root, "bad.yaml"), badCfg); err == nil || !strings.Contains(err.Error(), "empty entry") {
		t.Fatalf("bad message_namespace validation = %v", err)
	}
	badScope := ai18n.Config{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{Language: "vue", Output: "x.ts", MessageScope: "mobile"}}}
	if err := ai18n.SaveConfig(filepath.Join(root, "bad2.yaml"), badScope); err == nil || !strings.Contains(err.Error(), "message_scope") {
		t.Fatalf("bad message_scope validation = %v", err)
	}
}

func TestV105VueScannerBoundAttrsAndDynamicKeyReferences(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.FrontendSourceDirs = []string{"frontend/src"}
	m.CodegenTargets = []ai18n.CodegenTarget{{Language: "vue", Output: "frontend/src/i18n/messages.ts"}}
	report, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Loading access", Key: "access.loading", Translations: map[string]string{"zh-CN": "正在加载访问权限"}},
		{Source: "Admin backup", Key: "admin.backup.kicker", Translations: map[string]string{"zh-CN": "管理员备份"}},
		{Source: "Save", Key: "common.save", Translations: map[string]string{"zh-CN": "保存"}},
	}, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.GenerateAll(); err != nil {
		t.Fatal(err)
	}
	accessTag := report.Items[0].Tag
	libWriteFile(t, filepath.Join(root, "frontend/src/AccessWorkspace.vue"), `<script setup lang="ts">
import { EN_DrFj_access_loading as LOADING } from "./i18n/messages";
const page = { title: "ignored", cls: "x" };
const metadata = { key: "admin.backup.kicker" };
const catalog = { "common.save": "Save" };
const ready = true;
void LOADING;
</script>
<template>
  <button title="Save" :aria-label="t('access.loading')" :class="page.cls" v-if="ready" @click="go">Save</button>
  <div :data-label="page.title" v-bind:aria-label="t('access.loading')">{{ t('access.loading') }}</div>
</template>
`)
	check, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if len(check.Violations) != 0 {
		t.Fatalf("frontend check violations = %+v", check.Violations)
	}
	if check.FrontendDynamicUsages != 1 {
		t.Fatalf("dynamic usages = %d, want 1 (metadata string), report=%+v", check.FrontendDynamicUsages, check)
	}
	if check.Unused != 1 || check.FrontendUsed != 2 {
		// admin.backup.kicker is used via metadata; access.loading via t/identifier;
		// common.save remains unreferenced (the static button text is not a key).
		t.Fatalf("frontend used/unused report = %+v", check)
	}
	if check.Used != 2 {
		t.Fatalf("used count = %d, want 2: %+v", check.Used, check)
	}

	// Hardcoded-copy scan: bound Vue attributes/expressions are masked; static
	// literal attributes and hardcoded text are still reported.
	scan, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range scan.Warnings {
		if strings.Contains(f.Text, "t(") || f.Text == "page.title" || f.Text == "page.cls" || f.Text == "ready" || f.Text == "ignored" {
			t.Fatalf("vue bound expression false positive: %+v", f)
		}
	}
	foundStatic := false
	for _, f := range scan.Warnings {
		if f.File == "frontend/src/AccessWorkspace.vue" && f.Text == "Save" && f.Kind == "jsx_attribute" {
			foundStatic = true
		}
	}
	if !foundStatic {
		t.Fatalf("static hardcoded attribute was not reported: %+v", scan.Warnings)
	}
	if scanLit := libReadFile(t, filepath.Join(root, "frontend/src/AccessWorkspace.vue")); strings.Contains(scanLit, "EN_DrFj_access_loading") && accessTag == "" {
		t.Fatal("unexpected empty tag")
	}

	// Unused threshold gates check, both through the library field and CLI flag.
	threshold := 0
	m.UnusedThreshold = &threshold
	rep, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Violations) == 0 || !strings.Contains(strings.Join(rep.Violations, "\n"), "exceeds unused_threshold 0") {
		t.Fatalf("unused threshold violation missing: %+v", rep.Violations)
	}
	m.UnusedThreshold = nil

	work := t.TempDir()
	cliRoot := t.TempDir()
	cliInitProject(t, cliRoot)
	cliWriteFile(t, filepath.Join(work, "one.json"), `{"source":"Hello","key":"hello.world"}`)
	res := cliRunOK(t, work, "", "--root", cliRoot, "add", "--batch-file", filepath.Join(work, "one.json"), "--no-prompt")
	if !strings.Contains(res.Stdout, "ai18n: batch") {
		t.Fatalf("add setup output = %q", res.Stdout)
	}
	res = cliRun(t, work, "", "--root", cliRoot, "check", "--max-unused", "0")
	if res.Code != 1 || !strings.Contains(res.Stderr, "unused message count 1 exceeds unused_threshold 0") {
		t.Fatalf("check --max-unused 0 code=%d stderr=%q", res.Code, res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", cliRoot, "check", "--max-unused", "1", "--json")
	var cr ai18n.CheckReport
	if err := json.Unmarshal([]byte(res.Stdout), &cr); err != nil || cr.Unused != 1 || len(cr.Violations) != 0 {
		t.Fatalf("check --max-unused 1 json err=%v report=%+v", err, cr)
	}
}

func TestV105MetadataCommentsMigrateReportsAndRenameMap(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root, "--locale-format", "i18n", "--locale-layout", "bundle")
	// Add messages with full metadata; .i18n entries should carry translator comments.
	batch := filepath.Join(work, "metadata.json")
	cliWriteFile(t, batch, `[
  {"source":"Status","key":"diagnostics.status","context":"diagnostics tab","namespace":"admin","scope":"frontend","description":"status badge","translations":{"zh-CN":"状态"}},
  {"source":"Status","key":"security.rules.status","context":"security rules table","namespace":"admin","scope":"frontend","translations":{"zh-CN":"规则状态"}}
]`)
	res := cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch)
	if !strings.Contains(res.Stdout, "total=2") {
		t.Fatalf("metadata add stdout = %s", res.Stdout)
	}
	bundlePath := filepath.Join(root, "backend", "i18n", "locales", "all.i18n")
	bundle := libReadFile(t, bundlePath)
	for _, want := range []string{
		`# ai18n key="diagnostics.status" context="diagnostics tab" namespace="admin" scope="frontend" description="status badge"`,
		`# ai18n key="security.rules.status" context="security rules table" namespace="admin" scope="frontend"`,
	} {
		libContains(t, bundle, want, ".i18n metadata comments")
	}
	// Re-writing metadata comments by setting a translation must not duplicate them.
	res = cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--key", "diagnostics.status", "--text", "状态更新")
	if res.Code != 0 {
		t.Fatalf("set translation code=%d", res.Code)
	}
	bundleAfter := libReadFile(t, bundlePath)
	if strings.Count(bundleAfter, `# ai18n key="diagnostics.status"`) != 1 {
		t.Fatalf("metadata comment duplicated after rewrite:\n%s", bundleAfter)
	}
	libContains(t, bundleAfter, `"状态更新"`, "set translation preserves bracket format")

	// Split layout also emits metadata comments.
	res = cliRunOK(t, work, "", "--root", root, "convert", "--to", "i18n", "--layout", "split", "--replace")
	if !strings.Contains(res.Stdout, "layout=split") {
		t.Fatalf("convert split stdout = %s", res.Stdout)
	}
	split := libReadFile(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.i18n"))
	libContains(t, split, `# ai18n key="diagnostics.status" context="diagnostics tab"`, "split metadata comments")

	// Migrate with namespace mapping, default scope, collisions/conflicts, and
	// machine-readable key -> tag/variable mapping output.
	mroot := t.TempDir()
	cliInitProject(t, mroot)
	// Pre-existing backend message colliding with the migrated frontend source
	// must be included in source_collisions with scopes and translation conflicts.
	res = cliRunOK(t, work, "", "--root", mroot, "add", "Status", "--key", "backend.status", "--scope", "backend", "--translation", "zh-CN=状态", "--no-prompt")
	if res.Code != 0 {
		t.Fatalf("seed backend status add code=%d", res.Code)
	}
	legacy := filepath.Join(work, "legacy.json")
	cliWriteFile(t, legacy, `{
  "admin": {"status": {"source":"Status","translations":{"zh-CN":"状态"},"context":"badge"}},
  "security": {"status": {"source":"Status","translations":{"zh-CN":"规则状态"},"context":"rule"}},
  "common": {"time": "Time"}
}`)
	nsMap := filepath.Join(work, "namespaces.json")
	cliWriteFile(t, nsMap, `{"admin.*":"admin","security.*":"security","common.*":"common"}`)
	mapOut := filepath.Join(work, "mapping.json")
	res = cliRunOK(t, work, "", "--root", mroot, "migrate", legacy, "--namespace-from", nsMap, "--scope", "frontend", "--mapping-out", mapOut, "--json")
	var mig ai18n.AddBatchReport
	if err := json.Unmarshal([]byte(res.Stdout), &mig); err != nil {
		t.Fatalf("migrate json: %v stdout=%s", err, res.Stdout)
	}
	if mig.Total != 3 || mig.Added != 3 || len(mig.Mappings) != 3 || len(mig.SourceCollisions) != 1 {
		t.Fatalf("migrate report = %+v", mig)
	}
	group := mig.SourceCollisions[0]
	if group.Source != "Status" || group.Count != 3 || len(group.Tags) != 3 ||
		len(group.Keys) != 3 || len(group.Contexts) != 3 || len(group.Namespaces) != 3 || len(group.Scopes) != 3 ||
		len(group.Conflicts) != 1 || group.Conflicts[0].Locale != "zh-CN" || len(group.Conflicts[0].Values) != 2 {
		t.Fatalf("source collision = %+v", group)
	}
	if group.Keys[0] != "backend.status" || group.Scopes[0] != "backend" || group.Contexts[0] != "" || group.Namespaces[0] != "" {
		t.Fatalf("parallel collision arrays misaligned: %+v", group)
	}
	doc := cliReadManifest(t, filepath.Join(mroot, "backend", "i18n", "manifest.json"))
	for _, msg := range doc.Messages {
		if msg.Key == "backend.status" {
			if msg.Scope != "backend" {
				t.Fatalf("pre-existing backend scope changed: %+v", msg)
			}
			continue
		}
		if msg.Scope != "frontend" {
			t.Fatalf("default scope not applied: %+v", msg)
		}
		switch msg.Key {
		case "admin.status":
			if msg.Namespace != "admin" {
				t.Fatalf("admin namespace mapping = %+v", msg)
			}
		case "security.status":
			if msg.Namespace != "security" {
				t.Fatalf("security namespace mapping = %+v", msg)
			}
		case "common.time":
			if msg.Namespace != "common" {
				t.Fatalf("common namespace mapping = %+v", msg)
			}
		}
	}
	var mappingFile struct {
		SchemaVersion int                    `json:"schema_version"`
		KeyToTag      map[string]string      `json:"key_to_tag"`
		KeyToVariable map[string]string      `json:"key_to_variable"`
		Mappings      []ai18n.MessageMapping `json:"mappings"`
	}
	rawMap, err := os.ReadFile(mapOut)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rawMap, &mappingFile); err != nil || mappingFile.SchemaVersion != 1 || len(mappingFile.KeyToTag) != 3 || mappingFile.KeyToVariable["admin.status"] == "" {
		t.Fatalf("mapping-out err=%v file=%+v", err, mappingFile)
	}
	textRes := cliRunOK(t, work, "", "--root", mroot, "migrate", legacy, "--namespace-from", nsMap, "--scope", "frontend", "--dry-run")
	if !strings.Contains(textRes.Stdout, "source_collisions=1 translation_conflict_groups=1") {
		t.Fatalf("migrate collision text summary missing: %s", textRes.Stdout)
	}

	// Convert from a legacy tag_prefix manifest emits old->new tag/variable map.
	croot := t.TempDir()
	mroot2 := t.TempDir()
	cliInitProject(t, mroot2)
	_ = mroot2
	// Build a legacy-prefixed manifest/locale project using public helpers.
	legacyManifest := libBaseManifest("en-US")
	legacyManifest.TagPrefix = "m_"
	legacyManifest.Messages = []ai18n.ManifestMessage{
		{Tag: "m_DrFj", Source: "Hello", Key: "greeting.hello", Locations: []string{}},
	}
	libWriteManifest(t, filepath.Join(croot, "backend", "i18n", "manifest.json"), legacyManifest)
	libWriteLocale(t, filepath.Join(croot, "backend", "i18n", "locales", "en-US.json"), map[string]string{"m_DrFj": "Hello"})
	libWriteLocale(t, filepath.Join(croot, "backend", "i18n", "locales", "zh-CN.json"), map[string]string{"m_DrFj": "你好"})
	renameOut := filepath.Join(croot, "rename-map.json")
	res = cliRunOK(t, work, "", "--root", croot, "convert", "--to", "i18n", "--layout", "bundle", "--scope", "backend", "--strip-tag-prefix", "m_", "--replace", "--rename-map", "rename-map.json")
	if !strings.Contains(res.Stdout, "stripped_tag_prefix=\"m_\"") || !strings.Contains(res.Stdout, "assigned_scope=\"backend\"") || !strings.Contains(res.Stdout, "rename_map=") {
		t.Fatalf("convert rename-map stdout = %s", res.Stdout)
	}
	convertedManifest := cliReadManifest(t, filepath.Join(croot, "backend", "i18n", "manifest.json"))
	if len(convertedManifest.Messages) != 1 || convertedManifest.Messages[0].Scope != "backend" {
		t.Fatalf("convert scope assignment = %+v", convertedManifest.Messages)
	}
	var rename struct {
		SchemaVersion     int                   `json:"schema_version"`
		StrippedTagPrefix string                `json:"stripped_tag_prefix"`
		TagMap            map[string]string     `json:"tag_map"`
		Mappings          []ai18n.RenameMapping `json:"mappings"`
	}
	rawRename, err := os.ReadFile(renameOut)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rawRename, &rename); err != nil {
		t.Fatalf("rename map parse: %v\n%s", err, rawRename)
	}
	if rename.SchemaVersion != 1 || rename.StrippedTagPrefix != "m_" || rename.TagMap["m_DrFj"] != "DrFj" || len(rename.Mappings) != 1 || rename.Mappings[0].NewTag != "DrFj" || rename.Mappings[0].NewVariable != "EN_DrFj_greeting_hello" {
		t.Fatalf("rename map = %+v", rename)
	}
}

func TestV105SearchMatchKindLimitAndCLIGenerateFilters(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	cliWriteFile(t, filepath.Join(work, "batch.json"), `[
  {"source":"Percent","key":"ui.percent","namespace":"admin","scope":"frontend","translations":{"zh-CN":"百分比"}},
  {"source":"Percent","key":"stats.percent","namespace":"stats","scope":"frontend","translations":{"zh-CN":"百分比"}},
  {"source":"Backend","key":"api.ready","namespace":"api","scope":"backend","translations":{"zh-CN":"后端"}}
]`)
	cliRunOK(t, work, "", "--root", root, "add", "--batch-file", filepath.Join(work, "batch.json"), "--no-prompt")
	res := cliRunOK(t, work, "", "--root", root, "search", "ui.per", "--limit", "1", "--json")
	var results []ai18n.SearchResult
	if err := json.Unmarshal([]byte(res.Stdout), &results); err != nil || len(results) != 1 || results[0].MatchKind != "manifest" {
		t.Fatalf("search limit err=%v results=%+v", err, results)
	}
	res = cliRunOK(t, work, "", "--root", root, "search", "百分比", "--locale", "zh-CN", "--limit", "1", "--json")
	results = nil
	if err := json.Unmarshal([]byte(res.Stdout), &results); err != nil || len(results) != 1 || results[0].MatchKind != "translation" || results[0].Locale != "zh-CN" {
		t.Fatalf("search translation err=%v results=%+v", err, results)
	}

	// One-off generate with namespace/scope filters and key_map/locale_json_keyed.
	res = cliRunOK(t, work, "", "--root", root, "generate", "--language", "vue", "--out", "frontend/src/i18n/admin.ts", "--message-namespace", "admin", "--message-scope", "frontend")
	if !strings.Contains(res.Stdout, "generated vue interface") {
		t.Fatalf("filtered generate stdout = %s", res.Stdout)
	}
	admin := libReadFile(t, filepath.Join(root, "frontend/src/i18n/admin.ts"))
	libContains(t, admin, `"ui.percent"`, "filtered vue namespace")
	libNotContains(t, admin, "api.ready", "filtered vue excludes backend")
	libNotContains(t, admin, "stats.percent", "filtered vue excludes other namespace")
	res = cliRunOK(t, work, "", "--root", root, "generate", "--language", "locale_json_keyed", "--locale", "zh-CN", "--out", "i18n/admin.keyed.json", "--message-namespace", "admin")
	if !strings.Contains(res.Stdout, "generated locale_json_keyed interface") {
		t.Fatalf("locale_json_keyed stdout = %s", res.Stdout)
	}
	keyed := cliReadJSONMap(t, filepath.Join(root, "i18n/admin.keyed.json"))
	if keyed["ui.percent"] != "百分比" || len(keyed) != 1 {
		t.Fatalf("cli locale_json_keyed = %+v", keyed)
	}
}
