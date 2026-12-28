package tests

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestV119CheckJSONFieldsAndCompactStaleOutput(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好", "--no-prompt")
	cliRunOK(t, work, "", "--root", root, "add", "World", "--translation", "zh-CN=世界", "--no-prompt")
	cliWriteFile(t, filepath.Join(root, "backend", "handler.go"), `package backend

import "example.com/project/backend/i18n"

var _ = i18n.EN_DrFj_hello
var _ = i18n.EN_JF34_world
`)

	check := cliRun(t, work, "", "--root", root, "check", "--json")
	if check.Code != 1 {
		t.Fatalf("check --json code=%d stdout=%q stderr=%q", check.Code, check.Stdout, check.Stderr)
	}
	var report struct {
		OK               bool     `json:"ok"`
		Usages           int      `json:"usages"`
		GoUsages         int      `json:"go_usages"`
		StaleLocations   int      `json:"stale_locations"`
		GeneratorVersion string   `json:"generator_version"`
		Violations       []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(check.Stdout), &report); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, check.Stdout)
	}
	if report.OK || report.Usages != 2 || report.GoUsages != 2 || report.StaleLocations != 2 ||
		report.GeneratorVersion == "" || len(report.Violations) != 2 {
		t.Fatalf("check --json feedback fields = %+v", report)
	}

	human := cliRun(t, work, "", "--root", root, "check")
	if human.Code != 1 || human.Stdout != "" {
		t.Fatalf("check code=%d stdout=%q stderr=%q", human.Code, human.Stdout, human.Stderr)
	}
	if !strings.Contains(human.Stderr, "ai18n: FAIL (2)") ||
		!strings.Contains(human.Stderr, `manifest has 2 stale location entries (run "ain update")`) ||
		strings.Contains(human.Stderr, "manifest locations stale for DrFj") ||
		strings.Contains(human.Stderr, "manifest locations stale for JF34") {
		t.Fatalf("compact stale check stderr = %q", human.Stderr)
	}
	verbose := cliRun(t, work, "", "--root", root, "check", "--verbose")
	if verbose.Code != 1 || verbose.Stdout != "" {
		t.Fatalf("check --verbose code=%d stdout=%q stderr=%q", verbose.Code, verbose.Stdout, verbose.Stderr)
	}
	if !strings.Contains(verbose.Stderr, "manifest locations stale for DrFj") ||
		!strings.Contains(verbose.Stderr, "manifest locations stale for JF34") ||
		strings.Contains(verbose.Stderr, `manifest has 2 stale location entries`) {
		t.Fatalf("verbose stale check stderr = %q", verbose.Stderr)
	}

	upd := cliRunOK(t, work, "", "--root", root, "update", "--json")
	var updReport struct {
		Changed      int      `json:"changed"`
		ChangedFiles []string `json:"changed_files"`
	}
	if err := json.Unmarshal([]byte(upd.Stdout), &updReport); err != nil {
		t.Fatalf("parse update JSON: %v\n%s", err, upd.Stdout)
	}
	if updReport.Changed == 0 || len(updReport.ChangedFiles) != updReport.Changed {
		t.Fatalf("update changed report = %+v", updReport)
	}
	joined := strings.Join(updReport.ChangedFiles, "\n")
	if !strings.Contains(joined, "backend/i18n/manifest.json") {
		t.Fatalf("changed_files missing manifest: %v", updReport.ChangedFiles)
	}
	okCheck := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var cleanRaw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(okCheck.Stdout), &cleanRaw); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, okCheck.Stdout)
	}
	if _, ok := cleanRaw["stale_locations"]; !ok {
		t.Fatalf("clean check JSON missing stale_locations: %s", okCheck.Stdout)
	}
	var clean struct {
		OK             bool     `json:"ok"`
		StaleLocations int      `json:"stale_locations"`
		Violations     []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(okCheck.Stdout), &clean); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, okCheck.Stdout)
	}
	if !clean.OK || clean.StaleLocations != 0 || len(clean.Violations) != 0 {
		t.Fatalf("clean check report = %+v", clean)
	}
	quiet := cliRunOK(t, work, "", "--root", root, "update", "--quiet")
	if strings.TrimSpace(quiet.Stdout) == "" || !strings.Contains(quiet.Stdout, "changed=0") {
		t.Fatalf("quiet idempotent update stdout = %q", quiet.Stdout)
	}
	idem := cliRunOK(t, work, "", "--root", root, "update", "--json")
	var idemRaw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(idem.Stdout), &idemRaw); err != nil {
		t.Fatalf("parse idempotent update JSON: %v\n%s", err, idem.Stdout)
	}
	var idemReport struct {
		Changed      int      `json:"changed"`
		ChangedFiles []string `json:"changed_files"`
	}
	if err := json.Unmarshal([]byte(idem.Stdout), &idemReport); err != nil {
		t.Fatalf("parse idempotent update report: %v", err)
	}
	if _, ok := idemRaw["changed_files"]; !ok || idemReport.Changed != 0 || len(idemReport.ChangedFiles) != 0 {
		t.Fatalf("idempotent update report = %s", idem.Stdout)
	}
	if _, ok := idemRaw["added"]; !ok || string(idemRaw["added"]) != "{}" {
		t.Fatalf("idempotent update added must be an empty JSON object: %s", idem.Stdout)
	}
}

func TestV119GeneratedVersionOverrideAndProvenance(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliInitProject(t, root)
	configPath := filepath.Join(root, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, configPath)
	cfg.GeneratedVersion = "v9.9.9"
	cliSaveConfig(t, configPath, cfg)
	cliRunOK(t, work, "", "--root", root, "update")
	goPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
	gen := libReadFile(t, goPath)
	if !strings.Contains(gen, "// ai18n schema=1 seed=ai18n version=v9.9.9") {
		t.Fatalf("generated header does not use generated_version:\n%s", gen)
	}
	check := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var report struct {
		GeneratorVersion string `json:"generator_version"`
	}
	if err := json.Unmarshal([]byte(check.Stdout), &report); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, check.Stdout)
	}
	if report.GeneratorVersion != "v9.9.9" {
		t.Fatalf("check generator_version = %q", report.GeneratorVersion)
	}
	// Freshness intentionally ignores the provenance version token.
	libWriteFile(t, goPath, strings.Replace(gen, "version=v9.9.9", "version=v1.2.3", 1))
	cliRunOK(t, work, "", "--root", root, "check")
	for _, cmd := range []string{"doctor", "status"} {
		res := cliRunOK(t, work, "", "--root", root, cmd, "--json")
		var diag struct {
			Version                string   `json:"version"`
			GeneratorVersion       string   `json:"generator_version"`
			GeneratorVersionSource string   `json:"generator_version_source"`
			CLIVersion             string   `json:"cli_version"`
			GeneratedVersionPinned bool     `json:"generated_version_pinned"`
			Hints                  []string `json:"hints"`
		}
		if err := json.Unmarshal([]byte(res.Stdout), &diag); err != nil {
			t.Fatalf("parse %s JSON: %v\n%s", cmd, err, res.Stdout)
		}
		if diag.GeneratorVersion != "v9.9.9" || diag.GeneratorVersionSource != "config:generated_version" ||
			diag.CLIVersion != "v1.0.0-test" || !diag.GeneratedVersionPinned {
			t.Fatalf("%s pinned diagnostics = %+v", cmd, diag)
		}
		if cmd == "doctor" && (diag.Version != "v9.9.9" || !strings.Contains(strings.Join(diag.Hints, "\n"), "config generated_version pins generated headers to v9.9.9 while this CLI binary is v1.0.0-test")) {
			t.Fatalf("doctor version/hint = %+v", diag)
		}
	}
	unpinnedRoot := t.TempDir()
	unpinnedWork := t.TempDir()
	cliInitProject(t, unpinnedRoot)
	diagRes := cliRunOK(t, unpinnedWork, "", "--root", unpinnedRoot, "doctor", "--json")
	var unpinned struct {
		Version                string `json:"version"`
		GeneratorVersion       string `json:"generator_version"`
		GeneratorVersionSource string `json:"generator_version_source"`
		CLIVersion             string `json:"cli_version"`
		GeneratedVersionPinned bool   `json:"generated_version_pinned"`
	}
	if err := json.Unmarshal([]byte(diagRes.Stdout), &unpinned); err != nil {
		t.Fatalf("parse unpinned doctor JSON: %v", err)
	}
	if unpinned.Version != "v1.0.0-test" || unpinned.GeneratorVersion != "v1.0.0-test" ||
		unpinned.GeneratorVersionSource != "cli" || unpinned.CLIVersion != "v1.0.0-test" || unpinned.GeneratedVersionPinned {
		t.Fatalf("unpinned doctor diagnostics = %+v", unpinned)
	}

	// Invalid generated_version values are rejected.
	for _, bad := range []string{" v9", "v9 ", "v9 9", "v9\n9"} {
		if err := ai18n.New(root).ApplyConfig(ai18n.Config{SchemaVersion: 1, GeneratedVersion: bad}); err == nil || !strings.Contains(err.Error(), "generated_version") {
			t.Fatalf("ApplyConfig(generated_version=%q) err = %v, want validation error", bad, err)
		}
	}
	m2 := ai18n.New(root)
	m2.CLIVersion = "v1.2.3"
	if err := m2.ApplyConfig(ai18n.Config{SchemaVersion: 1, GeneratedVersion: "v9.9.9"}); err != nil {
		t.Fatal(err)
	}
	if v, src := m2.GeneratorVersionInfo(); v != "v9.9.9" || src != "config:generated_version" || !m2.GeneratedVersionPinned {
		t.Fatalf("pinned GeneratorVersionInfo = %q %q pinned=%v", v, src, m2.GeneratedVersionPinned)
	}
	if err := m2.ApplyConfig(ai18n.Config{SchemaVersion: 1}); err != nil {
		t.Fatal(err)
	}
	if v, src := m2.GeneratorVersionInfo(); v != "v1.2.3" || src != "cli" || m2.GeneratedVersionPinned {
		t.Fatalf("cleared pin GeneratorVersionInfo = %q %q pinned=%v", v, src, m2.GeneratedVersionPinned)
	}
}

func TestV119GeneratedFilePatternsSkipScanAndFrontend(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.FrontendSourceDirs = []string{"frontend/src"}
	m.ScanDirs = []string{"."}
	m.GeneratedFilePatterns = []string{"*.gen.ts", "*_connect.ts"}
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source: "Hello", Key: "greeting", Scope: "frontend",
		Translations: map[string]string{"zh-CN": "你好"},
	}); err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	libWriteFile(t, filepath.Join(root, "frontend", "src", "api.gen.ts"), `export const stale = EN_XXXX_missing;
export const staleKey = messageKeys["missing.key"];
export const label = "Hardcoded label";
`)
	libWriteFile(t, filepath.Join(root, "frontend", "src", "api_connect.ts"), `export const stale = EN_XXXX_missing;
export const label = "Hardcoded label";
`)
	libWriteFile(t, filepath.Join(root, "frontend", "src", "real.ts"), `export const label = "Hardcoded label";
`)
	rep, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range rep.Violations {
		if strings.Contains(v, "api.gen.ts") || strings.Contains(v, "api_connect.ts") {
			t.Fatalf("configured generated file was typed by frontend check: %v", rep.Violations)
		}
	}
	scan, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	sawReal := false
	for _, w := range scan.Warnings {
		if strings.Contains(w.File, "api.gen.ts") || strings.Contains(w.File, "api_connect.ts") {
			t.Fatalf("configured generated file was scanned: %+v", w)
		}
		if strings.Contains(w.File, "real.ts") {
			sawReal = true
		}
	}
	if !sawReal {
		t.Fatalf("real.ts warning missing: %+v", scan.Warnings)
	}
	if err := ai18n.New(root).ApplyConfig(ai18n.Config{SchemaVersion: 1, GeneratedFilePatterns: []string{"["}}); err == nil || !strings.Contains(err.Error(), "generated_file_patterns") {
		t.Fatalf("invalid generated_file_patterns error = %v", err)
	}
	if err := ai18n.New(root).ApplyConfig(ai18n.Config{SchemaVersion: 1, GeneratedFilePatterns: []string{"  "}}); err == nil || !strings.Contains(err.Error(), "generated_file_patterns") {
		t.Fatalf("empty generated_file_patterns error = %v", err)
	}
}

func TestV119SeedKindPlain(t *testing.T) {
	if got := ai18n.InspectSeed("ai18n"); got.Kind != "plain" || got.Profile != "basic" {
		t.Fatalf("InspectSeed(ai18n) = %+v", got)
	}
	if got := ai18n.InspectSeed("   "); got.Kind != "invalid" || got.Profile != "invalid" {
		t.Fatalf("InspectSeed(blank) = %+v", got)
	}
}

func TestV119SeedValidationControlCharactersAndSpacedProvenance(t *testing.T) {
	if _, err := ai18n.NewTagCodec("ab\ncd"); err == nil || !strings.Contains(err.Error(), "control characters") {
		t.Fatalf("NewTagCodec(interior newline) err = %v", err)
	}
	if _, err := ai18n.NewTagCodec("ab\tcd"); err == nil || !strings.Contains(err.Error(), "control characters") {
		t.Fatalf("NewTagCodec(interior tab) err = %v", err)
	}
	if _, err := ai18n.NewTagCodec("ab cd"); err != nil {
		t.Fatalf("NewTagCodec(interior space): %v", err)
	}
	root := t.TempDir()
	work := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--seed", "ab cd")
	cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好", "--no-prompt")
	goPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
	gen := libReadFile(t, goPath)
	if !strings.Contains(gen, "// ai18n schema=1 seed=ab cd version=v1.0.0-test") {
		t.Fatalf("spaced-seed provenance header:\n%s", strings.Join(strings.Split(gen, "\n")[:5], "\n"))
	}
	libWriteFile(t, goPath, strings.Replace(gen, "version=v1.0.0-test", "version=v9.9.9", 1))
	cliRunOK(t, work, "", "--root", root, "check")
}

func TestV119InitPreservesGeneratedConfigFields(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	configPath := filepath.Join(root, ai18n.ConfigFile)
	cliSaveConfig(t, configPath, ai18n.Config{
		SchemaVersion:         1,
		SourceLocale:          "en-US",
		Seed:                  "ai18n",
		GeneratedVersion:      "v9.9.9",
		GeneratedFilePatterns: []string{"*.gen.ts"},
	})
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US")
	cfg := cliLoadConfig(t, configPath)
	if cfg.GeneratedVersion != "v9.9.9" || len(cfg.GeneratedFilePatterns) != 1 || cfg.GeneratedFilePatterns[0] != "*.gen.ts" {
		t.Fatalf("init dropped generated config fields: %+v", cfg)
	}
	gen := libReadFile(t, filepath.Join(root, "backend", "i18n", "messages_gen.go"))
	if !strings.Contains(gen, "version=v9.9.9") {
		t.Fatalf("init generated header did not use preserved generated_version:\n%s", gen)
	}
}

func TestV119ProvenanceOnlyUpdateNoteAndQuietJSON(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好", "--no-prompt")
	cliRunOK(t, work, "", "--root", root, "update")
	goPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
	gen := libReadFile(t, goPath)
	if !strings.Contains(gen, "version=v1.0.0-test") {
		t.Fatalf("unexpected baseline header:\n%s", gen)
	}
	libWriteFile(t, goPath, strings.Replace(gen, "version=v1.0.0-test", "version=v0.0.1", 1))
	quiet := cliRunOK(t, work, "", "--root", root, "update", "--quiet")
	if !strings.Contains(quiet.Stdout, "changed=1 (provenance version header only)") {
		t.Fatalf("provenance-only update summary = %q", quiet.Stdout)
	}
	gen2 := libReadFile(t, goPath)
	libWriteFile(t, goPath, strings.Replace(gen2, "version=v1.0.0-test", "version=v0.0.2", 1))
	compact := cliRunOK(t, work, "", "--root", root, "update", "--quiet", "--json")
	if strings.Contains(compact.Stdout, `"generated"`) {
		t.Fatalf("quiet JSON must omit generated paths: %s", compact.Stdout)
	}
	var report struct {
		Changed        int            `json:"changed"`
		ChangedFiles   []string       `json:"changed_files"`
		ProvenanceOnly bool           `json:"provenance_only"`
		Added          map[string]int `json:"added"`
	}
	if err := json.Unmarshal([]byte(compact.Stdout), &report); err != nil {
		t.Fatalf("parse quiet JSON: %v\n%s", err, compact.Stdout)
	}
	if report.Changed != 1 || len(report.ChangedFiles) != 1 || report.ChangedFiles[0] != "backend/i18n/messages_gen.go" ||
		!report.ProvenanceOnly || len(report.Added) != 0 {
		t.Fatalf("provenance-only compact report = %+v", report)
	}
	// A body change is not provenance-only.
	libWriteFile(t, goPath, strings.Replace(libReadFile(t, goPath), "// Generated message keys", "// Edited body\n// Generated message keys", 1))
	bodyEdit := cliRunOK(t, work, "", "--root", root, "update", "--json")
	if err := json.Unmarshal([]byte(bodyEdit.Stdout), &report); err != nil {
		t.Fatalf("parse body edit JSON: %v", err)
	}
	if report.ProvenanceOnly {
		t.Fatalf("body edit reported provenance_only: %s", bodyEdit.Stdout)
	}
	// A manifest location change is not provenance-only and gets no note.
	cliRunOK(t, work, "", "--root", root, "update")
	cliWriteFile(t, filepath.Join(root, "backend", "use.go"), `package backend

import "example.com/project/backend/i18n"

var _ = i18n.M(i18n.EN_DrFj_hello)
`)
	locEdit := cliRunOK(t, work, "", "--root", root, "update", "--quiet", "--json")
	if err := json.Unmarshal([]byte(locEdit.Stdout), &report); err != nil {
		t.Fatalf("parse location edit JSON: %v", err)
	}
	if report.ProvenanceOnly || report.Changed == 0 {
		t.Fatalf("location edit report = %s", locEdit.Stdout)
	}
	quietLoc := cliRunOK(t, work, "", "--root", root, "update", "--quiet")
	if strings.Contains(quietLoc.Stdout, "provenance version header only") {
		t.Fatalf("human output unexpectedly marked provenance-only: %q", quietLoc.Stdout)
	}
}
