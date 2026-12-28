package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func setupV112FlagsProject(t *testing.T) (work, root string) {
	t.Helper()
	work = t.TempDir()
	root = t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--locale-format", "json")
	batch := filepath.Join(work, "batch.json")
	cliWriteFile(t, batch, `[
  {"source":"Entry One","key":"entry.one","namespace":"entry","scope":"frontend","translations":{"zh-CN":"入口一"}},
  {"source":"Entry Two","key":"entry.two","namespace":"entry","scope":"frontend","translations":{"zh-CN":"入口二"}},
  {"source":"Entry Backend","key":"entry.backend","namespace":"entry","scope":"backend","translations":{"zh-CN":"入口后端"}},
  {"source":"Core One","key":"core.one","namespace":"core","scope":"frontend","translations":{"zh-CN":"核心一"}}
]`)
	cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch, "--no-prompt", "--no-generate")
	cfgPath := filepath.Join(root, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	cfg.Generate = []ai18n.CodegenTarget{
		{Language: "locale_json_keyed", Output: "gen/keyed.json", Locale: "en-US"},
		{Language: "python", Output: "gen/messages.py"},
	}
	cliSaveConfig(t, cfgPath, cfg)
	return work, root
}

func TestV112CLIUpdateQuiet(t *testing.T) {
	work, root := setupV112FlagsProject(t)

	defaultRes := cliRunOK(t, work, "", "--root", root, "update")
	lines := strings.Split(strings.TrimSuffix(defaultRes.Stdout, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("default update stdout lines = %d, want summary + 2 targets:\n%s", len(lines), defaultRes.Stdout)
	}
	if !strings.HasPrefix(lines[0], "ai18n: updated manifest ") {
		t.Fatalf("default update line 0 = %q", lines[0])
	}
	for _, want := range []string{
		"ai18n: generated locale_json_keyed interface -> ",
		"ai18n: generated python interface -> ",
	} {
		if !strings.Contains(defaultRes.Stdout, want) {
			t.Fatalf("default update stdout missing %q:\n%s", want, defaultRes.Stdout)
		}
	}
	if defaultRes.Stderr != "" {
		t.Fatalf("default update stderr = %q", defaultRes.Stderr)
	}
	keyedPath := filepath.Join(root, "gen", "keyed.json")
	pythonPath := filepath.Join(root, "gen", "messages.py")
	keyedBefore, err := os.ReadFile(keyedPath)
	if err != nil {
		t.Fatalf("read default keyed output: %v", err)
	}
	pythonBefore, err := os.ReadFile(pythonPath)
	if err != nil {
		t.Fatalf("read default python output: %v", err)
	}

	// Remove generated files so the quiet run must refresh them identically.
	if err := os.Remove(keyedPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(pythonPath); err != nil {
		t.Fatal(err)
	}
	quietRes := cliRunOK(t, work, "", "--root", root, "update", "--quiet")
	if quietRes.Code != 0 {
		t.Fatalf("update --quiet code = %d", quietRes.Code)
	}
	if quietRes.Stderr != "" {
		t.Fatalf("update --quiet stderr = %q", quietRes.Stderr)
	}
	quietLines := strings.Split(strings.TrimSuffix(quietRes.Stdout, "\n"), "\n")
	if len(quietLines) != 1 || !strings.HasPrefix(quietLines[0], "ai18n: updated manifest ") {
		t.Fatalf("update --quiet stdout = %q, want one summary line", quietRes.Stdout)
	}
	if strings.Contains(quietRes.Stdout, "generated") {
		t.Fatalf("update --quiet leaked generated target lines: %s", quietRes.Stdout)
	}
	keyedAfter, err := os.ReadFile(keyedPath)
	if err != nil {
		t.Fatalf("read quiet keyed output: %v", err)
	}
	pythonAfter, err := os.ReadFile(pythonPath)
	if err != nil {
		t.Fatalf("read quiet python output: %v", err)
	}
	if string(keyedAfter) != string(keyedBefore) || string(pythonAfter) != string(pythonBefore) {
		t.Fatalf("update --quiet changed generated output contents")
	}

	// --quiet + --json emits the compact structured report without generated paths.
	for _, args := range [][]string{
		{"update", "--quiet", "--json"},
		{"update", "--json", "--quiet"},
	} {
		combined := cliRunOK(t, work, "", append([]string{"--root", root}, args...)...)
		if combined.Stderr != "" {
			t.Fatalf("%v stderr = %q", args, combined.Stderr)
		}
		var payload map[string]json.RawMessage
		if err := json.Unmarshal([]byte(combined.Stdout), &payload); err != nil {
			t.Fatalf("%v stdout parse: %v\n%s", args, err, combined.Stdout)
		}
		for _, key := range []string{"messages", "usages", "vars", "added", "changed", "changed_files", "provenance_only"} {
			if _, ok := payload[key]; !ok {
				t.Fatalf("%v output missing %q: %s", args, key, combined.Stdout)
			}
		}
		if string(payload["added"]) != "{}" {
			t.Fatalf("%v added must be a JSON object: %s", args, combined.Stdout)
		}
		if _, ok := payload["generated"]; ok {
			t.Fatalf("%v quiet JSON must omit generated paths: %s", args, combined.Stdout)
		}
	}

	// Quiet still fails closed on missing catalog.
	emptyRoot := t.TempDir()
	fail := cliRun(t, work, "", "--root", emptyRoot, "update", "--quiet")
	if fail.Code != 1 || fail.Stdout != "" || !strings.HasPrefix(fail.Stderr, "ai18n: ") {
		t.Fatalf("update --quiet missing catalog code=%d stdout=%q stderr=%q", fail.Code, fail.Stdout, fail.Stderr)
	}

	help := cliRunOK(t, work, "", "help", "update")
	for _, want := range []string{"--quiet", "summary line", "update --quiet"} {
		if !strings.Contains(help.Stdout, want) {
			t.Fatalf("help update missing %q:\n%s", want, help.Stdout)
		}
	}
}

func TestV112CLIGenerateMessageKeys(t *testing.T) {
	work, root := setupV112FlagsProject(t)

	out := "gen/entry.json"
	cliRunOK(t, work, "", "--root", root, "generate", "--language", "locale_json_keyed", "--out", out,
		"--locale", "en-US", "--message-keys", "entry.*", "--json")
	values := cliReadJSONMap(t, filepath.Join(root, out))
	if len(values) != 3 {
		t.Fatalf("entry.* filtered keyed output = %v, want 3 entry messages", values)
	}
	if values["entry.one"] != "Entry One" || values["entry.two"] != "Entry Two" || values["entry.backend"] != "Entry Backend" {
		t.Fatalf("entry.* filtered keyed output = %v", values)
	}
	if _, ok := values["core.one"]; ok {
		t.Fatalf("entry.* filter leaked core.one: %v", values)
	}

	// Combine with namespace and scope filters (AND semantics).
	combinedOut := "gen/entry-frontend.json"
	cliRunOK(t, work, "", "--root", root, "generate", "--language", "locale_json_keyed", "--out", combinedOut,
		"--locale", "en-US", "--message-keys", "entry.*,core.*", "--message-namespace", "entry", "--message-scope", "frontend", "--json")
	combined := cliReadJSONMap(t, filepath.Join(root, combinedOut))
	if len(combined) != 2 || combined["entry.one"] != "Entry One" || combined["entry.two"] != "Entry Two" {
		t.Fatalf("combined filters output = %v, want entry.one + entry.two", combined)
	}

	// Exact key selection works too.
	cliRunOK(t, work, "", "--root", root, "generate", "--language", "locale_json_keyed", "--out", "gen/one.json",
		"--locale", "en-US", "--message-keys", "core.one", "--json")
	one := cliReadJSONMap(t, filepath.Join(root, "gen", "one.json"))
	if len(one) != 1 || one["core.one"] != "Core One" {
		t.Fatalf("exact key filter output = %v", one)
	}

	// Invalid glob pattern is a generation error (exit 1, ai18n: prefix).
	bad := cliRun(t, work, "", "--root", root, "generate", "--language", "locale_json_keyed", "--out", "gen/bad.json",
		"--locale", "en-US", "--message-keys", "[")
	if bad.Code != 1 || bad.Stdout != "" || !strings.HasPrefix(bad.Stderr, "ai18n: ") || !strings.Contains(bad.Stderr, "message_keys") {
		t.Fatalf("invalid --message-keys code=%d stdout=%q stderr=%q", bad.Code, bad.Stdout, bad.Stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "gen", "bad.json")); !os.IsNotExist(err) {
		t.Fatalf("invalid --message-keys wrote output: %v", err)
	}

	help := cliRunOK(t, work, "", "help", "generate")
	for _, want := range []string{"--message-keys", "semantic key or tag"} {
		if !strings.Contains(help.Stdout, want) {
			t.Fatalf("help generate missing %q:\n%s", want, help.Stdout)
		}
	}
}
