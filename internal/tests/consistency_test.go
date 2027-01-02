package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func v116NewI18nProject(t *testing.T) (string, *ai18n.Manager) {
	t.Helper()
	root := t.TempDir()
	m := ai18n.New(root)
	m.LocaleFormat = "i18n"
	m.LocaleLayout = "bundle"
	if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
		t.Fatalf("InitWithSeed: %v", err)
	}
	return root, m
}

func v116FindLineContaining(t *testing.T, raw, needle, label string) string {
	t.Helper()
	for _, line := range strings.Split(raw, "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	t.Fatalf("%s: no line containing %q in:\n%s", label, needle, raw)
	return ""
}

func TestCommentTranslationsAcrossAllTargets(t *testing.T) {
	root := t.TempDir()
	m := ai18n.New(root)
	m.LocaleOrder = []string{"ja-JP"}
	if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
		t.Fatalf("InitWithSeed: %v", err)
	}
	translations := map[string]string{
		"ja-JP": "削除期限",
		"de-DE": "Löschzeitpunkt",
		"zh-CN": "删\"除\"\n第二行",
	}
	info, err := m.AddMessage(ai18n.MessageInput{
		Source:       "Deletion Time",
		Key:          "backend.deletion_time",
		Context:      "audit",
		Namespace:    "admin",
		Scope:        "backend",
		Translations: translations,
	})
	if err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	if info.Tag != "DrFj" {
		t.Fatalf("first tag = %q, want DrFj", info.Tag)
	}

	order := []string{"en-US", "ja-JP", "de-DE", "zh-CN"}
	values := map[string]string{
		"en-US": "Deletion Time",
		"ja-JP": "削除期限",
		"de-DE": "Löschzeitpunkt",
		"zh-CN": "删\"除\"\n第二行",
	}
	var parts []string
	for _, locale := range order {
		parts = append(parts, locale+"="+strconv.Quote(values[locale]))
	}
	wantTranslations := "Translations: " + strings.Join(parts, "; ") + "."
	if strings.Contains(wantTranslations, "\n") {
		t.Fatal("test fixture must keep escaped newline, not a raw newline")
	}

	// The Go messages_gen comment powers IDE hover on i18n.EN_* variables.
	genRaw := libReadFile(t, m.Paths().GoOutput)
	hoverLine := v116FindLineContaining(t, genRaw, "// "+info.VarName+" is ", "messages_gen hover line")
	for _, want := range []string{
		`"Deletion Time"`,
		`(DrFj)`,
		`[key=backend.deletion_time; context=audit; namespace=admin; scope=backend]`,
		wantTranslations,
	} {
		if !strings.Contains(hoverLine, want) {
			t.Fatalf("messages_gen hover line missing %q: %s", want, hoverLine)
		}
	}

	targets := []struct {
		name string
		opts ai18n.CodegenOptions
	}{
		{"go", ai18n.CodegenOptions{Language: "go", Output: "gen/messages.go", Package: "i18n"}},
		{"python", ai18n.CodegenOptions{Language: "python", Output: "gen/messages.py"}},
		{"javascript", ai18n.CodegenOptions{Language: "javascript", Output: "gen/messages.js"}},
		{"typescript", ai18n.CodegenOptions{Language: "typescript", Output: "gen/messages.ts"}},
		{"react", ai18n.CodegenOptions{Language: "react", Output: "gen/messages.tsx"}},
		{"vue", ai18n.CodegenOptions{Language: "vue", Output: "gen/messages-vue.ts"}},
		{"vue-runtime-import", ai18n.CodegenOptions{Language: "vue", Output: "gen/messages-vue-import.ts", RuntimeImport: "./runtime.js"}},
		{"angular", ai18n.CodegenOptions{Language: "angular", Output: "gen/messages-angular.ts"}},
		{"rust", ai18n.CodegenOptions{Language: "rust", Output: "gen/messages.rs"}},
		{"php", ai18n.CodegenOptions{Language: "php", Output: "gen/Messages.php", Namespace: `App\I18n`, Class: "Messages"}},
		{"java", ai18n.CodegenOptions{Language: "java", Output: "gen/Messages.java", Package: "com.example.i18n", Class: "Messages"}},
		{"csharp", ai18n.CodegenOptions{Language: "csharp", Output: "gen/Messages.cs", Namespace: "App.I18n", Class: "Messages"}},
		{"ruby", ai18n.CodegenOptions{Language: "ruby", Output: "gen/messages.rb"}},
		{"kotlin", ai18n.CodegenOptions{Language: "kotlin", Output: "gen/Messages.kt", Package: "com.example.i18n", Class: "Messages"}},
		{"swift", ai18n.CodegenOptions{Language: "swift", Output: "gen/Messages.swift", Class: "Messages"}},
	}
	for _, tc := range targets {
		t.Run(tc.name, func(t *testing.T) {
			path, err := m.Generate(tc.opts)
			if err != nil {
				t.Fatalf("Generate(%s): %v", tc.name, err)
			}
			raw := libReadFile(t, path)
			line := v116FindLineContaining(t, raw, "Translations: ", tc.name+" translations comment")
			if !strings.Contains(line, wantTranslations) {
				t.Fatalf("%s comment missing all-locale translations in expected order:\nwant suffix: %s\ngot line: %s", tc.name, wantTranslations, line)
			}
			// The escaped quote/newline fixture must not produce a raw line break
			// or unescaped quote in the comment.
			if strings.Contains(line, `"删"`) || strings.Contains(line, "\n") {
				t.Fatalf("%s comment contains unescaped translation: %q", tc.name, line)
			}
		})
	}
}

func v116SlugFromMessageVar(t *testing.T, source, tag string) string {
	t.Helper()
	variant := ai18n.MessageVarName("en-US", source, tag)
	prefix := "EN_" + tag + "_"
	if !strings.HasPrefix(variant, prefix) {
		t.Fatalf("MessageVarName(%q, %q) = %q, missing prefix %q", source, tag, variant, prefix)
	}
	return strings.TrimPrefix(variant, prefix)
}

func TestAutoKeyBackfillAndIdempotence(t *testing.T) {
	t.Run("AddMessage derives keys and preserves variable names", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("zh-CN", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "保存成功", map[string]string{"en-US": "Saved successfully"})
		if info.Key != "default.bao_cun_cheng_gong" {
			t.Fatalf("derived key = %q, want default.bao_cun_cheng_gong", info.Key)
		}
		if info.VarName != "CN_DrFj_保存成功" {
			t.Fatalf("auto-derived key changed variable name: %q", info.VarName)
		}
		libCheckClean(t, m, "auto-keyed Chinese source")
	})

	t.Run("Update backfills deterministic keys and preserves explicit keys", func(t *testing.T) {
		root := libNewRoot(t)
		codec := libTagCodec(t, libTestSeed)
		doc := libBaseManifest("en-US")
		srcA := "Same prefix words one two three four five six alpha"
		srcB := "Same prefix words one two three four five six beta"
		doc.Messages = []ai18n.ManifestMessage{
			{Tag: codec.TagForSlot(1), Source: "Deletion Time", Scope: "backend", Locations: []string{}},
			{Tag: codec.TagForSlot(2), Source: srcA, Scope: "backend", Locations: []string{}},
			{Tag: codec.TagForSlot(3), Source: srcB, Scope: "backend", Locations: []string{}},
			{Tag: codec.TagForSlot(4), Source: "Keep Key", Key: "custom.keep", Scope: "backend", Locations: []string{}},
		}
		libWriteManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"), doc)
		m := ai18n.New(root)
		m.GoOutput = "none"
		if _, err := m.Update(); err != nil {
			t.Fatalf("Update: %v", err)
		}
		backfilled := libReadManifest(t, m.Paths().Manifest)
		if len(backfilled.Messages) != 4 {
			t.Fatalf("message count = %d", len(backfilled.Messages))
		}
		if got, want := backfilled.Messages[0].Key, "default."+v116SlugFromMessageVar(t, "Deletion Time", doc.Messages[0].Tag); got != want {
			t.Fatalf("msg0 key = %q, want %q", got, want)
		}
		baseSlug := v116SlugFromMessageVar(t, srcA, doc.Messages[1].Tag)
		if got := backfilled.Messages[1].Key; got != "default."+baseSlug {
			t.Fatalf("msg1 key = %q, want base slug %q", got, "default."+baseSlug)
		}
		sum := sha256.Sum256([]byte(srcB + "\x00"))
		wantCollision := "default." + baseSlug + "_" + hex.EncodeToString(sum[:4])
		if got := backfilled.Messages[2].Key; got != wantCollision {
			t.Fatalf("msg2 collision key = %q, want %q", got, wantCollision)
		}
		if got := backfilled.Messages[3].Key; got != "custom.keep" {
			t.Fatalf("explicit key changed to %q", got)
		}
		before := libReadFile(t, m.Paths().Manifest)
		if _, err := m.Update(); err != nil {
			t.Fatalf("second Update: %v", err)
		}
		after := libReadFile(t, m.Paths().Manifest)
		if before != after {
			t.Fatalf("Update is not idempotent:\nbefore:\n%s\nafter:\n%s", before, after)
		}
	})

	t.Run("duplicate identical unkeyed source+context still fails validation", func(t *testing.T) {
		root := libNewRoot(t)
		codec := libTagCodec(t, libTestSeed)
		doc := libBaseManifest("en-US")
		doc.Messages = []ai18n.ManifestMessage{
			{Tag: codec.TagForSlot(1), Source: "Duplicate", Scope: "backend", Locations: []string{}},
			{Tag: codec.TagForSlot(2), Source: "Duplicate", Scope: "backend", Locations: []string{}},
		}
		libWriteManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"), doc)
		m := ai18n.New(root)
		m.GoOutput = "none"
		if _, err := m.Update(); err == nil || !strings.Contains(err.Error(), "duplicate manifest message") {
			t.Fatalf("Update duplicate unkeyed error = %v, want duplicate manifest message error", err)
		}
	})

	t.Run("Convert backfills missing keys", func(t *testing.T) {
		root := libNewRoot(t)
		codec := libTagCodec(t, libTestSeed)
		tag := codec.TagForSlot(1)
		doc := libBaseManifest("en-US")
		doc.Messages = []ai18n.ManifestMessage{{Tag: tag, Source: "Convert Me", Locations: []string{}}}
		libWriteManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"), doc)
		libWriteLocale(t, filepath.Join(root, "backend", "i18n", "locales", "en-US.json"), map[string]string{tag: "Convert Me"})
		libWriteLocale(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json"), map[string]string{tag: "转换我"})
		m := ai18n.New(root)
		m.GoOutput = "none"
		if _, err := m.Convert("i18n", "bundle", "", true, false); err != nil {
			t.Fatalf("Convert: %v", err)
		}
		converted := libReadManifest(t, m.Paths().Manifest)
		if len(converted.Messages) != 1 || converted.Messages[0].Key != "default.convert_me" {
			t.Fatalf("Convert did not backfill key: %+v", converted.Messages)
		}
	})
}

func v116EditManifestKey(t *testing.T, path, key string) {
	t.Helper()
	raw := libReadFile(t, path)
	var doc map[string]any
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	msgs, _ := doc["messages"].([]any)
	if len(msgs) == 0 {
		t.Fatal("manifest has no messages")
	}
	first, _ := msgs[0].(map[string]any)
	if key == "" {
		delete(first, "key")
	} else {
		first["key"] = key
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	libWriteFile(t, path, string(append(out, '\n')))
}

func TestCLIUpdateBackfillsKeysAndComments(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root, "--locale-format", "i18n", "--locale-layout", "bundle")
	cliRunOK(t, work, "", "--root", root, "add", "Deferred time", "--key", "temp.key", "--scope", "backend", "--no-prompt")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	v116EditManifestKey(t, manifestPath, "")

	// Check remains fail-closed on the stale generated outputs and does not
	// mutate the manifest.
	beforeCheck := cliRun(t, work, "", "--root", root, "check")
	if beforeCheck.Code == 0 {
		t.Fatalf("check unexpectedly passed before update: %s", beforeCheck.Stdout)
	}
	if got := cliManifestMessageFor(t, manifestPath, "Deferred time").Key; got != "" {
		t.Fatalf("check mutated manifest key to %q", got)
	}
	upd := cliRunOK(t, work, "", "--root", root, "update", "--quiet")
	if upd.Stderr != "" || strings.TrimSpace(upd.Stdout) == "" {
		t.Fatalf("update --quiet stdout=%q stderr=%q", upd.Stdout, upd.Stderr)
	}
	msg := cliManifestMessageFor(t, manifestPath, "Deferred time")
	if msg.Key != "default.deferred_time" {
		t.Fatalf("update backfilled key = %q, want default.deferred_time", msg.Key)
	}
	bundle := libReadFile(t, filepath.Join(root, "backend", "i18n", "locales", "all.i18n"))
	if !strings.Contains(bundle, `# ai18n key="default.deferred_time" scope="backend"`) {
		t.Fatalf("all.i18n missing backfilled backend metadata comment:\n%s", bundle)
	}
	check := cliRunOK(t, work, "", "--root", root, "check")
	if !strings.HasPrefix(check.Stdout, "ai18n: ok ") {
		t.Fatalf("check after update = %s", check.Stdout)
	}
}

func TestMetadataCommentsAllEntriesAllModes(t *testing.T) {
	_, m := v116NewI18nProject(t)
	report, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "Copied", Key: "views.changePassword.copied_8d525e5f", Scope: "frontend", Translations: map[string]string{"zh-CN": "已复制"}},
		{Source: "internal server error", Scope: "backend", Translations: map[string]string{"zh-CN": "内部服务器错误"}},
		{Source: "Status", Key: "a.status", Context: "tab badge", Namespace: "common", Scope: "frontend", Translations: map[string]string{"zh-CN": "状态"}},
		{Source: "Status", Key: "b.status", Context: "rule status", Namespace: "common", Scope: "frontend", Translations: map[string]string{"zh-CN": "规则状态"}},
	}, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatalf("AddBatch: %v", err)
	}
	if len(report.Items) != 4 {
		t.Fatalf("AddBatch items = %d", len(report.Items))
	}
	for _, item := range report.Items {
		if item.Key == "" {
			t.Fatalf("message %q missing auto-assigned key", item.Source)
		}
	}
	backendKey := ""
	for _, item := range report.Items {
		if item.Scope == "backend" {
			backendKey = item.Key
		}
	}
	if backendKey != "default.internal_server_error" {
		t.Fatalf("backend derived key = %q, want default.internal_server_error", backendKey)
	}
	m.GeneratorVersion = "test"

	for _, mode := range []string{"", "duplicates", "compact", "off", "all"} {
		t.Run("mode="+mode, func(t *testing.T) {
			m.MetadataComments = mode
			if _, err := m.Update(); err != nil {
				t.Fatalf("Update mode %q: %v", mode, err)
			}
			bundle := libReadFile(t, filepath.Join(m.Paths().Locales, "all.i18n"))
			switch mode {
			case "off":
				if strings.Contains(bundle, "# ai18n ") {
					t.Fatalf("mode off emitted metadata comments:\n%s", bundle)
				}
			case "all":
				for _, want := range []string{
					`# ai18n key: views.changePassword.copied_8d525e5f`,
					`# ai18n scope: frontend`,
					`# ai18n key: ` + backendKey,
					`# ai18n scope: backend`,
				} {
					if !strings.Contains(bundle, want) {
						t.Fatalf("mode all missing %q:\n%s", want, bundle)
					}
				}
			default:
				for _, want := range []string{
					`# ai18n key="views.changePassword.copied_8d525e5f" scope="frontend"`,
					`# ai18n key="` + backendKey + `" scope="backend"`,
					`# ai18n key="a.status" context="tab badge" namespace="common" scope="frontend"`,
					`# ai18n key="b.status" context="rule status" namespace="common" scope="frontend"`,
				} {
					if !strings.Contains(bundle, want) {
						t.Fatalf("mode %q missing comment %q:\n%s", mode, want, bundle)
					}
				}
				if got := countLinesWithPrefix(bundle, "# ai18n "); got != 4 {
					t.Fatalf("mode %q metadata comment lines = %d, want 4:\n%s", mode, got, bundle)
				}
			}
		})
	}
}

func TestShuffledConsistentOrderAcrossLocalesAndTargets(t *testing.T) {
	_, m := v116NewI18nProject(t)
	var inputs []ai18n.MessageInput
	for i := 1; i <= 12; i++ {
		inputs = append(inputs, ai18n.MessageInput{
			Source:       fmt.Sprintf("Message %02d", i),
			Key:          fmt.Sprintf("k.%02d", i),
			Scope:        "frontend",
			Translations: map[string]string{"zh-CN": fmt.Sprintf("消息 %02d", i)},
		})
	}
	report, err := m.AddBatch(inputs, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatalf("AddBatch: %v", err)
	}
	var tags []string
	for _, item := range report.Items {
		tags = append(tags, item.Tag)
	}
	expected := v115Shuffled(tags)
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}

	genKeys := func(locale string) ([]string, string) {
		t.Helper()
		out := "gen/locale-" + locale + ".json"
		path, err := m.Generate(ai18n.CodegenOptions{Language: "locale_json", Output: out, Locale: locale})
		if err != nil {
			t.Fatalf("Generate locale_json %s: %v", locale, err)
		}
		raw := libReadFile(t, path)
		return v115JSONObjectKeys(t, raw), raw
	}
	enKeys, enRaw := genKeys("en-US")
	zhKeys, zhRaw := genKeys("zh-CN")
	if strings.Join(enKeys, ",") != strings.Join(expected, ",") {
		t.Fatalf("en-US locale_json order = %v, want shuffled %v", enKeys, expected)
	}
	if strings.Join(zhKeys, ",") != strings.Join(expected, ",") {
		t.Fatalf("zh-CN locale_json order = %v, want same shuffled %v", zhKeys, expected)
	}
	lexSorted := append([]string(nil), expected...)
	sort.Strings(lexSorted)
	if strings.Join(enKeys, ",") == strings.Join(lexSorted, ",") {
		t.Fatalf("locale_json order accidentally lexicographic: %v", enKeys)
	}
	if strings.Join(enKeys, ",") == strings.Join(tags, ",") {
		t.Fatalf("locale_json order accidentally manifest/insertion order: %v", enKeys)
	}
	// Deterministic regeneration.
	againKeys, againRaw := genKeys("en-US")
	if strings.Join(againKeys, ",") != strings.Join(enKeys, ",") || againRaw != enRaw || zhRaw == "" {
		t.Fatalf("locale_json regeneration changed order/content")
	}

	// .i18n bundle shares the same deterministic shuffled tag order.
	bundle := libReadFile(t, filepath.Join(m.Paths().Locales, "all.i18n"))
	var bundleTags []string
	keyLine := regexp.MustCompile(`^"([^"]+)":$`)
	for _, line := range strings.Split(bundle, "\n") {
		if match := keyLine.FindStringSubmatch(line); match != nil {
			bundleTags = append(bundleTags, match[1])
		}
	}
	if strings.Join(bundleTags, ",") != strings.Join(expected, ",") {
		t.Fatalf(".i18n bundle order = %v, want shuffled %v", bundleTags, expected)
	}

	// Generic code targets use the same shuffled message order.
	targetPath, err := m.Generate(ai18n.CodegenOptions{Language: "typescript", Output: "gen/messages.ts"})
	if err != nil {
		t.Fatalf("Generate typescript: %v", err)
	}
	identPattern := regexp.MustCompile(`(?m)^export const EN_([A-Za-z0-9]+)_`)
	var targetTags []string
	for _, match := range identPattern.FindAllStringSubmatch(libReadFile(t, targetPath), -1) {
		targetTags = append(targetTags, match[1])
	}
	if strings.Join(targetTags, ",") != strings.Join(expected, ",") {
		t.Fatalf("typescript target order = %v, want shuffled %v", targetTags, expected)
	}
}

func TestMessageKeysEmptyListRejected(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		ext  string
		body string
	}{
		{
			name: "yaml-empty-list",
			ext:  ".yaml",
			body: "schema_version: 1\ngenerate:\n  - language: locale_json_keyed\n    output: out.json\n    message_keys: []\n",
		},
		{
			name: "json-empty-array",
			ext:  ".json",
			body: `{"schema_version":1,"generate":[{"language":"locale_json_keyed","output":"out.json","message_keys":[]}]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, tc.name+tc.ext)
			libWriteFile(t, path, tc.body)
			_, err := ai18n.LoadConfig(path)
			if err == nil || !strings.Contains(err.Error(), "message_keys must not be an empty list") {
				t.Fatalf("LoadConfig(%s) error = %v, want empty list rejection", tc.name, err)
			}
		})
	}

	acceptedYAML := filepath.Join(dir, "accepted.yaml")
	libWriteFile(t, acceptedYAML, "schema_version: 1\ngenerate:\n  - language: locale_json_keyed\n    output: a.json\n    message_keys: entry.*,core.save\n  - language: locale_json_keyed\n    output: b.json\n    message_keys:\n      - entry.*\n      - core.save\n")
	cfg, err := ai18n.LoadConfig(acceptedYAML)
	if err != nil {
		t.Fatalf("LoadConfig accepted YAML: %v", err)
	}
	if len(cfg.Generate) != 2 || string(cfg.Generate[0].MessageKeys) != "entry.*,core.save" || string(cfg.Generate[1].MessageKeys) != "entry.*,core.save" {
		t.Fatalf("loaded message_keys = %q / %q", cfg.Generate[0].MessageKeys, cfg.Generate[1].MessageKeys)
	}
}

func TestGeneratedCommentsRefreshAfterTranslationChanges(t *testing.T) {
	t.Run("SetTranslation and ImportTable refresh messages_gen", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Greeting", map[string]string{"zh-CN": "问候"})
		genPath := m.Paths().GoOutput
		if raw := libReadFile(t, genPath); !strings.Contains(raw, `zh-CN="问候"`) {
			t.Fatalf("initial messages_gen missing zh-CN translation:\n%s", raw)
		}
		if err := m.SetTranslation("zh-CN", "Greeting", "您好"); err != nil {
			t.Fatalf("SetTranslation: %v", err)
		}
		if raw := libReadFile(t, genPath); !strings.Contains(raw, `zh-CN="您好"`) || strings.Contains(raw, `zh-CN="问候"`) {
			t.Fatalf("SetTranslation did not refresh hover translations:\n%s", raw)
		}
		libCheckClean(t, m, "after SetTranslation")

		table := filepath.Join(root, "translations.csv")
		if _, err := m.ExportTable(table); err != nil {
			t.Fatalf("ExportTable: %v", err)
		}
		rows := libReadDelimited(t, table, ',')
		if len(rows) != 2 {
			t.Fatalf("exported rows = %v", rows)
		}
		zhCol := -1
		for i, h := range rows[0] {
			if h == "zh-CN" {
				zhCol = i
			}
		}
		if zhCol < 0 {
			t.Fatalf("exported table missing zh-CN column: %v", rows[0])
		}
		rows[1][zhCol] = "欢迎"
		libWriteCSV(t, table, ',', rows)
		report, err := m.ImportTable(table)
		if err != nil || report.Changed == 0 {
			t.Fatalf("ImportTable report=%+v err=%v", report, err)
		}
		if raw := libReadFile(t, genPath); !strings.Contains(raw, `zh-CN="欢迎"`) || !strings.Contains(raw, "EN_"+info.Tag+"_") {
			t.Fatalf("ImportTable did not refresh hover translations:\n%s", raw)
		}
		libCheckClean(t, m, "after ImportTable")
	})

	t.Run("NewLocale refreshes comments and avoids stale violations", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Welcome", map[string]string{"zh-CN": "欢迎"})
		if err := m.NewLocale("fr-FR"); err != nil {
			t.Fatalf("NewLocale: %v", err)
		}
		genPath := m.Paths().GoOutput
		if raw := libReadFile(t, genPath); !strings.Contains(raw, `fr-FR=""`) {
			t.Fatalf("NewLocale did not add fr-FR placeholder to hover translations:\n%s", raw)
		}
		check, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(check.Violations, "\n")
		if strings.Contains(joined, "messages_gen.go is stale") {
			t.Fatalf("NewLocale left messages_gen stale: %v", check.Violations)
		}
		if err := m.SetTranslation("fr-FR", "Welcome", "Bienvenue"); err != nil {
			t.Fatalf("SetTranslation fr-FR: %v", err)
		}
		if raw := libReadFile(t, genPath); !strings.Contains(raw, `fr-FR="Bienvenue"`) || !strings.Contains(raw, "EN_"+info.Tag+"_") {
			t.Fatalf("fr-FR translation not reflected in hover comments:\n%s", raw)
		}
		libCheckClean(t, m, "after NewLocale + translation")
	})

	t.Run("CLI set refreshes hover comments", func(t *testing.T) {
		work := t.TempDir()
		root := t.TempDir()
		cliInitProject(t, root)
		cliRunOK(t, work, "", "--root", root, "add", "Greeting", "--translation", "zh-CN=问候", "--no-prompt")
		genPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
		if raw := libReadFile(t, genPath); !strings.Contains(raw, `zh-CN="问候"`) {
			t.Fatalf("CLI add hover comment missing translation:\n%s", raw)
		}
		cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--source", "Greeting", "--text", "您好")
		if raw := libReadFile(t, genPath); !strings.Contains(raw, `zh-CN="您好"`) || strings.Contains(raw, `zh-CN="问候"`) {
			t.Fatalf("CLI set did not refresh hover comments:\n%s", raw)
		}
		check := cliRunOK(t, work, "", "--root", root, "check")
		if !strings.HasPrefix(check.Stdout, "ai18n: ok ") {
			t.Fatalf("check after CLI set = %s", check.Stdout)
		}
		if _, err := os.Stat(genPath); err != nil {
			t.Fatalf("messages_gen missing: %v", err)
		}
	})
}
