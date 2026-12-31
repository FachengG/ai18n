package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/FachengG/handyid"
)

// DisplaySeed returns a concise display form of a catalog seed: seeds longer
// than 40 Unicode code points (not grapheme clusters) are shortened to their
// first 12 code points plus "...", while shorter seeds are returned
// unchanged. Slicing is rune/code-point based so multi-byte UTF-8
// seeds never produce invalid text; combining marks or emoji ZWJ sequences
// may split between code points while remaining valid UTF-8. JSON reports
// always include both the full seed and this display field (seed_display).
func DisplaySeed(seed string) string {
	runes := []rune(seed)
	if len(runes) <= 40 {
		return seed
	}
	return string(runes[:12]) + "..."
}

// SeedInfo describes the effective handyid encoding configuration of a
// catalog seed for read-only diagnostics. ai18n supports plain string seeds
// with handyid Basic format v1 (4..12 characters, no checksum, readability
// filtering, cryptographic mode, or signatures), so Checksum, Readability and
// Cryptographic are always false. Kind is "plain" or "invalid" (both Kind and
// Profile are empty for an empty seed).
type SeedInfo struct {
	Kind          string `json:"seed_kind"`
	Profile       string `json:"seed_profile"`
	MinLength     int    `json:"seed_min_length"`
	MaxLength     int    `json:"seed_max_length"`
	Checksum      bool   `json:"seed_checksum"`
	Readability   bool   `json:"seed_readability"`
	Cryptographic bool   `json:"seed_cryptographic"`
}

// InspectSeed decodes seed metadata for diagnostics. It never errors: invalid
// or unsupported (for example handyid Structured Seed) values report
// Kind/Profile "invalid" and an empty seed reports zero values.
func InspectSeed(seed string) SeedInfo {
	if seed == "" {
		return SeedInfo{}
	}
	info, err := handyid.InspectSeed(seed)
	if err != nil || !info.PlainReady {
		return SeedInfo{Kind: "invalid", Profile: "invalid"}
	}
	kind := string(info.Kind)
	if info.Kind == handyid.SeedKindLegacy {
		kind = "plain"
	}
	return SeedInfo{
		Kind:          kind,
		Profile:       info.Profile,
		MinLength:     info.MinLength,
		MaxLength:     info.MaxLength,
		Checksum:      info.Checksum,
		Readability:   info.Readability,
		Cryptographic: info.Cryptographic,
	}
}

// DoctorReport summarizes catalog health for the read-only `ain doctor`
// command. It extends the fail-closed Check report with human-oriented layout
// and location-index details.
type DoctorReport struct {
	OK                     bool     `json:"ok"`
	Version                string   `json:"version"`
	GeneratorVersion       string   `json:"generator_version"`
	GeneratorVersionSource string   `json:"generator_version_source"`
	CLIVersion             string   `json:"cli_version,omitempty"`
	GeneratedVersionPinned bool     `json:"generated_version_pinned"`
	Manifest               string   `json:"manifest"`
	SchemaVersion          int      `json:"schema_version,omitempty"`
	Seed                   string   `json:"seed"`
	SeedDisplay            string   `json:"seed_display"`
	SeedKind               string   `json:"seed_kind"`
	SeedProfile            string   `json:"seed_profile"`
	SeedMinLength          int      `json:"seed_min_length"`
	SeedMaxLength          int      `json:"seed_max_length"`
	SeedChecksum           bool     `json:"seed_checksum"`
	SeedReadability        bool     `json:"seed_readability"`
	SeedCryptographic      bool     `json:"seed_cryptographic"`
	SourceLocale           string   `json:"source_locale,omitempty"`
	Messages               int      `json:"messages"`
	Vars                   int      `json:"vars"`
	Usages                 int      `json:"usages"`
	Used                   int      `json:"used"`
	FrontendUsages         int      `json:"frontend_usages,omitempty"`
	FrontendDynamicUsages  int      `json:"frontend_dynamic_usages,omitempty"`
	FrontendUsed           int      `json:"frontend_used,omitempty"`
	Unused                 int      `json:"unused"`
	Locales                []string `json:"locales"`
	Violations             []string `json:"violations"`
	LocationsDB            string   `json:"locations_db"`
	LocationsDBExists      bool     `json:"locations_db_exists"`
	Warnings               []string `json:"warnings,omitempty"`
	Hints                  []string `json:"hints,omitempty"`
}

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
		LocationsDB:            m.locationsDBPath(),
	}
	if strings.TrimSpace(report.LocationsDB) != "" {
		if _, err := os.Stat(report.LocationsDB); err == nil {
			report.LocationsDBExists = true
		}
	}
	manifestHasTombstones := false
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		report.Violations = append(report.Violations, err.Error())
	} else {
		manifestHasTombstones = len(doc.RemovedSlots) > 0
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
		addHint("Some messages have no statically known references. Inspect ain check --json (unused_tags/unused_keys), verify frontend-only messages/dynamic keys or adjust frontend_source_dirs/go_source_dirs/ignore, then prune safely with ain remove --prune-unused --dry-run (stable tombstones by default).")
		addWarning(fmt.Sprintf("%d unused message(s): inspect unused_tags/unused_keys in ain check --json and consider ain remove --prune-unused --dry-run (stable tombstoned slots avoid code churn)", report.Unused))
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
	if manifestHasTombstones && report.GeneratedVersionPinned && versionBaseLess(report.Version, minTombstoneSchemaVersion) {
		addWarning(fmt.Sprintf("manifest uses removed_slots tombstones (schema_version=%d); ai18n binaries before %s cannot read it; bump generated_version and upgrade ai18n before editing with older binaries", report.SchemaVersion, minTombstoneSchemaVersion))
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
	frontendLangs := map[string]bool{
		"swift": true, "typescript": true, "ts": true, "javascript": true, "js": true,
		"react": true, "vue": true, "vue_runtime": true, "angular": true,
	}
	goLangs := map[string]bool{"go": true, "go_runtime": true, "go-runtime": true}
	scanDirs := m.ScanDirs
	if len(scanDirs) > 0 {
		for _, target := range m.CodegenTargets {
			lang := strings.ToLower(strings.TrimSpace(target.Language))
			if isAppleStringsLanguage(lang) {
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
			if !frontendLangs[lang] {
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
		if !goLangs[lang] {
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

// targetOutputDirectory returns the directory associated with a codegen
// target's output path, treating directory-style outputs (apple_strings)
// accordingly.
func targetOutputDirectory(target CodegenTarget) string {
	output := strings.TrimSpace(target.Output)
	if output == "" {
		return ""
	}
	lang := strings.ToLower(strings.TrimSpace(target.Language))
	clean := filepath.Clean(output)
	if lang == "apple_strings" || lang == "apple-strings" {
		hasPlaceholder := strings.Contains(output, "{locale}") || strings.Contains(output, "{locale_dir}")
		if hasPlaceholder {
			// Return the static directory prefix before the first dynamic path
			// segment (for example Resources from Resources/{locale_dir}.lproj/...).
			parts := strings.Split(filepath.ToSlash(clean), "/")
			kept := make([]string, 0, len(parts))
			for _, part := range parts {
				if strings.Contains(part, "{locale}") || strings.Contains(part, "{locale_dir}") {
					break
				}
				kept = append(kept, part)
			}
			if len(kept) == 0 {
				return "."
			}
			return filepath.FromSlash(strings.Join(kept, "/"))
		}
		if strings.HasSuffix(strings.ToLower(clean), ".strings") {
			return filepath.Dir(clean)
		}
		return clean
	}
	return filepath.Dir(clean)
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

// versionBaseToken strips a leading "v", pre-release/pseudo-version suffixes
// and build metadata so a pinned release version can be compared with a local
// pseudo-version of the same release line (for example "1.2.0" and
// "v1.2.0-0.20261231052257-e8ed7c53f4d3").
func versionBaseToken(version string) string {
	v := strings.TrimSpace(version)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	return v
}

const minTombstoneSchemaVersion = "1.2.0"

// versionBaseLess reports whether base semver token a is numerically less than
// token b (for example "1.1.1" < "1.2.0"). Non-numeric inputs compare as equal
// (no warning) to avoid false positives.
func versionBaseLess(a, b string) bool {
	pa := strings.Split(versionBaseToken(a), ".")
	pb := strings.Split(versionBaseToken(b), ".")
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(pa) {
			v, err := strconv.Atoi(pa[i])
			if err != nil {
				return false
			}
			av = v
		}
		if i < len(pb) {
			v, err := strconv.Atoi(pb[i])
			if err != nil {
				return false
			}
			bv = v
		}
		if av != bv {
			return av < bv
		}
	}
	return false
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
		switch lang {
		case "go", "go_runtime", "go-runtime", "python", "javascript", "js", "typescript", "ts",
			"react", "vue", "vue_runtime", "vue-runtime", "angular", "rust", "php", "java",
			"csharp", "cs", "c#", "ruby", "rb", "kotlin", "kt", "swift":
		default:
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
