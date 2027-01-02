package tests

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCLIAgentReadDocs(t *testing.T) {
	work := t.TempDir()

	// No arguments: index with quick workflow and topic catalog; no files created.
	res := cliRunOK(t, work, "", "agent-read")
	if res.Stderr != "" {
		t.Fatalf("agent-read stderr=%q", res.Stderr)
	}
	for _, want := range []string{
		"# ai18n agent docs", "Everyday CLI loop",
		"python-standard", "js-standard", "go-standard",
		"quickstart", "coding-i18n", "config", "conventions", "agent-template",
		"ain agent-read --list --json",
	} {
		if !strings.Contains(res.Stdout, want) {
			t.Errorf("agent-read index missing %q:\n%s", want, res.Stdout)
		}
	}

	// Standard topics and aliases (normalization: '_' / trailing slash / alias).
	python := cliRunOK(t, work, "", "agent-read", "python_standard/")
	if python.Stderr != "" {
		t.Fatalf("python-standard stderr=%q", python.Stderr)
	}
	for _, want := range []string{
		"# Python i18n standard (Flask, FastAPI, Django)",
		"## Non-negotiable rules (all stacks)",
		"## Target rules (python-standard)",
		"**Where:**", "**How:**", "**Forbidden:**",
		"## Rejected patterns", "## Code-review checklist",
		"## Agent CLI workflow", "## Minimal configuration example",
		"ain add ", "ain update --json", "ain check --json", "ain remove --prune-unused --dry-run --json",
		"python-standard", "ain agent-read coding-i18n",
	} {
		if !strings.Contains(python.Stdout, want) {
			t.Errorf("python-standard missing %q:\n%s", want, python.Stdout)
		}
	}
	alias := cliRunOK(t, work, "", "agent_read", "flask")
	if alias.Stdout != python.Stdout {
		t.Errorf("agent_read alias output differs from agent-read python-standard")
	}
	js := cliRunOK(t, work, "", "agent-read", "js-standard")
	for _, want := range []string{"JavaScript/TypeScript backend", "**Where:**", "Express, Fastify, NestJS", "typescript"} {
		if !strings.Contains(js.Stdout, want) {
			t.Errorf("js-standard missing %q:\n%s", want, js.Stdout)
		}
	}
	for _, args := range [][]string{
		{"agent-read", "vue-standard"},
		{"agent-read", "go-standard"},
		{"agent-read", "react-standard"},
		{"agent-read", "swift-standard"},
		{"agent-read", "resource-standard"},
		{"agent-read", "quickstart"},
		{"agent-read", "coding-i18n"},
		{"agent-read", "config"},
		{"agent-read", "configuration"},
		{"agent-read", "conventions"},
		{"agent-read", "frameworks"},
		{"agent-read", "technical"},
		{"agent-read", "faq"},
		{"agent-read", "integration"},
		{"agent-read", "codegen"},
		{"agent-read", "cli"},
		{"agent-read", "translation-tables"},
		{"agent-read", "agents"},
		{"agent-read", "agent-template"},
		{"agent-read", "add-message"},
		{"agent-read", "batch-translate"},
		{"agent-read", "scan-hardcoded"},
	} {
		r := cliRunOK(t, work, "", args...)
		if r.Stderr != "" || strings.TrimSpace(r.Stdout) == "" {
			t.Fatalf("%v stdout=%q stderr=%q", args, r.Stdout, r.Stderr)
		}
	}
	configQuick := cliRunOK(t, work, "", "agent-read", "config").Stdout
	for _, want := range []string{
		"scan_mixed_units_add", "scan_mixed_units_remove",
		"scan_copy_attributes_add", "scan_copy_attributes_remove",
		"frontend_key_callers_add", "frontend_source_dirs", "generate",
	} {
		if !strings.Contains(configQuick, want) {
			t.Errorf("config quick reference missing %q", want)
		}
	}
	quick := cliRunOK(t, work, "", "agent-read", "quickstart").Stdout
	for _, want := range []string{"Contract in 6 lines", "Everyday CLI loop", "python-standard", "js-standard"} {
		if !strings.Contains(quick, want) {
			t.Errorf("quickstart missing %q", want)
		}
	}

	// Embedded agent doc paths resolve with underscore variants; the generic
	// AGENTS template is the only embedded agent template (Cursor rule files
	// stay repository-only).
	scanUnderscore := cliRunOK(t, work, "", "agent-read", "docs/agents/workflows/scan_hardcoded.md")
	if !strings.Contains(scanUnderscore.Stdout, "# Workflow: scanner") {
		t.Fatalf("underscore embedded scan path stdout = %q", scanUnderscore.Stdout)
	}
	for _, topic := range []string{
		"docs/agents/workflows/add_message.md",
		"docs/agents/workflows/batch_translate.md",
		"docs/agents/templates/AGENTS.md",
	} {
		r := cliRunOK(t, work, "", "agent-read", topic)
		if strings.TrimSpace(r.Stdout) == "" {
			t.Fatalf("embedded path %q produced empty output", topic)
		}
	}
	agentsDoc := cliRunOK(t, work, "", "agent-read", "docs/agents/README.md")
	if !strings.Contains(agentsDoc.Stdout, "ain agent-read agent-template") {
		t.Fatalf("agents README missing generic offline template guidance")
	}
	cursorPath := cliRun(t, work, "", "agent-read", "docs/agents/templates/cursor-ai18n.mdc")
	if cursorPath.Code == 0 || !strings.Contains(cursorPath.Stderr, "unknown agent doc topic") {
		t.Fatalf("cursor template path should not be embedded: code=%d stdout=%q stderr=%q", cursorPath.Code, cursorPath.Stdout, cursorPath.Stderr)
	}

	// --list and JSON output.
	listRes := cliRunOK(t, work, "", "agent-read", "--list")
	if !strings.Contains(listRes.Stdout, "python-standard") || !strings.Contains(listRes.Stdout, "config") {
		t.Fatalf("--list output = %q", listRes.Stdout)
	}
	listJSON := cliRunOK(t, work, "", "agent-read", "--list", "--json")
	var index map[string]any
	if err := json.Unmarshal([]byte(listJSON.Stdout), &index); err != nil {
		t.Fatalf("--list --json output invalid: %v\n%s", err, listJSON.Stdout)
	}
	topics, _ := index["topics"].([]any)
	if len(topics) < 25 || index["usage"] != "ain agent-read [--list] [--json] [topic]" {
		t.Fatalf("topic index = %v", index)
	}
	docJSON := cliRunOK(t, work, "", "agent-read", "python-standard", "--json")
	var doc map[string]any
	if err := json.Unmarshal([]byte(docJSON.Stdout), &doc); err != nil {
		t.Fatalf("doc --json invalid: %v", err)
	}
	if doc["topic"] != "python-standard" || doc["kind"] != "standard" || doc["title"] == "" ||
		!strings.Contains(doc["content"].(string), "**Where:**") {
		t.Fatalf("agent-read --json document = %v", doc)
	}
	indexJSON := cliRunOK(t, work, "", "agent-read", "--json")
	if !strings.Contains(indexJSON.Stdout, `"topics"`) {
		t.Fatalf("agent-read --json index = %q", indexJSON.Stdout)
	}

	// Errors: unknown topic, empty topic, extra args remain usage errors (exit 2).
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"agent-read", "no-such-topic"}, "unknown agent doc topic \"no-such-topic\""},
		{[]string{"agent-read", "python-standard", "extra"}, "accepts at most one topic"},
		{[]string{"agent-read", "--list", "python-standard"}, "--list does not take a topic"},
		{[]string{"agent-read", ""}, "topic must not be empty"},
	} {
		r := cliRun(t, work, "", tc.args...)
		if r.Code != 2 || r.Stdout != "" || !strings.Contains(r.Stderr, tc.want) || !strings.Contains(r.Stderr, "Usage: ai18n agent-read") {
			t.Fatalf("%v code=%d stdout=%q stderr=%q, want %q", tc.args, r.Code, r.Stdout, r.Stderr, tc.want)
		}
	}
	help := cliRunOK(t, work, "", "help", "agent-read")
	for _, want := range []string{"Usage: ai18n agent-read", "agent_read", "--list", "--json", "python-standard", "js-standard", "Global flags:"} {
		if !strings.Contains(help.Stdout, want) {
			t.Errorf("help agent-read missing %q:\n%s", want, help.Stdout)
		}
	}
}
