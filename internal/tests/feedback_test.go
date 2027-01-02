package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestFrontendSkipDirsSplitAndConfig(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	for _, item := range []struct{ source, key, zh string }{
		{"Network required", "api.network_required", "需要网络"},
		{"Database error", "db.error", "数据库错误"},
		{"Connect generated", "api.connect_generated", "连接生成"},
		{"Skipped by config", "skip.me", "配置跳过"},
	} {
		if _, err := m.AddMessage(ai18n.MessageInput{Source: item.source, Key: item.key, Translations: map[string]string{"zh-CN": item.zh}}); err != nil {
			t.Fatal(err)
		}
	}
	m.FrontendSourceDirs = []string{"web/src"}
	m.FrontendSkipDirs = []string{"skipme"}
	libWriteFile(t, filepath.Join(root, "web", "src", "rpc", "client.js"), "export const s = t('api.network_required');\n")
	libWriteFile(t, filepath.Join(root, "web", "src", "db", "client.ts"), "export const s = t('db.error');\n")
	libWriteFile(t, filepath.Join(root, "web", "src", "grpc", "api_connect.ts"), "export const s = t('api.connect_generated');\n")
	libWriteFile(t, filepath.Join(root, "web", "src", "skipme", "comp.js"), "export const s = t('skip.me');\n")

	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if report.Used != 2 || report.FrontendUsed != 2 || report.FrontendUsages != 2 {
		t.Fatalf("rpc/db frontend references not counted: used=%d frontendUsed=%d frontendUsages=%d violations=%v", report.Used, report.FrontendUsed, report.FrontendUsages, report.Violations)
	}
	unused := map[string]bool{}
	for _, key := range report.UnusedKeys {
		unused[key] = true
	}
	if unused["api.network_required"] || unused["db.error"] {
		t.Fatalf("rpc/db references reported unused: %v", report.UnusedKeys)
	}
	if !unused["api.connect_generated"] {
		t.Fatalf("_connect.ts generated file should be skipped, unused=%v", report.UnusedKeys)
	}
	if !unused["skip.me"] {
		t.Fatalf("configured frontend_skip_dirs should skip subdirectory, unused=%v", report.UnusedKeys)
	}
	doctor := m.Doctor()
	joined := strings.Join(doctor.Warnings, "\n")
	if !strings.Contains(joined, "skips subdirectory web/src/skipme via frontend_skip_dirs (skipme)") {
		t.Fatalf("missing frontend skip dir warning: %v", doctor.Warnings)
	}
	if err := m.ApplyConfig(ai18n.Config{SchemaVersion: 1, FrontendSkipDirs: []string{"nested/dir"}}); err == nil || !strings.Contains(err.Error(), "frontend_skip_dirs") {
		t.Fatalf("expected frontend_skip_dirs validation error, got %v", err)
	}
}

func TestTargetAwareFrontendValidation(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	frontend, err := m.AddMessage(ai18n.MessageInput{Source: "Web title", Key: "web.title", Scope: "frontend", Translations: map[string]string{"zh-CN": "网页标题"}})
	if err != nil {
		t.Fatal(err)
	}
	shared, err := m.AddMessage(ai18n.MessageInput{Source: "OK", Key: "common.ok", Scope: "shared", Translations: map[string]string{"zh-CN": "好"}})
	if err != nil {
		t.Fatal(err)
	}
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "vue", Output: "web/src/i18n/messages.gen.ts", MessageScope: "frontend", ExcludeShared: true},
		{Language: "locale_json", Locale: "zh-CN", Output: "web/src/i18n/zh-CN.json", MessageScope: "frontend", ExcludeShared: true},
		{Language: "swift", Output: "macapp/Sources/I18n.swift", MessageScope: "shared"},
	}
	m.FrontendSourceDirs = []string{"web/src", "macapp/Sources"}
	libWriteFile(t, filepath.Join(root, "web", "src", "app.ts"),
		"export const a = t(\"web.title\");\nexport const b = t(\"common.ok\");\nexport const v = i18n."+shared.VarName+";\n")
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "App.swift"),
		"let ok = I18n.t(\"common.ok\")\nlet bad = I18n.t(\"web.title\")\n")
	// A non-call literal for an excluded key is metadata, not a runtime reference.
	libWriteFile(t, filepath.Join(root, "web", "src", "meta.ts"), "export const key = \"common.ok\";\n")
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll: %v", err)
	}

	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	joined := strings.Join(report.Violations, "\n")
	for _, want := range []string{
		`frontend message key "common.ok"`,
		"not included in any configured web target",
		"vue web/src/i18n/messages.gen.ts [message_scope=frontend, exclude_shared=true]",
		`swift message key "web.title"`,
		"not included in any configured swift target",
		"swift macapp/Sources/I18n.swift [message_scope=shared]",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("violations missing %q:\n%s", want, joined)
		}
	}
	if strings.Count(joined, "is not included in any configured web target") != 2 ||
		strings.Count(joined, "is not included in any configured swift target") != 1 {
		t.Fatalf("expected two web (key + variable) and one swift exclusion violation, got:\n%s", joined)
	}
	if !strings.Contains(joined, `frontend message variable "`+shared.VarName+`"`) {
		t.Fatalf("missing variable exclusion violation for %s:\n%s", shared.VarName, joined)
	}
	if strings.Contains(joined, "stale or missing") {
		t.Fatalf("unexpected generated-file violations after GenerateAll:\n%s", joined)
	}
	// Shared message remains used because the Swift target includes it.
	if report.Used < 2 {
		t.Fatalf("shared used by allowed swift target should count as used: used=%d violations=%v", report.Used, report.Violations)
	}
	if shared.Tag == "" || frontend.Tag == "" {
		t.Fatal("missing tags")
	}

	// Without relevant configured targets the legacy visible-scope behavior applies.
	legacyRoot := libNewRoot(t)
	legacy := ai18n.New(legacyRoot)
	legacy.GoOutput = "none"
	if _, err := legacy.AddMessage(ai18n.MessageInput{Source: "OK", Key: "common.ok", Scope: "shared", Translations: map[string]string{"zh-CN": "好"}}); err != nil {
		t.Fatal(err)
	}
	legacy.FrontendSourceDirs = []string{"web/src"}
	libWriteFile(t, filepath.Join(legacyRoot, "web", "src", "app.ts"), "export const x = t(\"common.ok\");\n")
	legacyReport, err := legacy.Check()
	if err != nil {
		t.Fatalf("legacy Check: %v", err)
	}
	if len(legacyReport.Violations) != 0 {
		t.Fatalf("legacy no-target shared reference should be valid, violations=%v", legacyReport.Violations)
	}
}

func TestRemoveKeepSlotsAndPruneUnused(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	infos := make([]ai18n.MessageInfo, 0, 4)
	for _, item := range []struct{ source, key, zh string }{
		{"One", "one", "一"}, {"Two", "two", "二"}, {"Three", "three", "三"}, {"Four", "four", "四"},
	} {
		info, err := m.AddMessage(ai18n.MessageInput{Source: item.source, Key: item.key, Translations: map[string]string{"zh-CN": item.zh}})
		if err != nil {
			t.Fatal(err)
		}
		infos = append(infos, info)
	}
	codec := libTagCodec(t, libTestSeed)
	dry, err := m.RemoveMessageWithOptions(infos[1].Tag, ai18n.RemoveOptions{DryRun: true, KeepSlots: true})
	if err != nil {
		t.Fatalf("RemoveMessage keep-slots dry-run: %v", err)
	}
	if !dry.KeepSlots || dry.Retagged != 0 || dry.Remaining != 3 || len(dry.TombstonedSlots) != 1 || dry.TombstonedSlots[0] != 2 {
		t.Fatalf("unexpected keep-slots dry-run report: %+v", dry)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	if len(libReadManifest(t, manifestPath).Messages) != 4 {
		t.Fatalf("dry-run modified manifest")
	}
	report, err := m.RemoveMessageWithOptions(infos[1].Tag, ai18n.RemoveOptions{KeepSlots: true})
	if err != nil {
		t.Fatalf("RemoveMessage keep-slots: %v", err)
	}
	if report.Retagged != 0 || report.Remaining != 3 {
		t.Fatalf("unexpected keep-slots report: %+v", report)
	}
	doc := libReadManifest(t, manifestPath)
	if len(doc.Messages) != 3 || len(doc.RemovedSlots) != 1 || doc.RemovedSlots[0] != 2 {
		t.Fatalf("unexpected manifest after keep-slots removal: %+v", doc)
	}
	for i, wantIdx := range []int{0, 2, 3} {
		if doc.Messages[i].Tag != infos[wantIdx].Tag {
			t.Fatalf("message %d tag changed: got %s want %s", i, doc.Messages[i].Tag, infos[wantIdx].Tag)
		}
	}
	zh := libReadLocale(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json"))
	if zh[infos[0].Tag] != "一" || zh[infos[2].Tag] != "三" || zh[infos[3].Tag] != "四" || len(zh) != 3 {
		t.Fatalf("unexpected locale after keep-slots removal: %+v", zh)
	}
	if _, ok := zh[infos[1].Tag]; ok {
		t.Fatalf("removed tag still present in locale")
	}
	libCheckClean(t, m, "after keep-slots remove")

	// New messages allocate after the highest used/tombstoned slot (5, not 2).
	added, err := m.AddMessage(ai18n.MessageInput{Source: "Five", Key: "five", Translations: map[string]string{"zh-CN": "五"}})
	if err != nil {
		t.Fatalf("AddMessage after tombstone: %v", err)
	}
	if want := codec.TagForSlot(5); added.Tag != want {
		t.Fatalf("new tag = %s, want slot5 %s", added.Tag, want)
	}
	if doc := libReadManifest(t, manifestPath); len(doc.RemovedSlots) != 1 || doc.RemovedSlots[0] != 2 {
		t.Fatalf("tombstone lost after add: %+v", doc)
	}

	// Prune unused with stable slots.
	pruneRoot := libNewRoot(t)
	pm := ai18n.New(pruneRoot)
	pm.GoOutput = "none"
	keep, err := pm.AddMessage(ai18n.MessageInput{Source: "Keep me", Key: "keep.key", Translations: map[string]string{"zh-CN": "保留"}})
	if err != nil {
		t.Fatal(err)
	}
	dead1, err := pm.AddMessage(ai18n.MessageInput{Source: "Dead one", Key: "dead.one", Translations: map[string]string{"zh-CN": "废弃一"}})
	if err != nil {
		t.Fatal(err)
	}
	dead2, err := pm.AddMessage(ai18n.MessageInput{Source: "Dead two", Key: "dead.two", Translations: map[string]string{"zh-CN": "废弃二"}})
	if err != nil {
		t.Fatal(err)
	}
	pm.FrontendSourceDirs = []string{"web/src"}
	libWriteFile(t, filepath.Join(pruneRoot, "web", "src", "app.ts"), "export const x = t(\"keep.key\");\n")
	pruneManifest := filepath.Join(pruneRoot, "backend", "i18n", "manifest.json")
	pdry, err := pm.PruneUnusedMessages(true, true)
	if err != nil {
		t.Fatalf("PruneUnused dry-run: %v", err)
	}
	if len(pdry.RemovedTags) != 2 || !pdry.KeepSlots || !pdry.DryRun || len(pdry.TombstonedSlots) != 2 {
		t.Fatalf("unexpected prune dry-run report: %+v", pdry)
	}
	if len(libReadManifest(t, pruneManifest).Messages) != 3 {
		t.Fatalf("prune dry-run modified manifest")
	}
	pruned, err := pm.PruneUnusedMessages(false, true)
	if err != nil {
		t.Fatalf("PruneUnused: %v", err)
	}
	sort.Strings(pruned.RemovedTags)
	wantRemoved := []string{dead1.Tag, dead2.Tag}
	sort.Strings(wantRemoved)
	if strings.Join(pruned.RemovedTags, ",") != strings.Join(wantRemoved, ",") {
		t.Fatalf("removed tags = %v, want %v", pruned.RemovedTags, wantRemoved)
	}
	pdoc := libReadManifest(t, pruneManifest)
	if len(pdoc.Messages) != 1 || pdoc.Messages[0].Tag != keep.Tag || len(pdoc.RemovedSlots) != 2 {
		t.Fatalf("unexpected pruned manifest: %+v", pdoc)
	}
	libCheckClean(t, pm, "after prune-unused keep-slots")
}

func TestDoctorUnusedWarningAndVersionHint(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Unused copy", Key: "unused.copy", Translations: map[string]string{"zh-CN": "未使用"}}); err != nil {
		t.Fatal(err)
	}
	doctor := m.Doctor()
	if !strings.Contains(strings.Join(doctor.Warnings, "\n"), "prune-unused") {
		t.Fatalf("expected doctor unused warning with prune-unused guidance, got %v", doctor.Warnings)
	}
	if !strings.Contains(strings.Join(doctor.Hints, "\n"), "prune-unused") {
		t.Fatalf("expected doctor unused hint with prune-unused guidance, got %v", doctor.Hints)
	}

	m.GeneratorVersion = "1.2.0"
	m.GeneratedVersionPinned = true
	m.CLIVersion = "v1.2.0-0.20261231052257-e8ed7c53f4d3"
	if hints := strings.Join(m.Doctor().Hints, "\n"); strings.Contains(hints, "bump generated_version") {
		t.Fatalf("same-base pseudo version should not warn: %s", hints)
	}
	m.CLIVersion = "v1.2.0-0.20261231052257-e8ed7c53f4d3+dirty"
	if hints := strings.Join(m.Doctor().Hints, "\n"); strings.Contains(hints, "bump generated_version") {
		t.Fatalf("same-base dirty pseudo version should not warn: %s", hints)
	}
	m.CLIVersion = "v1.2.1"
	if hints := strings.Join(m.Doctor().Hints, "\n"); !strings.Contains(hints, "bump generated_version") {
		t.Fatalf("newer release version should still warn: %s", hints)
	}
}

func TestAppleStringsLocaleDirsAndStringsKey(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	appName, err := m.AddMessage(ai18n.MessageInput{
		Source: "MyApp", Key: "app.display_name", StringsKey: "CFBundleDisplayName",
		Translations: map[string]string{"zh-CN": "我的应用"},
	})
	if err != nil {
		t.Fatalf("AddMessage strings_key: %v", err)
	}
	if appName.StringsKey != "CFBundleDisplayName" {
		t.Fatalf("MessageInfo strings_key = %q", appName.StringsKey)
	}
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Face ID reason", Key: "macapp.faceid_reason", StringsKey: "NSFaceIDUsageDescription",
		Translations: map[string]string{"zh-CN": "使用面容 ID 解锁"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Duplicate key", Key: "other.copy", StringsKey: "CFBundleDisplayName",
	}); err == nil || !strings.Contains(err.Error(), "duplicate manifest message strings_key") {
		t.Fatalf("expected duplicate strings_key rejection, got %v", err)
	}
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Save", Key: "save", Translations: map[string]string{"zh-CN": "保存"}}); err != nil {
		t.Fatal(err)
	}

	// Directory output uses built-in Apple aliases: en-US -> en, zh-CN -> zh-Hans.
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "apple_strings", Output: "Resources", Class: "InfoPlist", MessageKeys: "app.display_name,macapp.faceid_reason"},
		{Language: "apple_strings", Output: "Resources/{locale_dir}.lproj/Localizable.strings"},
	}
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll apple_strings: %v", err)
	}
	infoEN := libReadFile(t, filepath.Join(root, "Resources", "en.lproj", "InfoPlist.strings"))
	if !strings.Contains(infoEN, `"CFBundleDisplayName" = "MyApp";`) || !strings.Contains(infoEN, `"NSFaceIDUsageDescription" = "Face ID reason";`) {
		t.Fatalf("InfoPlist strings_key override missing:\n%s", infoEN)
	}
	if strings.Contains(infoEN, `"app.display_name"`) {
		t.Fatalf("semantic key leaked instead of strings_key:\n%s", infoEN)
	}
	infoZH := libReadFile(t, filepath.Join(root, "Resources", "zh-Hans.lproj", "InfoPlist.strings"))
	if !strings.Contains(infoZH, `"CFBundleDisplayName" = "我的应用";`) {
		t.Fatalf("zh-Hans InfoPlist content:\n%s", infoZH)
	}
	localZH := libReadFile(t, filepath.Join(root, "Resources", "zh-Hans.lproj", "Localizable.strings"))
	if !strings.Contains(localZH, `"CFBundleDisplayName" = "我的应用";`) || strings.Contains(localZH, `"app.display_name"`) {
		t.Fatalf("unexpected Localizable strings content:\n%s", localZH)
	}
	libCheckClean(t, m, "after apple_strings locale dirs")

	// Explicit locale_dirs mapping overrides built-in aliases and {locale_dir}.
	m.CodegenTargets = []ai18n.CodegenTarget{
		{
			Language: "apple_strings", Output: "Mapped", Class: "InfoPlist",
			MessageKeys: "app.display_name",
			LocaleDirs:  map[string]string{"en-US": "en-GB", "zh-CN": "zh-Hans-CN"},
		},
		{
			Language: "apple_strings", Output: "Pattern/{locale_dir}.lproj/Localizable.strings",
			LocaleDirs: map[string]string{"zh-CN": "zh-Hans-Custom"},
		},
	}
	paths, err := m.GenerateAll()
	if err != nil {
		t.Fatalf("GenerateAll mapped: %v", err)
	}
	found := map[string]bool{}
	for _, p := range paths {
		found[filepath.ToSlash(p)] = true
	}
	for _, want := range []string{
		filepath.ToSlash(filepath.Join(root, "Mapped", "en-GB.lproj", "InfoPlist.strings")),
		filepath.ToSlash(filepath.Join(root, "Mapped", "zh-Hans-CN.lproj", "InfoPlist.strings")),
		filepath.ToSlash(filepath.Join(root, "Pattern", "en.lproj", "Localizable.strings")),
		filepath.ToSlash(filepath.Join(root, "Pattern", "zh-Hans-Custom.lproj", "Localizable.strings")),
	} {
		if !found[want] {
			t.Fatalf("missing generated path %s in %v", want, paths)
		}
	}
	libCheckClean(t, m, "after mapped apple_strings")

	// EditMessage updates strings_key and source together; dry-run writes nothing.
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	if _, err := m.GenerateAll(); err != nil {
		t.Fatal(err)
	}
	newKey := "NSLocationWhenInUseUsageDescription"
	newSource := "Location needed"
	dry, err := m.EditMessage(ai18n.MessageSelector{Key: "macapp.faceid_reason"}, ai18n.EditMessageOptions{
		Source: &newSource, StringsKey: &newKey, DryRun: true,
	})
	if err != nil {
		t.Fatalf("EditMessage dry-run: %v", err)
	}
	if !dry.Changed || !dry.StringsKeyChanged || dry.OldStringsKey != "NSFaceIDUsageDescription" || dry.NewStringsKey != newKey {
		t.Fatalf("unexpected EditMessage dry report: %+v", dry)
	}
	if got := libReadManifest(t, manifestPath).Messages[1]; got.StringsKey != "NSFaceIDUsageDescription" || got.Source != "Face ID reason" {
		t.Fatalf("EditMessage dry-run wrote manifest: %+v", got)
	}
	report, err := m.EditMessage(ai18n.MessageSelector{Key: "macapp.faceid_reason"}, ai18n.EditMessageOptions{
		Source: &newSource, StringsKey: &newKey,
	})
	if err != nil {
		t.Fatalf("EditMessage: %v", err)
	}
	if !report.Changed || report.NewSource != newSource || report.NewStringsKey != newKey {
		t.Fatalf("unexpected EditMessage report: %+v", report)
	}
	if got := libReadManifest(t, manifestPath).Messages[1]; got.StringsKey != newKey || got.Source != newSource {
		t.Fatalf("EditMessage manifest mismatch: %+v", got)
	}
	// Invalid locale_dirs config is rejected.
	if err := m.ApplyConfig(ai18n.Config{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{
		Language: "apple_strings", Output: "X", LocaleDirs: map[string]string{"en-US": "../bad"},
	}}}); err == nil || !strings.Contains(err.Error(), "locale_dirs") {
		t.Fatalf("expected locale_dirs validation error, got %v", err)
	}
	if err := m.ApplyConfig(ai18n.Config{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{
		Language: "vue", Output: "X", LocaleDirs: map[string]string{"en-US": "en"},
	}}}); err == nil || !strings.Contains(err.Error(), "only supported for apple_strings") {
		t.Fatalf("expected non-apple locale_dirs error, got %v", err)
	}
}

func TestCLIRemoveKeepSlotsPruneAndStringsKey(t *testing.T) {
	root := libNewRoot(t)
	work := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "add", "One", "--key", "one", "--allow-legacy-key", "--translation", "zh-CN=一", "--json")
	cliRunOK(t, work, "", "--root", root, "add", "Two", "--key", "two", "--allow-legacy-key", "--translation", "zh-CN=二", "--json")
	cliRunOK(t, work, "", "--root", root, "add", "App Name", "--key", "app.name", "--strings-key", "CFBundleDisplayName", "--translation", "zh-CN=应用名", "--json")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	before := cliReadManifest(t, manifestPath)

	res := cliRunOK(t, work, "", "--root", root, "remove", "two", "--keep-slots", "--dry-run", "--json")
	if !strings.Contains(res.Stdout, `"keep_slots":true`) || !strings.Contains(res.Stdout, `"retagged":0`) || !strings.Contains(res.Stdout, `"tombstoned_slots":[2]`) {
		t.Fatalf("remove --keep-slots dry-run = %s", res.Stdout)
	}
	if got := cliReadManifest(t, manifestPath); len(got.Messages) != len(before.Messages) {
		t.Fatalf("remove dry-run modified manifest")
	}
	cliRunOK(t, work, "", "--root", root, "remove", "two", "--keep-slots", "--json")
	after := cliReadManifest(t, manifestPath)
	if len(after.Messages) != 2 || len(after.RemovedSlots) != 1 || after.RemovedSlots[0] != 2 {
		t.Fatalf("manifest after keep-slots = %+v", after)
	}
	if after.Messages[0].Tag != before.Messages[0].Tag || after.Messages[1].Tag != before.Messages[2].Tag {
		t.Fatalf("remaining tags changed: before=%+v after=%+v", before.Messages, after.Messages)
	}
	if after.Messages[1].StringsKey != "CFBundleDisplayName" {
		t.Fatalf("strings_key not stored: %+v", after.Messages[1])
	}
	res = cliRunOK(t, work, "", "--root", root, "remove", "--prune-unused", "--dry-run", "--json")
	if !strings.Contains(res.Stdout, `"keep_slots":true`) {
		t.Fatalf("prune-unused dry-run = %s", res.Stdout)
	}
	res = cliRunOK(t, work, "", "--root", root, "edit-source", "--key", "app.name", "--strings-key", "CFBundleName", "--json")
	if !strings.Contains(res.Stdout, `"strings_key_changed":true`) || !strings.Contains(res.Stdout, `"new_strings_key":"CFBundleName"`) {
		t.Fatalf("edit-source --strings-key = %s", res.Stdout)
	}
	// Parse the generated manifest JSON to ensure removed_slots survives JSON encoding.
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("manifest JSON invalid: %v", err)
	}
	if _, ok := payload["removed_slots"]; !ok {
		t.Fatalf("manifest missing removed_slots: %s", raw)
	}
}

func TestPruneUnusedCompact(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	dead, err := m.AddMessage(ai18n.MessageInput{Source: "Dead", Key: "dead", Translations: map[string]string{"zh-CN": "死"}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.AddMessage(ai18n.MessageInput{Source: "Second", Key: "second", Translations: map[string]string{"zh-CN": "第二"}})
	if err != nil {
		t.Fatal(err)
	}
	third, err := m.AddMessage(ai18n.MessageInput{Source: "Third", Key: "third", Translations: map[string]string{"zh-CN": "第三"}})
	if err != nil {
		t.Fatal(err)
	}
	m.FrontendSourceDirs = []string{"web/src"}
	libWriteFile(t, filepath.Join(root, "web", "src", "app.ts"), "export const a = t(\"second\");\nexport const b = t(\"third\");\n")
	report, err := m.PruneUnusedMessages(false, false)
	if err != nil {
		t.Fatalf("PruneUnused compact: %v", err)
	}
	if report.KeepSlots || len(report.RemovedTags) != 1 || report.RemovedTags[0] != dead.Tag || report.Retagged != 2 || len(report.Mappings) != 2 {
		t.Fatalf("unexpected compact prune report: %+v", report)
	}
	doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	if len(doc.Messages) != 2 || len(doc.RemovedSlots) != 0 {
		t.Fatalf("unexpected compacted manifest: %+v", doc)
	}
	codec := libTagCodec(t, libTestSeed)
	if doc.Messages[0].Tag != codec.TagForSlot(1) || doc.Messages[1].Tag != codec.TagForSlot(2) {
		t.Fatalf("compact prune did not retag sequentially: %+v", doc.Messages)
	}
	if doc.Messages[0].Key != second.Key || doc.Messages[1].Key != third.Key {
		t.Fatalf("compact prune dropped wrong messages: %+v", doc.Messages)
	}
	libCheckClean(t, m, "after compact prune")
}

func TestLocaleDirsConfigRoundTrip(t *testing.T) {
	root := t.TempDir()
	cfgPath := filepath.Join(root, "ai18n.yaml")
	cfg := ai18n.Config{
		SchemaVersion:    1,
		SourceLocale:     "en-US",
		FrontendSkipDirs: []string{"generated"},
		Generate: []ai18n.CodegenTarget{{
			Language:   "apple_strings",
			Output:     "Resources",
			Class:      "InfoPlist",
			LocaleDirs: map[string]string{"en-US": "en-GB", "zh-CN": "zh-Hans"},
		}},
	}
	if err := ai18n.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	loaded, err := ai18n.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if len(loaded.Generate) != 1 || loaded.Generate[0].LocaleDirs["en-US"] != "en-GB" || loaded.Generate[0].LocaleDirs["zh-CN"] != "zh-Hans" {
		t.Fatalf("locale_dirs round trip failed: %+v", loaded.Generate)
	}
	if len(loaded.FrontendSkipDirs) != 1 || loaded.FrontendSkipDirs[0] != "generated" {
		t.Fatalf("frontend_skip_dirs round trip failed: %+v", loaded.FrontendSkipDirs)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "locale_dirs") || !strings.Contains(string(raw), "frontend_skip_dirs") {
		t.Fatalf("saved config missing new fields:\n%s", raw)
	}
}

func TestStringsKeyMetadataComment(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "MyApp", Key: "app.display_name", StringsKey: "CFBundleDisplayName", Usage: "resource",
		Translations: map[string]string{"zh-CN": "我的应用"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ConvertWithOptions(ai18n.ConvertOptions{To: "i18n", Layout: "bundle", Replace: true}); err != nil {
		t.Fatalf("Convert: %v", err)
	}
	bundle := libReadFile(t, filepath.Join(root, "backend", "i18n", "locales", "all.i18n"))
	if !strings.Contains(bundle, `strings_key="CFBundleDisplayName"`) || !strings.Contains(bundle, `usage="resource"`) {
		t.Fatalf("bundle metadata comment missing strings_key/usage:\n%s", bundle)
	}
}

func TestAuditRegressions(t *testing.T) {
	// Prune refuses when check violations make unused detection unreliable.
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Keep", Key: "keep", Translations: map[string]string{"zh-CN": "保留"}}); err != nil {
		t.Fatal(err)
	}
	m.FrontendSourceDirs = []string{"web/src"}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	before := libReadFile(t, manifestPath)
	if _, err := m.PruneUnusedMessages(false, true); err == nil || !strings.Contains(err.Error(), "refusing to prune") {
		t.Fatalf("expected prune refusal with check violations, got %v", err)
	}
	if got := libReadFile(t, manifestPath); got != before {
		t.Fatalf("refused prune modified manifest")
	}

	// strings_key colliding with another message's semantic key is rejected
	// atomically before any file is written.
	root2 := libNewRoot(t)
	m2 := ai18n.New(root2)
	m2.GoOutput = "none"
	if _, err := m2.AddMessage(ai18n.MessageInput{Source: "App Name", Key: "app.name", Translations: map[string]string{"zh-CN": "应用名"}}); err != nil {
		t.Fatal(err)
	}
	manifest2 := filepath.Join(root2, "backend", "i18n", "manifest.json")
	before2 := libReadFile(t, manifest2)
	_, err := m2.AddMessage(ai18n.MessageInput{Source: "Other", Key: "other", StringsKey: "app.name", Translations: map[string]string{"zh-CN": "其他"}})
	libErrContains(t, err, "duplicate .strings key", "strings_key key collision")
	if got := libReadFile(t, manifest2); got != before2 {
		t.Fatalf("failed AddMessage modified manifest")
	}
	infoOther, err := m2.AddMessage(ai18n.MessageInput{Source: "Other", Key: "other", Translations: map[string]string{"zh-CN": "其他"}})
	if err != nil {
		t.Fatal(err)
	}
	beforeEdit := libReadFile(t, manifest2)
	badKey := "app.name"
	if _, err := m2.EditMessage(ai18n.MessageSelector{Tag: infoOther.Tag}, ai18n.EditMessageOptions{StringsKey: &badKey}); err == nil || !strings.Contains(err.Error(), "duplicate .strings key") {
		t.Fatalf("expected EditMessage collision error, got %v", err)
	}
	if got := libReadFile(t, manifest2); got != beforeEdit {
		t.Fatalf("failed EditMessage modified manifest")
	}

	// Remove preflight failure (empty go_output filter) leaves manifest unchanged.
	root3 := libNewRoot(t)
	m3 := ai18n.New(root3)
	m3.GoOutput = "none"
	if _, err := m3.AddMessage(ai18n.MessageInput{Source: "Web", Key: "web.msg", Scope: "frontend", Translations: map[string]string{"zh-CN": "网页"}}); err != nil {
		t.Fatal(err)
	}
	msg3, err := m3.AddMessage(ai18n.MessageInput{Source: "Backend", Key: "backend.msg", Scope: "backend", Translations: map[string]string{"zh-CN": "后端"}})
	if err != nil {
		t.Fatal(err)
	}
	manifest3 := filepath.Join(root3, "backend", "i18n", "manifest.json")
	before3 := libReadFile(t, manifest3)
	m3.GoOutput = "backend/i18n/messages_gen.go"
	m3.GoOutputScope = "backend"
	if _, err := m3.RemoveMessageWithOptions(msg3.Tag, ai18n.RemoveOptions{KeepSlots: true}); err == nil || !strings.Contains(err.Error(), "go_output filter selected 0 messages") {
		t.Fatalf("expected remove preflight failure, got %v", err)
	}
	if got := libReadFile(t, manifest3); got != before3 {
		t.Fatalf("failed remove modified manifest")
	}

	// Unsorted removed_slots is rejected.
	root4 := libNewRoot(t)
	m4 := ai18n.New(root4)
	m4.GoOutput = "none"
	if _, err := m4.AddMessage(ai18n.MessageInput{Source: "One", Key: "one", Translations: map[string]string{"zh-CN": "一"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := m4.AddMessage(ai18n.MessageInput{Source: "Two", Key: "two", Translations: map[string]string{"zh-CN": "二"}}); err != nil {
		t.Fatal(err)
	}
	manifest4 := filepath.Join(root4, "backend", "i18n", "manifest.json")
	doc := libReadManifest(t, manifest4)
	doc.Messages = doc.Messages[:1]
	doc.RemovedSlots = []int64{3, 2}
	libWriteManifest(t, manifest4, doc)
	_, err = m4.AddMessage(ai18n.MessageInput{Source: "Three", Key: "three"})
	libErrContains(t, err, "sorted ascending", "unsorted removed_slots")

	// Duplicate normalized locale_dirs keys are rejected.
	if err := m4.ApplyConfig(ai18n.Config{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{
		Language: "apple_strings", Output: "Resources",
		LocaleDirs: map[string]string{"en-US": "en", "EN-US": "en2"},
	}}}); err == nil || !strings.Contains(err.Error(), "normalize to the same locale") {
		t.Fatalf("expected normalized locale_dirs duplicate error, got %v", err)
	}

	// apple_strings resource outputs are excluded from scan/usage coverage warnings.
	root5 := libNewRoot(t)
	m5 := ai18n.New(root5)
	m5.GoOutput = "none"
	m5.ScanDirs = []string{"web"}
	m5.FrontendSourceDirs = []string{"web"}
	m5.CodegenTargets = []ai18n.CodegenTarget{{
		Language: "apple_strings", Output: "Resources/{locale_dir}.lproj/Localizable.strings",
	}}
	warnings := strings.Join(m5.Doctor().Warnings, "\n")
	if strings.Contains(warnings, "apple_strings") || strings.Contains(warnings, "Resources") {
		t.Fatalf("apple_strings resource output should not trigger coverage warnings: %v", m5.Doctor().Warnings)
	}

	// Redundant built-in frontend_skip_dirs names do not emit skip warnings.
	root6 := libNewRoot(t)
	m6 := ai18n.New(root6)
	m6.GoOutput = "none"
	m6.FrontendSourceDirs = []string{"web/src"}
	m6.FrontendSkipDirs = []string{"dist"}
	libWriteFile(t, filepath.Join(root6, "web", "src", "dist", "bundle.js"), "export const x = t(\"a\");\n")
	for _, w := range m6.Doctor().Warnings {
		if strings.Contains(w, "frontend_skip_dirs") {
			t.Fatalf("built-in frontend skip name produced warning: %s", w)
		}
	}
}

func TestCLIMigrateStringsKey(t *testing.T) {
	root := libNewRoot(t)
	work := t.TempDir()
	legacy := filepath.Join(work, "legacy.json")
	libWriteFile(t, legacy, `{"greet":{"source":"Hello","strings_key":"CFBundleDisplayName","usage":"resource"}}`)
	res := cliRunOK(t, work, "", "--root", root, "migrate", legacy, "--json")
	_ = res
	doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	if len(doc.Messages) != 1 || doc.Messages[0].Key != "greet" || doc.Messages[0].Source != "Hello" || doc.Messages[0].StringsKey != "CFBundleDisplayName" || doc.Messages[0].Usage != "resource" {
		t.Fatalf("migrate strings_key result = %+v", doc.Messages)
	}
}

func TestPruneAllowsOnlyUnusedThresholdViolation(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Dead", Key: "dead", Translations: map[string]string{"zh-CN": "死"}}); err != nil {
		t.Fatal(err)
	}
	zero := 0
	m.UnusedThreshold = &zero
	check, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(check.Violations, "\n"), "unused_threshold") {
		t.Fatalf("expected unused_threshold violation, got %v", check.Violations)
	}
	report, err := m.PruneUnusedMessages(true, true)
	if err != nil {
		t.Fatalf("prune should ignore only unused_threshold gate: %v", err)
	}
	if len(report.RemovedTags) != 1 || !report.DryRun {
		t.Fatalf("unexpected prune report: %+v", report)
	}
}

func TestSetSourceLocaleMappingWrittenOnlyAfterPreflight(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Save", Key: "save", Translations: map[string]string{"zh-CN": "保存"}}); err != nil {
		t.Fatal(err)
	}
	m.CodegenTargets = []ai18n.CodegenTarget{{Language: "locale_json", Locale: "fr-FR", Output: "web/src/i18n/fr-FR.json"}}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	before := libReadFile(t, manifestPath)
	if _, err := m.SetSourceLocaleWithOptions("zh-CN", ai18n.SetSourceLocaleOptions{MappingOut: "mapping.json"}); err == nil || !strings.Contains(err.Error(), "fr-FR") {
		t.Fatalf("expected preflight locale error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "mapping.json")); !os.IsNotExist(err) {
		t.Fatalf("mapping file written before preflight failure: %v", err)
	}
	if got := libReadFile(t, manifestPath); got != before {
		t.Fatalf("failed promotion modified manifest")
	}
}

func TestCLIAddBlankStringsKeyAndScanConnectSkip(t *testing.T) {
	root := libNewRoot(t)
	work := t.TempDir()
	res := cliRun(t, work, "", "--root", root, "add", "Hello", "--strings-key", "", "--json")
	if res.Code != 2 || !strings.Contains(res.Stderr, "--strings-key must not be empty") {
		t.Fatalf("blank add --strings-key code=%d stderr=%q", res.Code, res.Stderr)
	}
	if got := len(libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json")).Messages); got != 0 {
		t.Fatalf("blank strings-key add modified manifest: %d messages", got)
	}

	m := ai18n.New(root)
	m.GoOutput = "none"
	libWriteFile(t, filepath.Join(root, "web", "src", "grpc", "client_connect.js"), `alert("Generated warning");`+"\n")
	libWriteFile(t, filepath.Join(root, "web", "src", "app.js"), `alert("Real warning");`+"\n")
	m.ScanDirs = []string{"web"}
	report, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, w := range report.Warnings {
		if strings.Contains(w.File, "client_connect.js") {
			t.Fatalf("generated _connect file should be skipped by scan: %+v", w)
		}
	}
	found := false
	for _, w := range report.Warnings {
		if strings.Contains(w.File, "app.js") && w.Text == "Real warning" {
			found = true
		}
	}
	if !found {
		t.Fatalf("real JS warning not reported: %+v", report.Warnings)
	}
}

func TestResourceUsageAndAppleStringsUsed(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	infoPlist, err := m.AddMessage(ai18n.MessageInput{
		Source: "MyApp", Key: "app.display_name", StringsKey: "CFBundleDisplayName",
		Translations: map[string]string{"zh-CN": "我的应用"},
	})
	if err != nil {
		t.Fatal(err)
	}
	dead, err := m.AddMessage(ai18n.MessageInput{
		Source: "Dead", Key: "dead", Translations: map[string]string{"zh-CN": "死"},
	})
	if err != nil {
		t.Fatal(err)
	}
	kept, err := m.AddMessage(ai18n.MessageInput{
		Source: "Kept resource", Key: "kept.resource", Usage: "resource",
		Translations: map[string]string{"zh-CN": "保留资源"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if kept.Usage != "resource" {
		t.Fatalf("MessageInfo usage = %q", kept.Usage)
	}
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Bad usage", Key: "bad.usage", Usage: "mobile"}); err == nil || !strings.Contains(err.Error(), "invalid message usage") {
		t.Fatalf("expected invalid usage rejection, got %v", err)
	}
	m.CodegenTargets = []ai18n.CodegenTarget{{
		Language: "apple_strings", Output: "Resources", Class: "InfoPlist",
		MessageKeys: "app.display_name",
	}}
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(report.Violations) != 0 {
		t.Fatalf("unexpected violations: %v", report.Violations)
	}
	if report.Unused != 1 || len(report.UnusedKeys) != 1 || report.UnusedKeys[0] != "dead" {
		t.Fatalf("expected only dead unused, got unused=%d keys=%v", report.Unused, report.UnusedKeys)
	}
	if report.Used != 2 {
		t.Fatalf("apple_strings target + usage=resource should count as used: used=%d", report.Used)
	}
	doctor := m.Doctor()
	joined := strings.Join(doctor.Warnings, "\n")
	if !strings.Contains(joined, "1 unused message") {
		t.Fatalf("doctor unused warning should count only dead: %v", doctor.Warnings)
	}
	pruned, err := m.PruneUnusedMessages(false, true)
	if err != nil {
		t.Fatalf("PruneUnused: %v", err)
	}
	if len(pruned.RemovedTags) != 1 || pruned.RemovedTags[0] != dead.Tag {
		t.Fatalf("prune removed wrong tags: %+v", pruned)
	}
	doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	keys := map[string]bool{}
	for _, msg := range doc.Messages {
		keys[msg.Key] = true
	}
	if !keys[infoPlist.Key] || !keys[kept.Key] || keys[dead.Key] {
		t.Fatalf("prune resource protection failed: %+v", doc.Messages)
	}
	libCheckClean(t, m, "after prune with resource messages")
}

func TestCLIUsageMetadata(t *testing.T) {
	root := libNewRoot(t)
	work := t.TempDir()
	res := cliRunOK(t, work, "", "--root", root, "add", "Resource copy", "--key", "res.copy", "--usage", "resource", "--translation", "zh-CN=资源文案", "--json")
	if !strings.Contains(res.Stdout, `"usage": "resource"`) {
		t.Fatalf("add --usage output = %s", res.Stdout)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	if got := libReadManifest(t, manifestPath).Messages[0].Usage; got != "resource" {
		t.Fatalf("manifest usage = %q", got)
	}
	res = cliRunOK(t, work, "", "--root", root, "edit-source", "--key", "res.copy", "--usage", "", "--json")
	if !strings.Contains(res.Stdout, `"usage_changed":true`) || !strings.Contains(res.Stdout, `"old_usage":"resource"`) {
		t.Fatalf("edit-source clear usage = %s", res.Stdout)
	}
	if got := libReadManifest(t, manifestPath).Messages[0].Usage; got != "" {
		t.Fatalf("manifest usage after clear = %q", got)
	}
}

func TestSchemaVersion2TombstonesAndDoctor(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	one, err := m.AddMessage(ai18n.MessageInput{Source: "One", Key: "one", Translations: map[string]string{"zh-CN": "一"}})
	if err != nil {
		t.Fatal(err)
	}
	two, err := m.AddMessage(ai18n.MessageInput{Source: "Two", Key: "two", Translations: map[string]string{"zh-CN": "二"}})
	if err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	if _, err := m.RemoveMessageWithOptions(two.Tag, ai18n.RemoveOptions{KeepSlots: true}); err != nil {
		t.Fatalf("RemoveMessage keep-slots: %v", err)
	}
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["schema_version"] != float64(2) {
		t.Fatalf("tombstoned manifest schema_version = %v, want 2", payload["schema_version"])
	}
	// Old schema 1 manifests with tombstones remain readable and upgrade on write.
	doc := libReadManifest(t, manifestPath)
	doc.SchemaVersion = 1
	libWriteManifest(t, manifestPath, doc)
	next, err := m.AddMessage(ai18n.MessageInput{Source: "Three", Key: "three", Translations: map[string]string{"zh-CN": "三"}})
	if err != nil {
		t.Fatalf("add to legacy schema 1 tombstones: %v", err)
	}
	if doc2 := libReadManifest(t, manifestPath); doc2.SchemaVersion != 2 || doc2.Messages[0].Tag != one.Tag || next.Tag == "" {
		t.Fatalf("schema upgrade/manifest state wrong: %+v", doc2)
	}
	// Unsupported schema 4 still fails.
	doc3 := libReadManifest(t, manifestPath)
	doc3.SchemaVersion = 4
	libWriteManifest(t, manifestPath, doc3)
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Four", Key: "four"}); err == nil || !strings.Contains(err.Error(), "unsupported manifest header") {
		t.Fatalf("expected unsupported schema error, got %v", err)
	}
	// Doctor warns when tombstones coexist with an older pinned generated_version.
	doc3.SchemaVersion = 2
	libWriteManifest(t, manifestPath, doc3)
	m.GeneratorVersion = "1.1.1"
	m.GeneratedVersionPinned = true
	m.CLIVersion = "v1.2.0"
	if warnings := strings.Join(m.Doctor().Warnings, "\n"); !strings.Contains(warnings, "removed_slots tombstones") || !strings.Contains(warnings, "before 1.2.0") {
		t.Fatalf("expected tombstone compatibility warning, got %v", m.Doctor().Warnings)
	}
	m.GeneratorVersion = "1.2.0"
	if warnings := strings.Join(m.Doctor().Warnings, "\n"); strings.Contains(warnings, "removed_slots tombstones") {
		t.Fatalf("unexpected tombstone warning for 1.2.0: %v", m.Doctor().Warnings)
	}
	// Compacting away tombstones returns schema_version to 1.
	if _, err := m.RemoveMessage(one.Tag, false); err != nil {
		t.Fatalf("RemoveMessage compact: %v", err)
	}
	if doc4 := libReadManifest(t, manifestPath); doc4.SchemaVersion != 1 || len(doc4.RemovedSlots) != 0 {
		t.Fatalf("expected schema 1 after removing tombstones: %+v", doc4)
	}
}

func TestDoctorLocationsHintSoftened(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "One", Key: "one", Translations: map[string]string{"zh-CN": "一"}}); err != nil {
		t.Fatal(err)
	}
	hints := strings.Join(m.Doctor().Hints, "\n")
	if !strings.Contains(hints, "doctor does not parse .gitignore") {
		t.Fatalf("locations hint not softened: %v", m.Doctor().Hints)
	}
}

func TestEditMetadataRefreshesI18nComments(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.ConvertWithOptions(ai18n.ConvertOptions{To: "i18n", Layout: "bundle", Replace: true}); err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Plain", Key: "plain", Translations: map[string]string{"zh-CN": "普通"}}); err != nil {
		t.Fatal(err)
	}
	bundlePath := filepath.Join(root, "backend", "i18n", "locales", "all.i18n")
	usage := "resource"
	stringsKey := "CFBundleDisplayName"
	if _, err := m.EditMessage(ai18n.MessageSelector{Key: "plain"}, ai18n.EditMessageOptions{Usage: &usage, StringsKey: &stringsKey}); err != nil {
		t.Fatalf("EditMessage metadata: %v", err)
	}
	bundle := libReadFile(t, bundlePath)
	if !strings.Contains(bundle, `usage="resource"`) || !strings.Contains(bundle, `strings_key="CFBundleDisplayName"`) {
		t.Fatalf("i18n metadata comments not refreshed after metadata-only edit:\n%s", bundle)
	}
	// Clearing usage refreshes comments too.
	empty := ""
	if _, err := m.EditMessage(ai18n.MessageSelector{Key: "plain"}, ai18n.EditMessageOptions{Usage: &empty}); err != nil {
		t.Fatalf("EditMessage clear usage: %v", err)
	}
	bundle = libReadFile(t, bundlePath)
	if strings.Contains(bundle, `usage="resource"`) || !strings.Contains(bundle, `strings_key="CFBundleDisplayName"`) {
		t.Fatalf("i18n metadata comments not refreshed after clearing usage:\n%s", bundle)
	}
}

func TestEmptyTargetMigrationHintAndTwoStepWorkflow(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	info, err := m.AddMessage(ai18n.MessageInput{
		Source: "App display name", Key: "app.display_name", Namespace: "macapp",
		StringsKey: "CFBundleDisplayName", Translations: map[string]string{"zh-CN": "应用名称"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.CodegenTargets = []ai18n.CodegenTarget{{
		Language: "apple_strings", Output: "Resources", Class: "InfoPlist",
		MessageNamespace: "macapp", MessageKeys: "app.display_name",
	}}
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll initial: %v", err)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	before := libReadFile(t, manifestPath)
	_, err = m.AddBatch([]ai18n.MessageInput{{Tag: info.Tag, Namespace: "macapp_resources"}}, ai18n.AddOptions{})
	libErrContains(t, err, "empty-target guard triggered by this batch", "namespace migration hint")
	libErrContains(t, err, "message_namespace/message_scope", "namespace migration target hint")
	if got := libReadFile(t, manifestPath); got != before {
		t.Fatalf("failed namespace batch modified manifest")
	}
	// Two-step migration: metadata update without codegen, update target config, regenerate.
	if _, err := m.AddBatch([]ai18n.MessageInput{{Tag: info.Tag, Namespace: "macapp_resources"}}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatalf("two-step batch update: %v", err)
	}
	m.CodegenTargets[0].MessageNamespace = "macapp_resources"
	if _, err := m.GenerateAll(); err != nil {
		t.Fatalf("GenerateAll after target update: %v", err)
	}
	libCheckClean(t, m, "after two-step namespace migration")
	raw := libReadFile(t, filepath.Join(root, "Resources", "en.lproj", "InfoPlist.strings"))
	if !strings.Contains(raw, `"CFBundleDisplayName" = "App display name";`) {
		t.Fatalf("apple_strings after migration:\n%s", raw)
	}
}

func TestDoctorResourceRuntimeTargetWarning(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	resource, err := m.AddMessage(ai18n.MessageInput{
		Source: "App display name", Key: "app.display_name", Namespace: "macapp_resources",
		StringsKey: "CFBundleDisplayName", Usage: "resource",
		Translations: map[string]string{"zh-CN": "应用名称"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "swift", Output: "macapp/Sources/I18n.swift"},
		{Language: "apple_strings", Output: "Resources", Class: "InfoPlist", MessageNamespace: "macapp_resources"},
	}
	warnings := strings.Join(m.Doctor().Warnings, "\n")
	if !strings.Contains(warnings, "generate target swift (macapp/Sources/I18n.swift) includes 1 usage=resource message(s)") ||
		!strings.Contains(warnings, resource.Tag) {
		t.Fatalf("expected resource runtime target warning, got %v", m.Doctor().Warnings)
	}
	// A namespace filter keeps resource messages out of runtime targets.
	m.CodegenTargets[0].MessageNamespace = "macapp"
	if warnings := strings.Join(m.Doctor().Warnings, "\n"); strings.Contains(warnings, "usage=resource message") {
		t.Fatalf("unexpected resource runtime warning after namespace filter: %v", m.Doctor().Warnings)
	}
	// Resource targets alone do not warn.
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "apple_strings", Output: "Resources", Class: "InfoPlist", MessageNamespace: "macapp_resources"},
		{Language: "markdown", Output: "README.md", Template: "template.md"},
	}
	if warnings := strings.Join(m.Doctor().Warnings, "\n"); strings.Contains(warnings, "usage=resource message") {
		t.Fatalf("resource targets should not trigger runtime resource warning: %v", m.Doctor().Warnings)
	}
}

func TestInitWithGoOutputFilterAndDoctorGoOutputResourceWarning(t *testing.T) {
	root := t.TempDir()
	m := ai18n.New(root)
	m.GoOutput = "backend/i18n/messages_gen.go"
	m.GoOutputNamespace = "app"
	if _, err := m.InitWithSeed("en-US", "ai18n"); err != nil {
		t.Fatalf("Init with go_output_namespace filter: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "backend/i18n/messages_gen.go")); err != nil {
		t.Fatalf("init did not create empty Go output: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check after init: %v", err)
	}
	if !report.OK {
		t.Fatalf("check after filtered init = %v", report.Violations)
	}

	// go_output runtime target is included in doctor's usage=resource warning.
	root2 := libNewRoot(t)
	m2 := ai18n.New(root2)
	m2.GoOutput = "backend/i18n/messages_gen.go"
	m2.GoOutputNamespace = "app"
	resource, err := m2.AddMessage(ai18n.MessageInput{
		Source: "Info only", Key: "info.only", Namespace: "app", Scope: "backend", Usage: "resource",
		Translations: map[string]string{"zh-CN": "仅信息"},
	})
	if err != nil {
		t.Fatal(err)
	}
	warnings := strings.Join(m2.Doctor().Warnings, "\n")
	if !strings.Contains(warnings, "generate target go_output (backend/i18n/messages_gen.go) includes 1 usage=resource message(s)") || !strings.Contains(warnings, resource.Tag) {
		t.Fatalf("expected go_output resource warning, got %v", m2.Doctor().Warnings)
	}
}
