package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type updateFileSnapshot struct {
	exists bool
	data   []byte
}

// updateTrackedFiles snapshots the files Update may write (manifest, locale
// files, Go output, configured codegen outputs) so the report can include a
// changed-file count/list without relying on write call sites.
func (m *Manager) updateTrackedFiles() map[string]updateFileSnapshot {
	paths := map[string]bool{}
	add := func(p string) {
		if strings.TrimSpace(p) != "" {
			paths[filepath.Clean(p)] = true
		}
	}
	add(m.manifestPath())
	if entries, err := os.ReadDir(m.localesDir()); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				add(filepath.Join(m.localesDir(), entry.Name()))
			}
		}
	}
	if p := m.generatedGoPath(); p != "" {
		add(p)
	}
	for _, target := range m.CodegenTargets {
		if strings.TrimSpace(target.Output) != "" {
			for _, path := range m.CodegenTargetOutputPaths(target) {
				add(path)
			}
		}
	}
	snap := make(map[string]updateFileSnapshot, len(paths))
	for p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			snap[p] = updateFileSnapshot{}
			continue
		}
		snap[p] = updateFileSnapshot{exists: true, data: raw}
	}
	return snap
}

func (m *Manager) changedUpdateFiles(before map[string]updateFileSnapshot) ([]string, bool) {
	after := m.updateTrackedFiles()
	all := make(map[string]bool, len(before)+len(after))
	for p := range before {
		all[p] = true
	}
	for p := range after {
		all[p] = true
	}
	changed := make([]string, 0)
	provenanceOnly := true
	for p := range all {
		b := before[p]
		a := after[p]
		if b.exists == a.exists && bytes.Equal(b.data, a.data) {
			continue
		}
		if !b.exists || !a.exists || normalizeGeneratedVersion(string(b.data)) != normalizeGeneratedVersion(string(a.data)) {
			provenanceOnly = false
		}
		rel, err := filepath.Rel(m.Root, p)
		if err != nil || strings.HasPrefix(rel, "..") {
			rel = p
		}
		changed = append(changed, filepath.ToSlash(rel))
	}
	if len(changed) == 0 {
		provenanceOnly = false
	}
	sort.Strings(changed)
	return changed, provenanceOnly
}

// Update refreshes manifest usage locations, regenerates messages_gen.go and
// all configured codegen targets, and scaffolds missing locale tags (source
// locale auto-filled with source, other locales empty).
func (m *Manager) Update() (UpdateReport, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return UpdateReport{}, err
	}
	assignMissingKeys(&doc, m.KeyMaxLength)
	if err := validateManifest(doc); err != nil {
		return UpdateReport{}, fmt.Errorf("invalid existing manifest: %w", err)
	}
	usages, err := m.refreshLocationsIndex(doc)
	if err != nil {
		return UpdateReport{}, err
	}
	locs, unknown := manifestLocations(doc, usages, m.KeyMaxLength)
	if len(unknown) > 0 {
		return UpdateReport{}, unknownUsageError(unknown)
	}
	for i := range doc.Messages {
		msg := &doc.Messages[i]
		msg.Locations = locs[msg.Tag]
		if msg.Locations == nil {
			msg.Locations = []string{}
		}
	}
	before := m.updateTrackedFiles()
	if err := writeManifest(m.manifestPath(), doc); err != nil {
		return UpdateReport{}, err
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return UpdateReport{}, err
	}
	if _, ok := locales[doc.SourceLocale]; !ok {
		locales[doc.SourceLocale] = map[string]string{}
	}
	added := map[string]int{}
	for locale, translations := range locales {
		next := make(map[string]string, len(doc.Messages))
		for _, msg := range doc.Messages {
			value, ok := translations[msg.Tag]
			if !ok || (locale == doc.SourceLocale && strings.TrimSpace(value) == "") {
				if locale == doc.SourceLocale {
					value = msg.Source
				}
				added[locale]++
			}
			if locale == doc.SourceLocale && strings.TrimSpace(value) == "" {
				value = msg.Source
			}
			next[msg.Tag] = value
		}
		if err := m.writeLocale(locale, next); err != nil {
			return UpdateReport{}, err
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return UpdateReport{}, err
	}
	if _, err := m.generateTargets(); err != nil {
		return UpdateReport{}, err
	}
	changed, provenanceOnly := m.changedUpdateFiles(before)
	return UpdateReport{Messages: len(doc.Messages), Usages: len(usages), Vars: len(doc.Messages), Added: added, Changed: len(changed), ChangedFiles: changed, ProvenanceOnly: provenanceOnly}, nil
}

// Missing lists untranslated messages per locale, sorted by locale then source.
func (m *Manager) Missing() ([]MissingTranslation, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return nil, err
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return nil, err
	}
	var out []MissingTranslation
	for locale, translations := range locales {
		for _, msg := range doc.Messages {
			if strings.TrimSpace(translations[msg.Tag]) == "" {
				out = append(out, MissingTranslation{Locale: locale, Tag: msg.Tag, Source: msg.Source})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Locale != out[j].Locale {
			return out[i].Locale < out[j].Locale
		}
		if out[i].Source != out[j].Source {
			return out[i].Source < out[j].Source
		}
		return out[i].Tag < out[j].Tag
	})
	return out, nil
}

// appleStringsTargetTags returns message tags selected by configured
// apple_strings resource targets. Generated .strings entries have no static
// code references, so these tags count as used for unused/prune reporting.
func (m *Manager) appleStringsTargetTags(doc Manifest) map[string]bool {
	out := map[string]bool{}
	for _, target := range m.CodegenTargets {
		if !isAppleStringsLanguage(target.Language) {
			continue
		}
		opts := codegenOptionsFromTarget(target)
		resolved, err := m.effectiveMessageKeys(opts)
		if err != nil {
			continue
		}
		opts.MessageKeys = resolved
		filtered, err := filterMessagesForOptions(doc.Messages, opts)
		if err != nil {
			continue
		}
		for _, msg := range filtered {
			out[msg.Tag] = true
		}
	}
	return out
}

// targetExplicitKeyTags returns message tags explicitly selected by configured
// target message_keys/message_keys_file lists. Those selections have no static
// code references of their own (for example a public entry slice or a
// per-namespace bundle), so they count as used and are protected from
// remove --prune-unused just like apple_strings selections.
func (m *Manager) targetExplicitKeyTags(doc Manifest) map[string]bool {
	out := map[string]bool{}
	for _, target := range m.CodegenTargets {
		opts := codegenOptionsFromTarget(target)
		if strings.TrimSpace(opts.MessageKeys) == "" && strings.TrimSpace(opts.MessageKeysFile) == "" {
			continue
		}
		resolved, err := m.effectiveMessageKeys(opts)
		if err != nil {
			continue
		}
		opts.MessageKeys = resolved
		filtered, err := filterMessagesForOptions(doc.Messages, opts)
		if err != nil {
			continue
		}
		for _, msg := range filtered {
			out[msg.Tag] = true
		}
	}
	return out
}

// Check validates manifest tags, usage locations, generated Go variables and
// configured codegen interfaces, locale completeness/verb order/source rules
// and raw-literal call absence.
func (m *Manager) Check() (CheckReport, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return CheckReport{NonconformingKeys: []string{}}, err
	}
	report := CheckReport{Messages: len(doc.Messages), Vars: len(doc.Messages), NonconformingKeys: []string{}}
	nonconformingKeys := nonconformingManifestKeys(doc)
	report.NonconformingKeyCount = len(nonconformingKeys)
	if len(nonconformingKeys) > 0 {
		report.NonconformingKeys = nonconformingKeys
	}
	manifestValid := true
	if err := validateManifest(doc); err != nil {
		manifestValid = false
		report.Violations = append(report.Violations, err.Error())
	}
	if strings.TrimSpace(m.SourceLocale) != "" && strings.TrimSpace(doc.SourceLocale) != "" && m.SourceLocale != doc.SourceLocale {
		report.Violations = append(report.Violations, fmt.Sprintf("configured source_locale %s does not match manifest source_locale %s", m.SourceLocale, doc.SourceLocale))
	}
	if strings.TrimSpace(m.ConfigSeed) != "" && strings.TrimSpace(doc.Seed) != "" && m.ConfigSeed != doc.Seed {
		report.Violations = append(report.Violations, fmt.Sprintf("configured seed %q does not match manifest seed %q", m.ConfigSeed, doc.Seed))
	}
	usages, err := m.extractVarUsages(doc)
	if err != nil {
		return CheckReport{NonconformingKeys: []string{}}, err
	}
	report.Usages = len(usages)
	locs, unknown := manifestLocations(doc, usages, m.KeyMaxLength)
	report.Violations = append(report.Violations, unknown...)
	frontendScan, err := m.scanFrontendUsages(doc)
	if err != nil {
		return CheckReport{NonconformingKeys: []string{}}, err
	}
	frontendUsed := frontendScan.used
	resourceUsed := m.appleStringsTargetTags(doc)
	for tag := range m.targetExplicitKeyTags(doc) {
		resourceUsed[tag] = true
	}
	report.FrontendUsages = frontendScan.usages
	report.FrontendDynamicUsages = frontendScan.dynamicUsages
	report.Violations = append(report.Violations, frontendScan.violations...)
	usageByLanguage := map[string]int{}
	if len(usages) > 0 {
		usageByLanguage["go"] = len(usages)
	}
	for lang, count := range frontendScan.usagesByLanguage {
		if count > 0 {
			usageByLanguage[lang] += count
		}
	}
	usedByLanguage := map[string]int{}
	goUsed := 0
	for _, msg := range doc.Messages {
		if len(locs[msg.Tag]) > 0 {
			goUsed++
		}
	}
	if goUsed > 0 {
		usedByLanguage["go"] = goUsed
	}
	for lang, tags := range frontendScan.usedByLanguage {
		if len(tags) > 0 {
			usedByLanguage[lang] = len(tags)
		}
	}
	if len(usageByLanguage) > 0 {
		report.UsageByLanguage = usageByLanguage
	}
	if len(usedByLanguage) > 0 {
		report.UsedByLanguage = usedByLanguage
	}
	var unusedTags, unusedKeys []string
	for _, msg := range doc.Messages {
		want := locs[msg.Tag]
		if want == nil {
			want = []string{}
		}
		have := append([]string(nil), msg.Locations...)
		if have == nil {
			have = []string{}
		}
		sort.Strings(have)
		if strings.Join(want, ",") != strings.Join(have, ",") {
			report.StaleLocations++
			report.Violations = append(report.Violations, fmt.Sprintf("manifest locations stale for %s (run \"ain update\"): want %v got %v", msg.Tag, want, have))
		}
		if frontendUsed[msg.Tag] {
			report.FrontendUsed++
		}
		if len(want) == 0 && !frontendUsed[msg.Tag] && !resourceUsed[msg.Tag] && msg.Usage != "resource" {
			report.Unused++
			unusedTags = append(unusedTags, msg.Tag)
			if msg.Key != "" {
				unusedKeys = append(unusedKeys, msg.Key)
			}
		} else {
			report.Used++
		}
	}
	if len(unusedTags) > 0 {
		sort.Strings(unusedTags)
		report.UnusedTags = unusedTags
	}
	if len(unusedKeys) > 0 {
		sort.Strings(unusedKeys)
		report.UnusedKeys = unusedKeys
	}
	if m.UnusedThreshold != nil && report.Unused > *m.UnusedThreshold {
		report.Violations = append(report.Violations, fmt.Sprintf("unused message count %d exceeds unused_threshold %d", report.Unused, *m.UnusedThreshold))
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return CheckReport{NonconformingKeys: []string{}}, err
	}
	if _, ok := locales[doc.SourceLocale]; !ok {
		if len(doc.Messages) == 0 && len(locales) == 0 && localeBundlePath(m.localesDir()) != "" {
			// An initialized empty .i18n bundle has no entries yet to carry the
			// primary locale marker; once a message is added the locale is
			// persisted. Treat the empty bundle as a valid zero-message catalog.
			locales[doc.SourceLocale] = map[string]string{}
		} else {
			report.Violations = append(report.Violations, fmt.Sprintf("missing source locale file %s", doc.SourceLocale))
		}
	}
	localeNames := make([]string, 0, len(locales))
	for name := range locales {
		localeNames = append(localeNames, name)
	}
	sort.Strings(localeNames)
	report.Locales = localeNames
	for _, wanted := range m.LocaleOrder {
		if _, ok := locales[wanted]; !ok {
			report.Violations = append(report.Violations, fmt.Sprintf("configured locale_order locale %s is missing from locale sources", wanted))
		}
	}
	missingTotal := 0
	for _, locale := range localeNames {
		translations := locales[locale]
		known := map[string]bool{}
		for _, msg := range doc.Messages {
			known[msg.Tag] = true
			translation, ok := translations[msg.Tag]
			if !ok {
				missingTotal++
				report.Violations = append(report.Violations, fmt.Sprintf("locale %s missing tag %s (%q)", locale, msg.Tag, msg.Source))
				report.MissingHints = true
				continue
			}
			if strings.TrimSpace(translation) == "" {
				missingTotal++
			}
			if reason := validateTranslation(doc.SourceLocale, locale, msg.Source, translation, m.placeholderOrder()); reason != "" {
				report.Violations = append(report.Violations, fmt.Sprintf("locale %s tag %s: %s", locale, msg.Tag, reason))
				if reason == "empty translation" {
					report.MissingHints = true
				}
			}
		}
		for tag := range translations {
			if !known[tag] {
				report.Violations = append(report.Violations, fmt.Sprintf("locale %s has unknown tag %s", locale, tag))
			}
		}
	}
	if goPath := m.generatedGoPath(); goPath != "" {
		filteredDoc, ferr := m.filteredGoOutputDoc(doc)
		if ferr != nil {
			report.Violations = append(report.Violations, fmt.Sprintf("go_output filter: %v", ferr))
		} else if raw, err := os.ReadFile(goPath); err != nil || normalizeGeneratedVersion(string(raw)) != normalizeGeneratedVersion(renderMessagesGen(filteredDoc, m.generatorVersion(), m.goOutputNeedsMessageKeyType(goPath), locales, m.LocaleOrder, m.KeyMaxLength)) {
			report.Violations = append(report.Violations, "messages_gen.go is stale or missing (run \"ain update\")")
		}
	}
	for _, target := range m.CodegenTargets {
		opts := codegenOptionsFromTarget(target)
		if isAppleStringsLanguage(target.Language) {
			if !manifestValid {
				if _, err := m.renderCodegen(opts); err != nil {
					report.Violations = append(report.Violations, fmt.Sprintf("codegen %s: %v", target.Language, err))
				}
				continue
			}
			files, err := m.prepareAppleStringsFiles(doc, opts)
			if err != nil {
				report.Violations = append(report.Violations, fmt.Sprintf("codegen %s: %v", target.Language, err))
				continue
			}
			paths := make([]string, 0, len(files))
			for path := range files {
				paths = append(paths, path)
			}
			sort.Strings(paths)
			for _, path := range paths {
				raw, err := os.ReadFile(path)
				if err != nil || normalizeGeneratedVersion(string(raw)) != normalizeGeneratedVersion(files[path]) {
					report.Violations = append(report.Violations, fmt.Sprintf("generated %s interface %s is stale or missing (run \"ain generate\")", strings.ToLower(target.Language), path))
				}
			}
			continue
		}
		var want string
		var err error
		if manifestValid {
			want, err = m.renderCodegenDocument(doc, opts)
		} else {
			want, err = m.renderCodegen(opts)
		}
		if err != nil {
			report.Violations = append(report.Violations, fmt.Sprintf("codegen %s: %v", target.Language, err))
			continue
		}
		path := m.resolve(target.Output)
		raw, err := os.ReadFile(path)
		if err != nil || normalizeGeneratedVersion(string(raw)) != normalizeGeneratedVersion(want) {
			report.Violations = append(report.Violations, fmt.Sprintf("generated %s interface %s is stale or missing (run \"ain generate\")", strings.ToLower(target.Language), path))
		}
	}
	if badCalls, err := m.findLiteralMCalls(); err != nil {
		return CheckReport{NonconformingKeys: []string{}}, err
	} else {
		report.Violations = append(report.Violations, badCalls...)
	}
	for _, v := range report.Violations {
		switch {
		case strings.Contains(v, "duplicate manifest message key"):
			if report.ConflictCounts == nil {
				report.ConflictCounts = map[string]int{}
			}
			report.ConflictCounts["duplicate_key"]++
		case strings.Contains(v, "duplicate manifest message"):
			if report.ConflictCounts == nil {
				report.ConflictCounts = map[string]int{}
			}
			report.ConflictCounts["duplicate_source_or_context"]++
		case strings.Contains(v, "placeholder"):
			if report.ConflictCounts == nil {
				report.ConflictCounts = map[string]int{}
			}
			report.ConflictCounts["placeholder_mismatch"]++
		case strings.Contains(v, "fmt verb"):
			if report.ConflictCounts == nil {
				report.ConflictCounts = map[string]int{}
			}
			report.ConflictCounts["fmt_verb_mismatch"]++
		}
	}
	report.MissingTotal = missingTotal
	report.GoUsages = report.Usages
	report.GeneratorVersion = m.generatorVersion()
	report.OK = len(report.Violations) == 0
	return report, nil
}

// Locales returns the sorted locale names present in the catalog.
func (m *Manager) Locales() ([]string, error) {
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(locales))
	for name := range locales {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

// ResolveSourceLocale returns the catalog primary locale, or "" when the
// manager and manifest do not define one.
func (m *Manager) ResolveSourceLocale() string {
	if m.SourceLocale != "" {
		return m.SourceLocale
	}
	doc, err := loadManifest(m.manifestPath())
	if err == nil && doc.SourceLocale != "" {
		return doc.SourceLocale
	}
	return ""
}

// RenameMapping describes one generated-identifier migration mapping from a
// legacy tag to the converted bare-UNID tag and new generated variable.
type RenameMapping struct {
	OldTag      string `json:"old_tag"`
	NewTag      string `json:"new_tag"`
	Key         string `json:"key,omitempty"`
	Source      string `json:"source"`
	NewVariable string `json:"new_variable"`
}

// ConvertReport summarizes Manager.Convert.
type ConvertReport struct {
	To                string   `json:"to"`
	Layout            string   `json:"layout,omitempty"`
	DryRun            bool     `json:"dry_run"`
	Messages          int      `json:"messages"`
	Locales           []string `json:"locales"`
	StrippedTagPrefix string   `json:"stripped_tag_prefix,omitempty"`
	AdoptedSeed       string   `json:"adopted_seed,omitempty"`
	Seed              string   `json:"seed,omitempty"`
	AssignedScope     string   `json:"assigned_scope,omitempty"`
	RenameMap         string   `json:"rename_map,omitempty"`
	Outputs           []string `json:"outputs,omitempty"`
	Removed           []string `json:"removed,omitempty"`
}

// ConvertOptions configures Manager.ConvertWithOptions.
type ConvertOptions struct {
	To             string
	Layout         string
	StripTagPrefix string
	Seed           string // adopts a missing legacy manifest seed when non-empty
	Scope          string // optional default scope assigned to messages with unset scope
	RenameMap      string // optional output path (relative to project root) for old->new tag/variable mappings
	Replace        bool
	DryRun         bool
}

// Convert converts locale source files between legacy JSON and .i18n (bundle
// or split), and optionally strips a legacy manifest tag prefix (for example
// "m_") from manifest tags and locale keys while preserving slot order, source
// text, metadata and translation values.
func (m *Manager) Convert(to, layout, stripPrefix string, replace, dryRun bool) (ConvertReport, error) {
	return m.ConvertWithOptions(ConvertOptions{To: to, Layout: layout, StripTagPrefix: stripPrefix, Replace: replace, DryRun: dryRun})
}

func (m *Manager) ConvertWithOptions(opts ConvertOptions) (ConvertReport, error) {
	to := strings.ToLower(strings.TrimSpace(opts.To))
	layout := strings.ToLower(strings.TrimSpace(opts.Layout))
	stripPrefix := opts.StripTagPrefix
	replace := opts.Replace
	dryRun := opts.DryRun
	if to != "i18n" && to != "json" {
		return ConvertReport{}, fmt.Errorf("convert --to must be \"i18n\" or \"json\"")
	}
	if to == "i18n" {
		if layout == "" {
			layout = "bundle"
		}
		if layout != "bundle" && layout != "split" {
			return ConvertReport{}, fmt.Errorf("convert --layout must be \"bundle\" or \"split\"")
		}
	} else if layout != "" {
		return ConvertReport{}, fmt.Errorf("--layout is only valid with --to i18n")
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return ConvertReport{}, err
	}
	report := ConvertReport{To: to, Layout: layout, DryRun: dryRun, Messages: len(doc.Messages)}
	scope := strings.ToLower(strings.TrimSpace(opts.Scope))
	if scope != "" && scope != "frontend" && scope != "backend" && scope != "shared" {
		return ConvertReport{}, fmt.Errorf("convert --scope must be \"frontend\", \"backend\", or \"shared\", got %q", opts.Scope)
	}
	if strings.TrimSpace(doc.Seed) == "" {
		seed := strings.TrimSpace(opts.Seed)
		if seed == "" {
			return ConvertReport{}, fmt.Errorf("manifest seed is missing; pass --seed <legacy-seed> to adopt it before converting")
		}
		doc.Seed = seed
		report.AdoptedSeed = seed
	} else if seed := strings.TrimSpace(opts.Seed); seed != "" && seed != doc.Seed {
		return ConvertReport{}, fmt.Errorf("manifest already has seed %q (got --seed %q)", doc.Seed, seed)
	}
	report.Seed = doc.Seed
	prefix := strings.TrimSpace(stripPrefix)
	if prefix == "" {
		prefix = strings.TrimSpace(doc.TagPrefix)
	}
	oldTags := make([]string, len(doc.Messages))
	for i := range doc.Messages {
		oldTags[i] = doc.Messages[i].Tag
	}
	if prefix != "" {
		for i := range doc.Messages {
			if !strings.HasPrefix(doc.Messages[i].Tag, prefix) {
				return ConvertReport{}, fmt.Errorf("message tag %q does not start with legacy prefix %q", doc.Messages[i].Tag, prefix)
			}
		}
		for i := range doc.Messages {
			doc.Messages[i].Tag = strings.TrimPrefix(doc.Messages[i].Tag, prefix)
		}
		doc.TagPrefix = tagPrefix
		report.StrippedTagPrefix = prefix
	}
	if scope != "" {
		assigned := false
		for i := range doc.Messages {
			if doc.Messages[i].Scope == "" {
				doc.Messages[i].Scope = scope
				assigned = true
			}
		}
		if assigned {
			report.AssignedScope = scope
		}
	}
	keysAssigned := assignMissingKeys(&doc, m.KeyMaxLength)
	if err := validateManifest(doc); err != nil {
		return ConvertReport{}, fmt.Errorf("manifest cannot be converted: %w", err)
	}
	dir := m.localesDir()
	if _, err := loadLocales(dir); err != nil {
		return ConvertReport{}, err
	}
	locales := map[string]map[string]string{}
	// Reload via raw conversion-aware reader so legacy JSON can be converted
	// even when prefix stripping changes keys.
	rawLocales, err := loadLocales(dir)
	if err != nil {
		return ConvertReport{}, err
	}
	for locale, values := range rawLocales {
		next := make(map[string]string, len(values))
		for key, value := range values {
			newKey := key
			if prefix != "" {
				if !strings.HasPrefix(key, prefix) {
					return ConvertReport{}, fmt.Errorf("locale %s tag %q does not start with legacy prefix %q", locale, key, prefix)
				}
				newKey = strings.TrimPrefix(key, prefix)
			}
			next[newKey] = value
		}
		locales[locale] = next
	}
	localeSet := map[string]bool{}
	for name := range locales {
		localeSet[name] = true
	}
	ordered := m.orderedLocales(localeSet, nil)
	report.Locales = append([]string(nil), ordered...)

	targetBundle := filepath.Join(dir, "all.i18n")
	if alt := filepath.Join(dir, "bundle.i18n"); fileExists(alt) {
		targetBundle = alt
	}
	splitFiles := localeSplitFiles(dir)
	legacyJSON := legacyJSONLocales(dir)
	// Collect source comments so conversion preserves them per (tag, locale).
	localeComments := map[string]map[string][]string{}
	keyComments := map[string][]string{}
	trailing := []string{}
	remapCommentTag := func(tag string) string {
		if prefix != "" && strings.HasPrefix(tag, prefix) {
			tag = strings.TrimPrefix(tag, prefix)
		}
		return tag
	}
	addLocaleComment := func(tag, loc string, cs []string) {
		if len(cs) == 0 {
			return
		}
		tag = remapCommentTag(tag)
		if localeComments[tag] == nil {
			localeComments[tag] = map[string][]string{}
		}
		localeComments[tag][loc] = append([]string(nil), cs...)
	}
	if bundle := localeBundlePath(dir); bundle != "" {
		if parsed, err := parseLocaleBundle(bundle); err == nil {
			for tag, cs := range parsed.keyComments {
				keyComments[remapCommentTag(tag)] = append([]string(nil), cs...)
			}
			for tag, byLoc := range parsed.localeComments {
				for loc, cs := range byLoc {
					addLocaleComment(tag, loc, cs)
				}
			}
			trailing = append(trailing, parsed.trailing...)
		}
	} else if len(splitFiles) > 0 {
		for _, path := range splitFiles {
			loc := strings.TrimSuffix(filepath.Base(path), ".i18n")
			if parsed, err := parseLocaleSplit(path); err == nil {
				for tag, cs := range parsed.comments {
					addLocaleComment(tag, loc, cs)
				}
			}
		}
	} else if len(legacyJSON) > 0 {
		for _, loc := range legacyJSON {
			if raw, err := os.ReadFile(filepath.Join(dir, loc+".json")); err == nil {
				for tag, cs := range localeFileComments(raw) {
					converted := make([]string, 0, len(cs))
					for _, c := range cs {
						converted = append(converted, hashComment(c))
					}
					addLocaleComment(tag, loc, converted)
				}
			}
		}
	}

	if !dryRun {
		if to == "i18n" && layout == "bundle" && len(splitFiles) > 0 && !replace {
			return ConvertReport{}, fmt.Errorf("split .i18n files exist; pass --replace to convert them to bundle layout")
		}
		if to == "i18n" && layout == "split" && localeBundlePath(dir) != "" && !replace {
			return ConvertReport{}, fmt.Errorf("bundle .i18n exists; pass --replace to convert it to split layout")
		}
		if to == "json" && (localeBundlePath(dir) != "" || len(splitFiles) > 0) && !replace {
			return ConvertReport{}, fmt.Errorf(".i18n sources exist; pass --replace to convert them to JSON")
		}
	}
	if (report.StrippedTagPrefix != "" || report.AdoptedSeed != "" || report.AssignedScope != "" || keysAssigned) && !dryRun {
		if err := writeManifest(m.manifestPath(), doc); err != nil {
			return ConvertReport{}, err
		}
	}
	if dryRun {
		switch to {
		case "i18n":
			if layout == "bundle" {
				report.Outputs = append(report.Outputs, targetBundle)
			} else {
				for _, loc := range ordered {
					report.Outputs = append(report.Outputs, filepath.Join(dir, loc+".i18n"))
				}
			}
		case "json":
			for _, loc := range ordered {
				report.Outputs = append(report.Outputs, filepath.Join(dir, loc+".json"))
			}
		}
		return report, nil
	}
	switch to {
	case "i18n":
		if layout == "bundle" {
			b := &localeBundle{
				locales: locales, keyComments: keyComments, localeComments: localeComments,
				trailing: trailing, order: append([]string(nil), ordered...),
			}
			content, err := m.formatLocaleBundle(b)
			if err != nil {
				return ConvertReport{}, err
			}
			if err := writeStringFile(targetBundle, content); err != nil {
				return ConvertReport{}, err
			}
			report.Outputs = append(report.Outputs, targetBundle)
			if replace {
				for _, loc := range splitFiles {
					_ = os.Remove(loc)
					report.Removed = append(report.Removed, loc)
				}
			}
		} else {
			for _, loc := range ordered {
				path := filepath.Join(dir, loc+".i18n")
				comments := map[string][]string{}
				for tag, byLoc := range localeComments {
					if cs := byLoc[loc]; len(cs) > 0 {
						comments[tag] = cs
					}
				}
				for tag, cs := range keyComments {
					if len(comments[tag]) == 0 {
						comments[tag] = cs
					}
				}
				if err := m.writeLocaleSplitWithComments(path, locales[loc], comments); err != nil {
					return ConvertReport{}, err
				}
				report.Outputs = append(report.Outputs, path)
			}
			if replace {
				if bundle := localeBundlePath(dir); bundle != "" {
					_ = os.Remove(bundle)
					report.Removed = append(report.Removed, bundle)
				}
			}
		}
		if replace {
			for _, loc := range legacyJSON {
				path := filepath.Join(dir, loc+".json")
				_ = os.Remove(path)
				report.Removed = append(report.Removed, path)
			}
		}
	case "json":
		for _, loc := range ordered {
			path := filepath.Join(dir, loc+".json")
			comments := map[string][]string{}
			for tag, byLoc := range localeComments {
				if cs := byLoc[loc]; len(cs) > 0 {
					comments[tag] = cs
				}
			}
			for tag, cs := range keyComments {
				if len(comments[tag]) == 0 {
					comments[tag] = cs
				}
			}
			if err := writeLocaleJSONWithComments(path, locales[loc], comments); err != nil {
				return ConvertReport{}, err
			}
			report.Outputs = append(report.Outputs, path)
		}
		if replace {
			if bundle := localeBundlePath(dir); bundle != "" {
				_ = os.Remove(bundle)
				report.Removed = append(report.Removed, bundle)
			}
			for _, path := range splitFiles {
				_ = os.Remove(path)
				report.Removed = append(report.Removed, path)
			}
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return ConvertReport{}, err
	}
	if _, err := m.generateTargets(); err != nil {
		return ConvertReport{}, err
	}
	if renamePath := strings.TrimSpace(opts.RenameMap); renamePath != "" {
		tagMap := map[string]string{}
		mappings := make([]RenameMapping, 0, len(doc.Messages))
		for i, msg := range doc.Messages {
			oldTag := msg.Tag
			if i < len(oldTags) {
				oldTag = oldTags[i]
			}
			entry := RenameMapping{
				OldTag: oldTag, NewTag: msg.Tag, Key: msg.Key, Source: msg.Source,
				NewVariable: messageVarNameForMessage(doc, msg, m.KeyMaxLength),
			}
			mappings = append(mappings, entry)
			tagMap[oldTag] = msg.Tag
		}
		payload := struct {
			SchemaVersion     int               `json:"schema_version"`
			SourceLocale      string            `json:"source_locale"`
			StrippedTagPrefix string            `json:"stripped_tag_prefix,omitempty"`
			TagMap            map[string]string `json:"tag_map"`
			Mappings          []RenameMapping   `json:"mappings"`
		}{
			SchemaVersion: 1, SourceLocale: doc.SourceLocale,
			StrippedTagPrefix: report.StrippedTagPrefix, TagMap: tagMap, Mappings: mappings,
		}
		raw, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return ConvertReport{}, err
		}
		raw = append(raw, '\n')
		outPath := m.resolve(renamePath)
		if err := writeStringFile(outPath, string(raw)); err != nil {
			return ConvertReport{}, err
		}
		report.RenameMap = outPath
	}
	return report, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// Search finds catalog messages whose tag, UNID, variable, key, source, or
// translations contain query (case-insensitive). An empty locale searches all
// locales; a non-empty locale searches only that locale's translations plus
// the manifest fields. Results identify the matched locale/text when the hit
// came from a translation, and always include the stable tag/UNID.
func (m *Manager) Search(query, locale string) ([]SearchResult, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil, fmt.Errorf("search query is required")
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return nil, err
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return nil, err
	}
	localeNames := make([]string, 0, len(locales))
	locale = strings.TrimSpace(locale)
	if locale != "" {
		if _, ok := locales[locale]; !ok {
			return nil, fmt.Errorf("locale %s does not exist", locale)
		}
		localeNames = append(localeNames, locale)
	} else {
		for name := range locales {
			localeNames = append(localeNames, name)
		}
		sort.Strings(localeNames)
	}
	var results []SearchResult
	for _, msg := range doc.Messages {
		unid := strings.TrimPrefix(msg.Tag, tagPrefix)
		base := SearchResult{
			Tag: msg.Tag, Unid: unid, Variable: messageVarNameForMessage(doc, msg, m.KeyMaxLength),
			Source: msg.Source, Key: msg.Key, Context: msg.Context, Namespace: msg.Namespace,
		}
		var translationMatches []SearchResult
		for _, name := range localeNames {
			text := locales[name][msg.Tag]
			if text != "" && strings.Contains(strings.ToLower(text), query) {
				match := base
				match.Locale = name
				match.Text = text
				match.MatchKind = "translation"
				translationMatches = append(translationMatches, match)
			}
		}
		if len(translationMatches) > 0 {
			results = append(results, translationMatches...)
			continue
		}
		if strings.Contains(strings.ToLower(msg.Tag), query) ||
			strings.Contains(strings.ToLower(unid), query) ||
			strings.Contains(strings.ToLower(base.Variable), query) ||
			strings.Contains(strings.ToLower(msg.Key), query) ||
			strings.Contains(strings.ToLower(msg.Source), query) {
			base.MatchKind = "manifest"
			results = append(results, base)
		}
	}
	return results, nil
}

// NewLocale creates an empty locale file scaffolded with every manifest tag.
func (m *Manager) NewLocale(locale string) error {
	if strings.TrimSpace(locale) == "" {
		return fmt.Errorf("locale is required")
	}
	if !validLocaleTag(locale) {
		return fmt.Errorf("invalid locale tag %q", locale)
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return err
	}
	if err := validateManifest(doc); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}
	dir := m.localesDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	existing, err := loadLocales(dir)
	if err != nil {
		return err
	}
	if _, exists := existing[locale]; exists {
		return fmt.Errorf("locale %s already exists", locale)
	}
	if existingLocaleJSONPath(dir, locale) != "" {
		return fmt.Errorf("locale %s already exists", locale)
	}
	scaffold := make(map[string]string, len(doc.Messages))
	for _, msg := range doc.Messages {
		scaffold[msg.Tag] = ""
	}
	if len(scaffold) == 0 {
		usesBundle := localeBundlePath(dir) != ""
		if !usesBundle && len(localeSplitFiles(dir)) == 0 && len(legacyJSONLocales(dir)) == 0 {
			usesBundle = strings.EqualFold(strings.TrimSpace(m.LocaleFormat), "i18n") &&
				!strings.EqualFold(strings.TrimSpace(m.LocaleLayout), "split")
		}
		if usesBundle {
			return fmt.Errorf("cannot create locale %s in an empty .i18n bundle (no manifest messages to scaffold); add a message first or use split layout", locale)
		}
	}
	if err := m.writeLocale(locale, scaffold); err != nil {
		return err
	}
	if len(doc.Messages) > 0 {
		if err := m.syncGeneratedGo(doc); err != nil {
			return err
		}
		if _, err := m.generateTargets(); err != nil {
			return err
		}
	}
	return nil
}
