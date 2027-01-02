package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Doctor performs read-only catalog diagnostics without modifying any file.
// It reports manifest metadata, check violations, locale/index status, and
// actionable hints for common human workflow issues.
func (m *Manager) Doctor() DoctorReport {
	generatorVersion, versionSource := m.GeneratorVersionInfo()
	report := DoctorReport{
		Version:                generatorVersion,
		GeneratorVersion:       generatorVersion,
		GeneratorVersionSource: versionSource,
		CLIVersion:             m.CLIVersion,
		GeneratedVersionPinned: m.GeneratedVersionPinned,
		Manifest:               m.manifestPath(),
		Locales:                []string{},
		Violations:             []string{},
		NonconformingKeys:      []string{},
		LocationsDB:            m.locationsDBPath(),
	}
	if strings.TrimSpace(report.LocationsDB) != "" {
		if _, err := os.Stat(report.LocationsDB); err == nil {
			report.LocationsDBExists = true
		}
	}
	manifestHasTombstones := false
	manifestHasIdentifierSlug := false
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		report.Violations = append(report.Violations, err.Error())
	} else {
		manifestHasTombstones = len(doc.RemovedSlots) > 0
		for _, msg := range doc.Messages {
			if msg.IdentifierSlug != "" {
				manifestHasIdentifierSlug = true
				break
			}
		}
		report.SchemaVersion = doc.SchemaVersion
		report.Seed = doc.Seed
		report.SeedDisplay = DisplaySeed(doc.Seed)
		seedInfo := InspectSeed(doc.Seed)
		report.SeedKind = seedInfo.Kind
		report.SeedProfile = seedInfo.Profile
		report.SeedMinLength = seedInfo.MinLength
		report.SeedMaxLength = seedInfo.MaxLength
		report.SeedChecksum = seedInfo.Checksum
		report.SeedReadability = seedInfo.Readability
		report.SeedCryptographic = seedInfo.Cryptographic
		report.SourceLocale = doc.SourceLocale
		report.Messages = len(doc.Messages)
	}
	check, checkErr := m.Check()
	if checkErr != nil {
		report.Violations = append(report.Violations, checkErr.Error())
	} else {
		if len(check.Locales) > 0 {
			report.Locales = append([]string(nil), check.Locales...)
		}
		report.Vars = check.Vars
		report.Usages = check.Usages
		report.Used = check.Used
		report.FrontendUsages = check.FrontendUsages
		report.FrontendDynamicUsages = check.FrontendDynamicUsages
		report.FrontendUsed = check.FrontendUsed
		report.Unused = check.Unused
		report.NonconformingKeyCount = check.NonconformingKeyCount
		report.NonconformingKeys = append([]string{}, check.NonconformingKeys...)
		report.Violations = append(report.Violations, check.Violations...)
	}
	report.OK = len(report.Violations) == 0
	seenHint := map[string]bool{}
	addHint := func(h string) {
		if h != "" && !seenHint[h] {
			seenHint[h] = true
			report.Hints = append(report.Hints, h)
		}
	}
	seenWarning := map[string]bool{}
	addWarning := func(w string) {
		if w != "" && !seenWarning[w] {
			seenWarning[w] = true
			report.Warnings = append(report.Warnings, w)
		}
	}
	if report.GeneratedVersionPinned && strings.TrimSpace(report.CLIVersion) != "" && report.CLIVersion != report.Version &&
		versionBaseToken(report.CLIVersion) != versionBaseToken(report.Version) {
		addHint(fmt.Sprintf("config generated_version pins generated headers to %s while this CLI binary is %s; bump generated_version when upgrading releases.", report.Version, report.CLIVersion))
	}
	joined := strings.Join(report.Violations, "\n")
	if strings.Contains(joined, "duplicate manifest message") {
		addHint("Resolve duplicate sources with distinct --context values or unique --key identifiers, then run ain update.")
	}
	if strings.Contains(joined, "is stale or missing") {
		addHint("Run ain update (or ain generate) and commit the regenerated files.")
	}
	if strings.Contains(joined, "unknown message variable") || strings.Contains(joined, "must use a generated message variable") {
		addHint("Fix raw or stale Go i18n.M references to use generated i18n.EN_* variables.")
	}
	if strings.Contains(joined, "missing tag") || strings.Contains(joined, "empty translation") {
		addHint("Run ain missing to list untranslated tags; fill them with ain set, edit CSV/TSV via export/import, or use ain add --batch-file.")
	}
	if strings.Contains(joined, "Structured Seeds are not supported") {
		addHint("Use a plain string seed; ai18n catalog tags use handyid Basic mode only (no Structured Seeds, Enhanced profile, cryptographic mode, or signatures).")
	}
	if strings.Contains(joined, "manifest seed") || strings.Contains(joined, "does not match the sequential slot") || strings.Contains(joined, "invalid message tag") {
		addHint("Check manifest.json seed and message order against version control; changing or losing the seed resets every tag.")
	}
	if report.LocationsDB == "" {
		addHint("The SQLite location index is disabled (locations_db: none).")
	} else if !report.LocationsDBExists && report.Messages > 0 {
		addHint("Run ain update to build the optional SQLite location index for ain locations, or keep locations_db on an ignored/untracked path if you do not commit it (doctor does not parse .gitignore).")
	}
	if report.Unused > 0 {
		addHint("Some messages have no statically known references. Inspect ain check --json (unused_tags/unused_keys), verify frontend-only messages, template-literal/concat dynamic key prefixes, explicit message_keys files, or adjust frontend_source_dirs/go_source_dirs/ignore, then prune with ain remove --prune-unused --dry-run (stable tombstones by default).")
		addWarning(fmt.Sprintf("%d unused message(s): inspect unused_tags/unused_keys in ain check --json, verify dynamic template/concat key usage first, then consider ain remove --prune-unused --dry-run (stable tombstoned slots avoid code churn)", report.Unused))
	}
	if report.NonconformingKeyCount > 0 {
		samples := report.NonconformingKeys
		suffix := ""
		if len(samples) > 5 {
			samples = samples[:5]
			suffix = ", ..."
		}
		quoted := make([]string, 0, len(samples))
		for _, k := range samples {
			quoted = append(quoted, fmt.Sprintf("%q", k))
		}
		addHint("Nonconforming legacy keys stay readable; migrate them with tag-targeted ain add --batch-file items such as [{\"tag\":\"DrFj\",\"key\":\"common.hello\"}] (preserves tags, slots, and translations); new keys must be hierarchical dotted lowercase snake_case paths.")
		addWarning(fmt.Sprintf("%d message key(s) do not follow the hierarchical dotted lowercase snake_case convention (%s%s); see nonconforming_keys in ain check --json and migrate with tag-targeted ain add --batch-file renames", report.NonconformingKeyCount, strings.Join(quoted, ", "), suffix))
	}
	for _, warning := range m.scanCoverageWarnings() {
		addWarning(warning)
	}
	for _, warning := range m.frontendSkipDirWarnings() {
		addWarning(warning)
	}
	for _, warning := range m.resourceRuntimeTargetWarnings(doc) {
		addWarning(warning)
	}
	schemaHeaderValid := doc.SchemaVersion >= 1 && doc.SchemaVersion <= 3 &&
		doc.TagPrefix == tagPrefix && doc.TagLength == tagLength &&
		strings.TrimSpace(doc.SourceLocale) != "" && validLocaleTag(doc.SourceLocale)
	if schemaHeaderValid && manifestHasTombstones && report.GeneratedVersionPinned && versionBaseLess(report.Version, minTombstoneSchemaVersion) {
		msg := fmt.Sprintf("manifest uses removed_slots tombstones (schema_version=%d); ai18n binaries before %s cannot read it; bump generated_version and upgrade ai18n before editing with older binaries", report.SchemaVersion, minTombstoneSchemaVersion)
		if report.SchemaVersion >= 3 {
			msg += "; schema_version 3 also requires a binary with schema_version 3 support (schema 3 was added after ai18n 1.2.0)"
		}
		addWarning(msg)
	}
	if schemaHeaderValid && (manifestHasIdentifierSlug || report.SchemaVersion >= 3) && report.GeneratedVersionPinned && versionBaseLess(report.Version, minSchema3Version) {
		addWarning(fmt.Sprintf("manifest uses identifier_slug (schema_version=%d); ai18n releases up to 1.2.0 predate schema_version 3 support and cannot read schema_version 3 manifests or may silently drop identifier_slug; bump generated_version to a schema_version 3 release and upgrade ai18n before editing with older binaries", report.SchemaVersion))
	}
	sort.Strings(report.Hints)
	sort.Strings(report.Warnings)
	return report
}

// scanCoverageWarnings reports configured codegen target directories that are
// not covered by the configured scan_dirs, frontend_source_dirs, or
// go_source_dirs, which would silently hide generated/mixed target directories
// from hardcoded-copy scanning or usage discovery.
func (m *Manager) scanCoverageWarnings() []string {
	if len(m.CodegenTargets) == 0 {
		return nil
	}
	var warnings []string
	seen := map[string]bool{}
	add := func(msg string) {
		if msg != "" && !seen[msg] {
			seen[msg] = true
			warnings = append(warnings, msg)
		}
	}
	rootAbs, err := filepath.Abs(m.Root)
	if err != nil {
		rootAbs = filepath.Clean(m.Root)
	}
	absOf := func(p string) string {
		clean := strings.TrimSpace(p)
		if clean == "" || clean == "." {
			return rootAbs
		}
		if filepath.IsAbs(clean) {
			return filepath.Clean(clean)
		}
		return filepath.Clean(filepath.Join(rootAbs, clean))
	}
	relSlash := func(p string) string {
		abs := absOf(p)
		clean := abs
		if rel, err := filepath.Rel(rootAbs, abs); err == nil {
			clean = rel
		}
		clean = filepath.ToSlash(filepath.Clean(clean))
		if clean == "" {
			return "."
		}
		return clean
	}
	covered := func(dir string, bases []string) bool {
		dirAbs := absOf(dir)
		for _, raw := range bases {
			base := strings.TrimSpace(raw)
			if base == "" {
				continue
			}
			baseAbs := absOf(base)
			if baseAbs == rootAbs || dirAbs == baseAbs || strings.HasPrefix(dirAbs, baseAbs+string(filepath.Separator)) {
				return true
			}
		}
		return false
	}
	scanDirs := m.ScanDirs
	if len(scanDirs) > 0 {
		for _, target := range m.CodegenTargets {
			lang := strings.ToLower(strings.TrimSpace(target.Language))
			if codegenTargetIsAppleStrings(lang) {
				// apple_strings outputs are generated .strings resources, not
				// scan roots with code references; freshness is checked by Check.
				continue
			}
			dir := targetOutputDirectory(target)
			if dir == "" || covered(dir, scanDirs) {
				continue
			}
			add(fmt.Sprintf("generate target %s output directory %s is outside scan_dirs (%s); add it to scan_dirs so hardcoded copy there is visible to ain scan", lang, relSlash(dir), strings.Join(scanDirs, ", ")))
		}
	}
	if len(m.FrontendSourceDirs) > 0 {
		for _, target := range m.CodegenTargets {
			lang := strings.ToLower(strings.TrimSpace(target.Language))
			if !codegenTargetIsFrontend(lang) {
				continue
			}
			dir := targetOutputDirectory(target)
			if dir == "" || covered(dir, m.FrontendSourceDirs) {
				continue
			}
			add(fmt.Sprintf("generate target %s output directory %s is not covered by frontend_source_dirs (%s); usage scanning will not see references there", lang, relSlash(dir), strings.Join(m.FrontendSourceDirs, ", ")))
		}
	}
	goDirs := m.GoSourceDirs
	if len(goDirs) == 0 {
		goDirs = []string{"backend", "cmd"}
	}
	for _, target := range m.CodegenTargets {
		lang := strings.ToLower(strings.TrimSpace(target.Language))
		if !codegenTargetIsGo(lang) {
			continue
		}
		dir := targetOutputDirectory(target)
		if dir == "" || covered(dir, goDirs) {
			continue
		}
		add(fmt.Sprintf("generate target %s output directory %s is not covered by go_source_dirs (%s); Go usage scanning will not see references there", lang, relSlash(dir), strings.Join(goDirs, ", ")))
	}
	return warnings
}

// frontendSkipDirWarnings reports configured frontend_skip_dirs entries that
// silently hide subdirectories under frontend_source_dirs containing frontend
// source files. Built-in frontend skip names are standard test/build/output
// directories and are not reported.
func (m *Manager) frontendSkipDirWarnings() []string {
	if len(m.FrontendSkipDirs) == 0 || len(m.FrontendSourceDirs) == 0 {
		return nil
	}
	skipNames := map[string]bool{}
	for _, name := range m.FrontendSkipDirs {
		name = strings.TrimSpace(name)
		if name != "" && !frontendSkipDir(name) {
			skipNames[name] = true
		}
	}
	if len(skipNames) == 0 {
		return nil
	}
	var warnings []string
	seen := map[string]bool{}
	for _, raw := range m.FrontendSourceDirs {
		base := strings.TrimSpace(raw)
		if base == "" {
			continue
		}
		dir := m.resolve(base)
		_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return nil //nolint:nilerr // best-effort diagnostics skip unreadable entries
			}
			if entry == nil {
				return nil
			}
			if !entry.IsDir() || path == dir {
				return nil
			}
			if strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
			if frontendSkipDir(entry.Name()) && !skipNames[entry.Name()] {
				return filepath.SkipDir
			}
			if !skipNames[entry.Name()] {
				return nil
			}
			count := 0
			_ = filepath.WalkDir(path, func(subPath string, sub os.DirEntry, subErr error) error {
				if subErr != nil {
					return nil //nolint:nilerr // best-effort diagnostics skip unreadable entries
				}
				if sub == nil {
					return nil
				}
				if sub.IsDir() {
					if subPath != path && (strings.HasPrefix(sub.Name(), ".") || sub.Name() == "node_modules" || sub.Name() == "vendor") {
						return filepath.SkipDir
					}
					return nil
				}
				if frontendSourceFile(subPath) {
					count++
				}
				return nil
			})
			if count > 0 {
				rel, err := filepath.Rel(m.Root, path)
				if err != nil {
					rel = path
				}
				rel = filepath.ToSlash(rel)
				msg := fmt.Sprintf("frontend_source_dirs entry %q skips subdirectory %s via frontend_skip_dirs (%s) containing %d frontend source file(s); references there are not scanned", base, rel, entry.Name(), count)
				if !seen[msg] {
					seen[msg] = true
					warnings = append(warnings, msg)
				}
			}
			return filepath.SkipDir
		})
	}
	return warnings
}

// resourceRuntimeTargetWarnings reports usage=resource messages included by
// runtime codegen targets. Resource-only messages are meant for resource
// outputs such as apple_strings; including them in generated code/runtimes is
// usually unintended and can be avoided with a dedicated namespace or target
// filters.
func (m *Manager) resourceRuntimeTargetWarnings(doc Manifest) []string {
	var warnings []string
	for _, target := range m.CodegenTargets {
		lang := strings.ToLower(strings.TrimSpace(target.Language))
		if !codegenTargetIsRuntime(lang) {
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
		var resourceTags []string
		for _, msg := range filtered {
			if msg.Usage == "resource" {
				resourceTags = append(resourceTags, msg.Tag)
			}
		}
		if len(resourceTags) == 0 {
			continue
		}
		sort.Strings(resourceTags)
		warnings = append(warnings, fmt.Sprintf("generate target %s (%s) includes %d usage=resource message(s) (%s); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output", lang, target.Output, len(resourceTags), strings.Join(resourceTags, ", ")))
	}
	if path := m.generatedGoPath(); path != "" {
		if filteredDoc, err := m.filteredGoOutputDoc(doc); err == nil {
			var resourceTags []string
			for _, msg := range filteredDoc.Messages {
				if msg.Usage == "resource" {
					resourceTags = append(resourceTags, msg.Tag)
				}
			}
			if len(resourceTags) > 0 {
				sort.Strings(resourceTags)
				display := strings.TrimSpace(m.GoOutput)
				if display == "" {
					display = "backend/i18n/messages_gen.go"
				}
				warnings = append(warnings, fmt.Sprintf("generate target go_output (%s) includes %d usage=resource message(s) (%s); resource-only messages usually belong in resource targets such as apple_strings — use a dedicated namespace or message_namespace/message_scope/message_keys filters to keep them out of runtime output", display, len(resourceTags), strings.Join(resourceTags, ", ")))
			}
		}
	}
	return warnings
}
