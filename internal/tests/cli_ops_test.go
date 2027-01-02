package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestCLISetSourceLocaleRemoveEditMerge(t *testing.T) {
	root := libNewRoot(t)
	work := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "add", "Save", "--key", "save", "--allow-legacy-key", "--translation", "zh-CN=保存", "--json")
	cliRunOK(t, work, "", "--root", root, "add", "Open", "--key", "open", "--allow-legacy-key", "--translation", "zh-CN=打开", "--json")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")

	res := cliRunOK(t, work, "", "--root", root, "set-source-locale", "zh-CN", "--dry-run", "--json")
	var promo map[string]any
	if err := json.Unmarshal([]byte(res.Stdout), &promo); err != nil {
		t.Fatalf("parse set-source-locale json: %v\n%s", err, res.Stdout)
	}
	if promo["from"] != "en-US" || promo["to"] != "zh-CN" || promo["changed"] != true || promo["dry_run"] != true {
		t.Fatalf("unexpected promote report: %v", promo)
	}
	if got := cliReadManifest(t, manifestPath).SourceLocale; got != "en-US" {
		t.Fatalf("dry-run changed source locale: %q", got)
	}
	res = cliRunOK(t, work, "", "--root", root, "convert", "--promote-locale", "zh-CN", "--json")
	if !strings.Contains(res.Stdout, `"to":"zh-CN"`) {
		t.Fatalf("convert --promote-locale output = %s", res.Stdout)
	}
	if got := cliReadManifest(t, manifestPath).SourceLocale; got != "zh-CN" {
		t.Fatalf("convert --promote-locale source locale = %q", got)
	}
	bad := cliRun(t, work, "", "--root", root, "convert", "--promote-locale", "en-US", "--to", "json")
	if bad.Code != 2 || !strings.Contains(bad.Stderr, "cannot be combined") {
		t.Fatalf("convert combo code=%d stderr=%q", bad.Code, bad.Stderr)
	}
	cliRunOK(t, work, "", "--root", root, "set-source-locale", "en-US", "--json")

	res = cliRunOK(t, work, "", "--root", root, "edit-source", "--key", "save", "--source", "Save all", "--dry-run", "--json")
	if !strings.Contains(res.Stdout, `"new_source":"Save all"`) || !strings.Contains(res.Stdout, `"changed":true`) {
		t.Fatalf("edit-source output = %s", res.Stdout)
	}
	if got := cliReadManifest(t, manifestPath).Messages[0].Source; got != "Save" {
		t.Fatalf("dry-run edit-source changed source: %q", got)
	}
	cliRunOK(t, work, "", "--root", root, "edit-source", "--key", "save", "--source", "Save all", "--json")
	if got := cliReadManifest(t, manifestPath).Messages[0].Source; got != "Save all" {
		t.Fatalf("edit-source manifest source = %q", got)
	}

	res = cliRunOK(t, work, "", "--root", root, "remove", "open", "--dry-run", "--json")
	if !strings.Contains(res.Stdout, `"removed_key":"open"`) || !strings.Contains(res.Stdout, `"retagged":0`) {
		t.Fatalf("remove dry-run output = %s", res.Stdout)
	}
	res = cliRunOK(t, work, "", "--root", root, "remove", "open", "--json")
	if !strings.Contains(res.Stdout, `"remaining":1`) {
		t.Fatalf("remove output = %s", res.Stdout)
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 1 {
		t.Fatalf("remaining messages = %d, want 1", got)
	}

	sourceRoot := t.TempDir()
	sourceManifest := libBaseManifest("en-US")
	codec := libTagCodec(t, libTestSeed)
	tag := codec.TagForSlot(2)
	sourceManifest.Messages = []ai18n.ManifestMessage{
		{Tag: codec.TagForSlot(1), Source: "Save all", Key: "save", Locations: []string{}},
		{Tag: tag, Source: "Close", Key: "close", Locations: []string{}},
	}
	libWriteManifest(t, filepath.Join(sourceRoot, "manifest.json"), sourceManifest)
	libWriteLocale(t, filepath.Join(sourceRoot, "locales", "en-US.json"), map[string]string{
		sourceManifest.Messages[0].Tag: "Save all", tag: "Close",
	})
	libWriteLocale(t, filepath.Join(sourceRoot, "locales", "zh-CN.json"), map[string]string{
		sourceManifest.Messages[0].Tag: "全部保存", tag: "关闭",
	})
	res = cliRunOK(t, work, "", "--root", root, "merge", filepath.Join(sourceRoot, "manifest.json"), "--dry-run", "--json")
	if !strings.Contains(res.Stdout, `"added":1`) || !strings.Contains(res.Stdout, `"reused":1`) {
		t.Fatalf("merge output = %s", res.Stdout)
	}
	cliRunOK(t, work, "", "--root", root, "merge", filepath.Join(sourceRoot, "manifest.json"), "--json")
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 2 {
		t.Fatalf("merged messages = %d, want 2", got)
	}
}

func TestCLIAppleStringsGenerate(t *testing.T) {
	root := libNewRoot(t)
	work := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "add", "Camera access", "--key", "NSCameraUsageDescription", "--allow-legacy-key", "--translation", "zh-CN=相机权限", "--json")
	res := cliRunOK(t, work, "", "--root", root, "generate", "--language", "apple_strings",
		"--out", "macapp/Resources", "--class", "InfoPlist", "--message-keys", "NSCameraUsageDescription", "--json")
	var report struct {
		Language  string   `json:"language"`
		Generated []string `json:"generated"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse generate json: %v\n%s", err, res.Stdout)
	}
	if report.Language != "apple_strings" || len(report.Generated) != 2 {
		t.Fatalf("unexpected generate report: %+v", report)
	}
	path := filepath.Join(root, "macapp", "Resources", "zh-Hans.lproj", "InfoPlist.strings")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read InfoPlist.strings: %v", err)
	}
	if !strings.Contains(string(raw), `"NSCameraUsageDescription" = "相机权限";`) {
		t.Fatalf("InfoPlist.strings content:\n%s", raw)
	}
}

func TestCLIDoctorRelativeRootPaths(t *testing.T) {
	project := t.TempDir()
	libWriteManifest(t, filepath.Join(project, "backend", "i18n", "manifest.json"), libBaseManifest("en-US"))
	libWriteLocale(t, filepath.Join(project, "backend", "i18n", "locales", "en-US.json"), map[string]string{})
	libWriteFile(t, filepath.Join(project, ".ai18n.json"), `{
  "schema_version": 1,
  "source_locale": "en-US",
  "go_output": "none",
  "locations_db": "none",
  "scan_dirs": ["web"],
  "generate": [{"language": "swift", "output": "macapp/Sources/I18n.swift"}]
}`)
	res := cliRun(t, project, "", "doctor", "--json")
	var report struct {
		OK       bool     `json:"ok"`
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse doctor json: %v\nstdout=%s stderr=%s", err, res.Stdout, res.Stderr)
	}
	joined := strings.Join(report.Warnings, "\n")
	if !strings.Contains(joined, "output directory macapp/Sources ") || !strings.Contains(joined, "outside scan_dirs") {
		t.Fatalf("expected root-relative warning path, got %v", report.Warnings)
	}
	if strings.Contains(joined, project) {
		t.Fatalf("warning leaked absolute temp path: %v", report.Warnings)
	}
}
