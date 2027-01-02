package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func decodeJSONObject(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("stdout is not a JSON object: %v\nstdout=%q", err, raw)
	}
	return out
}

func decodeJSONArray(t *testing.T, raw string) []any {
	t.Helper()
	var out []any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("stdout is not a JSON array: %v\nstdout=%q", err, raw)
	}
	return out
}

func TestCLIJSONInitAndNewLocale(t *testing.T) {
	root := t.TempDir()
	res := cliRunOK(t, root, "", "init", "--source-locale", "en-US", "--locale-format", "i18n", "--locale-layout", "bundle", "--json")
	if res.Stderr != "" {
		t.Fatalf("init --json stderr = %q, want empty", res.Stderr)
	}
	if strings.Contains(res.Stdout, "ai18n: initialized") {
		t.Fatalf("init --json leaked human text: %q", res.Stdout)
	}
	report := decodeJSONObject(t, res.Stdout)
	if report["source_locale"] != "en-US" {
		t.Fatalf("source_locale = %v", report["source_locale"])
	}
	if report["seed_kind"] != "plain" || report["seed_profile"] != "basic" || report["custom_seed"] != false {
		t.Fatalf("seed metadata = %v", report)
	}
	if report["seed"] == "" || report["seed_display"] == "" {
		t.Fatalf("missing seed fields: %v", report)
	}
	for _, key := range []string{"config", "manifest", "locales"} {
		p, _ := report[key].(string)
		if p == "" {
			t.Fatalf("%s missing in init report: %v", key, report)
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s path %q does not exist: %v", key, p, err)
		}
	}
	if goOutput, _ := report["go_output"].(string); goOutput == "" || goOutput == "none" {
		t.Fatalf("go_output = %q, want generated path", goOutput)
	}
	// An empty .i18n bundle cannot represent a zero-message locale; creating
	// one must fail clearly rather than report success without persisting it.
	emptyLocale := cliRun(t, root, "", "new-locale", "ja-JP", "--json")
	if emptyLocale.Code != 1 || emptyLocale.Stdout != "" || !strings.Contains(emptyLocale.Stderr, "empty .i18n bundle") {
		t.Fatalf("empty-bundle new-locale code=%d stdout=%q stderr=%q", emptyLocale.Code, emptyLocale.Stdout, emptyLocale.Stderr)
	}

	// Custom seeds must not emit the human warning on stderr in JSON mode.
	customRoot := t.TempDir()
	custom := cliRunOK(t, customRoot, "", "init", "--source-locale", "en-US", "--seed", "my-custom-seed", "--json")
	if custom.Stderr != "" {
		t.Fatalf("custom-seed init --json stderr = %q", custom.Stderr)
	}
	customReport := decodeJSONObject(t, custom.Stdout)
	if customReport["custom_seed"] != true || customReport["seed"] != "my-custom-seed" {
		t.Fatalf("custom seed report = %v", customReport)
	}

	cliRunOK(t, root, "", "add", "Save changes", "--key", "save_changes", "--allow-legacy-key", "--json")
	localeRes := cliRunOK(t, root, "", "new-locale", "ja-JP", "--json")
	if localeRes.Stderr != "" {
		t.Fatalf("new-locale --json stderr = %q", localeRes.Stderr)
	}
	localeReport := decodeJSONObject(t, localeRes.Stdout)
	if localeReport["locale"] != "ja-JP" || localeReport["format"] != "i18n" || localeReport["layout"] != "bundle" {
		t.Fatalf("new-locale report = %v", localeReport)
	}
	localePath, _ := localeReport["path"].(string)
	if localePath == "" || filepath.Base(localePath) != "all.i18n" {
		t.Fatalf("new-locale path = %q", localePath)
	}
	if !filepath.IsAbs(localePath) {
		localePath = filepath.Join(root, localePath)
	}
	if _, err := os.Stat(localePath); err != nil {
		t.Fatalf("locale path %q missing: %v", localePath, err)
	}
}

func TestCLIJSONWorkflow(t *testing.T) {
	root := t.TempDir()
	cliRunOK(t, root, "", "init", "--source-locale", "en-US", "--locale-format", "i18n", "--locale-layout", "bundle", "--json")

	addRes := cliRunOK(t, root, "", "add", "Save changes", "--key", "save_changes", "--allow-legacy-key", "--json")
	addReport := decodeJSONObject(t, addRes.Stdout)
	tag, _ := addReport["tag"].(string)
	if tag == "" || addReport["source"] != "Save changes" || addReport["key"] != "save_changes" {
		t.Fatalf("add --json report = %v", addReport)
	}
	if addRes.Stderr != "" {
		t.Fatalf("add --json stderr = %q", addRes.Stderr)
	}
	cliRunOK(t, root, "", "new-locale", "ja-JP", "--json")

	setRes := cliRunOK(t, root, "", "set", "ja-JP", "--key", "save_changes", "--text", "変更を保存", "--json")
	setReport := decodeJSONObject(t, setRes.Stdout)
	if setReport["locale"] != "ja-JP" || setReport["key"] != "save_changes" || setReport["text"] != "変更を保存" || setReport["updated"] != true {
		t.Fatalf("set --json report = %v", setReport)
	}
	if setRes.Stderr != "" {
		t.Fatalf("set --json stderr = %q", setRes.Stderr)
	}

	updateRes := cliRunOK(t, root, "", "update", "--json")
	updateReport := decodeJSONObject(t, updateRes.Stdout)
	if updateReport["messages"] != float64(1) || updateReport["vars"] != float64(1) {
		t.Fatalf("update --json report = %v", updateReport)
	}
	added, ok := updateReport["added"].(map[string]any)
	if !ok || added == nil {
		t.Fatalf("update --json added = %v, want object", updateReport["added"])
	}
	generated, ok := updateReport["generated"].([]any)
	if !ok || len(generated) == 0 {
		t.Fatalf("update --json generated = %v", updateReport["generated"])
	}
	for _, item := range generated {
		p, _ := item.(string)
		if p == "" {
			t.Fatalf("empty generated path in %v", generated)
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("generated path %q missing: %v", p, err)
		}
	}

	genOut := filepath.Join(root, "frontend", "messages.ts")
	genRes := cliRunOK(t, root, "", "generate", "--language", "typescript", "--out", "frontend/messages.ts", "--json")
	genReport := decodeJSONObject(t, genRes.Stdout)
	if genReport["language"] != "typescript" {
		t.Fatalf("generate --json report = %v", genReport)
	}
	genPaths, ok := genReport["generated"].([]any)
	if !ok || len(genPaths) != 1 {
		t.Fatalf("generate --json generated = %v want one path", genReport["generated"])
	}
	gotGenPath, _ := genPaths[0].(string)
	if !filepath.IsAbs(gotGenPath) {
		gotGenPath = filepath.Join(root, gotGenPath)
	}
	if gotGenPath != genOut {
		t.Fatalf("generate --json generated = %q want %q", gotGenPath, genOut)
	}
	if _, err := os.Stat(genOut); err != nil {
		t.Fatalf("generated output missing: %v", err)
	}

	allGenRes := cliRunOK(t, root, "", "generate", "--json")
	allGen := decodeJSONObject(t, allGenRes.Stdout)
	if _, ok := allGen["language"]; ok {
		t.Fatalf("all-target generate --json should omit language: %v", allGen)
	}
	if paths, ok := allGen["generated"].([]any); !ok || len(paths) == 0 {
		t.Fatalf("all-target generate --json generated = %v", allGen["generated"])
	}

	watchRes := cliRunOK(t, root, "", "watch", "--once", "--json")
	watchReport := decodeJSONObject(t, watchRes.Stdout)
	if watchReport["messages"] != float64(1) {
		t.Fatalf("watch --once --json report = %v", watchReport)
	}
	if _, ok := watchReport["generated"].([]any); !ok {
		t.Fatalf("watch --once --json generated missing: %v", watchReport)
	}

	checkRes := cliRunOK(t, root, "", "check", "--json")
	checkReport := decodeJSONObject(t, checkRes.Stdout)
	if checkReport["messages"] != float64(1) {
		t.Fatalf("check --json report = %v", checkReport)
	}
	statusRes := cliRunOK(t, root, "", "status", "--json")
	if statusReport := decodeJSONObject(t, statusRes.Stdout); statusReport["messages"] != float64(1) {
		t.Fatalf("status --json report = %v", statusReport)
	}
	doctorRes := cliRunOK(t, root, "", "doctor", "--json")
	if doctorReport := decodeJSONObject(t, doctorRes.Stdout); doctorReport["ok"] != true {
		t.Fatalf("doctor --json report = %v", doctorReport)
	}
	missingRes := cliRunOK(t, root, "", "missing", "--json")
	if missing := decodeJSONArray(t, missingRes.Stdout); len(missing) != 0 {
		t.Fatalf("missing --json = %v, want []", missing)
	}
	searchRes := cliRunOK(t, root, "", "search", "save", "--json")
	if results := decodeJSONArray(t, searchRes.Stdout); len(results) == 0 {
		t.Fatalf("search --json returned no results")
	}

	tablePath := filepath.Join(root, "translations.csv")
	exportRes := cliRunOK(t, root, "", "export", tablePath, "--json")
	exportReport := decodeJSONObject(t, exportRes.Stdout)
	if exportReport["path"] != tablePath || exportReport["rows"] != float64(1) {
		t.Fatalf("export --json report = %v", exportReport)
	}
	if locales, ok := exportReport["locales"].([]any); !ok || len(locales) != 2 {
		t.Fatalf("export --json locales = %v", exportReport["locales"])
	}
	importRes := cliRunOK(t, root, "", "import", tablePath, "--json")
	importReport := decodeJSONObject(t, importRes.Stdout)
	if importReport["path"] != tablePath || importReport["rows"] != float64(1) || importReport["changed"] != float64(0) {
		t.Fatalf("import --json report = %v", importReport)
	}
	if ignored, ok := importReport["ignored_columns"].([]any); !ok || len(ignored) != 0 {
		t.Fatalf("import --json ignored_columns = %v want []", importReport["ignored_columns"])
	}

	// A check failure still emits valid JSON on stdout and exits 1.
	localeFile := filepath.Join(root, "backend", "i18n", "locales", "all.i18n")
	raw, err := os.ReadFile(localeFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(localeFile, []byte(strings.Replace(string(raw), "変更を保存", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	failed := cliRun(t, root, "", "check", "--json")
	if failed.Code != 1 {
		t.Fatalf("broken check --json code=%d stdout=%q stderr=%q", failed.Code, failed.Stdout, failed.Stderr)
	}
	failedReport := decodeJSONObject(t, failed.Stdout)
	if violations, ok := failedReport["violations"].([]any); !ok || len(violations) == 0 {
		t.Fatalf("broken check --json violations = %v", failedReport["violations"])
	}
}

func TestCLIJSONVersionAndHelp(t *testing.T) {
	versionRes := cliRunOK(t, t.TempDir(), "", "version", "--json")
	versionReport := decodeJSONObject(t, versionRes.Stdout)
	if versionReport["name"] != "ai18n" || versionReport["version"] != cliTestVersion || versionReport["os"] == "" || versionReport["arch"] == "" {
		t.Fatalf("version --json report = %v", versionReport)
	}

	rootHelp := cliRunOK(t, t.TempDir(), "", "help").Stdout
	if !strings.Contains(rootHelp, "Examples:") || !strings.Contains(rootHelp, "ain help --json") {
		t.Fatalf("root help missing examples/JSON hint:\n%s", rootHelp)
	}
	helpRes := cliRunOK(t, t.TempDir(), "", "help", "--json")
	helpReport := decodeJSONObject(t, helpRes.Stdout)
	if helpReport["name"] != "ai18n" || helpReport["version"] != cliTestVersion || helpReport["usage"] == "" {
		t.Fatalf("help --json root fields = %v", helpReport)
	}
	commands, ok := helpReport["commands"].([]any)
	if !ok || len(commands) != 26 {
		t.Fatalf("help --json commands len = %d, want 26", len(commands))
	}
	if examples, ok := helpReport["examples"].([]any); !ok || len(examples) == 0 {
		t.Fatalf("help --json examples = %v", helpReport["examples"])
	}
	if flags, ok := helpReport["global_flags"].([]any); !ok || len(flags) == 0 {
		t.Fatalf("help --json global_flags = %v", helpReport["global_flags"])
	}
	for _, item := range commands {
		cmd, _ := item.(map[string]any)
		name, _ := cmd["name"].(string)
		summary, _ := cmd["summary"].(string)
		if name == "" || summary == "" {
			t.Fatalf("incomplete command entry: %v", cmd)
		}
		if !strings.Contains(rootHelp, "\n  "+name+" ") {
			t.Fatalf("help --json command %q missing from root help", name)
		}
		cmdHelpRes := cliRunOK(t, t.TempDir(), "", "help", name, "--json")
		cmdHelp := decodeJSONObject(t, cmdHelpRes.Stdout)
		if cmdHelp["command"] != name || !strings.Contains(cmdHelp["help"].(string), "Usage:") {
			t.Fatalf("help %s --json report = %v", name, cmdHelp)
		}
	}

	// Usage errors remain on stderr with exit 2 and no JSON on stdout.
	bad := cliRun(t, t.TempDir(), "", "init", "--json")
	if bad.Code != 2 || bad.Stdout != "" || !strings.Contains(bad.Stderr, "--source-locale is required") {
		t.Fatalf("init --json missing flag: code=%d stdout=%q stderr=%q", bad.Code, bad.Stdout, bad.Stderr)
	}
}
