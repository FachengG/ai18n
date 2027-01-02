package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestSetSourceLocalePromote(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	info, err := m.AddMessage(ai18n.MessageInput{
		Source: "Save changes", Key: "save_changes", Scope: "frontend",
		Translations: map[string]string{"zh-CN": "保存更改"},
	})
	if err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Open file", Key: "open_file", Scope: "backend",
		Translations: map[string]string{"zh-CN": "打开文件"},
	}); err != nil {
		t.Fatalf("AddMessage 2: %v", err)
	}
	report, err := m.SetSourceLocale("zh-CN", true)
	if err != nil {
		t.Fatalf("SetSourceLocale dry-run: %v", err)
	}
	if !report.Changed || report.From != "en-US" || report.To != "zh-CN" || report.Messages != 2 {
		t.Fatalf("unexpected dry-run report %+v", report)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	if doc := libReadManifest(t, manifestPath); doc.SourceLocale != "en-US" {
		t.Fatalf("dry-run modified manifest: %+v", doc)
	}
	report, err = m.SetSourceLocale("zh-CN", false)
	if err != nil {
		t.Fatalf("SetSourceLocale: %v", err)
	}
	if !report.Changed {
		t.Fatalf("expected changed report: %+v", report)
	}
	doc := libReadManifest(t, manifestPath)
	if doc.SourceLocale != "zh-CN" {
		t.Fatalf("source locale = %q, want zh-CN", doc.SourceLocale)
	}
	if doc.Messages[0].Tag != info.Tag || doc.Messages[0].Key != "save_changes" || doc.Messages[0].Scope != "frontend" {
		t.Fatalf("first message identity changed: %+v", doc.Messages[0])
	}
	if doc.Messages[0].Source != "保存更改" || doc.Messages[1].Source != "打开文件" {
		t.Fatalf("sources not promoted: %+v", doc.Messages)
	}
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	en := libReadLocale(t, filepath.Join(localesDir, "en-US.json"))
	zh := libReadLocale(t, filepath.Join(localesDir, "zh-CN.json"))
	if en[info.Tag] != "Save changes" {
		t.Fatalf("demoted en-US translation = %q", en[info.Tag])
	}
	if zh[info.Tag] != "保存更改" {
		t.Fatalf("zh-CN source value = %q", zh[info.Tag])
	}
	libCheckClean(t, m, "after promoting zh-CN")
	// Promoting back to en-US must round-trip cleanly.
	if _, err := m.SetSourceLocale("en-US", false); err != nil {
		t.Fatalf("SetSourceLocale back: %v", err)
	}
	doc = libReadManifest(t, manifestPath)
	if doc.SourceLocale != "en-US" || doc.Messages[0].Source != "Save changes" || doc.Messages[0].Tag != info.Tag {
		t.Fatalf("round-trip manifest mismatch: %+v", doc)
	}
}

func TestSetSourceLocaleRejections(t *testing.T) {
	root := t.TempDir()
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	codec := libTagCodec(t, libTestSeed)
	tag := codec.TagForSlot(1)
	doc := libBaseManifest("zh-CN")
	doc.Messages = []ai18n.ManifestMessage{{
		Tag: tag, Source: "你好 {name}", Key: "greeting", Locations: []string{},
	}}
	libWriteManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"), doc)
	libWriteLocale(t, filepath.Join(localesDir, "zh-CN.json"), map[string]string{tag: "你好 {name}"})
	libWriteLocale(t, filepath.Join(localesDir, "en-US.json"), map[string]string{tag: "MyApp（我的应用） {other}"})
	m := ai18n.New(root)
	m.GoOutput = "none"
	report, err := m.SetSourceLocale("en-US", true)
	libErrContains(t, err, "CJK", "promote CJK rejection")
	if !strings.Contains(err.Error(), "U+FF08") || !strings.Contains(err.Error(), "full-width") {
		t.Fatalf("CJK error lacks code point/category: %v", err)
	}
	if len(report.Rejected) != 1 || report.Rejected[0].Key != "greeting" {
		t.Fatalf("rejected entries = %+v", report.Rejected)
	}
	// Placeholder incompatibility is also reported with the tag/key.
	libWriteLocale(t, filepath.Join(localesDir, "en-US.json"), map[string]string{tag: "Hello {other}"})
	report, err = m.SetSourceLocale("en-US", true)
	libErrContains(t, err, "placeholder", "promote placeholder rejection")
	if len(report.Rejected) != 1 || !strings.Contains(report.Rejected[0].Reason, "placeholder") {
		t.Fatalf("rejected placeholder entries = %+v", report.Rejected)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	if got := libReadManifest(t, manifestPath); got.SourceLocale != "zh-CN" || got.Messages[0].Source != "你好 {name}" {
		t.Fatalf("rejected promotion modified manifest: %+v", got)
	}
}

func TestRemoveMessageCompactsSlots(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	first, err := m.AddMessage(ai18n.MessageInput{Source: "One", Key: "one", Translations: map[string]string{"zh-CN": "一"}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.AddMessage(ai18n.MessageInput{Source: "Two", Key: "two", Translations: map[string]string{"zh-CN": "二"}})
	if err != nil {
		t.Fatal(err)
	}
	third, err := m.AddMessage(ai18n.MessageInput{Source: "Three", Key: "three", Translations: map[string]string{"zh-CN": "三"}})
	if err != nil {
		t.Fatal(err)
	}
	dry, err := m.RemoveMessage(second.Tag, true)
	if err != nil {
		t.Fatalf("RemoveMessage dry-run: %v", err)
	}
	if dry.RemovedTag != second.Tag || dry.Remaining != 2 || dry.Retagged != 1 {
		t.Fatalf("unexpected dry-run report: %+v", dry)
	}
	if len(libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json")).Messages) != 3 {
		t.Fatalf("dry-run changed manifest")
	}
	report, err := m.RemoveMessage(second.Key, false)
	if err != nil {
		t.Fatalf("RemoveMessage: %v", err)
	}
	if report.RemovedTag != second.Tag || report.Remaining != 2 || report.Retagged != 1 || len(report.Mappings) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	mapping := report.Mappings[0]
	if mapping.OldTag != third.Tag || mapping.NewTag != second.Tag || !strings.Contains(mapping.OldVariable, third.Tag) || !strings.Contains(mapping.NewVariable, second.Tag) {
		t.Fatalf("unexpected mapping: %+v", mapping)
	}
	doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	if len(doc.Messages) != 2 || doc.Messages[0].Tag != first.Tag || doc.Messages[1].Tag != second.Tag {
		t.Fatalf("unexpected compacted manifest: %+v", doc.Messages)
	}
	if doc.Messages[1].Key != "three" || doc.Messages[1].Source != "Three" {
		t.Fatalf("unexpected compacted message: %+v", doc.Messages[1])
	}
	zh := libReadLocale(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json"))
	if zh[first.Tag] != "一" || zh[second.Tag] != "三" || len(zh) != 2 {
		t.Fatalf("unexpected compacted locale: %+v", zh)
	}
	libCheckClean(t, m, "after remove")
}

func TestEditSourcePreservesIdentity(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	info, err := m.AddMessage(ai18n.MessageInput{
		Source: "Hello", Key: "greet", Context: "dialog", Description: "greeting",
		Translations: map[string]string{"zh-CN": "你好"},
	})
	if err != nil {
		t.Fatal(err)
	}
	dry, err := m.EditSource(ai18n.MessageSelector{Key: "greet"}, "Hello there", true)
	if err != nil {
		t.Fatalf("EditSource dry-run: %v", err)
	}
	if !dry.Changed || dry.Tag != info.Tag || dry.DryRun != true {
		t.Fatalf("unexpected dry-run report: %+v", dry)
	}
	if doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json")); doc.Messages[0].Source != "Hello" {
		t.Fatalf("dry-run changed source: %+v", doc.Messages[0])
	}
	report, err := m.EditSource(ai18n.MessageSelector{Key: "greet"}, "Hello there", false)
	if err != nil {
		t.Fatalf("EditSource: %v", err)
	}
	if !report.Changed || report.Tag != info.Tag || report.Key != "greet" || report.OldSource != "Hello" || report.NewSource != "Hello there" {
		t.Fatalf("unexpected report: %+v", report)
	}
	doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	msg := doc.Messages[0]
	if msg.Tag != info.Tag || msg.Key != "greet" || msg.Context != "dialog" || msg.Description != "greeting" || msg.Source != "Hello there" {
		t.Fatalf("identity/source mismatch: %+v", msg)
	}
	en := libReadLocale(t, filepath.Join(root, "backend", "i18n", "locales", "en-US.json"))
	zh := libReadLocale(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json"))
	if en[info.Tag] != "Hello there" || zh[info.Tag] != "你好" {
		t.Fatalf("locale values en=%q zh=%q", en[info.Tag], zh[info.Tag])
	}
	libCheckClean(t, m, "after edit-source")

	// Placeholder mismatch must be rejected before writing.
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Hi {name}", Key: "hi_name", Translations: map[string]string{"zh-CN": "你好 {name}"},
	}); err != nil {
		t.Fatal(err)
	}
	_, err = m.EditSource(ai18n.MessageSelector{Key: "hi_name"}, "Hi {other}", false)
	libErrContains(t, err, "placeholder", "edit-source placeholder rejection")
	doc = libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	if doc.Messages[1].Source != "Hi {name}" {
		t.Fatalf("rejected edit modified source: %+v", doc.Messages[1])
	}
}

func TestEditSourceReportsVariableRename(t *testing.T) {
	root := t.TempDir()
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	codec := libTagCodec(t, libTestSeed)
	tag := codec.TagForSlot(1)
	doc := libBaseManifest("en-US")
	doc.Messages = []ai18n.ManifestMessage{{Tag: tag, Source: "Hello", Locations: []string{}}}
	libWriteManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"), doc)
	libWriteLocale(t, filepath.Join(localesDir, "en-US.json"), map[string]string{tag: "Hello"})
	libWriteLocale(t, filepath.Join(localesDir, "zh-CN.json"), map[string]string{tag: "你好"})
	m := ai18n.New(root)
	m.GoOutput = "none"
	report, err := m.EditSource(ai18n.MessageSelector{Tag: tag}, "Goodbye", false)
	if err != nil {
		t.Fatalf("EditSource keyless: %v", err)
	}
	if !report.VariableChanged || !strings.Contains(report.OldVariable, "hello") || !strings.Contains(report.NewVariable, "goodbye") {
		t.Fatalf("expected variable rename report, got %+v", report)
	}
}

func TestMergeCatalogTagPreservation(t *testing.T) {
	target := libNewRoot(t)
	m := ai18n.New(target)
	m.GoOutput = "none"
	saveInfo, err := m.AddMessage(ai18n.MessageInput{Source: "Save", Key: "save", Translations: map[string]string{"zh-CN": "保存"}})
	if err != nil {
		t.Fatal(err)
	}
	codec := libTagCodec(t, libTestSeed)
	tagOpen := codec.TagForSlot(2)
	sourceRoot := t.TempDir()
	sourceManifest := libBaseManifest("en-US")
	sourceManifest.Messages = []ai18n.ManifestMessage{
		{Tag: saveInfo.Tag, Source: "Save", Key: "save", Locations: []string{}},
		{Tag: tagOpen, Source: "Open", Key: "open", Locations: []string{}},
	}
	libWriteManifest(t, filepath.Join(sourceRoot, "manifest.json"), sourceManifest)
	libWriteLocale(t, filepath.Join(sourceRoot, "locales", "en-US.json"), map[string]string{
		saveInfo.Tag: "Save", tagOpen: "Open",
	})
	libWriteLocale(t, filepath.Join(sourceRoot, "locales", "zh-CN.json"), map[string]string{
		saveInfo.Tag: "保存", tagOpen: "打开",
	})
	dry, err := m.MergeCatalog(filepath.Join(sourceRoot, "manifest.json"), ai18n.MergeOptions{DryRun: true})
	if err != nil {
		t.Fatalf("MergeCatalog dry-run: %v", err)
	}
	if dry.Added != 1 || dry.Reused != 1 || dry.Remapped != 0 || dry.Translations != 1 {
		t.Fatalf("unexpected dry report: %+v", dry)
	}
	if len(libReadManifest(t, filepath.Join(target, "backend", "i18n", "manifest.json")).Messages) != 1 {
		t.Fatalf("dry-run changed target manifest")
	}
	report, err := m.MergeCatalog(filepath.Join(sourceRoot, "manifest.json"), ai18n.MergeOptions{})
	if err != nil {
		t.Fatalf("MergeCatalog: %v", err)
	}
	if report.Added != 1 || report.Reused != 1 || report.Remapped != 0 {
		t.Fatalf("unexpected merge report: %+v", report)
	}
	if report.TagMap[tagOpen] != tagOpen || report.TagMap[saveInfo.Tag] != saveInfo.Tag {
		t.Fatalf("tag map not preserved: %+v", report.TagMap)
	}
	zh := libReadLocale(t, filepath.Join(target, "backend", "i18n", "locales", "zh-CN.json"))
	if zh[tagOpen] != "打开" || zh[saveInfo.Tag] != "保存" {
		t.Fatalf("merged translations = %+v", zh)
	}
	libCheckClean(t, m, "after merge")
}

func TestMergeCatalogRemapsTagCollision(t *testing.T) {
	target := libNewRoot(t)
	m := ai18n.New(target)
	m.GoOutput = "none"
	other, err := m.AddMessage(ai18n.MessageInput{Source: "Other", Key: "other", Translations: map[string]string{"zh-CN": "其他"}})
	if err != nil {
		t.Fatal(err)
	}
	codec := libTagCodec(t, libTestSeed)
	tagSave := codec.TagForSlot(1)
	tagSecond := codec.TagForSlot(2)
	sourceRoot := t.TempDir()
	sourceManifest := libBaseManifest("en-US")
	sourceManifest.Messages = []ai18n.ManifestMessage{
		{Tag: tagSave, Source: "Save", Key: "save", Locations: []string{}},
		{Tag: tagSecond, Source: "Close", Key: "close", Locations: []string{}},
	}
	libWriteManifest(t, filepath.Join(sourceRoot, "manifest.json"), sourceManifest)
	libWriteLocale(t, filepath.Join(sourceRoot, "locales", "en-US.json"), map[string]string{tagSave: "Save", tagSecond: "Close"})
	libWriteLocale(t, filepath.Join(sourceRoot, "locales", "zh-CN.json"), map[string]string{tagSave: "保存", tagSecond: "关闭"})
	report, err := m.MergeCatalog(filepath.Join(sourceRoot, "manifest.json"), ai18n.MergeOptions{})
	if err != nil {
		t.Fatalf("MergeCatalog collision: %v", err)
	}
	if report.Added != 2 || report.Remapped != 2 {
		t.Fatalf("expected both messages remapped, report=%+v", report)
	}
	if report.TagMap[tagSave] == tagSave || report.TagMap[tagSave] == other.Tag {
		t.Fatalf("source tag %s was not remapped: %+v", tagSave, report.TagMap)
	}
	// target had one message (slot1); the first appended source message takes
	// slot2 (which equals tagSecond), so the second source message must map to
	// slot3 and the first source tag must map to slot2.
	if report.TagMap[tagSave] != tagSecond {
		t.Fatalf("tagSave mapped to %q, want %q: %+v", report.TagMap[tagSave], tagSecond, report.TagMap)
	}
	tagThird := codec.TagForSlot(3)
	if report.TagMap[tagSecond] != tagThird {
		t.Fatalf("tagSecond mapped to %q, want %q: %+v", report.TagMap[tagSecond], tagThird, report.TagMap)
	}
	doc := libReadManifest(t, filepath.Join(target, "backend", "i18n", "manifest.json"))
	if len(doc.Messages) != 3 {
		t.Fatalf("merged message count = %d, want 3", len(doc.Messages))
	}
	libCheckClean(t, m, "after collision merge")
	// Seed mismatch must fail.
	otherRoot := t.TempDir()
	otherManifest := libBaseManifest("en-US")
	otherManifest.Seed = "otherseed"
	libWriteManifest(t, filepath.Join(otherRoot, "manifest.json"), otherManifest)
	_, err = m.MergeCatalog(filepath.Join(otherRoot, "manifest.json"), ai18n.MergeOptions{})
	libErrContains(t, err, "same catalog seed", "merge seed mismatch")
}

func TestCJKDiagnosticsAndBatchContext(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	_, err := m.Add("Hello 中文（world）", nil)
	libErrContains(t, err, "must not contain CJK characters", "CJK source error")
	if !strings.Contains(err.Error(), "U+4E2D") || !strings.Contains(err.Error(), "CJK ideograph at rune") {
		t.Fatalf("CJK source diagnostic lacks code point context: %v", err)
	}
	_, err = m.Add("Plain", map[string]string{"zh-CN": "你好", "en-GB": "Bad（text）"})
	libErrContains(t, err, "CJK in en* translation", "CJK translation error")
	if !strings.Contains(err.Error(), "U+FF08") || !strings.Contains(err.Error(), "full-width character") {
		t.Fatalf("CJK translation diagnostic lacks full-width detail: %v", err)
	}
	_, err = m.AddBatch([]ai18n.MessageInput{
		{Source: "Good item", Key: "good_item"},
		{Source: "Bad item 中文", Key: "bad_item"},
	}, ai18n.AddOptions{})
	libErrContains(t, err, "item 2", "batch item index")
	if !strings.Contains(err.Error(), `key "bad_item"`) || !strings.Contains(err.Error(), "Bad item") {
		t.Fatalf("batch error lacks key/source context: %v", err)
	}
}

func TestCheckReportMissingAndLanguageStats(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.FrontendSourceDirs = []string{"frontend"}
	home, err := m.AddMessage(ai18n.MessageInput{
		Source: "Home", Key: "nav.home", Scope: "frontend",
		Translations: map[string]string{"zh-CN": "首页"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Backend error", Key: "server.error", Scope: "backend",
	}); err != nil {
		t.Fatal(err)
	}
	libWriteFile(t, filepath.Join(root, "backend", "main.go"), "package backend\n\nimport \"example/backend/i18n\"\n\nvar _ = i18n."+home.VarName+"\n")
	libWriteFile(t, filepath.Join(root, "frontend", "app.ts"), "const label = t(\"nav.home\");\n")
	libWriteFile(t, filepath.Join(root, "frontend", "View.swift"), "let label = I18n.t(\"nav.home\")\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if report.MissingTotal != 1 {
		t.Fatalf("missing_total = %d, want 1 (backend error has empty zh-CN translation)", report.MissingTotal)
	}
	if report.UsageByLanguage["go"] < 1 || report.UsageByLanguage["ts"] < 1 || report.UsageByLanguage["swift"] < 1 {
		t.Fatalf("usage_by_language = %+v", report.UsageByLanguage)
	}
	if report.UsedByLanguage["go"] != 1 || report.UsedByLanguage["ts"] != 1 || report.UsedByLanguage["swift"] != 1 {
		t.Fatalf("used_by_language = %+v", report.UsedByLanguage)
	}
}

func TestLocationsDBDefaultsNextToManifest(t *testing.T) {
	root := t.TempDir()
	codec := libTagCodec(t, libTestSeed)
	tag := codec.TagForSlot(1)
	manifestPath := filepath.Join(root, "i18n", "manifest.json")
	localesDir := filepath.Join(root, "i18n", "locales")
	doc := libBaseManifest("en-US")
	doc.Messages = []ai18n.ManifestMessage{{Tag: tag, Source: "Hello", Key: "hello", Locations: []string{}}}
	libWriteManifest(t, manifestPath, doc)
	libWriteLocale(t, filepath.Join(localesDir, "en-US.json"), map[string]string{tag: "Hello"})
	libWriteLocale(t, filepath.Join(localesDir, "zh-CN.json"), map[string]string{tag: "你好"})
	m := ai18n.New(root)
	m.ManifestFile = "i18n/manifest.json"
	m.LocalesPath = "i18n/locales"
	m.GoOutput = "none"
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "i18n", "locations.sqlite")); err != nil {
		t.Fatalf("locations.sqlite not created next to manifest: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "backend", "i18n", "locations.sqlite")); !os.IsNotExist(err) {
		t.Fatalf("unexpected backend/i18n/locations.sqlite: %v", err)
	}
}

func TestKeyMaxLengthOption(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	if err := m.ApplyConfig(ai18n.Config{SchemaVersion: 1, KeyMaxLength: 4}); err == nil {
		t.Fatalf("expected key_max_length validation error")
	}
	if err := m.ApplyConfig(ai18n.Config{SchemaVersion: 1, KeyMaxLength: 12}); err != nil {
		t.Fatalf("ApplyConfig: %v", err)
	}
	info, err := m.AddMessage(ai18n.MessageInput{Source: "This is a very long automatically derived semantic key source"})
	if err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	if info.Key != "default.this_is_a_ve" {
		t.Fatalf("derived key = %q, want %q", info.Key, "default.this_is_a_ve")
	}
	if runes := []rune(strings.TrimPrefix(info.Key, "default.")); len(runes) > 12 {
		t.Fatalf("derived key slug in %q exceeds key_max_length 12", info.Key)
	}
	// Collision suffix must also stay within key_max_length.
	collision, err := m.AddMessage(ai18n.MessageInput{Source: "This is a very long different automatically derived semantic key source"})
	if err != nil {
		t.Fatalf("AddMessage collision: %v", err)
	}
	collisionSlug := strings.TrimPrefix(collision.Key, "default.")
	if runes := []rune(collisionSlug); len(runes) > 12 {
		t.Fatalf("collision derived key %q slug exceeds key_max_length 12", collision.Key)
	}
	if collision.Key == info.Key || !strings.HasPrefix(collisionSlug, "thi_") {
		t.Fatalf("unexpected collision derived key %q (base %q)", collision.Key, info.Key)
	}
}

func TestAppleStringsTargetGenerateAndCheck(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Camera access", Key: "NSCameraUsageDescription",
		Translations: map[string]string{"zh-CN": "相机权限"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Save", Key: "save", Translations: map[string]string{"zh-CN": "保存"},
	}); err != nil {
		t.Fatal(err)
	}
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "apple_strings", Output: "macapp/Resources", Class: "InfoPlist", MessageKeys: "NSCameraUsageDescription"},
		{Language: "apple_strings", Output: "macapp/Resources/{locale}.lproj/Localizable.strings"},
	}
	paths, err := m.GenerateAll()
	if err != nil {
		t.Fatalf("GenerateAll apple_strings: %v", err)
	}
	if len(paths) != 4 {
		t.Fatalf("expected 4 generated files, got %v", paths)
	}
	infoPlist := libReadFile(t, filepath.Join(root, "macapp", "Resources", "en.lproj", "InfoPlist.strings"))
	libContains(t, infoPlist, `"NSCameraUsageDescription" = "Camera access";`, "InfoPlist en-US")
	if strings.Contains(infoPlist, `"save"`) {
		t.Fatalf("InfoPlist filter leaked other message:\n%s", infoPlist)
	}
	localizable := libReadFile(t, filepath.Join(root, "macapp", "Resources", "zh-CN.lproj", "Localizable.strings"))
	libContains(t, localizable, `"save" = "保存";`, "Localizable zh-CN")
	libContains(t, localizable, `"NSCameraUsageDescription" = "相机权限";`, "Localizable zh-CN NSO")
	libContains(t, localizable, "Code generated by ai18n for apple_strings", "provenance")
	libCheckClean(t, m, "after apple_strings generate")
	// Tamper with one generated file so Check reports staleness.
	libWriteFile(t, filepath.Join(root, "macapp", "Resources", "zh-CN.lproj", "Localizable.strings"), "tampered\n")
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	found := false
	for _, v := range report.Violations {
		if strings.Contains(v, "apple_strings") && strings.Contains(v, "stale or missing") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected apple_strings stale violation, got %v", report.Violations)
	}
}

func TestDoctorScanCoverageWarnings(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	m.ScanDirs = []string{"web"}
	m.FrontendSourceDirs = []string{"web"}
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "swift", Output: "macapp/Sources/I18n.swift"},
		{Language: "apple_strings", Output: "macapp/Resources"},
	}
	report := m.Doctor()
	joined := strings.Join(report.Warnings, "\n")
	if !strings.Contains(joined, "output directory macapp/Sources ") || !strings.Contains(joined, "outside scan_dirs") {
		t.Fatalf("expected scan_dirs coverage warning, got %v", report.Warnings)
	}
	if !strings.Contains(joined, "not covered by frontend_source_dirs") {
		t.Fatalf("expected frontend_source_dirs coverage warning, got %v", report.Warnings)
	}
	// Once covered, warnings disappear for those directories.
	m.ScanDirs = []string{"web", "macapp"}
	m.FrontendSourceDirs = []string{"web", "macapp"}
	report = m.Doctor()
	for _, w := range report.Warnings {
		if strings.Contains(w, "macapp") {
			t.Fatalf("unexpected warning after coverage: %s", w)
		}
	}
	// Absolute target outputs covered by relative scan dirs must not warn.
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "swift", Output: filepath.Join(root, "macapp", "Sources", "I18n.swift")},
	}
	for _, w := range m.Doctor().Warnings {
		if strings.Contains(w, "macapp") {
			t.Fatalf("absolute target path falsely warned with relative scan dirs: %s", w)
		}
	}
	// Relative target outputs covered by absolute scan dirs must not warn.
	m.CodegenTargets = []ai18n.CodegenTarget{{Language: "swift", Output: "macapp/Sources/I18n.swift"}}
	m.ScanDirs = []string{filepath.Join(root, "web"), filepath.Join(root, "macapp")}
	m.FrontendSourceDirs = []string{filepath.Join(root, "web"), filepath.Join(root, "macapp")}
	for _, w := range m.Doctor().Warnings {
		if strings.Contains(w, "macapp") {
			t.Fatalf("absolute scan dir falsely warned for relative target: %s", w)
		}
	}
}

func TestSetSourceLocaleMappingOut(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	info, err := m.AddMessage(ai18n.MessageInput{
		Source: "Save", Key: "save", Translations: map[string]string{"zh-CN": "保存"},
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := m.SetSourceLocaleWithOptions("zh-CN", ai18n.SetSourceLocaleOptions{MappingOut: "migration/variables.json"})
	if err != nil {
		t.Fatalf("SetSourceLocaleWithOptions: %v", err)
	}
	if report.OldVariablePrefix != "EN" || report.NewVariablePrefix != "CN" || report.RenamedVariables != 1 || report.MappingOut == "" {
		t.Fatalf("unexpected promotion report: %+v", report)
	}
	raw := libReadFile(t, filepath.Join(root, "migration", "variables.json"))
	for _, want := range []string{`"tag": "` + info.Tag + `"`, `"old_variable": "EN_` + info.Tag + `_save"`, `"new_variable": "CN_` + info.Tag + `_save"`} {
		if !strings.Contains(raw, want) {
			t.Fatalf("mapping file missing %q:\n%s", want, raw)
		}
	}
}

func TestAppleStringsWhitespaceFallback(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Hello", Key: "greeting", Translations: map[string]string{"zh-CN": "你好"},
	}); err != nil {
		t.Fatal(err)
	}
	// Whitespace-only translations are treated as empty and fall back to source.
	zhPath := filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json")
	zh := libReadLocale(t, zhPath)
	for tag := range zh {
		zh[tag] = "   "
	}
	libWriteLocale(t, zhPath, zh)
	if _, err := m.GenerateFiles(ai18n.CodegenOptions{
		Language: "apple_strings", Output: "Resources",
	}); err != nil {
		t.Fatalf("GenerateFiles apple_strings: %v", err)
	}
	raw := libReadFile(t, filepath.Join(root, "Resources", "zh-Hans.lproj", "Localizable.strings"))
	libContains(t, raw, `"greeting" = "Hello";`, "whitespace fallback")
	if strings.Contains(raw, `"greeting" = "   ";`) {
		t.Fatalf("whitespace-only translation was emitted verbatim:\n%s", raw)
	}
}

func TestMergeCatalogKeyedDuplicateSources(t *testing.T) {
	target := libNewRoot(t)
	m := ai18n.New(target)
	m.GoOutput = "none"
	codec := libTagCodec(t, libTestSeed)
	tagOne := codec.TagForSlot(1)
	tagTwo := codec.TagForSlot(2)
	sourceRoot := t.TempDir()
	sourceManifest := libBaseManifest("en-US")
	sourceManifest.Messages = []ai18n.ManifestMessage{
		{Tag: tagOne, Source: "OK", Key: "ok.one", Locations: []string{}},
		{Tag: tagTwo, Source: "OK", Key: "ok.two", Locations: []string{}},
	}
	libWriteManifest(t, filepath.Join(sourceRoot, "manifest.json"), sourceManifest)
	libWriteLocale(t, filepath.Join(sourceRoot, "locales", "en-US.json"), map[string]string{tagOne: "OK", tagTwo: "OK"})
	libWriteLocale(t, filepath.Join(sourceRoot, "locales", "zh-CN.json"), map[string]string{tagOne: "好", tagTwo: "行"})
	report, err := m.MergeCatalog(filepath.Join(sourceRoot, "manifest.json"), ai18n.MergeOptions{})
	if err != nil {
		t.Fatalf("MergeCatalog keyed duplicates: %v", err)
	}
	if report.Added != 2 || report.Reused != 0 {
		t.Fatalf("unexpected keyed duplicate merge report: %+v", report)
	}
	doc := libReadManifest(t, filepath.Join(target, "backend", "i18n", "manifest.json"))
	if len(doc.Messages) != 2 || doc.Messages[0].Key != "ok.one" || doc.Messages[1].Key != "ok.two" {
		t.Fatalf("unexpected merged messages: %+v", doc.Messages)
	}
	libCheckClean(t, m, "after keyed duplicate merge")
}

func TestEditSourceAutoKeyVariableStable(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	info, err := m.AddMessage(ai18n.MessageInput{Source: "Hello", Translations: map[string]string{"zh-CN": "你好"}})
	if err != nil {
		t.Fatal(err)
	}
	if info.Key != "default.hello" {
		t.Fatalf("auto key = %q, want default.hello", info.Key)
	}
	report, err := m.EditSource(ai18n.MessageSelector{Tag: info.Tag}, "Goodbye", false)
	if err != nil {
		t.Fatalf("EditSource: %v", err)
	}
	if report.VariableChanged || report.OldVariable != report.NewVariable || !strings.Contains(report.NewVariable, "_hello") {
		t.Fatalf("expected stable key-derived variable, got %+v", report)
	}
}
