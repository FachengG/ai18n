package catalog

import (
	"fmt"
	"path/filepath"
	"strings"
)

// CodegenTargetOutputPaths returns the resolved output file paths a configured
// target writes. Most targets write one file; apple_strings writes one file
// per locale.
func (m *Manager) CodegenTargetOutputPaths(target CodegenTarget) []string {
	if !isAppleStringsLanguage(target.Language) {
		return []string{m.resolve(target.Output)}
	}
	table := strings.TrimSpace(target.Class)
	if table == "" {
		table = "Localizable"
	}
	locales, err := m.Locales()
	if err != nil || len(locales) == 0 {
		return nil
	}
	if requested := strings.TrimSpace(target.Locale); requested != "" {
		locales = []string{requested}
	} else {
		primary := m.ResolveSourceLocale()
		ordered := make([]string, 0, len(locales))
		seen := map[string]bool{}
		add := func(loc string) {
			if loc == "" || seen[loc] {
				return
			}
			for _, existing := range locales {
				if existing == loc {
					seen[loc] = true
					ordered = append(ordered, loc)
					return
				}
			}
		}
		add(primary)
		for _, loc := range m.LocaleOrder {
			add(strings.TrimSpace(loc))
		}
		for _, loc := range locales {
			add(loc)
		}
		locales = ordered
	}
	paths := make([]string, 0, len(locales))
	for _, locale := range locales {
		if strings.Contains(target.Output, "{locale}") || strings.Contains(target.Output, "{locale_dir}") {
			expanded := strings.ReplaceAll(target.Output, "{locale}", locale)
			expanded = strings.ReplaceAll(expanded, "{locale_dir}", appleStringsLocaleDir(locale, target.LocaleDirs))
			paths = append(paths, m.resolve(expanded))
		} else {
			paths = append(paths, m.resolve(filepath.Join(target.Output, appleStringsLocaleDir(locale, target.LocaleDirs)+".lproj", table+".strings")))
		}
	}
	return paths
}

func (m *Manager) generateTargets() ([]string, error) {
	out := make([]string, 0, len(m.CodegenTargets))
	if len(m.CodegenTargets) == 0 {
		return out, nil
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return nil, err
	}
	if err := validateManifest(doc); err != nil {
		return nil, fmt.Errorf("invalid manifest: %w", err)
	}
	for _, target := range m.CodegenTargets {
		opts := codegenOptionsFromTarget(target)
		if isAppleStringsLanguage(opts.Language) {
			paths, err := m.writeAppleStringsTarget(doc, opts)
			if err != nil {
				return nil, err
			}
			out = append(out, paths...)
			continue
		}
		content, err := m.renderCodegenDocument(doc, opts)
		if err != nil {
			return nil, err
		}
		path, err := m.writeCodegenOutput(opts, content)
		if err != nil {
			return nil, err
		}
		out = append(out, path)
	}
	return out, nil
}

// GenerateAll refreshes the Go MessageKey output (when enabled) and every
// configured generate target, returning their resolved output paths.
func (m *Manager) GenerateAll() ([]string, error) {
	out := []string{}
	if path := m.generatedGoPath(); path != "" {
		doc, err := loadManifest(m.manifestPath())
		if err != nil {
			return nil, err
		}
		if err := m.syncGeneratedGo(doc); err != nil {
			return nil, err
		}
		out = append(out, path)
	}
	targets, err := m.generateTargets()
	if err != nil {
		return nil, err
	}
	out = append(out, targets...)
	return out, nil
}

// GenerateConfigured generates all configured codegen targets and returns their
// resolved output paths.
func (m *Manager) GenerateConfigured() ([]string, error) {
	if len(m.CodegenTargets) == 0 {
		return nil, fmt.Errorf("no generate targets configured (add a \"generate\" list to %s or run \"ain generate --language <lang> --out <path>\")", ConfigFile)
	}
	return m.generateTargets()
}
