// Package tests contains end-to-end tests for the compiled ai18n CLI binary.
// Every test in cli_test.go runs the real binary built once in TestMain against
// isolated temporary project directories, capturing stdout, stderr and exit
// codes exactly as users see them. The library-level behavior is covered
// separately in catalog_test.go.
package tests

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/FachengG/ai18n"
)

// cliTestVersion is injected into the built binary with -ldflags so version
// output can be asserted exactly without depending on git metadata.
const cliTestVersion = "v1.0.0-test"

var cliBinPath string
var cliLegacyBinPath string

func TestMain(m *testing.M) {
	os.Exit(cliRunTestMain(m))
}

func cliRunTestMain(m *testing.M) int {
	dir, err := os.MkdirTemp("", "ain-cli-test-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "create temp dir:", err)
		return 1
	}
	defer os.RemoveAll(dir)
	cliBinPath = filepath.Join(dir, "ain")
	build := exec.Command("go", "build", "-ldflags", "-X main.Version="+cliTestVersion, "-o", cliBinPath, "../../cmd/ain")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build ai18n: %v\n%s", err, out)
		return 1
	}
	cliLegacyBinPath = filepath.Join(dir, "ai18n")
	legacyBuild := exec.Command("go", "build", "-ldflags", "-X main.Version="+cliTestVersion, "-o", cliLegacyBinPath, "../../cmd/ai18n")
	if out, err := legacyBuild.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build ai18n compatibility wrapper: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

type cliResult struct {
	Code   int
	Stdout string
	Stderr string
}

// cliRun executes the compiled ain binary with a piped stdin (never a
// terminal) and the given working directory. An empty dir uses a fresh temp
// directory so tests never depend on the repository working tree.
func cliRun(t *testing.T, dir, stdin string, args ...string) cliResult {
	t.Helper()
	if dir == "" {
		dir = t.TempDir()
	}
	cmd := exec.Command(cliBinPath, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := cliResult{Stdout: stdout.String(), Stderr: stderr.String()}
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("run ain %q: %v", args, err)
		}
		res.Code = exitErr.ExitCode()
	}
	return res
}

func cliRunOK(t *testing.T, dir, stdin string, args ...string) cliResult {
	t.Helper()
	res := cliRun(t, dir, stdin, args...)
	if res.Code != 0 {
		t.Fatalf("ain %v: code=%d stdout=%q stderr=%q", args, res.Code, res.Stdout, res.Stderr)
	}
	return res
}

func cliWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func cliReadJSONMap(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var values map[string]string
	if err := json.Unmarshal(raw, &values); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return values
}

type cliManifestMessage struct {
	Tag         string   `json:"tag"`
	Source      string   `json:"source"`
	Key         string   `json:"key,omitempty"`
	StringsKey  string   `json:"strings_key,omitempty"`
	Context     string   `json:"context,omitempty"`
	Description string   `json:"description,omitempty"`
	Namespace   string   `json:"namespace,omitempty"`
	Scope       string   `json:"scope,omitempty"`
	Locations   []string `json:"locations"`
}

type cliManifestDoc struct {
	SchemaVersion int                  `json:"schema_version"`
	Seed          string               `json:"seed"`
	SourceLocale  string               `json:"source_locale"`
	TagPrefix     string               `json:"tag_prefix"`
	TagLength     int                  `json:"tag_length"`
	RemovedSlots  []int64              `json:"removed_slots,omitempty"`
	Messages      []cliManifestMessage `json:"messages"`
}

func cliReadManifest(t *testing.T, path string) cliManifestDoc {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read manifest %s: %v", path, err)
	}
	var doc cliManifestDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse manifest %s: %v", path, err)
	}
	return doc
}

func cliManifestSeed(t *testing.T, path string) string {
	t.Helper()
	return cliReadManifest(t, path).Seed
}

func cliManifestMessageFor(t *testing.T, path, source string) cliManifestMessage {
	t.Helper()
	for _, msg := range cliReadManifest(t, path).Messages {
		if msg.Source == source {
			return msg
		}
	}
	t.Fatalf("source %q not found in manifest %s", source, path)
	return cliManifestMessage{}
}

func cliManifestTagFor(t *testing.T, path, source string) string {
	t.Helper()
	return cliManifestMessageFor(t, path, source).Tag
}

func cliLoadConfig(t *testing.T, path string) ai18n.Config {
	t.Helper()
	cfg, err := ai18n.LoadConfig(path)
	if err != nil {
		t.Fatalf("load config %s: %v", path, err)
	}
	return cfg
}

func cliSaveConfig(t *testing.T, path string, cfg ai18n.Config) {
	t.Helper()
	if err := ai18n.SaveConfig(path, cfg); err != nil {
		t.Fatalf("save config %s: %v", path, err)
	}
}

func cliInitProjectFrom(t *testing.T, dir, root string, extra ...string) cliResult {
	t.Helper()
	args := append([]string{"--root", root, "init", "--source-locale", "en-US"}, extra...)
	return cliRunOK(t, dir, "", args...)
}

func cliInitProject(t *testing.T, root string, extra ...string) cliResult {
	t.Helper()
	return cliInitProjectFrom(t, t.TempDir(), root, extra...)
}

type cliStatus struct {
	Root          string         `json:"root"`
	Config        string         `json:"config"`
	Manifest      string         `json:"manifest"`
	Seed          string         `json:"seed"`
	PrimaryLocale string         `json:"primary_locale"`
	Locales       []string       `json:"locales"`
	Messages      int            `json:"messages"`
	Missing       map[string]int `json:"missing"`
	MissingTotal  int            `json:"missing_total"`
	Violations    []string       `json:"violations"`
	OK            bool           `json:"ok"`
}

func cliStatusReport(t *testing.T, raw string) cliStatus {
	t.Helper()
	var status cliStatus
	if err := json.Unmarshal([]byte(raw), &status); err != nil {
		t.Fatalf("parse status JSON: %v\n%s", err, raw)
	}
	return status
}

func TestCLIInitSeed(t *testing.T) {
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	configPath := filepath.Join(root, ai18n.ConfigFile)

	res := cliInitProject(t, root)
	if res.Stderr != "" {
		t.Fatalf("default init stderr = %q, want empty", res.Stderr)
	}
	for _, want := range []string{
		"ai18n: initialized " + manifestPath,
		"source_locale=en-US",
		"seed=ai18n",
		"config=" + configPath,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("init stdout missing %q: %s", want, res.Stdout)
		}
	}
	doc := cliReadManifest(t, manifestPath)
	if doc.SchemaVersion != 1 || doc.Seed != "ai18n" || doc.SourceLocale != "en-US" ||
		doc.TagPrefix != "" || doc.TagLength != 4 || len(doc.Messages) != 0 {
		t.Fatalf("unexpected manifest after default init: %+v", doc)
	}
	if ai18n.DefaultSeed != "ai18n" {
		t.Fatalf("ai18n.DefaultSeed = %q, want ai18n", ai18n.DefaultSeed)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "en-US.json")); len(got) != 0 {
		t.Fatalf("primary locale after init = %v, want empty", got)
	}
	cfg := cliLoadConfig(t, configPath)
	if cfg.SchemaVersion != 1 || cfg.SourceLocale != "en-US" || cfg.Manifest != "backend/i18n/manifest.json" ||
		cfg.Locales != "backend/i18n/locales" || cfg.GoOutput != "backend/i18n/messages_gen.go" {
		t.Fatalf("default config = %+v", cfg)
	}

	// A second init refuses to overwrite an existing manifest.
	res = cliRun(t, t.TempDir(), "", "--root", root, "init", "--source-locale", "en-US")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "manifest already exists") {
		t.Fatalf("re-init code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}

	// Default seed tags and variables are exact and stable.
	res = cliRunOK(t, t.TempDir(), "",
		"add", "Hello World",
		"--translation", "zh-CN=你好世界",
		"--translation", "ja-JP=こんにちは世界",
		"--root", root)
	for _, want := range []string{
		`ai18n: added message DrFj "Hello World" variable=EN_DrFj_hello_world`,
		"  Go usage: i18n.M(i18n.EN_DrFj_hello_world)",
		"ai18n: set ja-JP translation for DrFj",
		"ai18n: set zh-CN translation for DrFj",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("first add stdout missing %q: %s", want, res.Stdout)
		}
	}
	if strings.Contains(res.Stdout, "translate:") {
		t.Fatalf("add with translations should not print a translate hint: %s", res.Stdout)
	}
	if res.Stderr != "" {
		t.Fatalf("first add stderr = %q, want empty", res.Stderr)
	}
	doc = cliReadManifest(t, manifestPath)
	if len(doc.Messages) != 1 || doc.Messages[0].Tag != "DrFj" ||
		doc.Messages[0].Source != "Hello World" || len(doc.Messages[0].Locations) != 0 {
		t.Fatalf("manifest after first add = %+v", doc)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "en-US.json")); len(got) != 1 || got["DrFj"] != "Hello World" {
		t.Fatalf("en-US after first add = %v", got)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "ja-JP.json")); len(got) != 1 || got["DrFj"] != "こんにちは世界" {
		t.Fatalf("ja-JP after first add = %v", got)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json")); len(got) != 1 || got["DrFj"] != "你好世界" {
		t.Fatalf("zh-CN after first add = %v", got)
	}
	goRaw, err := os.ReadFile(filepath.Join(root, "backend", "i18n", "messages_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"// Code generated by ai18n. DO NOT EDIT.",
		`EN_DrFj_hello_world = MessageKey{source: "Hello World", tag: "DrFj"}`,
		`// EN_DrFj_hello_world is "Hello World" (DrFj) [key=default.hello_world].`,
	} {
		if !strings.Contains(string(goRaw), want) {
			t.Fatalf("generated Go missing %q:\n%s", want, goRaw)
		}
	}

	res = cliRunOK(t, t.TempDir(), "", "--root", root, "add", "Welcome, {name}")
	for _, want := range []string{
		`ai18n: added message JF34 "Welcome, {name}" variable=EN_JF34_welcome_name`,
		"  Go usage: i18n.M(i18n.EN_JF34_welcome_name)",
		`  translate: ain set ja-JP --source "Welcome, {name}" --text "translation"`,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("second add stdout missing %q: %s", want, res.Stdout)
		}
	}
	if strings.Contains(res.Stdout, "Enter ") || strings.Contains(res.Stderr, "Enter ") {
		t.Fatalf("piped stdin must not show interactive translation prompts: stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	if res.Stderr != "" {
		t.Fatalf("second add stderr = %q, want empty", res.Stderr)
	}
	doc = cliReadManifest(t, manifestPath)
	if len(doc.Messages) != 2 || doc.Messages[1].Tag != "JF34" || doc.Messages[1].Source != "Welcome, {name}" {
		t.Fatalf("manifest after second add = %+v", doc)
	}
	goRaw, err = os.ReadFile(filepath.Join(root, "backend", "i18n", "messages_gen.go"))
	if err != nil || !strings.Contains(string(goRaw), `EN_JF34_welcome_name = MessageKey{source: "Welcome, {name}", tag: "JF34"}`) {
		t.Fatalf("generated Go missing second message: err=%v content=%s", err, goRaw)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json")); len(got) != 2 || got["DrFj"] != "你好世界" || got["JF34"] != "" {
		t.Fatalf("zh-CN after second add = %v", got)
	}

	// Custom seed is stored, warned about, and changes every generated tag.
	root2 := t.TempDir()
	manifest2 := filepath.Join(root2, "backend", "i18n", "manifest.json")
	res = cliRunOK(t, t.TempDir(), "", "--root", root2, "init", "--source-locale", "en-US", "--seed", "ai18n-custom")
	if !strings.Contains(res.Stdout, "seed=ai18n-custom") {
		t.Fatalf("init --seed stdout = %s", res.Stdout)
	}
	for _, want := range []string{
		"warning: custom seed controls every generated tag",
		"project config seed field and manifest.json",
		"resets all tags",
		"manifest entries, locale keys, generated constants and code references",
	} {
		if !strings.Contains(res.Stderr, want) {
			t.Fatalf("init --seed stderr missing %q: %s", want, res.Stderr)
		}
	}
	if got := cliManifestSeed(t, manifest2); got != "ai18n-custom" {
		t.Fatalf("custom manifest seed = %q, want ai18n-custom", got)
	}
	res = cliRunOK(t, t.TempDir(), "", "--root", root2, "add", "Hello World",
		"--translation", "zh-CN=你好世界", "--translation", "ja-JP=こんにちは世界")
	if !strings.Contains(res.Stdout, `ai18n: added message jFtr "Hello World" variable=EN_jFtr_hello_world`) {
		t.Fatalf("custom seed first add = %s", res.Stdout)
	}
	res = cliRunOK(t, t.TempDir(), "", "--root", root2, "add", "Welcome, {name}",
		"--translation", "zh-CN=欢迎，{name}", "--translation", "ja-JP=ようこそ、{name}")
	for _, want := range []string{
		`ai18n: added message PDty "Welcome, {name}" variable=EN_PDty_welcome_name`,
		"ai18n: set ja-JP translation for PDty",
		"ai18n: set zh-CN translation for PDty",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("custom seed second add missing %q: %s", want, res.Stdout)
		}
	}
	if got := cliManifestTagFor(t, manifest2, "Welcome, {name}"); got != "PDty" {
		t.Fatalf("custom seed second tag = %q, want PDty", got)
	}
	if got := cliReadJSONMap(t, filepath.Join(root2, "backend", "i18n", "locales", "ja-JP.json"))["PDty"]; got != "ようこそ、{name}" {
		t.Fatalf("custom seed ja-JP second translation = %q", got)
	}
	if got := cliReadJSONMap(t, filepath.Join(root2, "backend", "i18n", "locales", "zh-CN.json"))["PDty"]; got != "欢迎，{name}" {
		t.Fatalf("custom seed zh-CN second translation = %q", got)
	}

	// help documents default seed, --seed, --random-seed and their consequences.
	res = cliRunOK(t, t.TempDir(), "", "help", "init")
	if res.Stderr != "" {
		t.Fatalf("help init stderr = %q", res.Stderr)
	}
	for _, want := range []string{
		"Usage: ai18n init",
		"--source-locale",
		"--seed",
		"--random-seed",
		"--go-output",
		`"ai18n"`,
		"manifest.json",
		"controls every generated tag",
		"resets all tags",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("help init missing %q:\n%s", want, res.Stdout)
		}
	}

	// An explicit empty seed is a usage error.
	root3 := t.TempDir()
	res = cliRun(t, t.TempDir(), "", "--root", root3, "init", "--source-locale", "en-US", "--seed", "")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "--seed must not be empty") {
		t.Fatalf("empty seed code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if _, err := os.Stat(filepath.Join(root3, ai18n.ConfigFile)); !os.IsNotExist(err) {
		t.Fatalf("empty seed created config: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root3, "backend", "i18n", "manifest.json")); !os.IsNotExist(err) {
		t.Fatalf("empty seed created manifest: %v", err)
	}

	// --random-seed generates a random plain seed string (handyid Basic mode),
	// stores it in the manifest and config, and warns.
	root4 := t.TempDir()
	res = cliRunOK(t, t.TempDir(), "", "--root", root4, "init", "--source-locale", "en-US", "--random-seed")
	randomSeed := cliManifestSeed(t, filepath.Join(root4, "backend", "i18n", "manifest.json"))
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(randomSeed) {
		t.Fatalf("random seed %q does not match 32 lowercase hex chars", randomSeed)
	}
	if cfg4 := cliLoadConfig(t, filepath.Join(root4, ai18n.ConfigFile)); cfg4.Seed != randomSeed {
		t.Fatalf("random seed config = %q, want manifest seed %q", cfg4.Seed, randomSeed)
	}
	if !strings.Contains(res.Stdout, "seed="+randomSeed) || !strings.Contains(res.Stdout, "profile=basic") {
		t.Fatalf("random seed stdout should show full seed and profile=basic: %s", res.Stdout)
	}
	for _, want := range []string{
		"warning: custom seed controls every generated tag",
		"project config seed field and manifest.json",
		"resets all tags",
	} {
		if !strings.Contains(res.Stderr, want) {
			t.Fatalf("random seed stderr missing %q: %s", want, res.Stderr)
		}
	}

	// --seed and --random-seed are mutually exclusive usage errors.
	root5 := t.TempDir()
	res = cliRun(t, t.TempDir(), "", "--root", root5, "init", "--source-locale", "en-US", "--seed", "x", "--random-seed")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "cannot be used together") {
		t.Fatalf("seed+random-seed code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if _, err := os.Stat(filepath.Join(root5, ai18n.ConfigFile)); !os.IsNotExist(err) {
		t.Fatalf("conflicting seed flags created config: %v", err)
	}

	// init requires --source-locale and rejects malformed locale tags.
	root6 := t.TempDir()
	res = cliRun(t, t.TempDir(), "", "--root", root6, "init")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "--source-locale is required for init") {
		t.Fatalf("init without source-locale code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, t.TempDir(), "", "--root", root6, "init", "--source-locale", "  ")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "--source-locale is required for init") {
		t.Fatalf("init blank source-locale code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, t.TempDir(), "", "--root", root6, "init", "--source-locale", "bad_locale")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, `invalid locale tag "bad_locale"`) {
		t.Fatalf("init invalid source-locale code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if _, err := os.Stat(filepath.Join(root6, ai18n.ConfigFile)); !os.IsNotExist(err) {
		t.Fatalf("failed init created config: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root6, "backend", "i18n", "manifest.json")); !os.IsNotExist(err) {
		t.Fatalf("failed init created manifest: %v", err)
	}
}

func TestCLIInitGoOutputModes(t *testing.T) {
	for _, mode := range []string{"none", "-"} {
		t.Run("disabled_"+mode, func(t *testing.T) {
			root := t.TempDir()
			manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
			goPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
			res := cliInitProject(t, root, "--go-output", mode)
			if res.Stderr != "" {
				t.Fatalf("init --go-output %s stderr = %q", mode, res.Stderr)
			}
			cfg := cliLoadConfig(t, filepath.Join(root, ai18n.ConfigFile))
			if cfg.GoOutput != "none" {
				t.Fatalf("go_output for %q = %q, want none", mode, cfg.GoOutput)
			}
			if _, err := os.Stat(goPath); !os.IsNotExist(err) {
				t.Fatalf("go_output %q wrote %s: %v", mode, goPath, err)
			}
			res = cliRunOK(t, t.TempDir(), "", "--root", root, "check")
			if res.Stdout != "ai18n: ok locales=en-US messages=0 vars=0 usages=0 unused_entries=0\n" || res.Stderr != "" {
				t.Fatalf("check after disabled init stdout=%q stderr=%q", res.Stdout, res.Stderr)
			}
			res = cliRunOK(t, t.TempDir(), "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好")
			for _, want := range []string{
				`ai18n: added message DrFj "Hello" variable=EN_DrFj_hello`,
				"ai18n: set zh-CN translation for DrFj",
			} {
				if !strings.Contains(res.Stdout, want) {
					t.Fatalf("add stdout missing %q: %s", want, res.Stdout)
				}
			}
			if strings.Contains(res.Stdout, "generated ") {
				t.Fatalf("disabled go output still reported generation: %s", res.Stdout)
			}
			if _, err := os.Stat(goPath); !os.IsNotExist(err) {
				t.Fatalf("add with go_output %q wrote %s: %v", mode, goPath, err)
			}
			res = cliRunOK(t, t.TempDir(), "", "--root", root, "check")
			if res.Stdout != "ai18n: ok locales=en-US,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n" {
				t.Fatalf("check after add stdout = %q", res.Stdout)
			}
			res = cliRun(t, t.TempDir(), "", "--root", root, "generate")
			wantErr := "ai18n: no generate targets configured in " + filepath.Join(root, ai18n.ConfigFile)
			if res.Code != 1 || res.Stdout != "" || strings.TrimSpace(res.Stderr) != wantErr {
				t.Fatalf("generate without targets code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
			}
			res = cliRunOK(t, t.TempDir(), "", "--root", root, "update")
			if res.Stdout != "ai18n: updated manifest messages=1 usages=0 vars=1 new_tags=map[] changed=0\n" || res.Stderr != "" {
				t.Fatalf("update stdout=%q stderr=%q", res.Stdout, res.Stderr)
			}
			if _, err := os.Stat(manifestPath); err != nil {
				t.Fatalf("manifest missing: %v", err)
			}
			cliRunOK(t, t.TempDir(), "", "--root", root, "check")
		})
	}

	t.Run("default_go_output_stale_then_add", func(t *testing.T) {
		root := t.TempDir()
		goPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
		cliInitProject(t, root)

		// init writes the empty messages_gen.go, so check is green immediately.
		if _, err := os.Stat(goPath); err != nil {
			t.Fatalf("init did not write empty messages_gen.go: %v", err)
		}
		res := cliRunOK(t, t.TempDir(), "", "--root", root, "check")
		if res.Stdout != "ai18n: ok locales=en-US messages=0 vars=0 usages=0 unused_entries=0\n" {
			t.Fatalf("check after init stdout = %q", res.Stdout)
		}
		res = cliRunOK(t, t.TempDir(), "", "--root", root, "check", "--json")
		var report ai18n.CheckReport
		if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
			t.Fatalf("parse check report: %v\n%s", err, res.Stdout)
		}
		if report.Messages != 0 || report.Vars != 0 || report.Usages != 0 || report.Unused != 0 ||
			len(report.Locales) != 1 || report.Locales[0] != "en-US" || len(report.Violations) != 0 {
			t.Fatalf("unexpected check report after init: %+v", report)
		}
		if strings.Contains(res.Stdout, "MissingHints") {
			t.Fatalf("check JSON leaked MissingHints: %s", res.Stdout)
		}

		// Adding a message rewrites messages_gen.go and check stays green.
		res = cliRunOK(t, t.TempDir(), "", "--root", root, "add", "Hello")
		res = cliRunOK(t, t.TempDir(), "", "--root", root, "check")
		if res.Stdout != "ai18n: ok locales=en-US messages=1 vars=1 usages=0 unused_entries=1\n" {
			t.Fatalf("check after add stdout = %q", res.Stdout)
		}

		// A manually edited generated file is stale until regenerate.
		raw, err := os.ReadFile(goPath)
		if err != nil {
			t.Fatal(err)
		}
		cliWriteFile(t, goPath, string(raw)+"\n// manual edit\n")
		res = cliRun(t, t.TempDir(), "", "--root", root, "check")
		if res.Code != 1 || !strings.Contains(res.Stderr, "messages_gen.go is stale or missing") {
			t.Fatalf("stale generated file check code=%d stderr=%q", res.Code, res.Stderr)
		}
		res = cliRunOK(t, t.TempDir(), "", "--root", root, "generate")
		if res.Stdout != "ai18n: generated go interface -> "+goPath+"\n" || res.Stderr != "" {
			t.Fatalf("generate go stdout=%q stderr=%q", res.Stdout, res.Stderr)
		}
		if fixed, err := os.ReadFile(goPath); err != nil || string(fixed) != string(raw) {
			t.Fatalf("generate did not restore messages_gen.go: err=%v content=%s", err, fixed)
		}
		cliRunOK(t, t.TempDir(), "", "--root", root, "check")
	})
}

func cliMissingSummary(n int) string {
	return fmt.Sprintf("ai18n: %d missing translation(s); set with: ain set <locale> --source \"<Source>\" --text \"<translation>\"\n", n)
}

func TestCLIConfigFirstWorkflow(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	configPath := filepath.Join(root, ai18n.ConfigFile)
	manifestPath := filepath.Join(root, "catalog", "manifest.json")
	localesDir := filepath.Join(root, "catalog", "locales")
	goPath := filepath.Join(root, "catalog", "messages_gen.go")
	pyPath := filepath.Join(root, "catalog", "messages.py")

	res := cliRunOK(t, work, "",
		"init", "--source-locale", "en-US",
		"--manifest", "catalog/manifest.json",
		"--locales", "catalog/locales",
		"--go-output", "catalog/messages_gen.go",
		"--root", root)
	if res.Stderr != "" {
		t.Fatalf("init stderr = %q, want empty", res.Stderr)
	}
	for _, want := range []string{
		"ai18n: initialized " + manifestPath,
		"source_locale=en-US",
		"seed=" + ai18n.DefaultSeed,
		"config=" + configPath,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("init stdout missing %q: %s", want, res.Stdout)
		}
	}
	if got := cliManifestSeed(t, manifestPath); got != ai18n.DefaultSeed {
		t.Fatalf("manifest seed = %q, want %q", got, ai18n.DefaultSeed)
	}
	cfg := cliLoadConfig(t, configPath)
	if cfg.SchemaVersion != 1 || cfg.SourceLocale != "en-US" || cfg.Manifest != "catalog/manifest.json" ||
		cfg.Locales != "catalog/locales" || cfg.GoOutput != "catalog/messages_gen.go" {
		t.Fatalf("config not persisted with custom paths: %+v", cfg)
	}

	// Subsequent commands discover the config and paths from --root alone.
	res = cliRunOK(t, work, "", "add", "Hello", "--translation", "zh-CN=你好", "--root", root)
	for _, want := range []string{
		`ai18n: added message DrFj "Hello" variable=EN_DrFj_hello`,
		"  Go usage: i18n.M(i18n.EN_DrFj_hello)",
		"ai18n: set zh-CN translation for DrFj",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add stdout missing %q: %s", want, res.Stdout)
		}
	}
	if strings.Contains(res.Stdout, "translate:") {
		t.Fatalf("add with --translation should not print the translate hint: %s", res.Stdout)
	}
	if res.Stderr != "" {
		t.Fatalf("add stderr = %q, want empty", res.Stderr)
	}
	helloTag := cliManifestTagFor(t, manifestPath, "Hello")
	if helloTag != "DrFj" {
		t.Fatalf("hello tag = %q, want DrFj", helloTag)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json"))[helloTag]; got != "你好" {
		t.Fatalf("zh-CN translation = %q, want 你好", got)
	}
	if raw, err := os.ReadFile(goPath); err != nil || !strings.Contains(string(raw), "EN_DrFj_hello") {
		t.Fatalf("add did not write generated Go: err=%v content=%s", err, raw)
	}

	// Configure a codegen target and verify generate writes Go plus targets.
	cfg.Generate = []ai18n.CodegenTarget{{Language: "python", Output: "catalog/messages.py"}}
	cliSaveConfig(t, configPath, cfg)
	res = cliRunOK(t, work, "", "--root", root, "generate")
	wantGenerate := "ai18n: generated go interface -> " + goPath + "\n" +
		"ai18n: generated python interface -> " + pyPath + "\n"
	if res.Stdout != wantGenerate || res.Stderr != "" {
		t.Fatalf("generate stdout=%q stderr=%q, want stdout=%q", res.Stdout, res.Stderr, wantGenerate)
	}
	if raw, err := os.ReadFile(pyPath); err != nil || !strings.Contains(string(raw), `EN_DrFj_hello = "DrFj"`) {
		t.Fatalf("python target content: err=%v content=%s", err, raw)
	}

	res = cliRunOK(t, work, "", "--root", root, "check")
	wantOK := "ai18n: ok locales=en-US,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n"
	if res.Stdout != wantOK || res.Stderr != "" {
		t.Fatalf("check stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantOK)
	}
	res = cliRunOK(t, work, "", "--root", root, "check", "--json")
	if res.Stderr != "" || !json.Valid([]byte(res.Stdout)) {
		t.Fatalf("check --json stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	var report ai18n.CheckReport
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse clean check report: %v", err)
	}
	if len(report.Violations) != 0 || report.Messages != 1 || report.Vars != 1 || report.Usages != 0 || report.Unused != 1 ||
		strings.Join(report.Locales, ",") != "en-US,zh-CN" || !strings.Contains(res.Stdout, `"violations": []`) {
		t.Fatalf("unexpected clean check report: %+v (%s)", report, res.Stdout)
	}

	// Adding another message auto-regenerates configured targets and prints them.
	res = cliRunOK(t, work, "", "add", "Goodbye", "--root", root)
	wantAdd := "ai18n: added message JF34 \"Goodbye\" variable=EN_JF34_goodbye\n" +
		"  Go usage: i18n.M(i18n.EN_JF34_goodbye)\n" +
		"  translate: ain set zh-CN --source \"Goodbye\" --text \"translation\"\n" +
		"  metadata: key=\"default.goodbye\"\n" +
		"ai18n: generated python interface -> " + pyPath + "\n"
	if res.Stdout != wantAdd || res.Stderr != "" {
		t.Fatalf("second add stdout=%q stderr=%q, want stdout=%q", res.Stdout, res.Stderr, wantAdd)
	}
	goodbyeTag := cliManifestTagFor(t, manifestPath, "Goodbye")
	if goodbyeTag != "JF34" {
		t.Fatalf("goodbye tag = %q, want JF34", goodbyeTag)
	}
	if raw, err := os.ReadFile(pyPath); err != nil || !strings.Contains(string(raw), "EN_JF34_goodbye") {
		t.Fatalf("configured target not auto-regenerated: err=%v content=%s", err, raw)
	}

	// Missing translation fails check with a hint in human output.
	res = cliRun(t, work, "", "--root", root, "check")
	if res.Code != 1 || res.Stdout != "" {
		t.Fatalf("failing check code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	for _, want := range []string{
		"ai18n: FAIL (1)",
		`  - locale zh-CN tag JF34: empty translation`,
		`hint: run 'ain missing' to list untranslated sources, then 'ain set <locale> --source "<Source>" --text "<translation>"'`,
	} {
		if !strings.Contains(res.Stderr, want) {
			t.Fatalf("failing check stderr missing %q: %s", want, res.Stderr)
		}
	}
	res = cliRunOK(t, work, "", "--root", root, "missing")
	if res.Stdout != "zh-CN\tJF34\tGoodbye\n" || res.Stderr != cliMissingSummary(1) {
		t.Fatalf("missing stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", root, "missing", "--json")
	var missing []ai18n.MissingTranslation
	if err := json.Unmarshal([]byte(res.Stdout), &missing); err != nil {
		t.Fatalf("parse missing JSON: %v\n%s", err, res.Stdout)
	}
	if len(missing) != 1 || missing[0] != (ai18n.MissingTranslation{Locale: "zh-CN", Tag: "JF34", Source: "Goodbye"}) ||
		res.Stderr != cliMissingSummary(1) {
		t.Fatalf("missing --json = %+v stderr=%q", missing, res.Stderr)
	}

	// Interspersed flags and positional arguments on set.
	res = cliRunOK(t, work, "", "set", "zh-CN", "--source", "Goodbye", "--text", "再见", "--root", root)
	if res.Stdout != "ai18n: set zh-CN translation for \"Goodbye\"\n" || res.Stderr != "" {
		t.Fatalf("set stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	wantOK2 := "ai18n: ok locales=en-US,zh-CN messages=2 vars=2 usages=0 unused_entries=2\n"
	if res.Stdout != wantOK2 {
		t.Fatalf("check after set stdout=%q, want %q", res.Stdout, wantOK2)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json"))[goodbyeTag]; got != "再见" {
		t.Fatalf("zh-CN Goodbye translation = %q, want 再见", got)
	}
	res = cliRunOK(t, work, "", "--root", root, "check", "--json")
	report = ai18n.CheckReport{}
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse clean check report: %v", err)
	}
	if len(report.Violations) != 0 || report.Messages != 2 || report.Vars != 2 || report.Unused != 2 ||
		!strings.Contains(res.Stdout, `"violations": []`) {
		t.Fatalf("unexpected clean check report: %+v", report)
	}

	// Export, edit the table (adding an unknown column), and import it back.
	tablePath := filepath.Join(root, "table.csv")
	res = cliRunOK(t, work, "", "export", tablePath, "--root", root)
	wantExport := fmt.Sprintf("ai18n: exported table %s rows=2 locales=en-US,zh-CN\n", tablePath)
	if res.Stdout != wantExport || res.Stderr != "" {
		t.Fatalf("export stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantExport)
	}
	tableFile, err := os.Open(tablePath)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(tableFile).ReadAll()
	tableFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 || strings.Join(records[0], ",") != "tag,variable,source,en-US,zh-CN" {
		t.Fatalf("unexpected exported CSV header/rows: %v", records)
	}
	if strings.Join(records[1], ",") != "DrFj,EN_DrFj_hello,Hello,Hello,你好" ||
		strings.Join(records[2], ",") != "JF34,EN_JF34_goodbye,Goodbye,Goodbye,再见" {
		t.Fatalf("unexpected exported CSV rows: %v", records)
	}
	records[0] = append(records[0], "reviewer")
	foundGoodbye := false
	for i := 1; i < len(records); i++ {
		records[i] = append(records[i], "ok")
		if records[i][2] == "Goodbye" {
			records[i][4] = "拜拜"
			foundGoodbye = true
		}
	}
	if !foundGoodbye {
		t.Fatalf("Goodbye row missing from exported CSV: %v", records)
	}
	outFile, err := os.Create(tablePath)
	if err != nil {
		t.Fatal(err)
	}
	cw := csv.NewWriter(outFile)
	if err := cw.WriteAll(records); err != nil {
		outFile.Close()
		t.Fatal(err)
	}
	if err := outFile.Close(); err != nil {
		t.Fatal(err)
	}

	res = cliRunOK(t, work, "", "import", tablePath, "--root", root)
	wantImport := fmt.Sprintf("ai18n: imported table %s rows=2 changed=1 locales=en-US,zh-CN ignored_columns=reviewer\n", tablePath)
	if res.Stdout != wantImport || res.Stderr != "" {
		t.Fatalf("import stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantImport)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json"))[goodbyeTag]; got != "拜拜" {
		t.Fatalf("imported zh-CN Goodbye translation = %q, want 拜拜", got)
	}
	res = cliRunOK(t, work, "", "import", tablePath, "--root", root)
	wantReimport := fmt.Sprintf("ai18n: imported table %s rows=2 changed=0 locales=en-US,zh-CN ignored_columns=reviewer\n", tablePath)
	if res.Stdout != wantReimport {
		t.Fatalf("re-import stdout=%q, want %q", res.Stdout, wantReimport)
	}

	// update refreshes state and regenerates configured targets.
	res = cliRunOK(t, work, "", "update", "--root", root)
	wantUpdate := "ai18n: updated manifest messages=2 usages=0 vars=2 new_tags=map[] changed=0\n" +
		"ai18n: generated python interface -> " + pyPath + "\n"
	if res.Stdout != wantUpdate || res.Stderr != "" {
		t.Fatalf("update stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantUpdate)
	}
	cliRunOK(t, work, "", "--root", root, "check")
}

func TestCLIAddInputsAndModes(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	goPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")

	cliInitProject(t, root, "--go-output", "none")
	cfg := cliLoadConfig(t, filepath.Join(root, ai18n.ConfigFile))
	if cfg.GoOutput != "none" {
		t.Fatalf("go_output = %q, want none", cfg.GoOutput)
	}

	sourceFile := filepath.Join(root, "source.txt")
	cliWriteFile(t, sourceFile, "File message\n")
	res := cliRunOK(t, work, "", "add", "--file", sourceFile, "--translation", "zh-CN=文件消息", "--root", root)
	for _, want := range []string{
		`ai18n: added message DrFj "File message" variable=EN_DrFj_file_message`,
		"  Go usage: i18n.M(i18n.EN_DrFj_file_message)",
		"ai18n: set zh-CN translation for DrFj",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add --file stdout missing %q: %s", want, res.Stdout)
		}
	}
	if res.Stderr != "" {
		t.Fatalf("add --file stderr = %q", res.Stderr)
	}

	// Source message read from stdin via positional "-".
	res = cliRunOK(t, work, "Stdin message\n", "--root", root, "add", "-", "--translation", "zh-CN=标准输入")
	for _, want := range []string{
		`ai18n: added message JF34 "Stdin message" variable=EN_JF34_stdin_message`,
		"ai18n: set zh-CN translation for JF34",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add - stdout missing %q: %s", want, res.Stdout)
		}
	}

	// Source message read via --stdin.
	res = cliRunOK(t, work, "Stdin flag message\n", "add", "--stdin", "--translation", "zh-CN=标准输入消息", "--root", root)
	for _, want := range []string{
		`ai18n: added message JehP "Stdin flag message" variable=EN_JehP_stdin_flag_message`,
		"ai18n: set zh-CN translation for JehP",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add --stdin stdout missing %q: %s", want, res.Stdout)
		}
	}

	// --interactive prompts for the source message on piped stdin.
	res = cliRunOK(t, work, "Interactive message\n", "--root", root, "add", "--interactive")
	for _, want := range []string{"Enter canonical source message: ", `"Interactive message"`} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add --interactive stdout missing %q: %s", want, res.Stdout)
		}
	}
	if res.Stderr != "" {
		t.Fatalf("add --interactive stderr = %q", res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--source", "Interactive message", "--text", "交互消息")
	if !strings.Contains(res.Stdout, `ai18n: set zh-CN translation for "Interactive message"`) {
		t.Fatalf("set interactive translation stdout = %s", res.Stdout)
	}

	if _, err := os.Stat(goPath); !os.IsNotExist(err) {
		t.Fatalf("go_output=none still wrote messages_gen.go: %v", err)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	wantOK := "ai18n: ok locales=en-US,zh-CN messages=4 vars=4 usages=0 unused_entries=4\n"
	if res.Stdout != wantOK || res.Stderr != "" {
		t.Fatalf("check stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantOK)
	}

	// Blank or empty interactive stdin is a runtime error.
	for _, tc := range []struct {
		name  string
		stdin string
	}{
		{"empty stdin", ""},
		{"newline only", "\n"},
		{"whitespace only", "   \n"},
	} {
		res = cliRun(t, work, tc.stdin, "--root", root, "add", "--interactive")
		if res.Code != 1 || !strings.Contains(res.Stdout, "Enter canonical source message: ") ||
			!strings.Contains(res.Stderr, "ai18n: no source message entered") {
			t.Fatalf("%s code=%d stdout=%q stderr=%q", tc.name, res.Code, res.Stdout, res.Stderr)
		}
	}

	// Input mode and source errors (usage errors exit 2, runtime errors exit 1).
	res = cliRun(t, work, "", "--root", root, "add")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "provide exactly one of: source argument, --file, --stdin, or --interactive") {
		t.Fatalf("add no input code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "add", "Hello", "--file", sourceFile, "--stdin", "--root", root)
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "provide exactly one of:") {
		t.Fatalf("add conflicting inputs code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "add", "Hello", "--interactive", "--root", root)
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "provide exactly one of:") {
		t.Fatalf("add positional+interactive code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "add", "a", "b")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "add accepts at most one source message argument") {
		t.Fatalf("add two positionals code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "add", "--file")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "flag needs an argument: -file") {
		t.Fatalf("add --file without value code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	for _, tc := range []struct {
		name  string
		stdin string
		args  []string
	}{
		{"empty source", "", []string{"--root", root, "add", ""}},
		{"whitespace source", "", []string{"--root", root, "add", "   "}},
		{"empty stdin pipeline", "", []string{"--root", root, "add", "--stdin"}},
		{"empty dash source", "", []string{"--root", root, "add", "-"}},
	} {
		res = cliRun(t, work, tc.stdin, tc.args...)
		if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "ai18n: source message must not be empty") {
			t.Fatalf("%s code=%d stdout=%q stderr=%q", tc.name, res.Code, res.Stdout, res.Stderr)
		}
	}
	missingFile := filepath.Join(work, "missing.txt")
	res = cliRun(t, work, "", "--root", root, "add", "--file", missingFile)
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "missing.txt") {
		t.Fatalf("add missing file code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	emptyFile := filepath.Join(work, "empty.txt")
	cliWriteFile(t, emptyFile, " \n\t\n")
	res = cliRun(t, work, "", "--root", root, "add", "--file", emptyFile)
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "source message must not be empty") {
		t.Fatalf("add empty file code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 4 {
		t.Fatalf("failed add calls modified manifest: messages=%d", got)
	}

	// Interactive mode combined with --translation still reads the source from stdin.
	res = cliRunOK(t, work, "Interactive translated\n", "--root", root, "add", "--interactive", "--translation", "zh-CN=交互翻译")
	for _, want := range []string{
		"Enter canonical source message: ",
		`"Interactive translated"`,
		`ai18n: set zh-CN translation for `,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("interactive with translation stdout missing %q: %s", want, res.Stdout)
		}
	}
	if strings.Contains(res.Stdout, "Enter zh-CN translation") {
		t.Fatalf("piped stdin unexpectedly prompted for translations: %s", res.Stdout)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if !strings.Contains(res.Stdout, "messages=5") {
		t.Fatalf("check after interactive translated add = %q", res.Stdout)
	}

	// No codegen targets and disabled Go output -> generate reports a helpful error.
	res = cliRun(t, work, "", "--root", root, "generate")
	wantErr := "ai18n: no generate targets configured in " + filepath.Join(root, ai18n.ConfigFile)
	if res.Code != 1 || res.Stdout != "" || strings.TrimSpace(res.Stderr) != wantErr {
		t.Fatalf("generate without targets code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if _, err := os.Stat(goPath); !os.IsNotExist(err) {
		t.Fatalf("generate without targets wrote messages_gen.go: %v", err)
	}
}

func TestCLIAddTranslationsAndValidation(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	cliInitProject(t, root)

	// Repeatable --translation for many locales; output lines are sorted by locale.
	res := cliRunOK(t, work, "",
		"add", "Hello World",
		"--translation", "zh-CN=你好世界",
		"--translation", "ja-JP=こんにちは世界",
		"--translation", "ko-KR=안녕하세요 세계",
		"--translation", "fr-FR=Bonjour le monde",
		"--translation", "it-IT=Ciao mondo",
		"--root", root)
	for _, want := range []string{
		`ai18n: added message DrFj "Hello World" variable=EN_DrFj_hello_world`,
		"  Go usage: i18n.M(i18n.EN_DrFj_hello_world)",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add stdout missing %q: %s", want, res.Stdout)
		}
	}
	if res.Stderr != "" {
		t.Fatalf("add stderr = %q, want empty", res.Stderr)
	}
	firstTranslations := map[string]string{
		"fr-FR": "Bonjour le monde",
		"it-IT": "Ciao mondo",
		"ja-JP": "こんにちは世界",
		"ko-KR": "안녕하세요 세계",
		"zh-CN": "你好世界",
	}
	orderedLocales := []string{"fr-FR", "it-IT", "ja-JP", "ko-KR", "zh-CN"}
	last := -1
	for _, locale := range orderedLocales {
		line := fmt.Sprintf("ai18n: set %s translation for DrFj", locale)
		idx := strings.Index(res.Stdout, line)
		if idx < 0 {
			t.Fatalf("add stdout missing %q: %s", line, res.Stdout)
		}
		if idx <= last {
			t.Fatalf("translation output lines not sorted by locale (at %s):\n%s", locale, res.Stdout)
		}
		last = idx
		got := cliReadJSONMap(t, filepath.Join(localesDir, locale+".json"))
		if len(got) != 1 || got["DrFj"] != firstTranslations[locale] {
			t.Fatalf("%s first translation = %v, want %q", locale, got, firstTranslations[locale])
		}
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "en-US.json")); len(got) != 1 || got["DrFj"] != "Hello World" {
		t.Fatalf("en-US after first add = %v", got)
	}

	// A second message with placeholders scaffolds every locale and sets the provided ones.
	res = cliRunOK(t, work, "",
		"add", "Welcome, {name}",
		"--translation", "zh-CN=欢迎，{name}",
		"--translation", "ja-JP=ようこそ、{name}",
		"--translation", "it-IT=Benvenuto, {name}",
		"--root", root)
	for _, want := range []string{
		`ai18n: added message JF34 "Welcome, {name}" variable=EN_JF34_welcome_name`,
		"ai18n: set it-IT translation for JF34",
		"ai18n: set ja-JP translation for JF34",
		"ai18n: set zh-CN translation for JF34",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("second add stdout missing %q: %s", want, res.Stdout)
		}
	}
	secondProvided := map[string]string{
		"it-IT": "Benvenuto, {name}",
		"ja-JP": "ようこそ、{name}",
		"zh-CN": "欢迎，{name}",
	}
	for _, locale := range orderedLocales {
		got := cliReadJSONMap(t, filepath.Join(localesDir, locale+".json"))
		wantSecond := secondProvided[locale]
		if len(got) != 2 || got["DrFj"] != firstTranslations[locale] || got["JF34"] != wantSecond {
			t.Fatalf("%s after second add = %v, want JF34=%q", locale, got, wantSecond)
		}
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "en-US.json")); len(got) != 2 ||
		got["DrFj"] != "Hello World" || got["JF34"] != "Welcome, {name}" {
		t.Fatalf("en-US after second add = %v", got)
	}
	if got := cliManifestTagFor(t, manifestPath, "Welcome, {name}"); got != "JF34" {
		t.Fatalf("second default tag = %q, want JF34", got)
	}

	// An "=" inside the translation text is preserved after the first separator.
	res = cliRunOK(t, work, "", "add", "Token", "--translation", "zh-CN=value=token", "--root", root)
	if !strings.Contains(res.Stdout, `ai18n: added message JehP "Token" variable=EN_JehP_token`) ||
		!strings.Contains(res.Stdout, "ai18n: set zh-CN translation for JehP") {
		t.Fatalf("equals-in-text add stdout = %s", res.Stdout)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json"))["JehP"]; got != "value=token" {
		t.Fatalf("equals translation = %q, want value=token", got)
	}

	// Re-adding an existing source is idempotent and prints the existing tag.
	res = cliRunOK(t, work, "", "add", "Hello World", "--root", root)
	wantExisting := "ai18n: existing message DrFj \"Hello World\" variable=EN_DrFj_hello_world\n" +
		"  metadata: key=\"default.hello_world\"\n"
	if res.Stdout != wantExisting || res.Stderr != "" {
		t.Fatalf("existing add stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantExisting)
	}
	if strings.Contains(res.Stdout, "Go usage") || strings.Contains(res.Stdout, "translate:") {
		t.Fatalf("existing add printed new-message hints: %s", res.Stdout)
	}
	res = cliRunOK(t, work, "", "add", "Welcome, {name}", "--translation", "ko-KR=환영합니다, {name}", "--root", root)
	wantExistingSet := "ai18n: existing message JF34 \"Welcome, {name}\" variable=EN_JF34_welcome_name\n" +
		"  metadata: key=\"default.welcome_name\"\n" +
		"ai18n: set ko-KR translation for JF34\n"
	if res.Stdout != wantExistingSet {
		t.Fatalf("existing add with translation stdout=%q, want %q", res.Stdout, wantExistingSet)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "ko-KR.json"))["JF34"]; got != "환영합니다, {name}" {
		t.Fatalf("existing add ko-KR translation = %q", got)
	}
	if doc := cliReadManifest(t, manifestPath); len(doc.Messages) != 3 {
		t.Fatalf("existing adds changed manifest messages: %+v", doc.Messages)
	}

	// The old Chinese-specific convenience flag must not exist in the CLI.
	res = cliRun(t, work, "", "--root", root, "add", "NoSuch", "--zh", "你好")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "flag provided but not defined: -zh") {
		t.Fatalf("--zh code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	for _, args := range [][]string{{"help", "add"}, {"help"}, {"--help"}, {"add", "--help"}} {
		res = cliRunOK(t, work, "", args...)
		if strings.Contains(res.Stdout, "--zh") {
			t.Fatalf("%v still exposes --zh:\n%s", args, res.Stdout)
		}
	}
	if doc := cliReadManifest(t, manifestPath); len(doc.Messages) != 3 {
		t.Fatalf("--zh failure modified manifest: %+v", doc.Messages)
	}

	manifestRawBefore, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	zhRawBefore, err := os.ReadFile(filepath.Join(localesDir, "zh-CN.json"))
	if err != nil {
		t.Fatal(err)
	}

	// --translation parse errors are usage errors (exit 2).
	parseCases := []struct {
		name string
		args []string
		want string
	}{
		{"missing equals", []string{"--translation", "zh-CN"}, "expected locale=text"},
		{"empty locale", []string{"--translation", "=x"}, "translation locale is required"},
		{"whitespace locale", []string{"--translation", " =x"}, "translation locale is required"},
		{"empty text", []string{"--translation", "zh-CN="}, "translation text is required"},
		{"whitespace text", []string{"--translation", "zh-CN=   "}, "translation text is required"},
		{"duplicate locale", []string{"--translation", "zh-CN=a", "--translation", "zh-CN=b"}, `duplicate translation locale "zh-CN"`},
	}
	for _, tc := range parseCases {
		args := append([]string{"--root", root, "add", "Bad"}, tc.args...)
		res = cliRun(t, work, "", args...)
		if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, tc.want) {
			t.Fatalf("%s code=%d stdout=%q stderr=%q, want %q", tc.name, res.Code, res.Stdout, res.Stderr, tc.want)
		}
	}

	// Translation validation runs before anything is written (exit 1).
	validationCases := []struct {
		name   string
		source string
		args   []string
		want   string
	}{
		{"invalid locale tag", "Bad", []string{"--translation", "bad_locale=Bad"}, `invalid locale tag "bad_locale"`},
		{"primary locale translation", "Bad", []string{"--translation", "en-US=Bad"}, "cannot add a translation for the primary locale en-US"},
		{"cjk in en locale", "Bad", []string{"--translation", "en-GB=你好"}, "invalid en-GB translation: CJK in en* translation"},
		{"verb count mismatch", "Hello %s", []string{"--translation", "zh-CN=你好"}, "invalid zh-CN translation: fmt verb count mismatch"},
		{"verb order mismatch", "%s %d", []string{"--translation", "zh-CN=%d %s"}, "invalid zh-CN translation: fmt verb order mismatch"},
		{"cjk source for en-US", "你好", nil, "source message for en-US must not contain CJK characters"},
	}
	for _, tc := range validationCases {
		args := append([]string{"--root", root, "add", tc.source}, tc.args...)
		res = cliRun(t, work, "", args...)
		if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, tc.want) {
			t.Fatalf("%s code=%d stdout=%q stderr=%q, want %q", tc.name, res.Code, res.Stdout, res.Stderr, tc.want)
		}
	}

	// Failed adds must not modify the manifest or locale files.
	manifestRawAfter, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(manifestRawAfter) != string(manifestRawBefore) {
		t.Fatalf("failed adds modified manifest:\nbefore=%s\nafter=%s", manifestRawBefore, manifestRawAfter)
	}
	zhRawAfter, err := os.ReadFile(filepath.Join(localesDir, "zh-CN.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(zhRawAfter) != string(zhRawBefore) {
		t.Fatalf("failed adds modified zh-CN.json:\nbefore=%s\nafter=%s", zhRawBefore, zhRawAfter)
	}
	if _, err := os.Stat(filepath.Join(localesDir, "en-GB.json")); !os.IsNotExist(err) {
		t.Fatalf("failed add created en-GB.json: %v", err)
	}
	if _, err := os.Stat(filepath.Join(localesDir, "bad_locale.json")); !os.IsNotExist(err) {
		t.Fatalf("failed add created bad_locale.json: %v", err)
	}
}

func TestCLIMissingJSONAndNewLocale(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	cliInitProject(t, root)

	cliRunOK(t, work, "", "--root", root, "add", "Alpha", "--translation", "zh-CN=阿尔法")
	cliRunOK(t, work, "", "--root", root, "add", "Beta")
	if alphaTag, betaTag := cliManifestTagFor(t, manifestPath, "Alpha"), cliManifestTagFor(t, manifestPath, "Beta"); alphaTag != "DrFj" || betaTag != "JF34" {
		t.Fatalf("unexpected tags Alpha=%q Beta=%q", alphaTag, betaTag)
	}

	res := cliRunOK(t, work, "", "missing", "--root", root)
	if res.Stdout != "zh-CN\tJF34\tBeta\n" || res.Stderr != cliMissingSummary(1) {
		t.Fatalf("missing stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", root, "missing", "--json")
	var items []ai18n.MissingTranslation
	if err := json.Unmarshal([]byte(res.Stdout), &items); err != nil {
		t.Fatalf("parse missing JSON: %v (%q)", err, res.Stdout)
	}
	if len(items) != 1 || items[0] != (ai18n.MissingTranslation{Locale: "zh-CN", Tag: "JF34", Source: "Beta"}) {
		t.Fatalf("unexpected missing JSON items: %+v", items)
	}
	if res.Stderr != cliMissingSummary(1) {
		t.Fatalf("missing --json stderr = %q", res.Stderr)
	}

	res = cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--source", "Beta", "--text", "贝塔")
	if res.Stdout != "ai18n: set zh-CN translation for \"Beta\"\n" || res.Stderr != "" {
		t.Fatalf("set stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", root, "missing")
	if res.Stdout != "" || res.Stderr != cliMissingSummary(0) {
		t.Fatalf("missing after set stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", root, "missing", "--json")
	var emptyItems []ai18n.MissingTranslation
	if err := json.Unmarshal([]byte(res.Stdout), &emptyItems); err != nil {
		t.Fatalf("parse empty missing JSON: %v (%q)", err, res.Stdout)
	}
	if len(emptyItems) != 0 || strings.TrimSpace(res.Stdout) != "[]" || res.Stderr != cliMissingSummary(0) {
		t.Fatalf("empty missing --json stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}

	// new-locale scaffolds every manifest tag with empty translations.
	res = cliRunOK(t, work, "", "new-locale", "ja-JP", "--root", root)
	if res.Stdout != "ai18n: created ja-JP.json\n" || res.Stderr != "" {
		t.Fatalf("new-locale stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	ja := cliReadJSONMap(t, filepath.Join(localesDir, "ja-JP.json"))
	if len(ja) != 2 || ja["DrFj"] != "" || ja["JF34"] != "" {
		t.Fatalf("ja-JP scaffold = %v", ja)
	}
	res = cliRunOK(t, work, "", "missing", "--root", root)
	wantLines := "ja-JP\tDrFj\tAlpha\nja-JP\tJF34\tBeta\n"
	if res.Stdout != wantLines || res.Stderr != cliMissingSummary(2) {
		t.Fatalf("missing after new-locale stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	res = cliRunOK(t, work, "", "missing", "--json", "--root", root)
	var jaMissing []ai18n.MissingTranslation
	if err := json.Unmarshal([]byte(res.Stdout), &jaMissing); err != nil {
		t.Fatalf("parse missing JSON: %v", err)
	}
	wantMissing := []ai18n.MissingTranslation{
		{Locale: "ja-JP", Tag: "DrFj", Source: "Alpha"},
		{Locale: "ja-JP", Tag: "JF34", Source: "Beta"},
	}
	if len(jaMissing) != 2 || jaMissing[0] != wantMissing[0] || jaMissing[1] != wantMissing[1] {
		t.Fatalf("missing JSON after new-locale = %+v, want %+v", jaMissing, wantMissing)
	}
	if res.Stderr != cliMissingSummary(2) {
		t.Fatalf("missing --json after new-locale stderr = %q", res.Stderr)
	}

	// Creating an existing locale fails cleanly.
	res = cliRun(t, work, "", "--root", root, "new-locale", "ja-JP")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "locale ja-JP already exists") {
		t.Fatalf("duplicate new-locale code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}

	// new-locale argument validation.
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"missing", []string{"--root", root, "new-locale"}, "new-locale requires exactly one locale argument"},
		{"extra", []string{"--root", root, "new-locale", "fr-FR", "extra"}, "new-locale requires exactly one locale argument"},
		{"blank", []string{"--root", root, "new-locale", "  "}, "new-locale requires exactly one locale argument"},
	} {
		res = cliRun(t, work, "", tc.args...)
		if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, tc.want) {
			t.Fatalf("%s code=%d stdout=%q stderr=%q, want %q", tc.name, res.Code, res.Stdout, res.Stderr, tc.want)
		}
	}
	res = cliRun(t, work, "", "--root", root, "new-locale", "bad_locale")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, `invalid locale tag "bad_locale"`) {
		t.Fatalf("invalid new-locale code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if _, err := os.Stat(filepath.Join(localesDir, "bad_locale.json")); !os.IsNotExist(err) {
		t.Fatalf("invalid new-locale created file: %v", err)
	}

	// set argument validation (usage errors exit 2).
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"missing source", []string{"--root", root, "set", "zh-CN", "--text", "贝塔"}},
		{"missing text", []string{"--root", root, "set", "zh-CN", "--source", "Beta"}},
		{"missing locale", []string{"--root", root, "set", "--source", "Beta", "--text", "贝塔"}},
		{"extra positional", []string{"--root", root, "set", "zh-CN", "extra", "--source", "Beta", "--text", "贝塔"}},
		{"blank source", []string{"--root", root, "set", "zh-CN", "--source", "  ", "--text", "贝塔"}},
		{"blank text", []string{"--root", root, "set", "zh-CN", "--source", "Beta", "--text", "  "}},
	} {
		res = cliRun(t, work, "", tc.args...)
		if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "usage: ai18n set <locale> --source <text> --text <text>") {
			t.Fatalf("%s code=%d stdout=%q stderr=%q", tc.name, res.Code, res.Stdout, res.Stderr)
		}
	}

	// set runtime errors (exit 1).
	res = cliRun(t, work, "", "--root", root, "set", "zh-CN", "--source", "Unknown", "--text", "未知")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, `source message not found: "Unknown"`) {
		t.Fatalf("set unknown source code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "set", "de-DE", "--source", "Beta", "--text", "未知")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, `locale de-DE does not exist (create it with "ain new-locale <locale>")`) {
		t.Fatalf("set missing locale code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "set", "en-US", "--source", "Beta", "--text", "Other")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "en-US translation must equal canonical source") {
		t.Fatalf("set primary mismatch code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "set", "zh-CN", "--source", "Beta", "--text", "贝塔 %s")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "invalid translation for zh-CN: fmt verb count mismatch") {
		t.Fatalf("set verb mismatch code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json"))["JF34"]; got != "贝塔" {
		t.Fatalf("failed set modified zh-CN translation: %q", got)
	}
}

func TestCLICheckJSONAndGlobalFlags(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	configPath := filepath.Join(root, ai18n.ConfigFile)

	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello")
	cliRunOK(t, work, "", "--root", root, "new-locale", "zh-CN")

	// Check failure: missing translation, human output.
	res := cliRun(t, work, "", "--root", root, "check")
	hint := `hint: run 'ain missing' to list untranslated sources, then 'ain set <locale> --source "<Source>" --text "<translation>"'`
	wantFail := "ai18n: FAIL (1)\n  - locale zh-CN tag DrFj: empty translation\n" + hint + "\n"
	if res.Code != 1 || res.Stdout != "" || res.Stderr != wantFail {
		t.Fatalf("failing check code=%d stdout=%q stderr=%q, want stderr %q", res.Code, res.Stdout, res.Stderr, wantFail)
	}

	// Check failure: JSON report on stdout, still exit 1.
	res = cliRun(t, work, "", "check", "--json", "--root", root)
	if res.Code != 1 || res.Stderr != "" || !json.Valid([]byte(res.Stdout)) {
		t.Fatalf("failing check --json code=%d stderr=%q stdout=%q", res.Code, res.Stderr, res.Stdout)
	}
	var report ai18n.CheckReport
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("unmarshal check report: %v", err)
	}
	if report.Messages != 1 || report.Vars != 1 || report.Usages != 0 || report.Unused != 1 ||
		strings.Join(report.Locales, ",") != "en-US,zh-CN" || len(report.Violations) != 1 ||
		report.Violations[0] != `locale zh-CN tag DrFj: empty translation` {
		t.Fatalf("unexpected failing check report: %+v", report)
	}
	if !strings.Contains(res.Stdout, `"violations"`) || !strings.Contains(res.Stdout, `"unused": 1`) ||
		strings.Contains(res.Stdout, "MissingHints") || strings.Contains(res.Stdout, "missing_hints") {
		t.Fatalf("unexpected failing check report JSON: %s", res.Stdout)
	}

	// Fix and verify clean check output in both formats.
	res = cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--source", "Hello", "--text", "你好")
	if !strings.Contains(res.Stdout, `ai18n: set zh-CN translation for "Hello"`) {
		t.Fatalf("set output = %s", res.Stdout)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	wantClean := "ai18n: ok locales=en-US,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n"
	if res.Stdout != wantClean || res.Stderr != "" {
		t.Fatalf("clean check stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantClean)
	}
	res = cliRunOK(t, work, "", "--root", root, "check", "--json")
	if res.Stderr != "" || !json.Valid([]byte(res.Stdout)) {
		t.Fatalf("clean check --json stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	report = ai18n.CheckReport{}
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("unmarshal clean check report: %v", err)
	}
	if len(report.Violations) != 0 || report.Messages != 1 || report.Vars != 1 || report.Usages != 0 ||
		report.Unused != 1 || strings.Join(report.Locales, ",") != "en-US,zh-CN" ||
		!strings.Contains(res.Stdout, `"violations": []`) {
		t.Fatalf("unexpected clean check report: %+v (%s)", report, res.Stdout)
	}

	// A configured codegen target that has not been generated yet is stale.
	cfg := cliLoadConfig(t, configPath)
	cfg.Generate = []ai18n.CodegenTarget{{Language: "python", Output: "gen/messages.py"}}
	cliSaveConfig(t, configPath, cfg)
	targetPath := filepath.Join(root, "gen", "messages.py")
	res = cliRun(t, work, "", "--root", root, "check")
	wantTargetFail := "ai18n: FAIL (1)\n  - generated python interface " + targetPath + " is stale or missing (run \"ain generate\")\n"
	if res.Code != 1 || res.Stdout != "" || res.Stderr != wantTargetFail {
		t.Fatalf("stale target check code=%d stdout=%q stderr=%q, want %q", res.Code, res.Stdout, res.Stderr, wantTargetFail)
	}
	res = cliRun(t, work, "", "--root", root, "check", "--json")
	report = ai18n.CheckReport{}
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse stale target report: %v", err)
	}
	if res.Code != 1 || len(report.Violations) != 1 ||
		!strings.Contains(report.Violations[0], "generated python interface "+targetPath+" is stale or missing") {
		t.Fatalf("stale target report code=%d violations=%v", res.Code, report.Violations)
	}
	cliRunOK(t, work, "", "--root", root, "generate")
	cliRunOK(t, work, "", "--root", root, "check")

	// Global flags work before or after the subcommand, in --flag=value form,
	// and --config resolves relative to --root rather than the current directory.
	configRaw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	cliWriteFile(t, filepath.Join(root, "custom.json"), string(configRaw))
	wantCheckOK := "ai18n: ok locales=en-US,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n"
	for _, args := range [][]string{
		{"--root", root, "--config", "custom.json", "check"},
		{"check", "--root", root, "--config", "custom.json"},
		{"--root=" + root, "--config=custom.json", "check"},
		{"check", "--root=" + root, "--config=custom.json"},
		{"--config", "custom.json", "check", "--root", root},
	} {
		res = cliRunOK(t, work, "", args...)
		if res.Stdout != wantCheckOK || res.Stderr != "" {
			t.Fatalf("%v stdout=%q stderr=%q, want %q", args, res.Stdout, res.Stderr, wantCheckOK)
		}
	}

	// Explicit config errors.
	missingConfig := filepath.Join(root, "missing.json")
	res = cliRun(t, work, "", "--root", root, "--config", "missing.json", "check")
	wantMissingConfig := "ai18n: config file not found: " + missingConfig + "\n"
	if res.Code != 1 || res.Stdout != "" || res.Stderr != wantMissingConfig {
		t.Fatalf("missing explicit config code=%d stdout=%q stderr=%q, want %q", res.Code, res.Stdout, res.Stderr, wantMissingConfig)
	}
	cliWriteFile(t, filepath.Join(root, "bad.json"), "{invalid")
	res = cliRun(t, work, "", "--root", root, "--config", "bad.json", "check")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "ai18n: invalid config "+filepath.Join(root, "bad.json")) {
		t.Fatalf("invalid config code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	configDir := filepath.Join(root, "configdir")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	res = cliRun(t, work, "", "--root", root, "--config", "configdir", "check")
	wantDirErr := "ai18n: config path is a directory: " + configDir + "\n"
	if res.Code != 1 || res.Stdout != "" || res.Stderr != wantDirErr {
		t.Fatalf("config path directory code=%d stdout=%q stderr=%q, want %q", res.Code, res.Stdout, res.Stderr, wantDirErr)
	}

	// Version command and --version global flag.
	wantVersion := "ai18n " + cliTestVersion + "\n"
	for _, args := range [][]string{{"version"}, {"--version"}} {
		res = cliRunOK(t, work, "", args...)
		if res.Stdout != wantVersion || res.Stderr != "" {
			t.Fatalf("%v stdout=%q stderr=%q, want %q", args, res.Stdout, res.Stderr, wantVersion)
		}
	}
}

func TestCLICheckFailureLimit(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	const messageCount = 81
	for i := 1; i <= messageCount; i++ {
		cliRunOK(t, work, "", "--root", root, "add", fmt.Sprintf("Message %02d", i))
	}
	cliRunOK(t, work, "", "--root", root, "new-locale", "zh-CN")

	res := cliRun(t, work, "", "--root", root, "check")
	if res.Code != 1 || res.Stdout != "" {
		t.Fatalf("failing check code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	lines := strings.Split(strings.TrimSuffix(res.Stderr, "\n"), "\n")
	if len(lines) != 1+80+1 {
		t.Fatalf("failing check printed %d lines, want header + 80 violations + hint = 82:\n%s", len(lines), res.Stderr)
	}
	if lines[0] != fmt.Sprintf("ai18n: FAIL (%d)", messageCount) {
		t.Fatalf("failing check header = %q", lines[0])
	}
	bulletCount := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "  - ") {
			bulletCount++
		}
	}
	if bulletCount != 80 {
		t.Fatalf("failing check printed %d violation lines, want 80:\n%s", bulletCount, res.Stderr)
	}
	if !strings.Contains(res.Stderr, `locale zh-CN tag DrFj: empty translation`) {
		t.Fatalf("first violation missing: %s", res.Stderr)
	}
	if !strings.HasPrefix(lines[len(lines)-1], "hint: run 'ain missing'") {
		t.Fatalf("final line is not the missing hint: %q", lines[len(lines)-1])
	}

	// JSON output is not truncated and exposes the complete report.
	res = cliRun(t, work, "", "--root", root, "check", "--json")
	if res.Code != 1 || res.Stderr != "" || !json.Valid([]byte(res.Stdout)) {
		t.Fatalf("check --json code=%d stderr=%q stdout=%q", res.Code, res.Stderr, res.Stdout)
	}
	var report ai18n.CheckReport
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse check report: %v", err)
	}
	if len(report.Violations) != messageCount || report.Messages != messageCount || report.Vars != messageCount ||
		report.Usages != 0 || report.Unused != messageCount || strings.Join(report.Locales, ",") != "en-US,zh-CN" {
		t.Fatalf("unexpected large check report: messages=%d vars=%d used=%d unused=%d violations=%d locales=%v",
			report.Messages, report.Vars, report.Usages, report.Unused, len(report.Violations), report.Locales)
	}
}

func TestCLIUsageLocationsUpdateAndRawLiteral(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello World", "--translation", "zh-CN=你好世界")
	cliRunOK(t, work, "", "--root", root, "check")

	handlerPath := filepath.Join(root, "backend", "server", "handler.go")
	cliWriteFile(t, handlerPath, `package server

import "example.com/project/backend/i18n"

func Message() string {
	return i18n.M(i18n.EN_DrFj_hello_world)
}
`)

	// New usage not reflected in the manifest locations -> check fails, no missing hint.
	wantStale := "ai18n: FAIL (1)\n  - manifest locations stale for DrFj (run \"ain update\"): want [backend/server/handler.go] got []\n"
	res := cliRun(t, work, "", "--root", root, "check")
	if res.Code != 1 || res.Stdout != "" || res.Stderr != wantStale {
		t.Fatalf("stale locations check code=%d stdout=%q stderr=%q, want %q", res.Code, res.Stdout, res.Stderr, wantStale)
	}
	res = cliRun(t, work, "", "--root", root, "check", "--json")
	var report ai18n.CheckReport
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse stale locations report: %v", err)
	}
	if res.Code != 1 || report.Usages != 1 || report.Unused != 0 || len(report.Violations) != 1 ||
		report.Violations[0] != `manifest locations stale for DrFj (run "ain update"): want [backend/server/handler.go] got []` {
		t.Fatalf("unexpected stale locations report: %+v", report)
	}

	// update records the usage location and check passes.
	res = cliRunOK(t, work, "", "--root", root, "update")
	if res.Stdout != "ai18n: updated manifest messages=1 usages=1 vars=1 new_tags=map[] changed=1\n" || res.Stderr != "" {
		t.Fatalf("update stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	msg := cliManifestMessageFor(t, manifestPath, "Hello World")
	if len(msg.Locations) != 1 || msg.Locations[0] != "backend/server/handler.go" {
		t.Fatalf("manifest locations = %v, want [backend/server/handler.go]", msg.Locations)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if res.Stdout != "ai18n: ok locales=en-US,zh-CN messages=1 vars=1 usages=1 unused_entries=0\n" {
		t.Fatalf("check after update = %q", res.Stdout)
	}

	// A raw literal i18n.M(...) call is a check violation and does not count as a usage.
	literalPath := filepath.Join(root, "backend", "server", "literal.go")
	cliWriteFile(t, literalPath, `package server

import "example.com/project/backend/i18n"

func Literal() string {
	return i18n.M("hard-coded")
}
`)
	res = cliRun(t, work, "", "--root", root, "check")
	wantLiteral := "ai18n: FAIL (1)\n  - backend/server/literal.go:6 i18n.M must use a generated message variable, not a string literal\n"
	if res.Code != 1 || res.Stdout != "" || res.Stderr != wantLiteral {
		t.Fatalf("raw literal check code=%d stdout=%q stderr=%q, want %q", res.Code, res.Stdout, res.Stderr, wantLiteral)
	}
	if strings.Contains(res.Stderr, "hint:") {
		t.Fatalf("raw literal violation should not print missing hint: %s", res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "check", "--json")
	report = ai18n.CheckReport{}
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("parse raw literal report: %v", err)
	}
	if res.Code != 1 || len(report.Violations) != 1 || report.Usages != 1 || report.Unused != 0 ||
		report.Violations[0] != "backend/server/literal.go:6 i18n.M must use a generated message variable, not a string literal" {
		t.Fatalf("unexpected raw literal report: %+v", report)
	}
	if err := os.Remove(literalPath); err != nil {
		t.Fatal(err)
	}

	// An unknown generated variable is reported by check and rejected by update.
	cliWriteFile(t, handlerPath, `package server

import "example.com/project/backend/i18n"

func Message() string {
	return i18n.M(i18n.EN_XXXX_missing)
}
`)
	res = cliRun(t, work, "", "--root", root, "check")
	wantUnknownCheck := "ai18n: FAIL (2)\n" +
		"  - backend/server/handler.go:6 unknown message variable EN_XXXX_missing\n" +
		"  - manifest locations stale for DrFj (run \"ain update\"): want [] got [backend/server/handler.go]\n"
	if res.Code != 1 || res.Stdout != "" || res.Stderr != wantUnknownCheck {
		t.Fatalf("unknown variable check code=%d stdout=%q stderr=%q, want %q", res.Code, res.Stdout, res.Stderr, wantUnknownCheck)
	}
	res = cliRun(t, work, "", "--root", root, "update")
	wantUnknownUpdate := "ai18n: unknown message variables:\n  backend/server/handler.go:6 unknown message variable EN_XXXX_missing\n"
	if res.Code != 1 || res.Stdout != "" || res.Stderr != wantUnknownUpdate {
		t.Fatalf("unknown variable update code=%d stdout=%q stderr=%q, want %q", res.Code, res.Stdout, res.Stderr, wantUnknownUpdate)
	}
	if msg = cliManifestMessageFor(t, manifestPath, "Hello World"); len(msg.Locations) != 1 || msg.Locations[0] != "backend/server/handler.go" {
		t.Fatalf("failed update modified manifest locations: %v", msg.Locations)
	}

	// Removing the usage and running update clears the recorded locations.
	if err := os.Remove(handlerPath); err != nil {
		t.Fatal(err)
	}
	res = cliRunOK(t, work, "", "--root", root, "update")
	if res.Stdout != "ai18n: updated manifest messages=1 usages=0 vars=1 new_tags=map[] changed=1\n" {
		t.Fatalf("update after removing usage = %q", res.Stdout)
	}
	if msg = cliManifestMessageFor(t, manifestPath, "Hello World"); len(msg.Locations) != 0 {
		t.Fatalf("locations after removing usage = %v, want empty", msg.Locations)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if res.Stdout != "ai18n: ok locales=en-US,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n" {
		t.Fatalf("check after clearing usage = %q", res.Stdout)
	}

	// go_source_dirs restricts and extends the scanned directories.
	root2 := t.TempDir()
	manifest2 := filepath.Join(root2, "backend", "i18n", "manifest.json")
	configPath2 := filepath.Join(root2, ai18n.ConfigFile)
	cliInitProject(t, root2)
	cliRunOK(t, work, "", "--root", root2, "add", "Hello")
	cfg2 := cliLoadConfig(t, configPath2)
	cfg2.GoSourceDirs = []string{"app"}
	cliSaveConfig(t, configPath2, cfg2)
	cliWriteFile(t, filepath.Join(root2, "app", "main.go"), `package main

import "example.com/project/backend/i18n"

func use() string { return i18n.M(i18n.EN_DrFj_hello) }
`)
	cliWriteFile(t, filepath.Join(root2, "internal", "ignored", "ignored.go"), `package ignored

import "example.com/project/backend/i18n"

func use() string { return i18n.M(i18n.EN_DrFj_hello) }
`)
	res = cliRunOK(t, work, "", "--root", root2, "update")
	if res.Stdout != "ai18n: updated manifest messages=1 usages=1 vars=1 new_tags=map[] changed=1\n" {
		t.Fatalf("update with go_source_dirs app = %q", res.Stdout)
	}
	if msg = cliManifestMessageFor(t, manifest2, "Hello"); len(msg.Locations) != 1 || msg.Locations[0] != "app/main.go" {
		t.Fatalf("go_source_dirs app locations = %v", msg.Locations)
	}
	cfg2.GoSourceDirs = []string{"app", "internal/ignored"}
	cliSaveConfig(t, configPath2, cfg2)
	res = cliRunOK(t, work, "", "--root", root2, "update")
	if res.Stdout != "ai18n: updated manifest messages=1 usages=2 vars=1 new_tags=map[] changed=1\n" {
		t.Fatalf("update with two go_source_dirs = %q", res.Stdout)
	}
	if msg = cliManifestMessageFor(t, manifest2, "Hello"); strings.Join(msg.Locations, ",") != "app/main.go,internal/ignored/ignored.go" {
		t.Fatalf("go_source_dirs two locations = %v", msg.Locations)
	}
	res = cliRunOK(t, work, "", "--root", root2, "check")
	if res.Stdout != "ai18n: ok locales=en-US messages=1 vars=1 usages=2 unused_entries=0\n" {
		t.Fatalf("check with go_source_dirs = %q", res.Stdout)
	}
}

func TestCLIUpdate(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	configPath := filepath.Join(root, ai18n.ConfigFile)
	targetPath := filepath.Join(root, "web", "messages.py")
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好")

	// update without configured targets only refreshes catalog data and Go output.
	res := cliRunOK(t, work, "", "--root", root, "update")
	if res.Stdout != "ai18n: updated manifest messages=1 usages=0 vars=1 new_tags=map[] changed=0\n" || res.Stderr != "" {
		t.Fatalf("plain update stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	cliRunOK(t, work, "", "--root", root, "check")

	// A newly configured target is stale until update/generate runs.
	cfg := cliLoadConfig(t, configPath)
	cfg.Generate = []ai18n.CodegenTarget{{Language: "python", Output: "web/messages.py"}}
	cliSaveConfig(t, configPath, cfg)
	res = cliRun(t, work, "", "--root", root, "check")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "generated python interface "+targetPath+" is stale or missing") {
		t.Fatalf("check before target generation code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if strings.Contains(res.Stderr, "hint:") {
		t.Fatalf("stale target check should not print missing hint: %s", res.Stderr)
	}

	res = cliRunOK(t, work, "", "--root", root, "update")
	wantUpdate := "ai18n: updated manifest messages=1 usages=0 vars=1 new_tags=map[] changed=1\n" +
		"ai18n: generated python interface -> " + targetPath + "\n"
	if res.Stdout != wantUpdate || res.Stderr != "" {
		t.Fatalf("update stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantUpdate)
	}
	raw, err := os.ReadFile(targetPath)
	if err != nil || !strings.Contains(string(raw), `EN_DrFj_hello = "DrFj"`) || !strings.Contains(string(raw), "# Code generated by ai18n for python. DO NOT EDIT.") {
		t.Fatalf("updated target content: err=%v content=%s", err, raw)
	}
	cliRunOK(t, work, "", "--root", root, "check")

	// update reports newly scaffolded locale entries and refreshes stale targets.
	cliWriteFile(t, targetPath, string(raw)+"\n# stale edit\n")
	cliWriteFile(t, filepath.Join(root, "backend", "i18n", "locales", "en-US.json"), "{}\n")
	res = cliRunOK(t, work, "", "--root", root, "update")
	wantRepair := "ai18n: updated manifest messages=1 usages=0 vars=1 new_tags=map[en-US:1] changed=2\n" +
		"ai18n: generated python interface -> " + targetPath + "\n"
	if res.Stdout != wantRepair || res.Stderr != "" {
		t.Fatalf("repair update stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantRepair)
	}
	if restored, err := os.ReadFile(targetPath); err != nil || string(restored) != string(raw) {
		t.Fatalf("update did not refresh stale target: err=%v content=%s", err, restored)
	}
	if got := cliReadJSONMap(t, filepath.Join(root, "backend", "i18n", "locales", "en-US.json")); len(got) != 1 || got["DrFj"] != "Hello" {
		t.Fatalf("update did not repair en-US source translation: %v", got)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if res.Stdout != "ai18n: ok locales=en-US,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n" {
		t.Fatalf("check after repair update = %q", res.Stdout)
	}
}

func TestCLIGenerateAllTargets(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello World", "--translation", "zh-CN=你好世界")
	cliRunOK(t, work, "", "--root", root, "add", "Welcome, {name}", "--translation", "zh-CN=欢迎，{name}")
	cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好")
	for source, wantTag := range map[string]string{
		"Hello World":     "DrFj",
		"Welcome, {name}": "JF34",
		"Hello":           "JehP",
	} {
		if got := cliManifestTagFor(t, manifestPath, source); got != wantTag {
			t.Fatalf("tag for %q = %q, want %q", source, got, wantTag)
		}
	}

	// Deterministic shuffled display order (SHA-256 of stable tags), the same
	// order across every generated target/language.
	lowerIdents := []string{"EN_JehP_hello", "EN_JF34_welcome_name", "EN_DrFj_hello_world"}
	upperIdents := []string{"EN_JehP_hello", "EN_JF34_welcome_name", "EN_DrFj_hello_world"}
	goIdents := []string{"EN_JehP_hello", "EN_JF34_welcome_name", "EN_DrFj_hello_world"}

	type genCase struct {
		name        string
		language    string
		outRel      string
		outFlag     string
		flags       []string
		wantOutLang string
		wants       []string
		ordered     []string
	}
	cases := []genCase{
		{
			name: "go", language: "go", outRel: "oneoff/go.go", wantOutLang: "go",
			flags: []string{"--package", "myi18n"},
			wants: []string{
				"// Code generated by ai18n for go. DO NOT EDIT.",
				"package myi18n",
				`// EN_JehP_hello is "Hello" (JehP) [key=default.hello].`,
				`const EN_JehP_hello = "JehP"`,
				`const EN_DrFj_hello_world = "DrFj"`,
				`const EN_JF34_welcome_name = "JF34"`,
			},
			ordered: goIdents,
		},
		{
			name: "python", language: "python", outRel: "oneoff/messages.py", wantOutLang: "python",
			wants: []string{
				"# Code generated by ai18n for python. DO NOT EDIT.",
				"# Hello World",
				`EN_JehP_hello = "JehP"`,
				`EN_DrFj_hello_world = "DrFj"`,
				`EN_JF34_welcome_name = "JF34"`,
			},
			ordered: lowerIdents,
		},
		{
			name: "javascript", language: "javascript", outRel: "oneoff/messages.js", wantOutLang: "javascript",
			wants: []string{
				"// Code generated by ai18n. DO NOT EDIT.",
				`/** Hello [key=default.hello]. Translations: en-US="Hello"; zh-CN="你好". */`,
				`export const EN_JehP_hello = "JehP";`,
				`export const EN_DrFj_hello_world = "DrFj";`,
				`export const EN_JF34_welcome_name = "JF34";`,
			},
			ordered: lowerIdents,
		},
		{
			name: "typescript", language: "typescript", outRel: "oneoff/messages.ts", wantOutLang: "typescript",
			wants: []string{
				"// Code generated by ai18n. DO NOT EDIT.",
				`export const EN_JehP_hello = "JehP";`,
				`export const EN_DrFj_hello_world = "DrFj";`,
				`export const EN_JF34_welcome_name = "JF34";`,
			},
			ordered: lowerIdents,
		},
		{
			name: "react", language: "react", outRel: "oneoff/messages.tsx", wantOutLang: "react",
			wants: []string{
				"// Code generated by ai18n for react. DO NOT EDIT.",
				`import { createContext, createElement, useContext, useMemo, type ReactNode } from "react";`,
				`export const EN_JehP_hello = "JehP";`,
				`export const EN_DrFj_hello_world = "DrFj";`,
				`export const EN_JF34_welcome_name = "JF34";`,
				"export function I18nProvider(",
				"export function useI18n()",
				`const I18nContext = createContext<I18nContextValue>({ locale: "en-US", catalogs: {}, fallbackLocale: "en-US" });`,
			},
			ordered: lowerIdents,
		},
		{
			name: "vue", language: "vue", outRel: "oneoff/messages-vue.ts", outFlag: "--output", wantOutLang: "vue",
			wants: []string{
				"// Code generated by ai18n for vue. DO NOT EDIT.",
				`import { computed, defineComponent, h, inject, provide, shallowRef, type InjectionKey, type PropType, type Ref, type VNode } from "vue";`,
				`export const EN_JehP_hello = "JehP";`,
				`export const EN_DrFj_hello_world = "DrFj";`,
				`export const EN_JF34_welcome_name = "JF34";`,
				"export function createI18n(",
				"export function provideI18n(",
				`Symbol.for("ai18n")`,
			},
			ordered: lowerIdents,
		},
		{
			name: "angular", language: "angular", outRel: "oneoff/messages-angular.ts", wantOutLang: "angular",
			wants: []string{
				"// Code generated by ai18n for angular. DO NOT EDIT.",
				`import { Injectable } from "@angular/core";`,
				`export const EN_JehP_hello = "JehP";`,
				`export const EN_DrFj_hello_world = "DrFj";`,
				`export const EN_JF34_welcome_name = "JF34";`,
				`@Injectable({ providedIn: "root" })`,
				"export class I18nService {",
				"configure(locale: string, catalogs: LocaleCatalogs",
				"t(key: string, params?: Record<string, string | number>): string",
			},
			ordered: lowerIdents,
		},
		{
			name: "rust", language: "rust", outRel: "oneoff/messages.rs", wantOutLang: "rust",
			wants: []string{
				"// Code generated by ai18n for rust. DO NOT EDIT.",
				"#![allow(non_upper_case_globals)]",
				`pub const EN_JehP_hello: &str = "JehP";`,
				`pub const EN_DrFj_hello_world: &str = "DrFj";`,
				`pub const EN_JF34_welcome_name: &str = "JF34";`,
			},
			ordered: upperIdents,
		},
		{
			name: "php", language: "php", outRel: "oneoff/Messages.php", wantOutLang: "php",
			flags: []string{"--namespace", `Acme\I18n`, "--class", "Msg"},
			wants: []string{
				"<?php",
				"declare(strict_types=1);",
				`namespace Acme\I18n;`,
				"final class Msg",
				`public const EN_JehP_hello = "JehP";`,
				`public const EN_DrFj_hello_world = "DrFj";`,
				`public const EN_JF34_welcome_name = "JF34";`,
			},
			ordered: upperIdents,
		},
		{
			name: "java", language: "java", outRel: "oneoff/Messages.java", wantOutLang: "java",
			flags: []string{"--package", "com.acme.i18n", "--class", "Msg"},
			wants: []string{
				"package com.acme.i18n;",
				"// Code generated by ai18n for java. DO NOT EDIT.",
				"public final class Msg {",
				"private Msg() {}",
				`public static final String EN_JehP_hello = "JehP";`,
				`public static final String EN_DrFj_hello_world = "DrFj";`,
				`public static final String EN_JF34_welcome_name = "JF34";`,
			},
			ordered: upperIdents,
		},
		{
			name: "csharp", language: "csharp", outRel: "oneoff/Messages.cs", wantOutLang: "csharp",
			flags: []string{"--namespace", "Acme.I18n", "--class", "Msg"},
			wants: []string{
				"// <auto-generated>",
				"// Code generated by ai18n for csharp. DO NOT EDIT.",
				"namespace Acme.I18n",
				"public static class Msg",
				`public const string EN_JehP_hello = "JehP";`,
				`public const string EN_DrFj_hello_world = "DrFj";`,
				`public const string EN_JF34_welcome_name = "JF34";`,
			},
			ordered: upperIdents,
		},
		{
			name: "ruby", language: "ruby", outRel: "oneoff/messages.rb", wantOutLang: "ruby",
			wants: []string{
				"# Code generated by ai18n for ruby. DO NOT EDIT.",
				`EN_JehP_hello = "JehP"`,
				`EN_DrFj_hello_world = "DrFj"`,
				`EN_JF34_welcome_name = "JF34"`,
			},
			ordered: upperIdents,
		},
		{
			name: "kotlin", language: "kotlin", outRel: "oneoff/Messages.kt", wantOutLang: "kotlin",
			flags: []string{"--package", "com.acme.i18n", "--class", "Msg"},
			wants: []string{
				"package com.acme.i18n",
				"// Code generated by ai18n for kotlin. DO NOT EDIT.",
				"object Msg {",
				`const val EN_JehP_hello = "JehP"`,
				`const val EN_DrFj_hello_world = "DrFj"`,
				`const val EN_JF34_welcome_name = "JF34"`,
			},
			ordered: upperIdents,
		},
		{
			name: "swift", language: "swift", outRel: "oneoff/Messages.swift", wantOutLang: "swift",
			flags: []string{"--class", "Msg"},
			wants: []string{
				"import Foundation",
				"// Code generated by ai18n for swift. DO NOT EDIT.",
				"public enum Msg {",
				`public static let EN_JehP_hello = "JehP"`,
				`public static let EN_DrFj_hello_world = "DrFj"`,
				`public static let EN_JF34_welcome_name = "JF34"`,
				"public enum I18n {",
			},
			ordered: upperIdents,
		},
	}
	for _, tc := range cases {
		t.Run("oneoff_"+tc.name, func(t *testing.T) {
			outFlag := tc.outFlag
			if outFlag == "" {
				outFlag = "--out"
			}
			args := []string{"generate", "--language", tc.language, outFlag, tc.outRel}
			args = append(args, tc.flags...)
			args = append(args, "--root", root)
			res := cliRunOK(t, work, "", args...)
			outPath := filepath.Join(root, tc.outRel)
			wantLine := "ai18n: generated " + tc.wantOutLang + " interface -> " + outPath + "\n"
			if res.Stdout != wantLine || res.Stderr != "" {
				t.Fatalf("generate stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantLine)
			}
			raw, err := os.ReadFile(outPath)
			if err != nil {
				t.Fatalf("read generated %s: %v", outPath, err)
			}
			content := string(raw)
			for _, want := range tc.wants {
				if !strings.Contains(content, want) {
					t.Fatalf("generated %s missing %q:\n%s", outPath, want, content)
				}
			}
			last := -1
			for _, ident := range tc.ordered {
				idx := strings.Index(content, ident)
				if idx < 0 {
					t.Fatalf("generated %s missing ordered identifier %q:\n%s", outPath, ident, content)
				}
				if idx <= last {
					t.Fatalf("generated %s is not in shuffled tag order at %q:\n%s", outPath, ident, content)
				}
				last = idx
			}
		})
	}

	// Defaults for options that are optional per language.
	defaults := []struct {
		name   string
		lang   string
		outRel string
		want   string
		absent string
	}{
		{"go", "go", "defaults/messages.go", "package i18n\n", "myi18n"},
		{"php", "php", "defaults/Messages.php", "final class Messages", "namespace "},
		{"java", "java", "defaults/Messages.java", "public final class Messages", "package "},
		{"csharp", "csharp", "defaults/Messages.cs", "public static class Messages", "namespace "},
		{"kotlin", "kotlin", "defaults/Messages.kt", "object Messages", "package "},
		{"swift", "swift", "defaults/Messages.swift", "public enum Messages", "package "},
	}
	for _, tc := range defaults {
		t.Run("defaults_"+tc.name, func(t *testing.T) {
			res := cliRunOK(t, work, "", "generate", "--language", tc.lang, "--out", tc.outRel, "--root", root)
			outPath := filepath.Join(root, tc.outRel)
			if res.Stdout != "ai18n: generated "+tc.lang+" interface -> "+outPath+"\n" || res.Stderr != "" {
				t.Fatalf("stdout=%q stderr=%q", res.Stdout, res.Stderr)
			}
			raw, err := os.ReadFile(outPath)
			if err != nil {
				t.Fatal(err)
			}
			content := string(raw)
			if !strings.Contains(content, tc.want) {
				t.Fatalf("%s missing default %q:\n%s", outPath, tc.want, content)
			}
			if tc.absent != "" && strings.Contains(content, tc.absent) {
				t.Fatalf("%s unexpectedly contains %q:\n%s", outPath, tc.absent, content)
			}
		})
	}

	// Language aliases and case-insensitive names.
	aliases := []struct {
		name        string
		lang        string
		wantOutLang string
		outRel      string
		want        string
		absent      string
	}{
		{"js", "js", "js", "aliases/messages.js", `export const EN_JehP_hello = "JehP";`, "I18nProvider"},
		{"ts", "ts", "ts", "aliases/messages.ts", `export const EN_JehP_hello = "JehP";`, "I18nProvider"},
		{"cs", "cs", "cs", "aliases/Messages.cs", `public const string EN_JehP_hello = "JehP";`, "namespace "},
		{"c#", "c#", "c#", "aliases/MessagesSharp.cs", `public const string EN_JehP_hello = "JehP";`, ""},
		{"rb", "rb", "rb", "aliases/messages.rb", `EN_JehP_hello = "JehP"`, ""},
		{"kt", "kt", "kt", "aliases/Messages.kt", `const val EN_JehP_hello = "JehP"`, "package "},
		{"case_javascript", "JavaScript", "javascript", "aliases/messages-js-case.js", `export const EN_JehP_hello = "JehP";`, "I18nProvider"},
		{"case_react", "React", "react", "aliases/messages-react-case.tsx", "export function I18nProvider", ""},
		{"case_angular", "Angular", "angular", "aliases/messages-angular-case.ts", "export class I18nService", "I18nProvider"},
	}
	for _, tc := range aliases {
		t.Run("alias_"+tc.name, func(t *testing.T) {
			res := cliRunOK(t, work, "", "generate", "--language", tc.lang, "--out", tc.outRel, "--root", root)
			outPath := filepath.Join(root, tc.outRel)
			if res.Stdout != "ai18n: generated "+tc.wantOutLang+" interface -> "+outPath+"\n" || res.Stderr != "" {
				t.Fatalf("stdout=%q stderr=%q", res.Stdout, res.Stderr)
			}
			raw, err := os.ReadFile(outPath)
			if err != nil {
				t.Fatal(err)
			}
			content := string(raw)
			if !strings.Contains(content, tc.want) {
				t.Fatalf("%s missing %q:\n%s", outPath, tc.want, content)
			}
			if tc.absent != "" && strings.Contains(content, tc.absent) {
				t.Fatalf("%s unexpectedly contains %q:\n%s", outPath, tc.absent, content)
			}
		})
	}
	cliRunOK(t, work, "", "--root", root, "check")

	// Multiple configured targets plus Go output are generated in config order.
	root2 := t.TempDir()
	manifest2 := filepath.Join(root2, "backend", "i18n", "manifest.json")
	config2 := filepath.Join(root2, ai18n.ConfigFile)
	cliInitProject(t, root2)
	cliRunOK(t, work, "", "--root", root2, "add", "Hello World", "--translation", "zh-CN=你好世界")
	cfg2 := cliLoadConfig(t, config2)
	cfg2.Generate = []ai18n.CodegenTarget{
		{Language: "python", Output: "gen/messages.py"},
		{Language: "php", Namespace: `Acme\I18n`, Class: "Msg", Output: "gen/Messages.php"},
		{Language: "react", Output: "web/messages.ts"},
	}
	cliSaveConfig(t, config2, cfg2)
	goPath2 := filepath.Join(root2, "backend", "i18n", "messages_gen.go")
	pyPath2 := filepath.Join(root2, "gen", "messages.py")
	phpPath2 := filepath.Join(root2, "gen", "Messages.php")
	reactPath2 := filepath.Join(root2, "web", "messages.ts")
	res := cliRunOK(t, work, "", "generate", "--root", root2)
	wantConfigured := "ai18n: generated go interface -> " + goPath2 + "\n" +
		"ai18n: generated python interface -> " + pyPath2 + "\n" +
		"ai18n: generated php interface -> " + phpPath2 + "\n" +
		"ai18n: generated react interface -> " + reactPath2 + "\n"
	if res.Stdout != wantConfigured || res.Stderr != "" {
		t.Fatalf("configured generate stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantConfigured)
	}
	checks := map[string][]string{
		goPath2:    {`EN_DrFj_hello_world = MessageKey{source: "Hello World", tag: "DrFj"}`},
		pyPath2:    {`EN_DrFj_hello_world = "DrFj"`},
		phpPath2:   {`namespace Acme\I18n;`, "final class Msg", `public const EN_DrFj_hello_world = "DrFj";`},
		reactPath2: {"export function I18nProvider", `export const EN_DrFj_hello_world = "DrFj";`},
	}
	for path, wants := range checks {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		for _, want := range wants {
			if !strings.Contains(string(raw), want) {
				t.Fatalf("%s missing %q:\n%s", path, want, raw)
			}
		}
	}
	res = cliRunOK(t, work, "", "--root", root2, "check")
	if res.Stdout != "ai18n: ok locales=en-US,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n" {
		t.Fatalf("check after configured generate = %q", res.Stdout)
	}
	if tags := cliManifestTagFor(t, manifest2, "Hello World"); tags != "DrFj" {
		t.Fatalf("unexpected tag %q", tags)
	}

	// Configured targets also work when Go output is disabled.
	root3 := t.TempDir()
	config3 := filepath.Join(root3, ai18n.ConfigFile)
	pyPath3 := filepath.Join(root3, "gen", "messages.py")
	cliInitProject(t, root3, "--go-output", "none")
	cliRunOK(t, work, "", "--root", root3, "add", "Hello")
	cfg3 := cliLoadConfig(t, config3)
	cfg3.Generate = []ai18n.CodegenTarget{{Language: "python", Output: "gen/messages.py"}}
	cliSaveConfig(t, config3, cfg3)
	res = cliRunOK(t, work, "", "generate", "--root", root3)
	if res.Stdout != "ai18n: generated python interface -> "+pyPath3+"\n" || res.Stderr != "" {
		t.Fatalf("generate with go disabled stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	if raw, err := os.ReadFile(pyPath3); err != nil || !strings.Contains(string(raw), `EN_DrFj_hello = "DrFj"`) {
		t.Fatalf("configured python with go disabled: err=%v content=%s", err, raw)
	}
	res = cliRunOK(t, work, "", "--root", root3, "check")
	if res.Stdout != "ai18n: ok locales=en-US messages=1 vars=1 usages=0 unused_entries=1\n" {
		t.Fatalf("check after go-disabled configured generate = %q", res.Stdout)
	}

	// generate errors.
	res = cliRun(t, work, "", "--root", root, "generate", "--language", "react")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "--out is required with --language") {
		t.Fatalf("generate without --out code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "generate", "--language", "react", "--out", "")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "--out is required with --language") {
		t.Fatalf("generate with empty --out code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	unsupportedPath := filepath.Join(root, "oneoff", "unsupported.dart")
	res = cliRun(t, work, "", "--root", root, "generate", "--language", "dart", "--out", "oneoff/unsupported.dart")
	wantUnsupported := `ai18n: unsupported target language "dart" (supported: go, go_runtime, namespace_manifest, python, javascript, typescript, react, vue, angular, rust, php, java, csharp, ruby, kotlin, swift, apple_strings, key_map, locale_json, locale_json_keyed, markdown, template, vue_runtime)`
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, wantUnsupported) {
		t.Fatalf("generate unsupported code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if _, err := os.Stat(unsupportedPath); !os.IsNotExist(err) {
		t.Fatalf("unsupported generate created %s: %v", unsupportedPath, err)
	}
	res = cliRun(t, work, "", "--root", root, "generate", "extra")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "generate does not take positional arguments") {
		t.Fatalf("generate positional code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "generate", "--language", "python", "--out")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "flag needs an argument: -out") {
		t.Fatalf("generate --out missing value code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}

	// One-off generation without a catalog fails cleanly and writes nothing.
	root4 := t.TempDir()
	noManifestOut := filepath.Join(root4, "out.py")
	res = cliRun(t, work, "", "--root", root4, "generate", "--language", "python", "--out", "out.py")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "ai18n:") {
		t.Fatalf("generate without manifest code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if _, err := os.Stat(noManifestOut); !os.IsNotExist(err) {
		t.Fatalf("generate without manifest created %s: %v", noManifestOut, err)
	}
}

func TestCLIConfigDiscoveryPriority(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")

	// Start with the lowest-priority candidate as the only config.
	res := cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--config", "ai18n.json")
	if !strings.Contains(res.Stdout, "config="+filepath.Join(root, "ai18n.json")) {
		t.Fatalf("init --config ai18n.json stdout = %s", res.Stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ai18n.ConfigFile)); !os.IsNotExist(err) {
		t.Fatalf("init --config ai18n.json created %s: %v", ai18n.ConfigFile, err)
	}

	wantCandidates := []string{".ai18n.yaml", ".ai18n.yml", "ai18n.yaml", "ai18n.yml", ".ai18n.json", "ai18n.json"}
	if strings.Join(ai18n.ConfigCandidates, ",") != strings.Join(wantCandidates, ",") {
		t.Fatalf("ConfigCandidates = %v, want %v", ai18n.ConfigCandidates, wantCandidates)
	}
	for _, name := range wantCandidates {
		content := `{"schema_version":1,"source_locale":"en-US"}` + "\n"
		if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			content = "schema_version: 1\nsource_locale: en-US\n"
		}
		cliWriteFile(t, filepath.Join(root, name), content)
	}

	// Each config candidate is preferred over all lower-priority candidates.
	for _, name := range wantCandidates {
		res = cliRunOK(t, work, "", "--root", root, "status", "--json")
		status := cliStatusReport(t, res.Stdout)
		wantConfig := filepath.Join(root, name)
		if status.Config != wantConfig {
			t.Fatalf("auto-discovered config = %q, want %q", status.Config, wantConfig)
		}
		if status.Seed != "ai18n" || status.PrimaryLocale != "en-US" || status.Manifest != manifestPath {
			t.Fatalf("unexpected status while discovering %s: %+v", name, status)
		}
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			t.Fatalf("remove %s: %v", name, err)
		}
	}

	// With no config file present the manager falls back to defaults.
	res = cliRunOK(t, work, "", "--root", root, "status", "--json")
	status := cliStatusReport(t, res.Stdout)
	if status.Config != "" || status.Seed != "ai18n" || status.PrimaryLocale != "en-US" || status.Manifest != manifestPath {
		t.Fatalf("status without config = %+v", status)
	}

	// An explicit --config overrides a higher-priority auto-discovered file.
	root2 := t.TempDir()
	cliInitProject(t, root2)
	cliWriteFile(t, filepath.Join(root2, ".ai18n.yaml"), "schema_version: 99\n")
	res = cliRun(t, work, "", "--root", root2, "status", "--json")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "ai18n: invalid config "+filepath.Join(root2, ".ai18n.yaml")) {
		t.Fatalf("auto-discovered invalid YAML code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", root2, "--config", ".ai18n.json", "status", "--json")
	status = cliStatusReport(t, res.Stdout)
	if status.Config != filepath.Join(root2, ".ai18n.json") {
		t.Fatalf("explicit --config did not override discovery: %+v", status)
	}
}

func TestCLIYAMLConfigInitAutoDiscoveryAndGenerate(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	yamlPath := filepath.Join(root, "ai18n.yaml")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	localesDir := filepath.Join(root, "backend", "i18n", "locales")

	res := cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "fr-FR", "--config", "ai18n.yaml")
	if res.Stderr != "" {
		t.Fatalf("init YAML stderr = %q, want empty", res.Stderr)
	}
	for _, want := range []string{
		"source_locale=fr-FR",
		"seed=ai18n",
		"config=" + yamlPath,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("init YAML stdout missing %q: %s", want, res.Stdout)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ai18n.ConfigFile)); !os.IsNotExist(err) {
		t.Fatalf("init --config ai18n.yaml must not create %s: %v", ai18n.ConfigFile, err)
	}
	raw, err := os.ReadFile(yamlPath)
	if err != nil {
		t.Fatalf("ai18n.yaml missing: %v", err)
	}
	for _, want := range []string{
		"schema_version: 1",
		"source_locale: fr-FR",
		"manifest: backend/i18n/manifest.json",
		"locales: backend/i18n/locales",
		"go_output: backend/i18n/messages_gen.go",
	} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("ai18n.yaml missing %q:\n%s", want, raw)
		}
	}

	// Subsequent commands auto-discover ai18n.yaml without --config.
	res = cliRunOK(t, work, "",
		"--root", root, "add", "Paiement échoué",
		"--translation", "zh-CN=支付失败",
		"--translation", "ja-JP=支払いに失敗しました")
	for _, want := range []string{
		`ai18n: added message DrFj "Paiement échoué" variable=FR_DrFj_paiement_échoué`,
		"  Go usage: i18n.M(i18n.FR_DrFj_paiement_échoué)",
		"ai18n: set ja-JP translation for DrFj",
		"ai18n: set zh-CN translation for DrFj",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("YAML-discovered add missing %q: %s", want, res.Stdout)
		}
	}
	if res.Stderr != "" {
		t.Fatalf("YAML-discovered add stderr = %q", res.Stderr)
	}
	if doc := cliReadManifest(t, manifestPath); doc.SourceLocale != "fr-FR" || doc.Seed != "ai18n" || len(doc.Messages) != 1 {
		t.Fatalf("unexpected manifest after YAML add: %+v", doc)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "fr-FR.json")); len(got) != 1 || got["DrFj"] != "Paiement échoué" {
		t.Fatalf("fr-FR source file = %v", got)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json")); len(got) != 1 || got["DrFj"] != "支付失败" {
		t.Fatalf("zh-CN file = %v", got)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if res.Stdout != "ai18n: ok locales=fr-FR,ja-JP,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n" {
		t.Fatalf("check with YAML config = %q", res.Stdout)
	}
	res = cliRunOK(t, work, "", "--root", root, "status", "--json")
	if status := cliStatusReport(t, res.Stdout); status.Config != yamlPath || status.PrimaryLocale != "fr-FR" || status.Seed != "ai18n" {
		t.Fatalf("status YAML config = %+v", status)
	}

	// Edit YAML to add generate targets; generate picks them up and check
	// verifies their freshness.
	yamlCfg := `schema_version: 1
source_locale: fr-FR
manifest: backend/i18n/manifest.json
locales: backend/i18n/locales
go_output: backend/i18n/messages_gen.go
generate:
  - language: react
    output: web/src/i18n/messages.ts
  - language: vue
    output: admin/src/i18n/messages.ts
`
	cliWriteFile(t, yamlPath, yamlCfg)
	goPath := filepath.Join(root, "backend", "i18n", "messages_gen.go")
	reactPath := filepath.Join(root, "web", "src", "i18n", "messages.ts")
	vuePath := filepath.Join(root, "admin", "src", "i18n", "messages.ts")
	res = cliRunOK(t, work, "", "--root", root, "generate")
	wantGen := "ai18n: generated go interface -> " + goPath + "\n" +
		"ai18n: generated react interface -> " + reactPath + "\n" +
		"ai18n: generated vue interface -> " + vuePath + "\n"
	if res.Stdout != wantGen || res.Stderr != "" {
		t.Fatalf("YAML generate stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantGen)
	}
	reactRaw, err := os.ReadFile(reactPath)
	if err != nil || !strings.Contains(string(reactRaw), "I18nProvider") ||
		!strings.Contains(string(reactRaw), `export const FR_DrFj_paiement_échoué = "DrFj";`) {
		t.Fatalf("YAML react target: err=%v content=%s", err, reactRaw)
	}
	vueRaw, err := os.ReadFile(vuePath)
	if err != nil || !strings.Contains(string(vueRaw), "createI18n") ||
		!strings.Contains(string(vueRaw), `export const FR_DrFj_paiement_échoué = "DrFj";`) {
		t.Fatalf("YAML vue target: err=%v content=%s", err, vueRaw)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if res.Stdout != "ai18n: ok locales=fr-FR,ja-JP,zh-CN messages=1 vars=1 usages=0 unused_entries=1\n" {
		t.Fatalf("check after YAML generate = %q", res.Stdout)
	}

	// Higher-priority .ai18n.yaml is auto-discovered over ai18n.yaml.
	higher := strings.Replace(yamlCfg, "go_output: backend/i18n/messages_gen.go", "go_output: internal/custom/messages_gen.go", 1)
	cliWriteFile(t, filepath.Join(root, ".ai18n.yaml"), higher)
	res = cliRunOK(t, work, "", "--root", root, "update")
	wantUpdate := "ai18n: updated manifest messages=1 usages=0 vars=1 new_tags=map[] changed=1\n" +
		"ai18n: generated react interface -> " + reactPath + "\n" +
		"ai18n: generated vue interface -> " + vuePath + "\n"
	if res.Stdout != wantUpdate || res.Stderr != "" {
		t.Fatalf("update with .ai18n.yaml stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantUpdate)
	}
	customGo := filepath.Join(root, "internal", "custom", "messages_gen.go")
	raw, err = os.ReadFile(customGo)
	if err != nil || !strings.Contains(string(raw), "FR_DrFj_paiement_échoué") {
		t.Fatalf(".ai18n.yaml was not preferred over ai18n.yaml: err=%v content=%s (stdout=%s)", err, raw, res.Stdout)
	}
	res = cliRunOK(t, work, "", "--root", root, "status", "--json")
	if status := cliStatusReport(t, res.Stdout); status.Config != filepath.Join(root, ".ai18n.yaml") {
		t.Fatalf("status config = %q, want .ai18n.yaml", status.Config)
	}
	cliRunOK(t, work, "", "--root", root, "check")

	// Unknown YAML keys fail closed (exit 1) rather than falling back.
	cliWriteFile(t, filepath.Join(root, ".ai18n.yaml"), "schema_version: 1\ntypo_field: true\n")
	res = cliRun(t, work, "", "--root", root, "check")
	if res.Code != 1 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, "ai18n: invalid config "+filepath.Join(root, ".ai18n.yaml")) ||
		!strings.Contains(res.Stderr, "typo_field") {
		t.Fatalf("unknown YAML key code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
}

func TestCLIConfigValidation(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)

	cases := []struct {
		name     string
		content  string
		wantPart string
	}{
		{"bad_json.json", "{invalid", ""},
		{"unknown_json.json", `{"schema_version":1,"unknown_field":true}` + "\n", "unknown_field"},
		{"trailing_json.json", `{"schema_version":1}{"schema_version":1}` + "\n", "trailing JSON data"},
		{"schema_two.json", `{"schema_version":2}` + "\n", "unsupported config schema_version 2"},
		{"schema_zero.json", "{}\n", "unsupported config schema_version 0"},
		{"bad_locale.json", `{"schema_version":1,"source_locale":"bad_locale"}` + "\n", `invalid source_locale "bad_locale"`},
		{"gen_missing_output.json", `{"schema_version":1,"generate":[{"language":"python"}]}` + "\n", "generate[0]: output is required"},
		{"gen_missing_language.json", `{"schema_version":1,"generate":[{"output":"x.py"}]}` + "\n", "generate[0]: language is required"},
		{"dirs_empty.json", `{"schema_version":1,"go_source_dirs":["ok","  "]}` + "\n", "go_source_dirs[1]: directory must not be empty"},
		{"unknown_yaml.yaml", "schema_version: 1\ntypo_field: true\n", "typo_field"},
		{"trailing_yaml.yaml", "schema_version: 1\n---\nschema_version: 1\n", "trailing YAML data"},
		{"wrong_type.yaml", "schema_version: [1]\n", "cannot unmarshal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rel := filepath.Join("badcases", tc.name)
			path := filepath.Join(root, rel)
			cliWriteFile(t, path, tc.content)
			res := cliRun(t, work, "", "--root", root, "--config", rel, "check")
			if res.Code != 1 || res.Stdout != "" {
				t.Fatalf("config validation code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
			}
			if !strings.Contains(res.Stderr, "ai18n: invalid config "+path) {
				t.Fatalf("config validation stderr missing path %q: %s", path, res.Stderr)
			}
			if tc.wantPart != "" && !strings.Contains(res.Stderr, tc.wantPart) {
				t.Fatalf("config validation stderr missing %q: %s", tc.wantPart, res.Stderr)
			}
		})
	}

	// A valid explicit config still loads cleanly, proving the cases above only
	// fail because of their invalid contents.
	validRel := filepath.Join("badcases", "valid.yaml")
	cliWriteFile(t, filepath.Join(root, validRel), "schema_version: 1\nsource_locale: en-US\n")
	res := cliRunOK(t, work, "", "--root", root, "--config", validRel, "status")
	if !strings.Contains(res.Stdout, "ai18n: status ") {
		t.Fatalf("valid explicit config status = %q", res.Stdout)
	}
}

func TestCLIPathResolution(t *testing.T) {
	work := t.TempDir()
	rootRel := "project"
	root := filepath.Join(work, rootRel)
	configRel := filepath.Join("configs", "project.json")
	configPath := filepath.Join(root, configRel)
	manifestPath := filepath.Join(root, "catalog", "manifest.json")
	localesDir := filepath.Join(root, "catalog", "locales")
	goPath := filepath.Join(root, "catalog", "messages_gen.go")

	// --root is relative to the current working directory; --config is
	// relative to --root and init creates nested config directories.
	res := cliRunOK(t, work, "",
		"--root", rootRel, "init", "--source-locale", "en-US",
		"--config", configRel,
		"--manifest", "catalog/manifest.json",
		"--locales", "catalog/locales",
		"--go-output", "catalog/messages_gen.go")
	if res.Stderr != "" {
		t.Fatalf("relative root init stderr = %q", res.Stderr)
	}
	for _, want := range []string{
		"ai18n: initialized " + filepath.Join(rootRel, "catalog", "manifest.json"),
		"source_locale=en-US",
		"seed=ai18n",
		"config=" + filepath.Join(rootRel, configRel),
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("relative root init stdout missing %q: %s", want, res.Stdout)
		}
	}
	if _, err := os.Stat(configPath); err != nil {
		t.Fatalf("nested config not created under root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(work, "configs")); !os.IsNotExist(err) {
		t.Fatalf("config dir created relative to cwd: %v", err)
	}
	if _, err := os.Stat(manifestPath); err != nil {
		t.Fatalf("manifest not created under root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(work, "catalog")); !os.IsNotExist(err) {
		t.Fatalf("project catalog created relative to cwd: %v", err)
	}
	cfg := cliLoadConfig(t, configPath)
	if cfg.Manifest != "catalog/manifest.json" || cfg.Locales != "catalog/locales" ||
		cfg.GoOutput != "catalog/messages_gen.go" || cfg.SourceLocale != "en-US" {
		t.Fatalf("relative paths not stored relative to root: %+v", cfg)
	}

	// Without the explicit config the nested config is not discovered, so the
	// default manifest location under root is missing.
	res = cliRun(t, work, "", "--root", rootRel, "check")
	if res.Code != 1 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, filepath.Join(rootRel, "backend", "i18n", "manifest.json")) {
		t.Fatalf("check without explicit nested config code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}

	// Explicit config resolves relative to root from any cwd.
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel, "add", "Hello", "--translation", "zh-CN=你好")
	if !strings.Contains(res.Stdout, `ai18n: added message DrFj "Hello" variable=EN_DrFj_hello`) {
		t.Fatalf("add with relative root/config = %s", res.Stdout)
	}
	if _, err := os.Stat(goPath); err != nil {
		t.Fatalf("generated Go missing under root: %v", err)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json")); len(got) != 1 || got["DrFj"] != "你好" {
		t.Fatalf("zh-CN under root = %v", got)
	}
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel, "status", "--json")
	status := cliStatusReport(t, res.Stdout)
	if status.Root != rootRel || status.Config != filepath.Join(rootRel, configRel) ||
		status.Manifest != filepath.Join(rootRel, "catalog", "manifest.json") ||
		status.Seed != "ai18n" || status.PrimaryLocale != "en-US" ||
		strings.Join(status.Locales, ",") != "en-US,zh-CN" || status.Messages != 1 ||
		status.MissingTotal != 0 || len(status.Violations) != 0 || !status.OK {
		t.Fatalf("relative root status JSON = %+v", status)
	}

	// add --file resolves relative to the current working directory.
	cliWriteFile(t, filepath.Join(work, "msg.txt"), "From working directory\n")
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel,
		"add", "--file", "msg.txt", "--translation", "zh-CN=来自当前目录")
	for _, want := range []string{`"From working directory"`, "ai18n: set zh-CN translation for "} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add --file relative cwd missing %q: %s", want, res.Stdout)
		}
	}
	if got := cliManifestTagFor(t, manifestPath, "From working directory"); got != "JF34" {
		t.Fatalf("relative cwd file message tag = %q, want JF34", got)
	}
	cliWriteFile(t, filepath.Join(root, "rootonly.txt"), "Only in project root\n")
	if _, err := os.Stat(filepath.Join(work, "rootonly.txt")); !os.IsNotExist(err) {
		t.Fatalf("work/rootonly.txt unexpectedly exists: %v", err)
	}
	res = cliRun(t, work, "", "--root", rootRel, "--config", configRel, "add", "--file", "rootonly.txt")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "rootonly.txt") || !strings.Contains(res.Stderr, "ai18n:") {
		t.Fatalf("add --file project-root-only code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 2 {
		t.Fatalf("failed add --file modified manifest: messages=%d", got)
	}

	// export path is relative to cwd, not root.
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel, "export", "table.csv")
	if res.Stdout != "ai18n: exported table table.csv rows=2 locales=en-US,zh-CN\n" || res.Stderr != "" {
		t.Fatalf("relative export stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	tablePath := filepath.Join(work, "table.csv")
	if _, err := os.Stat(tablePath); err != nil {
		t.Fatalf("export did not write cwd/table.csv: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "table.csv")); !os.IsNotExist(err) {
		t.Fatalf("export wrote table.csv under root: %v", err)
	}
	// Default export name is also relative to cwd.
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel, "export")
	if res.Stdout != "ai18n: exported table translations.csv rows=2 locales=en-US,zh-CN\n" || res.Stderr != "" {
		t.Fatalf("default relative export stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	if _, err := os.Stat(filepath.Join(work, "translations.csv")); err != nil {
		t.Fatalf("default export not in cwd: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "translations.csv")); !os.IsNotExist(err) {
		t.Fatalf("default export wrote under root: %v", err)
	}

	// Edit the cwd CSV and import it from cwd.
	tableFile, err := os.Open(tablePath)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(tableFile).ReadAll()
	tableFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(records); i++ {
		if records[i][2] == "Hello" {
			records[i][4] = "您好"
		}
	}
	outFile, err := os.Create(tablePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := csv.NewWriter(outFile).WriteAll(records); err != nil {
		outFile.Close()
		t.Fatal(err)
	}
	if err := outFile.Close(); err != nil {
		t.Fatal(err)
	}
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel, "import", "table.csv")
	if res.Stdout != "ai18n: imported table table.csv rows=2 changed=1 locales=en-US,zh-CN\n" || res.Stderr != "" {
		t.Fatalf("relative import stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json"))["DrFj"]; got != "您好" {
		t.Fatalf("relative import translation = %q, want 您好", got)
	}

	// import path is relative to cwd too; a file only under root is not found.
	cliWriteFile(t, filepath.Join(root, "onlyroot.csv"), "")
	if _, err := os.Stat(filepath.Join(work, "onlyroot.csv")); !os.IsNotExist(err) {
		t.Fatalf("work/onlyroot.csv unexpectedly exists: %v", err)
	}
	res = cliRun(t, work, "", "--root", rootRel, "--config", configRel, "import", "onlyroot.csv")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "onlyroot.csv") || !strings.Contains(res.Stderr, "ai18n:") {
		t.Fatalf("import project-root-only code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}

	// One-off and configured generate outputs resolve relative to root, not cwd.
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel,
		"generate", "--language", "python", "--out", "generated/messages.py")
	wantOneOffLine := "ai18n: generated python interface -> " + filepath.Join(rootRel, "generated", "messages.py") + "\n"
	if res.Stdout != wantOneOffLine || res.Stderr != "" {
		t.Fatalf("one-off generate stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantOneOffLine)
	}
	if _, err := os.Stat(filepath.Join(root, "generated", "messages.py")); err != nil {
		t.Fatalf("one-off output not under root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(work, "generated")); !os.IsNotExist(err) {
		t.Fatalf("one-off output created under cwd: %v", err)
	}
	cfg.Generate = []ai18n.CodegenTarget{{Language: "python", Output: "cfg/messages.py"}}
	cliSaveConfig(t, configPath, cfg)
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel, "generate")
	wantConfigured := "ai18n: generated go interface -> " + filepath.Join(rootRel, "catalog", "messages_gen.go") + "\n" +
		"ai18n: generated python interface -> " + filepath.Join(rootRel, "cfg", "messages.py") + "\n"
	if res.Stdout != wantConfigured || res.Stderr != "" {
		t.Fatalf("configured generate stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantConfigured)
	}
	if _, err := os.Stat(filepath.Join(root, "cfg", "messages.py")); err != nil {
		t.Fatalf("configured output not under root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(work, "cfg")); !os.IsNotExist(err) {
		t.Fatalf("configured output created under cwd: %v", err)
	}
	res = cliRunOK(t, work, "", "--root", rootRel, "--config", configRel, "check")
	if res.Stdout != "ai18n: ok locales=en-US,zh-CN messages=2 vars=2 usages=0 unused_entries=2\n" {
		t.Fatalf("relative paths final check = %q", res.Stdout)
	}
}

func TestCLIExportImportTSVAndErrors(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	localesDir := filepath.Join(root, "backend", "i18n", "locales")
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello, {name}",
		"--translation", "zh-CN=你好，{name}",
		"--translation", "ja-JP=こんにちは、{name}")
	cliRunOK(t, work, "", "--root", root, "add", "Hello World",
		"--translation", "zh-CN=你好世界")
	cliRunOK(t, work, "", "--root", root, "add", `Say "hi", {name}`,
		"--translation", `zh-CN=说"嗨"，{name}`,
		"--translation", "ja-JP=サヨナラ、{name}")
	for source, wantTag := range map[string]string{
		"Hello, {name}":    "DrFj",
		"Hello World":      "JF34",
		`Say "hi", {name}`: "JehP",
	} {
		if got := cliManifestTagFor(t, manifestPath, source); got != wantTag {
			t.Fatalf("tag for %q = %q, want %q", source, got, wantTag)
		}
	}

	// TSV export includes quotes, commas and empty cells faithfully.
	tsvPath := filepath.Join(root, "table.tsv")
	res := cliRunOK(t, work, "", "export", tsvPath, "--root", root)
	wantExport := fmt.Sprintf("ai18n: exported table %s rows=3 locales=en-US,ja-JP,zh-CN\n", tsvPath)
	if res.Stdout != wantExport || res.Stderr != "" {
		t.Fatalf("export TSV stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantExport)
	}
	tsvFile, err := os.Open(tsvPath)
	if err != nil {
		t.Fatal(err)
	}
	tsvReader := csv.NewReader(tsvFile)
	tsvReader.Comma = '\t'
	records, err := tsvReader.ReadAll()
	tsvFile.Close()
	if err != nil {
		t.Fatalf("parse exported TSV: %v", err)
	}
	if len(records) != 4 {
		t.Fatalf("exported TSV has %d records, want 4: %v", len(records), records)
	}
	if strings.Join(records[0], "\t") != "tag\tvariable\tsource\ten-US\tja-JP\tzh-CN" {
		t.Fatalf("unexpected TSV header: %v", records[0])
	}
	wantRows := []string{
		"DrFj\tEN_DrFj_hello_name\tHello, {name}\tHello, {name}\tこんにちは、{name}\t你好，{name}",
		"JF34\tEN_JF34_hello_world\tHello World\tHello World\t\t你好世界",
		"JehP\tEN_JehP_say_hi_name\tSay \"hi\", {name}\tSay \"hi\", {name}\tサヨナラ、{name}\t说\"嗨\"，{name}",
	}
	for i, want := range wantRows {
		if got := strings.Join(records[i+1], "\t"); got != want {
			t.Fatalf("TSV row %d = %q, want %q", i+1, got, want)
		}
	}

	// Edit the TSV: fill Hello ja-JP and add ignored locale/unknown columns.
	records[0] = append(records[0], "note", "de-DE")
	for i := 1; i < len(records); i++ {
		if records[i][2] == "Hello World" {
			records[i][4] = "こんにちは世界"
		}
		records[i] = append(records[i], "ok", "Hallo")
	}
	outFile, err := os.Create(tsvPath)
	if err != nil {
		t.Fatal(err)
	}
	tw := csv.NewWriter(outFile)
	tw.Comma = '\t'
	if err := tw.WriteAll(records); err != nil {
		outFile.Close()
		t.Fatal(err)
	}
	outFile.Close()

	res = cliRunOK(t, work, "", "import", tsvPath, "--root", root)
	wantImport := fmt.Sprintf("ai18n: imported table %s rows=3 changed=1 locales=en-US,ja-JP,zh-CN ignored_columns=de-DE,note\n", tsvPath)
	if res.Stdout != wantImport || res.Stderr != "" {
		t.Fatalf("import TSV stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantImport)
	}
	ja := cliReadJSONMap(t, filepath.Join(localesDir, "ja-JP.json"))
	if len(ja) != 3 || ja["DrFj"] != "こんにちは、{name}" || ja["JF34"] != "こんにちは世界" || ja["JehP"] != "サヨナラ、{name}" {
		t.Fatalf("ja-JP after TSV import = %v", ja)
	}
	if got := cliReadJSONMap(t, filepath.Join(localesDir, "zh-CN.json")); len(got) != 3 ||
		got["DrFj"] != "你好，{name}" || got["JF34"] != "你好世界" || got["JehP"] != `说"嗨"，{name}` {
		t.Fatalf("zh-CN changed unexpectedly by TSV import: %v", got)
	}
	res = cliRunOK(t, work, "", "import", tsvPath, "--root", root)
	wantReimport := fmt.Sprintf("ai18n: imported table %s rows=3 changed=0 locales=en-US,ja-JP,zh-CN ignored_columns=de-DE,note\n", tsvPath)
	if res.Stdout != wantReimport {
		t.Fatalf("TSV re-import stdout=%q, want %q", res.Stdout, wantReimport)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if res.Stdout != "ai18n: ok locales=en-US,ja-JP,zh-CN messages=3 vars=3 usages=0 unused_entries=3\n" {
		t.Fatalf("check after TSV import = %q", res.Stdout)
	}

	// Import error cases leave the catalog untouched.
	writeTable := func(name string, rows [][]string) string {
		t.Helper()
		path := filepath.Join(root, name)
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := csv.NewWriter(file).WriteAll(rows); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	emptyPath := filepath.Join(root, "empty.csv")
	cliWriteFile(t, emptyPath, "")
	badTables := []struct {
		name string
		path string
		want string
	}{
		{"empty", emptyPath, "table is empty"},
		{"missing tag column", writeTable("no-tag.csv", [][]string{{"source", "zh-CN"}, {"Hello, {name}", "你好"}}), "table header must contain a tag column"},
		{"no locale columns", writeTable("no-locale.csv", [][]string{{"tag", "source"}, {"DrFj", "Hello, {name}"}}), "table has no matching locale columns"},
		{"unknown tag", writeTable("unknown-tag.csv", [][]string{{"tag", "zh-CN"}, {"ZZZZ", "x"}}), `line 2: unknown message tag "ZZZZ"`},
		{"duplicate tag", writeTable("dup-tag.csv", [][]string{{"tag", "zh-CN"}, {"DrFj", "a {name}"}, {"DrFj", "b {name}"}}), `line 3: duplicate message tag "DrFj"`},
		{"source mismatch", writeTable("source-mismatch.csv", [][]string{{"tag", "source", "zh-CN"}, {"DrFj", "Wrong", "你好"}}), "line 2: source column does not match canonical source for tag DrFj"},
		{"invalid translation", writeTable("bad-translation.csv", [][]string{{"tag", "zh-CN"}, {"DrFj", "你好 %s"}}), "line 2: zh-CN tag DrFj: fmt verb count mismatch"},
		{"duplicate locale column", writeTable("dup-locale.csv", [][]string{{"tag", "zh-CN", "zh-CN"}, {"DrFj", "a", "b"}}), `duplicate locale column "zh-CN"`},
		{"duplicate tag column", writeTable("dup-tagcol.csv", [][]string{{"tag", "tag", "zh-CN"}, {"DrFj", "DrFj", "a"}}), "duplicate tag column"},
		{"duplicate source column", writeTable("dup-sourcecol.csv", [][]string{{"tag", "source", "source", "zh-CN"}, {"DrFj", "x", "y", "a"}}), "duplicate source column"},
	}
	zhBefore, err := os.ReadFile(filepath.Join(localesDir, "zh-CN.json"))
	if err != nil {
		t.Fatal(err)
	}
	jaBefore, err := os.ReadFile(filepath.Join(localesDir, "ja-JP.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range badTables {
		res = cliRun(t, work, "", "--root", root, "import", tc.path)
		if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, tc.want) {
			t.Fatalf("%s import code=%d stdout=%q stderr=%q, want %q", tc.name, res.Code, res.Stdout, res.Stderr, tc.want)
		}
	}
	missingTable := filepath.Join(work, "missing.csv")
	res = cliRun(t, work, "", "--root", root, "import", missingTable)
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "missing.csv") {
		t.Fatalf("missing import code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	zhAfter, err := os.ReadFile(filepath.Join(localesDir, "zh-CN.json"))
	if err != nil {
		t.Fatal(err)
	}
	jaAfter, err := os.ReadFile(filepath.Join(localesDir, "ja-JP.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(zhAfter) != string(zhBefore) || string(jaAfter) != string(jaBefore) {
		t.Fatalf("failed imports modified locale files:\nzh before=%s\nafter=%s\nja before=%s\nafter=%s", zhBefore, zhAfter, jaBefore, jaAfter)
	}

	// Export failure (missing parent directory) is a runtime error.
	badExport := filepath.Join(root, "no-such-dir", "table.csv")
	res = cliRun(t, work, "", "--root", root, "export", badExport)
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "ai18n:") || !strings.Contains(res.Stderr, "table.csv") {
		t.Fatalf("export failure code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
}

func TestCLIStatusAndCompletion(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	configPath := filepath.Join(root, ai18n.ConfigFile)
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好")

	res := cliRunOK(t, work, "", "--root", root, "status")
	wantStatus := fmt.Sprintf("ai18n: status messages=1 locales=2 missing=0 violations=0\n  manifest=%s seed=ai18n profile=basic primary=en-US\n  locales=en-US,zh-CN\n  missing: none\n  check: ok\n", manifestPath)
	if res.Stdout != wantStatus || res.Stderr != "" {
		t.Fatalf("status stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantStatus)
	}
	res = cliRunOK(t, work, "", "--root", root, "status", "--json")
	status := cliStatusReport(t, res.Stdout)
	if status.Root != root || status.Config != configPath || status.Manifest != manifestPath ||
		status.Seed != "ai18n" || status.PrimaryLocale != "en-US" ||
		strings.Join(status.Locales, ",") != "en-US,zh-CN" || status.Messages != 1 ||
		len(status.Missing) != 0 || status.MissingTotal != 0 || len(status.Violations) != 0 || !status.OK {
		t.Fatalf("status --json = %+v", status)
	}
	for _, want := range []string{
		`"root": `, `"config": `, `"manifest": `, `"seed": "ai18n"`, `"primary_locale": "en-US"`,
		`"messages": 1`, `"missing": {}`, `"missing_total": 0`, `"violations": []`, `"ok": true`,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("status --json missing %q:\n%s", want, res.Stdout)
		}
	}

	// New empty locales appear as per-locale missing counts; status stays
	// informational and exits 0 while check exits 1.
	cliRunOK(t, work, "", "--root", root, "new-locale", "fr-FR")
	cliRunOK(t, work, "", "--root", root, "new-locale", "ja-JP")
	res = cliRunOK(t, work, "", "--root", root, "status")
	wantViolatingStatus := fmt.Sprintf("ai18n: status messages=1 locales=4 missing=2 violations=2\n  manifest=%s seed=ai18n profile=basic primary=en-US\n  locales=en-US,fr-FR,ja-JP,zh-CN\n  missing: fr-FR=1 ja-JP=1\n  check: 2 violation(s); run 'ain check'\n", manifestPath)
	if res.Stdout != wantViolatingStatus || res.Stderr != "" {
		t.Fatalf("violating status stdout=%q stderr=%q, want %q", res.Stdout, res.Stderr, wantViolatingStatus)
	}
	res = cliRun(t, work, "", "--root", root, "status", "--json")
	if res.Code != 0 || res.Stderr != "" {
		t.Fatalf("status --json with violations code=%d stderr=%q", res.Code, res.Stderr)
	}
	status = cliStatusReport(t, res.Stdout)
	if status.Root != root || status.Config != configPath || status.Seed != "ai18n" || status.PrimaryLocale != "en-US" ||
		strings.Join(status.Locales, ",") != "en-US,fr-FR,ja-JP,zh-CN" || status.Messages != 1 ||
		len(status.Missing) != 2 || status.Missing["fr-FR"] != 1 || status.Missing["ja-JP"] != 1 ||
		status.MissingTotal != 2 || len(status.Violations) != 2 || status.OK {
		t.Fatalf("violating status --json = %+v", status)
	}
	if !strings.Contains(status.Violations[0], `locale fr-FR tag DrFj: empty translation`) ||
		!strings.Contains(status.Violations[1], `locale ja-JP tag DrFj: empty translation`) {
		t.Fatalf("unexpected status violations: %v", status.Violations)
	}
	if res = cliRun(t, work, "", "--root", root, "check"); res.Code != 1 {
		t.Fatalf("check with violations code=%d, want 1", res.Code)
	}

	res = cliRun(t, work, "", "--root", root, "status", "extra")
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "status does not take positional arguments") ||
		!strings.Contains(res.Stderr, "Usage: ai18n status") {
		t.Fatalf("status extra arg code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRunOK(t, work, "", "help", "status")
	if !strings.Contains(res.Stdout, "--json") || !strings.Contains(res.Stdout, "informational") ||
		!strings.Contains(res.Stdout, "exits 0 even when check violations exist") {
		t.Fatalf("help status incomplete: %s", res.Stdout)
	}

	commandNames := []string{
		"init", "new-locale", "add", "set", "search", "update", "check", "generate",
		"missing", "status", "convert", "export", "import", "agent-read", "completion", "version", "help",
	}
	shellMarkers := map[string][]string{
		"bash":       {"# bash completion for ain", "complete -F _ain_completions ain"},
		"zsh":        {"#compdef ain", "_ain"},
		"fish":       {"# fish completion for ain", "complete -c ain"},
		"powershell": {"# PowerShell completion for ain", "Register-ArgumentCompleter"},
	}
	scripts := map[string]string{}
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		res = cliRunOK(t, t.TempDir(), "", "completion", shell)
		if res.Stderr != "" || !strings.Contains(res.Stdout, "ain") {
			t.Fatalf("completion %s stdout=%q stderr=%q", shell, res.Stdout, res.Stderr)
		}
		for _, want := range append([]string{"status", "completion"}, shellMarkers[shell]...) {
			if !strings.Contains(res.Stdout, want) {
				t.Fatalf("completion %s missing %q:\n%s", shell, want, res.Stdout)
			}
		}
		for _, cmd := range commandNames {
			if !strings.Contains(res.Stdout, cmd) {
				t.Fatalf("completion %s missing command %q:\n%s", shell, cmd, res.Stdout)
			}
		}
		scripts[shell] = res.Stdout
	}
	res = cliRunOK(t, t.TempDir(), "", "completion", "PowerShell")
	if res.Stdout != scripts["powershell"] {
		t.Fatalf("completion shell matching should be case-insensitive")
	}

	res = cliRun(t, t.TempDir(), "", "completion", "csh")
	wantUnsupported := `ai18n: unsupported shell "csh" (supported: bash, zsh, fish, powershell)`
	if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, wantUnsupported) ||
		!strings.Contains(res.Stderr, "Usage: ai18n completion") {
		t.Fatalf("completion unsupported code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	for _, args := range [][]string{
		{"completion"},
		{"completion", "bash", "extra"},
		{"completion", ""},
	} {
		res = cliRun(t, t.TempDir(), "", args...)
		if res.Code != 2 || res.Stdout != "" ||
			!strings.Contains(res.Stderr, "completion requires exactly one shell: bash, zsh, fish or powershell") {
			t.Fatalf("%v code=%d stdout=%q stderr=%q", args, res.Code, res.Stdout, res.Stderr)
		}
	}
	res = cliRunOK(t, work, "", "help", "completion")
	if !strings.Contains(res.Stdout, "bash|zsh|fish|powershell") {
		t.Fatalf("help completion incomplete: %s", res.Stdout)
	}
}

func TestCLIGlobalFlagsHelpAndExitCodes(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	commands := []string{
		"init", "new-locale", "add", "set", "search", "update", "check", "generate",
		"missing", "status", "convert", "export", "import", "agent-read", "completion", "version", "help",
	}

	// Root help is available through help, --help and -h, with or without --root.
	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}, {"--root", root, "--help"}} {
		res := cliRunOK(t, work, "", args...)
		if res.Stderr != "" {
			t.Fatalf("%v stderr = %q, want empty", args, res.Stderr)
		}
		for _, want := range []string{
			"ai18n <command> [flags] [args]", "Commands:", "Global flags:",
			"--root", "--config", "-h, --help", `Run "ain help <command>" for command details.`,
		} {
			if !strings.Contains(res.Stdout, want) {
				t.Fatalf("%v root help missing %q:\n%s", args, want, res.Stdout)
			}
		}
		for _, cmd := range commands {
			if !strings.Contains(res.Stdout, "\n  "+cmd+" ") {
				t.Fatalf("%v root help missing command %q:\n%s", args, cmd, res.Stdout)
			}
		}
		if strings.Contains(res.Stdout, "--zh") {
			t.Fatalf("%v root help exposes --zh", args)
		}
	}

	// Every command documents itself via help <cmd>, --help <cmd>, -h <cmd>,
	// <cmd> --help and <cmd> -h.
	for _, cmd := range commands {
		argSets := [][]string{
			{"help", cmd},
			{"--help", cmd},
			{"-h", cmd},
			{cmd, "--help"},
			{cmd, "-h"},
		}
		for _, args := range argSets {
			res := cliRunOK(t, work, "", args...)
			if res.Stderr != "" {
				t.Fatalf("%v stderr = %q, want empty", args, res.Stderr)
			}
			for _, want := range []string{"Usage: ai18n " + cmd, "Global flags:"} {
				if !strings.Contains(res.Stdout, want) {
					t.Fatalf("%v help missing %q:\n%s", args, want, res.Stdout)
				}
			}
		}
	}

	specificHelp := map[string][]string{
		"init":       {"--source-locale", "--seed", "--random-seed", "--go-output", "resets all tags"},
		"new-locale": {"BCP-47", "scaffolded with every manifest tag"},
		"add":        {"--translation", "--file", "--stdin", "--interactive", "--no-prompt", `source argument of "-"`},
		"set":        {"--source", "--text", "--tag", "new-locale"},
		"search":     {"--locale", "--json", "tag/UNID"},
		"update":     {"Refresh manifest usage locations", "regenerate"},
		"check":      {"--json", "Exits 1"},
		"generate":   {"--language", "--out", "--output", "--package", "--namespace", "--class", "Aliases: js, ts, cs, c#, rb, kt"},
		"locations":  {"key:<semantic-key>", "semantic"},
		"missing":    {"--json", "locale<TAB>tag<TAB>source"},
		"status":     {"--json", "informational", "exits 0 even when check violations exist"},
		"export":     {"translations.csv", ".tsv"},
		"import":     {"CSV or TSV", `produced by "ain export"`},
		"agent-read": {"agent_read", "--list", "--json", "python-standard", "js-standard", "quickstart", "Global flags:"},
		"completion": {"bash|zsh|fish|powershell"},
		"version":    {"Print the version"},
		"help":       {"Show general help"},
	}
	for cmd, wants := range specificHelp {
		res := cliRunOK(t, work, "", "help", cmd)
		for _, want := range wants {
			if !strings.Contains(res.Stdout, want) {
				t.Fatalf("help %s missing %q:\n%s", cmd, want, res.Stdout)
			}
		}
		if cmd == "add" && strings.Contains(res.Stdout, "--zh") {
			t.Fatalf("help add exposes --zh:\n%s", res.Stdout)
		}
	}

	// Version output, both command and global flag.
	wantVersion := "ai18n " + cliTestVersion + "\n"
	for _, args := range [][]string{{"version"}, {"--version"}} {
		res := cliRunOK(t, work, "", args...)
		if res.Stdout != wantVersion || res.Stderr != "" {
			t.Fatalf("%v stdout=%q stderr=%q, want %q", args, res.Stdout, res.Stderr, wantVersion)
		}
	}

	// Global flags and interspersed command flags on a working project.
	root2 := t.TempDir()
	cliInitProject(t, root2)
	res := cliRunOK(t, work, "", "add", "Hello", "--translation", "zh-CN=你好", "--root", root2)
	if !strings.Contains(res.Stdout, `ai18n: added message DrFj "Hello"`) {
		t.Fatalf("interspersed add output = %s", res.Stdout)
	}
	for _, args := range [][]string{
		{"--root", root2, "check"},
		{"check", "--root", root2},
		{"--root=" + root2, "check"},
		{"check", "--root=" + root2},
		{"check", "--json", "--root", root2},
		{"--root", root2, "check", "--json"},
	} {
		res = cliRunOK(t, work, "", args...)
		if res.Stderr != "" {
			t.Fatalf("%v stderr = %q", args, res.Stderr)
		}
	}

	// Bare and unknown invocations.
	shortUsage := "usage: ai18n <command> [flags] [args]\ncommands: init, new-locale, add, set, search, update, check, generate, missing, scan, locations, watch, status, doctor, migrate, convert, set-source-locale, remove, edit-source, merge, export, import, agent-read, completion, version, help\n"
	res = cliRun(t, work, "")
	if res.Code != 2 || res.Stdout != "" || res.Stderr != shortUsage {
		t.Fatalf("bare invocation code=%d stdout=%q stderr=%q, want %q", res.Code, res.Stdout, res.Stderr, shortUsage)
	}
	res = cliRun(t, work, "", "--root", root)
	if res.Code != 2 || res.Stdout != "" || res.Stderr != shortUsage {
		t.Fatalf("flags without command code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "bogus")
	if res.Code != 2 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, `ai18n: unknown command "bogus"`) ||
		!strings.Contains(res.Stderr, shortUsage) {
		t.Fatalf("unknown command code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--bogus", "check")
	if res.Code != 2 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, "ai18n: flag provided but not defined: -bogus") ||
		!strings.Contains(res.Stderr, shortUsage) {
		t.Fatalf("unknown leading flag code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root")
	if res.Code != 2 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, "ai18n: flag needs an argument: --root") ||
		!strings.Contains(res.Stderr, shortUsage) {
		t.Fatalf("missing --root value code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--config")
	if res.Code != 2 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, "ai18n: flag needs an argument: --config") ||
		!strings.Contains(res.Stderr, shortUsage) {
		t.Fatalf("missing --config value code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--help", "bogus")
	if res.Code != 2 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, `ai18n: unknown command "bogus"`) ||
		!strings.Contains(res.Stderr, shortUsage) {
		t.Fatalf("--help bogus code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "help", "bogus")
	if res.Code != 2 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, `ai18n: unknown command "bogus"`) ||
		!strings.Contains(res.Stderr, "Commands:") {
		t.Fatalf("help bogus code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "help", "add", "extra")
	if res.Code != 2 || res.Stdout != "" ||
		!strings.Contains(res.Stderr, "ai18n: help accepts at most one command") ||
		!strings.Contains(res.Stderr, "Usage: ai18n help") {
		t.Fatalf("help extra code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}

	// Command-specific usage errors always exit 2 with empty stdout.
	usageCases := []struct {
		name string
		args []string
		want string
	}{
		{"init positional", []string{"--root", root, "init", "--source-locale", "en-US", "extra"}, "init does not take positional arguments"},
		{"init missing locale", []string{"--root", root, "init"}, "--source-locale is required for init"},
		{"new-locale extra", []string{"--root", root, "new-locale", "ja-JP", "extra"}, "new-locale requires exactly one locale argument"},
		{"add two positionals", []string{"--root", root, "add", "a", "b"}, "add accepts at most one source message argument"},
		{"add no input", []string{"--root", root, "add"}, "provide exactly one of: source argument, --file, --stdin, or --interactive"},
		{"add conflicting inputs", []string{"--root", root, "add", "Hello", "--file", "x", "--stdin"}, "provide exactly one of:"},
		{"add dash and stdin", []string{"--root", root, "add", "-", "--stdin"}, "provide exactly one of:"},
		{"add file missing value", []string{"--root", root, "add", "--file"}, "flag needs an argument: -file"},
		{"add unknown flag", []string{"--root", root, "add", "Hello", "--zh", "你好"}, "flag provided but not defined: -zh"},
		{"set missing source", []string{"--root", root, "set", "zh-CN", "--text", "x"}, "usage: ai18n set <locale> --source <text> --text <text>"},
		{"set missing text", []string{"--root", root, "set", "zh-CN", "--source", "Hello"}, "usage: ai18n set <locale> --source <text> --text <text>"},
		{"set missing locale", []string{"--root", root, "set", "--source", "Hello", "--text", "hi"}, "usage: ai18n set <locale> --source <text> --text <text>"},
		{"set extra positional", []string{"--root", root, "set", "zh-CN", "extra", "--source", "Hello", "--text", "hi"}, "usage: ai18n set <locale> --source <text> --text <text>"},
		{"update positional", []string{"--root", root, "update", "extra"}, "update does not take positional arguments"},
		{"check positional", []string{"--root", root, "check", "extra"}, "check does not take positional arguments"},
		{"check unknown flag", []string{"--root", root, "check", "--bogus"}, "flag provided but not defined: -bogus"},
		{"generate missing out", []string{"--root", root, "generate", "--language", "react"}, "--out is required with --language"},
		{"generate empty out", []string{"--root", root, "generate", "--language", "react", "--out", ""}, "--out is required with --language"},
		{"generate positional", []string{"--root", root, "generate", "extra"}, "generate does not take positional arguments"},
		{"generate out missing value", []string{"--root", root, "generate", "--language", "react", "--out"}, "flag needs an argument: -out"},
		{"missing positional", []string{"--root", root, "missing", "extra"}, "missing does not take positional arguments"},
		{"export two paths", []string{"--root", root, "export", "a.csv", "b.csv"}, "export accepts at most one output path"},
		{"import missing path", []string{"--root", root, "import"}, "import requires exactly one table path"},
		{"import two paths", []string{"--root", root, "import", "a", "b"}, "import requires exactly one table path"},
		{"import blank path", []string{"--root", root, "import", ""}, "import requires exactly one table path"},
		{"status positional", []string{"--root", root, "status", "extra"}, "status does not take positional arguments"},
		{"version positional", []string{"version", "extra"}, "version does not take positional arguments"},
		{"completion missing", []string{"completion"}, "completion requires exactly one shell"},
		{"completion extra", []string{"completion", "bash", "extra"}, "completion requires exactly one shell"},
		{"completion empty", []string{"completion", ""}, "completion requires exactly one shell"},
		{"completion unsupported", []string{"completion", "csh"}, `unsupported shell "csh" (supported: bash, zsh, fish, powershell)`},
	}
	for _, tc := range usageCases {
		res = cliRun(t, work, "", tc.args...)
		if res.Code != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, tc.want) {
			t.Fatalf("%s code=%d stdout=%q stderr=%q, want exit 2 containing %q", tc.name, res.Code, res.Stdout, res.Stderr, tc.want)
		}
	}
}

func TestCLIInvalidCatalogFiles(t *testing.T) {
	work := t.TempDir()

	// Commands against an empty project fail with exit 1 and do not create files.
	empty := t.TempDir()
	emptyCommands := [][]string{
		{"--root", empty, "check"},
		{"--root", empty, "check", "--json"},
		{"--root", empty, "missing"},
		{"--root", empty, "missing", "--json"},
		{"--root", empty, "status"},
		{"--root", empty, "status", "--json"},
		{"--root", empty, "add", "Hello"},
		{"--root", empty, "set", "zh-CN", "--source", "Hello", "--text", "你好"},
		{"--root", empty, "update"},
		{"--root", empty, "new-locale", "ja-JP"},
		{"--root", empty, "export", "table.csv"},
		{"--root", empty, "import", "table.csv"},
		{"--root", empty, "generate"},
		{"--root", empty, "generate", "--language", "python", "--out", "out.py"},
	}
	for _, args := range emptyCommands {
		res := cliRun(t, work, "", args...)
		if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "ai18n:") {
			t.Fatalf("empty project %v code=%d stdout=%q stderr=%q", args, res.Code, res.Stdout, res.Stderr)
		}
	}
	entries, err := os.ReadDir(empty)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("commands against empty project created files: %v", entries)
	}
	if _, err := os.Stat(filepath.Join(work, "table.csv")); !os.IsNotExist(err) {
		t.Fatalf("failed export created table.csv in cwd: %v", err)
	}
	if _, err := os.Stat(filepath.Join(work, "out.py")); !os.IsNotExist(err) {
		t.Fatalf("failed generate created out.py in cwd: %v", err)
	}

	// Corrupt manifest JSON is reported cleanly by every catalog command.
	root := t.TempDir()
	cliInitProject(t, root)
	cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	cliWriteFile(t, manifestPath, "{")
	corruptManifestCommands := [][]string{
		{"--root", root, "check"},
		{"--root", root, "check", "--json"},
		{"--root", root, "missing"},
		{"--root", root, "missing", "--json"},
		{"--root", root, "status"},
		{"--root", root, "status", "--json"},
		{"--root", root, "add", "Next"},
		{"--root", root, "set", "zh-CN", "--source", "Hello", "--text", "您好"},
		{"--root", root, "update"},
		{"--root", root, "new-locale", "ja-JP"},
		{"--root", root, "export", "table.csv"},
		{"--root", root, "import", "table.csv"},
		{"--root", root, "generate"},
		{"--root", root, "generate", "--language", "python", "--out", "out.py"},
	}
	for _, args := range corruptManifestCommands {
		res := cliRun(t, work, "", args...)
		if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "ai18n:") || !strings.Contains(res.Stderr, "invalid manifest") {
			t.Fatalf("corrupt manifest %v code=%d stdout=%q stderr=%q", args, res.Code, res.Stdout, res.Stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "backend", "i18n", "locales", "ja-JP.json")); !os.IsNotExist(err) {
		t.Fatalf("corrupt manifest new-locale created ja-JP.json: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "out.py")); !os.IsNotExist(err) {
		t.Fatalf("corrupt manifest generate created out.py: %v", err)
	}

	// Corrupt locale JSON is reported by commands that read locale files.
	root2 := t.TempDir()
	cliInitProject(t, root2)
	cliRunOK(t, work, "", "--root", root2, "add", "Hello", "--translation", "zh-CN=你好")
	cliWriteFile(t, filepath.Join(root2, "backend", "i18n", "locales", "zh-CN.json"), "{")
	for _, args := range [][]string{
		{"--root", root2, "check"},
		{"--root", root2, "check", "--json"},
		{"--root", root2, "missing"},
		{"--root", root2, "status"},
		{"--root", root2, "export", "table.csv"},
	} {
		res := cliRun(t, work, "", args...)
		if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "ai18n:") ||
			!strings.Contains(res.Stderr, "invalid locale file zh-CN.json") {
			t.Fatalf("corrupt locale %v code=%d stdout=%q stderr=%q", args, res.Code, res.Stdout, res.Stderr)
		}
	}
}

func TestCliTableOutputConfigDefaultAndOverride(t *testing.T) {
	root := t.TempDir()
	cliInitProject(t, root)
	cliRunOK(t, t.TempDir(), "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好")

	configPath := filepath.Join(root, ai18n.ConfigFile)
	cfg, err := ai18n.LoadConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	tablePath := filepath.Join(root, "custom-table.tsv")
	cfg.TableOutput = tablePath
	if err := ai18n.SaveConfig(configPath, cfg); err != nil {
		t.Fatal(err)
	}
	res := cliRunOK(t, root, "", "export")
	if !strings.Contains(res.Stdout, "exported table "+tablePath) {
		t.Fatalf("export with table_output output = %q", res.Stdout)
	}
	raw, err := os.ReadFile(tablePath)
	if err != nil {
		t.Fatalf("configured table_output was not written: %v", err)
	}
	if !strings.Contains(string(raw), "DrFj") || !strings.Contains(string(raw), "\t") {
		t.Fatalf("exported TSV missing expected content:\n%s", raw)
	}
	override := filepath.Join(root, "override.csv")
	res = cliRunOK(t, root, "", "export", override)
	if !strings.Contains(res.Stdout, "exported table "+override) {
		t.Fatalf("export positional override output = %q", res.Stdout)
	}
	raw, err = os.ReadFile(override)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), ",") || !strings.Contains(string(raw), "DrFj") {
		t.Fatalf("override CSV missing expected content:\n%s", raw)
	}
}

func TestCLIScanLocationsSQLiteAndStrictMode(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--locations-db", "custom/idx.sqlite")
	res := cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好")
	if !strings.Contains(res.Stdout, "variable=EN_DrFj_hello") {
		t.Fatalf("add output: %q", res.Stdout)
	}
	cliWriteFile(t, filepath.Join(root, "backend", "server", "handler.go"), "package server\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.EN_DrFj_hello\n")
	cliWriteFile(t, filepath.Join(root, "src", "App.tsx"), "export function App() {\n  return <button>Submit</button>;\n}\n")
	cliRunOK(t, work, "", "--root", root, "update")
	if _, err := os.Stat(filepath.Join(root, "custom", "idx.sqlite")); err != nil {
		t.Fatalf("custom sqlite index missing: %v", err)
	}

	res = cliRunOK(t, work, "", "--root", root, "locations", "--tag", "DrFj", "--json")
	var rows []struct {
		Tag       string `json:"tag"`
		Variable  string `json:"variable"`
		Source    string `json:"source"`
		File      string `json:"file"`
		Line      int    `json:"line"`
		StartByte int    `json:"start_byte"`
		EndByte   int    `json:"end_byte"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &rows); err != nil {
		t.Fatalf("locations json: %v\n%s", err, res.Stdout)
	}
	if len(rows) != 1 || rows[0].File != "backend/server/handler.go" || rows[0].Line != 5 || rows[0].Variable != "EN_DrFj_hello" {
		t.Fatalf("unexpected locations rows: %+v", rows)
	}
	handlerBytes, err := os.ReadFile(filepath.Join(root, "backend", "server", "handler.go"))
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].StartByte <= 0 || rows[0].EndByte <= rows[0].StartByte || rows[0].EndByte > len(handlerBytes) ||
		string(handlerBytes[rows[0].StartByte:rows[0].EndByte]) != "i18n.EN_DrFj_hello" {
		t.Fatalf("unexpected byte range %d-%d (%q)", rows[0].StartByte, rows[0].EndByte, handlerBytes[rows[0].StartByte:rows[0].EndByte])
	}
	res = cliRunOK(t, work, "", "--root", root, "locations", "--source", "Hell")
	wantText := fmt.Sprintf("backend/server/handler.go:5\t%d-%d\tDrFj\tEN_DrFj_hello\tHello\n", rows[0].StartByte, rows[0].EndByte)
	if res.Stdout != wantText {
		t.Fatalf("locations text output = %q, want %q", res.Stdout, wantText)
	}
	if !strings.Contains(res.Stderr, "1 location(s)") {
		t.Fatalf("locations summary stderr: %q", res.Stderr)
	}

	// Scanner: warning exits 0, --strict fails on warnings.
	res = cliRun(t, work, "", "--root", root, "scan")
	if res.Code != 0 || !strings.Contains(res.Stdout, "ai18n: scan files=2 errors=0 warnings=1 ignored=0") || !strings.Contains(res.Stdout, `"Submit"`) {
		t.Fatalf("scan warning code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "scan", "--strict")
	if res.Code != 1 {
		t.Fatalf("scan --strict warning code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "scan", "--json")
	var scanReport struct {
		Files  int `json:"files"`
		Errors []struct {
			File string `json:"file"`
			Line int    `json:"line"`
			Kind string `json:"kind"`
			Text string `json:"text"`
		} `json:"errors"`
		Warnings []struct {
			File string `json:"file"`
			Line int    `json:"line"`
			Kind string `json:"kind"`
			Text string `json:"text"`
		} `json:"warnings"`
		Ignored int `json:"ignored"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &scanReport); err != nil {
		t.Fatalf("scan json: %v\n%s", err, res.Stdout)
	}
	if scanReport.Files != 2 || len(scanReport.Warnings) != 1 || scanReport.Warnings[0].Kind != "jsx_text" || scanReport.Warnings[0].File != "src/App.tsx" {
		t.Fatalf("unexpected scan report: %+v", scanReport)
	}

	// Definite raw literal is an error -> exit 1.
	rawPath := filepath.Join(root, "internal", "server", "raw.go")
	cliWriteFile(t, rawPath, "package server\n\nimport \"example.com/app/backend/i18n\"\n\nvar _ = i18n.M(\"literal\")\n")
	res = cliRun(t, work, "", "--root", root, "scan")
	if res.Code != 1 || !strings.Contains(res.Stdout, "errors=1") || !strings.Contains(res.Stdout, "internal/server/raw.go:5: error:") {
		t.Fatalf("scan raw literal code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	if err := os.Remove(rawPath); err != nil {
		t.Fatal(err)
	}

	// Inline ai18n-ignore makes the strict scan clean.
	cliWriteFile(t, filepath.Join(root, "src", "App.tsx"), "export function App() {\n  // ai18n-ignore\n  return <button>Submit</button>;\n}\n")
	res = cliRun(t, work, "", "--root", root, "scan", "--strict")
	if res.Code != 0 || !strings.Contains(res.Stdout, "warnings=0") {
		t.Fatalf("ignored scan code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
}

func TestCLIAddendumErgonomics(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US")
	cliRunOK(t, work, "", "--root", root, "new-locale", "zh-CN")

	// Exact addendum reproducer: literal percent UI copy.
	cliRunOK(t, work, "", "--root", root, "add", "Percent 100% complete", "--no-prompt")
	res := cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--source", "Percent 100% complete", "--text", "完成 100%")
	if !strings.Contains(res.Stdout, "ai18n: set zh-CN translation") {
		t.Fatalf("set percent output = %q", res.Stdout)
	}

	// Padded positional source is preserved verbatim.
	cliRunOK(t, work, "", "--root", root, "add", "--no-prompt", "  padded source  ")
	doc := cliReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	foundPadded := false
	for _, msg := range doc.Messages {
		if msg.Source == "  padded source  " {
			foundPadded = true
		}
	}
	if !foundPadded {
		t.Fatalf("padded source trimmed in manifest: %+v", doc.Messages)
	}

	// Stale set hint is replaced with a runnable ain add command.
	res = cliRun(t, work, "", "--root", root, "set", "zh-CN", "--source", "Missing source", "--text", "x")
	if res.Code != 1 || !strings.Contains(res.Stderr, `ain add "Missing source"`) || strings.Contains(res.Stderr, "-add") {
		t.Fatalf("missing-source hint code=%d stderr=%q", res.Code, res.Stderr)
	}

	// Strict placeholder order error explains the placeholder_order option.
	res = cliRun(t, work, "", "--root", root, "add", "{month}/{day}/{year}", "--translation", "zh-CN={year}-{month}-{day}", "--no-prompt")
	if res.Code != 1 || !strings.Contains(res.Stderr, "placeholder_order: any") {
		t.Fatalf("placeholder order hint code=%d stderr=%q", res.Code, res.Stderr)
	}
}

func TestCLIWatchOnceAndIntervalBounds(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	res := cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--watch-interval", "2s")
	if !strings.Contains(res.Stdout, "initialized") {
		t.Fatalf("init output: %q", res.Stdout)
	}
	cfg, err := ai18n.LoadConfig(filepath.Join(root, ai18n.ConfigFile))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WatchInterval != "2s" {
		t.Fatalf("watch_interval config = %q, want 2s", cfg.WatchInterval)
	}
	cliRunOK(t, work, "", "--root", root, "add", "Hello", "--translation", "zh-CN=你好")
	res = cliRunOK(t, work, "", "--root", root, "watch", "--once")
	if !strings.Contains(res.Stdout, "ai18n: updated manifest messages=1 usages=0 vars=1") {
		t.Fatalf("watch --once output: %q", res.Stdout)
	}
	bad := cliRun(t, work, "", "--root", root, "watch", "--once", "--interval", "1ms")
	if bad.Code != 2 || !strings.Contains(bad.Stderr, "--interval must be a duration in 100ms..24h") {
		t.Fatalf("watch short interval code=%d stderr=%s", bad.Code, bad.Stderr)
	}
	badInit := cliRun(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--watch-interval", "1ms")
	if badInit.Code != 2 || !strings.Contains(badInit.Stderr, "--watch-interval must be a duration") {
		t.Fatalf("init short watch interval code=%d stderr=%s", badInit.Code, badInit.Stderr)
	}
	// Config validation rejects out-of-range watch_interval.
	cfgPath := filepath.Join(root, ai18n.ConfigFile)
	cfg.WatchInterval = "25h"
	if err := ai18n.SaveConfig(cfgPath, cfg); err == nil {
		t.Fatal("expected SaveConfig to reject out-of-range watch_interval")
	}
}

func TestCLISemanticMetadataAndWhitespace(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	cliInitProject(t, root)

	res := cliRunOK(t, work, "", "--root", root, "add", "Month",
		"--key", "components.dateInput.month", "--allow-legacy-key", "--context", "date input",
		"--description", "month picker label", "--namespace", "components", "--scope", "frontend",
		"--translation", "zh-CN=月份")
	for _, want := range []string{
		`ai18n: added message DrFj "Month" variable=EN_DrFj_components_dateinput_month`,
		`metadata: key="components.dateInput.month" context="date input" namespace="components" scope="frontend" description="month picker label"`,
		`ai18n: set zh-CN translation for DrFj`,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add semantic stdout missing %q: %s", want, res.Stdout)
		}
	}
	doc := cliReadManifest(t, manifestPath)
	if len(doc.Messages) != 1 || doc.Messages[0].Key != "components.dateInput.month" || doc.Messages[0].Context != "date input" ||
		doc.Messages[0].Description != "month picker label" || doc.Messages[0].Namespace != "components" || doc.Messages[0].Scope != "frontend" {
		t.Fatalf("manifest after semantic add = %+v", doc.Messages)
	}
	res = cliRunOK(t, work, "", "--root", root, "add", "Month",
		"--key", "budgets.month", "--context", "budget table", "--namespace", "budgets", "--scope", "shared",
		"--translation", "zh-CN=月")
	if !strings.Contains(res.Stdout, `variable=EN_JF34_budgets_month`) {
		t.Fatalf("second semantic add stdout = %s", res.Stdout)
	}
	// Bare duplicate source is rejected with actionable guidance.
	res = cliRun(t, work, "", "--root", root, "add", "Month")
	if res.Code != 1 || res.Stdout != "" || !strings.Contains(res.Stderr, "already exists with a different context or key") || !strings.Contains(res.Stderr, "--context or --key") {
		t.Fatalf("ambiguous add code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	// Duplicate key with different source is rejected.
	res = cliRun(t, work, "", "--root", root, "add", "Months", "--key", "budgets.month")
	if res.Code != 1 || !strings.Contains(res.Stderr, "already used by source") {
		t.Fatalf("duplicate key add code=%d stderr=%q", res.Code, res.Stderr)
	}
	// Invalid metadata scope/key errors are actionable.
	res = cliRun(t, work, "", "--root", root, "add", "Other", "--scope", "mobile")
	if res.Code != 1 || !strings.Contains(res.Stderr, "invalid message scope") {
		t.Fatalf("bad scope add code=%d stderr=%q", res.Code, res.Stderr)
	}
	// set --key selects precisely and prints the selector.
	res = cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--key", "budgets.month", "--text", "预算月")
	if !strings.Contains(res.Stdout, `ai18n: set zh-CN translation for key "budgets.month"`) {
		t.Fatalf("set --key stdout = %s", res.Stdout)
	}
	// Ambiguous --source requires --key or --context.
	res = cliRun(t, work, "", "--root", root, "set", "zh-CN", "--source", "Month", "--text", "x")
	if res.Code != 1 || !strings.Contains(res.Stderr, "ambiguous across multiple messages") || !strings.Contains(res.Stderr, "--key or --context") {
		t.Fatalf("ambiguous set code=%d stderr=%q", res.Code, res.Stderr)
	}
	res = cliRunOK(t, work, "", "--root", root, "set", "zh-CN", "--source", "Month", "--context", "date input", "--text", "月份（日期输入）")
	if !strings.Contains(res.Stdout, `ai18n: set zh-CN translation for "Month"`) {
		t.Fatalf("set context stdout = %s", res.Stdout)
	}
	// Key selector usage and missing key errors.
	res = cliRun(t, work, "", "--root", root, "set", "zh-CN", "--key", "missing.key", "--text", "x")
	if res.Code != 1 || !strings.Contains(res.Stderr, `message key "missing.key" not found`) {
		t.Fatalf("missing key set code=%d stderr=%q", res.Code, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "set", "zh-CN", "--key", "budgets.month", "--source", "Month", "--text", "x")
	if res.Code != 2 || !strings.Contains(res.Stderr, "usage: ai18n set <locale> --source <text> --text <text>") {
		t.Fatalf("mixed set selectors code=%d stderr=%q", res.Code, res.Stderr)
	}

	// Whitespace preservation: positional keeps leading/trailing spaces; file/ststdin strip
	// one trailing newline by default and --exact preserves it.
	res = cliRunOK(t, work, "", "--root", root, "add", "  Total:  ", "--translation", "zh-CN=总计")
	if !strings.Contains(res.Stdout, `variable=EN_JehP_total`) {
		t.Fatalf("whitespace add stdout = %s", res.Stdout)
	}
	sourceFile := filepath.Join(work, "fragment.txt")
	cliWriteFile(t, sourceFile, " Selected: {name} \n")
	res = cliRunOK(t, work, "", "--root", root, "add", "--file", sourceFile, "--translation", "zh-CN=已选：{name}")
	if !strings.Contains(res.Stdout, `" Selected: {name} "`) {
		t.Fatalf("file add should drop only final newline: %s", res.Stdout)
	}
	exactFile := filepath.Join(work, "exact.txt")
	cliWriteFile(t, exactFile, "(modified \n")
	res = cliRunOK(t, work, "", "--root", root, "add", "--exact", "--file", exactFile, "--translation", "zh-CN=已修改")
	if !strings.Contains(res.Stdout, `"(modified \n"`) {
		t.Fatalf("exact file add should preserve newline: %s", res.Stdout)
	}
	doc = cliReadManifest(t, manifestPath)
	if len(doc.Messages) != 5 || doc.Messages[2].Source != "  Total:  " || doc.Messages[3].Source != " Selected: {name} " || doc.Messages[4].Source != "(modified \n" {
		t.Fatalf("manifest whitespace sources = %+v", doc.Messages)
	}
	res = cliRun(t, work, "", "help", "add")
	for _, want := range []string{"--key", "--context", "--description", "--namespace", "--scope", "--exact"} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("add help missing %q: %s", want, res.Stdout)
		}
	}
	res = cliRun(t, work, "", "help", "set")
	for _, want := range []string{"--key", "--context"} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("set help missing %q: %s", want, res.Stdout)
		}
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if !strings.Contains(res.Stdout, "ai18n: ok") || !strings.Contains(res.Stdout, "messages=5") {
		t.Fatalf("final check = %q", res.Stdout)
	}
}

func TestCLIAddBatchAndDryRun(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	cliInitProject(t, root)

	// Single dry-run and JSON preview do not write files.
	res := cliRunOK(t, work, "", "--root", root, "add", "--dry-run", "--key", "hello.key", "Hello")
	if !strings.Contains(res.Stdout, `ai18n: would add message DrFj "Hello" variable=EN_DrFj_hello_key`) ||
		!strings.Contains(res.Stdout, `metadata: key="hello.key"`) {
		t.Fatalf("single dry-run stdout = %s", res.Stdout)
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 0 {
		t.Fatalf("single dry-run wrote manifest: %+v", cliReadManifest(t, manifestPath).Messages)
	}
	res = cliRunOK(t, work, "", "--root", root, "add", "--dry-run", "--json", "--key", "hello.key", "Hello")
	var single ai18n.MessageInfo
	if err := json.Unmarshal([]byte(res.Stdout), &single); err != nil || single.Tag != "DrFj" || single.Key != "hello.key" || single.VarName != "EN_DrFj_hello_key" {
		t.Fatalf("single dry-run json err=%v stdout=%s", err, res.Stdout)
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 0 {
		t.Fatalf("json dry-run wrote manifest")
	}

	// JSON array batch file with metadata, translations, dry-run, and real run.
	batchFile := filepath.Join(work, "batch.json")
	cliWriteFile(t, batchFile, `[
  {"source":"Month","key":"components.dateInput.month","context":"date input","namespace":"components","scope":"frontend","translations":{"zh-CN":"月份"}},
  {"source":"Month","key":"budgets.month","context":"budget table","translations":{"zh-CN":"月"}}
]`)
	res = cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batchFile, "--allow-legacy-key", "--dry-run")
	for _, want := range []string{
		"ai18n: dry-run batch total=2 added=2 existing=0 translations=2",
		`[1] add DrFj "Month" variable=EN_DrFj_components_dateinput_month key="components.dateInput.month" context="date input"`,
		`[2] add JF34 "Month" variable=EN_JF34_budgets_month key="budgets.month" context="budget table"`,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("batch dry-run stdout missing %q: %s", want, res.Stdout)
		}
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 0 {
		t.Fatalf("batch dry-run wrote manifest")
	}
	res = cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batchFile, "--allow-legacy-key", "--json")
	var report ai18n.AddBatchReport
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil || report.Added != 2 || report.Total != 2 || len(report.Items) != 2 || report.Items[0].Key != "components.dateInput.month" {
		t.Fatalf("batch json err=%v stdout=%s", err, res.Stdout)
	}
	doc := cliReadManifest(t, manifestPath)
	if len(doc.Messages) != 2 || doc.Messages[0].Namespace != "components" || doc.Messages[0].Scope != "frontend" || doc.Messages[1].Context != "budget table" {
		t.Fatalf("manifest after batch = %+v", doc.Messages)
	}
	if got := cliReadJSONMap(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json")); got["DrFj"] != "月份" || got["JF34"] != "月" {
		t.Fatalf("zh-CN after batch = %v", got)
	}
	res = cliRunOK(t, work, "", "--root", root, "check")
	if !strings.Contains(res.Stdout, "ai18n: ok locales=en-US,zh-CN messages=2 vars=2 usages=0 unused_entries=2") {
		t.Fatalf("check after batch = %s", res.Stdout)
	}

	// NDJSON batch supports idempotent reuse and --no-generate.
	ndjson := filepath.Join(work, "batch.ndjson")
	cliWriteFile(t, ndjson, "{\"source\":\"Month\",\"key\":\"components.dateInput.month\"}\n{\"source\":\"Third\"}\n")
	res = cliRunOK(t, work, "", "--root", root, "add", "--batch-file", ndjson, "--allow-legacy-key", "--no-generate")
	if !strings.Contains(res.Stdout, "ai18n: batch total=2 added=1 existing=1 translations=0") {
		t.Fatalf("ndjson batch stdout = %s", res.Stdout)
	}
	if strings.Contains(res.Stdout, "generated") {
		t.Fatalf("--no-generate printed generated targets: %s", res.Stdout)
	}
	doc = cliReadManifest(t, manifestPath)
	if len(doc.Messages) != 3 || doc.Messages[2].Tag != "JehP" || doc.Messages[2].Source != "Third" {
		t.Fatalf("manifest after ndjson = %+v", doc.Messages)
	}

	// Errors: strict schema, atomic failure (no partial write), invalid combinations.
	badSchema := filepath.Join(work, "bad-schema.json")
	cliWriteFile(t, badSchema, `[{"source":"A","unknown":1}]`)
	res = cliRun(t, work, "", "--root", root, "add", "--batch-file", badSchema)
	if res.Code != 1 || !strings.Contains(res.Stderr, "unknown field") {
		t.Fatalf("bad schema code=%d stderr=%q", res.Code, res.Stderr)
	}
	badItem := filepath.Join(work, "bad-item.json")
	cliWriteFile(t, badItem, `[{"source":"GoodBatch"},{"source":"BadBatch","scope":"mobile"}]`)
	res = cliRun(t, work, "", "--root", root, "add", "--batch-file", badItem)
	if res.Code != 1 || !strings.Contains(res.Stderr, "item 2:") || !strings.Contains(res.Stderr, "invalid message scope") {
		t.Fatalf("bad batch item code=%d stderr=%q", res.Code, res.Stderr)
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 3 {
		t.Fatalf("failed batch partially wrote manifest: %d messages", got)
	}
	res = cliRun(t, work, "", "--root", root, "add", "--batch-file", batchFile, "--key", "x")
	if res.Code != 2 || !strings.Contains(res.Stderr, "--batch-file cannot be combined") {
		t.Fatalf("batch+key code=%d stderr=%q", res.Code, res.Stderr)
	}
	empty := filepath.Join(work, "empty.json")
	cliWriteFile(t, empty, "   \n")
	res = cliRun(t, work, "", "--root", root, "add", "--batch-file", empty)
	if res.Code != 1 || !strings.Contains(res.Stderr, "batch file is empty") {
		t.Fatalf("empty batch code=%d stderr=%q", res.Code, res.Stderr)
	}
}

func TestCLIDoctorAndMigrate(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	cliInitProject(t, root)

	// Doctor on a fresh catalog is healthy (init writes the empty Go output);
	// the optional SQLite index remains absent.
	res := cliRunOK(t, work, "", "--root", root, "doctor")
	for _, want := range []string{
		"ai18n: doctor",
		"manifest: " + manifestPath,
		"schema: 1 seed=ai18n profile=basic primary=en-US",
		"catalog: messages=0 vars=0 usages=0 unused=0",
		"check: ok",
		"locations: " + filepath.Join(root, "backend", "i18n", "locations.sqlite") + " (absent; optional local index)",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("doctor stdout missing %q: %s", want, res.Stdout)
		}
	}
	if strings.Contains(res.Stdout, "messages_gen.go is stale or missing") {
		t.Fatalf("fresh doctor unexpectedly stale: %s", res.Stdout)
	}
	res = cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	var docReport ai18n.DoctorReport
	if err := json.Unmarshal([]byte(res.Stdout), &docReport); err != nil || !docReport.OK || docReport.SchemaVersion != 1 || docReport.Seed != "ai18n" || docReport.SeedDisplay != "ai18n" || docReport.SourceLocale != "en-US" {
		t.Fatalf("doctor json err=%v report=%+v", err, docReport)
	}
	cliRunOK(t, work, "", "--root", root, "update")
	res = cliRunOK(t, work, "", "--root", root, "doctor")
	for _, want := range []string{"catalog: messages=0 vars=0 usages=0 unused=0", "check: ok", "(present; optional local index)"} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("healthy doctor stdout missing %q: %s", want, res.Stdout)
		}
	}

	// Legacy nested JSON catalog: dry-run previews key -> tag mapping without writes.
	legacyFile := filepath.Join(work, "legacy-en.json")
	cliWriteFile(t, legacyFile, `{
  "ui": {
    "login": {"submit": "Sign in", "title": "Welcome back"},
    "filters": {"month": "Month"}
  },
  "budgets": {
    "month": {"source": "Month", "translations": {"zh-CN": "月"}, "context": "budget table"}
  }
}`)
	res = cliRunOK(t, work, "", "--root", root, "migrate", legacyFile, "--dry-run", "--namespace", "legacy")
	for _, want := range []string{
		"ai18n: dry-run migrate " + legacyFile + " total=4 added=4 existing=0 translations=1",
		`[1] budgets.month -> DrFj "Month" variable=EN_DrFj_budgets_month (added)`,
		`[2] ui.filters.month -> JF34 "Month" variable=EN_JF34_ui_filters_month (added)`,
		`[3] ui.login.submit -> JehP "Sign in" variable=EN_JehP_ui_login_submit (added)`,
		`[4] ui.login.title -> eH3P "Welcome back" variable=EN_eH3P_ui_login_title (added)`,
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Fatalf("migrate dry-run stdout missing %q: %s", want, res.Stdout)
		}
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 0 {
		t.Fatalf("migrate dry-run wrote manifest")
	}
	// Real migrate imports atomically with dotted keys, metadata and namespace.
	res = cliRunOK(t, work, "", "--root", root, "migrate", legacyFile, "--namespace", "legacy")
	if !strings.Contains(res.Stdout, "ai18n: migrated "+legacyFile+" total=4 added=4 existing=0 translations=1") {
		t.Fatalf("migrate stdout = %s", res.Stdout)
	}
	doc := cliReadManifest(t, manifestPath)
	if len(doc.Messages) != 4 || doc.Messages[0].Key != "budgets.month" || doc.Messages[0].Source != "Month" ||
		doc.Messages[0].Context != "budget table" || doc.Messages[0].Namespace != "legacy" ||
		doc.Messages[1].Key != "ui.filters.month" || doc.Messages[1].Namespace != "legacy" {
		t.Fatalf("manifest after migrate = %+v", doc.Messages)
	}
	if got := cliReadJSONMap(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json")); got["DrFj"] != "月" {
		t.Fatalf("zh-CN after migrate = %v", got)
	}
	// Re-running migrate is idempotent and reports reused messages.
	res = cliRunOK(t, work, "", "--root", root, "migrate", legacyFile, "--namespace", "legacy", "--no-generate")
	if !strings.Contains(res.Stdout, "total=4 added=0 existing=4 translations=1") || strings.Contains(res.Stdout, "generated") {
		t.Fatalf("second migrate stdout = %s", res.Stdout)
	}
	// JSON report shape and bad entries.
	res = cliRunOK(t, work, "", "--root", root, "migrate", legacyFile, "--namespace", "legacy", "--dry-run", "--json")
	var migrateReport ai18n.AddBatchReport
	if err := json.Unmarshal([]byte(res.Stdout), &migrateReport); err != nil || migrateReport.Total != 4 || migrateReport.Existing != 4 || !migrateReport.DryRun {
		t.Fatalf("migrate json err=%v report=%+v", err, migrateReport)
	}
	badLegacy := filepath.Join(work, "legacy-bad.json")
	cliWriteFile(t, badLegacy, `{"ok":"Fine","nested":{"bad":42}}`)
	res = cliRun(t, work, "", "--root", root, "migrate", badLegacy)
	if res.Code != 1 || !strings.Contains(res.Stderr, "expected a string or object") {
		t.Fatalf("bad legacy code=%d stderr=%q", res.Code, res.Stderr)
	}
	badMeta := filepath.Join(work, "legacy-bad-meta.json")
	cliWriteFile(t, badMeta, `{"a":{"source":"A","scope":"mobile"}}`)
	res = cliRun(t, work, "", "--root", root, "migrate", badMeta)
	if res.Code != 1 || !strings.Contains(res.Stderr, "scope") {
		t.Fatalf("bad legacy meta code=%d stderr=%q", res.Code, res.Stderr)
	}
	if got := len(cliReadManifest(t, manifestPath).Messages); got != 4 {
		t.Fatalf("failed migrate modified manifest: %d messages", got)
	}

	// Doctor now reports the present SQLite index and (before translations are
	// filled) actionable missing-translation hints.
	res = cliRun(t, work, "", "--root", root, "doctor")
	if res.Code != 1 || !strings.Contains(res.Stdout, "(present; optional local index)") || !strings.Contains(res.Stdout, "empty translation") || !strings.Contains(res.Stdout, "ain missing") {
		t.Fatalf("doctor after migrate code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	// Introduce a duplicate key in the manifest; doctor exits 1 with hints.
	rawBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	rawManifest := strings.Replace(string(rawBytes), `"key": "ui.login.title"`, `"key": "ui.login.submit"`, 1)
	cliWriteFile(t, manifestPath, rawManifest)
	res = cliRun(t, work, "", "--root", root, "doctor")
	if res.Code != 1 || !strings.Contains(res.Stdout, "check: ") || !strings.Contains(res.Stdout, "duplicate manifest message key") || !strings.Contains(res.Stdout, "hints:") {
		t.Fatalf("doctor unhealthy code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	res = cliRun(t, work, "", "--root", root, "doctor", "--json")
	if res.Code != 1 {
		t.Fatalf("doctor --json unhealthy exit = %d", res.Code)
	}
	var badReport ai18n.DoctorReport
	if err := json.Unmarshal([]byte(res.Stdout), &badReport); err != nil || badReport.OK || len(badReport.Violations) == 0 || len(badReport.Hints) == 0 {
		t.Fatalf("doctor unhealthy json err=%v report=%+v", err, badReport)
	}
}
