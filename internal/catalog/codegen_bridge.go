package catalog

import "github.com/FachengG/ai18n/internal/codegen"

// Thin wrappers keep the catalog's existing target checks stable while the
// registry and embedded templates live in internal/codegen.

func codegenTargetDefFor(language string) (*codegen.TargetDef, bool) {
	return codegen.DefFor(language)
}

// SupportedCodegenLanguages returns the canonical codegen target list.
func SupportedCodegenLanguages() string {
	return codegen.SupportedLanguages()
}

func codegenTargetIsAppleStrings(language string) bool {
	return codegen.IsAppleStrings(language)
}

func codegenTargetIsRuntime(language string) bool {
	return codegen.IsRuntime(language)
}

func codegenTargetIsFrontend(language string) bool {
	return codegen.IsFrontend(language)
}

func codegenTargetIsGo(language string) bool {
	return codegen.IsGo(language)
}

// SupportedCodegenLanguageAliases returns the accepted codegen aliases.
func SupportedCodegenLanguageAliases() string { return codegen.Aliases() }
