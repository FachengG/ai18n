package tests

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestV108ScanIgnoreKinds(t *testing.T) {
	root := t.TempDir()
	libWriteFile(t, filepath.Join(root, "backend", "scan.go"), `package backend

import (
	"errors"
	"net/http"

	"example.com/i18n"
)

func handler(w http.ResponseWriter) {
	_ = errors.New("load environment")
	http.Error(w, "bad request", http.StatusBadRequest)
	_ = i18n.M("raw literal")
}
`)
	m := ai18n.New(root)
	m.ScanDirs = []string{"backend"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Errors) != 1 || len(report.Warnings) != 2 {
		t.Fatalf("baseline scan errors=%+v warnings=%+v", report.Errors, report.Warnings)
	}
	wantKinds := map[string]bool{}
	for _, warning := range report.Warnings {
		wantKinds[warning.Kind] = true
	}
	if !wantKinds["go_error_text"] || !wantKinds["go_http_error"] {
		t.Fatalf("baseline warning kinds = %v, want go_error_text + go_http_error", wantKinds)
	}

	m.ScanIgnoreKinds = []string{" GO_ERROR_TEXT ", "go_http_error"}
	report, err = m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Errors) != 1 || report.Errors[0].Kind != "raw_i18n_literal" {
		t.Fatalf("errors must never be suppressed: %+v", report.Errors)
	}
	if len(report.Warnings) != 0 || report.Ignored != 2 {
		t.Fatalf("suppressed scan warnings=%+v ignored=%d, want 0 warnings / 2 ignored", report.Warnings, report.Ignored)
	}

	work := t.TempDir()
	validCfg := filepath.Join(work, "valid.yaml")
	if err := ai18n.SaveConfig(validCfg, ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: []string{"go_error_text"}}); err != nil {
		t.Fatalf("valid scan_ignore_kinds config rejected: %v", err)
	}
	loaded, err := ai18n.LoadConfig(validCfg)
	if err != nil || len(loaded.ScanIgnoreKinds) != 1 || loaded.ScanIgnoreKinds[0] != "go_error_text" {
		t.Fatalf("loaded config = %+v err=%v", loaded.ScanIgnoreKinds, err)
	}
	applied := ai18n.New(t.TempDir())
	if err := applied.ApplyConfig(loaded); err != nil || len(applied.ScanIgnoreKinds) != 1 || applied.ScanIgnoreKinds[0] != "go_error_text" {
		t.Fatalf("ApplyConfig ScanIgnoreKinds = %v err=%v", applied.ScanIgnoreKinds, err)
	}
	jsonCfg := filepath.Join(work, "valid.json")
	if err := ai18n.SaveConfig(jsonCfg, ai18n.Config{
		SchemaVersion:   1,
		ScanAllowlist:   []string{"Acme"},
		ScanIgnoreKinds: []string{"go_error_text", "go_http_error"},
	}); err != nil {
		t.Fatalf("valid JSON scan_ignore_kinds config rejected: %v", err)
	}
	loadedJSON, err := ai18n.LoadConfig(jsonCfg)
	if err != nil || len(loadedJSON.ScanAllowlist) != 1 || len(loadedJSON.ScanIgnoreKinds) != 2 || loadedJSON.ScanIgnoreKinds[1] != "go_http_error" {
		t.Fatalf("JSON config loaded = %+v err=%v", loadedJSON, err)
	}
	// Re-running init over an existing config without a manifest must preserve
	// scanner suppression settings.
	preserveRoot := t.TempDir()
	if err := ai18n.SaveConfig(filepath.Join(preserveRoot, ".ai18n.yaml"), ai18n.Config{
		SchemaVersion:   1,
		SourceLocale:    "en-US",
		ScanAllowlist:   []string{"Acme"},
		ScanIgnoreKinds: []string{"go_error_text"},
	}); err != nil {
		t.Fatal(err)
	}
	cliRun(t, t.TempDir(), "", "--root", preserveRoot, "init", "--source-locale", "en-US")
	preserved := cliLoadConfig(t, filepath.Join(preserveRoot, ".ai18n.yaml"))
	if len(preserved.ScanAllowlist) != 1 || preserved.ScanAllowlist[0] != "Acme" || len(preserved.ScanIgnoreKinds) != 1 || preserved.ScanIgnoreKinds[0] != "go_error_text" {
		t.Fatalf("init dropped scanner suppression config: allow=%v kinds=%v", preserved.ScanAllowlist, preserved.ScanIgnoreKinds)
	}
	for _, tc := range []struct {
		kinds []string
		want  string
	}{
		{[]string{"  "}, "kind must not be empty"},
		{[]string{"loud"}, "unknown warning kind"},
		{[]string{"raw_i18n_literal"}, "errors (raw_i18n_literal) cannot be suppressed"},
	} {
		err := ai18n.SaveConfig(filepath.Join(work, "bad.yaml"), ai18n.Config{SchemaVersion: 1, ScanIgnoreKinds: tc.kinds})
		if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "scan_ignore_kinds") {
			t.Fatalf("SaveConfig(%v) error = %v, want %q + scan_ignore_kinds", tc.kinds, err, tc.want)
		}
	}
}

func runCLIBinary(bin, stdin string, args ...string) (stdout, stderr string, code int) {
	cmd := exec.Command(bin, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			code = -1
		}
	}
	return outBuf.String(), errBuf.String(), code
}

func TestV108CLICompatibilityAlias(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}} {
		for _, bin := range []string{cliBinPath, cliLegacyBinPath} {
			stdout, stderr, code := runCLIBinary(bin, "", args...)
			if code != 0 || stderr != "" || stdout != "ai18n "+cliTestVersion+"\n" {
				t.Fatalf("%s %v code=%d stdout=%q stderr=%q", bin, args, code, stdout, stderr)
			}
		}
	}
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help", "status"}} {
		legacyOut, legacyErr, legacyCode := runCLIBinary(cliLegacyBinPath, "", args...)
		primaryOut, primaryErr, primaryCode := runCLIBinary(cliBinPath, "", args...)
		if legacyCode != 0 || legacyErr != "" || primaryCode != 0 || primaryErr != "" || legacyOut != primaryOut {
			t.Fatalf("wrapper parity %v: legacy code=%d err=%q primary code=%d err=%q", args, legacyCode, legacyErr, primaryCode, primaryErr)
		}
		if !strings.Contains(legacyOut, "ai18n manages") && !strings.Contains(legacyOut, "Usage: ai18n") {
			t.Fatalf("wrapper %v output is not ai18n-branded: %q", args, legacyOut)
		}
		if strings.Contains(legacyOut, "ain manages") || strings.Contains(legacyOut, "Usage: ain") {
			t.Fatalf("wrapper %v output still uses ain branding: %q", args, legacyOut)
		}
	}
	_, badErr, badCode := runCLIBinary(cliLegacyBinPath, "", "no-such-command")
	if badCode != 2 || !strings.Contains(badErr, `ai18n: unknown command "no-such-command"`) {
		t.Fatalf("legacy wrapper unknown command code=%d stderr=%q", badCode, badErr)
	}
	_, usageErr, usageCode := runCLIBinary(cliLegacyBinPath, "", "version", "extra")
	if usageCode != 2 || !strings.Contains(usageErr, "Usage: ai18n version") {
		t.Fatalf("legacy wrapper usage error code=%d stderr=%q", usageCode, usageErr)
	}
	work := t.TempDir()
	_, missingErr, missingCode := runCLIBinary(cliLegacyBinPath, "", "--config", filepath.Join(work, "missing.yaml"), "check")
	if missingCode != 1 || !strings.Contains(missingErr, "ai18n: config file not found") {
		t.Fatalf("legacy wrapper missing config code=%d stderr=%q", missingCode, missingErr)
	}

	primaryRoot, legacyRoot := t.TempDir(), t.TempDir()
	cliRunOK(t, work, "", "--root", primaryRoot, "init", "--source-locale", "en-US")
	cliRunOK(t, work, "", "--root", legacyRoot, "init", "--source-locale", "en-US")
	primaryOut, primaryErr, primaryCode := runCLIBinary(cliBinPath, "Hello stdin\n", "--root", primaryRoot, "add", "-", "--no-prompt", "--json")
	legacyOut, legacyErr, legacyCode := runCLIBinary(cliLegacyBinPath, "Hello stdin\n", "--root", legacyRoot, "add", "-", "--no-prompt", "--json")
	if primaryCode != 0 || legacyCode != 0 || primaryErr != "" || legacyErr != "" || primaryOut != legacyOut {
		t.Fatalf("stdin add parity primary code=%d stderr=%q out=%q; legacy code=%d stderr=%q out=%q", primaryCode, primaryErr, primaryOut, legacyCode, legacyErr, legacyOut)
	}
	primaryManifest := libReadFile(t, filepath.Join(primaryRoot, "backend", "i18n", "manifest.json"))
	legacyManifest := libReadFile(t, filepath.Join(legacyRoot, "backend", "i18n", "manifest.json"))
	if primaryManifest != legacyManifest {
		t.Fatalf("stdin add manifests differ between primary and legacy wrapper")
	}
}
