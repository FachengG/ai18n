package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateAcceptsRegisteredWarningKinds(t *testing.T) {
	cfg := Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"swift_ui_string", "python_http_error", "js_parse_error", "jsx_text"}}
	if err := Validate(cfg); err != nil {
		t.Fatalf("Validate registered kinds: %v", err)
	}
	cfg.ScanIgnoreKinds = []string{"not_a_kind"}
	if err := Validate(cfg); err == nil || !strings.Contains(err.Error(), "unknown warning kind") {
		t.Fatalf("Validate unknown kind error = %v", err)
	}
	if err := Validate(Config{SchemaVersion: 2}); err == nil {
		t.Fatal("expected schema_version error")
	}
}

func TestLoadSaveRoundTripStrictJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".ai18n.json")
	cfg := Config{SchemaVersion: 1, SourceLocale: "en-US", ScanIgnoreKinds: []string{"swift_multiline_string"}}
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if loaded.SourceLocale != "en-US" || len(loaded.ScanIgnoreKinds) != 1 || loaded.ScanIgnoreKinds[0] != "swift_multiline_string" {
		t.Fatalf("round trip = %+v", loaded)
	}
	if err := os.WriteFile(path, []byte(`{"schema_version":1,"bogus_field":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("strict JSON error = %v", err)
	}
}

func TestValidateExtensionVocabulary(t *testing.T) {
	cfg := Config{
		SchemaVersion:            1,
		ScanMixedUnitsAdd:        []string{"mmol", "rep"},
		ScanMixedUnitsRemove:     []string{"min"},
		ScanCopyAttributesAdd:    []string{":value", "summary", "v-bind:label"},
		ScanCopyAttributesRemove: []string{"text"},
		FrontendKeyCallersAdd:    []string{"translateKey", "i18n.translate", "$t"},
	}
	if err := Validate(cfg); err != nil {
		t.Fatalf("valid extension config: %v", err)
	}
	path := filepath.Join(t.TempDir(), ".ai18n.json")
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if len(loaded.ScanMixedUnitsAdd) != 2 || len(loaded.ScanCopyAttributesRemove) != 1 ||
		len(loaded.FrontendKeyCallersAdd) != 3 {
		t.Fatalf("extension round trip = %+v", loaded)
	}
	bad := []Config{
		{SchemaVersion: 1, ScanMixedUnitsAdd: []string{"mmol/L"}},
		{SchemaVersion: 1, ScanMixedUnitsRemove: []string{" "}},
		{SchemaVersion: 1, ScanCopyAttributesAdd: []string{""}},
		{SchemaVersion: 1, ScanCopyAttributesRemove: []string{"a b"}},
		{SchemaVersion: 1, FrontendKeyCallersAdd: []string{"foo..bar"}},
		{SchemaVersion: 1, FrontendKeyCallersAdd: []string{"a+b"}},
		{SchemaVersion: 1, FrontendKeyCallersAdd: []string{" spaced"}},
	}
	for i, candidate := range bad {
		if err := Validate(candidate); err == nil {
			t.Errorf("invalid extension config #%d accepted: %+v", i, candidate)
		}
	}
}
