package ai18n

import (
	"embed"
	"fmt"
	"path"
	"sort"
	"strings"
)

// Embedded authoritative docs for `ain agent-read` and the public
// AgentReadDocument API. Keeping the Markdown in docs/ as the single source of
// truth avoids duplicated standards that drift from conventions/configuration.
//
//go:embed docs/conventions.md docs/coding-i18n.md docs/configuration.md docs/frameworks.md docs/technical.md docs/faq.md docs/integration.md docs/codegen.md docs/cli.md docs/translation-tables.md docs/agents/README.md docs/agents/templates/AGENTS.md docs/agents/workflows/add-message.md docs/agents/workflows/batch-translate.md docs/agents/workflows/scan-hardcoded.md
var agentDocsFS embed.FS

// AgentTopic describes one offline agent documentation topic.
type AgentTopic struct {
	Name    string   `json:"name"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Kind    string   `json:"kind"`
	Targets []string `json:"targets,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
}

// AgentTopicIndex is the machine-readable catalog emitted by `--list --json`
// and `agent-read --json` without a topic.
type AgentTopicIndex struct {
	Usage  string       `json:"usage"`
	Topics []AgentTopic `json:"topics"`
}

// AgentDocument is one rendered or embedded offline agent document.
type AgentDocument struct {
	Topic   string   `json:"topic"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Kind    string   `json:"kind"`
	Targets []string `json:"targets,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
	Source  []string `json:"source,omitempty"`
	Content string   `json:"content"`
}

type agentStandardSpec struct {
	Topic        string
	Title        string
	Summary      string
	Heading      string
	Targets      []string
	Aliases      []string
	ConfigSample string
}

var agentStandardSpecs = []agentStandardSpec{
	{
		Topic:   "go-standard",
		Title:   "Go i18n standard (Gin, net/http, Echo, Fiber, Chi, html/template)",
		Summary: "Catalog-first Go backend rules: default go_output MessageKey/M runtime, generic go constants, handlers/templates, and scan/check workflow.",
		Heading: "### Go (",
		Targets: []string{"go", "go_runtime"},
		Aliases: []string{"golang", "go-runtime", "go-runtime-standard", "gin", "gin-standard", "echo", "echo-standard", "fiber", "fiber-standard", "chi", "chi-standard", "net-http", "html-template", "wails"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "backend/i18n/messages_gen.go",
  "go_source_dirs": ["backend", "cmd"],
  "generate": [
    { "language": "go_runtime", "output": "backend/i18n/runtime_gen.go", "package": "i18n", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "python-standard",
		Title:   "Python i18n standard (Flask, FastAPI, Django)",
		Summary: "Catalog-first Python backend rules: generated messages module/loader, response-boundary translation, no hardcoded exceptions/abort/flash literals.",
		Heading: "### Python (",
		Targets: []string{"python"},
		Aliases: []string{"py", "python3", "python-backend", "flask", "flask-standard", "fastapi", "fastapi-standard", "django", "django-standard"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "python", "output": "app/i18n/messages.py", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "js-standard",
		Title:   "JavaScript/TypeScript backend i18n standard (Express, Fastify, NestJS)",
		Summary: "Catalog-first Node/TS backend rules: generated messages/runtime loader, translate/translateKey at response boundary, no language branches or concatenation.",
		Heading: "### JavaScript / TypeScript backends",
		Targets: []string{"javascript", "typescript"},
		Aliases: []string{"js", "ts", "javascript", "typescript", "javascript-standard", "typescript-standard", "javascript-backend", "typescript-backend", "node", "nodejs", "node-standard", "express", "express-standard", "fastify", "fastify-standard", "nestjs", "nest", "nestjs-standard"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "typescript", "output": "src/i18n/messages.ts", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "react-standard",
		Title:   "React i18n standard (Next.js, Remix)",
		Summary: "Catalog-first React rules: generated constants/provider, render-time `t(...)`, no frozen module-scope copy or locale branches, SSR/hydration locale handoff.",
		Heading: "### React (",
		Targets: []string{"react"},
		Aliases: []string{"reactjs", "next", "nextjs", "next-standard", "nextjs-standard", "remix"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "frontend_source_dirs": ["frontend/src"],
  "generate": [
    { "language": "react", "output": "frontend/src/i18n/messages.ts", "message_scope": "frontend" }
  ]
}`,
	},
	{
		Topic:   "vue-standard",
		Title:   "Vue 3 i18n standard (Nuxt/Vite SSR)",
		Summary: "Catalog-first Vue rules: generated messages/runtime, template `t(...)`/I18nT keypath, no raw template copy, bounded dynamic keys, reactive locale switching.",
		Heading: "### Vue (",
		Targets: []string{"vue", "vue_runtime"},
		Aliases: []string{"vue3", "vuejs", "vue3-standard", "nuxt", "nuxt-standard", "vite", "vue-runtime", "vue-runtime-standard"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "frontend_source_dirs": ["frontend/src"],
  "generate": [
    { "language": "vue", "output": "frontend/src/i18n/messages.ts", "message_scope": "frontend" }
  ]
}`,
	},
	{
		Topic:   "angular-standard",
		Title:   "Angular i18n standard (including Angular Universal)",
		Summary: "Catalog-first Angular rules: generated constants + I18nService, template `i18n.t(...)`, TransferState/SSR locale, no locale branches in components/pipes.",
		Heading: "### Angular (",
		Targets: []string{"angular"},
		Aliases: []string{"angular-universal"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "frontend_source_dirs": ["frontend/src"],
  "generate": [
    { "language": "angular", "output": "frontend/src/i18n/messages.ts", "message_scope": "frontend" }
  ]
}`,
	},
	{
		Topic:   "swift-standard",
		Title:   "Swift/Apple i18n standard (SwiftUI, AppKit, macOS resources)",
		Summary: "Catalog-first Swift/Apple rules: generated I18n.swift runtime, `I18n.t(...)` at render time, LocalizedError, apple_strings resources and locale refresh.",
		Heading: "### Swift (",
		Targets: []string{"swift"},
		Aliases: []string{"apple", "swiftui", "appkit", "ios", "macos", "mac-standard"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "swift", "output": "macapp/Sources/App/I18n.swift", "message_scope": "frontend" },
    { "language": "apple_strings", "output": "macapp/Resources", "class": "Localizable" }
  ]
}`,
	},
	{
		Topic:   "rust-standard",
		Title:   "Rust i18n standard",
		Summary: "Catalog-first Rust rules: generated module-level constants, loader at boundary, no hardcoded handler/error copy or locale branches.",
		Heading: "### Rust (",
		Targets: []string{"rust"},
		Aliases: []string{"axum", "actix", "actix-web", "rust-backend"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "rust", "output": "src/i18n/messages.rs", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "php-standard",
		Title:   "PHP i18n standard",
		Summary: "Catalog-first PHP rules: generated constants, response-boundary translation, no hardcoded controller/view copy or locale branches.",
		Heading: "### PHP (",
		Targets: []string{"php"},
		Aliases: []string{"laravel", "laravel-standard", "php-backend"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "php", "output": "app/i18n/messages.php", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "java-standard",
		Title:   "Java i18n standard",
		Summary: "Catalog-first Java rules: generated Messages constants, descriptor/controller boundary translation, no hardcoded exceptions/DTO copy.",
		Heading: "### Java (",
		Targets: []string{"java"},
		Aliases: []string{"spring", "spring-boot", "java-backend"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "java", "output": "src/main/java/app/i18n/Messages.java", "package": "app.i18n", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "csharp-standard",
		Title:   "C# i18n standard",
		Summary: "Catalog-first C# rules: generated Messages class, middleware/handler boundary translation, no hardcoded UI/API copy or locale branches.",
		Heading: "### C# (",
		Targets: []string{"csharp"},
		Aliases: []string{"c#", "cs", "dotnet", ".net", "aspnet", "aspnet-core", "csharp-backend"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "csharp", "output": "src/I18n/Messages.cs", "namespace": "App.I18n", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "ruby-standard",
		Title:   "Ruby i18n standard",
		Summary: "Catalog-first Ruby rules: generated constants, loader/controller boundary translation, no hardcoded copy or locale branches.",
		Heading: "### Ruby (",
		Targets: []string{"ruby"},
		Aliases: []string{"rb", "rails", "ruby-on-rails"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "ruby", "output": "lib/i18n/messages.rb", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "kotlin-standard",
		Title:   "Kotlin i18n standard",
		Summary: "Catalog-first Kotlin rules: generated Messages constants, boundary translation, no hardcoded copy or locale branches.",
		Heading: "### Kotlin (",
		Targets: []string{"kotlin"},
		Aliases: []string{"kt", "ktor", "kotlin-backend"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "kotlin", "output": "src/main/kotlin/app/i18n/Messages.kt", "package": "app.i18n", "message_scope": "backend" }
  ]
}`,
	},
	{
		Topic:   "resource-standard",
		Title:   "Resource / data target i18n standard",
		Summary: "Catalog-first resource/data outputs: locale_json, locale_json_keyed, key_map, namespace_manifest, markdown/template, apple_strings; generated-only, never hand-edit.",
		Heading: "### Resource / data targets",
		Targets: []string{"locale_json", "locale_json_keyed", "key_map", "namespace_manifest", "markdown", "template", "apple_strings"},
		Aliases: []string{"resources", "resource-targets", "data-targets", "locale-json", "locale-json-keyed", "key-map", "namespace-manifest", "markdown-target", "template-target"},
		ConfigSample: `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "none",
  "generate": [
    { "language": "key_map", "output": "frontend/src/i18n/keymap.ts", "message_scope": "frontend" },
    { "language": "locale_json_keyed", "output": "frontend/src/i18n/locales/en-US.json", "locale": "en-US", "message_scope": "frontend" },
    { "language": "namespace_manifest", "output": "backend/i18n/namespaces.json" },
    { "language": "apple_strings", "output": "macapp/Resources", "class": "Localizable" }
  ]
}`,
	},
}

type agentGeneralDocSpec struct {
	Topic   string
	Title   string
	Summary string
	Kind    string
	Path    string
	Aliases []string
}

var agentGeneralDocSpecs = []agentGeneralDocSpec{
	{
		Topic:   "quickstart",
		Title:   "ai18n agent quickstart (config + CLI workflow)",
		Summary: "Start here: project contract, minimal .ai18n.json config, everyday CLI loop, dynamic-key rules, and topic map.",
		Kind:    "quickstart",
		Aliases: []string{"start", "setup", "project-setup", "getting-started", "workflow", "minimal-config"},
	},
	{
		Topic:   "config",
		Title:   "ai18n configuration quick reference",
		Summary: "Concise .ai18n.json reference: reference sample, paths/directories, scan settings, project vocabulary extensions, and generated targets.",
		Kind:    "reference",
		Aliases: []string{"config-quick", "configuration-quick", "quick-config"},
	},
	{
		Topic:   "coding-i18n",
		Title:   "i18n coding guide (practical quick reference)",
		Summary: "Day-to-day coding rules: key naming, message writing, canonical call sites, dynamic keys, reactivity/SSR, tests/CI, extensions, PR checklist.",
		Kind:    "guide",
		Path:    "docs/coding-i18n.md",
		Aliases: []string{"coding", "coding-guide", "guide", "quick-guide", "i18n-coding-guide"},
	},
	{
		Topic:   "conventions",
		Title:   "i18n conventions and placement rules (normative)",
		Summary: "Normative two-way contract: catalog ownership, canonical vs rejected shapes, per-language/framework rules, governance, scanner boundaries, checklist.",
		Kind:    "guide",
		Path:    "docs/conventions.md",
		Aliases: []string{"rules", "normative-rules", "standards"},
	},
	{
		Topic:   "configuration",
		Title:   "ai18n configuration reference (complete)",
		Summary: "Complete .ai18n.json/.yaml schema, validation rules, precedence, ignore rules, seed model, manifest schema, and per-target options.",
		Kind:    "reference",
		Path:    "docs/configuration.md",
		Aliases: []string{"config-full", "config-reference"},
	},
	{
		Topic:   "frameworks",
		Title:   "Framework wiring guide",
		Summary: "Practical wiring for Gin/net/http/Echo/Fiber/Chi, Flask/FastAPI/Django, Express/Fastify/NestJS, React, Vue, Angular.",
		Kind:    "guide",
		Path:    "docs/frameworks.md",
		Aliases: []string{"framework-guide"},
	},
	{
		Topic:   "technical",
		Title:   "Technical reference (architecture, scanner, API)",
		Summary: "Architecture, seed/tag algorithm, validation engine, scanner rule details, ignore matcher, index/watch, library API, packaging.",
		Kind:    "reference",
		Path:    "docs/technical.md",
		Aliases: []string{"architecture", "scanner-reference"},
	},
	{
		Topic:   "faq",
		Title:   "FAQ",
		Summary: "Runtime, locale switching, interpolation, plurals/formatting, SSR/hydration, dynamic keys, scanner noise, and troubleshooting answers.",
		Kind:    "reference",
		Path:    "docs/faq.md",
	},
	{
		Topic:   "integration",
		Title:   "Integration guide",
		Summary: "Full-stack Go+Vue, Python+React, Node+Angular flows, target-aware frontend validation, runtime glue, SSG/SSR, CI, and migration.",
		Kind:    "guide",
		Path:    "docs/integration.md",
	},
	{
		Topic:   "codegen",
		Title:   "Code generation and targets reference",
		Summary: "All 23 canonical targets and aliases, options, generated file shapes, runtime helpers, namespace slices, and resource outputs.",
		Kind:    "reference",
		Path:    "docs/codegen.md",
		Aliases: []string{"generation", "targets"},
	},
	{
		Topic:   "cli",
		Title:   "CLI reference",
		Summary: "Complete `ain` command reference, flags, JSON reports, exit codes, automation workflows, shell completion, and troubleshooting.",
		Kind:    "reference",
		Path:    "docs/cli.md",
		Aliases: []string{"commands", "cli-reference"},
	},
	{
		Topic:   "translation-tables",
		Title:   "Translation tables (CSV/TSV) workflow",
		Summary: "CSV/TSV export/import columns, validation rules, atomicity, batching, and AI-agent translation prompts.",
		Kind:    "workflow",
		Path:    "docs/translation-tables.md",
		Aliases: []string{"tables", "export-import"},
	},
	{
		Topic:   "agents",
		Title:   "Agent workflows guide",
		Summary: "Overview of agent templates and workflows with ai18n.",
		Kind:    "guide",
		Path:    "docs/agents/README.md",
		Aliases: []string{"agent-guide", "agent-readme"},
	},
	{
		Topic:   "agent-template",
		Title:   "AGENTS.md template",
		Summary: "Ready-to-copy AGENTS.md/CLAUDE.md-style project instructions for coding agents using ai18n.",
		Kind:    "template",
		Path:    "docs/agents/templates/AGENTS.md",
		Aliases: []string{"agents-template", "agents-md", "template-agents"},
	},
	{
		Topic:   "add-message",
		Title:   "Workflow: add a message",
		Summary: "Step-by-step agent workflow for adding catalog copy with `ain add` and updating code/generated files.",
		Kind:    "workflow",
		Path:    "docs/agents/workflows/add-message.md",
		Aliases: []string{"workflow-add-message"},
	},
	{
		Topic:   "batch-translate",
		Title:   "Workflow: batch translate",
		Summary: "Step-by-step agent workflow for exporting, translating, and importing CSV/TSV translation tables safely.",
		Kind:    "workflow",
		Path:    "docs/agents/workflows/batch-translate.md",
		Aliases: []string{"workflow-batch-translate"},
	},
	{
		Topic:   "scan-hardcoded",
		Title:   "Workflow: scan and migrate hardcoded copy",
		Summary: "Step-by-step agent workflow for `ain scan`, catalog migration, bounded keys, strict gates, and exception review.",
		Kind:    "workflow",
		Path:    "docs/agents/workflows/scan-hardcoded.md",
		Aliases: []string{"workflow-scan-hardcoded"},
	},
}

// NormalizeAgentTopic canonicalizes a user-supplied topic/alias for lookup.
func NormalizeAgentTopic(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "\\", "/")
	s = path.Clean(s)
	if s == "." {
		return ""
	}
	for strings.HasPrefix(s, "./") {
		s = strings.TrimPrefix(s, "./")
		s = strings.TrimLeft(s, "/ ")
	}
	s = strings.Trim(s, "/")
	s = strings.TrimPrefix(s, "docs/")
	s = strings.Trim(s, "/")
	s = strings.TrimSuffix(s, ".md")
	s = strings.Trim(s, "/")
	// Normalize `_`/spaces and repeated separators before path mapping so
	// embedded doc paths such as docs/agents/workflows/scan_hardcoded.md
	// resolve the same as their hyphenated forms.
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	s = strings.Trim(s, "-")
	if mapped, ok := agentDocPathTopics[s]; ok {
		s = mapped
	}
	return s
}

// agentDocPathTopics maps embedded repository-relative doc paths (after
// docs/ and .md stripping) to their agent-read topics.
var agentDocPathTopics = map[string]string{
	"agents/readme":                    "agents",
	"agents/templates/agents":          "agent-template",
	"agents/workflows/add-message":     "add-message",
	"agents/workflows/batch-translate": "batch-translate",
	"agents/workflows/scan-hardcoded":  "scan-hardcoded",
}

func agentStandardAliases(spec agentStandardSpec) []string {
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		n := NormalizeAgentTopic(raw)
		if n == "" || n == spec.Topic || seen[n] {
			return
		}
		seen[n] = true
		out = append(out, n)
	}
	for _, alias := range spec.Aliases {
		add(alias)
	}
	for _, target := range spec.Targets {
		add(target)
		add(target + "-standard")
	}
	sort.Strings(out)
	return out
}

func agentGeneralAliases(spec agentGeneralDocSpec) []string {
	seen := map[string]bool{}
	var out []string
	for _, alias := range spec.Aliases {
		n := NormalizeAgentTopic(alias)
		if n == "" || n == spec.Topic || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func agentStandardTopic(spec agentStandardSpec) AgentTopic {
	return AgentTopic{
		Name:    spec.Topic,
		Title:   spec.Title,
		Summary: spec.Summary,
		Kind:    "standard",
		Targets: append([]string(nil), spec.Targets...),
		Aliases: agentStandardAliases(spec),
	}
}

func agentGeneralTopic(spec agentGeneralDocSpec) AgentTopic {
	return AgentTopic{
		Name:    spec.Topic,
		Title:   spec.Title,
		Summary: spec.Summary,
		Kind:    spec.Kind,
		Aliases: agentGeneralAliases(spec),
	}
}

// AgentTopics returns the sorted catalog of offline agent-read topics.
func AgentTopics() []AgentTopic {
	topics := make([]AgentTopic, 0, len(agentStandardSpecs)+len(agentGeneralDocSpecs))
	for _, spec := range agentStandardSpecs {
		topics = append(topics, agentStandardTopic(spec))
	}
	for _, spec := range agentGeneralDocSpecs {
		topics = append(topics, agentGeneralTopic(spec))
	}
	sort.Slice(topics, func(i, j int) bool { return topics[i].Name < topics[j].Name })
	return topics
}

// AgentTopicIndexInfo returns the JSON-ready topic catalog metadata.
func AgentTopicIndexInfo() AgentTopicIndex {
	return AgentTopicIndex{
		Usage:  "ain agent-read [--list] [--json] [topic]",
		Topics: AgentTopics(),
	}
}

func agentHeadingLevel(line string) int {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n == 0 || n >= len(line) || line[n] != ' ' {
		return 0
	}
	return n
}

func agentSectionBody(markdown, headingPrefix string) (string, error) {
	lines := strings.Split(markdown, "\n")
	start := -1
	level := 0
	for i, line := range lines {
		if strings.HasPrefix(line, headingPrefix) {
			start = i
			level = agentHeadingLevel(line)
			break
		}
	}
	if start < 0 {
		return "", fmt.Errorf("heading %q not found", headingPrefix)
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if lv := agentHeadingLevel(lines[i]); lv > 0 && lv <= level {
			end = i
			break
		}
	}
	return strings.TrimSpace(strings.Join(lines[start+1:end], "\n")), nil
}

func agentDocFile(path string) (string, error) {
	raw, err := agentDocsFS.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("embedded doc %s: %w", path, err)
	}
	return string(raw), nil
}

func agentFirstJSONSample(markdown string) string {
	const fence = "```json"
	start := strings.Index(markdown, fence)
	if start < 0 {
		return ""
	}
	start += len(fence)
	end := strings.Index(markdown[start:], "```")
	if end < 0 {
		return ""
	}
	return strings.TrimSpace(markdown[start : start+end])
}

func agentConfigSentence(scope string) string {
	switch scope {
	case "frontend":
		return "frontend UI copy (Vue/React/Angular)"
	case "backend":
		return "backend/API copy"
	default:
		return "UI/API copy"
	}
}

func agentStandardScope(spec agentStandardSpec) string {
	name := spec.Topic
	switch name {
	case "react-standard", "vue-standard", "angular-standard":
		return "frontend"
	case "swift-standard":
		return "frontend"
	case "resource-standard":
		return "resource/data"
	default:
		return "backend"
	}
}

func buildAgentStandardDocument(spec agentStandardSpec) (AgentDocument, error) {
	conventions, err := agentDocFile("docs/conventions.md")
	if err != nil {
		return AgentDocument{}, err
	}
	nonNeg, err := agentSectionBody(conventions, "## Non-negotiable rules (all stacks)")
	if err != nil {
		return AgentDocument{}, err
	}
	targetRules, err := agentSectionBody(conventions, spec.Heading)
	if err != nil {
		return AgentDocument{}, err
	}
	rejected, err := agentSectionBody(conventions, "## Rejected patterns (refactor instead of relying on the scanner)")
	if err != nil {
		return AgentDocument{}, err
	}
	checklist, err := agentSectionBody(conventions, "## Code-review checklist")
	if err != nil {
		return AgentDocument{}, err
	}
	scope := agentStandardScope(spec)
	exampleScope := "backend"
	if scope == "frontend" {
		exampleScope = "frontend"
	}
	var b strings.Builder
	b.WriteString("# " + spec.Title + "\n\n")
	b.WriteString(spec.Summary + "\n\n")
	b.WriteString("Canonical codegen target(s): " + strings.Join(spec.Targets, ", ") + ".\n")
	if spec.Topic == "swift-standard" {
		b.WriteString("Apple `.lproj` resource output (`apple_strings`) is owned by `ain agent-read resource-standard` and is included in the config sample below.\n")
	}
	b.WriteString("> Offline agent reference composed from embedded `docs/conventions.md` (coding examples: `ain agent-read coding-i18n`).\n")
	b.WriteString("> Full context: `ain agent-read conventions`, `ain agent-read coding-i18n`, `ain agent-read config`.\n\n")
	b.WriteString("## Non-negotiable rules (all stacks)\n\n")
	b.WriteString(nonNeg + "\n\n")
	b.WriteString("## Target rules (" + spec.Topic + ")\n\n")
	b.WriteString(targetRules + "\n\n")
	b.WriteString("## Rejected patterns (refactor instead of relying on the scanner)\n\n")
	b.WriteString(rejected + "\n\n")
	b.WriteString("## Code-review checklist\n\n")
	b.WriteString(checklist + "\n\n")
	b.WriteString("## Agent CLI workflow\n\n")
	b.WriteString("1. Inspect project config/status first: `ain status --json` and `ain doctor --json`; if no project exists, `ain init --source-locale en-US` (then add targets/config).\n")
	if spec.Topic == "resource-standard" {
		b.WriteString("2. Add copy consumed by resource/data targets to the catalog with an explicit dotted key and owning scope (resource-only entries use `--usage resource`); generated locale/key-map/template/Apple resource files are outputs, never hand-edited sources:\n")
		b.WriteString("   `ain add \"Save changes\" --key common.save_changes --scope frontend --namespace common --usage resource --description \"...\"` (omit `--usage resource` when regular UI/API call sites also use the message; add `--translation zh-CN=...` when reviewed).\n")
	} else if spec.Topic == "swift-standard" {
		b.WriteString("2. Add Swift/Apple UI copy (and Info.plist/.lproj resource copy, using `--strings-key` for Info.plist entries) to the catalog, never as source literals:\n")
		b.WriteString("   `ain add \"Save changes\" --key common.save_changes --scope frontend --namespace common --description \"...\"` (add `--translation zh-CN=...` when reviewed).\n")
	} else {
		b.WriteString("2. Add " + agentConfigSentence(scope) + " to the catalog, never as source literals:\n")
		b.WriteString("   `ain add \"Save changes\" --key common.save_changes --scope " + exampleScope + " --namespace common --description \"...\"` (add `--translation zh-CN=...` when reviewed).\n")
	}
	b.WriteString("3. Refresh generated files, locale scaffolds, and usage locations: `ain update --json`.\n")
	b.WriteString("4. Gate: `ain check --json`; when `scan_dirs` are configured run `ain scan --strict --json` and fix real findings in code/catalog (narrow exceptions only).\n")
	b.WriteString("5. Before pruning dead keys inspect `ain check --json` or `unused_keys`, then run `ain remove --prune-unused --dry-run --json`; execute `ain remove --prune-unused` only after review.\n")
	b.WriteString("6. Refresh and re-run `ain check --json` after edits; never hand-edit generated outputs or manifest/locale files.\n\n")
	b.WriteString("## Bounded dynamic keys and project extensions\n\n")
	b.WriteString("- Prefer generated constants or exact semantic-key literals. When a key must be dynamic, use only bounded template-literal or `+` concatenation shapes (`t(\x60views.kind.${kind}\x60)`, `t(\"views.kind.\" + kind)`); opaque runtime-prefix helpers are not inferred.\n")
	b.WriteString("- Use inline literal unions or unannotated `const` literal/literal-only ternary initializers to narrow keys; ambiguous shapes fall back to wildcard protection, so inspect prune dry-runs.\n")
	b.WriteString("- Project vocabulary only: `scan_mixed_units_add/remove`, `scan_copy_attributes_add/remove`, `frontend_key_callers_add` in `.ai18n.json` (see `ain agent-read config`); do not add project-specific scanner special cases or parallel translations.\n\n")
	b.WriteString("## Minimal configuration example\n\n```json\n" + spec.ConfigSample + "\n```\n\n")
	b.WriteString("## Related agent docs\n\n")
	b.WriteString("- `ain agent-read quickstart` — config + CLI loop\n")
	b.WriteString("- `ain agent-read coding-i18n` — practical coding rules and examples\n")
	b.WriteString("- `ain agent-read config` — configuration quick reference\n")
	b.WriteString("- `ain agent-read frameworks` — framework wiring examples\n")
	b.WriteString("- `ain agent-read conventions` — full normative rules\n")
	b.WriteString("- `ain agent-read --list --json` — machine-readable topic catalog\n")
	return AgentDocument{
		Topic:   spec.Topic,
		Title:   spec.Title,
		Summary: spec.Summary,
		Kind:    "standard",
		Targets: append([]string(nil), spec.Targets...),
		Aliases: agentStandardAliases(spec),
		Source:  []string{"docs/conventions.md"},
		Content: b.String(),
	}, nil
}

const agentMinimalConfigSample = `{
  "schema_version": 1,
  "source_locale": "en-US",
  "manifest": "backend/i18n/manifest.json",
  "locales": "backend/i18n/locales",
  "go_output": "backend/i18n/messages_gen.go",
  "go_source_dirs": ["backend", "cmd"]
}`

func buildAgentConfigQuickDocument() (AgentDocument, error) {
	configuration, err := agentDocFile("docs/configuration.md")
	if err != nil {
		return AgentDocument{}, err
	}
	sample := agentFirstJSONSample(configuration)
	var b strings.Builder
	b.WriteString("# ai18n configuration quick reference\n\n")
	b.WriteString("Reference `.ai18n.json` sample embedded from `docs/configuration.md` (includes optional fields; the minimal config needs `schema_version` and `source_locale`, with paths/`go_output` optional defaults):\n\n```json\n" + sample + "\n```\n\n")
	b.WriteString("## Required / common fields\n\n")
	b.WriteString("- `schema_version`: `1` (required).\n")
	b.WriteString("- `source_locale`: primary locale tag (set by `ain init --source-locale en-US`; no default).\n")
	b.WriteString("- `manifest` / `locales`: catalog paths (default `backend/i18n/manifest.json` and `backend/i18n/locales`).\n")
	b.WriteString("- `go_output`: generated Go MessageKey path (default `backend/i18n/messages_gen.go`; `\"none\"` disables it).\n")
	b.WriteString("- `go_source_dirs` / `frontend_source_dirs`: source roots scanned by `update`/`check` for usages (set `frontend_source_dirs`, e.g. `[\"frontend/src\"]`, before relying on `check`).\n")
	b.WriteString("- `scan_dirs`: roots for `ain scan` (default project root); `scan_ignore`, `scan_allowlist`, `scan_ignore_kinds`, `generated_file_patterns` tune findings without suppressing user copy.\n")
	b.WriteString("- `ignore`: shared gitignore-like paths for scanning/index/watch; `generated_version` pins provenance; `placeholder_order`: `strict` (default) or `any`; `unused_threshold` gates dead entries.\n")
	b.WriteString("- `scan_swift_multiline`: opt-in Swift multiline/raw string scanning.\n")
	b.WriteString("- `scan_mixed_units_add` / `scan_mixed_units_remove`: project mixed-text unit tokens (letters; lowercased on use; remove wins; e.g. `min` removal or `pace` addition; built-ins already include `mmol`, `mmHg`, `mL`, `spO2`, compound units).\n")
	b.WriteString("- `scan_copy_attributes_add` / `scan_copy_attributes_remove`: copy-like Vue/JSX attribute names (bare or `:`/`v-bind:` prefix; suffix matching applies; remove wins).\n")
	b.WriteString("- `frontend_key_callers_add`: extra static key-call callees (`translateKey`, `i18n.translate`; identifiers/dotted names, no regexes).\n")
	b.WriteString("- `generate`: array of `{ \"language\", \"output\", ... }` codegen targets (required `language`/`output`; filters `message_scope`, `message_namespace`, `message_keys`, `message_keys_file`, `exclude_shared`; `locale`, `package`, `namespace`, `class`, `runtime_import`, `locale_dirs` as applicable).\n")
	b.WriteString("- `strict_keys`: boolean strict semantic-key enforcement for writes (CLI default true; library `ai18n.New` defaults false for compatibility and `false` restores legacy explicit keys for old automation); `nonconforming_key_count`/`nonconforming_keys` are always exposed by `check --json` and `doctor --json` (`0`/`[]` when clean; reserved `default.` is enforced at write time and read-only diagnostics validate grammar only) with a non-fatal doctor warning.\n")
	b.WriteString("- `key_max_length`: bounds the auto-derived slug portion after the fixed `default.` namespace (`8..64`; explicit `--key` never truncated). Reserved `default.*` messages persist an optional `identifier_slug` manifest field (1–64 lowercase Unicode letters/digits/underscore runes, at most 8 non-empty underscore-separated words, no leading/trailing/double underscores, allowed only with `default.*` keys) so generated variable names stay stable across `edit-source`, `key_max_length` changes, collision transitions, and original Unicode source slugs; manifests containing `identifier_slug` are written as `schema_version: 3` so older binaries reject them instead of dropping the field; `ain add`/`update`/`convert`/`merge` backfill it and `edit-source`/`set-source-locale` capture it before source changes. Legacy manifests without `identifier_slug` use structural remainder fallback (mixed digit/letter collision suffix stripping with 6/7-hex forms only at configured limits 8/9, leading `item_` prefix stripping for sanitized/truncated glued-numeric keys, non-sanitized source-matching truncated keys preserved); prefer explicit semantic keys outside `default.` and migrate legacy `default.*` keys.\n")
	b.WriteString("- `metadata_comments`: `.i18n` comments `off|compact|duplicates|all`; `locale_format`/`locale_layout`/`locale_order` control `.i18n` output; `watch_interval` for `ain watch`.\n\n")
	b.WriteString("## Related docs\n\n")
	b.WriteString("- Full schema and validation rules: `ain agent-read configuration`.\n")
	b.WriteString("- Target registry and aliases: `ain agent-read codegen`.\n")
	b.WriteString("- Workflow: `ain agent-read quickstart`; coding rules: `ain agent-read coding-i18n`.\n")
	b.WriteString("- Config errors fail before edits; after changing config run `ain update --json` then `ain check --json`.\n")
	spec, _ := findAgentGeneralDoc("config")
	return AgentDocument{
		Topic:   "config",
		Title:   spec.Title,
		Summary: spec.Summary,
		Kind:    spec.Kind,
		Aliases: agentGeneralAliases(spec),
		Source:  []string{"docs/configuration.md"},
		Content: b.String(),
	}, nil
}

func buildAgentQuickstartDocument() (AgentDocument, error) {
	var b strings.Builder
	b.WriteString("# ai18n agent quickstart\n\n")
	b.WriteString("Use this first when working in a project that uses the `ain` CLI and `.ai18n.json` config.\n\n")
	b.WriteString("## Contract in 6 lines\n\n")
	b.WriteString("- The catalog (`manifest` + `locales`) is the single source of user-facing copy; source files must not keep hardcoded copy.\n")
	b.WriteString("- Add/edit copy with `ain add --key <domain>.<purpose>` / `ain edit-source` / `ain set`; regenerate with `ain update`; commit generated outputs (never hand-edit generated files). Every key must be a dotted hierarchical path with lowercase snake_case segments (even `yes` -> `default_language.yes` or `common.yes`); bare/camelCase keys and glued trailing-numeric segments (`label1`/`trailing1`) are forbidden for new copy. CLI adds reject invalid explicit keys and tag-targeted renames by default (`--allow-legacy-key` or config `strict_keys: false` opts out for legacy migration); omitting `--key` auto-derives a conforming `default.<source_slug>` key. Existing legacy keys stay readable; `ain check --json`/`ain doctor --json` always expose `nonconforming_key_count`/`nonconforming_keys` (`0`/`[]` when clean; reserved `default.` is enforced at write time and read-only diagnostics validate grammar only), and `ain doctor` warns with migration guidance. Batch JSON may be an inline argument or `-` stdin as well as a file path.\n")
	b.WriteString("- Call the generated constants or semantic keys through the stack runtime (`t(...)`, `i18n.t(...)`, `I18n.t(...)`, `translate(...)`) at render/response time.\n")
	b.WriteString("- Never write language branches/maps (`lang === 'zh' ? '中文' : 'English'`), translated fragments/concatenation, or a parallel gettext/vue-i18n/i18next/.strings catalog.\n")
	b.WriteString("- Dynamic keys are allowed only in bounded shapes (`t(\x60views.kind.${kind}\x60)`, `t(\"views.kind.\" + kind)`); prefer constants/exact semantic keys and narrow with inline literal unions/const literals.\n")
	b.WriteString("- Gate with `ain check --json` and `ain scan --strict --json` (when configured); inspect `ain remove --prune-unused --dry-run --json` before pruning.\n\n")
	b.WriteString("## Everyday CLI loop\n\n```sh\nain status --json\nain add \"Save changes\" --key common.save_changes --scope frontend --namespace common --description \"...\" --translation zh-CN=保存更改\nain update --json\nain check --json\nain scan --strict --json\nain remove --prune-unused --dry-run --json\nain agent-read python-standard      # or js-standard, vue-standard, react-standard, go-standard, config, ...\n```\n\n")
	b.WriteString("## Minimal `.ai18n.json` shape\n\n```json\n" + agentMinimalConfigSample + "\n```\n\n")
	b.WriteString("A fuller reference sample with optional scan/codegen fields is in `ain agent-read config`.\n\n")
	b.WriteString("See `ain agent-read config` for field summary and `ain agent-read configuration` for the complete schema/validation. Project-specific vocabulary belongs in config (`scan_mixed_units_add/remove`, `scan_copy_attributes_add/remove`, `frontend_key_callers_add`), not in scanner special cases.\n\n")
	b.WriteString("## Stack standards\n\n")
	for _, spec := range agentStandardSpecs {
		b.WriteString("- `ain agent-read " + spec.Topic + "` — " + spec.Title + "\n")
	}
	b.WriteString("\n## Documentation topics\n\n")
	for _, spec := range agentGeneralDocSpecs {
		if spec.Topic == "quickstart" || spec.Topic == "config" {
			continue
		}
		b.WriteString("- `ain agent-read " + spec.Topic + "` — " + spec.Title + "\n")
	}
	spec, _ := findAgentGeneralDoc("quickstart")
	return AgentDocument{
		Topic:   "quickstart",
		Title:   spec.Title,
		Summary: spec.Summary,
		Kind:    spec.Kind,
		Aliases: agentGeneralAliases(spec),
		Source:  []string{"docs/coding-i18n.md", "docs/configuration.md"},
		Content: b.String(),
	}, nil
}

// AgentIndexMarkdown returns the no-argument topic index for `ain agent-read`.
func AgentIndexMarkdown() string {
	var b strings.Builder
	b.WriteString("# ai18n agent docs\n\n")
	b.WriteString("`ain agent-read [topic]` prints embedded, offline Markdown to stdout; `--json` returns structured content. No project config or network is required. With no topic, or the pseudo topics `index`, `list`, `help`, or `agent-docs`, it prints this index.\n\n")
	b.WriteString("## Start here\n\n")
	b.WriteString("- `ain agent-read quickstart` — contract, minimal config, CLI loop (start here)\n")
	b.WriteString("- `ain agent-read coding-i18n` — practical coding conventions with examples\n")
	b.WriteString("- `ain agent-read <stack>-standard` — focused rules for one stack (examples: `python-standard`, `js-standard`, `go-standard`, `react-standard`, `vue-standard`, `swift-standard`)\n")
	b.WriteString("- `ain agent-read config` — concise `.ai18n.json` reference; `ain agent-read configuration` — complete schema\n")
	b.WriteString("- `ain agent-read --list --json` — machine-readable topic catalog\n\n")
	b.WriteString("## Everyday CLI loop\n\n```sh\nain status --json\nain add \"Save changes\" --key common.save_changes --scope frontend --namespace common --description \"...\"\nain update --json\nain check --json\nain scan --strict --json\nain remove --prune-unused --dry-run --json\n```\n\n")
	b.WriteString("## Topics\n\n")
	topics := AgentTopics()
	for _, topic := range topics {
		b.WriteString("- `" + topic.Name + "` — " + topic.Title + "\n")
	}
	b.WriteString("\nUse `ain agent-read <topic> --json` for `{topic,title,summary,kind,targets,aliases,source,content}`.\n")
	return b.String()
}

func findAgentStandard(topic string) (agentStandardSpec, bool) {
	for _, spec := range agentStandardSpecs {
		if spec.Topic == topic {
			return spec, true
		}
		for _, alias := range agentStandardAliases(spec) {
			if alias == topic {
				return spec, true
			}
		}
	}
	return agentStandardSpec{}, false
}

func findAgentGeneralDoc(topic string) (agentGeneralDocSpec, bool) {
	for _, spec := range agentGeneralDocSpecs {
		if spec.Topic == topic {
			return spec, true
		}
		for _, alias := range agentGeneralAliases(spec) {
			if alias == topic {
				return spec, true
			}
		}
	}
	return agentGeneralDocSpec{}, false
}

// AgentReadDocument resolves a topic/alias and returns its offline document.
// Topic matching is case-insensitive, accepts `_`/`-` equivalence, optional
// trailing `/`, `.md`, `docs/`, relative `./`/`.\\` prefixes, cleaned
// interior `./`/`..` path segments, and mapped embedded doc paths, and returns
// an error for unknown topics.
func AgentReadDocument(topic string) (AgentDocument, error) {
	norm := NormalizeAgentTopic(topic)
	if norm == "" || norm == "index" || norm == "list" || norm == "help" || norm == "agent-docs" {
		return AgentDocument{
			Topic:   "index",
			Title:   "ai18n agent docs",
			Summary: "Offline topic catalog and start-here guide for `ain agent-read`.",
			Kind:    "index",
			Content: AgentIndexMarkdown(),
		}, nil
	}
	if spec, ok := findAgentStandard(norm); ok {
		return buildAgentStandardDocument(spec)
	}
	if spec, ok := findAgentGeneralDoc(norm); ok {
		switch spec.Topic {
		case "quickstart":
			return buildAgentQuickstartDocument()
		case "config":
			return buildAgentConfigQuickDocument()
		}
		content, err := agentDocFile(spec.Path)
		if err != nil {
			return AgentDocument{}, err
		}
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		return AgentDocument{
			Topic:   spec.Topic,
			Title:   spec.Title,
			Summary: spec.Summary,
			Kind:    spec.Kind,
			Aliases: agentGeneralAliases(spec),
			Source:  []string{spec.Path},
			Content: content,
		}, nil
	}
	return AgentDocument{}, fmt.Errorf("unknown agent doc topic %q (run `ain agent-read --list` or `ain agent-read` for available topics)", topic)
}
