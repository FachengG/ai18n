// Package core implements the ai18n catalog engine: manifest and locale
// management, deterministic tags, readable identifiers, validation, scanning,
// configuration, code generation, the SQLite location index, and watch.
package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/FachengG/ai18n/internal/localeid"
	"github.com/FachengG/handyid"
)

const (
	tagPrefix = ""
	// tagLength bounds the shortest generated tag width (4 for handyid Basic).
	tagLength = handyid.BasicMinLength
	// DefaultSeed is the built-in stable seed used when no custom seed is
	// requested. It is stored in the manifest; changing it later would reset
	// every tag.
	DefaultSeed = "ai18n"
)

// RandomSeed generates a random plain seed string for handyid Basic mode
// (128 random bits as 32 lowercase hexadecimal characters). The generated seed
// is written to both the project config seed field and the manifest by
// ai18n init; changing it later resets every tag. Catalog tags are not
// secrets, so the value is an ordinary seed string rather than a Structured
// Seed.
func RandomSeed() (string, error) {
	seed, err := handyid.GeneratePlainSeed()
	if err != nil {
		return "", fmt.Errorf("generate random seed: %w", err)
	}
	return seed, nil
}

// TagCodec maps sequential 1-based catalog slots to stable variable-length
// tags for one catalog seed using the frozen github.com/FachengG/handyid
// format. Tags are deterministic, collision-free and reversible to their slot.
type TagCodec struct {
	seed      string
	generator *handyid.Generator
}

// NewTagCodec builds the deterministic tag codec for seed using handyid Basic
// mode (format v1: 4..12-character tags, no checksum, readability filtering,
// cryptographic mode, or signatures). Plain seeds are used verbatim; blank
// seeds, seeds with leading/trailing whitespace, and handyid Structured Seed
// shapes are rejected (ai18n supports Basic plain-string seeds only). The
// codec is bound to that seed, so changing it changes every tag.
func NewTagCodec(seed string) (*TagCodec, error) {
	generator, err := handyid.NewPlainChecked(seed)
	if err != nil {
		if errors.Is(err, handyid.ErrPlainSeedRequired) {
			return nil, fmt.Errorf("unsupported catalog seed: handyid Structured Seeds are not supported; provide a plain seed string (ai18n uses handyid Basic mode only)")
		}
		return nil, fmt.Errorf("invalid catalog seed: %w", err)
	}
	if strings.IndexFunc(seed, unicode.IsControl) >= 0 {
		// Control characters (notably newlines) would break single-line
		// provenance headers and manifest readability; plain seeds otherwise
		// remain verbatim.
		return nil, fmt.Errorf("invalid catalog seed: seed must not contain control characters")
	}
	return &TagCodec{seed: seed, generator: generator}, nil
}

// Seed returns the seed this codec was created with.
func (c *TagCodec) Seed() string { return c.seed }

// Alphabet returns the deterministic shuffled alphabet for this seed.
func (c *TagCodec) Alphabet() string { return c.generator.Alphabet() }

// MinLength returns the shortest code length allowed by this seed's handyid
// format configuration.
func (c *TagCodec) MinLength() int { return c.generator.Format().MinLength }

// MaxLength returns the longest code length allowed by handyid Basic format v1
// (12 characters).
func (c *TagCodec) MaxLength() int { return c.generator.Format().MaxLength }

// TotalSlots returns the number of addressable 1-based slots (all widths)
// representable by ai18n's int64 slot API (4,311,578,947,360,000 for handyid
// Basic format v1).
func (c *TagCodec) TotalSlots() int64 { return handyid.BasicTotalSlots }

// TotalSlotsBig returns the exact handyid slot capacity for this seed's
// format.
func (c *TagCodec) TotalSlotsBig() *big.Int {
	return c.generator.TotalSlotsBig()
}

// TagForSlot returns the stable tag for a 1-based sequential catalog slot.
// Tags start at the format minimum width and grow as each width fills (4..12
// characters for handyid Basic format v1). Out-of-range slots return "".
func (c *TagCodec) TagForSlot(slot int64) string {
	code, err := c.generator.EncodeSlot(slot)
	if err != nil {
		return ""
	}
	return tagPrefix + code
}

// SlotForTag reverses TagForSlot and reports false for malformed tags.
func (c *TagCodec) SlotForTag(tag string) (int64, bool) {
	code, ok := strings.CutPrefix(tag, tagPrefix)
	if !ok {
		return 0, false
	}
	slot, err := c.generator.DecodeSlot(code)
	if err != nil {
		return 0, false
	}
	return slot, true
}

// ManifestMessage is one tagged primary-language source message and its
// usage files.
type ManifestMessage struct {
	Tag    string `json:"tag"`
	Source string `json:"source"`
	Key    string `json:"key,omitempty"`
	// StringsKey is an optional explicit key override used by Apple .strings
	// generation (for example CFBundleDisplayName or NSCameraUsageDescription).
	StringsKey string `json:"strings_key,omitempty"`
	// Usage optionally marks a resource-only message ("resource") that is kept
	// without static code references and excluded from unused/prune checks.
	Usage       string   `json:"usage,omitempty"`
	Context     string   `json:"context,omitempty"`
	Description string   `json:"description,omitempty"`
	Namespace   string   `json:"namespace,omitempty"`
	Scope       string   `json:"scope,omitempty"`
	Locations   []string `json:"locations"`
}

// Manifest is the tag-indexed message catalog manifest.
type Manifest struct {
	SchemaVersion int    `json:"schema_version"`
	Seed          string `json:"seed"`
	SourceLocale  string `json:"source_locale"`
	TagPrefix     string `json:"tag_prefix"`
	TagLength     int    `json:"tag_length"`
	// LocaleCodes optionally maps language subtags (or full locale tags) to
	// custom uppercase identifier tokens used in generated variable names,
	// overriding the built-in common-language table.
	LocaleCodes map[string]string `json:"locale_codes,omitempty"`
	// RemovedSlots records tombstoned 1-based slots from stable-slot removal
	// (ain remove --keep-slots / --prune-unused). Tombstoned slots are never
	// reused, so every remaining message keeps its tag.
	RemovedSlots []int64           `json:"removed_slots,omitempty"`
	Messages     []ManifestMessage `json:"messages"`
}

// LocaleIdentifierCode resolves the identifier language token for locale:
// custom manifest locale_codes (exact locale first, then language subtag),
// falling back to the built-in common-language table.
func (doc Manifest) LocaleIdentifierCode(locale string) string {
	normalize := func(value string) string {
		return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "_", "-"))
	}
	normalized := normalize(locale)
	for key, code := range doc.LocaleCodes {
		if normalize(key) == normalized && strings.TrimSpace(code) != "" {
			return strings.ToUpper(strings.TrimSpace(code))
		}
	}
	lang := normalized
	if idx := strings.IndexByte(lang, '-'); idx >= 0 {
		lang = lang[:idx]
	}
	for key, code := range doc.LocaleCodes {
		if normalize(key) == lang && strings.TrimSpace(code) != "" {
			return strings.ToUpper(strings.TrimSpace(code))
		}
	}
	return localeid.Code(locale)
}

// MessageInfo describes a catalog message and its generated Go variable.
type MessageInfo struct {
	Tag         string `json:"tag"`
	Source      string `json:"source"`
	Key         string `json:"key,omitempty"`
	StringsKey  string `json:"strings_key,omitempty"`
	Usage       string `json:"usage,omitempty"`
	Context     string `json:"context,omitempty"`
	Description string `json:"description,omitempty"`
	Namespace   string `json:"namespace,omitempty"`
	Scope       string `json:"scope,omitempty"`
	VarName     string `json:"var_name"`
	Existed     bool   `json:"existed"`
}

// MessageInput describes a message to add or reuse via Manager.AddMessage.
// Source is preserved byte-for-byte (including leading/trailing whitespace);
// metadata fields are optional. Key is a stable semantic identifier used for
// deduplication, lookup, and generated variable names; Context disambiguates
// identical source strings. Namespace groups messages (for example for lazy
// frontend chunks) and Scope is one of "frontend", "backend", or "shared".
type MessageInput struct {
	Source       string
	Key          string
	StringsKey   string
	Usage        string
	Context      string
	Description  string
	Namespace    string
	Scope        string
	Translations map[string]string
	Tag          string // optional stable tag/UNID to update an existing message
}

// MessageSelector selects one message for translation updates. Tag (a stable
// tag like 3ehj or a bare UNID like 3ehj) takes precedence when set; then
// Key; otherwise Source (optionally narrowed by Context) is used. Ambiguous
// sources return an error listing key/context choices.
type MessageSelector struct {
	Source  string
	Key     string
	Context string
	Tag     string
}

// SearchResult is one matching catalog entry returned by Manager.Search.
type SearchResult struct {
	Tag       string `json:"tag"`
	Unid      string `json:"unid"`
	Variable  string `json:"variable"`
	Source    string `json:"source"`
	Key       string `json:"key,omitempty"`
	Context   string `json:"context,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Locale    string `json:"locale,omitempty"`
	Text      string `json:"text,omitempty"`
	MatchKind string `json:"match_kind,omitempty"`
}

func normalizeTagSelector(tag string) string {
	tag = strings.TrimSpace(tag)
	if tag == "" || strings.HasPrefix(tag, tagPrefix) {
		return tag
	}
	return tagPrefix + tag
}

// MissingTranslation is an untranslated message in one locale.
type MissingTranslation struct {
	Locale string `json:"locale"`
	Tag    string `json:"tag"`
	Source string `json:"source"`
}

// UpdateReport summarizes an Update call.
type UpdateReport struct {
	Messages       int            `json:"messages"`
	Usages         int            `json:"usages"`
	Vars           int            `json:"vars"`
	Added          map[string]int `json:"added"`
	Changed        int            `json:"changed"`
	ChangedFiles   []string       `json:"changed_files"`
	ProvenanceOnly bool           `json:"provenance_only"`
}

// CheckReport summarizes a Check call; empty Violations (and OK=true) means success.
type CheckReport struct {
	OK       bool     `json:"ok"`
	Locales  []string `json:"locales"`
	Messages int      `json:"messages"`
	Vars     int      `json:"vars"`
	// Usages is the legacy name for Go usage locations (same value as GoUsages).
	Usages                int            `json:"usages"`
	GoUsages              int            `json:"go_usages"`
	Used                  int            `json:"used"`
	FrontendUsages        int            `json:"frontend_usages,omitempty"`
	FrontendDynamicUsages int            `json:"frontend_dynamic_usages,omitempty"`
	FrontendUsed          int            `json:"frontend_used,omitempty"`
	Unused                int            `json:"unused"`
	UnusedTags            []string       `json:"unused_tags,omitempty"`
	UnusedKeys            []string       `json:"unused_keys,omitempty"`
	MissingTotal          int            `json:"missing_total"`
	UsageByLanguage       map[string]int `json:"usage_by_language,omitempty"`
	UsedByLanguage        map[string]int `json:"used_by_language,omitempty"`
	GeneratorVersion      string         `json:"generator_version"`
	Violations            []string       `json:"violations"`
	StaleLocations        int            `json:"stale_locations"`
	ConflictCounts        map[string]int `json:"conflict_counts,omitempty"`
	MissingHints          bool           `json:"-"`
}

// Manager operates on a repository root using the conventional layout:
// backend/i18n/manifest.json, backend/i18n/locales/*.json and
// backend/i18n/messages_gen.go.
type Manager struct {
	Root string
	// SourceLocale overrides manifest.source_locale when non-empty.
	SourceLocale string
	// ManifestFile, LocalesPath and GoOutput optionally override the default
	// repository layout (backend/i18n/manifest.json, locales/, messages_gen.go).
	ManifestFile      string
	LocalesPath       string
	GoOutput          string
	GoOutputScope     string
	GoOutputNamespace string
	// TableOutput optionally sets the default path for "ain export" when no
	// path argument is supplied (default: translations.csv).
	TableOutput string
	// GoSourceDirs optionally overrides the directories scanned for Go
	// i18n.EN_* generated message variables (default: backend, cmd). Relative paths resolve
	// against Root; absolute paths are used as-is.
	GoSourceDirs []string
	// FrontendSourceDirs optionally lists directories scanned by Check for
	// generated frontend identifiers (EN_<UNID>_<slug>) and semantic key lookups
	// (messageKeys["..."]). Relative paths resolve against Root; empty disables
	// frontend source scanning.
	FrontendSourceDirs []string
	// FrontendSkipDirs adds directory base names skipped while scanning
	// frontend sources, in addition to the built-in frontend skip list.
	FrontendSkipDirs []string
	// GoSkipDirs adds directory base names skipped while scanning Go sources,
	// in addition to the built-in defaults.
	GoSkipDirs []string
	// ScanDirs optionally overrides the directories scanned by Scan
	// (default: project root).
	ScanDirs []string
	// ScanIgnore lists relative paths, directory prefixes, or simple glob
	// patterns ignored while scanning.
	ScanIgnore []string
	// ScanAllowlist lists exact warning texts (for example intentional brand
	// or technical labels) that ain scan should not report.
	ScanAllowlist []string
	// ScanIgnoreKinds lists warning kinds (for example go_error_text or
	// go_http_error) that ain scan should suppress. Errors remain reported.
	ScanIgnoreKinds []string
	// ScanSwiftMultiline enables opt-in scanning of Swift multiline and raw
	// string literals ("""...""" and #"..."#), reported as
	// swift_multiline_string warnings. Disabled by default.
	ScanSwiftMultiline bool
	// GeneratedFilePatterns lists path.Match globs matched against base names
	// and root-relative paths of extra generated files skipped by Scan and
	// frontend_source_dirs scanning (built-in generated patterns still apply).
	GeneratedFilePatterns []string
	// Ignore lists project-relative paths, directory prefixes, or glob patterns
	// ignored by Go source scanning, the SQLite location index, watch, and the
	// hardcoded-copy scanner. Directory-level .ai18nignore / ai18nIgnore files
	// are also honored.
	Ignore []string
	// LocationsDB optionally overrides the SQLite variable-location index path
	// maintained by Update (default: locations.sqlite next to the manifest,
	// i.e. backend/i18n/locations.sqlite for the default layout).
	LocationsDB string
	// LocaleFormat selects locale source format for new locale files:
	// "json" (legacy, default when no .i18n source exists) or "i18n" (human
	// editable .i18n files). Existing .i18n source files are auto-detected.
	LocaleFormat string
	// LocaleLayout selects the .i18n layout for new projects: "bundle"
	// (default, all languages in all.i18n) or "split" (<locale>.i18n files).
	LocaleLayout string
	// LocaleOrder configures the stable order of non-primary locales in
	// bundle .i18n files; the primary locale is always written first.
	LocaleOrder []string
	// MetadataComments controls generated # ai18n metadata comments in .i18n
	// files: "off", "compact" (default), "duplicates" (legacy alias for
	// "compact"), or "all".
	MetadataComments string
	// ConfigSeed records the seed configured in the project config file (for
	// example a generated random seed) so it is not lost.
	ConfigSeed string
	// PlaceholderOrder controls named {placeholder} validation. ""/"strict"
	// requires identical placeholder order; "any" validates count and multiset
	// of placeholder names, allowing natural language reordering.
	PlaceholderOrder string
	// UnusedThreshold optionally fails Check when the unused message count
	// exceeds the configured non-negative threshold.
	UnusedThreshold *int
	// GeneratorVersion is embedded in generated file headers for provenance.
	// Empty defaults to "dev"; the CLI sets it to its version. Config
	// generated_version (or a direct field assignment) can pin it explicitly.
	GeneratorVersion string
	// GeneratedVersionPinned is true when GeneratorVersion was pinned by the
	// config generated_version field rather than taken from the CLI/library.
	GeneratedVersionPinned bool
	// CLIVersion is the running CLI binary version when set by the CLI layer,
	// used for diagnostics that compare a pinned generated_version with the
	// binary actually running.
	CLIVersion string
	// KeyMaxLength optionally bounds auto-derived semantic key slugs (runes,
	// 8..64; 0 uses the default 64). Explicit --key values are not truncated.
	KeyMaxLength int
	// WatchInterval is the polling interval used by Watch when its interval
	// argument is zero (default DefaultWatchInterval).
	WatchInterval time.Duration
	// CodegenTargets are checked for freshness by Check and written by
	// GenerateTargets.
	CodegenTargets []CodegenTarget
}

// New returns a Manager for root.
func New(root string) *Manager {
	if strings.TrimSpace(root) == "" {
		root = "."
	}
	return &Manager{Root: root}
}

// placeholderToken matches brace interpolation placeholders such as {name} or
// {count}, shared by the generated React/Vue helpers and backend glue.
var placeholderToken = regexp.MustCompile(`\{[A-Za-z0-9_]+\}`)

// generatedVarPattern matches generated message variable names of the form
// <PRIMARY>_<UNID>_<slug> (for example EN_DrFj_landing_title). UNIDs are 4..12
// characters for handyid Basic format v1.
var generatedVarPattern = regexp.MustCompile(`^[A-Z][A-Z0-9]*_[A-Za-z0-9]{4,16}_[\p{L}0-9_]+$`)

// generatedLineLimit is the soft line width used by code generators: when a
// declaration plus its value is longer, the value is wrapped onto its own
// line so long identifiers (long keys or sources) stay readable. Shorter
// declarations stay one line per entry, with a blank line between blocks.
const generatedLineLimit = 88

// generatedProvenanceVersion matches only the version token on the anchored
// provenance header line, never message bodies that happen to contain
// "version=..." text.
var generatedProvenanceVersion = regexp.MustCompile(`(?m)^((?://|#) ai18n schema=1 seed=.+) version=\S+$`)

// normalizeGeneratedVersion ignores the generator version in provenance
// headers when comparing freshness, so dev and tagged binaries accept the same
// generated files while body changes are still detected.
func normalizeGeneratedVersion(text string) string {
	return generatedProvenanceVersion.ReplaceAllString(text, "${1} version=*")
}

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || (r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF) {
			return true
		}
	}
	return false
}

// describeCJK locates the first CJK/Han/full-width character in s and
// describes it with its Unicode code point, rune index (1-based) and category
// so validation errors point at the exact offending character.
func describeCJK(s string) string {
	index := 0
	for _, r := range s {
		index++
		category := ""
		switch {
		case unicode.Is(unicode.Han, r):
			category = "CJK ideograph"
		case r >= 0x3000 && r <= 0x303F:
			category = "CJK punctuation"
		case r >= 0xFF00 && r <= 0xFFEF:
			category = "full-width character"
		default:
			continue
		}
		return fmt.Sprintf("U+%04X %q, %s at rune %d", r, r, category, index)
	}
	return ""
}

func (m *Manager) resolve(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(m.Root, p)
}

func (m *Manager) manifestPath() string {
	if strings.TrimSpace(m.ManifestFile) != "" {
		return m.resolve(m.ManifestFile)
	}
	return filepath.Join(m.Root, "backend", "i18n", "manifest.json")
}

func (m *Manager) goOutputDisabled() bool {
	value := strings.ToLower(strings.TrimSpace(m.GoOutput))
	return value == "none" || value == "-"
}

func (m *Manager) generatedGoPath() string {
	if m.goOutputDisabled() {
		return ""
	}
	if strings.TrimSpace(m.GoOutput) != "" {
		return m.resolve(m.GoOutput)
	}
	return filepath.Join(m.Root, "backend", "i18n", "messages_gen.go")
}

func (m *Manager) localesDir() string {
	if strings.TrimSpace(m.LocalesPath) != "" {
		return m.resolve(m.LocalesPath)
	}
	return filepath.Join(m.Root, "backend", "i18n", "locales")
}

// Paths returns the resolved manifest, locales directory and generated Go
// output paths for this manager.
type Paths struct {
	Manifest string
	Locales  string
	GoOutput string
}

// Paths returns the manager's resolved filesystem paths.
func (m *Manager) Paths() Paths {
	return Paths{Manifest: m.manifestPath(), Locales: m.localesDir(), GoOutput: m.generatedGoPath()}
}

func skipSourceDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "rpc", "db", "i18n", "testdata", "node_modules", "vendor", "dist", "build", "tmp":
		return true
	}
	return false
}

// skipSourceDir reports whether a directory base name is skipped while
// scanning Go sources, honoring built-in defaults plus configured GoSkipDirs.
func (m *Manager) skipSourceDir(name string) bool {
	if skipSourceDir(name) {
		return true
	}
	for _, extra := range m.GoSkipDirs {
		if strings.TrimSpace(extra) == name {
			return true
		}
	}
	return false
}

func (m *Manager) sourceFiles() []string {
	bases := m.GoSourceDirs
	if len(bases) == 0 {
		bases = []string{"backend", "cmd"}
	}
	seen := map[string]bool{}
	var files []string
	ignore := newIgnoreMatcher(m.Root, m.Ignore)
	generatedOutputs := m.generatedOutputPaths()
	for _, rawBase := range bases {
		base := strings.TrimSpace(rawBase)
		if base == "" {
			continue
		}
		dir := m.resolve(base)
		walkErr := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry == nil {
				return nil
			}
			if entry.IsDir() {
				if path != dir && m.skipSourceDir(entry.Name()) {
					return filepath.SkipDir
				}
				if path != dir && ignore.ignored(path, true) {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			if generatedOutputs[filepath.Clean(path)] {
				return nil
			}
			if ignore.ignored(path, false) {
				return nil
			}
			if !seen[path] {
				seen[path] = true
				files = append(files, path)
			}
			return nil
		})
		if walkErr != nil {
			continue
		}
	}
	sort.Strings(files)
	return files
}

type varUsage struct {
	name      string // generated variable name for i18n.EN_* usages
	key       string // semantic manifest key for exact known key string literals
	file      string
	line      int
	startByte int
	endByte   int
}

const semanticKeyUsagePrefix = "key:"

func manifestSemanticKeys(doc Manifest) map[string]bool {
	keys := map[string]bool{}
	for _, msg := range doc.Messages {
		if msg.Key != "" {
			keys[msg.Key] = true
		}
	}
	return keys
}

func (m *Manager) extractVarUsages(doc Manifest) ([]varUsage, error) {
	keys := manifestSemanticKeys(doc)
	var out []varUsage
	for _, path := range m.sourceFiles() {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		usages, err := extractUsagesFromSource(m.Root, path, src, keys)
		if err != nil {
			return nil, err
		}
		out = append(out, usages...)
	}
	sortVarUsages(out)
	return out, nil
}

// extractUsagesFromSource parses one Go source file and returns every
// `i18n.EN_*` generated-variable selector reference plus exact known semantic
// manifest-key string literals used by Go runtime key lookups (for example
// TranslateKey(locale, "health.ok")) with their file path, 1-based line, and
// 0-based [startByte,endByte) range. Files without an ain import yield nil.
func extractUsagesFromSource(root, path string, src []byte, semanticKeys map[string]bool) ([]varUsage, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	localNames := i18nImportNames(file)
	usableImport := false
	for name := range localNames {
		if name != "_" {
			usableImport = true
			break
		}
	}
	if !usableImport {
		return nil, nil
	}
	rel, _ := filepath.Rel(root, path)
	rel = filepath.ToSlash(rel)
	skipLiteralPos := map[token.Pos]bool{}
	for _, imp := range file.Imports {
		skipLiteralPos[imp.Path.Pos()] = true
	}
	ast.Inspect(file, func(node ast.Node) bool {
		field, ok := node.(*ast.Field)
		if !ok || field.Tag == nil {
			return true
		}
		skipLiteralPos[field.Tag.Pos()] = true
		return true
	})
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			return false
		}
		if len(stack) > 0 {
			parents[node] = stack[len(stack)-1]
		}
		stack = append(stack, node)
		return true
	})
	var out []varUsage
	seen := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			ident, ok := n.X.(*ast.Ident)
			if !ok || !localNames[ident.Name] || !generatedVarPattern.MatchString(n.Sel.Name) {
				return true
			}
			pos := fset.Position(n.Pos())
			end := fset.Position(n.End())
			dedup := "var\x00" + n.Sel.Name + "\x00" + rel + "\x00" + strconv.Itoa(pos.Offset)
			if !seen[dedup] {
				seen[dedup] = true
				out = append(out, varUsage{
					name: n.Sel.Name, file: rel, line: pos.Line,
					startByte: pos.Offset, endByte: end.Offset,
				})
			}
		case *ast.BasicLit:
			if n.Kind != token.STRING || skipLiteralPos[n.Pos()] {
				return true
			}
			value, err := strconv.Unquote(n.Value)
			if err != nil {
				return true
			}
			explicitKeyCall := isExplicitTranslateKeyLiteral(n, parents[n], localNames)
			if !semanticKeys[value] && !explicitKeyCall {
				return true
			}
			if semanticKeys[value] && !semanticKeyLiteralAllowed(n, value, parents[n], localNames) {
				return true
			}
			pos := fset.Position(n.Pos())
			end := fset.Position(n.End())
			dedup := "key\x00" + value + "\x00" + rel + "\x00" + strconv.Itoa(pos.Offset)
			if !seen[dedup] {
				seen[dedup] = true
				out = append(out, varUsage{
					key: value, file: rel, line: pos.Line,
					startByte: pos.Offset, endByte: end.Offset,
				})
			}
		}
		return true
	})
	sortVarUsages(out)
	return out, nil
}

// identifierHasKeyWord reports whether a Go identifier denotes a key-like
// field/variable by word boundary rather than a loose substring match, so
// names such as monkey, keyboard, or hotkey are not treated as key contexts
// while key, Key, nameKey, keyName, and key_id are.
func identifierHasKeyWord(name string) bool {
	if name == "key" || name == "Key" {
		return true
	}
	if strings.HasSuffix(name, "Key") || strings.HasSuffix(name, "_key") || strings.HasSuffix(name, "_Key") {
		return true
	}
	for _, prefix := range []string{"key", "Key"} {
		if strings.HasPrefix(name, prefix) && len(name) > len(prefix) {
			r := rune(name[len(prefix)])
			if unicode.IsUpper(r) || unicode.IsDigit(r) {
				return true
			}
		}
	}
	return strings.HasPrefix(name, "key_") || strings.HasPrefix(name, "Key_")
}

// isExplicitTranslateKeyLiteral reports whether lit is the key argument of a
// direct i18n TranslateKey call (for example
// i18n.TranslateKey(locale, "missing.key")). Unknown keys in this explicit
// position are recorded so Check/Update can report a stale key instead of
// silently ignoring the typo.
func isExplicitTranslateKeyLiteral(lit *ast.BasicLit, parent ast.Node, localNames map[string]bool) bool {
	call, ok := parent.(*ast.CallExpr)
	if !ok || len(call.Args) < 2 || call.Args[1] != lit {
		return false
	}
	name := ""
	localCall := false
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		name = fun.Sel.Name
		if id, ok := fun.X.(*ast.Ident); ok && localNames[id.Name] {
			localCall = true
		}
	case *ast.Ident:
		name = fun.Name
		localCall = localNames["."]
	}
	return strings.EqualFold(name, "TranslateKey") && localCall
}

// semanticKeyLiteralAllowed limits context-free semantic-key matches to
// distinctive namespaced keys (containing ".", "-", "/", or ":"), while
// ambiguous keys (simple words such as "ok"/"error" and underscore-only
// snake_case keys produced by automatic source-slug backfill) require an
// explicit i18n lookup call or a key-named field/variable context. Underscore
// is not treated as a context-free delimiter because Go JSON/API field-name
// literals routinely equal snake_case message keys. This avoids counting
// unrelated literals such as map values or status codes as message usage.
func semanticKeyLiteralAllowed(lit *ast.BasicLit, value string, parent ast.Node, localNames map[string]bool) bool {
	if strings.ContainsAny(value, ".-:/") {
		return true
	}
	switch p := parent.(type) {
	case *ast.CallExpr:
		name := ""
		switch fun := p.Fun.(type) {
		case *ast.SelectorExpr:
			name = fun.Sel.Name
		case *ast.Ident:
			name = fun.Name
		}
		if name == "" {
			return false
		}
		lower := strings.ToLower(name)
		isKeyAPI := lower == "translatekey" || lower == "translate" || lower == "t" ||
			lower == "translateforscope" || identifierHasKeyWord(name)
		if !isKeyAPI {
			return false
		}
		argIndex := -1
		for i, arg := range p.Args {
			if arg == lit {
				argIndex = i
				break
			}
		}
		if argIndex < 0 {
			return false
		}
		// Translate/T take (locale, value, ...) and TranslateForScope takes
		// (locale, scope, value); key-specific APIs can accept the key in any
		// argument position (for example a 1-arg wrapper or (key, locale) helper).
		switch lower {
		case "translate", "t":
			return argIndex == 1
		case "translateforscope":
			return argIndex == 2
		default:
			return true
		}
	case *ast.KeyValueExpr:
		if id, ok := p.Key.(*ast.Ident); ok && identifierHasKeyWord(id.Name) {
			return true
		}
	case *ast.ValueSpec:
		for _, ident := range p.Names {
			if identifierHasKeyWord(ident.Name) {
				return true
			}
		}
	case *ast.AssignStmt:
		for _, lhs := range p.Lhs {
			switch target := lhs.(type) {
			case *ast.Ident:
				if identifierHasKeyWord(target.Name) {
					return true
				}
			case *ast.SelectorExpr:
				if identifierHasKeyWord(target.Sel.Name) {
					return true
				}
			}
		}
	}
	return false
}

// sortVarUsages orders usages deterministically by file, line, byte offset,
// variable name and semantic key.
func sortVarUsages(out []varUsage) {
	sort.Slice(out, func(i, j int) bool {
		if out[i].file != out[j].file {
			return out[i].file < out[j].file
		}
		if out[i].line != out[j].line {
			return out[i].line < out[j].line
		}
		if out[i].startByte != out[j].startByte {
			return out[i].startByte < out[j].startByte
		}
		if out[i].name != out[j].name {
			return out[i].name < out[j].name
		}
		return out[i].key < out[j].key
	})
}

func i18nImportNames(file *ast.File) map[string]bool {
	localNames := map[string]bool{}
	for _, imp := range file.Imports {
		target, err := strconv.Unquote(imp.Path.Value)
		if err != nil || (target != "i18n" && !strings.HasSuffix(target, "/i18n")) {
			continue
		}
		name := "i18n"
		if imp.Name != nil {
			name = imp.Name.Name
		}
		localNames[name] = true
	}
	return localNames
}

func (m *Manager) findLiteralMCalls() ([]string, error) {
	var out []string
	for _, path := range m.sourceFiles() {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		localNames := i18nImportNames(file)
		if len(localNames) == 0 {
			continue
		}
		rel, _ := filepath.Rel(m.Root, path)
		rel = filepath.ToSlash(rel)
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "M" {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok || !localNames[ident.Name] {
				return true
			}
			if _, ok := call.Args[0].(*ast.BasicLit); ok {
				pos := fset.Position(call.Pos())
				out = append(out, fmt.Sprintf("%s:%d i18n.M must use a generated message variable, not a string literal", rel, pos.Line))
			}
			return true
		})
	}
	sort.Strings(out)
	return out, nil
}

func loadManifest(path string) (Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	var doc Manifest
	if err := json.Unmarshal(raw, &doc); err != nil {
		return doc, fmt.Errorf("invalid manifest %s: %w", path, err)
	}
	return doc, nil
}

func writeManifest(path string, doc Manifest) error {
	// Manifests with removed_slots tombstones use schema_version 2 so older
	// ai18n binaries reject them at the header instead of failing later with an
	// opaque slot error. Manifests without tombstones remain schema_version 1.
	if len(doc.RemovedSlots) > 0 {
		doc.SchemaVersion = 2
	} else {
		doc.SchemaVersion = 1
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}
