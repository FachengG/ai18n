package tests

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func v115ShuffledLess(a, b string) bool {
	ha := sha256.Sum256([]byte(a))
	hb := sha256.Sum256([]byte(b))
	if cmp := bytes.Compare(ha[:], hb[:]); cmp != 0 {
		return cmp < 0
	}
	return a < b
}

func v115Shuffled(keys []string) []string {
	out := append([]string(nil), keys...)
	sort.Slice(out, func(i, j int) bool { return v115ShuffledLess(out[i], out[j]) })
	return out
}

// v115JSONObjectKeys extracts top-level object keys in raw source order.
func v115JSONObjectKeys(t *testing.T, raw string) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		t.Fatalf("decode JSON start: %v\n%s", err, raw)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		t.Fatalf("JSON does not start with object: %v\n%s", tok, raw)
	}
	var keys []string
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			t.Fatalf("decode JSON key: %v\n%s", err, raw)
		}
		key, ok := keyTok.(string)
		if !ok {
			t.Fatalf("JSON object key is not a string: %v", keyTok)
		}
		keys = append(keys, key)
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			t.Fatalf("decode JSON value for %q: %v\n%s", key, err, raw)
		}
	}
	if _, err := dec.Token(); err != nil {
		t.Fatalf("decode JSON end: %v\n%s", err, raw)
	}
	return keys
}

type v115OrderedJSON struct {
	keys []string
	obj  map[string]*v115OrderedJSON
	arr  []*v115OrderedJSON
}

func v115ParseOrderedJSON(t *testing.T, raw string) *v115OrderedJSON {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	var parse func() *v115OrderedJSON
	parse = func() *v115OrderedJSON {
		tok, err := dec.Token()
		if err != nil {
			t.Fatalf("decode JSON token: %v\n%s", err, raw)
		}
		switch v := tok.(type) {
		case json.Delim:
			switch v {
			case '{':
				node := &v115OrderedJSON{obj: map[string]*v115OrderedJSON{}}
				for dec.More() {
					keyTok, err := dec.Token()
					if err != nil {
						t.Fatalf("decode object key: %v", err)
					}
					key, ok := keyTok.(string)
					if !ok {
						t.Fatalf("object key not string: %v", keyTok)
					}
					node.keys = append(node.keys, key)
					node.obj[key] = parse()
				}
				if _, err := dec.Token(); err != nil {
					t.Fatalf("decode object end: %v", err)
				}
				return node
			case '[':
				node := &v115OrderedJSON{}
				for dec.More() {
					node.arr = append(node.arr, parse())
				}
				if _, err := dec.Token(); err != nil {
					t.Fatalf("decode array end: %v", err)
				}
				return node
			}
		}
		return &v115OrderedJSON{}
	}
	return parse()
}

func v115AddOrderCatalog(t *testing.T, m *ai18n.Manager, count int) []ai18n.MessageInfo {
	t.Helper()
	batch := make([]ai18n.MessageInput, 0, count)
	for i := 0; i < count; i++ {
		key := ""
		if i%3 != 0 {
			key = fmt.Sprintf("ns%d.message_%02d", i%2, i)
		}
		namespace := fmt.Sprintf("ns%d", i%2)
		translations := map[string]string{"zh-CN": fmt.Sprintf("译文 %02d", i)}
		if i == count-1 {
			// Keep one translation empty/missing to verify empty values are
			// preserved while ordering stays identical across locales.
			translations = nil
		}
		batch = append(batch, ai18n.MessageInput{
			Source:       fmt.Sprintf("Message number %02d", i),
			Key:          key,
			Namespace:    namespace,
			Scope:        "frontend",
			Translations: translations,
		})
	}
	report, err := m.AddBatch(batch, ai18n.AddOptions{NoGenerate: true})
	if err != nil {
		t.Fatalf("AddBatch: %v", err)
	}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	return report.Items
}

func v115ExpectedOrders(t *testing.T, doc ai18n.Manifest) (tags []string, keyed []string, keyedIndex map[string]string) {
	t.Helper()
	allTags := make([]string, 0, len(doc.Messages))
	byTag := map[string]ai18n.ManifestMessage{}
	for _, msg := range doc.Messages {
		allTags = append(allTags, msg.Tag)
		byTag[msg.Tag] = msg
	}
	tags = v115Shuffled(allTags)
	keyedIndex = map[string]string{}
	for _, tag := range tags {
		msg := byTag[tag]
		name := msg.Key
		if name == "" {
			name = msg.Tag
		}
		keyedIndex[tag] = name
		keyed = append(keyed, name)
	}
	return tags, keyed, keyedIndex
}

func TestV115ShuffledLocaleJSONOrder(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	v115AddOrderCatalog(t, m, 24)
	doc := libReadManifest(t, m.Paths().Manifest)
	expectedTags, expectedKeyed, _ := v115ExpectedOrders(t, doc)
	if len(expectedTags) != 24 {
		t.Fatalf("tag count = %d, want 24", len(expectedTags))
	}

	sortedTags := append([]string(nil), expectedTags...)
	sort.Strings(sortedTags)
	if strings.Join(expectedTags, ",") == strings.Join(sortedTags, ",") {
		t.Fatalf("test catalog unexpectedly in lexicographic order: %v", expectedTags)
	}

	type localeResult struct {
		keys []string
		raw  string
	}
	gen := func(lang, out, locale string) localeResult {
		t.Helper()
		path, err := m.Generate(ai18n.CodegenOptions{Language: lang, Output: "gen/" + out, Locale: locale})
		if err != nil {
			t.Fatalf("Generate(%s,%s): %v", lang, locale, err)
		}
		raw := libReadFile(t, path)
		return localeResult{keys: v115JSONObjectKeys(t, raw), raw: raw}
	}

	en := gen("locale_json", "en-US.json", "en-US")
	zh := gen("locale_json", "zh-CN.json", "zh-CN")
	for _, got := range []localeResult{en, zh} {
		if strings.Join(got.keys, ",") != strings.Join(expectedTags, ",") {
			t.Fatalf("locale_json key order = %v, want shuffled tag order %v", got.keys, expectedTags)
		}
	}
	if en.raw != gen("locale_json", "en-US-again.json", "en-US").raw {
		t.Fatal("locale_json output is not deterministic across regeneration")
	}

	keyedEn := gen("locale_json_keyed", "keyed-en-US.json", "en-US")
	keyedZh := gen("locale_json_keyed", "keyed-zh-CN.json", "zh-CN")
	for _, got := range []localeResult{keyedEn, keyedZh} {
		if strings.Join(got.keys, ",") != strings.Join(expectedKeyed, ",") {
			t.Fatalf("locale_json_keyed key order = %v, want shuffled key order %v", got.keys, expectedKeyed)
		}
	}
	var enValues, zhValues map[string]string
	if err := json.Unmarshal([]byte(en.raw), &enValues); err != nil {
		t.Fatalf("parse en-US locale_json: %v", err)
	}
	if err := json.Unmarshal([]byte(zh.raw), &zhValues); err != nil {
		t.Fatalf("parse zh-CN locale_json: %v", err)
	}
	lastTag := doc.Messages[len(doc.Messages)-1].Tag
	if _, ok := zhValues[lastTag]; !ok || zhValues[lastTag] != "" {
		t.Fatalf("missing translation for %s = %q, want present empty string", lastTag, zhValues[lastTag])
	}
	if len(enValues) != 24 || len(zhValues) != 24 {
		t.Fatalf("locale_json sizes = %d/%d, want 24", len(enValues), len(zhValues))
	}

	// Generic targets use the same shuffled tag order across languages, not
	// source-sorted order.
	orderOfTags := func(content string) []string {
		t.Helper()
		type pos struct {
			tag string
			idx int
		}
		list := make([]pos, 0, len(expectedTags))
		for _, tag := range expectedTags {
			idx := strings.Index(content, `"`+tag+`"`)
			if idx < 0 {
				t.Fatalf("generated output missing quoted tag %q:\n%s", tag, content)
			}
			list = append(list, pos{tag, idx})
		}
		sort.Slice(list, func(i, j int) bool { return list[i].idx < list[j].idx })
		out := make([]string, len(list))
		for i, p := range list {
			out[i] = p.tag
		}
		return out
	}
	goPath, err := m.Generate(ai18n.CodegenOptions{Language: "go", Output: "gen/messages.go", Package: "i18n"})
	if err != nil {
		t.Fatalf("Generate go: %v", err)
	}
	tsPath, err := m.Generate(ai18n.CodegenOptions{Language: "typescript", Output: "gen/messages.ts"})
	if err != nil {
		t.Fatalf("Generate typescript: %v", err)
	}
	goOrder := orderOfTags(libReadFile(t, goPath))
	tsOrder := orderOfTags(libReadFile(t, tsPath))
	for _, order := range [][]string{goOrder, tsOrder} {
		if strings.Join(order, ",") != strings.Join(expectedTags, ",") {
			t.Fatalf("generic target order = %v, want shuffled %v", order, expectedTags)
		}
	}
	if len(goOrder) != len(expectedTags) {
		t.Fatalf("generic target tag count = %d, want %d", len(goOrder), len(expectedTags))
	}
}

func TestV115ShuffledI18nAndLegacyJSONLocale(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	v115AddOrderCatalog(t, m, 20)
	doc := libReadManifest(t, m.Paths().Manifest)
	expectedTags, _, _ := v115ExpectedOrders(t, doc)

	// Legacy JSON locale source files written by AddBatch share the same
	// shuffled key order across locales.
	for _, locale := range []string{"en-US", "zh-CN"} {
		raw := libReadFile(t, filepath.Join(root, "backend", "i18n", "locales", locale+".json"))
		keys := v115JSONObjectKeys(t, raw)
		if strings.Join(keys, ",") != strings.Join(expectedTags, ",") {
			t.Fatalf("%s.json key order = %v, want shuffled %v", locale, keys, expectedTags)
		}
	}

	// .i18n bundle and split layouts use the same shuffled tag order and are
	// stable across regeneration.
	i18nRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(i18nRoot, "backend", "i18n", "locales"), 0o755); err != nil {
		t.Fatal(err)
	}
	libWriteManifest(t, filepath.Join(i18nRoot, "backend", "i18n", "manifest.json"), libBaseManifest("en-US"))
	mi := ai18n.New(i18nRoot)
	mi.LocaleFormat = "i18n"
	mi.LocaleLayout = "bundle"
	v115AddOrderCatalog(t, mi, 20)
	docI := libReadManifest(t, mi.Paths().Manifest)
	expectedI, _, _ := v115ExpectedOrders(t, docI)
	bundlePath := filepath.Join(i18nRoot, "backend", "i18n", "locales", "all.i18n")
	extractBundleKeys := func(raw string) []string {
		var keys []string
		for _, line := range strings.Split(raw, "\n") {
			if strings.HasPrefix(line, `"`) && strings.Contains(line, `":`) {
				key := strings.TrimSuffix(strings.SplitN(line, `":`, 2)[0], `"`)
				key = strings.TrimPrefix(key, `"`)
				keys = append(keys, key)
			}
		}
		return keys
	}
	bundleBefore := libReadFile(t, bundlePath)
	if got := extractBundleKeys(bundleBefore); strings.Join(got, ",") != strings.Join(expectedI, ",") {
		t.Fatalf("all.i18n key order = %v, want shuffled %v", got, expectedI)
	}
	if _, err := mi.Update(); err != nil {
		t.Fatalf("Update bundle again: %v", err)
	}
	if got := libReadFile(t, bundlePath); got != bundleBefore {
		t.Fatal("all.i18n output is not deterministic across regeneration")
	}

	mi.LocaleLayout = "split"
	if _, err := mi.Convert("i18n", "split", "", true, false); err != nil {
		t.Fatalf("Convert split: %v", err)
	}
	if _, err := mi.Update(); err != nil {
		t.Fatalf("Update split: %v", err)
	}
	for _, locale := range []string{"en-US", "zh-CN"} {
		raw := libReadFile(t, filepath.Join(i18nRoot, "backend", "i18n", "locales", locale+".i18n"))
		if got := extractBundleKeys(raw); strings.Join(got, ",") != strings.Join(expectedI, ",") {
			t.Fatalf("%s.i18n key order = %v, want shuffled %v", locale, got, expectedI)
		}
	}
}

func TestV115ShuffledNamespaceManifestOrder(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	v115AddOrderCatalog(t, m, 24)
	doc := libReadManifest(t, m.Paths().Manifest)
	expectedTags, _, _ := v115ExpectedOrders(t, doc)

	path, err := m.Generate(ai18n.CodegenOptions{Language: "namespace_manifest", Output: "gen/namespaces.json"})
	if err != nil {
		t.Fatalf("Generate namespace_manifest: %v", err)
	}
	raw := libReadFile(t, path)
	// Validate formatted JSON still parses and is indented inside nested
	// custom-marshaled locale maps.
	var decoded struct {
		Namespaces []struct {
			Name     string `json:"name"`
			Messages []struct {
				Tag string `json:"tag"`
			} `json:"messages"`
			Locales map[string]map[string]string `json:"locales"`
		} `json:"namespaces"`
	}
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatalf("parse namespace_manifest: %v\n%s", err, raw)
	}
	if !strings.Contains(raw, "\"locales\": {\n") || !strings.Contains(raw, "\n        \"") {
		t.Fatalf("namespace_manifest nested locale maps are not indented:\n%s", raw)
	}
	tagMessages := map[string]ai18n.ManifestMessage{}
	for _, msg := range doc.Messages {
		tagMessages[msg.Tag] = msg
	}
	for _, ns := range decoded.Namespaces {
		var nsTags []string
		orderSeen := map[string]bool{}
		for _, msg := range ns.Messages {
			nsTags = append(nsTags, msg.Tag)
			orderSeen[msg.Tag] = true
		}
		wantNS := make([]string, 0, len(nsTags))
		for _, tag := range expectedTags {
			if orderSeen[tag] && tagMessages[tag].Namespace == ns.Name {
				wantNS = append(wantNS, tag)
			}
		}
		if strings.Join(nsTags, ",") != strings.Join(wantNS, ",") {
			t.Fatalf("namespace %s messages order = %v, want shuffled %v", ns.Name, nsTags, wantNS)
		}
		if len(ns.Locales["en-US"]) != len(wantNS) || len(ns.Locales["zh-CN"]) != len(wantNS) {
			t.Fatalf("namespace %s locale sizes = %d/%d, want %d", ns.Name, len(ns.Locales["en-US"]), len(ns.Locales["zh-CN"]), len(wantNS))
		}
	}
	// Verify each locale object's raw JSON key order is the shuffled order and
	// identical between en-US and zh-CN (not lexicographic map order).
	ordered := v115ParseOrderedJSON(t, raw)
	nsArr := ordered.obj["namespaces"].arr
	if len(nsArr) == 0 {
		t.Fatal("namespace_manifest has no namespaces")
	}
	for i, nsNode := range nsArr {
		localesNode := nsNode.obj["locales"]
		enKeys := localesNode.obj["en-US"].keys
		zhKeys := localesNode.obj["zh-CN"].keys
		if strings.Join(enKeys, ",") != strings.Join(zhKeys, ",") {
			t.Fatalf("namespace %d locale key orders differ: en-US=%v zh-CN=%v", i, enKeys, zhKeys)
		}
		// Compare against shuffled order filtered to this namespace's messages.
		want := make([]string, 0, len(enKeys))
		nsTagSet := map[string]bool{}
		for _, m := range decoded.Namespaces[i].Messages {
			nsTagSet[m.Tag] = true
		}
		for _, tag := range expectedTags {
			if nsTagSet[tag] {
				want = append(want, tag)
			}
		}
		if strings.Join(enKeys, ",") != strings.Join(want, ",") {
			t.Fatalf("namespace %d locale key order = %v, want shuffled %v", i, enKeys, want)
		}
		lex := append([]string(nil), enKeys...)
		sort.Strings(lex)
		if strings.Join(enKeys, ",") == strings.Join(lex, ",") && len(enKeys) > 2 {
			t.Fatalf("namespace %d locale keys are still lexicographic: %v", i, enKeys)
		}
	}
	// Regeneration deterministic.
	path2, err := m.Generate(ai18n.CodegenOptions{Language: "namespace_manifest", Output: "gen/namespaces2.json"})
	if err != nil {
		t.Fatalf("Generate namespace_manifest again: %v", err)
	}
	if libReadFile(t, path2) != raw {
		t.Fatal("namespace_manifest output is not deterministic across regeneration")
	}
}
