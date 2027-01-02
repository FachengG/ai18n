package codegen

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCodegenRegistryCoversTargetsAndDocs(t *testing.T) {
	wantSupported := "go, go_runtime, namespace_manifest, python, javascript, typescript, react, vue, angular, rust, php, java, csharp, ruby, kotlin, swift, apple_strings, key_map, locale_json, locale_json_keyed, markdown, template, vue_runtime"
	if got := SupportedLanguages(); got != wantSupported {
		t.Fatalf("SupportedLanguages() = %q, want %q", got, wantSupported)
	}
	for _, def := range TargetDefs() {
		if canon, ok := Canonical(def.Canonical); !ok || canon != def.Canonical {
			t.Fatalf("canonical %q failed lookup", def.Canonical)
		}
		for _, alias := range def.Aliases {
			if canon, ok := Canonical(alias); !ok || canon != def.Canonical {
				t.Fatalf("alias %q did not map to %q (got %q, %v)", alias, def.Canonical, canon, ok)
			}
		}
	}
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "codegen.md"))
	if err != nil {
		t.Fatalf("read docs/codegen.md: %v", err)
	}
	for _, def := range TargetDefs() {
		if !strings.Contains(string(docs), "`"+def.Canonical+"`") {
			t.Fatalf("docs/codegen.md does not mention target %q", def.Canonical)
		}
		for _, alias := range def.Aliases {
			if !strings.Contains(string(docs), "`"+alias+"`") {
				t.Fatalf("docs/codegen.md does not mention alias %q of %q", alias, def.Canonical)
			}
		}
	}
	if got := Aliases(); !strings.HasPrefix(got, "js, ts, cs, c#, rb, kt") {
		t.Fatalf("Aliases() = %q, want common short aliases first", got)
	}
	if len(AliasesList()) != 13 {
		t.Fatalf("AliasesList() = %v, want 13 aliases", AliasesList())
	}
	for _, tc := range []struct {
		lang string
		want bool
	}{
		{"ts", true}, {"vue-runtime", true},
		{"go-runtime", false}, {"apple-strings", false}, {"key-map", false}, {"go", false}, {"rust", false},
	} {
		if got := IsFrontend(tc.lang); got != tc.want {
			t.Errorf("IsFrontend(%q) = %v, want %v", tc.lang, got, tc.want)
		}
	}
	for _, tc := range []struct {
		lang string
		want bool
	}{{"go", true}, {"go-runtime", true}, {"python", false}} {
		if got := IsGo(tc.lang); got != tc.want {
			t.Errorf("IsGo(%q) = %v, want %v", tc.lang, got, tc.want)
		}
	}
	for _, tc := range []struct {
		lang string
		want string
	}{
		{"javascript", "web"}, {"js", "web"}, {"swift", "swift"},
		{"key-map", "web"}, {"namespace-manifest", "web"}, {"locale-json", "web"},
		{"go", ""}, {"python", ""}, {"apple-strings", ""},
	} {
		if got := FrontendCategory(tc.lang); got != tc.want {
			t.Errorf("FrontendCategory(%q) = %q, want %q", tc.lang, got, tc.want)
		}
	}
	for _, tc := range []struct {
		lang string
		want bool
	}{{"go", true}, {"c#", true}, {"kotlin", true}, {"go-runtime", false}, {"key-map", false}} {
		if got := AllowsOriginalIdentifiers(tc.lang); got != tc.want {
			t.Errorf("AllowsOriginalIdentifiers(%q) = %v, want %v", tc.lang, got, tc.want)
		}
	}
	for _, tc := range []struct {
		lang string
		want bool
	}{{"apple_strings", true}, {"apple-strings", true}, {"key-map", true}, {"locale-json-keyed", true}, {"markdown", true}, {"go", false}} {
		if got := IsResource(tc.lang); got != tc.want {
			t.Errorf("IsResource(%q) = %v, want %v", tc.lang, got, tc.want)
		}
	}
}

func TestCodegenRegistryExhaustiveConsistency(t *testing.T) {
	defs := TargetDefs()
	if len(defs) != 23 {
		t.Fatalf("len(TargetDefs()) = %d, want 23 canonical targets", len(defs))
	}
	canonicalSet := map[string]bool{}
	lookup := map[string]string{} // language name -> canonical target
	aliasSet := map[string]bool{}
	for _, def := range defs {
		if def.Canonical == "" {
			t.Fatal("empty canonical target name")
		}
		if canonicalSet[def.Canonical] {
			t.Errorf("duplicate canonical target %q", def.Canonical)
		}
		if prev, ok := lookup[def.Canonical]; ok {
			t.Errorf("canonical target %q collides with %q", def.Canonical, prev)
		}
		canonicalSet[def.Canonical] = true
		lookup[def.Canonical] = def.Canonical
		for _, alias := range def.Aliases {
			if alias == "" {
				t.Errorf("target %q has an empty alias", def.Canonical)
				continue
			}
			if canonicalSet[alias] {
				t.Errorf("alias %q of %q collides with a canonical target", alias, def.Canonical)
			}
			if prev, ok := lookup[alias]; ok {
				t.Errorf("alias %q of %q collides with %q", alias, def.Canonical, prev)
				continue
			}
			aliasSet[alias] = true
			lookup[alias] = def.Canonical
		}
	}
	if len(aliasSet) != 13 {
		t.Fatalf("registered aliases = %d, want 13 (%v)", len(aliasSet), aliasSet)
	}
	for _, name := range []string{"js", "ts", "cs", "c#", "rb", "kt", "go-runtime", "namespace-manifest", "vue-runtime", "apple-strings", "key-map", "locale-json", "locale-json-keyed"} {
		if !aliasSet[name] {
			t.Errorf("expected alias %q is not registered", name)
		}
	}
	// Every canonical name and alias must resolve identically through the
	// public lookup helpers and classification functions.
	for _, def := range defs {
		names := append([]string{def.Canonical}, def.Aliases...)
		for _, name := range names {
			got, ok := DefFor(name)
			if !ok {
				t.Errorf("DefFor(%q) did not resolve", name)
				continue
			}
			if got.Canonical != def.Canonical || got.Frontend != def.Frontend || got.FrontendCategory != def.FrontendCategory ||
				got.Go != def.Go || got.Resource != def.Resource || got.AppleStrings != def.AppleStrings ||
				got.NeedsTemplate != def.NeedsTemplate || got.AllowsOriginalIdentifiers != def.AllowsOriginalIdentifiers {
				t.Errorf("DefFor(%q) = %+v, want %+v", name, *got, def)
			}
			if got, ok := DefFor("  " + strings.ToUpper(name) + " "); !ok || got.Canonical != def.Canonical {
				t.Errorf("DefFor(normalized %q) = %v, %v; want %q", name, got, ok, def.Canonical)
			}
			if canon, ok := Canonical(name); !ok || canon != def.Canonical {
				t.Errorf("Canonical(%q) = %q, %v; want %q", name, canon, ok, def.Canonical)
			}
			if got := IsFrontend(name); got != def.Frontend {
				t.Errorf("IsFrontend(%q) = %v, want %v", name, got, def.Frontend)
			}
			if got := IsGo(name); got != def.Go {
				t.Errorf("IsGo(%q) = %v, want %v", name, got, def.Go)
			}
			if got := IsResource(name); got != def.Resource {
				t.Errorf("IsResource(%q) = %v, want %v", name, got, def.Resource)
			}
			if got := IsRuntime(name); got != !def.Resource {
				t.Errorf("IsRuntime(%q) = %v, want %v", name, got, !def.Resource)
			}
			if got := IsAppleStrings(name); got != def.AppleStrings {
				t.Errorf("IsAppleStrings(%q) = %v, want %v", name, got, def.AppleStrings)
			}
			if got := FrontendCategory(name); got != def.FrontendCategory {
				t.Errorf("FrontendCategory(%q) = %q, want %q", name, got, def.FrontendCategory)
			}
			if got := AllowsOriginalIdentifiers(name); got != def.AllowsOriginalIdentifiers {
				t.Errorf("AllowsOriginalIdentifiers(%q) = %v, want %v", name, got, def.AllowsOriginalIdentifiers)
			}
		}
	}
	// AliasesList must contain every registered alias exactly once and no
	// canonical target names.
	list := AliasesList()
	if len(list) != len(aliasSet) {
		t.Fatalf("AliasesList() = %v, want %d aliases", list, len(aliasSet))
	}
	listed := map[string]bool{}
	for _, alias := range list {
		if listed[alias] {
			t.Errorf("AliasesList contains duplicate alias %q", alias)
		}
		listed[alias] = true
		if !aliasSet[alias] {
			t.Errorf("AliasesList contains unknown alias %q", alias)
		}
		if canonicalSet[alias] {
			t.Errorf("AliasesList contains canonical target %q", alias)
		}
	}
	for alias := range aliasSet {
		if !listed[alias] {
			t.Errorf("AliasesList omits alias %q", alias)
		}
	}
	if got, want := Aliases(), strings.Join(list, ", "); got != want {
		t.Errorf("Aliases() = %q, want %q", got, want)
	}
}

func conventionsSection(t *testing.T, content string) string {
	t.Helper()
	start := strings.Index(content, "## Per-language and framework rules")
	if start < 0 {
		t.Fatal("docs/conventions.md missing Per-language and framework rules section")
	}
	rest := content[start:]
	end := strings.Index(rest[len("## Per-language and framework rules"):], "\n## ")
	if end < 0 {
		end = len(rest)
	} else {
		end = len("## Per-language and framework rules") + end
	}
	return rest[:end]
}

func conventionsHeadings(section string) map[string]string {
	out := map[string]string{}
	var current string
	var b strings.Builder
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "### ") {
			if current != "" {
				out[current] = b.String()
			}
			current = strings.TrimSpace(strings.TrimPrefix(line, "### "))
			b.Reset()
			continue
		}
		if current != "" {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	if current != "" {
		out[current] = b.String()
	}
	return out
}

func headingMatches(name, term string) bool {
	re := regexp.MustCompile(`(^|[^A-Za-z0-9_])` + regexp.QuoteMeta(term) + `([^A-Za-z0-9_]|$)`)
	return re.MatchString(name)
}

func markdownAnchor(heading string) string {
	heading = strings.TrimSpace(heading)
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(heading) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-':
			b.WriteRune(r)
			lastDash = r == '-'
		case r == ' ':
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func TestConventionsDocCoversAllTargetsAndFrameworks(t *testing.T) {
	docs, err := os.ReadFile(filepath.Join("..", "..", "docs", "conventions.md"))
	if err != nil {
		t.Fatalf("read docs/conventions.md: %v", err)
	}
	content := string(docs)
	section := conventionsSection(t, content)
	headings := conventionsHeadings(section)
	if len(headings) < 14 {
		t.Fatalf("expected per-language/framework headings, got %d: %v", len(headings), headings)
	}
	findHeading := func(term string) (string, string, bool) {
		for name, body := range headings {
			if strings.Contains(name, term) {
				return name, body, true
			}
		}
		return "", "", false
	}
	// Every canonical target must be covered by a dedicated heading or the
	// resource-target bullets (not merely the final target-list copy).
	headingForTarget := map[string]string{
		"go":                 "Go (",
		"go_runtime":         "Go (",
		"python":             "Python (",
		"javascript":         "JavaScript / TypeScript",
		"typescript":         "JavaScript / TypeScript",
		"react":              "React (",
		"vue":                "Vue (",
		"vue_runtime":        "Vue (",
		"angular":            "Angular (",
		"rust":               "Rust (",
		"php":                "PHP (",
		"java":               "Java (",
		"csharp":             "C# (",
		"ruby":               "Ruby (",
		"kotlin":             "Kotlin (",
		"swift":              "Swift (",
		"apple_strings":      "Swift (",
		"locale_json":        "Resource / data targets",
		"locale_json_keyed":  "Resource / data targets",
		"key_map":            "Resource / data targets",
		"namespace_manifest": "Resource / data targets",
		"markdown":           "Resource / data targets",
		"template":           "Resource / data targets",
	}
	for _, def := range TargetDefs() {
		term, ok := headingForTarget[def.Canonical]
		if !ok {
			t.Errorf("target %q has no conventions heading mapping", def.Canonical)
			continue
		}
		name, body, found := findHeading(term)
		if !found {
			t.Errorf("docs/conventions.md missing section heading for target %q (%q)", def.Canonical, term)
			continue
		}
		if term == "Resource / data targets" {
			if !strings.Contains(body, "**`"+def.Canonical+"`:**") {
				t.Errorf("resource section %q does not define target %q", name, def.Canonical)
			}
		} else if !strings.Contains(name, "`"+def.Canonical+"`") && !strings.Contains(body, "`"+def.Canonical+"`") {
			t.Errorf("heading %q does not identify target %q", name, def.Canonical)
		}
	}
	// Frameworks must appear in a section heading with whole-word boundaries.
	frameworkHeadings := map[string]string{
		"Gin": "Gin", "net/http": "net/http", "Echo": "Echo", "Fiber": "Fiber", "Chi": "Chi", "html/template": "html/template",
		"Flask": "Flask", "FastAPI": "FastAPI", "Django": "Django",
		"Express": "Express", "Fastify": "Fastify", "NestJS": "NestJS",
		"Next.js": "Next.js", "Remix": "Remix",
		"Vue 3": "Vue 3", "Nuxt": "Nuxt",
		"Angular": "Angular", "Universal": "Universal",
		"SwiftUI": "SwiftUI", "AppKit": "AppKit",
		"Rust": "Rust", "PHP": "PHP", "Java": "Java", "C#": "C#", "Ruby": "Ruby", "Kotlin": "Kotlin",
	}
	for label, term := range frameworkHeadings {
		found := false
		for name := range headings {
			if headingMatches(name, term) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("docs/conventions.md has no per-language heading naming %q", label)
		}
	}
	// Each stack section must contain concrete API/placement markers, not just
	// prose taxonomy.
	requiredMarkers := map[string][]string{
		"Go (":                    {"i18n.Translate", "go_output", "go_runtime", "i18n.M"},
		"Python (":                {"translate(locale, messages.", "runtime.py"},
		"JavaScript / TypeScript": {"translate(locale, EN_", "translateKey", "runtime.ts"},
		"React (":                 {"I18nProvider", "useI18n"},
		"Vue (":                   {"createI18n", "useI18n", "useReactiveI18n", "vue_runtime"},
		"Angular (":               {"I18nService", "i18n.t"},
		"Swift (":                 {"I18n.t", "strings_key", "apple_strings"},
		"Rust (":                  {"pub const EN_JehP_thank_you", "EN_JehP_thank_you"},
		"PHP (":                   {"Messages::EN_JehP_thank_you"},
		"Java (":                  {"Messages.EN_JehP_thank_you"},
		"C# (":                    {"Messages.EN_JehP_thank_you"},
		"Ruby (":                  {"EN_JehP_thank_you"},
		"Kotlin (":                {"Messages.EN_JehP_thank_you"},
		"Resource / data targets": {"`locale_json`", "`locale_json_keyed`", "`key_map`", "`namespace_manifest`", "`markdown`", "`template`", "`apple_strings`"},
	}
	for term, markers := range requiredMarkers {
		name, body, found := findHeading(term)
		if !found {
			t.Errorf("missing section %q for marker check", term)
			continue
		}
		for _, marker := range markers {
			if !strings.Contains(name+body, marker) {
				t.Errorf("section %q missing expected API/placement marker %q", name, marker)
			}
		}
	}
	// Every relative Markdown link/anchor in conventions.md must resolve.
	linkRe := regexp.MustCompile(`\[[^\]]+\]\(([^)]+)\)`)
	for _, match := range linkRe.FindAllStringSubmatch(content, -1) {
		target := match[1]
		if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
			continue
		}
		filePart, anchorPart := target, ""
		if idx := strings.IndexByte(target, '#'); idx >= 0 {
			filePart, anchorPart = target[:idx], target[idx+1:]
		}
		filePath := filepath.Join("..", "..", "docs", filePart)
		if _, err := os.Stat(filePath); err != nil {
			t.Errorf("docs/conventions.md link target %q does not exist: %v", target, err)
			continue
		}
		if anchorPart == "" {
			continue
		}
		raw, err := os.ReadFile(filePath)
		if err != nil {
			t.Errorf("read linked doc %s: %v", filePath, err)
			continue
		}
		foundAnchor := false
		for _, line := range strings.Split(string(raw), "\n") {
			if !strings.HasPrefix(line, "#") {
				continue
			}
			heading := strings.TrimSpace(strings.TrimLeft(line, "#"))
			if markdownAnchor(heading) == anchorPart {
				foundAnchor = true
				break
			}
		}
		if !foundAnchor {
			t.Errorf("docs/conventions.md anchor %q not found in %s", anchorPart, filePath)
		}
	}
	// Copied agent templates must use absolute links; workflows link in-repo.
	for _, copied := range []string{
		filepath.Join("..", "..", "docs", "agents", "templates", "AGENTS.md"),
		filepath.Join("..", "..", "docs", "agents", "templates", "cursor-ai18n.mdc"),
	} {
		raw, err := os.ReadFile(copied)
		if err != nil {
			t.Fatalf("read %s: %v", copied, err)
		}
		if !strings.Contains(string(raw), "https://github.com/FachengG/ai18n/blob/main/docs/conventions.md") {
			t.Errorf("copied template %s must link conventions via absolute URL", copied)
		}
	}
	for _, workflow := range []string{
		filepath.Join("..", "..", "docs", "agents", "workflows", "scan-hardcoded.md"),
		filepath.Join("..", "..", "docs", "agents", "workflows", "add-message.md"),
		filepath.Join("..", "..", "docs", "agents", "workflows", "batch-translate.md"),
	} {
		raw, err := os.ReadFile(workflow)
		if err != nil {
			t.Fatalf("read %s: %v", workflow, err)
		}
		if !strings.Contains(string(raw), "../../conventions.md") {
			t.Errorf("workflow %s must link ../../conventions.md", workflow)
		}
	}
	_ = section
}
