package codegen

import (
	"sort"
	"strings"
)

// TargetDef is the single source of truth for a codegen target's
// canonical name, accepted aliases and category. Validation, CLI help,
// doctor diagnostics and documentation checks derive their target lists from
// this registry.
type TargetDef struct {
	Canonical                 string
	Aliases                   []string
	Go                        bool
	Frontend                  bool   // produces frontend code checked against frontend_source_dirs
	FrontendCategory          string // "web", "swift", or "" for frontend usage-source classification
	Resource                  bool   // resource/data target (not a runtime target)
	AppleStrings              bool
	NeedsTemplate             bool
	AllowsOriginalIdentifiers bool // target language accepts Unicode identifiers directly
}

// Order matches the established "unsupported target language" message so
// existing CLI output stays stable.
var targetDefs = []TargetDef{
	{Canonical: "go", Go: true, AllowsOriginalIdentifiers: true},
	{Canonical: "go_runtime", Aliases: []string{"go-runtime"}, Go: true},
	{Canonical: "namespace_manifest", Aliases: []string{"namespace-manifest"}, Resource: true, FrontendCategory: "web"},
	{Canonical: "python", AllowsOriginalIdentifiers: true},
	{Canonical: "javascript", Aliases: []string{"js"}, Frontend: true, FrontendCategory: "web", AllowsOriginalIdentifiers: true},
	{Canonical: "typescript", Aliases: []string{"ts"}, Frontend: true, FrontendCategory: "web", AllowsOriginalIdentifiers: true},
	{Canonical: "react", Frontend: true, FrontendCategory: "web", AllowsOriginalIdentifiers: true},
	{Canonical: "vue", Frontend: true, FrontendCategory: "web", AllowsOriginalIdentifiers: true},
	{Canonical: "angular", Frontend: true, FrontendCategory: "web", AllowsOriginalIdentifiers: true},
	{Canonical: "rust", AllowsOriginalIdentifiers: true},
	{Canonical: "php", AllowsOriginalIdentifiers: true},
	{Canonical: "java", AllowsOriginalIdentifiers: true},
	{Canonical: "csharp", Aliases: []string{"cs", "c#"}, AllowsOriginalIdentifiers: true},
	{Canonical: "ruby", Aliases: []string{"rb"}, AllowsOriginalIdentifiers: true},
	{Canonical: "kotlin", Aliases: []string{"kt"}, AllowsOriginalIdentifiers: true},
	{Canonical: "swift", Frontend: true, FrontendCategory: "swift", AllowsOriginalIdentifiers: true},
	{Canonical: "apple_strings", Aliases: []string{"apple-strings"}, Resource: true, AppleStrings: true},
	{Canonical: "key_map", Aliases: []string{"key-map"}, Resource: true, FrontendCategory: "web"},
	{Canonical: "locale_json", Aliases: []string{"locale-json"}, Resource: true, FrontendCategory: "web"},
	{Canonical: "locale_json_keyed", Aliases: []string{"locale-json-keyed"}, Resource: true, FrontendCategory: "web"},
	{Canonical: "markdown", Resource: true, NeedsTemplate: true},
	{Canonical: "template", Resource: true, NeedsTemplate: true},
	{Canonical: "vue_runtime", Aliases: []string{"vue-runtime"}, Frontend: true},
}

var targetByLang = func() map[string]*TargetDef {
	out := map[string]*TargetDef{}
	for i := range targetDefs {
		def := &targetDefs[i]
		out[def.Canonical] = def
		for _, alias := range def.Aliases {
			out[alias] = def
		}
	}
	return out
}()

func DefFor(language string) (*TargetDef, bool) {
	def, ok := targetByLang[strings.ToLower(strings.TrimSpace(language))]
	return def, ok
}

func Canonical(language string) (string, bool) {
	def, ok := DefFor(language)
	if !ok {
		return "", false
	}
	return def.Canonical, true
}

// SupportedCodegenLanguages returns the canonical codegen target list in the
// order used by validation/help/error messages.
func SupportedLanguages() string {
	names := make([]string, 0, len(targetDefs))
	for _, def := range targetDefs {
		names = append(names, def.Canonical)
	}
	return strings.Join(names, ", ")
}

func IsAppleStrings(language string) bool {
	def, ok := DefFor(language)
	return ok && def.AppleStrings
}

func IsResource(language string) bool {
	def, ok := DefFor(language)
	return ok && def.Resource
}

func IsRuntime(language string) bool {
	def, ok := DefFor(language)
	return ok && !def.Resource
}

func IsFrontend(language string) bool {
	def, ok := DefFor(language)
	return ok && def.Frontend
}

func IsGo(language string) bool {
	def, ok := DefFor(language)
	return ok && def.Go
}

// FrontendCategory returns "web", "swift" or "" for the language's frontend
// usage-source classification (accepts aliases).
func FrontendCategory(language string) string {
	if def, ok := DefFor(language); ok {
		return def.FrontendCategory
	}
	return ""
}

// AllowsOriginalIdentifiers reports whether generated identifiers for this
// language keep original Unicode words instead of romanizing them.
func AllowsOriginalIdentifiers(language string) bool {
	if def, ok := DefFor(language); ok {
		return def.AllowsOriginalIdentifiers
	}
	return false
}

// Aliases returns every accepted alias (excluding canonical names) in a
// stable order, with the commonly documented short aliases first.
func Aliases() string {
	preferred := []string{"js", "ts", "cs", "c#", "rb", "kt"}
	seen := map[string]bool{}
	var out []string
	for _, a := range preferred {
		if _, ok := targetByLang[a]; ok {
			out = append(out, a)
			seen[a] = true
		}
	}
	var rest []string
	for _, def := range targetDefs {
		for _, a := range def.Aliases {
			if !seen[a] {
				rest = append(rest, a)
			}
		}
	}
	sort.Strings(rest)
	out = append(out, rest...)
	return strings.Join(out, ", ")
}

// AliasesList returns all alias strings (for docs/tests).
func AliasesList() []string {
	parts := strings.Split(Aliases(), ", ")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// TargetDefs returns a copy of the registered target definitions.
func TargetDefs() []TargetDef {
	out := make([]TargetDef, len(targetDefs))
	copy(out, targetDefs)
	return out
}
