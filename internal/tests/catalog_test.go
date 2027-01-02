// Package tests contains black-box behavior tests for the ai18n catalog
// library (package ai18n). The suite imports only the exported API and
// exercises the files, generated Go sources, locale JSON catalogs, config
// files and translation tables that the public Manager, TagCodec, Config and
// helper types read and write. It deliberately avoids white-box access to
// unexported helpers so it verifies the contract callers and the CLI rely on.
package tests

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	ai18n "github.com/FachengG/ai18n"
)

const (
	libTestSeed     = "ai18n"
	libTagPrefix    = ""
	libBaseAlphabet = "3457DFHJPRTaefhjnrty"
)

// libTagCodec builds the deterministic tag codec for seed or fails the test.
func libTagCodec(t *testing.T, seed string) *ai18n.TagCodec {
	t.Helper()
	codec, err := ai18n.NewTagCodec(seed)
	if err != nil {
		t.Fatalf("NewTagCodec(%q): %v", seed, err)
	}
	return codec
}

// libWriteFile writes content, creating parent directories as needed.
func libWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// libReadFile reads path or fails the test.
func libReadFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(raw)
}

// libWriteManifest serializes a Manifest with MarshalManifestJSON.
func libWriteManifest(t *testing.T, path string, doc ai18n.Manifest) {
	t.Helper()
	raw, err := ai18n.MarshalManifestJSON(doc)
	if err != nil {
		t.Fatalf("MarshalManifestJSON: %v", err)
	}
	libWriteFile(t, path, string(raw))
}

// libReadManifest parses a manifest file written in JSON.
func libReadManifest(t *testing.T, path string) ai18n.Manifest {
	t.Helper()
	var doc ai18n.Manifest
	if err := json.Unmarshal([]byte(libReadFile(t, path)), &doc); err != nil {
		t.Fatalf("parse manifest %s: %v", path, err)
	}
	return doc
}

// libWriteLocale writes a locale JSON map with a trailing newline.
func libWriteLocale(t *testing.T, path string, values map[string]string) {
	t.Helper()
	if values == nil {
		values = map[string]string{}
	}
	raw, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		t.Fatalf("marshal locale %s: %v", path, err)
	}
	libWriteFile(t, path, string(append(raw, '\n')))
}

// libReadLocale parses a locale JSON map.
func libReadLocale(t *testing.T, path string) map[string]string {
	t.Helper()
	values := map[string]string{}
	if err := json.Unmarshal([]byte(libReadFile(t, path)), &values); err != nil {
		t.Fatalf("parse locale %s: %v", path, err)
	}
	return values
}

// libBaseManifest creates a valid empty manifest for sourceLocale with the
// committed prefix/length and the default test seed.
func libBaseManifest(sourceLocale string) ai18n.Manifest {
	return ai18n.Manifest{
		SchemaVersion: 1,
		Seed:          libTestSeed,
		SourceLocale:  sourceLocale,
		TagPrefix:     libTagPrefix,
		TagLength:     4,
		Messages:      []ai18n.ManifestMessage{},
	}
}

// libNewRoot creates the conventional catalog layout with an en-US primary
// locale and an existing empty zh-CN additional locale.
func libNewRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	if err := os.MkdirAll(localesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	libWriteManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"), libBaseManifest("en-US"))
	for _, locale := range []string{"en-US", "zh-CN"} {
		libWriteLocale(t, filepath.Join(localesDir, locale+".json"), map[string]string{})
	}
	return root
}

// libAddOK calls Add and fails on error, returning the generated info.
func libAddOK(t *testing.T, m *ai18n.Manager, source string, translations map[string]string) ai18n.MessageInfo {
	t.Helper()
	info, err := m.Add(source, translations)
	if err != nil {
		t.Fatalf("Add(%q): %v", source, err)
	}
	return info
}

// libCheckClean asserts Check succeeds with zero violations.
func libCheckClean(t *testing.T, m *ai18n.Manager, label string) ai18n.CheckReport {
	t.Helper()
	report, err := m.Check()
	if err != nil {
		t.Fatalf("%s: Check: %v", label, err)
	}
	if len(report.Violations) != 0 {
		t.Fatalf("%s: expected clean check, got violations %v", label, report.Violations)
	}
	return report
}

// libErrContains asserts err is non-nil and contains want.
func libErrContains(t *testing.T, err error, want, label string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected error containing %q, got nil", label, want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("%s: error = %v, want substring %q", label, err, want)
	}
}

// libContains asserts text contains want.
func libContains(t *testing.T, text, want, label string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Fatalf("%s: missing %q in:\n%s", label, want, text)
	}
}

// libNotContains asserts text does not contain unwanted.
func libNotContains(t *testing.T, text, unwanted, label string) {
	t.Helper()
	if strings.Contains(text, unwanted) {
		t.Fatalf("%s: unexpected %q in:\n%s", label, unwanted, text)
	}
}

// libViolationsContains asserts the joined Check violations contain want.
func libViolationsContains(t *testing.T, report ai18n.CheckReport, want, label string) {
	t.Helper()
	joined := strings.Join(report.Violations, "\n")
	if !strings.Contains(joined, want) {
		t.Fatalf("%s: violations %v do not contain %q", label, report.Violations, want)
	}
}

// libWriteCSV writes rows using the given delimiter.
func libWriteCSV(t *testing.T, path string, comma rune, rows [][]string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.Comma = comma
	if err := w.WriteAll(rows); err != nil {
		t.Fatalf("write CSV %s: %v", path, err)
	}
	libWriteFile(t, path, buf.String())
}

// libWriteGo writes a Go source file under root at rel.
func libWriteGo(t *testing.T, root, rel, content string) {
	t.Helper()
	libWriteFile(t, filepath.Join(root, filepath.FromSlash(rel)), content)
}

// libReadDelimited parses a CSV or TSV file.
func libReadDelimited(t *testing.T, path string, comma rune) [][]string {
	t.Helper()
	r := csv.NewReader(strings.NewReader(libReadFile(t, path)))
	r.Comma = comma
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("parse delimited %s: %v", path, err)
	}
	return rows
}

// libTableCatalog builds a clean three-message catalog with en-US, zh-CN and
// fr-FR translations for table and codegen tests.
func libTableCatalog(t *testing.T) *ai18n.Manager {
	t.Helper()
	root := libNewRoot(t)
	m := ai18n.New(root)
	libAddOK(t, m, "Hello, {name}", map[string]string{"zh-CN": "你好，{name}"})
	libAddOK(t, m, "Second message", map[string]string{"zh-CN": "第二条"})
	libAddOK(t, m, "Hello %s", map[string]string{"zh-CN": "你好 %s"})
	if err := m.NewLocale("fr-FR"); err != nil {
		t.Fatal(err)
	}
	for _, kv := range [][3]string{
		{"fr-FR", "Hello, {name}", "Bonjour, {name}"},
		{"fr-FR", "Second message", "Deuxième message"},
		{"fr-FR", "Hello %s", "Bonjour %s"},
	} {
		if err := m.SetTranslation(kv[0], kv[1], kv[2]); err != nil {
			t.Fatal(err)
		}
	}
	libCheckClean(t, m, "table fixture")
	return m
}

func TestCatalogTagCodecFixturesAndBoundaries(t *testing.T) {
	t.Run("default seed fixtures", func(t *testing.T) {
		codec := libTagCodec(t, libTestSeed)
		if codec.Seed() != libTestSeed {
			t.Fatalf("Seed() = %q, want %q", codec.Seed(), libTestSeed)
		}
		if got := codec.Alphabet(); got != "5DP7fe4JRTFyn3trHajh" {
			t.Fatalf("default alphabet = %q, want 5DP7fe4JRTFyn3trHajh", got)
		}
		if codec.TotalSlots() != 4311578947360000 {
			t.Fatalf("TotalSlots() = %d, want 4311578947360000", codec.TotalSlots())
		}
		fixtures := []struct {
			slot   int64
			tag    string
			length int
		}{
			{1, "DrFj", 4},
			{2, "JF34", 4},
			{3, "JehP", 4},
			{4, "eH3P", 4},
			{5, "r7nj", 4},
			{10, "rjjj", 4},
			{12345, "R3rR", 4},
			{100000, "rP3D", 4},
			{160000, "Pnry", 4},
			{160001, "DrjFj", 5},
			{3360000, "Pnnry", 5},
			{3360001, "PDrnFj", 6},
			{codec.TotalSlots(), "eDHPPn335jry", 12},
		}
		seenTags := map[string]bool{}
		for _, tc := range fixtures {
			tag := codec.TagForSlot(tc.slot)
			if tag != tc.tag {
				t.Fatalf("slot %d tag = %q, want %q", tc.slot, tag, tc.tag)
			}
			code := strings.TrimPrefix(tag, libTagPrefix)
			if !strings.HasPrefix(tag, libTagPrefix) || len(code) != tc.length {
				t.Fatalf("slot %d tag %q code length = %d, want %d", tc.slot, tag, len(code), tc.length)
			}
			back, ok := codec.SlotForTag(tag)
			if !ok || back != tc.slot {
				t.Fatalf("slot %d tag %q round-tripped to slot=%d ok=%v", tc.slot, tag, back, ok)
			}
			if seenTags[tag] {
				t.Fatalf("duplicate tag fixture %q", tag)
			}
			seenTags[tag] = true
		}
		// Width boundaries: 4-char capacity is 20^4 = 160000, 5-char capacity
		// adds 20^5, so 5-char tags run through slot 3360000 and 6-char start
		// at 3360001.
		for _, tc := range []struct {
			slot int64
			want int
		}{{160000, 4}, {160001, 5}, {3360000, 5}, {3360001, 6}} {
			code := strings.TrimPrefix(codec.TagForSlot(tc.slot), libTagPrefix)
			if len(code) != tc.want {
				t.Fatalf("slot %d code = %q len=%d, want len %d", tc.slot, code, len(code), tc.want)
			}
		}
	})

	t.Run("alphabet fixtures for multiple seeds", func(t *testing.T) {
		cases := []struct {
			seed     string
			alphabet string
			slot1    string
			slot2    string
			last     string
		}{
			{"ai18n", "5DP7fe4JRTFyn3trHajh", "DrFj", "JF34", "eDHPPn335jry"},
			{"my-custom-seed", "tTe3DRfa7PrJn4H5hFjy", "ty7J", "TtD4", "thrn3jPrnayh"},
			{"ai18n421086", "rnDta437hRTeFJPjHfy5", "5rJR", "aaTh", "tfhHyJFah3n5"},
			{"ai18n-0123456789abcdef", "t54r7yPeaHRJhnFfD3Tj", "357n", "3nyF", "h7FyHPn73D7H"},
		}
		for _, tc := range cases {
			codec := libTagCodec(t, tc.seed)
			if codec.Seed() != tc.seed {
				t.Fatalf("Seed() = %q, want %q", codec.Seed(), tc.seed)
			}
			alphabet := codec.Alphabet()
			if alphabet != tc.alphabet {
				t.Fatalf("seed %q alphabet = %q, want %q", tc.seed, alphabet, tc.alphabet)
			}
			if again := libTagCodec(t, tc.seed).Alphabet(); again != alphabet {
				t.Fatalf("seed %q alphabet not deterministic: %q vs %q", tc.seed, again, alphabet)
			}
			if len(alphabet) != len(libBaseAlphabet) {
				t.Fatalf("seed %q alphabet length = %d, want %d", tc.seed, len(alphabet), len(libBaseAlphabet))
			}
			seen := map[rune]bool{}
			for _, ch := range alphabet {
				if seen[ch] || !strings.ContainsRune(libBaseAlphabet, ch) {
					t.Fatalf("seed %q alphabet %q has invalid or duplicate %q", tc.seed, alphabet, ch)
				}
				seen[ch] = true
			}
			if len(seen) != len(libBaseAlphabet) {
				t.Fatalf("seed %q alphabet must permute the base alphabet: %q", tc.seed, alphabet)
			}
			if got := codec.TagForSlot(1); got != tc.slot1 {
				t.Fatalf("seed %q slot 1 = %q, want %q", tc.seed, got, tc.slot1)
			}
			if got := codec.TagForSlot(2); got != tc.slot2 {
				t.Fatalf("seed %q slot 2 = %q, want %q", tc.seed, got, tc.slot2)
			}
			if got := codec.TagForSlot(codec.TotalSlots()); got != tc.last {
				t.Fatalf("seed %q last tag = %q, want %q", tc.seed, got, tc.last)
			}
			if codec.TotalSlots() != 4311578947360000 {
				t.Fatalf("seed %q TotalSlots = %d, want 4311578947360000", tc.seed, codec.TotalSlots())
			}
			if slot, ok := codec.SlotForTag(tc.last); !ok || slot != codec.TotalSlots() {
				t.Fatalf("seed %q last tag round-trip = slot %d ok=%v", tc.seed, slot, ok)
			}
		}
		// Different seeds produce different tags for the same slot and treat
		// old tags as a different slot namespace.
		other := libTagCodec(t, "ai18n421086")
		if slot, ok := other.SlotForTag("DrFj"); !ok || slot == 1 {
			t.Fatalf("DrFj under a changed seed decoded to slot=%d ok=%v, want different slot", slot, ok)
		}
	})

	t.Run("out of range and malformed tags", func(t *testing.T) {
		codec := libTagCodec(t, libTestSeed)
		for _, slot := range []int64{0, -1, codec.TotalSlots() + 1, codec.TotalSlots() * 2, int64(1) << 62} {
			if got := codec.TagForSlot(slot); got != "" {
				t.Fatalf("TagForSlot(%d) = %q, want empty", slot, got)
			}
		}
		badTags := []string{
			"",
			"m_",
			"DrF",
			"x_DrFj",
			"M_DrFj",
			"DrFj ",
			"0000",
			"m_6eS",
			"B234",
			"m_2345z",
			"drfj",
			"m_" + strings.Repeat("5", 13),
		}
		for _, tag := range badTags {
			if slot, ok := codec.SlotForTag(tag); ok {
				t.Fatalf("SlotForTag(%q) = %d ok=true, want rejection", tag, slot)
			}
		}
		for _, seed := range []string{"", "   ", "\t\n", " seed with spaces "} {
			if _, err := ai18n.NewTagCodec(seed); err == nil {
				t.Fatalf("NewTagCodec(%q) must fail", seed)
			}
		}
		for _, seed := range []string{"x", "my-custom-seed", "中文", "seed with spaces"} {
			codec, err := ai18n.NewTagCodec(seed)
			if err != nil {
				t.Fatalf("NewTagCodec(%q): %v", seed, err)
			}
			if codec.Seed() != seed {
				t.Fatalf("NewTagCodec(%q).Seed() = %q", seed, codec.Seed())
			}
		}
	})

	t.Run("add allocates sequential slots", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		sources := []string{"One", "Two", "Three", "Four", "Five"}
		wantTags := []string{"DrFj", "JF34", "JehP", "eH3P", "r7nj"}
		wantVars := []string{
			"EN_DrFj_one",
			"EN_JF34_two",
			"EN_JehP_three",
			"EN_eH3P_four",
			"EN_r7nj_five",
		}
		codec := libTagCodec(t, libTestSeed)
		for i, source := range sources {
			info := libAddOK(t, m, source, map[string]string{"zh-CN": "译" + source})
			if info.Tag != wantTags[i] || info.VarName != wantVars[i] || info.Existed || info.Source != source {
				t.Fatalf("Add(%q) = %+v, want tag %s var %s", source, info, wantTags[i], wantVars[i])
			}
			slot, ok := codec.SlotForTag(info.Tag)
			if !ok || slot != int64(i+1) {
				t.Fatalf("tag %q slot = %d ok=%v, want %d", info.Tag, slot, ok, i+1)
			}
		}
		// Idempotent Add must not consume another slot.
		again := libAddOK(t, m, "One", nil)
		if !again.Existed || again.Tag != "DrFj" {
			t.Fatalf("re-Add returned %+v", again)
		}
		doc := libReadManifest(t, m.Paths().Manifest)
		if len(doc.Messages) != 5 {
			t.Fatalf("manifest messages = %d, want 5", len(doc.Messages))
		}
		next := libAddOK(t, m, "Six", map[string]string{"zh-CN": "译Six"})
		if next.Existed || next.Tag == "" || next.Tag == "DrFj" {
			t.Fatalf("sixth message info = %+v, want a new non-empty tag", next)
		}
		slot, ok := codec.SlotForTag(next.Tag)
		if !ok || slot != 6 {
			t.Fatalf("sixth tag %q decoded to slot=%d ok=%v, want 6", next.Tag, slot, ok)
		}
	})

	t.Run("seed change keeps tag namespace separate", func(t *testing.T) {
		if got := libTagCodec(t, "my-custom-seed").TagForSlot(160000); got != "3jyh" {
			t.Fatalf("my-custom-seed slot 160000 = %q, want 3jyh", got)
		}
		if got := libTagCodec(t, "my-custom-seed").TagForSlot(160001); got != "tyf7J" {
			t.Fatalf("my-custom-seed slot 160001 = %q, want tyf7J", got)
		}
		if got := libTagCodec(t, "my-custom-seed").TagForSlot(3360001); got != "Pty37J" {
			t.Fatalf("my-custom-seed slot 3360001 = %q, want Pty37J", got)
		}
	})
}

func TestCatalogInitAndSeeds(t *testing.T) {
	t.Run("primary locale is required", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if got := m.ResolveSourceLocale(); got != "" {
			t.Fatalf("ResolveSourceLocale on uninitialized root = %q, want empty", got)
		}
		defaults := m.Paths()
		if defaults.Manifest != filepath.Join(root, "backend", "i18n", "manifest.json") ||
			defaults.Locales != filepath.Join(root, "backend", "i18n", "locales") ||
			defaults.GoOutput != filepath.Join(root, "backend", "i18n", "messages_gen.go") {
			t.Fatalf("unexpected default paths %+v", defaults)
		}
		for _, locale := range []string{"", "   "} {
			_, err := m.Init(locale)
			libErrContains(t, err, "primary locale is required", "Init("+locale+")")
			_, err = m.InitWithSeed(locale, libTestSeed)
			libErrContains(t, err, "primary locale is required", "InitWithSeed("+locale+")")
			if _, statErr := os.Stat(defaults.Manifest); !os.IsNotExist(statErr) {
				t.Fatalf("failed Init(%q) created manifest: %v", locale, statErr)
			}
		}
	})

	t.Run("invalid locale and seed rejected before creating files", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		for _, locale := range []string{"not a locale", "e", "en-", "-US", "en_US", "abcd-US", "en--US", "en-US-", "abcdefghijklm", "12ab"} {
			_, err := m.InitWithSeed(locale, libTestSeed)
			libErrContains(t, err, "invalid locale tag", "InitWithSeed locale "+locale)
			if _, statErr := os.Stat(m.Paths().Manifest); !os.IsNotExist(statErr) {
				t.Fatalf("invalid locale %q created manifest: %v", locale, statErr)
			}
		}
		for _, seed := range []string{"", "   ", "\t\n"} {
			_, err := m.InitWithSeed("en-US", seed)
			libErrContains(t, err, "invalid catalog seed", "InitWithSeed seed "+seed)
			if _, statErr := os.Stat(m.Paths().Manifest); !os.IsNotExist(statErr) {
				t.Fatalf("invalid seed %q created manifest: %v", seed, statErr)
			}
		}
	})

	t.Run("existing manifest is not overwritten", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		before := libReadFile(t, m.Paths().Manifest)
		_, err := m.Init("fr-FR")
		libErrContains(t, err, "manifest already exists", "second Init")
		_, err = m.InitWithSeed("en-US", libTestSeed)
		libErrContains(t, err, "manifest already exists", "second InitWithSeed")
		if after := libReadFile(t, m.Paths().Manifest); after != before {
			t.Fatalf("failed Init changed manifest:\nbefore:\n%s\nafter:\n%s", before, after)
		}
		if _, err := os.Stat(filepath.Join(m.Paths().Locales, "fr-FR.json")); !os.IsNotExist(err) {
			t.Fatalf("failed Init created fr-FR locale: %v", err)
		}
	})

	t.Run("default seed fixtures and fresh Init Check", func(t *testing.T) {
		if ai18n.DefaultSeed != libTestSeed {
			t.Fatalf("DefaultSeed = %q, want %q", ai18n.DefaultSeed, libTestSeed)
		}
		root := t.TempDir()
		m := ai18n.New(root)
		path, err := m.Init("ja-JP")
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(root, "backend", "i18n", "manifest.json"); path != want {
			t.Fatalf("Init returned manifest path %q, want %q", path, want)
		}
		doc := libReadManifest(t, path)
		if doc.SchemaVersion != 1 || doc.Seed != ai18n.DefaultSeed || doc.SourceLocale != "ja-JP" ||
			doc.TagPrefix != libTagPrefix || doc.TagLength != 4 || len(doc.Messages) != 0 {
			t.Fatalf("unexpected initialized manifest %+v", doc)
		}
		if got := m.ResolveSourceLocale(); got != "ja-JP" {
			t.Fatalf("ResolveSourceLocale = %q, want ja-JP", got)
		}
		if _, err := os.Stat(filepath.Join(m.Paths().Locales, "ja-JP.json")); err != nil {
			t.Fatalf("primary locale file missing: %v", err)
		}
		// Init generates the empty messages_gen.go so init -> check is green.
		if _, err := os.Stat(m.Paths().GoOutput); err != nil {
			t.Fatalf("Init did not generate empty messages_gen.go: %v", err)
		}
		report, err := m.Check()
		if err != nil {
			t.Fatalf("Check after Init: %v", err)
		}
		libCheckClean(t, m, "fresh Init")
		if report.Messages != 0 || report.Vars != 0 {
			t.Fatalf("fresh Init report = %+v", report)
		}
		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update after Init: %v", err)
		}
		if update.Messages != 0 || update.Usages != 0 || update.Vars != 0 || len(update.Added) != 0 {
			t.Fatalf("unexpected Update report after Init: %+v", update)
		}
		libCheckClean(t, m, "after Update")
		info := libAddOK(t, m, "こんにちは", nil)
		if info.Tag != "DrFj" || info.VarName != "JP_DrFj_こんにちは" || info.Key != "default.konnichiha" || info.Existed {
			t.Fatalf("unexpected Japanese primary info %+v", info)
		}
		libCheckClean(t, m, "after Japanese Add")
		second := libAddOK(t, m, "さようなら", nil)
		if second.Tag != "JF34" || second.VarName != "JP_JF34_さようなら" {
			t.Fatalf("unexpected second Japanese info %+v", second)
		}
		libCheckClean(t, m, "after second Japanese Add")
	})

	t.Run("InitWithSeed stores trimmed custom seed", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", "  my-custom-seed  "); err != nil {
			t.Fatal(err)
		}
		doc := libReadManifest(t, m.Paths().Manifest)
		if doc.Seed != "my-custom-seed" {
			t.Fatalf("manifest seed = %q, want trimmed my-custom-seed", doc.Seed)
		}
		info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		if info.Tag != "ty7J" || info.VarName != "EN_ty7J_hello" {
			t.Fatalf("custom seed info = %+v, want ty7J / EN_ty7J_hello", info)
		}
		libCheckClean(t, m, "custom seed")

		root2 := t.TempDir()
		m2 := ai18n.New(root2)
		if _, err := m2.InitWithSeed("en-US", "ai18n421086"); err != nil {
			t.Fatal(err)
		}
		info2 := libAddOK(t, m2, "Hello", nil)
		if info2.Tag != "5rJR" || info2.VarName != "EN_5rJR_hello" {
			t.Fatalf("ai18n421086 info = %+v", info2)
		}
	})

	t.Run("seed change invalidates manifest", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		if info.Tag != "DrFj" {
			t.Fatalf("tag = %q", info.Tag)
		}
		libCheckClean(t, m, "before seed change")
		doc := libReadManifest(t, m.Paths().Manifest)
		doc.Seed = "ai18n421086"
		libWriteManifest(t, m.Paths().Manifest, doc)
		report, err := m.Check()
		if err != nil {
			t.Fatalf("Check after seed change: %v", err)
		}
		joined := strings.Join(report.Violations, "\n")
		for _, want := range []string{"seed", "sequential slot", "ai18n421086", "DrFj"} {
			if !strings.Contains(joined, want) {
				t.Fatalf("seed-change violations missing %q: %v", want, report.Violations)
			}
		}
		_, err = m.Add("Another", nil)
		libErrContains(t, err, "invalid existing manifest", "Add after seed change")
		_, err = m.Update()
		libErrContains(t, err, "invalid existing manifest", "Update after seed change")
		_, err = m.Generate(ai18n.CodegenOptions{Language: "go", Output: "gen/messages.go"})
		libErrContains(t, err, "invalid manifest", "Generate after seed change")
		changed := libTagCodec(t, "ai18n421086")
		if slot, ok := changed.SlotForTag("DrFj"); !ok || slot != 55329 {
			t.Fatalf("DrFj under ai18n421086 decoded to slot=%d ok=%v, want 55329", slot, ok)
		}
	})

	t.Run("manifest seed missing or blank is rejected", func(t *testing.T) {
		for _, seed := range []string{"", "   "} {
			root := t.TempDir()
			localesDir := filepath.Join(root, "backend", "i18n", "locales")
			if err := os.MkdirAll(localesDir, 0o755); err != nil {
				t.Fatal(err)
			}
			libWriteLocale(t, filepath.Join(localesDir, "en-US.json"), map[string]string{})
			doc := libBaseManifest("en-US")
			doc.Seed = seed
			m := ai18n.New(root)
			m.GoOutput = "none"
			libWriteManifest(t, m.Paths().Manifest, doc)
			report, err := m.Check()
			if err != nil {
				t.Fatalf("Check with seed %q: %v", seed, err)
			}
			libViolationsContains(t, report, "manifest seed is required", "seed "+seed)
			_, err = m.Add("Hello", nil)
			libErrContains(t, err, "invalid existing manifest", "Add with seed "+seed)
			_, err = m.Update()
			libErrContains(t, err, "invalid existing manifest", "Update with seed "+seed)
		}
	})

	t.Run("RandomSeed format randomness and usability", func(t *testing.T) {
		seen := map[string]bool{}
		for i := 0; i < 12; i++ {
			seed, err := ai18n.RandomSeed()
			if err != nil {
				t.Fatalf("RandomSeed: %v", err)
			}
			if len(seed) != 32 {
				t.Fatalf("RandomSeed = %q, want 32 lowercase hex chars", seed)
			}
			if _, err := hex.DecodeString(seed); err != nil {
				t.Fatalf("RandomSeed %q is not hex: %v", seed, err)
			}
			if strings.ToLower(seed) != seed {
				t.Fatalf("RandomSeed %q has non-lowercase hex characters", seed)
			}
			if seen[seed] {
				t.Fatalf("RandomSeed returned duplicate %q", seed)
			}
			seen[seed] = true
			codec := libTagCodec(t, seed)
			if codec.Seed() != seed {
				t.Fatalf("codec seed = %q, want %q", codec.Seed(), seed)
			}
			if codec.TagForSlot(1) != libTagCodec(t, seed).TagForSlot(1) || codec.Alphabet() != libTagCodec(t, seed).Alphabet() {
				t.Fatalf("RandomSeed %q tags/alphabet are not deterministic", seed)
			}
		}
	})

	t.Run("ResolveSourceLocale precedence and missing catalog", func(t *testing.T) {
		root := t.TempDir()
		if got := ai18n.New(root).ResolveSourceLocale(); got != "" {
			t.Fatalf("missing manifest ResolveSourceLocale = %q, want empty", got)
		}
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("ja-JP", libTestSeed); err != nil {
			t.Fatal(err)
		}
		if got := ai18n.New(root).ResolveSourceLocale(); got != "ja-JP" {
			t.Fatalf("ResolveSourceLocale from manifest = %q, want ja-JP", got)
		}
		override := ai18n.New(root)
		override.SourceLocale = "fr-FR"
		if got := override.ResolveSourceLocale(); got != "fr-FR" {
			t.Fatalf("ResolveSourceLocale override = %q, want fr-FR", got)
		}
		custom := ai18n.New(root)
		custom.ManifestFile = "missing.json"
		if got := custom.ResolveSourceLocale(); got != "" {
			t.Fatalf("ResolveSourceLocale missing custom manifest = %q, want empty", got)
		}
		libWriteFile(t, filepath.Join(root, "broken.json"), "{broken")
		broken := ai18n.New(root)
		broken.ManifestFile = "broken.json"
		if got := broken.ResolveSourceLocale(); got != "" {
			t.Fatalf("ResolveSourceLocale invalid manifest = %q, want empty", got)
		}
		if got := ai18n.New("").Root; got != "." {
			t.Fatalf("New(\"\").Root = %q, want .", got)
		}
		if got := ai18n.New("   ").Root; got != "." {
			t.Fatalf("New(blank).Root = %q, want .", got)
		}
		if got := ai18n.New(root).Root; got != root {
			t.Fatalf("New(root).Root = %q, want %q", got, root)
		}
	})
}

func TestCatalogInitCustomPathsAndGoOutputDisabled(t *testing.T) {
	t.Run("custom relative paths", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		m.ManifestFile = "catalog/manifest.json"
		m.LocalesPath = "catalog/locales"
		m.GoOutput = "catalog/messages_gen.go"
		path, err := m.InitWithSeed("zh-CN", libTestSeed)
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(root, "catalog", "manifest.json"); path != want {
			t.Fatalf("InitWithSeed returned %q, want %q", path, want)
		}
		paths := m.Paths()
		if paths.Manifest != path ||
			paths.Locales != filepath.Join(root, "catalog", "locales") ||
			paths.GoOutput != filepath.Join(root, "catalog", "messages_gen.go") {
			t.Fatalf("unexpected custom paths %+v", paths)
		}
		if _, err := os.Stat(filepath.Join(root, "catalog", "locales", "zh-CN.json")); err != nil {
			t.Fatalf("custom primary locale missing: %v", err)
		}
		info := libAddOK(t, m, "保存成功", map[string]string{"en-US": "Saved successfully"})
		if info.Tag != "DrFj" || info.VarName != "CN_DrFj_保存成功" {
			t.Fatalf("unexpected Add info %+v", info)
		}
		if _, err := os.Stat(filepath.Join(root, "catalog", "locales", "en-US.json")); err != nil {
			t.Fatalf("custom additional locale missing: %v", err)
		}
		libContains(t, libReadFile(t, paths.GoOutput), `CN_DrFj_保存成功 = MessageKey{source: "保存成功", tag: "DrFj"}`, "custom Go output")
		libCheckClean(t, m, "custom relative paths")

		resolved := ai18n.New(root)
		resolved.ManifestFile = "catalog/manifest.json"
		if got := resolved.ResolveSourceLocale(); got != "zh-CN" {
			t.Fatalf("ResolveSourceLocale from custom manifest = %q, want zh-CN", got)
		}
	})

	t.Run("custom absolute paths", func(t *testing.T) {
		root := t.TempDir()
		store := t.TempDir()
		m := ai18n.New(root)
		m.ManifestFile = filepath.Join(store, "abs", "manifest.json")
		m.LocalesPath = filepath.Join(store, "abs", "locales")
		m.GoOutput = filepath.Join(store, "abs", "gen", "messages_gen.go")
		if _, err := m.InitWithSeed("fr-FR", libTestSeed); err != nil {
			t.Fatal(err)
		}
		paths := m.Paths()
		if paths.Manifest != m.ManifestFile || paths.Locales != m.LocalesPath || paths.GoOutput != m.GoOutput {
			t.Fatalf("unexpected absolute paths %+v", paths)
		}
		info := libAddOK(t, m, "Bonjour", nil)
		if info.Tag != "DrFj" || info.VarName != "FR_DrFj_bonjour" {
			t.Fatalf("unexpected info %+v", info)
		}
		libContains(t, libReadFile(t, paths.GoOutput), `FR_DrFj_bonjour = MessageKey{source: "Bonjour", tag: "DrFj"}`, "absolute Go output")
		if _, err := os.Stat(filepath.Join(m.LocalesPath, "fr-FR.json")); err != nil {
			t.Fatalf("absolute locale file missing: %v", err)
		}
		libCheckClean(t, m, "absolute paths")
	})

	t.Run("GoOutput none and dash disable generation", func(t *testing.T) {
		for _, disabled := range []string{"none", "-", "NONE", " - ", "None", "\t-\n"} {
			root := t.TempDir()
			m := ai18n.New(root)
			m.GoOutput = disabled
			if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
				t.Fatalf("InitWithSeed GoOutput=%q: %v", disabled, err)
			}
			if got := m.Paths().GoOutput; got != "" {
				t.Fatalf("GoOutput=%q resolved to %q, want empty", disabled, got)
			}
			info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
			if info.Tag != "DrFj" {
				t.Fatalf("unexpected tag %q", info.Tag)
			}
			if _, err := os.Stat(filepath.Join(root, "backend", "i18n", "messages_gen.go")); !os.IsNotExist(err) {
				t.Fatalf("GoOutput=%q created default messages_gen.go: %v", disabled, err)
			}
			libCheckClean(t, m, "GoOutput "+disabled)
			all, err := m.GenerateAll()
			if err != nil {
				t.Fatalf("GenerateAll with GoOutput=%q: %v", disabled, err)
			}
			if len(all) != 0 {
				t.Fatalf("GenerateAll with GoOutput=%q returned %v, want empty", disabled, all)
			}
		}
	})

	t.Run("custom GoOutput still writes MessageKey file", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		m.GoOutput = filepath.Join(root, "generated", "keys.go")
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		libAddOK(t, m, "Hello", nil)
		raw := libReadFile(t, m.Paths().GoOutput)
		libContains(t, raw, "// Code generated by ai18n. DO NOT EDIT.", "custom keys header")
		libContains(t, raw, `EN_DrFj_hello = MessageKey{source: "Hello", tag: "DrFj"}`, "custom keys var")
	})
}

func TestCatalogConfigJSONYAMLAndDiscovery(t *testing.T) {
	t.Run("JSON save load round trip and validation", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, ai18n.ConfigFile)
		if ai18n.ConfigFile != ".ai18n.json" {
			t.Fatalf("ConfigFile = %q, want .ai18n.json", ai18n.ConfigFile)
		}
		cfg := ai18n.Config{
			SchemaVersion: 1,
			SourceLocale:  "ja-JP",
			Manifest:      "i18n/manifest.json",
			Locales:       "i18n/locales",
			GoOutput:      "none",
			GoSourceDirs:  []string{"internal", "pkg/web"},
			Generate: []ai18n.CodegenTarget{
				{Language: "react", Output: "web/src/i18n/messages.ts"},
				{Language: "vue", Output: "admin/src/i18n/messages.ts", Package: "ignored", Class: "Ignored"},
			},
		}
		if err := ai18n.SaveConfig(path, cfg); err != nil {
			t.Fatalf("SaveConfig JSON: %v", err)
		}
		raw := libReadFile(t, path)
		if !strings.HasPrefix(raw, "{") || !strings.HasSuffix(raw, "\n") {
			t.Fatalf("JSON config must be object with trailing newline:\n%s", raw)
		}
		for _, want := range []string{
			`"schema_version": 1`,
			`"source_locale": "ja-JP"`,
			`"manifest": "i18n/manifest.json"`,
			`"locales": "i18n/locales"`,
			`"go_output": "none"`,
			`"go_source_dirs": [`,
			`"language": "react"`,
			`"output": "web/src/i18n/messages.ts"`,
			`"package": "ignored"`,
			`"class": "Ignored"`,
		} {
			libContains(t, raw, want, "saved JSON config")
		}
		loaded, err := ai18n.LoadConfig(path)
		if err != nil {
			t.Fatalf("LoadConfig JSON: %v", err)
		}
		if !reflect.DeepEqual(loaded, cfg) {
			t.Fatalf("JSON round-trip mismatch:\ngot  %+v\nwant %+v", loaded, cfg)
		}

		zeroPath := filepath.Join(root, "nested", "zero.json")
		if err := ai18n.SaveConfig(zeroPath, ai18n.Config{SourceLocale: "en-US"}); err != nil {
			t.Fatalf("SaveConfig with zero schema: %v", err)
		}
		zeroLoaded, err := ai18n.LoadConfig(zeroPath)
		if err != nil {
			t.Fatalf("LoadConfig zero schema: %v", err)
		}
		if zeroLoaded.SchemaVersion != 1 || zeroLoaded.SourceLocale != "en-US" {
			t.Fatalf("SaveConfig must default schema_version to 1, got %+v", zeroLoaded)
		}

		invalidConfigs := []struct {
			name string
			cfg  ai18n.Config
		}{
			{"schema 2", ai18n.Config{SchemaVersion: 2}},
			{"invalid source locale", ai18n.Config{SchemaVersion: 1, SourceLocale: "not a locale"}},
			{"blank dir", ai18n.Config{SchemaVersion: 1, GoSourceDirs: []string{""}}},
			{"whitespace dir", ai18n.Config{SchemaVersion: 1, GoSourceDirs: []string{"   "}}},
			{"generate missing output", ai18n.Config{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{Language: "python"}}}},
			{"generate missing language", ai18n.Config{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{Output: "gen/x.py"}}}},
		}
		for _, tc := range invalidConfigs {
			badPath := filepath.Join(root, "bad-"+strings.ReplaceAll(tc.name, " ", "-")+".json")
			if err := ai18n.SaveConfig(badPath, tc.cfg); err == nil {
				t.Fatalf("SaveConfig must reject %s", tc.name)
			}
			if _, statErr := os.Stat(badPath); !os.IsNotExist(statErr) {
				t.Fatalf("SaveConfig wrote invalid config for %s: %v", tc.name, statErr)
			}
		}
	})

	t.Run("JSON strict loading", func(t *testing.T) {
		root := t.TempDir()
		bad := filepath.Join(root, "bad.json")
		cases := []struct {
			name    string
			content string
		}{
			{"empty", ""},
			{"syntax", "{not json"},
			{"missing schema", `{}`},
			{"schema 2", `{"schema_version":2}`},
			{"unknown field", `{"schema_version":1,"unknown":true}`},
			{"trailing document", `{"schema_version":1}{"schema_version":1}`},
			{"trailing junk", `{"schema_version":1} trailing`},
			{"invalid source", `{"schema_version":1,"source_locale":"not a locale"}`},
			{"blank go_source_dir", `{"schema_version":1,"go_source_dirs":[""]}`},
			{"whitespace go_source_dir", `{"schema_version":1,"go_source_dirs":["   "]}`},
			{"generate missing output", `{"schema_version":1,"generate":[{"language":"python"}]}`},
			{"generate missing language", `{"schema_version":1,"generate":[{"output":"gen/x.py"}]}`},
			{"unknown nested field", `{"schema_version":1,"generate":[{"language":"python","output":"gen/x.py","extra":1}]}`},
		}
		for _, tc := range cases {
			if err := os.WriteFile(bad, []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := ai18n.LoadConfig(bad); err == nil {
				t.Fatalf("LoadConfig must reject %s: %s", tc.name, tc.content)
			}
		}
		if _, err := ai18n.LoadConfig(filepath.Join(root, "missing.json")); err == nil {
			t.Fatal("LoadConfig must fail for missing file")
		}

		good := filepath.Join(root, "good.json")
		content := `{"schema_version":1,"source_locale":"sr-Latn-RS","go_source_dirs":["internal","pkg/web"],"generate":[{"language":"cs","output":"gen/Messages.cs","namespace":"App.I18n","class":"Messages"}]}`
		if err := os.WriteFile(good, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		loaded, err := ai18n.LoadConfig(good)
		if err != nil {
			t.Fatalf("LoadConfig valid JSON: %v", err)
		}
		if loaded.SourceLocale != "sr-Latn-RS" || strings.Join(loaded.GoSourceDirs, ",") != "internal,pkg/web" ||
			len(loaded.Generate) != 1 || !reflect.DeepEqual(loaded.Generate[0], ai18n.CodegenTarget{Language: "cs", Output: "gen/Messages.cs", Namespace: "App.I18n", Class: "Messages"}) {
			t.Fatalf("unexpected loaded JSON config %+v", loaded)
		}
	})

	t.Run("YAML save load round trip and strict loading", func(t *testing.T) {
		root := t.TempDir()
		cfg := ai18n.Config{
			SchemaVersion: 1,
			SourceLocale:  "ja-JP",
			Manifest:      "i18n/manifest.json",
			Locales:       "i18n/locales",
			GoOutput:      "none",
			GoSourceDirs:  []string{"internal", "pkg", "cmd/server"},
			Generate: []ai18n.CodegenTarget{
				{Language: "react", Output: "web/src/i18n/messages.ts"},
				{Language: "vue", Output: "admin/src/i18n/messages.ts", Package: "ignored", Class: "Ignored"},
			},
		}
		yamlPath := filepath.Join(root, "ai18n.yaml")
		if err := ai18n.SaveConfig(yamlPath, cfg); err != nil {
			t.Fatalf("SaveConfig YAML: %v", err)
		}
		raw := libReadFile(t, yamlPath)
		if strings.HasPrefix(strings.TrimSpace(raw), "{") {
			t.Fatalf("YAML config must not be JSON:\n%s", raw)
		}
		for _, want := range []string{
			"schema_version: 1",
			"source_locale: ja-JP",
			"manifest: i18n/manifest.json",
			"locales: i18n/locales",
			"go_output: none",
			"go_source_dirs:",
			"- internal",
			"- pkg",
			"- cmd/server",
			"generate:",
			"language: react",
			"output: web/src/i18n/messages.ts",
			"language: vue",
			"package: ignored",
			"class: Ignored",
		} {
			libContains(t, raw, want, "saved YAML config")
		}
		loaded, err := ai18n.LoadConfig(yamlPath)
		if err != nil {
			t.Fatalf("LoadConfig YAML: %v", err)
		}
		if !reflect.DeepEqual(loaded, cfg) {
			t.Fatalf("YAML round-trip mismatch:\ngot  %+v\nwant %+v", loaded, cfg)
		}
		for _, name := range []string{"custom.yml", "upper.YAML", "upper.YML"} {
			path := filepath.Join(root, name)
			if err := ai18n.SaveConfig(path, cfg); err != nil {
				t.Fatalf("SaveConfig %s: %v", name, err)
			}
			if strings.HasPrefix(strings.TrimSpace(libReadFile(t, path)), "{") {
				t.Fatalf("%s must be written as YAML", name)
			}
			loaded, err := ai18n.LoadConfig(path)
			if err != nil || !reflect.DeepEqual(loaded, cfg) {
				t.Fatalf("LoadConfig %s: loaded=%+v err=%v", name, loaded, err)
			}
		}
		nested := filepath.Join(root, "configs", "nested", "ai18n.yaml")
		if err := ai18n.SaveConfig(nested, cfg); err != nil {
			t.Fatalf("SaveConfig nested YAML: %v", err)
		}

		badYAML := filepath.Join(root, "bad.yaml")
		cases := []string{
			"",
			"schema_version: 1\nunknown_key: true\n",
			"schema_version: 1\n---\nschema_version: 1\n",
			"schema_version: 1\ngenerate:\n  - language: python\n",
			"schema_version: 1\ngenerate:\n  - output: gen/x.py\n",
			"schema_version: 1\nsource_locale: not a locale\n",
			"schema_version: 1\ngo_source_dirs:\n  - \"\"\n",
			"schema_version: 1\ngenerate:\n  - language: python\n    output: gen/x.py\n    extra: true\n",
			"schema_version: 2\n",
			"schema_version: [1\n",
		}
		for _, content := range cases {
			if err := os.WriteFile(badYAML, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := ai18n.LoadConfig(badYAML); err == nil {
				t.Fatalf("LoadConfig must reject YAML:\n%s", content)
			}
		}

		// Non-YAML extensions are parsed as JSON.
		confPath := filepath.Join(root, "config.conf")
		if err := ai18n.SaveConfig(confPath, cfg); err != nil {
			t.Fatalf("SaveConfig .conf: %v", err)
		}
		if !strings.HasPrefix(libReadFile(t, confPath), "{") {
			t.Fatalf(".conf config must be JSON")
		}
		if loaded, err := ai18n.LoadConfig(confPath); err != nil || !reflect.DeepEqual(loaded, cfg) {
			t.Fatalf("LoadConfig .conf: loaded=%+v err=%v", loaded, err)
		}
	})

	t.Run("FindConfig priority and directory handling", func(t *testing.T) {
		wantCandidates := []string{".ai18n.yaml", ".ai18n.yml", "ai18n.yaml", "ai18n.yml", ".ai18n.json", "ai18n.json"}
		if !reflect.DeepEqual(ai18n.ConfigCandidates, wantCandidates) {
			t.Fatalf("ConfigCandidates = %v, want %v", ai18n.ConfigCandidates, wantCandidates)
		}
		root := t.TempDir()
		if got, ok := ai18n.FindConfig(root); ok || got != "" {
			t.Fatalf("FindConfig empty root = %q ok=%v, want empty false", got, ok)
		}
		for _, name := range wantCandidates {
			libWriteFile(t, filepath.Join(root, name), "schema_version: 1\n")
		}
		for _, name := range wantCandidates {
			got, ok := ai18n.FindConfig(root)
			if !ok || got != filepath.Join(root, name) {
				t.Fatalf("FindConfig = %q ok=%v, want %s", got, ok, name)
			}
			if err := os.Remove(filepath.Join(root, name)); err != nil {
				t.Fatal(err)
			}
		}
		if got, ok := ai18n.FindConfig(root); ok || got != "" {
			t.Fatalf("FindConfig after removing all = %q ok=%v, want empty false", got, ok)
		}

		dirRoot := t.TempDir()
		if err := os.Mkdir(filepath.Join(dirRoot, ".ai18n.yaml"), 0o755); err != nil {
			t.Fatal(err)
		}
		libWriteFile(t, filepath.Join(dirRoot, ".ai18n.json"), "schema_version: 1\n")
		got, ok := ai18n.FindConfig(dirRoot)
		if !ok || got != filepath.Join(dirRoot, ".ai18n.json") {
			t.Fatalf("FindConfig must skip directories, got %q ok=%v", got, ok)
		}
	})

	t.Run("ApplyConfig copies, preserves and rejects", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		m.SourceLocale = "de-DE"
		m.ManifestFile = "old/manifest.json"
		m.LocalesPath = "old/locales"
		m.GoOutput = "old/messages_gen.go"
		m.GoSourceDirs = []string{"old"}
		m.CodegenTargets = []ai18n.CodegenTarget{{Language: "go", Output: "old/x.go"}}

		cfg := ai18n.Config{
			SchemaVersion: 1,
			SourceLocale:  "zh-CN",
			Manifest:      "catalog/manifest.json",
			Locales:       "catalog/locales",
			GoOutput:      "none",
			GoSourceDirs:  []string{"apps", "pkg"},
			Generate: []ai18n.CodegenTarget{
				{Language: "react", Output: "web/src/i18n/messages.ts"},
				{Language: "cs", Output: "gen/Messages.cs"},
			},
		}
		if err := m.ApplyConfig(cfg); err != nil {
			t.Fatalf("ApplyConfig: %v", err)
		}
		if m.SourceLocale != "zh-CN" || m.ManifestFile != "catalog/manifest.json" ||
			m.LocalesPath != "catalog/locales" || m.GoOutput != "none" ||
			strings.Join(m.GoSourceDirs, ",") != "apps,pkg" ||
			len(m.CodegenTargets) != 2 || m.CodegenTargets[0].Language != "react" {
			t.Fatalf("ApplyConfig did not apply fields: %+v", m)
		}
		if got := m.Paths(); got.Manifest != filepath.Join(root, "catalog", "manifest.json") ||
			got.Locales != filepath.Join(root, "catalog", "locales") || got.GoOutput != "" {
			t.Fatalf("ApplyConfig paths = %+v", got)
		}
		// Mutating the caller's slices after ApplyConfig must not alias manager state.
		cfg.GoSourceDirs[0] = "mutated"
		cfg.Generate[0].Language = "mutated"
		if m.GoSourceDirs[0] != "apps" || m.CodegenTargets[0].Language != "react" {
			t.Fatalf("ApplyConfig aliased caller config: %v %+v", m.GoSourceDirs, m.CodegenTargets)
		}

		// Empty optional fields preserve existing values; Generate is replaced.
		if err := m.ApplyConfig(ai18n.Config{SchemaVersion: 1, SourceLocale: "fr-FR"}); err != nil {
			t.Fatalf("ApplyConfig partial: %v", err)
		}
		if m.SourceLocale != "fr-FR" || m.ManifestFile != "catalog/manifest.json" ||
			m.LocalesPath != "catalog/locales" || m.GoOutput != "none" ||
			strings.Join(m.GoSourceDirs, ",") != "apps,pkg" || len(m.CodegenTargets) != 0 {
			t.Fatalf("partial ApplyConfig mismatch: %+v", m)
		}

		snapshot := *m
		snapshot.GoSourceDirs = append([]string(nil), m.GoSourceDirs...)
		snapshot.CodegenTargets = append([]ai18n.CodegenTarget(nil), m.CodegenTargets...)
		for _, badCfg := range []ai18n.Config{
			{SchemaVersion: 2},
			{SchemaVersion: 0},
			{SchemaVersion: 1, SourceLocale: "bad locale"},
			{SchemaVersion: 1, GoSourceDirs: []string{" "}},
			{SchemaVersion: 1, Generate: []ai18n.CodegenTarget{{Language: "python"}}},
		} {
			if err := m.ApplyConfig(badCfg); err == nil {
				t.Fatalf("ApplyConfig must reject %+v", badCfg)
			}
			if !reflect.DeepEqual(*m, snapshot) {
				t.Fatalf("failed ApplyConfig modified manager:\ngot  %+v\nwant %+v", *m, snapshot)
			}
		}
	})

	t.Run("config drives custom layout scanning and codegen", func(t *testing.T) {
		root := t.TempDir()
		cfg := ai18n.Config{
			SchemaVersion: 1,
			SourceLocale:  "zh-CN",
			Manifest:      "catalog/manifest.json",
			Locales:       "catalog/locales",
			GoOutput:      "catalog/i18n/messages_gen.go",
			GoSourceDirs:  []string{"apps"},
			Generate: []ai18n.CodegenTarget{
				{Language: "cs", Output: "gen/Messages.cs", Namespace: "App.I18n", Class: "Messages"},
			},
		}
		configPath := filepath.Join(root, ai18n.ConfigFile)
		if err := ai18n.SaveConfig(configPath, cfg); err != nil {
			t.Fatal(err)
		}
		loaded, err := ai18n.LoadConfig(configPath)
		if err != nil {
			t.Fatal(err)
		}
		m := ai18n.New(root)
		if err := m.ApplyConfig(loaded); err != nil {
			t.Fatal(err)
		}
		if _, err := m.InitWithSeed("zh-CN", libTestSeed); err != nil {
			t.Fatal(err)
		}
		libWriteGo(t, root, "apps/service.go", "package apps\n\nimport tr \"example.com/app/catalog/i18n\"\n\nvar _ = tr.CN_DrFj_保存成功\n")
		info := libAddOK(t, m, "保存成功", map[string]string{"en-US": "Saved successfully"})
		if info.Tag != "DrFj" || info.VarName != "CN_DrFj_保存成功" {
			t.Fatalf("unexpected info %+v", info)
		}
		if _, err := os.Stat(filepath.Join(root, "catalog", "locales", "zh-CN.json")); err != nil {
			t.Fatalf("custom source locale missing: %v", err)
		}
		if _, err := os.Stat(filepath.Join(root, "catalog", "locales", "en-US.json")); err != nil {
			t.Fatalf("custom additional locale missing: %v", err)
		}
		csRaw := libReadFile(t, filepath.Join(root, "gen", "Messages.cs"))
		libContains(t, csRaw, "public static class Messages", "configured cs class")
		libContains(t, csRaw, `CN_DrFj_保存成功 = "DrFj"`, "configured cs tag")
		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if update.Usages != 1 || update.Messages != 1 || update.Vars != 1 {
			t.Fatalf("unexpected Update report %+v", update)
		}
		doc := libReadManifest(t, filepath.Join(root, "catalog", "manifest.json"))
		if len(doc.Messages) != 1 || strings.Join(doc.Messages[0].Locations, ",") != "apps/service.go" {
			t.Fatalf("config-scanned locations = %+v", doc.Messages)
		}
		libCheckClean(t, m, "config integration")

		fresh := ai18n.New(root)
		freshLoaded, err := ai18n.LoadConfig(configPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := fresh.ApplyConfig(freshLoaded); err != nil {
			t.Fatal(err)
		}
		if got := fresh.ResolveSourceLocale(); got != "zh-CN" {
			t.Fatalf("fresh ResolveSourceLocale = %q, want zh-CN", got)
		}
		if got := fresh.Paths(); got.Manifest != filepath.Join(root, "catalog", "manifest.json") ||
			got.Locales != filepath.Join(root, "catalog", "locales") ||
			got.GoOutput != filepath.Join(root, "catalog", "i18n", "messages_gen.go") {
			t.Fatalf("fresh config paths = %+v", got)
		}
		libCheckClean(t, fresh, "fresh applied config")
	})
}

func TestCatalogAddSetTranslationAndLocales(t *testing.T) {
	t.Run("lifecycle with existing zh-CN locale", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		info, err := m.Add("Hello World", nil)
		if err != nil {
			t.Fatalf("Add: %v", err)
		}
		if info.Tag != "DrFj" || info.VarName != "EN_DrFj_hello_world" ||
			info.Source != "Hello World" || info.Existed {
			t.Fatalf("unexpected Add info %+v", info)
		}
		doc := libReadManifest(t, m.Paths().Manifest)
		if len(doc.Messages) != 1 || doc.Messages[0].Tag != info.Tag ||
			doc.Messages[0].Source != "Hello World" || len(doc.Messages[0].Locations) != 0 {
			t.Fatalf("unexpected manifest after Add %+v", doc.Messages)
		}
		goRaw := libReadFile(t, m.Paths().GoOutput)
		libContains(t, goRaw, "// Code generated by ai18n. DO NOT EDIT.", "messages_gen.go header")
		libContains(t, goRaw, "package i18n", "messages_gen.go package")
		libContains(t, goRaw, `EN_DrFj_hello_world = MessageKey{source: "Hello World", tag: "DrFj"}`, "messages_gen.go var")
		en := libReadLocale(t, filepath.Join(m.Paths().Locales, "en-US.json"))
		zh := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		if en[info.Tag] != "Hello World" || zh[info.Tag] != "" {
			t.Fatalf("unexpected locale fills en=%v zh=%v", en, zh)
		}

		report, err := m.Check()
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		libViolationsContains(t, report, "zh-CN", "missing translation check")
		libViolationsContains(t, report, "empty translation", "missing translation check")
		if !report.MissingHints || report.Messages != 1 || report.Vars != 1 || report.Usages != 0 || report.Unused != 1 {
			t.Fatalf("unexpected Check report %+v", report)
		}
		if strings.Join(report.Locales, ",") != "en-US,zh-CN" {
			t.Fatalf("Check locales = %v", report.Locales)
		}
		missing, err := m.Missing()
		if err != nil {
			t.Fatalf("Missing: %v", err)
		}
		if len(missing) != 1 || missing[0].Locale != "zh-CN" || missing[0].Tag != info.Tag || missing[0].Source != info.Source {
			t.Fatalf("unexpected Missing %+v", missing)
		}

		if err := m.SetTranslation("zh-CN", "Hello World", "你好世界"); err != nil {
			t.Fatalf("SetTranslation: %v", err)
		}
		report = libCheckClean(t, m, "after translation")
		if report.MissingHints || report.Unused != 1 || report.Messages != 1 || report.Vars != 1 || report.Usages != 0 {
			t.Fatalf("unexpected clean report %+v", report)
		}
		missing, err = m.Missing()
		if err != nil || len(missing) != 0 {
			t.Fatalf("Missing after translation = %+v err=%v", missing, err)
		}

		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if update.Messages != 1 || update.Usages != 0 || update.Vars != 1 || len(update.Added) != 0 {
			t.Fatalf("unexpected Update report %+v", update)
		}
		libCheckClean(t, m, "after Update")

		// Re-adding an existing source is idempotent and reuses its tag.
		again, err := m.Add("Hello World", nil)
		if err != nil {
			t.Fatalf("second Add: %v", err)
		}
		if !again.Existed || again.Tag != info.Tag || again.VarName != info.VarName {
			t.Fatalf("re-add returned %+v, want existing %+v", again, info)
		}
		if doc := libReadManifest(t, m.Paths().Manifest); len(doc.Messages) != 1 {
			t.Fatalf("re-add duplicated manifest messages: %+v", doc.Messages)
		}
		// Re-adding by source must not overwrite an existing translation.
		_, err = m.Add("Hello World", map[string]string{"zh-CN": "你好世界（更新）"})
		libErrContains(t, err, "already exists", "duplicate add translation conflict")
		if err := m.SetTranslation("zh-CN", "Hello World", "你好世界（更新）"); err != nil {
			t.Fatalf("explicit SetTranslation: %v", err)
		}
		if got := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))[info.Tag]; got != "你好世界（更新）" {
			t.Fatalf("set translation = %q", got)
		}
		libCheckClean(t, m, "after re-add with translation")

		second := libAddOK(t, m, "Second message", map[string]string{"zh-CN": "第二条"})
		if second.Tag != "JF34" || second.VarName != "EN_JF34_second_message" || second.Existed {
			t.Fatalf("unexpected second info %+v", second)
		}
		libCheckClean(t, m, "after second Add")
		doc = libReadManifest(t, m.Paths().Manifest)
		if len(doc.Messages) != 2 || doc.Messages[0].Source != "Hello World" || doc.Messages[1].Source != "Second message" {
			t.Fatalf("Add changed manifest order: %+v", doc.Messages)
		}
		zh = libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		if zh[info.Tag] != "你好世界（更新）" || zh[second.Tag] != "第二条" {
			t.Fatalf("unexpected zh-CN translations %v", zh)
		}
		goRaw = libReadFile(t, m.Paths().GoOutput)
		libContains(t, goRaw, `EN_JF34_second_message = MessageKey{source: "Second message", tag: "JF34"}`, "second generated var")

		if err := m.SetTranslation("zh-CN", "Second message", "第二条（改）"); err != nil {
			t.Fatalf("SetTranslation update: %v", err)
		}
		libCheckClean(t, m, "after SetTranslation update")

		// SetTranslation argument and validation errors leave catalogs untouched.
		before := libReadFile(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		for _, tc := range []struct {
			name   string
			locale string
			source string
			text   string
			want   string
		}{
			{"empty locale", "", "Hello World", "x", "locale, source and text are required"},
			{"empty source", "zh-CN", "", "x", "locale, source and text are required"},
			{"empty text", "zh-CN", "Hello World", "   ", "locale, source and text are required"},
			{"unknown source", "zh-CN", "Missing source", "x", "source message not found"},
			{"unknown locale", "pt-BR", "Hello World", "x", "does not exist"},
			{"empty translation", "zh-CN", "Hello World", "", "locale, source and text are required"},
			{"primary changed", "en-US", "Hello World", "Different", "en-US translation must equal canonical source"},
			{"primary CJK", "en-US", "Hello World", "中文", "CJK in en* translation"},
		} {
			err := m.SetTranslation(tc.locale, tc.source, tc.text)
			libErrContains(t, err, tc.want, tc.name)
			if after := libReadFile(t, filepath.Join(m.Paths().Locales, "zh-CN.json")); after != before {
				t.Fatalf("%s modified zh-CN locale:\nbefore:\n%s\nafter:\n%s", tc.name, before, after)
			}
		}
		if err := m.SetTranslation("en-US", "Hello World", "Hello World"); err != nil {
			t.Fatalf("primary same-source SetTranslation: %v", err)
		}
		libCheckClean(t, m, "after primary same-source SetTranslation")
	})

	t.Run("Add validation rejects bad sources locales and translations", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		manifestBefore := libReadFile(t, m.Paths().Manifest)
		cases := []struct {
			name    string
			source  string
			tr      map[string]string
			wantErr string
		}{
			{"blank source", "   ", nil, "source message must not be empty"},
			{"CJK in en source", "Hello 中文", nil, "must not contain CJK characters"},
			{"invalid locale", "Hello", map[string]string{"not a locale": "x"}, "invalid locale tag"},
			{"primary locale translation", "Hello", map[string]string{"en-US": "Hello"}, "cannot add a translation for the primary locale"},
			{"empty translation", "Hello", map[string]string{"zh-CN": "   "}, "empty translation"},
			{"verb count mismatch", "Hello %s", map[string]string{"zh-CN": "你好"}, "fmt verb count mismatch"},
			{"verb order mismatch", "Hello %s %d", map[string]string{"zh-CN": "%d %s"}, "fmt verb order mismatch"},
		}
		for _, tc := range cases {
			_, err := m.Add(tc.source, tc.tr)
			libErrContains(t, err, tc.wantErr, tc.name)
			if got := libReadFile(t, m.Paths().Manifest); got != manifestBefore {
				t.Fatalf("%s modified manifest:\nbefore:\n%s\nafter:\n%s", tc.name, manifestBefore, got)
			}
			if _, statErr := os.Stat(filepath.Join(m.Paths().Locales, "zh-CN.json")); !os.IsNotExist(statErr) {
				t.Fatalf("%s created zh-CN locale: %v", tc.name, statErr)
			}
		}
		info := libAddOK(t, m, "  Trimmed source  ", nil)
		if info.Source != "  Trimmed source  " || info.Tag != "DrFj" || info.VarName != "EN_DrFj_trimmed_source" {
			t.Fatalf("Add must preserve source whitespace, got %+v", info)
		}
		libCheckClean(t, m, "after whitespace-preserving Add")

		// Existing-locale invalid translations are rejected before changing the catalog.
		if err := m.NewLocale("zh-CN"); err != nil {
			t.Fatal(err)
		}
		before := libReadFile(t, m.Paths().Manifest)
		zhBefore := libReadFile(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		_, err := m.Add("Hello %s", map[string]string{"zh-CN": "你好"})
		libErrContains(t, err, "fmt verb count mismatch", "existing locale translation")
		if after := libReadFile(t, m.Paths().Manifest); after != before {
			t.Fatalf("failed Add changed manifest:\n%s", after)
		}
		if after := libReadFile(t, filepath.Join(m.Paths().Locales, "zh-CN.json")); after != zhBefore {
			t.Fatalf("failed Add changed zh-CN:\n%s", after)
		}
	})

	t.Run("Add auto creates only requested locales", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello", map[string]string{
			"ja-JP": "こんにちは",
			"ko-KR": "안녕하세요",
			"it-IT": "Ciao",
			"fr-FR": "Bonjour",
		})
		if info.Tag != "DrFj" || info.VarName != "EN_DrFj_hello" || info.Existed {
			t.Fatalf("unexpected info %+v", info)
		}
		if _, err := os.Stat(filepath.Join(m.Paths().Locales, "zh-CN.json")); !os.IsNotExist(err) {
			t.Fatalf("zh-CN must not be auto-created: %v", err)
		}
		locales, err := m.Locales()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Join(locales, ",") != "en-US,fr-FR,it-IT,ja-JP,ko-KR" {
			t.Fatalf("locales = %v", locales)
		}
		for locale, want := range map[string]string{
			"ja-JP": "こんにちは",
			"ko-KR": "안녕하세요",
			"it-IT": "Ciao",
			"fr-FR": "Bonjour",
		} {
			values := libReadLocale(t, filepath.Join(m.Paths().Locales, locale+".json"))
			if len(values) != 1 || values[info.Tag] != want {
				t.Fatalf("%s translations = %v, want tag %s -> %q", locale, values, info.Tag, want)
			}
		}
		libCheckClean(t, m, "first Add")
		if missing, err := m.Missing(); err != nil || len(missing) != 0 {
			t.Fatalf("Missing after first Add = %+v err=%v", missing, err)
		}

		info2 := libAddOK(t, m, "Save", map[string]string{
			"ja-JP": "保存する",
			"ko-KR": "저장",
			"it-IT": "Salva",
			"fr-FR": "Enregistrer",
			"zh-CN": "保存",
		})
		if info2.Tag != "JF34" || info2.VarName != "EN_JF34_save" {
			t.Fatalf("unexpected second info %+v", info2)
		}
		for locale, want := range map[string]string{
			"ja-JP": "保存する",
			"ko-KR": "저장",
			"it-IT": "Salva",
			"fr-FR": "Enregistrer",
		} {
			values := libReadLocale(t, filepath.Join(m.Paths().Locales, locale+".json"))
			if len(values) != 2 || values[info.Tag] == "" || values[info2.Tag] != want {
				t.Fatalf("%s translations after second Add = %v", locale, values)
			}
		}
		zh := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		if len(zh) != 2 || zh[info.Tag] != "" || zh[info2.Tag] != "保存" {
			t.Fatalf("zh-CN scaffold after second Add = %v", zh)
		}
		report, err := m.Check()
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if !report.MissingHints || !strings.Contains(strings.Join(report.Violations, "\n"), "zh-CN") {
			t.Fatalf("expected pending zh-CN translation with hints, got %+v", report)
		}
		missing, err := m.Missing()
		if err != nil || len(missing) != 1 || missing[0].Locale != "zh-CN" || missing[0].Tag != info.Tag {
			t.Fatalf("Missing after second Add = %+v err=%v", missing, err)
		}
		if err := m.SetTranslation("zh-CN", "Hello", "你好"); err != nil {
			t.Fatalf("SetTranslation zh-CN: %v", err)
		}
		libCheckClean(t, m, "after completing zh-CN")
		locales, err = m.Locales()
		if err != nil || strings.Join(locales, ",") != "en-US,fr-FR,it-IT,ja-JP,ko-KR,zh-CN" {
			t.Fatalf("locales after zh-CN = %v err=%v", locales, err)
		}
	})

	t.Run("arbitrary BCP-47 translation locales", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello", map[string]string{
			"sr-Latn-RS":  "Zdravo",
			"zh-Hans-CN":  "你好",
			"es-419":      "Hola",
			"pt-BR":       "Olá",
			"fa-IR":       "درود",
			"xx-Custom-1": "Custom",
		})
		if info.Tag != "DrFj" || info.VarName != "EN_DrFj_hello" {
			t.Fatalf("unexpected info %+v", info)
		}
		locales, err := m.Locales()
		if err != nil {
			t.Fatal(err)
		}
		want := "en-US,es-419,fa-IR,pt-BR,sr-Latn-RS,xx-Custom-1,zh-Hans-CN"
		if strings.Join(locales, ",") != want {
			t.Fatalf("locales = %v, want %s", locales, want)
		}
		libCheckClean(t, m, "arbitrary locales")
	})

	t.Run("primary translation is rejected for every primary", func(t *testing.T) {
		cases := []struct {
			primary string
			source  string
			other   string
		}{
			{"zh-CN", "加载", "en-US"},
			{"en-US", "Load", "zh-CN"},
			{"ja-JP", "保存", "en-US"},
		}
		for _, tc := range cases {
			root := t.TempDir()
			m := ai18n.New(root)
			if _, err := m.InitWithSeed(tc.primary, libTestSeed); err != nil {
				t.Fatal(err)
			}
			if err := m.NewLocale(tc.other); err != nil {
				t.Fatal(err)
			}
			_, err := m.Add(tc.source, map[string]string{tc.primary: tc.source})
			libErrContains(t, err, "cannot add a translation for the primary locale "+tc.primary, "primary "+tc.primary)
			if doc := libReadManifest(t, m.Paths().Manifest); len(doc.Messages) != 0 {
				t.Fatalf("primary rejection still added message: %+v", doc.Messages)
			}
		}
	})

	t.Run("Chinese and Japanese primary sources", func(t *testing.T) {
		root := t.TempDir()
		zh := ai18n.New(root)
		if _, err := zh.InitWithSeed("zh-CN", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, zh, "保存成功", map[string]string{"en-US": "Saved successfully"})
		if info.Tag != "DrFj" || info.VarName != "CN_DrFj_保存成功" || info.Key != "default.bao_cun_cheng_gong" {
			t.Fatalf("unexpected zh-CN info %+v", info)
		}
		libCheckClean(t, zh, "zh-CN primary")
		en := libReadLocale(t, filepath.Join(zh.Paths().Locales, "en-US.json"))
		if en[info.Tag] != "Saved successfully" {
			t.Fatalf("en-US translation = %v", en)
		}

		rootNoTrans := t.TempDir()
		zhOnly := ai18n.New(rootNoTrans)
		if _, err := zhOnly.InitWithSeed("zh-CN", libTestSeed); err != nil {
			t.Fatal(err)
		}
		infoOnly := libAddOK(t, zhOnly, "你好世界", nil)
		if infoOnly.Tag != "DrFj" || infoOnly.VarName != "CN_DrFj_你好世界" {
			t.Fatalf("unexpected zh-only info %+v", infoOnly)
		}
		libCheckClean(t, zhOnly, "zh-CN only")

		rootJa := t.TempDir()
		ja := ai18n.New(rootJa)
		if _, err := ja.InitWithSeed("ja-JP", libTestSeed); err != nil {
			t.Fatal(err)
		}
		infoJa := libAddOK(t, ja, "こんにちは", map[string]string{"zh-CN": "你好"})
		if infoJa.Tag != "DrFj" || infoJa.VarName != "JP_DrFj_こんにちは" {
			t.Fatalf("unexpected ja-JP info %+v", infoJa)
		}
		libCheckClean(t, ja, "ja-JP primary")
		locales, err := ja.Locales()
		if err != nil || strings.Join(locales, ",") != "ja-JP,zh-CN" {
			t.Fatalf("ja locales = %v err=%v", locales, err)
		}

		// CJK translations in en* locales are rejected even with a CJK primary.
		rootCJK := t.TempDir()
		cjk := ai18n.New(rootCJK)
		if _, err := cjk.InitWithSeed("zh-CN", libTestSeed); err != nil {
			t.Fatal(err)
		}
		_, err = cjk.Add("保存", map[string]string{"en-US": "Saved 中文"})
		libErrContains(t, err, "CJK in en* translation", "CJK en-US translation")
		if doc := libReadManifest(t, cjk.Paths().Manifest); len(doc.Messages) != 0 {
			t.Fatalf("failed Add with CJK translation modified manifest: %+v", doc.Messages)
		}
		if err := cjk.NewLocale("EN-US"); err != nil {
			t.Fatal(err)
		}
		_, err = cjk.Add("保存", map[string]string{"EN-US": "中文"})
		libErrContains(t, err, "CJK in en* translation", "CJK uppercase EN-US translation")
		infoCJK := libAddOK(t, cjk, "保存", map[string]string{"EN-US": "Save"})
		if infoCJK.VarName != "CN_DrFj_保存" {
			t.Fatalf("unexpected CJK info %+v", infoCJK)
		}
		libCheckClean(t, cjk, "zh-CN primary with uppercase EN-US")
	})
}

func TestCatalogUpdateMissingAndHints(t *testing.T) {
	t.Run("update scaffolds missing tags and fills source locale", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		if err := m.NewLocale("fr-FR"); err != nil {
			t.Fatal(err)
		}
		alpha := libAddOK(t, m, "Alpha", map[string]string{"fr-FR": "Alpha FR"})
		beta := libAddOK(t, m, "Beta", map[string]string{"fr-FR": "Beta FR"})
		if alpha.Tag != "DrFj" || beta.Tag != "JF34" {
			t.Fatalf("unexpected tags %q %q", alpha.Tag, beta.Tag)
		}
		libCheckClean(t, m, "baseline")

		enPath := filepath.Join(m.Paths().Locales, "en-US.json")
		frPath := filepath.Join(m.Paths().Locales, "fr-FR.json")
		en := libReadLocale(t, enPath)
		en[beta.Tag] = ""
		libWriteLocale(t, enPath, en)
		fr := libReadLocale(t, frPath)
		delete(fr, alpha.Tag)
		libWriteLocale(t, frPath, fr)

		report, err := m.Check()
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		joined := strings.Join(report.Violations, "\n")
		if !report.MissingHints || !strings.Contains(joined, "empty translation") ||
			!strings.Contains(joined, "locale fr-FR missing tag DrFj") {
			t.Fatalf("unexpected Check violations/hints: %+v", report)
		}
		if report.Messages != 2 || report.Vars != 2 || report.Usages != 0 || report.Unused != 2 {
			t.Fatalf("unexpected Check counts %+v", report)
		}
		missing, err := m.Missing()
		if err != nil {
			t.Fatalf("Missing: %v", err)
		}
		if len(missing) != 2 ||
			missing[0].Locale != "en-US" || missing[0].Tag != beta.Tag || missing[0].Source != "Beta" ||
			missing[1].Locale != "fr-FR" || missing[1].Tag != alpha.Tag || missing[1].Source != "Alpha" {
			t.Fatalf("unexpected Missing order/entries %+v", missing)
		}

		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if update.Messages != 2 || update.Usages != 0 || update.Vars != 2 ||
			update.Added["en-US"] != 1 || update.Added["fr-FR"] != 1 || len(update.Added) != 2 {
			t.Fatalf("unexpected Update report %+v", update)
		}
		en = libReadLocale(t, enPath)
		if en[alpha.Tag] != "Alpha" || en[beta.Tag] != "Beta" {
			t.Fatalf("Update did not fill source locale %v", en)
		}
		fr = libReadLocale(t, frPath)
		if fr[alpha.Tag] != "" || fr[beta.Tag] != "Beta FR" {
			t.Fatalf("Update did not scaffold/preserve fr-FR %v", fr)
		}
		report, err = m.Check()
		if err != nil {
			t.Fatalf("Check after Update: %v", err)
		}
		if !report.MissingHints || len(report.Violations) != 1 {
			t.Fatalf("expected one pending fr-FR empty translation, got %+v", report)
		}
		missing, err = m.Missing()
		if err != nil || len(missing) != 1 || missing[0].Locale != "fr-FR" || missing[0].Tag != alpha.Tag {
			t.Fatalf("Missing after Update = %+v err=%v", missing, err)
		}
		if err := m.SetTranslation("fr-FR", "Alpha", "Alpha FR"); err != nil {
			t.Fatal(err)
		}
		libCheckClean(t, m, "after completing fr-FR")

		// Unknown keys in locale files are reported by Check and dropped by Update.
		fr = libReadLocale(t, frPath)
		fr["unknown"] = "junk"
		libWriteLocale(t, frPath, fr)
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		libViolationsContains(t, report, "locale fr-FR has unknown tag unknown", "unknown locale tag")
		if _, err := m.Update(); err != nil {
			t.Fatalf("Update dropping unknown tag: %v", err)
		}
		fr = libReadLocale(t, frPath)
		if _, ok := fr["unknown"]; ok {
			t.Fatalf("Update preserved unknown locale tag: %v", fr)
		}
		libCheckClean(t, m, "after Update dropped unknown tag")

		// Removing the source locale file is detected and rebuilt by Update.
		if err := os.Remove(enPath); err != nil {
			t.Fatal(err)
		}
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		libViolationsContains(t, report, "missing source locale file en-US", "missing source locale")
		update, err = m.Update()
		if err != nil {
			t.Fatalf("Update recreate source locale: %v", err)
		}
		if update.Added["en-US"] != 2 {
			t.Fatalf("Update Added for recreated source locale = %v, want 2", update.Added)
		}
		en = libReadLocale(t, enPath)
		if en[alpha.Tag] != "Alpha" || en[beta.Tag] != "Beta" {
			t.Fatalf("recreated source locale = %v", en)
		}
		libCheckClean(t, m, "after source locale recovery")
	})

	t.Run("missing sorting and hints", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		for _, locale := range []string{"de-DE", "fr-FR", "zh-CN"} {
			if err := m.NewLocale(locale); err != nil {
				t.Fatal(err)
			}
		}
		libAddOK(t, m, "Zebra", nil)
		libAddOK(t, m, "Alpha", nil)
		libAddOK(t, m, "middle", nil)
		if err := m.SetTranslation("de-DE", "Alpha", "Alpha DE"); err != nil {
			t.Fatal(err)
		}
		if err := m.SetTranslation("de-DE", "Zebra", "Zebra DE"); err != nil {
			t.Fatal(err)
		}
		if err := m.SetTranslation("fr-FR", "middle", "middle FR"); err != nil {
			t.Fatal(err)
		}
		missing, err := m.Missing()
		if err != nil {
			t.Fatalf("Missing: %v", err)
		}
		type entry struct{ locale, source string }
		var got []entry
		for _, item := range missing {
			got = append(got, entry{item.Locale, item.Source})
		}
		want := []entry{
			{"de-DE", "middle"},
			{"fr-FR", "Alpha"},
			{"fr-FR", "Zebra"},
			{"zh-CN", "Alpha"},
			{"zh-CN", "Zebra"},
			{"zh-CN", "middle"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Missing sort order:\ngot  %v\nwant %v", got, want)
		}
		report, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		if !report.MissingHints || len(report.Violations) != len(want) {
			t.Fatalf("expected %d missing violations with hints, got %+v", len(want), report)
		}
		for locale, values := range map[string]map[string]string{
			"de-DE": {"DrFj": "Zebra DE", "JF34": "Alpha DE", "JehP": "middle DE"},
			"fr-FR": {"DrFj": "Zebra FR", "JF34": "Alpha FR", "JehP": "middle FR"},
			"zh-CN": {"DrFj": "Zebra 中", "JF34": "Alpha 中", "JehP": "middle 中"},
		} {
			libWriteLocale(t, filepath.Join(m.Paths().Locales, locale+".json"), values)
		}
		if _, err := m.Update(); err != nil {
			t.Fatalf("Update after filling locales: %v", err)
		}
		libCheckClean(t, m, "after filling all locales")
		if missing, err := m.Missing(); err != nil || len(missing) != 0 {
			t.Fatalf("Missing after filling = %+v err=%v", missing, err)
		}
	})

	t.Run("missing hints false for other violations", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello %s", map[string]string{"zh-CN": "你好 %s"})
		libCheckClean(t, m, "baseline")
		zhPath := filepath.Join(m.Paths().Locales, "zh-CN.json")
		libWriteLocale(t, zhPath, map[string]string{info.Tag: "Bonjour"})
		report, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		if report.MissingHints {
			t.Fatalf("MissingHints must be false for verb mismatch: %+v", report)
		}
		libViolationsContains(t, report, "fmt verb count mismatch", "verb mismatch check")
		libWriteLocale(t, zhPath, map[string]string{info.Tag: "你好 %s"})
		if err := os.WriteFile(m.Paths().GoOutput, []byte("stale\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		if report.MissingHints {
			t.Fatalf("MissingHints must be false for stale Go: %+v", report)
		}
		libViolationsContains(t, report, "messages_gen.go is stale or missing", "stale Go")
	})

	t.Run("update reports usages and regenerates", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		libWriteGo(t, root, "backend/app/use.go", "package app\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n."+info.VarName+"\n")
		if err := os.WriteFile(m.Paths().GoOutput, []byte("stale\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if update.Messages != 1 || update.Usages != 1 || update.Vars != 1 {
			t.Fatalf("unexpected Update report %+v", update)
		}
		libContains(t, libReadFile(t, m.Paths().GoOutput), info.VarName, "Update regenerated Go")
		doc := libReadManifest(t, m.Paths().Manifest)
		if strings.Join(doc.Messages[0].Locations, ",") != "backend/app/use.go" {
			t.Fatalf("Update locations = %v", doc.Messages[0].Locations)
		}
		libCheckClean(t, m, "after Update")
	})
}

func TestCatalogCheckReportsAndValidation(t *testing.T) {
	t.Run("manifest validation violations", func(t *testing.T) {
		base := func(sourceLocale string) ai18n.Manifest {
			return libBaseManifest(sourceLocale)
		}
		cases := []struct {
			name    string
			doc     func() ai18n.Manifest
			want    string
			alsoAdd bool
		}{
			{
				"unsupported schema version",
				func() ai18n.Manifest { d := base("en-US"); d.SchemaVersion = 4; return d },
				"unsupported manifest header",
				true,
			},
			{
				"unsupported tag prefix",
				func() ai18n.Manifest { d := base("en-US"); d.TagPrefix = "x_"; return d },
				"unsupported manifest header",
				true,
			},
			{
				"unsupported tag length",
				func() ai18n.Manifest { d := base("en-US"); d.TagLength = 5; return d },
				"unsupported manifest header",
				true,
			},
			{
				"empty source locale",
				func() ai18n.Manifest { d := base("en-US"); d.SourceLocale = ""; return d },
				"unsupported manifest header",
				false,
			},
			{
				"invalid source locale",
				func() ai18n.Manifest { d := base("en-US"); d.SourceLocale = "not a locale"; return d },
				"invalid source_locale",
				false,
			},
			{
				"blank seed",
				func() ai18n.Manifest { d := base("en-US"); d.Seed = "  "; return d },
				"manifest seed is required",
				true,
			},
			{
				"empty tag",
				func() ai18n.Manifest {
					d := base("en-US")
					d.Messages = []ai18n.ManifestMessage{{Tag: "", Source: "Hello"}}
					return d
				},
				"manifest contains empty tag/source",
				true,
			},
			{
				"empty source",
				func() ai18n.Manifest {
					d := base("en-US")
					d.Messages = []ai18n.ManifestMessage{{Tag: "DrFj", Source: ""}}
					return d
				},
				"manifest contains empty tag/source",
				true,
			},
			{
				"malformed tag",
				func() ai18n.Manifest {
					d := base("en-US")
					d.Messages = []ai18n.ManifestMessage{{Tag: "0000", Source: "Hello"}}
					return d
				},
				"invalid message tag",
				true,
			},
			{
				"non-contiguous slots",
				func() ai18n.Manifest {
					d := base("en-US")
					d.Messages = []ai18n.ManifestMessage{
						{Tag: "DrFj", Source: "One"},
						{Tag: "JehP", Source: "Three"},
					}
					return d
				},
				"does not match the sequential slot",
				true,
			},
			{
				"duplicate slot",
				func() ai18n.Manifest {
					d := base("en-US")
					d.Messages = []ai18n.ManifestMessage{
						{Tag: "DrFj", Source: "One"},
						{Tag: "DrFj", Source: "Two"},
					}
					return d
				},
				"does not match the sequential slot",
				true,
			},
			{
				"duplicate source",
				func() ai18n.Manifest {
					d := base("en-US")
					d.Messages = []ai18n.ManifestMessage{
						{Tag: "DrFj", Source: "Same"},
						{Tag: "JF34", Source: "Same"},
					}
					return d
				},
				"duplicate manifest message",
				true,
			},
			{
				"CJK source in en locale",
				func() ai18n.Manifest {
					d := base("en-US")
					d.Messages = []ai18n.ManifestMessage{{Tag: "DrFj", Source: "你好"}}
					return d
				},
				"must not contain CJK characters",
				true,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				root := t.TempDir()
				m := ai18n.New(root)
				m.GoOutput = "none"
				localesDir := filepath.Join(root, "backend", "i18n", "locales")
				if err := os.MkdirAll(localesDir, 0o755); err != nil {
					t.Fatal(err)
				}
				doc := tc.doc()
				libWriteLocale(t, filepath.Join(localesDir, "en-US.json"), map[string]string{})
				libWriteManifest(t, m.Paths().Manifest, doc)
				report, err := m.Check()
				if err != nil {
					t.Fatalf("Check: %v", err)
				}
				libViolationsContains(t, report, tc.want, tc.name)
				_, err = m.Update()
				libErrContains(t, err, "invalid existing manifest", tc.name+" Update")
				_, err = m.Generate(ai18n.CodegenOptions{Language: "go", Output: "gen/x.go"})
				libErrContains(t, err, "invalid manifest", tc.name+" Generate")
				if tc.alsoAdd {
					_, err = m.Add("New", nil)
					libErrContains(t, err, "invalid existing manifest", tc.name+" Add")
				}
			})
		}
		// CJK primary source in manifest is valid; only locale completeness remains.
		root := t.TempDir()
		m := ai18n.New(root)
		m.GoOutput = "none"
		localesDir := filepath.Join(root, "backend", "i18n", "locales")
		if err := os.MkdirAll(localesDir, 0o755); err != nil {
			t.Fatal(err)
		}
		doc := libBaseManifest("zh-CN")
		doc.Messages = []ai18n.ManifestMessage{{Tag: "DrFj", Source: "你好"}}
		libWriteManifest(t, m.Paths().Manifest, doc)
		libWriteLocale(t, filepath.Join(localesDir, "zh-CN.json"), map[string]string{"DrFj": "你好"})
		libCheckClean(t, m, "CJK primary manifest")
	})

	t.Run("source locale mismatch and locale validation", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		m.GoOutput = "none"
		m.SourceLocale = "fr-FR"
		report, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		libViolationsContains(t, report, "configured source_locale fr-FR does not match manifest source_locale en-US", "source mismatch")
		m.SourceLocale = ""
		libCheckClean(t, m, "empty catalog clean")

		info := libAddOK(t, m, "Hello %s", map[string]string{"zh-CN": "你好 %s"})
		libCheckClean(t, m, "baseline")

		enPath := filepath.Join(m.Paths().Locales, "en-US.json")
		zhPath := filepath.Join(m.Paths().Locales, "zh-CN.json")
		libWriteLocale(t, enPath, map[string]string{info.Tag: "Different"})
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		libViolationsContains(t, report, "en-US translation must equal canonical source", "primary mismatch")
		libWriteLocale(t, enPath, map[string]string{info.Tag: "Hello 中文"})
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		libViolationsContains(t, report, "CJK in en* translation", "primary CJK")
		libWriteLocale(t, enPath, map[string]string{info.Tag: "Hello %s"})

		libWriteLocale(t, zhPath, map[string]string{info.Tag: "你好"})
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		libViolationsContains(t, report, "fmt verb count mismatch", "locale verb count")
		if report.MissingHints {
			t.Fatalf("verb mismatch must not set MissingHints: %+v", report)
		}
		libWriteLocale(t, zhPath, map[string]string{info.Tag: "你好 %s"})
		libCheckClean(t, m, "restored")
	})

	t.Run("uppercase EN-US and en-GB are guarded as en locales", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("zh-CN", libTestSeed); err != nil {
			t.Fatal(err)
		}
		if err := m.NewLocale("EN-US"); err != nil {
			t.Fatal(err)
		}
		if err := m.NewLocale("en-GB"); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "保存", nil)
		enUSPath := filepath.Join(m.Paths().Locales, "EN-US.json")
		enGBPath := filepath.Join(m.Paths().Locales, "en-GB.json")
		libWriteLocale(t, enUSPath, map[string]string{info.Tag: "Bad 中文"})
		libWriteLocale(t, enGBPath, map[string]string{info.Tag: "Good"})
		report, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(report.Violations, "\n")
		libContains(t, joined, "locale EN-US", "uppercase EN-US locale violation")
		libContains(t, joined, "CJK in en* translation", "uppercase en* CJK")
		libNotContains(t, joined, "locale en-GB", "valid en-GB should not violate")
		libWriteLocale(t, enUSPath, map[string]string{info.Tag: "Good"})
		if _, err := m.Update(); err != nil {
			t.Fatalf("Update after fixing EN-US: %v", err)
		}
		libCheckClean(t, m, "EN-US and en-GB valid")
	})

	t.Run("missing source locale and invalid locale files", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		m.GoOutput = "none"
		if err := os.Remove(filepath.Join(m.Paths().Locales, "en-US.json")); err != nil {
			t.Fatal(err)
		}
		report, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		libViolationsContains(t, report, "missing source locale file en-US", "missing source locale")
		if report.MissingHints {
			t.Fatalf("missing source locale must not set MissingHints: %+v", report)
		}

		root2 := libNewRoot(t)
		m2 := ai18n.New(root2)
		m2.GoOutput = "none"
		libWriteFile(t, filepath.Join(m2.Paths().Locales, "zh-CN.json"), "{not json")
		_, err = m2.Check()
		libErrContains(t, err, "invalid locale file zh-CN.json", "Check invalid locale JSON")
		_, err = m2.Update()
		libErrContains(t, err, "invalid locale file zh-CN.json", "Update invalid locale JSON")
		_, err = m2.Missing()
		libErrContains(t, err, "invalid locale file zh-CN.json", "Missing invalid locale JSON")
		_, err = m2.Locales()
		libErrContains(t, err, "invalid locale file zh-CN.json", "Locales invalid locale JSON")
		_, err = m2.ExportTable(filepath.Join(root2, "table.csv"))
		libErrContains(t, err, "invalid locale file zh-CN.json", "Export invalid locale JSON")
		importPath := filepath.Join(root2, "table.csv")
		libWriteCSV(t, importPath, ',', [][]string{{"tag", "zh-CN"}})
		_, err = m2.ImportTable(importPath)
		libErrContains(t, err, "invalid locale file zh-CN.json", "Import invalid locale JSON")

		root3 := libNewRoot(t)
		m3 := ai18n.New(root3)
		libWriteFile(t, m3.Paths().Manifest, "{broken")
		_, err = m3.Check()
		if err == nil {
			t.Fatal("Check must fail for invalid manifest JSON")
		}
		_, err = m3.Update()
		if err == nil {
			t.Fatal("Update must fail for invalid manifest JSON")
		}
		_, err = m3.Missing()
		if err == nil {
			t.Fatal("Missing must fail for invalid manifest JSON")
		}
		_, err = m3.Add("Hello", nil)
		if err == nil {
			t.Fatal("Add must fail for invalid manifest JSON")
		}
		err = m3.SetTranslation("zh-CN", "Hello", "你好")
		if err == nil {
			t.Fatal("SetTranslation must fail for invalid manifest JSON")
		}
		_, err = m3.ExportTable(filepath.Join(root3, "table.csv"))
		if err == nil {
			t.Fatal("ExportTable must fail for invalid manifest JSON")
		}
		_, err = m3.Generate(ai18n.CodegenOptions{Language: "go", Output: "gen/x.go"})
		if err == nil {
			t.Fatal("Generate must fail for invalid manifest JSON")
		}
	})

	t.Run("unparseable Go source is an error", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		libWriteGo(t, root, "backend/broken/broken.go", "package broken\nfunc (\n")
		_, err := m.Check()
		libErrContains(t, err, "parse", "Check broken Go")
		_, err = m.Update()
		libErrContains(t, err, "parse", "Update broken Go")
		if err := os.Remove(filepath.Join(root, "backend", "broken", "broken.go")); err != nil {
			t.Fatal(err)
		}
		libCheckClean(t, m, "after removing broken Go")
	})
}

func TestCatalogTableExportImport(t *testing.T) {
	t.Run("export CSV and TSV formats", func(t *testing.T) {
		m := libTableCatalog(t)
		cases := []struct {
			name string
			file string
			sep  rune
		}{
			{"csv", "messages.csv", ','},
			{"csv uppercase", "messages.CSV", ','},
			{"txt", "messages.txt", ','},
			{"tsv", "messages.tsv", '\t'},
			{"tsv uppercase", "messages.TSV", '\t'},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), tc.file)
				report, err := m.ExportTable(path)
				if err != nil {
					t.Fatalf("ExportTable(%s): %v", tc.file, err)
				}
				if report.Path != path || report.Rows != 3 || strings.Join(report.Locales, ",") != "en-US,fr-FR,zh-CN" {
					t.Fatalf("unexpected export report %+v", report)
				}
				rows := libReadDelimited(t, path, tc.sep)
				wantHeader := []string{"tag", "variable", "source", "en-US", "fr-FR", "zh-CN"}
				if len(rows) != 4 || !reflect.DeepEqual(rows[0], wantHeader) {
					t.Fatalf("unexpected header/top rows %v", rows)
				}
				wantFirst := []string{"DrFj", "EN_DrFj_hello_name", "Hello, {name}", "Hello, {name}", "Bonjour, {name}", "你好，{name}"}
				if !reflect.DeepEqual(rows[1], wantFirst) {
					t.Fatalf("first row = %v, want %v", rows[1], wantFirst)
				}
				if rows[2][0] != "JF34" || rows[2][1] != "EN_JF34_second_message" || rows[2][2] != "Second message" ||
					rows[2][4] != "Deuxième message" || rows[2][5] != "第二条" {
					t.Fatalf("second row = %v", rows[2])
				}
				if rows[3][0] != "JehP" || rows[3][1] != "EN_JehP_hello_s" || rows[3][2] != "Hello %s" {
					t.Fatalf("third row = %v", rows[3])
				}
				// The source locale column is filled from source when blank and
				// importing the same table round-trips without changes.
				imported, err := m.ImportTable(path)
				if err != nil {
					t.Fatalf("ImportTable(%s): %v", tc.file, err)
				}
				if imported.Path != path || imported.Rows != 3 || imported.Changed != 0 ||
					strings.Join(imported.Locales, ",") != "en-US,fr-FR,zh-CN" || len(imported.IgnoredColumns) != 0 {
					t.Fatalf("unexpected import report %+v", imported)
				}
			})
		}

		// Export with no locale files produces just the tag/variable/source header.
		root := t.TempDir()
		m2 := ai18n.New(root)
		localesDir := filepath.Join(root, "backend", "i18n", "locales")
		if err := os.MkdirAll(localesDir, 0o755); err != nil {
			t.Fatal(err)
		}
		libWriteManifest(t, m2.Paths().Manifest, libBaseManifest("en-US"))
		path := filepath.Join(root, "empty-locales.csv")
		report, err := m2.ExportTable(path)
		if err != nil {
			t.Fatalf("ExportTable no locales: %v", err)
		}
		if report.Rows != 0 || len(report.Locales) != 0 {
			t.Fatalf("unexpected no-locale export report %+v", report)
		}
		rows := libReadDelimited(t, path, ',')
		if len(rows) != 1 || strings.Join(rows[0], ",") != "tag,variable,source" {
			t.Fatalf("unexpected no-locale export rows %v", rows)
		}

		// Export validates the manifest and reports output creation errors.
		doc := libBaseManifest("en-US")
		doc.SchemaVersion = 4
		libWriteManifest(t, m2.Paths().Manifest, doc)
		_, err = m2.ExportTable(filepath.Join(root, "bad-manifest.csv"))
		libErrContains(t, err, "invalid manifest", "ExportTable invalid manifest")
		libWriteManifest(t, m2.Paths().Manifest, libBaseManifest("en-US"))
		dirPath := filepath.Join(root, "output-dir")
		if err := os.MkdirAll(dirPath, 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := m2.ExportTable(dirPath); err == nil {
			t.Fatal("ExportTable to a directory path must fail")
		}
	})

	t.Run("import edited round trip and ignored columns", func(t *testing.T) {
		m := libTableCatalog(t)
		exportPath := filepath.Join(t.TempDir(), "messages.csv")
		if _, err := m.ExportTable(exportPath); err != nil {
			t.Fatal(err)
		}
		rows := libReadDelimited(t, exportPath, ',')
		for i := range rows {
			if i == 0 {
				rows[i] = append(rows[i], "reviewer_notes")
				continue
			}
			rows[i] = append(rows[i], "ok")
		}
		// row 1: update fr-FR; row 2: update fr-FR and leave zh-CN blank to preserve;
		// row 3: update zh-CN and leave fr-FR unchanged.
		rows[1][4] = "Premier message {name} corrigé"
		rows[2][4] = "Deuxième message corrigé"
		rows[2][5] = ""
		rows[3][5] = "你好 %s 修改"
		editPath := filepath.Join(t.TempDir(), "edited.csv")
		libWriteCSV(t, editPath, ',', rows)
		imported, err := m.ImportTable(editPath)
		if err != nil {
			t.Fatalf("ImportTable: %v", err)
		}
		if imported.Path != editPath || imported.Rows != 3 || imported.Changed != 3 ||
			strings.Join(imported.Locales, ",") != "en-US,fr-FR,zh-CN" ||
			strings.Join(imported.IgnoredColumns, ",") != "reviewer_notes" {
			t.Fatalf("unexpected import report %+v", imported)
		}
		fr := libReadLocale(t, filepath.Join(m.Paths().Locales, "fr-FR.json"))
		zh := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		en := libReadLocale(t, filepath.Join(m.Paths().Locales, "en-US.json"))
		if fr["DrFj"] != "Premier message {name} corrigé" || fr["JF34"] != "Deuxième message corrigé" || fr["JehP"] != "Bonjour %s" {
			t.Fatalf("unexpected fr-FR after import %v", fr)
		}
		if zh["DrFj"] != "你好，{name}" || zh["JF34"] != "第二条" || zh["JehP"] != "你好 %s 修改" {
			t.Fatalf("blank cell overwrote or update failed zh-CN: %v", zh)
		}
		if en["DrFj"] != "Hello, {name}" || en["JF34"] != "Second message" || en["JehP"] != "Hello %s" {
			t.Fatalf("unexpected en-US after import %v", en)
		}
		again, err := m.ImportTable(editPath)
		if err != nil {
			t.Fatalf("second ImportTable: %v", err)
		}
		if again.Rows != 3 || again.Changed != 0 {
			t.Fatalf("second import should be idempotent: %+v", again)
		}
		// Re-export and verify the edited values are reflected.
		reexport := filepath.Join(t.TempDir(), "re-export.csv")
		if _, err := m.ExportTable(reexport); err != nil {
			t.Fatal(err)
		}
		rows = libReadDelimited(t, reexport, ',')
		if rows[1][4] != "Premier message {name} corrigé" || rows[2][4] != "Deuxième message corrigé" || rows[3][5] != "你好 %s 修改" {
			t.Fatalf("re-export did not reflect import: %v", rows)
		}
		libCheckClean(t, m, "after table import")
	})

	t.Run("import TSV BOM headers and blanks", func(t *testing.T) {
		m := libTableCatalog(t)
		tsvPath := filepath.Join(t.TempDir(), "messages.tsv")
		rows := [][]string{
			{"tag", "source", "fr-FR", "de-DE"},
			{"DrFj", "Hello, {name}", "Bonjour {name} TSV", "Hallo"},
			{"JF34", "Second message", "", ""},
		}
		libWriteCSV(t, tsvPath, '\t', rows)
		report, err := m.ImportTable(tsvPath)
		if err != nil {
			t.Fatalf("ImportTable TSV: %v", err)
		}
		if report.Rows != 2 || report.Changed != 1 || strings.Join(report.Locales, ",") != "fr-FR" ||
			strings.Join(report.IgnoredColumns, ",") != "de-DE" {
			t.Fatalf("unexpected TSV import report %+v", report)
		}
		fr := libReadLocale(t, filepath.Join(m.Paths().Locales, "fr-FR.json"))
		if fr["DrFj"] != "Bonjour {name} TSV" || fr["JF34"] != "Deuxième message" || fr["JehP"] != "Bonjour %s" {
			t.Fatalf("unexpected fr-FR after TSV import %v", fr)
		}
		if _, err := os.Stat(filepath.Join(m.Paths().Locales, "de-DE.json")); !os.IsNotExist(err) {
			t.Fatalf("unknown locale column created de-DE file: %v", err)
		}
		libCheckClean(t, m, "after TSV import")

		// Uppercase .TSV is still tab separated.
		upperTSV := filepath.Join(t.TempDir(), "messages.TSV")
		libWriteCSV(t, upperTSV, '\t', [][]string{
			{"tag", "source", "zh-CN"},
			{"DrFj", "Hello, {name}", "新译文 {name}"},
		})
		report, err = m.ImportTable(upperTSV)
		if err != nil {
			t.Fatalf("ImportTable .TSV: %v", err)
		}
		if report.Rows != 1 || report.Changed != 1 || strings.Join(report.Locales, ",") != "zh-CN" {
			t.Fatalf("unexpected .TSV report %+v", report)
		}
		zh := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		if zh["DrFj"] != "新译文 {name}" {
			t.Fatalf("uppercase .TSV did not parse tab-separated columns: %v", zh)
		}

		// UTF-8 BOM, case-insensitive/trimmed headers, variable/key aliases and
		// blank/short/extra rows.
		bomPath := filepath.Join(t.TempDir(), "bom.csv")
		libWriteCSV(t, bomPath, ',', [][]string{
			{"TAG", " Source ", " zh-CN ", "variable", "key", "notes"},
			{"DrFj", "Hello, {name}", "BOM 译文 {name}", "ignored var", "ignored key", "note"},
			{"   ", "ignored", "ignored", "", "", ""},
			{"JF34"},
			{"JehP", "Hello %s", "BOM 你好 %s", "", "", ""},
		})
		raw := []byte(libReadFile(t, bomPath))
		libWriteFile(t, bomPath, "\ufeff"+string(raw))
		report, err = m.ImportTable(bomPath)
		if err != nil {
			t.Fatalf("ImportTable BOM: %v", err)
		}
		if report.Rows != 3 || report.Changed != 2 || strings.Join(report.Locales, ",") != "zh-CN" ||
			strings.Join(report.IgnoredColumns, ",") != "notes" {
			t.Fatalf("unexpected BOM import report %+v", report)
		}
		zh = libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		if zh["DrFj"] != "BOM 译文 {name}" || zh["JF34"] != "第二条" || zh["JehP"] != "BOM 你好 %s" {
			t.Fatalf("unexpected zh-CN after BOM import %v", zh)
		}
		libCheckClean(t, m, "after BOM import")

		// Source column is optional; header-only and blank-cell imports succeed.
		noSource := filepath.Join(t.TempDir(), "no-source.csv")
		if err := m.NewLocale("en-GB"); err != nil {
			t.Fatal(err)
		}
		libWriteCSV(t, noSource, ',', [][]string{
			{"tag", "en-GB"},
			{"DrFj", "Hi there {name}"},
			{"JF34", "Second"},
			{"JehP", "Hello %s"},
		})
		report, err = m.ImportTable(noSource)
		if err != nil {
			t.Fatalf("ImportTable without source column: %v", err)
		}
		if report.Rows != 3 || report.Changed != 3 {
			t.Fatalf("unexpected no-source report %+v", report)
		}
		headerOnly := filepath.Join(t.TempDir(), "header-only.csv")
		libWriteCSV(t, headerOnly, ',', [][]string{{"tag", "zh-CN"}})
		report, err = m.ImportTable(headerOnly)
		if err != nil || report.Rows != 0 || report.Changed != 0 {
			t.Fatalf("header-only import: report=%+v err=%v", report, err)
		}
		libCheckClean(t, m, "after no-source and header-only imports")
	})

	t.Run("import validation errors are atomic", func(t *testing.T) {
		m := libTableCatalog(t)
		if err := m.NewLocale("en-GB"); err != nil {
			t.Fatal(err)
		}
		unknownTag := libTagCodec(t, libTestSeed).TagForSlot(999999)
		if _, ok := libTagCodec(t, libTestSeed).SlotForTag(unknownTag); !ok {
			t.Fatalf("unknown tag fixture %q is malformed", unknownTag)
		}
		dir := t.TempDir()
		cases := []struct {
			name    string
			rows    [][]string
			wantErr string
		}{
			{
				"source mismatch",
				[][]string{
					{"tag", "source", "fr-FR"},
					{"DrFj", "Wrong source", "Mauvais"},
				},
				"source column does not match",
			},
			{
				"unknown tag",
				[][]string{
					{"tag", "source", "fr-FR"},
					{unknownTag, "Unknown", "Inconnu"},
				},
				"unknown message tag",
			},
			{
				"duplicate tag",
				[][]string{
					{"tag", "source", "fr-FR"},
					{"DrFj", "Hello, {name}", "Premier {name}"},
					{"DrFj", "Hello, {name}", "Deuxième {name}"},
				},
				"duplicate message tag",
			},
			{
				"primary locale mismatch",
				[][]string{
					{"tag", "source", "en-US"},
					{"DrFj", "Hello, {name}", "Different"},
				},
				"en-US translation must equal canonical source",
			},
			{
				"CJK in en-GB",
				[][]string{
					{"tag", "source", "en-GB"},
					{"DrFj", "Hello, {name}", "Bad 中文"},
				},
				"CJK in en* translation",
			},
			{
				"fmt verb count mismatch",
				[][]string{
					{"tag", "source", "fr-FR"},
					{"JehP", "Hello %s", "Bonjour"},
				},
				"fmt verb count mismatch",
			},
			{
				"fmt verb order mismatch",
				[][]string{
					{"tag", "source", "fr-FR"},
					{"JehP", "Hello %s", "%d"},
				},
				"fmt verb order mismatch",
			},
			{
				"valid first row then invalid second row",
				[][]string{
					{"tag", "source", "fr-FR"},
					{"DrFj", "Hello, {name}", "Changed OK {name}"},
					{"JehP", "Hello %s", "%d"},
				},
				"line 3: fr-FR tag JehP: fmt verb order mismatch",
			},
			{
				"placeholder count mismatch",
				[][]string{
					{"tag", "source", "fr-FR"},
					{"DrFj", "Hello, {name}", "Bonjour"},
				},
				"placeholder count mismatch",
			},
			{
				"placeholder order mismatch",
				[][]string{
					{"tag", "source", "fr-FR"},
					{"DrFj", "Hello, {name}", "Bonjour {other}"},
				},
				"placeholder order mismatch",
			},
			{
				"duplicate tag column",
				[][]string{
					{"tag", "tag", "zh-CN"},
					{"DrFj", "DrFj", "x"},
				},
				"duplicate tag column",
			},
			{
				"duplicate source column",
				[][]string{
					{"tag", "source", "source", "zh-CN"},
					{"DrFj", "Hello, {name}", "Hello, {name}", "x"},
				},
				"duplicate source column",
			},
			{
				"duplicate locale column",
				[][]string{
					{"tag", "zh-CN", "zh-CN"},
					{"DrFj", "x", "y"},
				},
				"duplicate locale column",
			},
			{
				"missing tag column",
				[][]string{
					{"source", "zh-CN"},
					{"Hello, {name}", "x"},
				},
				"table header must contain a tag column",
			},
			{
				"no matching locale columns",
				[][]string{
					{"tag", "source"},
					{"DrFj", "Hello, {name}"},
				},
				"table has no matching locale columns",
			},
			{
				"only unknown locale columns",
				[][]string{
					{"tag", "de-DE"},
					{"DrFj", "Hallo"},
				},
				"table has no matching locale columns",
			},
		}
		snapshot := func() map[string]string {
			out := map[string]string{}
			for _, locale := range []string{"en-US", "en-GB", "fr-FR", "zh-CN"} {
				path := filepath.Join(m.Paths().Locales, locale+".json")
				out[locale] = libReadFile(t, path)
			}
			return out
		}
		before := snapshot()
		for i, tc := range cases {
			path := filepath.Join(dir, "case-"+string(rune('a'+i))+".csv")
			libWriteCSV(t, path, ',', tc.rows)
			_, err := m.ImportTable(path)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("%s: expected success, got %v", tc.name, err)
				}
				continue
			}
			libErrContains(t, err, tc.wantErr, tc.name)
			if after := snapshot(); !reflect.DeepEqual(after, before) {
				t.Fatalf("%s modified locale files:\nbefore: %v\nafter:  %v", tc.name, before, after)
			}
		}

		// Header-only, empty and malformed tables.
		empty := filepath.Join(dir, "empty.csv")
		libWriteFile(t, empty, "")
		_, err := m.ImportTable(empty)
		libErrContains(t, err, "table is empty", "empty table")
		malformed := filepath.Join(dir, "malformed.csv")
		libWriteFile(t, malformed, "tag,zh-CN\nDrFj,\"unterminated\n")
		_, err = m.ImportTable(malformed)
		libErrContains(t, err, "read table", "malformed CSV")

		// Valid en-GB Latin translations still work.
		valid := filepath.Join(dir, "valid-en.csv")
		libWriteCSV(t, valid, ',', [][]string{
			{"tag", "source", "en-GB"},
			{"DrFj", "Hello, {name}", "Hi there {name}"},
			{"JF34", "Second message", "Second GB"},
			{"JehP", "Hello %s", "Hello %s GB"},
		})
		report, err := m.ImportTable(valid)
		if err != nil {
			t.Fatalf("valid en-GB import: %v", err)
		}
		if report.Changed != 3 || strings.Join(report.Locales, ",") != "en-GB" {
			t.Fatalf("unexpected valid en import report %+v", report)
		}
		libCheckClean(t, m, "after valid en-GB import")
	})

	t.Run("uppercase EN-US import column cjk guard", func(t *testing.T) {
		// Use a non-English primary locale so EN-US.json can coexist with the
		// source locale even on case-insensitive filesystems.
		root := t.TempDir()
		m := ai18n.New(root)
		m.GoOutput = "none"
		if _, err := m.InitWithSeed("zh-CN", libTestSeed); err != nil {
			t.Fatal(err)
		}
		if err := m.NewLocale("EN-US"); err != nil {
			t.Fatal(err)
		}
		if err := m.NewLocale("en-GB"); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "保存", nil)
		dir := t.TempDir()
		cjkTable := filepath.Join(dir, "cjk.csv")
		libWriteCSV(t, cjkTable, ',', [][]string{
			{"tag", "source", "EN-US"},
			{info.Tag, "保存", "Bad 中文"},
		})
		_, err := m.ImportTable(cjkTable)
		libErrContains(t, err, "CJK in en* translation", "uppercase EN-US import CJK")
		if values := libReadLocale(t, filepath.Join(m.Paths().Locales, "EN-US.json")); values[info.Tag] != "" {
			t.Fatalf("failed uppercase CJK import modified EN-US: %v", values)
		}
		validTable := filepath.Join(dir, "valid-en.csv")
		libWriteCSV(t, validTable, ',', [][]string{
			{"tag", "source", "EN-US", "en-GB"},
			{info.Tag, "保存", "Saved", "Saved GB"},
		})
		report, err := m.ImportTable(validTable)
		if err != nil {
			t.Fatalf("uppercase EN-US Latin import: %v", err)
		}
		if report.Rows != 1 || report.Changed != 2 || strings.Join(report.Locales, ",") != "EN-US,en-GB" {
			t.Fatalf("unexpected uppercase en import report %+v", report)
		}
		libCheckClean(t, m, "after uppercase EN-US/en-GB import")
	})

	t.Run("import error without manifest", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		path := filepath.Join(root, "table.csv")
		libWriteCSV(t, path, ',', [][]string{{"tag", "zh-CN"}})
		_, err := m.ImportTable(path)
		if err == nil {
			t.Fatal("ImportTable without manifest must fail")
		}
		root2 := libNewRoot(t)
		m2 := ai18n.New(root2)
		libWriteFile(t, m2.Paths().Manifest, "{broken")
		_, err = m2.ImportTable(path)
		libErrContains(t, err, "invalid manifest", "ImportTable invalid manifest")
	})
}

func TestCatalogGenerateTargetsAndAliases(t *testing.T) {
	t.Run("all canonical targets", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		libAddOK(t, m, "Hello World", map[string]string{"zh-CN": "你好世界"})
		libAddOK(t, m, "Alpha", map[string]string{"zh-CN": "阿尔法"})
		libCheckClean(t, m, "generation fixture")

		type targetCase struct {
			lang   string
			output string
			opts   ai18n.CodegenOptions
			want   []string
			order  [2]string
		}
		targets := []targetCase{
			{
				lang: "go", output: "gen/messages.go",
				opts: ai18n.CodegenOptions{Package: "myi18n"},
				want: []string{
					"// Code generated by ai18n for go. DO NOT EDIT.",
					"package myi18n",
					`// EN_JF34_alpha is "Alpha" (JF34) [key=default.alpha].`,
					`const EN_JF34_alpha = "JF34"`,
					`const EN_DrFj_hello_world = "DrFj"`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "python", output: "gen/messages.py",
				want: []string{
					"# Code generated by ai18n for python. DO NOT EDIT.",
					`# Alpha`,
					`EN_JF34_alpha = "JF34"`,
					`EN_DrFj_hello_world = "DrFj"`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "javascript", output: "gen/messages.js",
				want: []string{
					"// Code generated by ai18n. DO NOT EDIT.",
					`/** Alpha [key=default.alpha]. Translations: en-US="Alpha"; zh-CN="阿尔法". */`,
					`export const EN_JF34_alpha = "JF34";`,
					`export const EN_DrFj_hello_world = "DrFj";`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "typescript", output: "gen/messages.ts",
				want: []string{
					"// Code generated by ai18n. DO NOT EDIT.",
					`export const EN_JF34_alpha = "JF34";`,
					`export const EN_DrFj_hello_world = "DrFj";`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "react", output: "gen/messages-react.ts",
				want: []string{
					"// Code generated by ai18n for react. DO NOT EDIT.",
					`import { createContext, createElement, useContext, useMemo, type ReactNode } from "react";`,
					`export const EN_JF34_alpha = "JF34";`,
					`export const EN_DrFj_hello_world = "DrFj";`,
					`const I18nContext = createContext<I18nContextValue>({ locale: "en-US", catalogs: {}, fallbackLocale: "en-US" });`,
					`export function I18nProvider`,
					`export function useI18n()`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "vue", output: "gen/messages-vue.ts",
				want: []string{
					"// Code generated by ai18n for vue. DO NOT EDIT.",
					`import { computed, defineComponent, h, inject, provide, shallowRef, type InjectionKey, type PropType, type Ref, type VNode } from "vue";`,
					`export const EN_JF34_alpha = "JF34";`,
					`export const I18nInjectionKey: InjectionKey<I18nContext> = Symbol.for("ai18n");`,
					`export function createI18n(`,
					`export function provideI18n(i18n: I18nContext): void {`,
					`export function useI18n(): I18nContext {`,
					`fallbackLocale = "en-US",`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "angular", output: "gen/messages-angular.ts",
				want: []string{
					"// Code generated by ai18n for angular. DO NOT EDIT.",
					`import { Injectable } from "@angular/core";`,
					`export const EN_JF34_alpha = "JF34";`,
					`export const EN_DrFj_hello_world = "DrFj";`,
					`@Injectable({ providedIn: "root" })`,
					`export class I18nService {`,
					`t(key: string, params?: Record<string, string | number>): string`,
					`fallbackLocale = "en-US";`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "rust", output: "gen/messages.rs",
				want: []string{
					"// Code generated by ai18n for rust. DO NOT EDIT.",
					`#![allow(non_upper_case_globals)]`,
					`pub const EN_JF34_alpha: &str = "JF34";`,
					`pub const EN_DrFj_hello_world: &str = "DrFj";`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "php", output: "gen/Messages.php",
				opts: ai18n.CodegenOptions{Namespace: `\App\I18n\`, Class: "Messages"},
				want: []string{
					"<?php",
					"declare(strict_types=1);",
					"namespace App\\I18n;",
					"final class Messages",
					`public const EN_JF34_alpha = "JF34";`,
					`public const EN_DrFj_hello_world = "DrFj";`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "java", output: "gen/Messages.java",
				opts: ai18n.CodegenOptions{Package: "com.example.i18n", Class: "Messages"},
				want: []string{
					"package com.example.i18n;",
					"// Code generated by ai18n for java. DO NOT EDIT.",
					"public final class Messages {",
					"    private Messages() {}",
					`public static final String EN_JF34_alpha = "JF34";`,
					`public static final String EN_DrFj_hello_world = "DrFj";`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "csharp", output: "gen/Messages.cs",
				opts: ai18n.CodegenOptions{Namespace: "App.I18n", Class: "Messages"},
				want: []string{
					"// <auto-generated>",
					"// Code generated by ai18n for csharp. DO NOT EDIT.",
					"// </auto-generated>",
					"namespace App.I18n",
					"public static class Messages",
					`public const string EN_JF34_alpha = "JF34";`,
					`public const string EN_DrFj_hello_world = "DrFj";`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "ruby", output: "gen/messages.rb",
				want: []string{
					"# Code generated by ai18n for ruby. DO NOT EDIT.",
					`EN_JF34_alpha = "JF34"`,
					`EN_DrFj_hello_world = "DrFj"`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "kotlin", output: "gen/Messages.kt",
				opts: ai18n.CodegenOptions{Package: "com.example.i18n", Class: "Messages"},
				want: []string{
					"package com.example.i18n",
					"// Code generated by ai18n for kotlin. DO NOT EDIT.",
					"object Messages {",
					`const val EN_JF34_alpha = "JF34"`,
					`const val EN_DrFj_hello_world = "DrFj"`,
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
			{
				lang: "swift", output: "gen/Messages.swift",
				opts: ai18n.CodegenOptions{Class: "Messages"},
				want: []string{
					"import Foundation",
					"// Code generated by ai18n for swift. DO NOT EDIT.",
					"public enum Messages {",
					`public static let EN_JF34_alpha = "JF34"`,
					`public static let EN_DrFj_hello_world = "DrFj"`,
					"public enum I18n {",
				},
				order: [2]string{"EN_JF34_alpha", "EN_DrFj_hello_world"},
			},
		}
		for _, tc := range targets {
			t.Run(tc.lang, func(t *testing.T) {
				opts := tc.opts
				opts.Language = tc.lang
				opts.Output = tc.output
				path, err := m.Generate(opts)
				if err != nil {
					t.Fatalf("Generate(%s): %v", tc.lang, err)
				}
				if want := filepath.Join(root, tc.output); path != want {
					t.Fatalf("Generate(%s) path = %q, want %q", tc.lang, path, want)
				}
				raw := libReadFile(t, path)
				for _, want := range tc.want {
					libContains(t, raw, want, tc.lang+" output")
				}
				if idx0, idx1 := strings.Index(raw, tc.order[0]), strings.Index(raw, tc.order[1]); idx0 < 0 || idx1 < 0 || idx0 >= idx1 {
					t.Fatalf("%s output is not sorted by source: %d vs %d\n%s", tc.lang, idx0, idx1, raw)
				}
				libNotContains(t, raw, "Absent message", tc.lang+" output")
			})
		}
	})

	t.Run("aliases match canonical output", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		libAddOK(t, m, "Hello World", map[string]string{"zh-CN": "你好世界"})
		libAddOK(t, m, "Alpha", map[string]string{"zh-CN": "阿尔法"})
		pairs := [][2]string{
			{"javascript", "js"},
			{"typescript", "ts"},
			{"csharp", "cs"},
			{"csharp", "c#"},
			{"ruby", "rb"},
			{"kotlin", "kt"},
		}
		for i, pair := range pairs {
			canonicalPath, err := m.Generate(ai18n.CodegenOptions{Language: pair[0], Output: "gen/canonical-" + string(rune('a'+i)) + ".txt"})
			if err != nil {
				t.Fatalf("Generate canonical %s: %v", pair[0], err)
			}
			aliasPath, err := m.Generate(ai18n.CodegenOptions{Language: pair[1], Output: "gen/alias-" + string(rune('a'+i)) + ".txt"})
			if err != nil {
				t.Fatalf("Generate alias %s: %v", pair[1], err)
			}
			canonical := libReadFile(t, canonicalPath)
			alias := libReadFile(t, aliasPath)
			if canonical != alias {
				t.Fatalf("alias %s differs from %s:\ncanonical:\n%s\nalias:\n%s", pair[1], pair[0], canonical, alias)
			}
		}
		// Language names are trimmed and case-insensitive.
		basePath, err := m.Generate(ai18n.CodegenOptions{Language: "python", Output: "gen/case-python.py"})
		if err != nil {
			t.Fatal(err)
		}
		casePath, err := m.Generate(ai18n.CodegenOptions{Language: "  PYTHON  ", Output: "gen/case-python-upper.py"})
		if err != nil {
			t.Fatalf("Generate mixed-case language: %v", err)
		}
		if libReadFile(t, basePath) != libReadFile(t, casePath) {
			t.Fatal("mixed-case target language produced different output")
		}
		csBase, err := m.Generate(ai18n.CodegenOptions{Language: "csharp", Output: "gen/case-cs.cs", Namespace: "App.I18n"})
		if err != nil {
			t.Fatal(err)
		}
		csUpper, err := m.Generate(ai18n.CodegenOptions{Language: "CS", Output: "gen/case-cs-upper.cs", Namespace: "App.I18n"})
		if err != nil {
			t.Fatalf("Generate CS: %v", err)
		}
		if libReadFile(t, csBase) != libReadFile(t, csUpper) {
			t.Fatal("uppercase CS alias produced different output")
		}
	})

	t.Run("target defaults requirements and errors", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		checks := []struct {
			lang string
			opts ai18n.CodegenOptions
			want []string
			not  []string
		}{
			{
				"go", ai18n.CodegenOptions{},
				[]string{"package i18n", `const EN_DrFj_hello = "DrFj"`}, nil,
			},
			{
				"php", ai18n.CodegenOptions{},
				[]string{"final class Messages", `public const EN_DrFj_hello = "DrFj";`},
				[]string{"namespace "},
			},
			{
				"php", ai18n.CodegenOptions{Namespace: "Acme\\I18n", Class: "Keys"},
				[]string{"namespace Acme\\I18n;", "final class Keys"}, nil,
			},
			{
				"java", ai18n.CodegenOptions{},
				[]string{"public final class Messages", "    private Messages() {}"},
				[]string{"package "},
			},
			{
				"java", ai18n.CodegenOptions{Package: "org.acme", Class: "Keys"},
				[]string{"package org.acme;", "public final class Keys"}, nil,
			},
			{
				"csharp", ai18n.CodegenOptions{},
				[]string{"public static class Messages", `public const string EN_DrFj_hello = "DrFj";`},
				[]string{"namespace "},
			},
			{
				"csharp", ai18n.CodegenOptions{Namespace: "Acme.I18n", Class: "Keys"},
				[]string{"namespace Acme.I18n", "public static class Keys"}, nil,
			},
			{
				"kotlin", ai18n.CodegenOptions{},
				[]string{"object Messages", `const val EN_DrFj_hello = "DrFj"`},
				[]string{"package "},
			},
			{
				"kotlin", ai18n.CodegenOptions{Package: "org.acme", Class: "Keys"},
				[]string{"package org.acme", "object Keys"}, nil,
			},
			{
				"swift", ai18n.CodegenOptions{},
				[]string{"public enum Messages", `public static let EN_DrFj_hello = "DrFj"`, "public enum I18n"},
				[]string{"package "},
			},
			{
				"swift", ai18n.CodegenOptions{Class: "Keys"},
				[]string{"public enum Keys", `public static let EN_DrFj_hello = "DrFj"`}, nil,
			},
		}
		for i, tc := range checks {
			opts := tc.opts
			opts.Language = tc.lang
			opts.Output = "gen/default-" + string(rune('a'+i)) + ".txt"
			path, err := m.Generate(opts)
			if err != nil {
				t.Fatalf("Generate %s defaults: %v", tc.lang, err)
			}
			raw := libReadFile(t, path)
			for _, want := range tc.want {
				libContains(t, raw, want, tc.lang+" defaults")
			}
			for _, unwanted := range tc.not {
				libNotContains(t, raw, unwanted, tc.lang+" defaults")
			}
		}

		_, err := m.Generate(ai18n.CodegenOptions{Language: "go"})
		libErrContains(t, err, "output path is required", "Generate missing output")
		_, err = m.Generate(ai18n.CodegenOptions{Language: "go", Output: "   "})
		libErrContains(t, err, "output path is required", "Generate blank output")
		_, err = m.Generate(ai18n.CodegenOptions{Language: "cobol", Output: "gen/x.cob"})
		libErrContains(t, err, `unsupported target language "cobol"`, "Generate unsupported")
		libErrContains(t, err, "supported: go, go_runtime, namespace_manifest, python, javascript, typescript, react, vue, angular, rust, php, java, csharp, ruby, kotlin, swift", "Generate supported list")
		_, err = m.Generate(ai18n.CodegenOptions{Language: "", Output: "gen/x.txt"})
		libErrContains(t, err, `unsupported target language ""`, "Generate empty language")

		// Absolute output paths are honored directly.
		absDir := t.TempDir()
		absOut := filepath.Join(absDir, "abs-gen", "messages.py")
		gotPath, err := m.Generate(ai18n.CodegenOptions{Language: "python", Output: absOut})
		if err != nil {
			t.Fatalf("Generate absolute: %v", err)
		}
		if gotPath != absOut {
			t.Fatalf("absolute path returned %q, want %q", gotPath, absOut)
		}
		libContains(t, libReadFile(t, absOut), `EN_DrFj_hello = "DrFj"`, "absolute output")

		// Missing/invalid manifests fail before writing output.
		bad := ai18n.New(t.TempDir())
		if _, err := bad.Generate(ai18n.CodegenOptions{Language: "go", Output: "gen/x.go"}); err == nil {
			t.Fatal("Generate without manifest must fail")
		}
		badRoot := libNewRoot(t)
		badManifest := ai18n.New(badRoot)
		libWriteFile(t, badManifest.Paths().Manifest, "{broken")
		if _, err := badManifest.Generate(ai18n.CodegenOptions{Language: "go", Output: "gen/x.go"}); err == nil {
			t.Fatal("Generate with invalid manifest must fail")
		}
	})

	t.Run("CJK identifiers keep original words in every target", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("zh-CN", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "保存成功", map[string]string{"en-US": "Saved successfully"})
		if info.Tag != "DrFj" || info.VarName != "CN_DrFj_保存成功" {
			t.Fatalf("unexpected info %+v", info)
		}
		languages := []struct {
			lang  string
			ident string
		}{
			{"go", "CN_DrFj_保存成功"},
			{"python", "CN_DrFj_保存成功"},
			{"javascript", "CN_DrFj_保存成功"},
			{"js", "CN_DrFj_保存成功"},
			{"typescript", "CN_DrFj_保存成功"},
			{"ts", "CN_DrFj_保存成功"},
			{"react", "CN_DrFj_保存成功"},
			{"vue", "CN_DrFj_保存成功"},
			{"angular", "CN_DrFj_保存成功"},
			{"rust", "CN_DrFj_保存成功"},
			{"php", "CN_DrFj_保存成功"},
			{"java", "CN_DrFj_保存成功"},
			{"csharp", "CN_DrFj_保存成功"},
			{"cs", "CN_DrFj_保存成功"},
			{"c#", "CN_DrFj_保存成功"},
			{"ruby", "CN_DrFj_保存成功"},
			{"rb", "CN_DrFj_保存成功"},
			{"kotlin", "CN_DrFj_保存成功"},
			{"kt", "CN_DrFj_保存成功"},
			{"swift", "CN_DrFj_保存成功"},
		}
		for i, tc := range languages {
			out := filepath.ToSlash(filepath.Join("gen", "zh-"+string(rune('a'+i))+".txt"))
			path, err := m.Generate(ai18n.CodegenOptions{Language: tc.lang, Output: out})
			if err != nil {
				t.Fatalf("Generate %s: %v", tc.lang, err)
			}
			raw := libReadFile(t, path)
			libContains(t, raw, tc.ident, tc.lang+" CJK ident")
			libContains(t, raw, `"DrFj"`, tc.lang+" CJK tag")
		}
		reactPath, err := m.Generate(ai18n.CodegenOptions{Language: "react", Output: "gen/zh-react.ts"})
		if err != nil {
			t.Fatal(err)
		}
		reactRaw := libReadFile(t, reactPath)
		libContains(t, reactRaw, `createContext<I18nContextValue>({ locale: "zh-CN", catalogs: {}, fallbackLocale: "zh-CN" })`, "react zh fallback")
		libContains(t, reactRaw, `fallbackLocale: props.fallbackLocale || "zh-CN"`, "react provider zh fallback")
		libNotContains(t, reactRaw, `"en-US"`, "react zh fallback")
		vuePath, err := m.Generate(ai18n.CodegenOptions{Language: "vue", Output: "gen/zh-vue.ts"})
		if err != nil {
			t.Fatal(err)
		}
		vueRaw := libReadFile(t, vuePath)
		libContains(t, vueRaw, `fallbackLocale = "zh-CN"`, "vue zh fallback")
		libNotContains(t, vueRaw, `"en-US"`, "vue zh fallback")

		jaRoot := t.TempDir()
		ja := ai18n.New(jaRoot)
		if _, err := ja.InitWithSeed("ja-JP", libTestSeed); err != nil {
			t.Fatal(err)
		}
		libAddOK(t, ja, "こんにちは", nil)
		goPath, err := ja.Generate(ai18n.CodegenOptions{Language: "go", Output: "gen/ja.go"})
		if err != nil {
			t.Fatal(err)
		}
		libContains(t, libReadFile(t, goPath), `const JP_DrFj_こんにちは = "DrFj"`, "ja go ident")
		pyPath, err := ja.Generate(ai18n.CodegenOptions{Language: "python", Output: "gen/ja.py"})
		if err != nil {
			t.Fatal(err)
		}
		libContains(t, libReadFile(t, pyPath), `JP_DrFj_こんにちは = "DrFj"`, "ja python ident")
	})

	t.Run("Go generate output differs from messages_gen.go", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		keyFile := libReadFile(t, m.Paths().GoOutput)
		libContains(t, keyFile, "// Code generated by ai18n. DO NOT EDIT.", "messages_gen header")
		libContains(t, keyFile, "package i18n", "messages_gen package")
		libContains(t, keyFile, `EN_DrFj_hello = MessageKey{source: "Hello", tag: "DrFj"}`, "messages_gen key")
		goPath, err := m.Generate(ai18n.CodegenOptions{Language: "go", Output: "gen/messages.go"})
		if err != nil {
			t.Fatal(err)
		}
		goRaw := libReadFile(t, goPath)
		libContains(t, goRaw, "// Code generated by ai18n for go. DO NOT EDIT.", "generate go header")
		libContains(t, goRaw, `const EN_DrFj_hello = "DrFj"`, "generate go const")
		libNotContains(t, goRaw, "MessageKey{", "generate go const")
		// Generating a target does not overwrite messages_gen.go.
		if libReadFile(t, m.Paths().GoOutput) != keyFile {
			t.Fatal("Generate(go) modified messages_gen.go")
		}
	})
}

func TestCatalogConfiguredGenerationAndStaleness(t *testing.T) {
	t.Run("auto regenerate update generate all and stale detection", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		cfg := ai18n.Config{
			SchemaVersion: 1,
			Generate: []ai18n.CodegenTarget{
				{Language: "python", Output: "gen/config-python.py"},
				{Language: "vue", Output: "gen/config-vue.ts"},
				{Language: "java", Output: "gen/ConfigKeys.java", Package: "com.example.i18n", Class: "ConfigKeys"},
			},
		}
		configPath := filepath.Join(root, ai18n.ConfigFile)
		if err := ai18n.SaveConfig(configPath, cfg); err != nil {
			t.Fatal(err)
		}
		loaded, err := ai18n.LoadConfig(configPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := m.ApplyConfig(loaded); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		tag := info.Tag
		pythonPath := filepath.Join(root, "gen", "config-python.py")
		vuePath := filepath.Join(root, "gen", "config-vue.ts")
		javaPath := filepath.Join(root, "gen", "ConfigKeys.java")
		goPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
		for _, tc := range []struct {
			path string
			want []string
		}{
			{pythonPath, []string{tag, "EN_DrFj_hello"}},
			{vuePath, []string{tag, "createI18n", "EN_DrFj_hello"}},
			{javaPath, []string{tag, "package com.example.i18n;", "public final class ConfigKeys", "EN_DrFj_hello"}},
		} {
			raw := libReadFile(t, tc.path)
			for _, want := range tc.want {
				libContains(t, raw, want, "auto-generated "+tc.path)
			}
		}
		libCheckClean(t, m, "after Add auto-generation")

		// Stale configured targets are detected by Check and refreshed by Update.
		libWriteFile(t, pythonPath, "stale\n")
		libWriteFile(t, javaPath, "stale\n")
		report, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(report.Violations, "\n")
		libContains(t, joined, "generated python interface "+pythonPath+" is stale or missing", "stale python")
		libContains(t, joined, "generated java interface "+javaPath+" is stale or missing", "stale java")
		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update refresh targets: %v", err)
		}
		if update.Messages != 1 || update.Usages != 0 || update.Vars != 1 {
			t.Fatalf("unexpected Update report %+v", update)
		}
		libContains(t, libReadFile(t, pythonPath), tag, "Update python")
		libContains(t, libReadFile(t, javaPath), tag, "Update java")
		libCheckClean(t, m, "after Update refresh")

		// Stale Go and configured targets reported individually; GenerateAll refreshes all.
		libWriteFile(t, goPath, "stale\n")
		libWriteFile(t, vuePath, "stale\n")
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		joined = strings.Join(report.Violations, "\n")
		libContains(t, joined, "messages_gen.go is stale or missing", "stale go")
		libContains(t, joined, "generated vue interface "+vuePath+" is stale or missing", "stale vue")
		all, err := m.GenerateAll()
		if err != nil {
			t.Fatalf("GenerateAll: %v", err)
		}
		wantAll := []string{goPath, pythonPath, vuePath, javaPath}
		if !reflect.DeepEqual(all, wantAll) {
			t.Fatalf("GenerateAll paths = %v, want %v", all, wantAll)
		}
		libContains(t, libReadFile(t, goPath), `EN_DrFj_hello = MessageKey{source: "Hello", tag: "DrFj"}`, "GenerateAll go")
		libContains(t, libReadFile(t, vuePath), tag, "GenerateAll vue")
		libCheckClean(t, m, "after GenerateAll")

		configured, err := m.GenerateConfigured()
		if err != nil {
			t.Fatalf("GenerateConfigured: %v", err)
		}
		if !reflect.DeepEqual(configured, []string{pythonPath, vuePath, javaPath}) {
			t.Fatalf("GenerateConfigured paths = %v", configured)
		}

		// With go_output disabled, GenerateAll only refreshes configured targets.
		m.GoOutput = "none"
		all, err = m.GenerateAll()
		if err != nil {
			t.Fatalf("GenerateAll with GoOutput none: %v", err)
		}
		if !reflect.DeepEqual(all, []string{pythonPath, vuePath, javaPath}) {
			t.Fatalf("GenerateAll with GoOutput none = %v", all)
		}
		libCheckClean(t, m, "with GoOutput disabled")
	})

	t.Run("no targets and empty manager behavior", func(t *testing.T) {
		m := ai18n.New(t.TempDir())
		_, err := m.GenerateConfigured()
		libErrContains(t, err, "no generate targets configured", "GenerateConfigured no targets")
		m.GoOutput = "none"
		all, err := m.GenerateAll()
		if err != nil {
			t.Fatalf("GenerateAll no targets disabled Go: %v", err)
		}
		if len(all) != 0 {
			t.Fatalf("GenerateAll no targets disabled Go = %v, want empty", all)
		}

		root := t.TempDir()
		m2 := ai18n.New(root)
		if _, err := m2.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		goOnly, err := m2.GenerateAll()
		if err != nil {
			t.Fatalf("GenerateAll go only: %v", err)
		}
		want := []string{filepath.Join(root, "backend", "i18n", "messages_gen.go")}
		if !reflect.DeepEqual(goOnly, want) {
			t.Fatalf("GenerateAll go only = %v, want %v", goOnly, want)
		}
		libCheckClean(t, m2, "after GenerateAll go only")
	})

	t.Run("unsupported and invalid configured targets", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		m.GoOutput = "none"
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		m.CodegenTargets = []ai18n.CodegenTarget{{Language: "cobol", Output: "gen/x.cob"}}
		report, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(report.Violations, "\n")
		libContains(t, joined, "codegen cobol:", "unsupported codegen check")
		libContains(t, joined, `unsupported target language "cobol"`, "unsupported codegen check")
		_, err = m.GenerateConfigured()
		libErrContains(t, err, `unsupported target language "cobol"`, "GenerateConfigured unsupported")
		_, err = m.GenerateAll()
		libErrContains(t, err, `unsupported target language "cobol"`, "GenerateAll unsupported")

		m.CodegenTargets = []ai18n.CodegenTarget{{Language: "python"}}
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		joined = strings.Join(report.Violations, "\n")
		libContains(t, joined, "codegen python:", "missing output check")
		libContains(t, joined, "output path is required", "missing output check")
		_, err = m.GenerateConfigured()
		libErrContains(t, err, "output path is required", "GenerateConfigured missing output")
	})
}

func TestCatalogGoSourceScanning(t *testing.T) {
	t.Run("custom dirs imports aliases skip rules and locations", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		m.GoOutput = filepath.Join("pkg", "i18n", "messages_gen.go")
		m.GoSourceDirs = []string{"pkg"}
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		if info.Tag != "DrFj" || info.VarName != "EN_DrFj_hello" {
			t.Fatalf("unexpected info %+v", info)
		}
		genPath := filepath.Join(root, "pkg", "i18n", "messages_gen.go")
		if m.Paths().GoOutput != genPath {
			t.Fatalf("custom GoOutput = %q, want %q", m.Paths().GoOutput, genPath)
		}
		libContains(t, libReadFile(t, genPath), `EN_DrFj_hello = MessageKey{source: "Hello", tag: "DrFj"}`, "custom Go gen")

		libWriteGo(t, root, "pkg/server/handler.go", `package server

import "example.com/app/pkg/i18n"

var _ = i18n.EN_DrFj_hello
var _ = i18n.EN_DrFj_hello
`)
		libWriteGo(t, root, "pkg/plain/plain.go", `package plain

import "i18n"

var _ = i18n.EN_DrFj_hello
`)
		libWriteGo(t, root, "pkg/alias/alias.go", `package alias

import tr "example.com/app/pkg/i18n"

var _ = tr.EN_DrFj_hello
`)
		// Non-matching imports are ignored, even when aliased as i18n or using EN_* variables.
		libWriteGo(t, root, "pkg/other/other.go", `package other

import "example.com/app/pkg/i18nx"

var _ = i18nx.EN_DrFj_hello
var _ = i18nx.M("not the i18n package")
`)
		libWriteGo(t, root, "pkg/other2/other2.go", `package other2

import "example.com/app/pkg/noti18n"

var _ = noti18n.EN_DrFj_hello
`)
		libWriteGo(t, root, "pkg/other3/other3.go", `package other3

import i18n "example.com/app/other"

var _ = i18n.EN_DrFj_hello
var _ = i18n.M("wrong path")
`)
		libWriteGo(t, root, "pkg/other4/other4.go", `package other4

import "example.com/foo/i18n/v2"

var _ = i18n.EN_DrFj_hello
`)
		skipDirs := []string{"vendor", ".hidden", "testdata", "rpc", "db", "node_modules", "dist", "build", "tmp", ".git"}
		for i, dir := range skipDirs {
			libWriteGo(t, root, filepath.ToSlash(filepath.Join("pkg", dir, "skip.go")),
				"package skipped\n\nimport \"example.com/app/pkg/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\nvar _ = i18n.M(\"should not be scanned "+string(rune('a'+i))+"\")\n")
		}
		// The base pkg/i18n directory is skipped like the default i18n directory.
		libWriteGo(t, root, "pkg/i18n/extra.go", `package i18n

import "example.com/app/pkg/i18n"

var _ = i18n.EN_DrFj_hello
var _ = i18n.M("should not be scanned in i18n dir")
`)
		libWriteGo(t, root, "pkg/testfile/x_test.go", `package testfile

import "example.com/app/pkg/i18n"

var _ = i18n.EN_DrFj_hello
var _ = i18n.M("test file literal should be ignored")
`)
		libWriteFile(t, filepath.Join(root, "pkg", "notgo", "readme.txt"), "import \"i18n\"\nvar _ = i18n.M(\"ignored\")\n")
		libWriteFile(t, filepath.Join(root, "pkg", "upper", "UPPER.GO"), "package upper\nimport \"i18n\"\nvar _ = i18n.M(\"ignored\")\n")

		report, err := m.Check()
		if err != nil {
			t.Fatalf("Check before Update: %v", err)
		}
		if report.Usages != 4 || report.Messages != 1 || report.Vars != 1 || report.Unused != 0 {
			t.Fatalf("unexpected pre-update check report %+v", report)
		}
		libViolationsContains(t, report, "manifest locations stale", "pre-update stale locations")
		joined := strings.Join(report.Violations, "\n")
		libNotContains(t, joined, "should not be scanned", "skipped dirs")
		libNotContains(t, joined, "not the i18n package", "non-i18n import")
		libNotContains(t, joined, "wrong path", "alias to non-i18n import")
		libNotContains(t, joined, "unknown message variable", "ignored unknown vars")

		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if update.Messages != 1 || update.Usages != 4 || update.Vars != 1 || len(update.Added) != 0 {
			t.Fatalf("unexpected Update report %+v", update)
		}
		doc := libReadManifest(t, m.Paths().Manifest)
		wantLocations := "pkg/alias/alias.go,pkg/plain/plain.go,pkg/server/handler.go"
		if len(doc.Messages) != 1 || strings.Join(doc.Messages[0].Locations, ",") != wantLocations {
			t.Fatalf("manifest locations = %+v, want %s", doc.Messages, wantLocations)
		}
		report = libCheckClean(t, m, "after Update")
		if report.Usages != 4 || report.Unused != 0 {
			t.Fatalf("unexpected post-update report %+v", report)
		}

		// Duplicate and absolute source dir entries are deduplicated.
		absPkg := filepath.Join(root, "pkg")
		m.GoSourceDirs = []string{"pkg", "./pkg", absPkg, "pkg"}
		report = libCheckClean(t, m, "duplicate source dirs")
		if report.Usages != 4 {
			t.Fatalf("duplicate dirs changed usage count: %+v", report)
		}
		m.GoSourceDirs = []string{"pkg"}

		// Unknown EN_* variables are reported by Check and rejected by Update.
		libWriteGo(t, root, "pkg/bad/bad.go", `package bad

import "example.com/app/pkg/i18n"

var _ = i18n.EN_xxxx_unknown
`)
		beforeManifest := libReadFile(t, m.Paths().Manifest)
		report, err = m.Check()
		if err != nil {
			t.Fatalf("Check with unknown var: %v", err)
		}
		joined = strings.Join(report.Violations, "\n")
		libContains(t, joined, "pkg/bad/bad.go:5 unknown message variable EN_xxxx_unknown", "unknown var violation")
		if report.Usages != 5 {
			t.Fatalf("unknown var usage count = %d, want 5", report.Usages)
		}
		_, err = m.Update()
		libErrContains(t, err, "unknown message variables", "Update unknown var")
		libErrContains(t, err, "pkg/bad/bad.go:5 unknown message variable EN_xxxx_unknown", "Update unknown var detail")
		if after := libReadFile(t, m.Paths().Manifest); after != beforeManifest {
			t.Fatalf("failed Update changed manifest:\nbefore:\n%s\nafter:\n%s", beforeManifest, after)
		}
		if err := os.Remove(filepath.Join(root, "pkg", "bad", "bad.go")); err != nil {
			t.Fatal(err)
		}
		libCheckClean(t, m, "after removing unknown var")

		// Raw literal calls to i18n.M (including aliases) are violations; other
		// calls with non-literal args, wrong arity, other methods or packages
		// are ignored.
		literalPath := filepath.Join(root, "pkg", "literal", "literal.go")
		libWriteGo(t, root, "pkg/literal/literal.go", `package literal

import (
	"example.com/app/pkg/i18n"
	other "example.com/app/other"
	tr "example.com/other/i18n"
)

var _ = i18n.M("literal")
var _ = tr.M("alias literal")
var _ = i18n.M(variable)
var _ = i18n.M("a", "b")
var _ = i18n.M()
var _ = i18n.MN("none")
var _ = other.M("other")
`)
		report, err = m.Check()
		if err != nil {
			t.Fatalf("Check literal calls: %v", err)
		}
		if len(report.Violations) != 2 {
			t.Fatalf("expected 2 literal violations, got %v", report.Violations)
		}
		joined = strings.Join(report.Violations, "\n")
		libContains(t, joined, "pkg/literal/literal.go:9 i18n.M must use a generated message variable, not a string literal", "literal line 9")
		libContains(t, joined, "pkg/literal/literal.go:10 i18n.M must use a generated message variable, not a string literal", "literal line 10")
		libNotContains(t, joined, "alias literal", "literal message text")
		if err := os.RemoveAll(filepath.Dir(literalPath)); err != nil {
			t.Fatal(err)
		}
		libCheckClean(t, m, "after removing literal calls")

		// Unparseable scanned Go files surface as errors.
		libWriteGo(t, root, "pkg/broken/broken.go", "package broken\nfunc (\n")
		_, err = m.Check()
		libErrContains(t, err, "parse", "Check broken source")
		_, err = m.Update()
		libErrContains(t, err, "parse", "Update broken source")
		if err := os.RemoveAll(filepath.Join(root, "pkg", "broken")); err != nil {
			t.Fatal(err)
		}

		// Removing a usage makes locations stale until Update refreshes them.
		if err := os.Remove(filepath.Join(root, "pkg", "alias", "alias.go")); err != nil {
			t.Fatal(err)
		}
		report, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		libViolationsContains(t, report, "manifest locations stale", "stale after removing file")
		update, err = m.Update()
		if err != nil {
			t.Fatalf("Update after removal: %v", err)
		}
		if update.Usages != 3 || update.Messages != 1 || update.Vars != 1 {
			t.Fatalf("unexpected Update after removal %+v", update)
		}
		doc = libReadManifest(t, m.Paths().Manifest)
		if got := strings.Join(doc.Messages[0].Locations, ","); got != "pkg/plain/plain.go,pkg/server/handler.go" {
			t.Fatalf("locations after removal = %q", got)
		}
		libCheckClean(t, m, "after Update following removal")
	})

	t.Run("default source dirs backend and cmd", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		libWriteGo(t, root, "backend/app/a.go", "package app\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n."+info.VarName+"\n")
		libWriteGo(t, root, "cmd/app/main.go", "package main\n\nimport \"i18n\"\n\nvar _ = i18n."+info.VarName+"\n")
		libWriteGo(t, root, "other/web.go", "package web\n\nimport \"example.com/app/i18n\"\n\nvar _ = i18n."+info.VarName+"\nvar _ = i18n.M(\"outside default dirs\")\n")
		libWriteGo(t, root, "internal/vendor/vendor.go", "package vendor\n\nimport \"example.com/app/i18n\"\n\nvar _ = i18n.M(\"vendor\")\n")
		libWriteGo(t, root, "internal/testdata/data.go", "package testdata\n\nimport \"example.com/app/i18n\"\n\nvar _ = i18n.M(\"testdata\")\n")
		libWriteGo(t, root, "cmd/sub/x_test.go", "package sub\n\nimport \"example.com/app/i18n\"\n\nvar _ = i18n.M(\"test\")\n")
		report, err := m.Check()
		if err != nil {
			t.Fatalf("Check: %v", err)
		}
		if report.Usages != 2 {
			t.Fatalf("default dir usages = %d, want 2 (violations=%v)", report.Usages, report.Violations)
		}
		libViolationsContains(t, report, "manifest locations stale", "stale before update")
		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if update.Usages != 2 || update.Messages != 1 || update.Vars != 1 {
			t.Fatalf("unexpected default-dir Update report %+v", update)
		}
		doc := libReadManifest(t, m.Paths().Manifest)
		if got := strings.Join(doc.Messages[0].Locations, ","); got != "backend/app/a.go,cmd/app/main.go" {
			t.Fatalf("default dir locations = %q", got)
		}
		report = libCheckClean(t, m, "after default dir Update")
		if report.Usages != 2 {
			t.Fatalf("clean report usages = %d", report.Usages)
		}
	})

	t.Run("absolute and missing custom source dirs", func(t *testing.T) {
		root := t.TempDir()
		absSource := filepath.Join(root, "abs-src")
		m := ai18n.New(root)
		m.GoOutput = "none"
		m.GoSourceDirs = []string{absSource, filepath.Join(root, "missing-dir")}
		if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
			t.Fatal(err)
		}
		info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
		libWriteGo(t, root, "abs-src/service.go", "package service\n\nimport \"example.com/app/i18n\"\n\nvar _ = i18n."+info.VarName+"\n")
		report, err := m.Check()
		if err != nil {
			t.Fatalf("Check absolute dirs: %v", err)
		}
		libViolationsContains(t, report, "manifest locations stale", "absolute dirs stale")
		if report.Usages != 1 {
			t.Fatalf("absolute dir usages = %d, want 1", report.Usages)
		}
		update, err := m.Update()
		if err != nil {
			t.Fatalf("Update absolute dirs: %v", err)
		}
		if update.Usages != 1 || update.Messages != 1 || update.Vars != 1 {
			t.Fatalf("unexpected absolute dirs Update report %+v", update)
		}
		doc := libReadManifest(t, m.Paths().Manifest)
		if got := strings.Join(doc.Messages[0].Locations, ","); got != "abs-src/service.go" {
			t.Fatalf("absolute dir locations = %q, want abs-src/service.go", got)
		}
		libCheckClean(t, m, "absolute dirs")
	})
}

func TestCatalogMessageVarNameAndExportedJSON(t *testing.T) {
	t.Run("MessageVarName fixtures and sliding limits", func(t *testing.T) {
		cases := []struct {
			locale string
			source string
			tag    string
			want   string
		}{
			{"en-US", "A good day", "eH3P", "EN_eH3P_a_good_day"},
			{"zh-CN", "美好的一天", "eH3P", "CN_eH3P_美好的一天"},
			{"ja-JP", "こんにちは", "5yjP", "JP_5yjP_こんにちは"},
			{"zh-Hans-CN", "保存成功!", "DrFj", "CN_DrFj_保存成功"},
			{"fr-FR", "Paiement échoué", "DrFj", "FR_DrFj_paiement_échoué"},
			{"pt-BR", "Olá", "DrFj", "PT_DrFj_olá"},
			{"xx-YY", "hello", "DrFj", "XX_DrFj_hello"},
			{"en-US", "!!!", "DrFj", "EN_DrFj_message"},
			{"en-US", "", "DrFj", "EN_DrFj_message"},
			{"en-US", "one two three four five six seven eight nine", "DrFj", "EN_DrFj_one_two_three_four_five_six_seven_eight"},
			{"en-US", "Mixed CASE", "DrFj", "EN_DrFj_mixed_case"},
			{"en-US", "Version 2!", "DrFj", "EN_DrFj_version_2"},
			{"en-US", "hello-world/how are_you", "DrFj", "EN_DrFj_hello_world_how_are_you"},
			{"en-US", "Cost $5", "DrFj", "EN_DrFj_cost_5"},
			{"en-US", "camelCase", "DrFj", "EN_DrFj_camelcase"},
			{"en-US", "Line one\nLine two", "DrFj", "EN_DrFj_line_one_line_two"},
			{"en-US", "ÉCOLE", "DrFj", "EN_DrFj_école"},
			{"en-US", strings.Repeat("a", 70), "DrFj", "EN_DrFj_" + strings.Repeat("a", 64)},
			{"en-US", strings.Repeat("a", 63) + " bc", "DrFj", "EN_DrFj_" + strings.Repeat("a", 63)},
			{"zh-CN", strings.Repeat("好", 70), "DrFj", "CN_DrFj_" + strings.Repeat("好", 64)},
			{"en-US", "Hello", "DrFj", "EN_DrFj_hello"},
			{"en-US", "Hello", "custom", "EN_custom_hello"},
			{"en_US", "Hello", "DrFj", "EN_DrFj_hello"},
			{"zh-TW", "Hello", "DrFj", "CN_DrFj_hello"},
			{"ja", "Hello", "DrFj", "JP_DrFj_hello"},
			{"de-AT", "Hello", "DrFj", "DE_DrFj_hello"},
			{"EN-us", "Hello", "DrFj", "EN_DrFj_hello"},
			{"x1-Y", "Hello", "DrFj", "X1_DrFj_hello"},
			{"123-US", "Hello", "DrFj", "X123_DrFj_hello"},
			{"", "Hello", "DrFj", "XX_DrFj_hello"},
			{"-US", "Hello", "DrFj", "XX_DrFj_hello"},
			{"日本", "Hello", "DrFj", "XX_DrFj_hello"},
		}
		for _, tc := range cases {
			if got := ai18n.MessageVarName(tc.locale, tc.source, tc.tag); got != tc.want {
				t.Fatalf("MessageVarName(%q, %q, %q) = %q, want %q", tc.locale, tc.source, tc.tag, got, tc.want)
			}
		}
	})

	t.Run("MarshalManifestJSON round trip and formatting", func(t *testing.T) {
		doc := ai18n.Manifest{
			SchemaVersion: 1,
			Seed:          libTestSeed,
			SourceLocale:  "en-US",
			TagPrefix:     libTagPrefix,
			TagLength:     4,
			Messages: []ai18n.ManifestMessage{
				{Tag: "DrFj", Source: `Say "hi"` + "\n" + `<tag> &`, Locations: []string{"a.go", "b.go"}},
			},
		}
		raw, err := ai18n.MarshalManifestJSON(doc)
		if err != nil {
			t.Fatalf("MarshalManifestJSON: %v", err)
		}
		if !json.Valid(raw) || !strings.HasSuffix(string(raw), "\n") || !strings.HasPrefix(string(raw), "{") {
			t.Fatalf("MarshalManifestJSON produced invalid JSON:\n%s", raw)
		}
		text := string(raw)
		for _, want := range []string{
			`"schema_version": 1`,
			`"seed": "ai18n"`,
			`"source_locale": "en-US"`,
			`"tag_prefix": ""`,
			`"tag_length": 4`,
			`"messages": [`,
			`"tag": "DrFj"`,
			`"locations": [`,
			`"a.go"`,
			`"b.go"`,
		} {
			libContains(t, text, want, "MarshalManifestJSON")
		}
		var back ai18n.Manifest
		if err := json.Unmarshal(raw, &back); err != nil {
			t.Fatalf("unmarshal manifest output: %v", err)
		}
		if !reflect.DeepEqual(back, doc) {
			t.Fatalf("manifest JSON round trip mismatch:\ngot  %+v\nwant %+v", back, doc)
		}
		empty, err := ai18n.MarshalManifestJSON(libBaseManifest("en-US"))
		if err != nil {
			t.Fatal(err)
		}
		libContains(t, string(empty), `"messages": []`, "empty manifest messages")
	})

	t.Run("exported report JSON shapes", func(t *testing.T) {
		infoRaw, err := json.Marshal(ai18n.MessageInfo{Tag: "DrFj", Source: "Hello", VarName: "EN_DrFj_hello", Existed: true})
		if err != nil {
			t.Fatal(err)
		}
		var infoMap map[string]any
		if err := json.Unmarshal(infoRaw, &infoMap); err != nil {
			t.Fatal(err)
		}
		if infoMap["tag"] != "DrFj" || infoMap["source"] != "Hello" || infoMap["var_name"] != "EN_DrFj_hello" || infoMap["existed"] != true {
			t.Fatalf("unexpected MessageInfo JSON %s", infoRaw)
		}

		missingRaw, err := json.Marshal(ai18n.MissingTranslation{Locale: "zh-CN", Tag: "DrFj", Source: "Hello"})
		if err != nil {
			t.Fatal(err)
		}
		var missingMap map[string]any
		if err := json.Unmarshal(missingRaw, &missingMap); err != nil {
			t.Fatal(err)
		}
		if missingMap["locale"] != "zh-CN" || missingMap["tag"] != "DrFj" || missingMap["source"] != "Hello" {
			t.Fatalf("unexpected MissingTranslation JSON %s", missingRaw)
		}

		updateRaw, err := json.Marshal(ai18n.UpdateReport{Messages: 2, Usages: 3, Vars: 2, Added: map[string]int{"fr-FR": 2}})
		if err != nil {
			t.Fatal(err)
		}
		var updateMap map[string]any
		if err := json.Unmarshal(updateRaw, &updateMap); err != nil {
			t.Fatal(err)
		}
		if updateMap["messages"] != float64(2) || updateMap["usages"] != float64(3) || updateMap["vars"] != float64(2) {
			t.Fatalf("unexpected UpdateReport JSON %s", updateRaw)
		}
		added, ok := updateMap["added"].(map[string]any)
		if !ok || added["fr-FR"] != float64(2) {
			t.Fatalf("unexpected UpdateReport added JSON %s", updateRaw)
		}

		checkRaw, err := json.Marshal(ai18n.CheckReport{
			Locales:      []string{"en-US"},
			Messages:     2,
			Vars:         2,
			Usages:       1,
			Unused:       1,
			Violations:   []string{"violation"},
			MissingHints: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		var checkMap map[string]any
		if err := json.Unmarshal(checkRaw, &checkMap); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"locales", "messages", "vars", "usages", "unused", "violations"} {
			if _, ok := checkMap[key]; !ok {
				t.Fatalf("CheckReport JSON missing %q: %s", key, checkRaw)
			}
		}
		if _, ok := checkMap["MissingHints"]; ok {
			t.Fatalf("CheckReport MissingHints must be json:\"-\": %s", checkRaw)
		}
		if _, ok := checkMap["missing_hints"]; ok {
			t.Fatalf("CheckReport JSON must not include missing_hints: %s", checkRaw)
		}
	})
}

func TestCatalogNewLocalePathsAndMissingCatalog(t *testing.T) {
	t.Run("NewLocale validation and scaffolding", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		for _, tc := range []struct {
			locale string
			want   string
		}{
			{"", "locale is required"},
			{"   ", "locale is required"},
			{"not a locale", "invalid locale tag"},
			{"e", "invalid locale tag"},
			{"en-", "invalid locale tag"},
			{"en_US", "invalid locale tag"},
			{"en--US", "invalid locale tag"},
			{"abcd-US", "invalid locale tag"},
			{"abcdefghijklm-US", "invalid locale tag"},
		} {
			err := m.NewLocale(tc.locale)
			libErrContains(t, err, tc.want, "NewLocale("+tc.locale+")")
		}
		if _, err := os.Stat(filepath.Join(m.Paths().Locales, "fr-FR.json")); !os.IsNotExist(err) {
			t.Fatalf("invalid NewLocale created file: %v", err)
		}
		if err := m.NewLocale("fr-FR"); err != nil {
			t.Fatalf("NewLocale fr-FR: %v", err)
		}
		if values := libReadLocale(t, filepath.Join(m.Paths().Locales, "fr-FR.json")); len(values) != 0 {
			t.Fatalf("fr-FR scaffold with zero messages = %v", values)
		}
		libErrContains(t, m.NewLocale("fr-FR"), "already exists", "duplicate NewLocale")
		libErrContains(t, m.NewLocale("en-US"), "already exists", "duplicate primary NewLocale")
		if err := m.NewLocale("sr-Latn-RS"); err != nil {
			t.Fatalf("NewLocale sr-Latn-RS: %v", err)
		}
		locales, err := m.Locales()
		if err != nil || strings.Join(locales, ",") != "en-US,fr-FR,sr-Latn-RS,zh-CN" {
			t.Fatalf("Locales = %v err=%v", locales, err)
		}

		info := libAddOK(t, m, "Hello", map[string]string{"fr-FR": "Bonjour", "sr-Latn-RS": "Zdravo"})
		for _, locale := range []string{"fr-FR", "sr-Latn-RS"} {
			values := libReadLocale(t, filepath.Join(m.Paths().Locales, locale+".json"))
			if len(values) != 1 || values[info.Tag] == "" {
				t.Fatalf("%s values after Add = %v", locale, values)
			}
		}
		zh := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json"))
		if len(zh) != 1 || zh[info.Tag] != "" {
			t.Fatalf("zh-CN scaffold after Add = %v", zh)
		}
		if err := m.NewLocale("de-DE"); err != nil {
			t.Fatalf("NewLocale de-DE after Add: %v", err)
		}
		de := libReadLocale(t, filepath.Join(m.Paths().Locales, "de-DE.json"))
		if len(de) != 1 || de[info.Tag] != "" {
			t.Fatalf("de-DE scaffold after Add = %v, want tag %s blank", de, info.Tag)
		}
		if err := m.NewLocale("../../escape"); err == nil {
			t.Fatal("NewLocale with path traversal must fail validation")
		}

		// NewLocale needs an existing manifest.
		missing := ai18n.New(t.TempDir())
		if err := missing.NewLocale("fr-FR"); err == nil {
			t.Fatal("NewLocale without manifest must fail")
		}
		if err := missing.NewLocale("bad locale"); err == nil {
			t.Fatal("NewLocale invalid locale without manifest must fail")
		}
	})

	t.Run("Paths defaults overrides and disabled GoOutput", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if got := m.Paths(); got.Manifest != filepath.Join(root, "backend", "i18n", "manifest.json") ||
			got.Locales != filepath.Join(root, "backend", "i18n", "locales") ||
			got.GoOutput != filepath.Join(root, "backend", "i18n", "messages_gen.go") {
			t.Fatalf("unexpected default Paths %+v", got)
		}
		m.ManifestFile = "custom/manifest.json"
		m.LocalesPath = "custom/locales"
		m.GoOutput = "custom/gen.go"
		if got := m.Paths(); got.Manifest != filepath.Join(root, "custom", "manifest.json") ||
			got.Locales != filepath.Join(root, "custom", "locales") ||
			got.GoOutput != filepath.Join(root, "custom", "gen.go") {
			t.Fatalf("unexpected relative custom Paths %+v", got)
		}
		absManifest := filepath.Join(t.TempDir(), "m.json")
		absLocales := filepath.Join(t.TempDir(), "locales")
		absGen := filepath.Join(t.TempDir(), "gen.go")
		m.ManifestFile = absManifest
		m.LocalesPath = absLocales
		m.GoOutput = absGen
		if got := m.Paths(); got.Manifest != absManifest || got.Locales != absLocales || got.GoOutput != absGen {
			t.Fatalf("unexpected absolute Paths %+v", got)
		}
		for _, disabled := range []string{"none", "-", "NONE", " - ", "None"} {
			m.GoOutput = disabled
			if got := m.Paths(); got.GoOutput != "" {
				t.Fatalf("GoOutput %q resolved to %q, want empty", disabled, got.GoOutput)
			}
		}
		m.GoOutput = "gen/keys.go"
		if got := m.Paths().GoOutput; got != filepath.Join(root, "gen", "keys.go") {
			t.Fatalf("GoOutput override = %q", got)
		}
	})

	t.Run("operations fail cleanly without a catalog", func(t *testing.T) {
		root := t.TempDir()
		m := ai18n.New(root)
		if got := m.ResolveSourceLocale(); got != "" {
			t.Fatalf("ResolveSourceLocale = %q, want empty", got)
		}
		if _, err := m.Locales(); err == nil {
			t.Fatal("Locales without catalog must fail")
		}
		if _, err := m.Add("Hello", nil); err == nil {
			t.Fatal("Add without catalog must fail")
		}
		if err := m.SetTranslation("zh-CN", "Hello", "你好"); err == nil {
			t.Fatal("SetTranslation without catalog must fail")
		}
		if _, err := m.Update(); err == nil {
			t.Fatal("Update without catalog must fail")
		}
		if _, err := m.Missing(); err == nil {
			t.Fatal("Missing without catalog must fail")
		}
		if _, err := m.Check(); err == nil {
			t.Fatal("Check without catalog must fail")
		}
		exportPath := filepath.Join(root, "table.csv")
		if _, err := m.ExportTable(exportPath); err == nil {
			t.Fatal("ExportTable without catalog must fail")
		}
		if _, err := os.Stat(exportPath); !os.IsNotExist(err) {
			t.Fatalf("failed ExportTable created %s: %v", exportPath, err)
		}
		libWriteCSV(t, exportPath, ',', [][]string{{"tag", "zh-CN"}})
		if _, err := m.ImportTable(exportPath); err == nil {
			t.Fatal("ImportTable without catalog must fail")
		}
		genPath := filepath.Join(root, "gen", "messages.go")
		if _, err := m.Generate(ai18n.CodegenOptions{Language: "go", Output: genPath}); err == nil {
			t.Fatal("Generate without catalog must fail")
		}
		if _, err := os.Stat(genPath); !os.IsNotExist(err) {
			t.Fatalf("failed Generate created %s: %v", genPath, err)
		}
		if err := m.NewLocale("fr-FR"); err == nil {
			t.Fatal("NewLocale without catalog must fail")
		}
		if _, err := m.GenerateConfigured(); err == nil {
			t.Fatal("GenerateConfigured without targets must fail")
		}
		if _, err := m.GenerateAll(); err == nil {
			t.Fatal("GenerateAll without catalog must fail")
		}
	})
}

func TestCatalogTableOutputAndGoSkipDirsConfig(t *testing.T) {
	root := t.TempDir()
	cfg := ai18n.Config{
		SchemaVersion: 1,
		SourceLocale:  "en-US",
		Manifest:      "backend/i18n/manifest.json",
		Locales:       "backend/i18n/locales",
		GoOutput:      "backend/i18n/messages_gen.go",
		TableOutput:   "exported/table.tsv",
		GoSourceDirs:  []string{"internal", "pkg"},
		GoSkipDirs:    []string{"generated", "skipme"},
		Generate:      []ai18n.CodegenTarget{{Language: "python", Output: "app/i18n/messages.py"}},
	}
	for _, name := range []string{"ai18n.yaml", "ai18n.json"} {
		path := filepath.Join(root, name)
		if err := ai18n.SaveConfig(path, cfg); err != nil {
			t.Fatalf("SaveConfig(%s): %v", name, err)
		}
		loaded, err := ai18n.LoadConfig(path)
		if err != nil {
			t.Fatalf("LoadConfig(%s): %v", name, err)
		}
		if loaded.TableOutput != cfg.TableOutput || strings.Join(loaded.GoSkipDirs, ",") != "generated,skipme" || strings.Join(loaded.GoSourceDirs, ",") != "internal,pkg" {
			t.Fatalf("LoadConfig(%s) mismatch: %+v", name, loaded)
		}
	}
	bad := cfg
	for _, dir := range []string{"", "   ", "a/b", `a\b`} {
		bad.GoSkipDirs = []string{dir}
		if err := ai18n.SaveConfig(filepath.Join(root, "bad.yaml"), bad); err == nil {
			t.Fatalf("SaveConfig accepted invalid go_skip_dirs entry %q", dir)
		}
	}

	// Behavior: configured GoSkipDirs are skipped while scanning Go sources.
	proj := t.TempDir()
	m := ai18n.New(proj)
	if _, err := m.InitWithSeed("en-US", "ai18n"); err != nil {
		t.Fatal(err)
	}
	libAddOK(t, m, "Hello", nil)
	m.GoSourceDirs = []string{"internal"}
	m.GoSkipDirs = []string{"skipme"}
	libWriteGo(t, proj, "internal/skipme/skip.go", "package skipme\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.M(\"literal\")\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update with GoSkipDirs: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Violations) != 0 {
		t.Fatalf("GoSkipDirs directory should be skipped, got violations: %v", report.Violations)
	}
	m.GoSkipDirs = nil
	report, err = m.Check()
	if err != nil {
		t.Fatal(err)
	}
	libViolationsContains(t, report, "i18n.M", "without GoSkipDirs")
}

func TestCatalogScanHardcodedCopyAndIgnoreRules(t *testing.T) {
	root := t.TempDir()
	m := ai18n.New(root)
	libWriteFile(t, filepath.Join(root, "web/src/Payment.tsx"), "export function Pay() {\n  return <button title=\"Pay now\">Submit</button>;\n}\n")
	libWriteFile(t, filepath.Join(root, "web/src/notice.ts"), "logger.Info(\"payment completed\");\nmessage.success(\"Saved\");\nalert(\"Oops\");\n// ai18n-ignore\nalert(\"ignored line\");\n")
	libWriteFile(t, filepath.Join(root, "backend/handler.go"), "package handlers\n\nimport \"errors\"\n\nvar _ = errors.New(\"Payment failed\")\nvar _ = i18n.M(\"raw literal\")\n")
	libWriteFile(t, filepath.Join(root, "backend/ignored.go"), "package handlers\n// ai18n-ignore-file\nvar _ = i18n.M(\"ignored literal\")\n")
	libWriteFile(t, filepath.Join(root, "app.py"), "def run():\n    raise ValueError(\"Invalid amount\")\n")
	libWriteFile(t, filepath.Join(root, "web/src/legacy/old.tsx"), "export const old = <p>Legacy hardcoded</p>;\n")
	m.ScanIgnore = []string{"web/src/legacy/**"}

	report, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if report.Files != 4 {
		t.Fatalf("Scan files = %d, want 4 scanned files", report.Files)
	}
	if len(report.Errors) != 1 {
		t.Fatalf("Scan errors = %+v, want one raw i18n.M error", report.Errors)
	}
	errFinding := report.Errors[0]
	if errFinding.File != "backend/handler.go" || errFinding.Line != 6 || errFinding.Kind != "raw_i18n_literal" {
		t.Fatalf("unexpected error finding: %+v", errFinding)
	}
	texts := map[string]bool{}
	for _, w := range report.Warnings {
		texts[w.Text] = true
	}
	for _, want := range []string{"Submit", "Pay now", "Saved", "Oops", "Payment failed", "Invalid amount"} {
		if !texts[want] {
			t.Fatalf("Scan warnings missing %q: %+v", want, report.Warnings)
		}
	}
	for _, unwanted := range []string{"ignored line", "ignored literal", "Legacy hardcoded", "payment completed"} {
		if texts[unwanted] {
			t.Fatalf("Scan warnings must not contain %q: %+v", unwanted, report.Warnings)
		}
	}
	if report.Ignored == 0 {
		t.Fatal("Scan ignored count should include ignored file/line/pattern")
	}
	// Ignore-marked literal is not an error.
	if strings.Contains(ai18n.FormatScanFinding(report.Errors[0]), "ignored literal") {
		t.Fatal("ignored literal reported")
	}
}

func TestCatalogUpdateMaintainsSQLiteLocations(t *testing.T) {
	root := t.TempDir()
	m := ai18n.New(root)
	m.GoSourceDirs = []string{"internal"}
	if _, err := m.InitWithSeed("en-US", "ai18n"); err != nil {
		t.Fatal(err)
	}
	libAddOK(t, m, "Hello", nil)
	libAddOK(t, m, "Goodbye", nil)
	libWriteGo(t, root, "internal/server/handler.go", "package server\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\nvar _ = i18n.EN_JF34_goodbye\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	dbPath := filepath.Join(root, "backend", "i18n", "locations.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("locations sqlite missing: %v", err)
	}
	rows, err := m.Locations(ai18n.LocationFilter{})
	if err != nil {
		t.Fatalf("Locations: %v", err)
	}
	if len(rows) != 2 || rows[0].File != "internal/server/handler.go" || rows[0].Line != 5 ||
		rows[0].Tag != "DrFj" || rows[0].Variable != "EN_DrFj_hello" || rows[0].Source != "Hello" ||
		rows[1].Line != 6 || rows[1].Tag != "JF34" {
		t.Fatalf("unexpected location rows: %+v", rows)
	}
	handlerRaw := []byte(libReadFile(t, filepath.Join(root, "internal", "server", "handler.go")))
	if got := string(handlerRaw[rows[0].StartByte:rows[0].EndByte]); got != "i18n.EN_DrFj_hello" {
		t.Fatalf("first byte range = %q, want i18n.EN_DrFj_hello", got)
	}
	if got := string(handlerRaw[rows[1].StartByte:rows[1].EndByte]); got != "i18n.EN_JF34_goodbye" {
		t.Fatalf("second byte range = %q, want i18n.EN_JF34_goodbye", got)
	}
	byTag, err := m.Locations(ai18n.LocationFilter{Tag: "JF34"})
	if err != nil || len(byTag) != 1 || byTag[0].Variable != "EN_JF34_goodbye" {
		t.Fatalf("Locations tag filter: rows=%+v err=%v", byTag, err)
	}
	byVar, err := m.Locations(ai18n.LocationFilter{Variable: "EN_DrFj_hello"})
	if err != nil || len(byVar) != 1 {
		t.Fatalf("Locations variable filter: rows=%+v err=%v", byVar, err)
	}
	bySource, err := m.Locations(ai18n.LocationFilter{Source: "Good"})
	if err != nil || len(bySource) != 1 || bySource[0].Tag != "JF34" {
		t.Fatalf("Locations source filter: rows=%+v err=%v", bySource, err)
	}
	byFile, err := m.Locations(ai18n.LocationFilter{File: "handler.go"})
	if err != nil || len(byFile) != 2 {
		t.Fatalf("Locations file filter: rows=%+v err=%v", byFile, err)
	}

	// Moving usages updates line numbers on the next Update.
	libWriteGo(t, root, "internal/server/handler.go", "package server\n\nimport \"example.com/app/backend/i18n\"\n\n\n\nvar _ = i18n.EN_DrFj_hello\nvar _ = i18n.EN_JF34_goodbye\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update after move: %v", err)
	}
	rows, err = m.Locations(ai18n.LocationFilter{Tag: "DrFj"})
	if err != nil || len(rows) != 1 || rows[0].Line != 7 {
		t.Fatalf("updated location line: rows=%+v err=%v", rows, err)
	}
	movedRaw := []byte(libReadFile(t, filepath.Join(root, "internal", "server", "handler.go")))
	if got := string(movedRaw[rows[0].StartByte:rows[0].EndByte]); got != "i18n.EN_DrFj_hello" {
		t.Fatalf("moved byte range = %q, want i18n.EN_DrFj_hello", got)
	}

	// Custom database path via LocationsDB.
	m.LocationsDB = "custom/loc.sqlite"
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update with custom db: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "custom", "loc.sqlite")); err != nil {
		t.Fatalf("custom locations db missing: %v", err)
	}
	if rows, err := m.Locations(ai18n.LocationFilter{Tag: "DrFj"}); err != nil || len(rows) != 1 {
		t.Fatalf("Locations with custom db: rows=%+v err=%v", rows, err)
	}

	// A second usage appears in an added file; deleting that file removes only
	// its rows on the next incremental Update while the unchanged file is kept.
	extra := filepath.Join(root, "internal", "server", "extra.go")
	libWriteGo(t, root, "internal/server/extra.go", "package server\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\n")
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update with extra file: %v", err)
	}
	if got := rowsForTest(t, m, "DrFj"); len(got) != 2 {
		t.Fatalf("expected 2 rows after adding extra.go, got %+v", got)
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update after deleting extra file: %v", err)
	}
	got := rowsForTest(t, m, "DrFj")
	if len(got) != 1 || got[0].File != "internal/server/handler.go" {
		t.Fatalf("expected deleted file rows removed and unchanged file kept, got %+v", got)
	}
}

// rowsForTest queries Locations for a tag and fails the test on error.
func rowsForTest(t *testing.T, m *ai18n.Manager, tag string) []ai18n.LocationRow {
	t.Helper()
	rows, err := m.Locations(ai18n.LocationFilter{Tag: tag})
	if err != nil {
		t.Fatalf("Locations(%s): %v", tag, err)
	}
	return rows
}

func TestCatalogManifestCustomLocaleCodes(t *testing.T) {
	root := libNewRoot(t)
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	var doc ai18n.Manifest
	if err := json.Unmarshal([]byte(libReadFile(t, manifestPath)), &doc); err != nil {
		t.Fatal(err)
	}
	doc.LocaleCodes = map[string]string{"en": "ENG", "tlh": "KLI"}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	libWriteFile(t, manifestPath, string(raw)+"\n")

	m := ai18n.New(root)
	info := libAddOK(t, m, "Custom token", map[string]string{"zh-CN": "自定义"})
	if info.Tag != "DrFj" || info.VarName != "ENG_DrFj_custom_token" {
		t.Fatalf("custom locale code info = %+v", info)
	}
	libCheckClean(t, m, "after custom locale code add")
	reactPath, err := m.Generate(ai18n.CodegenOptions{Language: "react", Output: "web/i18n/messages.ts"})
	if err != nil {
		t.Fatal(err)
	}
	if got := libReadFile(t, reactPath); !strings.Contains(got, `export const ENG_DrFj_custom_token = "DrFj";`) {
		t.Fatalf("react target did not use custom locale code:\n%s", got)
	}
	if code := (ai18n.Manifest{LocaleCodes: map[string]string{"tlh": "kli"}}).LocaleIdentifierCode("tlh-Latn"); code != "KLI" {
		t.Fatalf("Manifest.LocaleIdentifierCode custom = %q, want KLI", code)
	}

	// Invalid locale_codes entries fail validation.
	for _, bad := range []map[string]string{
		{"en": ""},
		{"en": "1BAD"},
		{"en": "BAD TOKEN"},
		{"not a locale": "XX"},
	} {
		root2 := libNewRoot(t)
		manifest2 := filepath.Join(root2, "backend", "i18n", "manifest.json")
		var doc2 ai18n.Manifest
		if err := json.Unmarshal([]byte(libReadFile(t, manifest2)), &doc2); err != nil {
			t.Fatal(err)
		}
		doc2.LocaleCodes = bad
		raw, _ := json.MarshalIndent(doc2, "", "  ")
		libWriteFile(t, manifest2, string(raw)+"\n")
		report, err := ai18n.New(root2).Check()
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Violations) == 0 {
			t.Fatalf("expected locale_codes violation for %v", bad)
		}
	}
}

func TestCatalogWatchDetectsContentChangesAndIntervalBounds(t *testing.T) {
	if err := ai18n.ValidateWatchInterval(100 * time.Millisecond); err != nil {
		t.Fatalf("min watch interval rejected: %v", err)
	}
	if err := ai18n.ValidateWatchInterval(24 * time.Hour); err != nil {
		t.Fatalf("max watch interval rejected: %v", err)
	}
	for _, bad := range []time.Duration{0, 99 * time.Millisecond, 24*time.Hour + time.Second} {
		if err := ai18n.ValidateWatchInterval(bad); err == nil {
			t.Fatalf("ValidateWatchInterval(%s) must fail", bad)
		}
	}

	root := t.TempDir()
	m := ai18n.New(root)
	m.GoSourceDirs = []string{"internal"}
	if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
		t.Fatal(err)
	}
	libAddOK(t, m, "Hello", nil)
	libWriteGo(t, root, "internal/server/handler.go", "package server\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\n")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	changes := make(chan ai18n.UpdateReport, 8)
	done := make(chan error, 1)
	go func() { done <- m.Watch(ctx, 120*time.Millisecond, func(r ai18n.UpdateReport) { changes <- r }) }()

	select {
	case first := <-changes:
		if first.Messages != 1 || first.Usages != 1 {
			t.Fatalf("unexpected initial watch report: %+v", first)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("watch did not run initial update")
	}

	// Change the file (shift line): watch must rescan incrementally and report.
	libWriteGo(t, root, "internal/server/handler.go", "package server\n\n\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\n")
	select {
	case report := <-changes:
		if report.Usages != 1 {
			t.Fatalf("unexpected change report: %+v", report)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("watch did not report content change")
	}
	rows, err := m.Locations(ai18n.LocationFilter{Tag: "DrFj"})
	if err != nil || len(rows) != 1 || rows[0].Line != 7 {
		t.Fatalf("watch did not refresh location line: rows=%+v err=%v", rows, err)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Watch returned error on cancellation: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("watch did not stop after context cancellation")
	}
	if err := m.Watch(context.Background(), time.Millisecond, nil); err == nil {
		t.Fatal("Watch must reject out-of-range interval")
	}
}

func TestCatalogIgnoreConfigAndDirectoryIgnoreFiles(t *testing.T) {
	root := t.TempDir()
	m := ai18n.New(root)
	m.GoSourceDirs = []string{"internal"}
	m.ScanDirs = []string{"internal", "src"}
	m.Ignore = []string{"internal/legacy/**"}
	if _, err := m.InitWithSeed("en-US", libTestSeed); err != nil {
		t.Fatal(err)
	}
	libAddOK(t, m, "Hello", nil)
	// Project config ignore: legacy dir skipped.
	libWriteGo(t, root, "internal/legacy/old.go", "package legacy\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.M(\"legacy literal\")\nvar _ = i18n.EN_DrFj_hello\n")
	// Directory-level gitignore-style ignore rules (root .ai18nignore).
	libWriteFile(t, filepath.Join(root, ".ai18nignore"), "# generated and protocol files\ngenerated/\n*.pb.go\n!keep.pb.go\nsrc/ignored.tsx\n")
	libWriteGo(t, root, "internal/generated/gen.go", "package generated\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.M(\"generated literal\")\nvar _ = i18n.EN_DrFj_hello\n")
	libWriteGo(t, root, "internal/api/types.pb.go", "package api\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.M(\"pb literal\")\nvar _ = i18n.EN_DrFj_hello\n")
	libWriteGo(t, root, "internal/api/keep.pb.go", "package api\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.M(\"keep literal\")\nvar _ = i18n.EN_DrFj_hello\n")
	libWriteGo(t, root, "internal/ok/ok.go", "package ok\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\n")
	// Nested directory ignore file (ai18nIgnore) applies to its subtree only.
	libWriteFile(t, filepath.Join(root, "internal", "nested", "ai18nIgnore"), "secret.go\n")
	libWriteGo(t, root, "internal/nested/secret.go", "package nested\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.M(\"nested literal\")\nvar _ = i18n.EN_DrFj_hello\n")
	libWriteGo(t, root, "internal/nested/visible.go", "package nested\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\n")
	// Scanner file ignored by root .ai18nignore; another file stays visible.
	libWriteFile(t, filepath.Join(root, "src", "ignored.tsx"), "export const A = () => <p>Ignored scan text</p>;\n")
	libWriteFile(t, filepath.Join(root, "src", "visible.tsx"), "export const B = () => <p>Visible scan text</p>;\n")

	report, err := m.Update()
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if report.Usages != 3 {
		t.Fatalf("Update usages = %d, want 3 (ok.go, keep.pb.go, nested/visible.go)", report.Usages)
	}
	rows, err := m.Locations(ai18n.LocationFilter{})
	if err != nil {
		t.Fatal(err)
	}
	files := make([]string, 0, len(rows))
	for _, row := range rows {
		files = append(files, row.File)
	}
	sort.Strings(files)
	want := "internal/api/keep.pb.go,internal/nested/visible.go,internal/ok/ok.go"
	if strings.Join(files, ",") != want {
		t.Fatalf("locations files = %v, want %s", files, want)
	}
	check, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(check.Violations, "\n") != "" && !strings.Contains(strings.Join(check.Violations, "\n"), "keep.pb.go") {
		t.Fatalf("unexpected violations: %v", check.Violations)
	}
	// keep.pb.go itself contains a raw literal under a re-included name; the
	// ignored files must not appear in scan/check findings.
	viol := strings.Join(check.Violations, "\n")
	for _, unexpected := range []string{"internal/legacy/", "internal/generated/", "internal/api/types.pb.go", "internal/nested/secret.go"} {
		if strings.Contains(viol, unexpected) {
			t.Fatalf("ignored file leaked into check violations via %q: %s", unexpected, viol)
		}
	}
	scan, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, warning := range scan.Warnings {
		texts = append(texts, warning.Text)
	}
	if strings.Join(texts, "|") != "Visible scan text" {
		t.Fatalf("scan warnings = %v, want only Visible scan text", texts)
	}

	// Invalid ignore config entries are rejected.
	cfg := ai18n.Config{SchemaVersion: 1, Ignore: []string{"  "}}
	if err := ai18n.SaveConfig(filepath.Join(t.TempDir(), "ai18n.yaml"), cfg); err == nil {
		t.Fatal("SaveConfig accepted blank ignore pattern")
	}
}

func TestCatalogSemanticMetadataAndWhitespace(t *testing.T) {
	t.Run("key and context disambiguate duplicate sources with key-based variables", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		m.CodegenTargets = []ai18n.CodegenTarget{
			{Language: "vue", Output: "frontend/src/i18n/messages.ts"},
			{Language: "python", Output: "backend/app/i18n/messages.py"},
		}
		first, err := m.AddMessage(ai18n.MessageInput{
			Source: "Month", Key: "components.dateInput.month", Context: "date input",
			Description: "month picker label", Namespace: "components", Scope: "frontend",
			Translations: map[string]string{"zh-CN": "月份"},
		})
		if err != nil {
			t.Fatalf("AddMessage first: %v", err)
		}
		if first.Tag != "DrFj" || first.VarName != "EN_DrFj_components_dateinput_month" || first.Existed ||
			first.Key != "components.dateInput.month" || first.Context != "date input" || first.Namespace != "components" || first.Scope != "frontend" {
			t.Fatalf("first = %+v", first)
		}
		second, err := m.AddMessage(ai18n.MessageInput{
			Source: "Month", Key: "budgets.month", Context: "budget table",
			Namespace: "budgets", Scope: "shared", Translations: map[string]string{"zh-CN": "月"},
		})
		if err != nil {
			t.Fatalf("AddMessage second: %v", err)
		}
		if second.Tag != "JF34" || second.VarName != "EN_JF34_budgets_month" || second.Existed {
			t.Fatalf("second = %+v", second)
		}
		plain, err := m.AddMessage(ai18n.MessageInput{Source: "Month", Context: "plain label", Translations: map[string]string{"zh-CN": "月（普通）"}})
		if err != nil {
			t.Fatalf("AddMessage keyless context: %v", err)
		}
		if plain.Tag != "JehP" || plain.VarName != "EN_JehP_month" || plain.Key != "default.month" || plain.Context != "plain label" {
			t.Fatalf("plain = %+v", plain)
		}
		// Adding the same bare source again is ambiguous and must explain how to select context/key.
		_, err = m.AddMessage(ai18n.MessageInput{Source: "Month"})
		libErrContains(t, err, "already exists with a different context or key", "ambiguous duplicate source")
		libErrContains(t, err, "--context or --key", "ambiguous duplicate hint")
		// Re-adding by key is idempotent and can enrich metadata.
		again, err := m.AddMessage(ai18n.MessageInput{Source: "Month", Key: "budgets.month", Description: "budget month column"})
		if err != nil {
			t.Fatalf("AddMessage idempotent key: %v", err)
		}
		if !again.Existed || again.Tag != "JF34" || again.Description != "budget month column" {
			t.Fatalf("again = %+v", again)
		}
		// Same key with a different source is rejected.
		_, err = m.AddMessage(ai18n.MessageInput{Source: "Months", Key: "budgets.month"})
		libErrContains(t, err, "already used by source", "key source conflict")

		doc := libReadManifest(t, m.Paths().Manifest)
		if len(doc.Messages) != 3 || doc.Messages[0].Source != "Month" || doc.Messages[0].Key != "components.dateInput.month" || doc.Messages[1].Description != "budget month column" {
			t.Fatalf("manifest = %+v", doc.Messages)
		}
		if got := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json")); got["DrFj"] != "月份" || got["JF34"] != "月" || got["JehP"] != "月（普通）" {
			t.Fatalf("zh-CN = %v", got)
		}

		// Translation selectors: key, context-narrowed source, ambiguous source error.
		if err := m.SetTranslationForKey("zh-CN", "budgets.month", "预算月"); err != nil {
			t.Fatalf("SetTranslationForKey: %v", err)
		}
		if err := m.SetTranslationFor("zh-CN", ai18n.MessageSelector{Source: "Month", Context: "plain label"}, "普通月"); err != nil {
			t.Fatalf("SetTranslationFor context: %v", err)
		}
		err = m.SetTranslation("zh-CN", "Month", "歧义")
		libErrContains(t, err, "ambiguous across multiple messages", "ambiguous SetTranslation")
		libErrContains(t, err, "--key or --context", "ambiguous SetTranslation hint")
		if got := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json")); got["DrFj"] != "月份" || got["JF34"] != "预算月" || got["JehP"] != "普通月" {
			t.Fatalf("zh-CN after selectors = %v", got)
		}
		err = m.SetTranslationForKey("zh-CN", "missing.key", "x")
		libErrContains(t, err, "message key", "missing key selector")

		goRaw := libReadFile(t, m.Paths().GoOutput)
		for _, want := range []string{
			`EN_DrFj_components_dateinput_month = MessageKey{source: "Month", tag: "DrFj"}`,
			`EN_JF34_budgets_month = MessageKey{source: "Month", tag: "JF34"}`,
			`EN_JehP_month = MessageKey{source: "Month", tag: "JehP"}`,
			`[key=components.dateInput.month; context=date input; namespace=components; scope=frontend; description=month picker label]`,
			`var MessageKeys = map[string]MessageKey{`,
			`"components.dateInput.month":`,
			`EN_DrFj_components_dateinput_month,`,
			`"budgets.month":`,
			`EN_JF34_budgets_month,`,
		} {
			libContains(t, goRaw, want, "generated Go key metadata")
		}
		vueRaw := libReadFile(t, filepath.Join(root, "frontend/src/i18n/messages.ts"))
		for _, want := range []string{
			`export const EN_DrFj_components_dateinput_month = "DrFj";`,
			`export const messageKeys = {`,
			`"components.dateInput.month": "DrFj",`,
			`"budgets.month": "JF34",`,
			`} as const;`,
			`const resolveMessageKey = (key: string): string => (messageKeys as Record<string, string>)[key] ?? key;`,
			`const tag = resolveKey(key);`,
			`catalogs[locale]?.[tag] ??`,
			`catalogs[locale]?.[key] ??`,
			`catalogs[fallbackLocale]?.[tag] ??`,
			`catalogs[fallbackLocale]?.[key] ??`,
		} {
			libContains(t, vueRaw, want, "generated Vue key map/runtime")
		}
		pyRaw := libReadFile(t, filepath.Join(root, "backend/app/i18n/messages.py"))
		for _, want := range []string{
			`EN_DrFj_components_dateinput_month = "DrFj"`,
			`MESSAGE_KEYS = {`,
			`"components.dateInput.month": "DrFj",`,
		} {
			libContains(t, pyRaw, want, "generated Python key map")
		}
		libCheckClean(t, m, "semantic metadata fixture")

		// Messages added without an explicit key get a deterministic derived
		// source-slug key, so key maps are emitted for them too.
		ppleRoot := libNewRoot(t)
		m2 := ai18n.New(ppleRoot)
		m2.CodegenTargets = []ai18n.CodegenTarget{{Language: "vue", Output: "frontend/src/i18n/messages.ts"}}
		libAddOK(t, m2, "Hello World", map[string]string{"zh-CN": "你好世界"})
		libContains(t, libReadFile(t, m2.Paths().GoOutput), `"default.hello_world": EN_DrFj_hello_world`, "auto-keyed Go output")
		libContains(t, libReadFile(t, filepath.Join(ppleRoot, "frontend/src/i18n/messages.ts")), `"default.hello_world": "DrFj"`, "auto-keyed Vue output")
	})

	t.Run("metadata validation and duplicate rules", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		for _, tc := range []struct {
			name string
			in   ai18n.MessageInput
			want string
		}{
			{"blank source", ai18n.MessageInput{Source: " \n "}, "source message must not be empty"},
			{"bad key spacing", ai18n.MessageInput{Source: "Hello", Key: "bad key"}, "invalid message key"},
			{"bad key start", ai18n.MessageInput{Source: "Hello", Key: "-bad"}, "invalid message key"},
			{"bad namespace", ai18n.MessageInput{Source: "Hello", Namespace: "bad namespace"}, "invalid message namespace"},
			{"bad scope", ai18n.MessageInput{Source: "Hello", Scope: "mobile"}, "invalid message scope"},
		} {
			_, err := m.AddMessage(tc.in)
			libErrContains(t, err, tc.want, tc.name)
		}
		if got := len(libReadManifest(t, m.Paths().Manifest).Messages); got != 0 {
			t.Fatalf("invalid AddMessage modified manifest: messages=%d", got)
		}
		// Hand-edited manifests with duplicate keys or duplicate keyless identities fail check.
		doc := libBaseManifest("en-US")
		doc.Messages = []ai18n.ManifestMessage{
			{Tag: "DrFj", Source: "Hello", Key: "same.key", Locations: []string{}},
			{Tag: "JF34", Source: "World", Key: "same.key", Locations: []string{}},
		}
		libWriteManifest(t, m.Paths().Manifest, doc)
		libWriteLocale(t, filepath.Join(m.Paths().Locales, "en-US.json"), map[string]string{"DrFj": "Hello", "JF34": "World"})
		_, err := m.Update()
		libErrContains(t, err, "duplicate manifest message key", "duplicate key manifest")
		doc.Messages = []ai18n.ManifestMessage{
			{Tag: "DrFj", Source: "Month", Context: "same", Locations: []string{}},
			{Tag: "JF34", Source: "Month", Context: "same", Locations: []string{}},
		}
		libWriteManifest(t, m.Paths().Manifest, doc)
		libWriteLocale(t, filepath.Join(m.Paths().Locales, "en-US.json"), map[string]string{"DrFj": "Month", "JF34": "Month"})
		_, err = m.Update()
		libErrContains(t, err, "duplicate manifest message", "duplicate source+context")
	})

	t.Run("whitespace-sensitive sources and translations are preserved end to end", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		info, err := m.AddMessage(ai18n.MessageInput{Source: " Total: ", Translations: map[string]string{"zh-CN": " 合计："}})
		if err != nil {
			t.Fatalf("AddMessage whitespace: %v", err)
		}
		if info.Source != " Total: " || info.VarName != "EN_DrFj_total" {
			t.Fatalf("info = %+v", info)
		}
		if err := m.SetTranslation("zh-CN", " Total: ", " 总计： "); err != nil {
			t.Fatalf("SetTranslation whitespace: %v", err)
		}
		doc := libReadManifest(t, m.Paths().Manifest)
		if len(doc.Messages) != 1 || doc.Messages[0].Source != " Total: " {
			t.Fatalf("manifest source = %q", doc.Messages[0].Source)
		}
		if en := libReadLocale(t, filepath.Join(m.Paths().Locales, "en-US.json")); en["DrFj"] != " Total: " {
			t.Fatalf("en-US = %q", en["DrFj"])
		}
		if zh := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json")); zh["DrFj"] != " 总计： " {
			t.Fatalf("zh-CN = %q", zh["DrFj"])
		}
		libCheckClean(t, m, "whitespace fixture")
	})
}

func TestCatalogBatchAdd(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.CodegenTargets = []ai18n.CodegenTarget{{Language: "vue", Output: "frontend/src/i18n/messages.ts"}}

	// Dry run previews tags/variables without writing anything.
	beforeManifest := libReadFile(t, m.Paths().Manifest)
	report, err := m.AddBatch([]ai18n.MessageInput{
		{Source: "First", Key: "first.key", Translations: map[string]string{"zh-CN": "第一"}},
		{Source: "Second", Key: "second.key"},
	}, ai18n.AddOptions{DryRun: true})
	if err != nil {
		t.Fatalf("AddBatch dry run: %v", err)
	}
	if !report.DryRun || report.Total != 2 || report.Added != 2 || report.Existing != 0 || report.Translations != 1 ||
		report.Items[0].Tag != "DrFj" || report.Items[1].Tag != "JF34" || report.Items[0].VarName != "EN_DrFj_first_key" {
		t.Fatalf("dry-run report = %+v", report)
	}
	if got := libReadFile(t, m.Paths().Manifest); got != beforeManifest {
		t.Fatalf("dry run modified manifest:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(root, "frontend/src/i18n/messages.ts")); !os.IsNotExist(err) {
		t.Fatalf("dry run created generated file: %v", err)
	}

	// Atomicity: one bad item aborts the whole batch before any write.
	_, err = m.AddBatch([]ai18n.MessageInput{
		{Source: "Good", Key: "good.key"},
		{Source: "Bad", Scope: "mobile"},
	}, ai18n.AddOptions{})
	libErrContains(t, err, "item 2:", "batch item error index")
	libErrContains(t, err, "invalid message scope", "batch item error detail")
	if got := libReadFile(t, m.Paths().Manifest); got != beforeManifest {
		t.Fatalf("failed batch modified manifest:\n%s", got)
	}

	// Real batch: one manifest/locale write and one codegen pass, sequential tags.
	report, err = m.AddBatch([]ai18n.MessageInput{
		{Source: "First", Key: "first.key", Context: "ctx", Namespace: "core", Scope: "frontend", Description: "first desc", Translations: map[string]string{"zh-CN": "第一"}},
		{Source: "Second", Key: "second.key", Translations: map[string]string{"zh-CN": "第二"}},
		{Source: "First", Key: "first.key", Translations: map[string]string{"zh-CN": "第一版"}}, // reuse within same batch
	}, ai18n.AddOptions{})
	if err != nil {
		t.Fatalf("AddBatch: %v", err)
	}
	if report.Total != 3 || report.Added != 2 || report.Existing != 1 || report.Translations != 3 ||
		report.Items[0].Tag != "DrFj" || report.Items[1].Tag != "JF34" || report.Items[2].Tag != "DrFj" || !report.Items[2].Existed {
		t.Fatalf("batch report = %+v", report)
	}
	doc := libReadManifest(t, m.Paths().Manifest)
	if len(doc.Messages) != 2 || doc.Messages[0].Key != "first.key" || doc.Messages[0].Context != "ctx" || doc.Messages[0].Namespace != "core" ||
		doc.Messages[0].Scope != "frontend" || doc.Messages[0].Description != "first desc" {
		t.Fatalf("manifest = %+v", doc.Messages)
	}
	if zh := libReadLocale(t, filepath.Join(m.Paths().Locales, "zh-CN.json")); zh["DrFj"] != "第一版" || zh["JF34"] != "第二" {
		t.Fatalf("zh-CN = %v", zh)
	}
	if !strings.Contains(libReadFile(t, filepath.Join(root, "frontend/src/i18n/messages.ts")), `export const EN_DrFj_first_key = "DrFj";`) {
		t.Fatalf("batch did not generate Vue target")
	}
	libCheckClean(t, m, "batch fixture")

	// NoGenerate skips configured target refresh but still refreshes Go output.
	beforeVue := libReadFile(t, filepath.Join(root, "frontend/src/i18n/messages.ts"))
	report, err = m.AddBatch([]ai18n.MessageInput{{Source: "Third"}}, ai18n.AddOptions{NoGenerate: true})
	if err != nil || report.Added != 1 || report.Items[0].Tag != "JehP" {
		t.Fatalf("no-generate batch report=%+v err=%v", report, err)
	}
	if !strings.Contains(libReadFile(t, m.Paths().GoOutput), "EN_JehP_third") {
		t.Fatalf("no-generate batch did not refresh Go output")
	}
	if got := libReadFile(t, filepath.Join(root, "frontend/src/i18n/messages.ts")); got != beforeVue {
		t.Fatalf("no-generate batch unexpectedly changed Vue output")
	}
	if rep, err := m.Check(); err != nil || len(rep.Violations) == 0 || !strings.Contains(strings.Join(rep.Violations, "|"), "generated vue interface") {
		t.Fatalf("expected stale Vue violation after no-generate: %+v err=%v", rep, err)
	}
}

func TestCatalogLocationsDisabled(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.LocationsDB = "none"
	m.GoOutput = "none"
	libWriteGo(t, root, "backend/server/handler.go", "package server\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\n")
	info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
	_ = info
	// Update must still scan usages/refresh manifest locations without creating SQLite.
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update with disabled locations: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "backend/i18n/locations.sqlite")); !os.IsNotExist(err) {
		t.Fatalf("disabled locations_db still created sqlite: %v", err)
	}
	doc := libReadManifest(t, m.Paths().Manifest)
	if len(doc.Messages) != 1 || len(doc.Messages[0].Locations) != 1 || doc.Messages[0].Locations[0] != "backend/server/handler.go" {
		t.Fatalf("locations with index disabled = %+v", doc.Messages)
	}
	if _, err := m.Locations(ai18n.LocationFilter{}); err == nil || !strings.Contains(err.Error(), "locations index is disabled") {
		t.Fatalf("Locations disabled error = %v", err)
	}
	rep := m.Doctor()
	if !rep.OK || rep.LocationsDB != "" || len(rep.Hints) == 0 {
		t.Fatalf("doctor disabled report = %+v", rep)
	}
}

func TestCatalogGoRuntimeAndNamespaceManifestTargets(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	_, err := m.AddMessage(ai18n.MessageInput{Source: "Sign in", Key: "ui.login.submit", Namespace: "auth", Scope: "frontend", Translations: map[string]string{"zh-CN": "登录"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = m.AddMessage(ai18n.MessageInput{Source: "Internal error", Key: "server.error", Namespace: "core", Scope: "backend", Translations: map[string]string{"zh-CN": "内部错误"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = m.AddMessage(ai18n.MessageInput{Source: "Hello, {name}", Key: "greeting", Context: "greeting", Translations: map[string]string{"zh-CN": "你好，{name}"}})
	if err != nil {
		t.Fatal(err)
	}
	// go_runtime target
	rt, err := m.Generate(ai18n.CodegenOptions{Language: "go_runtime", Output: "backend/i18n/runtime_gen.go", Package: "i18n"})
	if err != nil {
		t.Fatalf("go_runtime generate: %v", err)
	}
	raw := libReadFile(t, rt)
	for _, want := range []string{
		"const manifestJSON =",
		"func TranslateTag(locale, tag string) string",
		"var localeJSON = map[string]string{",
		"func TKey(locale string, key MessageKey, params map[string]string) string",
		"func TranslateKey(locale, key string) string",
		"func CatalogForScope(locale, scope string) map[string]string",
		"func Interpolate(text string, params map[string]string) string",
		"func T(locale, value string, params map[string]string) string",
		"func Normalize(requested string) string",
		"tagByKey[msg.Key] = msg.Tag",
	} {
		libContains(t, raw, want, "generated go_runtime")
	}
	// namespace_manifest target
	nm, err := m.Generate(ai18n.CodegenOptions{Language: "namespace_manifest", Output: "frontend/src/i18n/namespaces.json"})
	if err != nil {
		t.Fatalf("namespace_manifest generate: %v", err)
	}
	var manifestNS struct {
		SchemaVersion int    `json:"schema_version"`
		SourceLocale  string `json:"source_locale"`
		Namespaces    []struct {
			Name     string `json:"name"`
			Messages []struct {
				Tag       string `json:"tag"`
				Key       string `json:"key"`
				Source    string `json:"source"`
				Namespace string `json:"namespace"`
				Scope     string `json:"scope"`
			} `json:"messages"`
		} `json:"namespaces"`
	}
	if err := json.Unmarshal([]byte(libReadFile(t, nm)), &manifestNS); err != nil {
		t.Fatalf("parse namespace manifest: %v", err)
	}
	if manifestNS.SchemaVersion != 1 || manifestNS.SourceLocale != "en-US" || len(manifestNS.Namespaces) != 3 {
		t.Fatalf("namespace manifest = %+v", manifestNS)
	}
	names := []string{manifestNS.Namespaces[0].Name, manifestNS.Namespaces[1].Name, manifestNS.Namespaces[2].Name}
	if strings.Join(names, ",") != "auth,core,default" || manifestNS.Namespaces[0].Messages[0].Key != "ui.login.submit" || manifestNS.Namespaces[1].Messages[0].Scope != "backend" {
		t.Fatalf("namespace groups = %+v", manifestNS.Namespaces)
	}
}

func TestCatalogFrontendUsagePlaceholderOrderAndProvenance(t *testing.T) {
	t.Run("frontend usage scanner", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		m.GeneratorVersion = "v9.9.9-test"
		m.FrontendSourceDirs = []string{"frontend/src"}
		m.CodegenTargets = []ai18n.CodegenTarget{{Language: "vue", Output: "frontend/src/i18n/messages.ts"}}
		first, err := m.AddMessage(ai18n.MessageInput{Source: "Hello", Key: "hello.world", Translations: map[string]string{"zh-CN": "你好"}})
		if err != nil {
			t.Fatal(err)
		}
		second, err := m.AddMessage(ai18n.MessageInput{Source: "Bye", Key: "bye.world", Translations: map[string]string{"zh-CN": "再见"}})
		if err != nil {
			t.Fatal(err)
		}
		if first.VarName != "EN_DrFj_hello_world" || second.VarName != "EN_JF34_bye_world" {
			t.Fatalf("vars = %s %s", first.VarName, second.VarName)
		}
		// Generated Vue output contains provenance and the identifiers, but is skipped by the scanner.
		vueRaw := libReadFile(t, filepath.Join(root, "frontend/src/i18n/messages.ts"))
		libContains(t, vueRaw, "// ai18n schema=1 seed=ai18n version=v9.9.9-test", "provenance header")
		libContains(t, libReadFile(t, m.Paths().GoOutput), "// ai18n schema=1 seed=ai18n version=v9.9.9-test", "Go provenance header")

		libWriteFile(t, filepath.Join(root, "frontend/src/App.vue"), `<script setup lang="ts">
import { EN_DrFj_hello_world, messageKeys } from "./i18n/messages";
const a = EN_DrFj_hello_world;
const b = messageKeys["bye.world"];
</script>
`)
		rep, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Violations) != 0 || rep.Unused != 0 || rep.FrontendUsages != 3 {
			t.Fatalf("frontend clean report = %+v", rep)
		}
		libWriteFile(t, filepath.Join(root, "frontend/src/Bad.ts"), "const x = EN_XXXX_missing;\nconst y = messageKeys[\"missing.key\"];\n")
		rep, err = m.Check()
		if err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(rep.Violations, "\n")
		libContains(t, joined, "frontend/src/Bad.ts:1 unknown frontend message variable EN_XXXX_missing", "unknown frontend var")
		libContains(t, joined, "frontend/src/Bad.ts:2 unknown frontend message key \"missing.key\"", "unknown frontend key")
		// Ignore markers and ignored files suppress findings.
		libWriteFile(t, filepath.Join(root, "frontend/src/Bad.ts"), "// ai18n-ignore\nconst x = EN_XXXX_missing;\n")
		rep, _ = m.Check()
		if len(rep.Violations) != 0 {
			t.Fatalf("ai18n-ignore line still flagged: %+v", rep.Violations)
		}
		libWriteFile(t, filepath.Join(root, "frontend/src/Bad.ts"), "// ai18n-ignore-file\nconst x = EN_XXXX_missing;\n")
		rep, _ = m.Check()
		if len(rep.Violations) != 0 {
			t.Fatalf("ai18n-ignore-file still flagged: %+v", rep.Violations)
		}
		libWriteFile(t, filepath.Join(root, "frontend/src/Bad.ts"), "// placeholder for restore\n")
		libWriteFile(t, filepath.Join(root, "frontend/src/App.vue"), "// use the key map only\nconst b = messageKeys[\"bye.world\"];\n")
		rep, _ = m.Check()
		if rep.Unused != 1 {
			t.Fatalf("expected one unused message when only bye.world is used, got %+v", rep)
		}
	})

	t.Run("placeholder order option and fmt prose false positives", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		// Default strict order rejects natural language reordering.
		_, err := m.AddMessage(ai18n.MessageInput{Source: "{month}/{day}/{year}", Key: "date", Translations: map[string]string{"zh-CN": "{year}-{month}-{day}"}})
		libErrContains(t, err, "placeholder order mismatch", "strict placeholder order")
		// placeholder_order: any accepts same multiset/count while still rejecting missing/renamed placeholders.
		m.PlaceholderOrder = "any"
		info, err := m.AddMessage(ai18n.MessageInput{Source: "{month}/{day}/{year}", Key: "date", Translations: map[string]string{"zh-CN": "{year}-{month}-{day}"}})
		if err != nil || info.Key != "date" {
			t.Fatalf("any placeholder order: %+v %v", info, err)
		}
		_, err = m.AddMessage(ai18n.MessageInput{Source: "Hi {name}", Key: "greet", Translations: map[string]string{"zh-CN": "你好 {other}"}})
		libErrContains(t, err, "placeholder order mismatch", "any placeholder names must match")
		// Ordinary prose percent is not treated as a Go fmt verb.
		_, err = m.AddMessage(ai18n.MessageInput{Source: "100% organic", Key: "organic", Translations: map[string]string{"zh-CN": "100% 有机"}})
		if err != nil {
			t.Fatalf("prose percent false positive: %v", err)
		}
		// Real fmt verbs still validate count/order.
		_, err = m.AddMessage(ai18n.MessageInput{Source: "Hi %s %d", Key: "fmtv", Translations: map[string]string{"zh-CN": "你好 %s"}})
		libErrContains(t, err, "fmt verb count mismatch", "fmt verb still validated")

		cfg, err := ai18n.LoadConfig(writeConfigFile(t, `{"schema_version":1,"source_locale":"en-US","placeholder_order":"any","frontend_source_dirs":["frontend/src"]}`))
		if err != nil {
			t.Fatalf("load config placeholder_order: %v", err)
		}
		m2 := ai18n.New(root)
		if err := m2.ApplyConfig(cfg); err != nil {
			t.Fatalf("apply config: %v", err)
		}
		if m2.PlaceholderOrder != "any" || strings.Join(m2.FrontendSourceDirs, ",") != "frontend/src" {
			t.Fatalf("config applied fields = %+v", m2)
		}
		_, err = ai18n.LoadConfig(writeConfigFile(t, `{"schema_version":1,"source_locale":"en-US","placeholder_order":"loose"}`))
		libErrContains(t, err, "placeholder_order", "invalid placeholder_order")
	})
}

func TestCatalogLocalInstallAddendumPolish(t *testing.T) {
	t.Run("percent signs and fmt verbs", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		info, err := m.AddMessage(ai18n.MessageInput{
			Source:       "Percent 100% complete",
			Key:          "percent.complete",
			Translations: map[string]string{"zh-CN": "完成 100%"},
		})
		if err != nil {
			t.Fatalf("percent add: %v", err)
		}
		if info.Key != "percent.complete" {
			t.Fatalf("percent info = %+v", info)
		}
		if err := m.SetTranslationFor("zh-CN", ai18n.MessageSelector{Source: "Percent 100% complete"}, "完成 100%"); err != nil {
			t.Fatalf("percent set: %v", err)
		}
		if err := m.SetTranslationForKey("zh-CN", "percent.complete", "进度 50%"); err != nil {
			t.Fatalf("percent set by key: %v", err)
		}
		// Real Go fmt verbs and brace placeholders are still validated.
		_, err = m.AddMessage(ai18n.MessageInput{Source: "Hello {name}", Key: "placeholder.check", Translations: map[string]string{"zh-CN": "你好"}})
		libErrContains(t, err, "placeholder count mismatch", "placeholder count still validated")
		_, err = m.AddMessage(ai18n.MessageInput{Source: "Hi %s", Key: "verb.check", Translations: map[string]string{"zh-CN": "嗨"}})
		libErrContains(t, err, "fmt verb count mismatch", "fmt verb still validated")
	})

	t.Run("placeholder order hint and any mode", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		_, err := m.AddMessage(ai18n.MessageInput{
			Source:       "{month}/{day}/{year}",
			Key:          "date.reordered",
			Translations: map[string]string{"zh-CN": "{year}-{month}-{day}"},
		})
		libErrContains(t, err, "placeholder_order: any", "strict placeholder order hint")
		m.PlaceholderOrder = "any"
		if _, err := m.AddMessage(ai18n.MessageInput{
			Source:       "{month}/{day}/{year}",
			Key:          "date.reordered",
			Translations: map[string]string{"zh-CN": "{year}-{month}-{day}"},
		}); err != nil {
			t.Fatalf("placeholder_order any: %v", err)
		}
		_, err = m.AddMessage(ai18n.MessageInput{
			Source:       "Hi {name}",
			Key:          "placeholder.names",
			Translations: map[string]string{"zh-CN": "你好 {other}"},
		})
		libErrContains(t, err, "same placeholder names required", "any placeholder names still validated")
	})

	t.Run("padded source preserved and set hint current", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		info, err := m.AddMessage(ai18n.MessageInput{Source: "  padded source  "})
		if err != nil {
			t.Fatalf("padded add: %v", err)
		}
		doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
		if len(doc.Messages) != 1 || doc.Messages[0].Source != "  padded source  " {
			t.Fatalf("manifest source was trimmed: %+v", doc.Messages)
		}
		if err := m.SetTranslationFor("zh-CN", ai18n.MessageSelector{Source: "  padded source  "}, "  填充来源  "); err != nil {
			t.Fatalf("padded set: %v", err)
		}
		locales := libReadLocale(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json"))
		if locales[info.Tag] != "  填充来源  " {
			t.Fatalf("translation whitespace was trimmed: %q", locales[info.Tag])
		}
		err = m.SetTranslationFor("zh-CN", ai18n.MessageSelector{Source: "Missing source"}, "x")
		libErrContains(t, err, `ain add "Missing source"`, "copy-pastable add hint")
		libNotContains(t, err.Error(), "-add", "stale -add hint removed")
	})

	t.Run("scanner ranges, assignment extraction and raw literal formatting", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		vueRel := "src/App.vue"
		vue := "<template>\n  <button aria-label=\"Save changes\">Save</button>\n  <div>Static visible copy</div>\n</template>\n<script setup>\nconst message = \"Some hardcoded message\"\n</script>\n"
		libWriteFile(t, filepath.Join(root, vueRel), vue)
		goRel := "src/main.go"
		goSrc := "package main\n\nvar _ = i18n.M(\"Hello there\")\n"
		libWriteFile(t, filepath.Join(root, goRel), goSrc)

		report, err := m.Scan()
		if err != nil {
			t.Fatalf("Scan: %v", err)
		}
		if len(report.Errors) != 1 {
			t.Fatalf("scan errors = %+v, want one raw literal", report.Errors)
		}
		raw := report.Errors[0]
		if raw.Text != `i18n.M("Hello there")` || raw.StartByte < 0 || raw.EndByte > len(goSrc) ||
			goSrc[raw.StartByte:raw.EndByte] != raw.Text {
			t.Fatalf("raw literal finding = %+v, source %q", raw, goSrc)
		}
		formatted := ai18n.FormatScanFinding(raw)
		if !strings.Contains(formatted, fmt.Sprintf("%q", raw.Text)) {
			t.Fatalf("formatted raw literal = %q, want quoted %q", formatted, raw.Text)
		}
		if strings.Contains(formatted, `i18n.M(\"Hello there\"\"`) {
			t.Fatalf("formatted raw literal has dangling quote: %q", formatted)
		}

		texts := map[string]ai18n.ScanFinding{}
		for _, w := range report.Warnings {
			texts[w.Text] = w
			if w.Text != "" && (w.StartByte < 0 || w.StartByte >= w.EndByte) {
				t.Fatalf("warning missing byte range: %+v", w)
			}
			if strings.Contains(w.Text, "const message") || strings.Contains(w.Text, "<script") {
				t.Fatalf("scanner reported whole code snippet: %+v", w)
			}
		}
		for _, want := range []string{"Save changes", "Save", "Static visible copy", "Some hardcoded message"} {
			if _, ok := texts[want]; !ok {
				t.Fatalf("scan warnings missing %q: %+v", want, report.Warnings)
			}
		}
		if w := texts["Save changes"]; w.Kind != "jsx_attribute" || vue[w.StartByte:w.EndByte] != "Save changes" {
			t.Fatalf("attribute finding range/kind = %+v", w)
		}
		if w := texts["Some hardcoded message"]; w.Kind != "js_string_assignment" || vue[w.StartByte:w.EndByte] != "Some hardcoded message" {
			t.Fatalf("assignment finding range/kind = %+v", w)
		}
	})
}

func TestCatalogSearchTagComments(t *testing.T) {
	t.Run("search tag selector batch update and locale comments", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		info, err := m.AddMessage(ai18n.MessageInput{Source: "Auto save", Key: "auto.save", Namespace: "glossary", Translations: map[string]string{"zh-CN": "自动保存"}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := m.AddMessage(ai18n.MessageInput{Source: "Hello world", Key: "hello.world"}); err != nil {
			t.Fatal(err)
		}
		results, err := m.Search("自动", "")
		if err != nil || len(results) != 1 || results[0].Tag != info.Tag || results[0].Locale != "zh-CN" || results[0].Text != "自动保存" {
			t.Fatalf("search translation = %+v %v", results, err)
		}
		results, err = m.Search(info.Tag, "")
		if err != nil || len(results) != 1 || results[0].Variable != info.VarName {
			t.Fatalf("search UNID = %+v %v", results, err)
		}
		if err := m.SetTranslationFor("zh-CN", ai18n.MessageSelector{Tag: info.Tag}, "自动保存！"); err != nil {
			t.Fatalf("set by tag: %v", err)
		}
		localePath := filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json")
		raw := libReadFile(t, localePath)
		raw = strings.Replace(raw, "  \""+info.Tag+"\"", "  // reviewer note: keep this translation\n  \""+info.Tag+"\"", 1)
		libWriteFile(t, localePath, raw)
		if err := m.SetTranslationFor("zh-CN", ai18n.MessageSelector{Source: "Hello world"}, "你好世界"); err != nil {
			t.Fatalf("set with comment: %v", err)
		}
		updated := libReadFile(t, localePath)
		libContains(t, updated, "// reviewer note: keep this translation", "locale comment preserved")
		results, err = m.Search("自动保存！", "zh-CN")
		if err != nil || len(results) != 1 || results[0].Tag != info.Tag {
			t.Fatalf("translation after comment edit = %+v %v", results, err)
		}
		if _, err := m.AddBatch([]ai18n.MessageInput{{Tag: info.Tag, Translations: map[string]string{"zh-CN": "自动保存。"}}}, ai18n.AddOptions{NoGenerate: true}); err != nil {
			t.Fatalf("batch update by tag: %v", err)
		}
		results, err = m.Search("自动保存。", "zh-CN")
		if err != nil || len(results) != 1 || results[0].Tag != info.Tag {
			t.Fatalf("batch by tag translation = %+v %v", results, err)
		}
		libCheckClean(t, m, "after search/tag/comment")
	})

}

func TestCatalogI18nLocaleSourceBundleAndSplit(t *testing.T) {
	t.Run("bundle default with order and comments", func(t *testing.T) {
		root := libNewRoot(t)
		dir := filepath.Join(root, "backend", "i18n", "locales")
		for _, locale := range []string{"en-US", "zh-CN"} {
			if err := os.Remove(filepath.Join(dir, locale+".json")); err != nil {
				t.Fatal(err)
			}
		}
		m := ai18n.New(root)
		m.LocaleFormat = "i18n"
		m.LocaleLayout = "bundle"
		m.LocaleOrder = []string{"zh-CN"}
		info, err := m.AddMessage(ai18n.MessageInput{
			Source: "Line one\nLine two", Key: "multi.line",
			Translations: map[string]string{"zh-CN": "第一行\n第二行"},
		})
		if err != nil {
			t.Fatal(err)
		}
		bundlePath := filepath.Join(dir, "all.i18n")
		raw := libReadFile(t, bundlePath)
		want := fmt.Sprintf("\"%s\":\n  en-US:\n    %q\n  zh-CN:\n    %q\n", info.Tag, "Line one\nLine two", "第一行\n第二行")
		if !strings.Contains(raw, want) {
			t.Fatalf("bundle format missing:\n%s\nin:\n%s", want, raw)
		}
		// # comments are comments; en-US:/zh-CN: markers are syntax. Comments
		// attached to the key and to a translation survive rewrites.
		raw = "# key-level note\n" + raw
		raw = strings.Replace(raw, "  zh-CN:\n", "  # zh review note\n  zh-CN:\n", 1)
		libWriteFile(t, bundlePath, raw)
		if err := m.SetTranslationFor("zh-CN", ai18n.MessageSelector{Tag: info.Tag}, "您好\n世界"); err != nil {
			t.Fatalf("set bundle translation: %v", err)
		}
		updated := libReadFile(t, bundlePath)
		libContains(t, updated, "# key-level note", "bundle key comment preserved")
		libContains(t, updated, "  # zh review note\n  zh-CN:\n", "bundle locale comment preserved")
		libContains(t, updated, fmt.Sprintf("\"%s\":\n  en-US:\n    %q\n  # zh review note\n  zh-CN:\n    %q", info.Tag, "Line one\nLine two", "您好\n世界"), "bundle order and stacked value")
		libCheckClean(t, m, "bundle locale")
		out, err := m.Generate(ai18n.CodegenOptions{Language: "locale_json", Output: "generated/zh-CN.json", Locale: "zh-CN"})
		if err != nil {
			t.Fatal(err)
		}
		var generated map[string]string
		if err := json.Unmarshal([]byte(libReadFile(t, out)), &generated); err != nil {
			t.Fatal(err)
		}
		if generated[info.Tag] != "您好\n世界" {
			t.Fatalf("generated locale_json value = %q", generated[info.Tag])
		}
	})

	t.Run("split files and new-locale scaffold", func(t *testing.T) {
		root := libNewRoot(t)
		dir := filepath.Join(root, "backend", "i18n", "locales")
		for _, locale := range []string{"en-US", "zh-CN"} {
			if err := os.Remove(filepath.Join(dir, locale+".json")); err != nil {
				t.Fatal(err)
			}
		}
		m := ai18n.New(root)
		m.LocaleFormat = "i18n"
		m.LocaleLayout = "split"
		info, err := m.AddMessage(ai18n.MessageInput{
			Source: "Coffee", Key: "product.coffee",
			Translations: map[string]string{"zh-CN": "咖啡"},
		})
		if err != nil {
			t.Fatal(err)
		}
		zhPath := filepath.Join(dir, "zh-CN.i18n")
		raw := libReadFile(t, zhPath)
		want := fmt.Sprintf("\"%s\":\n  \"咖啡\"\n", info.Tag)
		if !strings.Contains(raw, want) {
			t.Fatalf("split format missing %q in:\n%s", want, raw)
		}
		libWriteFile(t, zhPath, "# reviewer note\n"+raw)
		if err := m.SetTranslationFor("zh-CN", ai18n.MessageSelector{Source: "Coffee"}, "咖啡豆"); err != nil {
			t.Fatal(err)
		}
		updated := libReadFile(t, zhPath)
		libContains(t, updated, "# reviewer note\n"+fmt.Sprintf("\"%s\":\n  \"咖啡豆\"\n", info.Tag), "split comment preserved")
		if err := m.NewLocale("es-ES"); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "es-ES.i18n")); err != nil {
			t.Fatalf("new-locale in split project did not create es-ES.i18n: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "es-ES.json")); err == nil {
			t.Fatal("new-locale in split project unexpectedly created JSON")
		}
	})

	t.Run("syntax errors carry line numbers", func(t *testing.T) {
		root := libNewRoot(t)
		dir := filepath.Join(root, "backend", "i18n", "locales")
		for _, locale := range []string{"en-US", "zh-CN"} {
			_ = os.Remove(filepath.Join(dir, locale+".json"))
		}
		libWriteFile(t, filepath.Join(dir, "all.i18n"), "\"DrFj\":\n  \"Coffee\"\n")
		m := ai18n.New(root)
		_, err := m.Locales()
		libErrContains(t, err, "all.i18n:2", "bundle syntax error line number")
	})
}

func TestCatalogConvertLegacyAndVersionFreshness(t *testing.T) {
	t.Run("convert legacy m_ project and split/bundle", func(t *testing.T) {
		root := t.TempDir()
		libWriteManifest(t, filepath.Join(root, "backend/i18n/manifest.json"), ai18n.Manifest{
			SchemaVersion: 1, Seed: libTestSeed, SourceLocale: "en-US", TagPrefix: "m_", TagLength: 4,
			Messages: []ai18n.ManifestMessage{{Tag: "m_DrFj", Source: "Hello", Locations: []string{}}},
		})
		libWriteLocale(t, filepath.Join(root, "backend/i18n/locales/en-US.json"), map[string]string{"m_DrFj": "Hello"})
		libWriteLocale(t, filepath.Join(root, "backend/i18n/locales/zh-CN.json"), map[string]string{"m_DrFj": "你好"})
		m := ai18n.New(root)
		reportBefore, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(reportBefore.Violations, "\n")
		libContains(t, joined, "unsupported manifest header", "legacy header error")
		libContains(t, joined, "ain convert", "legacy header hint")
		report, err := m.Convert("i18n", "bundle", "", true, false)
		if err != nil {
			t.Fatalf("convert: %v", err)
		}
		if report.StrippedTagPrefix != "m_" || len(report.Outputs) != 1 {
			t.Fatalf("convert report = %+v", report)
		}
		doc := libReadManifest(t, filepath.Join(root, "backend/i18n/manifest.json"))
		if doc.TagPrefix != "" || len(doc.Messages) != 1 || doc.Messages[0].Tag != "DrFj" {
			t.Fatalf("converted manifest = %+v", doc)
		}
		raw := libReadFile(t, filepath.Join(root, "backend/i18n/locales/all.i18n"))
		libContains(t, raw, "\"DrFj\":\n  en-US:\n    \"Hello\"\n  zh-CN:\n    \"你好\"", "converted bundle")
		if _, err := m.Check(); err != nil {
			t.Fatalf("check after convert: %v", err)
		}
		if _, err := m.Convert("i18n", "split", "", true, false); err != nil {
			t.Fatalf("convert split: %v", err)
		}
		libContains(t, libReadFile(t, filepath.Join(root, "backend/i18n/locales/zh-CN.i18n")), "\"DrFj\":\n  \"你好\"", "split output")
	})

	t.Run("check ignores generator version provenance", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		m.GeneratorVersion = "dev"
		if _, err := m.AddMessage(ai18n.MessageInput{Source: "Hello", Key: "hello", Translations: map[string]string{"zh-CN": "你好"}}); err != nil {
			t.Fatal(err)
		}
		m.GeneratorVersion = "v9.9.9"
		libCheckClean(t, m, "cross-version freshness")
		// Body text containing version=... must still be freshness-checked.
		root2 := libNewRoot(t)
		m2 := ai18n.New(root2)
		m2.GeneratorVersion = "dev"
		if _, err := m2.AddMessage(ai18n.MessageInput{Source: "Version version=1 token", Key: "ver.msg", Translations: map[string]string{"zh-CN": "版本 version=1 标记"}}); err != nil {
			t.Fatal(err)
		}
		doc := libReadManifest(t, filepath.Join(root2, "backend/i18n/manifest.json"))
		doc.Messages[0].Source = "Version version=2 token"
		libWriteManifest(t, filepath.Join(root2, "backend/i18n/manifest.json"), doc)
		locPath := filepath.Join(root2, "backend/i18n/locales/en-US.json")
		loc := libReadLocale(t, locPath)
		loc[doc.Messages[0].Tag] = "Version version=2 token"
		libWriteLocale(t, locPath, loc)
		rep, err := m2.Check()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(rep.Violations, "\n"), "messages_gen.go is stale") {
			t.Fatalf("version= body change was masked: %v", rep.Violations)
		}
	})
}

func TestCatalogRetestScannerAndAddConflict(t *testing.T) {
	t.Run("frontend scanner ignores constants/comments and reads semantic calls", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		m.FrontendSourceDirs = []string{"frontend/src"}
		if _, err := m.AddMessage(ai18n.MessageInput{Source: "Hello", Key: "hello.world", Translations: map[string]string{"zh-CN": "你好"}}); err != nil {
			t.Fatal(err)
		}
		if _, err := m.AddMessage(ai18n.MessageInput{Source: "Bye", Key: "bye.world", Translations: map[string]string{"zh-CN": "再见"}}); err != nil {
			t.Fatal(err)
		}
		libWriteFile(t, filepath.Join(root, "frontend/src/App.ts"), `// EN_XXXX_comment_only
const UI_MOCK_SCENARIOS = ["x"];
const ACCOUNT_TYPE_LABELS = { a: "b" };
const text = "EN_XXXX_string_only";
const a = EN_DrFj_hello_world;
const b = t("bye.world"); // EN_XXXX_inline_comment
`)
		rep, err := m.Check()
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Violations) != 0 || rep.Unused != 0 || rep.FrontendUsages != 2 {
			t.Fatalf("scanner precision report = %+v", rep)
		}
		libWriteFile(t, filepath.Join(root, "frontend/src/App.ts"), `const x = t("missing.key");`+"\n")
		rep, _ = m.Check()
		if !strings.Contains(strings.Join(rep.Violations, "\n"), `unknown frontend message key "missing.key"`) {
			t.Fatalf("semantic unknown key missed: %+v", rep.Violations)
		}
		m.FrontendSourceDirs = []string{"frontend/src", "frontend/missing"}
		rep, _ = m.Check()
		if !strings.Contains(strings.Join(rep.Violations, "\n"), "frontend_source_dirs entry") {
			t.Fatalf("missing frontend source dir not reported: %+v", rep.Violations)
		}
	})

	t.Run("duplicate add cannot overwrite context or translation", func(t *testing.T) {
		root := libNewRoot(t)
		m := ai18n.New(root)
		if _, err := m.AddMessage(ai18n.MessageInput{Source: "Month", Key: "ui.month", Context: "date picker", Translations: map[string]string{"zh-CN": "月份"}}); err != nil {
			t.Fatal(err)
		}
		_, err := m.AddMessage(ai18n.MessageInput{Source: "Month", Key: "ui.month", Context: "other", Translations: map[string]string{"zh-CN": "月"}})
		libErrContains(t, err, "context", "duplicate context conflict")
		_, err = m.AddMessage(ai18n.MessageInput{Source: "Month", Key: "ui.month", Context: "date picker", Translations: map[string]string{"zh-CN": "月"}})
		libErrContains(t, err, "already exists", "duplicate translation conflict")
		if _, err := m.AddBatch([]ai18n.MessageInput{{Source: "Month", Key: "ui.month", Context: "other", Translations: map[string]string{"zh-CN": "月"}}}, ai18n.AddOptions{NoGenerate: true}); err == nil {
			t.Fatal("batch duplicate context overwrite allowed")
		}
		doc := libReadManifest(t, filepath.Join(root, "backend/i18n/manifest.json"))
		if len(doc.Messages) != 1 || doc.Messages[0].Context != "date picker" {
			t.Fatalf("manifest mutated: %+v", doc.Messages)
		}
		if got := libReadLocale(t, filepath.Join(root, "backend/i18n/locales/zh-CN.json"))[doc.Messages[0].Tag]; got != "月份" {
			t.Fatalf("translation mutated: %q", got)
		}
	})
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	libWriteFile(t, path, content)
	return path
}
