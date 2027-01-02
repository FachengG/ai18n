package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Init creates a new catalog manifest and primary locale file using the
// built-in stable seed (DefaultSeed). sourceLocale is required and may be any
// BCP-47-style locale tag (for example en-US, zh-CN, ja-JP, fr-FR). Additional
// locale files are created with NewLocale or automatically when translations
// are added.
func (m *Manager) Init(sourceLocale string) (string, error) {
	return m.InitWithSeed(sourceLocale, DefaultSeed)
}

// InitWithSeed is Init with an explicit catalog seed. The seed is stored in
// the manifest; changing it later resets every generated tag, so customize it
// only when creating a new catalog (or plan a full migration).
func (m *Manager) InitWithSeed(sourceLocale, seed string) (string, error) {
	sourceLocale = strings.TrimSpace(sourceLocale)
	if sourceLocale == "" {
		return "", fmt.Errorf("primary locale is required (for example en-US, zh-CN, ja-JP)")
	}
	if !validLocaleTag(sourceLocale) {
		return "", fmt.Errorf("invalid locale tag %q", sourceLocale)
	}
	seed = strings.TrimSpace(seed)
	if _, err := NewTagCodec(seed); err != nil {
		return "", err
	}
	if _, err := os.Stat(m.manifestPath()); err == nil {
		return "", fmt.Errorf("manifest already exists: %s", m.manifestPath())
	}
	if err := os.MkdirAll(filepath.Dir(m.manifestPath()), 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(m.localesDir(), 0o755); err != nil {
		return "", err
	}
	doc := Manifest{SchemaVersion: 1, Seed: seed, SourceLocale: sourceLocale, TagPrefix: tagPrefix, TagLength: tagLength, Messages: []ManifestMessage{}}
	if err := writeManifest(m.manifestPath(), doc); err != nil {
		return "", err
	}
	path := filepath.Join(m.localesDir(), sourceLocale+".json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := m.writeLocale(sourceLocale, map[string]string{}); err != nil {
			return "", err
		}
	}
	// Generate the empty Go MessageKey file (when enabled) so init followed
	// immediately by check is green out of the box.
	if err := m.syncGeneratedGo(doc); err != nil {
		return "", err
	}
	return m.manifestPath(), nil
}

// ApplyConfig applies project configuration values to the manager. Relative
// paths in the config are resolved against the manager root by file operations.
func (m *Manager) ApplyConfig(cfg Config) error {
	if err := validateConfig(cfg); err != nil {
		return err
	}
	if cfg.SourceLocale != "" {
		m.SourceLocale = cfg.SourceLocale
	}
	if strings.TrimSpace(cfg.Seed) != "" {
		m.ConfigSeed = strings.TrimSpace(cfg.Seed)
	}
	if cfg.Manifest != "" {
		m.ManifestFile = cfg.Manifest
	}
	if cfg.Locales != "" {
		m.LocalesPath = cfg.Locales
	}
	if cfg.GoOutput != "" {
		m.GoOutput = cfg.GoOutput
	}
	if strings.TrimSpace(cfg.GoOutputScope) != "" {
		m.GoOutputScope = strings.ToLower(strings.TrimSpace(cfg.GoOutputScope))
	}
	if strings.TrimSpace(cfg.GoOutputNamespace) != "" {
		m.GoOutputNamespace = strings.TrimSpace(cfg.GoOutputNamespace)
	}
	if len(cfg.GoSourceDirs) > 0 {
		m.GoSourceDirs = append([]string(nil), cfg.GoSourceDirs...)
	}
	if len(cfg.GoSkipDirs) > 0 {
		m.GoSkipDirs = append([]string(nil), cfg.GoSkipDirs...)
	}
	if len(cfg.ScanDirs) > 0 {
		m.ScanDirs = append([]string(nil), cfg.ScanDirs...)
	}
	if len(cfg.ScanIgnore) > 0 {
		m.ScanIgnore = append([]string(nil), cfg.ScanIgnore...)
	}
	if len(cfg.ScanAllowlist) > 0 {
		m.ScanAllowlist = append([]string(nil), cfg.ScanAllowlist...)
	}
	if len(cfg.ScanIgnoreKinds) > 0 {
		m.ScanIgnoreKinds = make([]string, 0, len(cfg.ScanIgnoreKinds))
		for _, kind := range cfg.ScanIgnoreKinds {
			m.ScanIgnoreKinds = append(m.ScanIgnoreKinds, strings.ToLower(strings.TrimSpace(kind)))
		}
	}
	m.ScanSwiftMultiline = cfg.ScanSwiftMultiline
	m.ScanMixedUnitsAdd = append([]string(nil), cfg.ScanMixedUnitsAdd...)
	m.ScanMixedUnitsRemove = append([]string(nil), cfg.ScanMixedUnitsRemove...)
	m.ScanCopyAttributesAdd = append([]string(nil), cfg.ScanCopyAttributesAdd...)
	m.ScanCopyAttributesRemove = append([]string(nil), cfg.ScanCopyAttributesRemove...)
	m.FrontendKeyCallersAdd = append([]string(nil), cfg.FrontendKeyCallersAdd...)
	if len(cfg.GeneratedFilePatterns) > 0 {
		patterns := make([]string, 0, len(cfg.GeneratedFilePatterns))
		for _, pattern := range cfg.GeneratedFilePatterns {
			patterns = append(patterns, strings.TrimSpace(pattern))
		}
		m.GeneratedFilePatterns = patterns
	}
	if strings.TrimSpace(cfg.GeneratedVersion) != "" {
		m.GeneratorVersion = strings.TrimSpace(cfg.GeneratedVersion)
		m.GeneratedVersionPinned = true
	} else if m.GeneratedVersionPinned {
		m.GeneratedVersionPinned = false
		if strings.TrimSpace(m.CLIVersion) != "" {
			m.GeneratorVersion = m.CLIVersion
		} else {
			m.GeneratorVersion = ""
		}
	}
	if len(cfg.Ignore) > 0 {
		m.Ignore = append([]string(nil), cfg.Ignore...)
	}
	if strings.TrimSpace(cfg.WatchInterval) != "" {
		if d, err := parseWatchInterval(cfg.WatchInterval); err == nil {
			m.WatchInterval = d
		}
	}
	if v := strings.ToLower(strings.TrimSpace(cfg.PlaceholderOrder)); v != "" {
		m.PlaceholderOrder = v
	}
	if cfg.UnusedThreshold != nil {
		v := *cfg.UnusedThreshold
		m.UnusedThreshold = &v
	}
	m.KeyMaxLength = cfg.KeyMaxLength
	if cfg.StrictKeys != nil {
		m.StrictKeys = *cfg.StrictKeys
	}
	if v := strings.ToLower(strings.TrimSpace(cfg.LocaleFormat)); v != "" {
		m.LocaleFormat = v
	}
	if v := strings.ToLower(strings.TrimSpace(cfg.LocaleLayout)); v != "" {
		m.LocaleLayout = v
	}
	if v := strings.ToLower(strings.TrimSpace(cfg.MetadataComments)); v != "" {
		m.MetadataComments = v
	}
	if len(cfg.LocaleOrder) > 0 {
		m.LocaleOrder = append([]string(nil), cfg.LocaleOrder...)
	}
	if len(cfg.FrontendSourceDirs) > 0 {
		m.FrontendSourceDirs = append([]string(nil), cfg.FrontendSourceDirs...)
	}
	if len(cfg.FrontendSkipDirs) > 0 {
		m.FrontendSkipDirs = append([]string(nil), cfg.FrontendSkipDirs...)
	}
	if strings.TrimSpace(cfg.TableOutput) != "" {
		m.TableOutput = strings.TrimSpace(cfg.TableOutput)
	}
	if strings.TrimSpace(cfg.LocationsDB) != "" {
		m.LocationsDB = strings.TrimSpace(cfg.LocationsDB)
	}
	m.CodegenTargets = append([]CodegenTarget(nil), cfg.Generate...)
	return nil
}
