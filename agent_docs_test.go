package ai18n

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAgentTopicsUniqueAndResolvable(t *testing.T) {
	topics := AgentTopics()
	if len(topics) < 25 {
		t.Fatalf("AgentTopics count = %d, want standards + guides", len(topics))
	}
	seen := map[string]string{}
	for _, topic := range topics {
		if topic.Name == "" || topic.Title == "" || topic.Summary == "" || topic.Kind == "" {
			t.Errorf("incomplete topic metadata: %+v", topic)
		}
		for _, name := range append([]string{topic.Name}, topic.Aliases...) {
			if prev, ok := seen[name]; ok {
				t.Errorf("topic alias %q collides between %q and %q", name, prev, topic.Name)
			}
			seen[name] = topic.Name
		}
	}
	for _, topic := range topics {
		doc, err := AgentReadDocument(topic.Name)
		if err != nil {
			t.Errorf("AgentReadDocument(%q): %v", topic.Name, err)
			continue
		}
		if doc.Topic != topic.Name || doc.Title != topic.Title || doc.Summary != topic.Summary || doc.Kind != topic.Kind || strings.TrimSpace(doc.Content) == "" {
			t.Errorf("document metadata mismatch for %q: %+v", topic.Name, doc)
		}
		if strings.Join(doc.Aliases, ",") != strings.Join(topic.Aliases, ",") {
			t.Errorf("document aliases mismatch for %q: doc=%v topic=%v", topic.Name, doc.Aliases, topic.Aliases)
		}
		for _, alias := range topic.Aliases {
			aliasDoc, err := AgentReadDocument(alias)
			if err != nil {
				t.Errorf("alias %q: %v", alias, err)
				continue
			}
			if aliasDoc.Topic != topic.Name {
				t.Errorf("alias %q resolved to %q, want %q", alias, aliasDoc.Topic, topic.Name)
			}
		}
	}
}

func TestAgentStandardDocumentsComplete(t *testing.T) {
	for _, spec := range agentStandardSpecs {
		if !json.Valid([]byte(spec.ConfigSample)) {
			t.Errorf("%s config sample is not valid JSON", spec.Topic)
		}
		doc, err := AgentReadDocument(spec.Topic)
		if err != nil {
			t.Fatalf("%s: %v", spec.Topic, err)
		}
		required := []string{
			"## Non-negotiable rules (all stacks)",
			"## Target rules (" + spec.Topic + ")",
			"## Rejected patterns", "## Code-review checklist",
			"## Agent CLI workflow", "## Bounded dynamic keys and project extensions",
			"## Minimal configuration example", "## Related agent docs",
			"ain add ", "ain update --json", "ain check --json", "ain remove --prune-unused --dry-run --json",
			"default_language.yes", "bare keys are forbidden",
		}
		if spec.Topic != "resource-standard" {
			required = append(required, "**Where:**", "**How", "**Forbidden:**")
		} else {
			for _, target := range []string{"locale_json", "locale_json_keyed", "key_map", "namespace_manifest", "markdown", "template", "apple_strings"} {
				required = append(required, "**`"+target+"`:**")
			}
		}
		for _, want := range required {
			if !strings.Contains(doc.Content, want) {
				t.Errorf("%s document missing %q", spec.Topic, want)
			}
		}
		if strings.Contains(doc.Content, "\\`") {
			t.Errorf("%s document contains escaped backticks", spec.Topic)
		}
		if len(doc.Source) != 1 || doc.Source[0] != "docs/conventions.md" {
			t.Errorf("%s source = %v, want docs/conventions.md only", spec.Topic, doc.Source)
		}
	}
}

func TestAgentDocNormalizationAndDynamicTopics(t *testing.T) {
	cases := map[string]string{
		"python-standard":     "python-standard",
		"python_standard/":    "python-standard",
		"PYTHON_STANDARD":     "python-standard",
		"python":              "python-standard",
		"js-standard":         "js-standard",
		"typescript-standard": "js-standard",
		"docs/conventions.md": "conventions",
		"coding_i18n/":        "coding-i18n",
		"config":              "config",
		"configuration.md":    "configuration",
		"quickstart":          "quickstart",
		"workflow":            "quickstart",
		"agents-md":           "agent-template",
		"scan_hardcoded":      "scan-hardcoded",
		"docs/agents/workflows/scan_hardcoded.md":  "scan-hardcoded",
		"docs/agents/workflows/add_message.md":     "add-message",
		"docs/agents/workflows/batch_translate.md": "batch-translate",
		"docs/agents/templates/AGENTS.md":          "agent-template",
		"resource-targets":                         "resource-standard",
		"index":                                    "index",
		"list":                                     "index",
		"help":                                     "index",
		"agent-docs":                               "index",
		"agent_docs/":                              "index",
		"docs/python_standard.md":                  "python-standard",
		"  Vue_Standard/  ":                        "vue-standard",
		"apple_strings":                            "resource-standard",
		"minimal-config":                           "quickstart",
		"./docs/coding-i18n.md":                    "coding-i18n",
		"./coding-i18n":                            "coding-i18n",
		`.\docs\coding-i18n.md`:                    "coding-i18n",
		"././docs/vue_standard.md/":                "vue-standard",
	}
	for input, want := range cases {
		doc, err := AgentReadDocument(input)
		if err != nil {
			t.Errorf("AgentReadDocument(%q): %v", input, err)
			continue
		}
		if doc.Topic != want {
			t.Errorf("AgentReadDocument(%q).Topic = %q, want %q", input, doc.Topic, want)
		}
	}
	index := AgentIndexMarkdown()
	for _, want := range []string{"python-standard", "js-standard", "quickstart", "coding-i18n", "config", "pseudo topics", "summary", "common.save_changes"} {
		if !strings.Contains(index, want) {
			t.Errorf("index missing %q", want)
		}
	}
	if AgentTopicIndexInfo().Usage != "ain agent-read [--list] [--json] [topic]" {
		t.Errorf("usage = %q", AgentTopicIndexInfo().Usage)
	}
	configDoc, err := AgentReadDocument("config")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"scan_mixed_units_add", "scan_mixed_units_remove",
		"scan_copy_attributes_add", "frontend_key_callers_add",
		"generate", "source_locale", "frontend_source_dirs",
		"strict_keys", "key_max_length",
	} {
		if !strings.Contains(configDoc.Content, want) {
			t.Errorf("config quick doc missing %q", want)
		}
	}
	for _, topic := range []string{"python-standard", "vue-standard", "quickstart", "coding-i18n", "conventions", "add-message"} {
		d, err := AgentReadDocument(topic)
		if err != nil {
			t.Fatalf("AgentReadDocument(%s): %v", topic, err)
		}
		if !strings.Contains(d.Content, "default_language.yes") && !strings.Contains(d.Content, "dotted") {
			t.Errorf("%s doc missing strict dotted key rule", topic)
		}
	}
	if _, err := AgentReadDocument("no-such-topic"); err == nil || !strings.Contains(err.Error(), "unknown agent doc topic") {
		t.Fatalf("unknown topic error = %v", err)
	}
}
