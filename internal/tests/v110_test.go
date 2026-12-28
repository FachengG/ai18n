package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
	"github.com/FachengG/handyid"
)

func TestHandyIDSignatureSeedRejectedClearly(t *testing.T) {
	signedSeed, err := handyid.GenerateStructuredSeedString(handyid.Options{
		Signature: &handyid.SignatureOptions{Enabled: true},
	})
	if err != nil {
		t.Fatalf("generate signed handyid structured seed: %v", err)
	}
	if _, err := ai18n.NewTagCodec(signedSeed); err == nil || !strings.Contains(err.Error(), "Structured Seeds are not supported") {
		t.Fatalf("NewTagCodec(signed seed) error = %v, want clear Structured Seed rejection", err)
	}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := ai18n.SaveConfig(cfgPath, ai18n.Config{SchemaVersion: 1, Seed: signedSeed}); err == nil || !strings.Contains(err.Error(), "Structured Seeds are not supported") {
		t.Fatalf("SaveConfig(signed seed) error = %v, want Structured Seed rejection", err)
	}
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("SaveConfig(signed seed) wrote config file: %v", err)
	}

	root := t.TempDir()
	res := cliRun(t, root, "", "init", "--source-locale", "en-US", "--seed", signedSeed, "--json")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "Structured Seeds are not supported") {
		t.Fatalf("init signed seed code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if entries, err := os.ReadDir(root); err != nil {
		t.Fatal(err)
	} else if len(entries) != 0 {
		t.Fatalf("failed init with signed seed created files: %v", entries)
	}
}

func TestHandyIDStructuredSeedsRejectedInBasicOnlyMode(t *testing.T) {
	basicStructured, err := handyid.GenerateStructuredSeedString(handyid.BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	enhanced, err := handyid.GenerateStructuredSeedString(handyid.EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	cryptoSeed, err := handyid.GenerateStructuredSeedString(handyid.CryptographicOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		seed string
	}{
		{"basic-structured", basicStructured},
		{"enhanced", enhanced},
		{"cryptographic", cryptoSeed},
	} {
		if _, err := ai18n.NewTagCodec(tc.seed); err == nil || !strings.Contains(err.Error(), "Structured Seeds are not supported") {
			t.Fatalf("%s NewTagCodec error = %v, want Structured Seed rejection", tc.name, err)
		}
	}
	for _, tc := range []struct {
		name string
		seed string
	}{
		{"default", ai18n.DefaultSeed},
		{"random-plain", mustRandomSeed(t)},
		{"user-provided", "user-provided-seed"},
	} {
		codec, err := ai18n.NewTagCodec(tc.seed)
		if err != nil {
			t.Fatalf("%s NewTagCodec: %v", tc.name, err)
		}
		if tag := codec.TagForSlot(1); tag == "" {
			t.Fatalf("%s TagForSlot(1) is empty", tc.name)
		}
	}
}

func TestHandyIDSignatureSeedRejectedInWritePaths(t *testing.T) {
	signedSeed, err := handyid.GenerateStructuredSeedString(handyid.Options{
		Signature: &handyid.SignatureOptions{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	cliRunOK(t, root, "", "init", "--source-locale", "en-US", "--locale-format", "json", "--json")
	cliRunOK(t, root, "", "add", "Hello", "--translation", "zh-CN=你好", "--json")
	// Replace only the manifest seed with the signature-enabled seed so the
	// config remains loadable and the manifest write paths are exercised.
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	editSeedField(t, manifestPath, signedSeed)
	genPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
	localePath := filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json")
	genBefore, err := os.ReadFile(genPath)
	if err != nil {
		t.Fatal(err)
	}
	localeBefore, err := os.ReadFile(localePath)
	if err != nil {
		t.Fatal(err)
	}

	generate := cliRun(t, root, "", "generate", "--json")
	if generate.Code != 1 || generate.Stdout != "" || !strings.Contains(generate.Stderr, "Structured Seeds are not supported") {
		t.Fatalf("generate on signed-seed manifest code=%d stdout=%q stderr=%q", generate.Code, generate.Stdout, generate.Stderr)
	}
	if genAfter, err := os.ReadFile(genPath); err != nil || string(genAfter) != string(genBefore) {
		t.Fatalf("generate modified Go output on signed-seed manifest: %v", err)
	}
	set := cliRun(t, root, "", "set", "zh-CN", "--source", "Hello", "--text", "您好", "--json")
	if set.Code != 1 || set.Stdout != "" || !strings.Contains(set.Stderr, "Structured Seeds are not supported") {
		t.Fatalf("set on signed-seed manifest code=%d stdout=%q stderr=%q", set.Code, set.Stdout, set.Stderr)
	}
	if localeAfter, err := os.ReadFile(localePath); err != nil || string(localeAfter) != string(localeBefore) {
		t.Fatalf("set modified locale on signed-seed manifest: %v", err)
	}
	newLocale := cliRun(t, root, "", "new-locale", "ja-JP", "--json")
	if newLocale.Code != 1 || newLocale.Stdout != "" || !strings.Contains(newLocale.Stderr, "Structured Seeds are not supported") {
		t.Fatalf("new-locale on signed-seed manifest code=%d stdout=%q stderr=%q", newLocale.Code, newLocale.Stdout, newLocale.Stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "backend", "i18n", "locales", "ja-JP.json")); !os.IsNotExist(err) {
		t.Fatalf("new-locale created ja-JP.json on signed-seed manifest: %v", err)
	}
	doctor := cliRun(t, root, "", "doctor", "--json")
	if doctor.Code != 1 || !strings.Contains(doctor.Stdout, "Structured Seeds are not supported") || !strings.Contains(doctor.Stdout, "handyid Basic mode only") {
		t.Fatalf("doctor on signed-seed manifest code=%d stdout=%q stderr=%q", doctor.Code, doctor.Stdout, doctor.Stderr)
	}
}

func TestV110CLIJSONFixes(t *testing.T) {
	root := t.TempDir()
	cliRunOK(t, root, "", "init", "--source-locale", "en-US", "--locale-format", "json", "--json")
	cliRunOK(t, root, "", "add", "Hello", "--json")

	interactive := cliRun(t, root, "", "add", "Hi", "--interactive", "--json")
	if interactive.Code != 2 || interactive.Stdout != "" || !strings.Contains(interactive.Stderr, "--interactive cannot be combined with --json") {
		t.Fatalf("interactive+json code=%d stdout=%q stderr=%q", interactive.Code, interactive.Stdout, interactive.Stderr)
	}

	help := decodeJSONObject(t, cliRunOK(t, root, "", "help", "--json").Stdout)
	flags, _ := help["global_flags"].([]any)
	foundVersion := false
	for _, item := range flags {
		if item == "--version" {
			foundVersion = true
		}
	}
	if !foundVersion {
		t.Fatalf("help --json global_flags missing --version: %v", flags)
	}

	// new-locale --json reports the JSON file it actually writes even if an
	// unrelated stale .yaml file exists beside it.
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	if err := os.WriteFile(filepath.Join(localesDir, "fr-FR.yaml"), []byte("stale: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	localeRes := cliRunOK(t, root, "", "new-locale", "fr-FR", "--json")
	localeReport := decodeJSONObject(t, localeRes.Stdout)
	gotPath, _ := localeReport["path"].(string)
	if !filepath.IsAbs(gotPath) {
		gotPath = filepath.Join(root, gotPath)
	}
	if gotPath != filepath.Join(localesDir, "fr-FR.json") || localeReport["format"] != "json" {
		t.Fatalf("new-locale report = %v, want fr-FR.json", localeReport)
	}
	if _, err := os.Stat(filepath.Join(localesDir, "fr-FR.json")); err != nil {
		t.Fatalf("new-locale did not write fr-FR.json: %v", err)
	}
}

func editSeedField(t *testing.T, path, seed string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["seed"] = seed
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustRandomSeed(t *testing.T) string {
	t.Helper()
	seed, err := ai18n.RandomSeed()
	if err != nil {
		t.Fatal(err)
	}
	return seed
}
