package tests

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
	"github.com/FachengG/handyid"
)

// enhancedStructuredSeed is a handyid Enhanced-profile Structured Seed fixture.
// ai18n v1.1.0 uses handyid Basic mode with plain string seeds only, so this
// value must be rejected.
const enhancedStructuredSeed = `00112233445566778899aabbccddeeff.HIDSEED1.eyJmb3JtYXRfdmVyc2lvbiI6MSwicHJvZmlsZSI6ImVuaGFuY2VkIiwiYWxnb3JpdGhtIjoiaGFuZHlpZC12MSIsImFscGhhYmV0IjoiMzQ1N0RGSEpQUlRhZWZoam5ydHkiLCJtaW5fbGVuZ3RoIjo0LCJtYXhfbGVuZ3RoIjoxNiwiZmVhdHVyZXMiOnsiY2hlY2tzdW0iOnsiZW5hYmxlZCI6dHJ1ZSwidmVyc2lvbiI6MX0sInJlYWRhYmlsaXR5Ijp7ImVuYWJsZWQiOnRydWUsIm1heF9jb25zZWN1dGl2ZV9zYW1lIjoxLCJtYXhfdG90YWxfb2NjdXJyZW5jZXNfcGVyX2NoYXJhY3RlciI6MCwiZm9yYmlkZGVuX3BhdHRlcm5zIjpbXSwiY2hlY2tfY2hlY2tzdW1fYm91bmRhcnkiOnRydWV9LCJjYW5kaWRhdGVfY29ycmVjdGlvbiI6eyJlbmFibGVkIjpmYWxzZX19fQ.59079ef913a2ee5a8ac7d697ad61fa2fd41389e2f777c96bb1ac231f49bbc9f6`

func TestV106StructuredSeedsRejectedInBasicMode(t *testing.T) {
	basicStructured, err := handyid.GenerateStructuredSeedString(handyid.BasicOptions())
	if err != nil {
		t.Fatalf("generate basic structured seed: %v", err)
	}
	cryptoSeed, err := handyid.GenerateStructuredSeedString(handyid.CryptographicOptions())
	if err != nil {
		t.Fatalf("generate cryptographic structured seed: %v", err)
	}
	signedSeed, err := handyid.GenerateStructuredSeedString(handyid.Options{
		Signature: &handyid.SignatureOptions{Enabled: true},
	})
	if err != nil {
		t.Fatalf("generate signed structured seed: %v", err)
	}
	for _, tc := range []struct {
		name string
		seed string
	}{
		{"enhanced", enhancedStructuredSeed},
		{"basic-structured", basicStructured},
		{"cryptographic", cryptoSeed},
		{"signed", signedSeed},
		{"corrupt-structured", "abc.HIDSEED1.bad.bad"},
	} {
		if _, err := ai18n.NewTagCodec(tc.seed); err == nil || !strings.Contains(err.Error(), "Structured Seeds are not supported") {
			t.Fatalf("%s NewTagCodec error = %v, want Structured Seed rejection", tc.name, err)
		}
	}
}

func TestV106RandomSeedPlainBasic(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-f]{32}$`)
	first, err := ai18n.RandomSeed()
	if err != nil {
		t.Fatalf("RandomSeed: %v", err)
	}
	second, err := ai18n.RandomSeed()
	if err != nil {
		t.Fatalf("RandomSeed: %v", err)
	}
	if !pattern.MatchString(first) || !pattern.MatchString(second) || first == second {
		t.Fatalf("RandomSeed plain seeds = %q / %q, want distinct 32-char lowercase hex", first, second)
	}
	codec, err := ai18n.NewTagCodec(first)
	if err != nil {
		t.Fatalf("NewTagCodec(random plain seed): %v", err)
	}
	if codec.Seed() != first {
		t.Fatalf("Seed() = %q, want %q", codec.Seed(), first)
	}
	if codec.MinLength() != 4 || codec.MaxLength() != 12 {
		t.Fatalf("length bounds = %d..%d, want 4..12", codec.MinLength(), codec.MaxLength())
	}
	if codec.TotalSlots() != 4311578947360000 {
		t.Fatalf("TotalSlots() = %d, want Basic capacity", codec.TotalSlots())
	}
	for _, slot := range []int64{1, 2, 160000, 160001} {
		tag := codec.TagForSlot(slot)
		if len(tag) < 4 || len(tag) > 12 {
			t.Fatalf("slot %d tag %q outside 4..12", slot, tag)
		}
		if back, ok := codec.SlotForTag(tag); !ok || back != slot {
			t.Fatalf("slot %d tag %q roundtrip = %d,%v", slot, tag, back, ok)
		}
	}
	if codec.TagForSlot(1) != libTagCodec(t, first).TagForSlot(1) {
		t.Fatal("random plain seed tag is not deterministic")
	}
}

func TestV106PlainSeedManifestAndConvert(t *testing.T) {
	const seed = "my-custom-seed"
	codec, err := ai18n.NewTagCodec(seed)
	if err != nil {
		t.Fatalf("NewTagCodec(%q): %v", seed, err)
	}
	tags := []string{codec.TagForSlot(1), codec.TagForSlot(2), codec.TagForSlot(3)}
	sources := []string{"Hello", "World", "Other"}

	root := libNewRoot(t)
	messages := make([]ai18n.ManifestMessage, len(tags))
	en := map[string]string{}
	zh := map[string]string{}
	for i := range tags {
		messages[i] = ai18n.ManifestMessage{Tag: tags[i], Source: sources[i], Locations: []string{}}
		en[tags[i]] = sources[i]
		zh[tags[i]] = "译" + sources[i]
	}
	libWriteManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"), ai18n.Manifest{
		SchemaVersion: 1, Seed: seed, SourceLocale: "en-US", TagPrefix: "", TagLength: 4, Messages: messages,
	})
	libWriteLocale(t, filepath.Join(root, "backend", "i18n", "locales", "en-US.json"), en)
	libWriteLocale(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json"), zh)

	m := ai18n.New(root)
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update(plain seed manifest): %v", err)
	}
	libCheckClean(t, m, "plain seed manifest")
	info := libAddOK(t, m, "Fourth", map[string]string{"zh-CN": "译Fourth"})
	if want := codec.TagForSlot(4); info.Tag != want {
		t.Fatalf("add tag = %q, want %q", info.Tag, want)
	}
	generated := libReadFile(t, m.Paths().GoOutput)
	libContains(t, generated, "EN_"+info.Tag+"_fourth", "plain seed generated Go variable")

	cfgPath := filepath.Join(t.TempDir(), ai18n.ConfigFile)
	if err := ai18n.SaveConfig(cfgPath, ai18n.Config{SchemaVersion: 1, SourceLocale: "en-US", Seed: seed}); err != nil {
		t.Fatalf("SaveConfig(plain seed): %v", err)
	}
	cfg, err := ai18n.LoadConfig(cfgPath)
	if err != nil || cfg.Seed != seed {
		t.Fatalf("LoadConfig(plain seed) = %q, err=%v", cfg.Seed, err)
	}

	legacyRoot := t.TempDir()
	legacyTags := []string{"m_" + codec.TagForSlot(1), "m_" + codec.TagForSlot(2)}
	libWriteManifest(t, filepath.Join(legacyRoot, "backend", "i18n", "manifest.json"), ai18n.Manifest{
		SchemaVersion: 1, Seed: seed, SourceLocale: "en-US", TagPrefix: "m_", TagLength: 4, Messages: []ai18n.ManifestMessage{
			{Tag: legacyTags[0], Source: "Hello", Locations: []string{}},
			{Tag: legacyTags[1], Source: "World", Locations: []string{}},
		},
	})
	libWriteLocale(t, filepath.Join(legacyRoot, "backend", "i18n", "locales", "en-US.json"), map[string]string{
		legacyTags[0]: "Hello", legacyTags[1]: "World",
	})
	libWriteLocale(t, filepath.Join(legacyRoot, "backend", "i18n", "locales", "zh-CN.json"), map[string]string{
		legacyTags[0]: "你好", legacyTags[1]: "世界",
	})
	legacy := ai18n.New(legacyRoot)
	report, err := legacy.Convert("i18n", "bundle", "", true, false)
	if err != nil {
		t.Fatalf("convert legacy plain-seed catalog: %v", err)
	}
	if report.StrippedTagPrefix != "m_" || report.Seed != seed {
		t.Fatalf("convert report prefix=%q seed=%q, want m_ / %q", report.StrippedTagPrefix, report.Seed, seed)
	}
	doc := libReadManifest(t, filepath.Join(legacyRoot, "backend", "i18n", "manifest.json"))
	if doc.TagPrefix != "" || len(doc.Messages) != 2 || doc.Messages[0].Tag != codec.TagForSlot(1) {
		t.Fatalf("converted manifest = %+v", doc)
	}
	bundle := libReadFile(t, filepath.Join(legacyRoot, "backend", "i18n", "locales", "all.i18n"))
	libContains(t, bundle, codec.TagForSlot(1), "converted bundle tag")
	if got := ai18n.MessageVarName("en-US", "Hello", codec.TagForSlot(1)); !strings.HasPrefix(got, "EN_"+codec.TagForSlot(1)+"_") {
		t.Fatalf("MessageVarName = %q", got)
	}
}
