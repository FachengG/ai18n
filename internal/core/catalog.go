// Package core implements the ai18n catalog engine: manifest and locale
// management, deterministic tags, readable identifiers, validation, scanning,
// configuration, code generation, the SQLite location index, and watch.
package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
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
	"github.com/mozillazg/go-unidecode"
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
	Tag         string   `json:"tag"`
	Source      string   `json:"source"`
	Key         string   `json:"key,omitempty"`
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
	Messages    []ManifestMessage `json:"messages"`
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
	// maintained by Update (default: backend/i18n/locations.sqlite).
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
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

var localeKeyLinePattern = regexp.MustCompile(`^\s*"((?:\\.|[^"\\])*)"\s*:`)

// stripJSONComments removes // line comments and /* */ block comments outside
// JSON strings, preserving newlines. Kept for legacy JSON/JSONC locale files.
func stripJSONComments(raw []byte) ([]byte, error) {
	out := append([]byte(nil), raw...)
	inString, escaped := false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '/' {
			out[i], out[i+1] = ' ', ' '
			i += 2
			for i < len(raw) && raw[i] != '\n' && raw[i] != '\r' {
				out[i] = ' '
				i++
			}
			i--
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			out[i], out[i+1] = ' ', ' '
			i += 2
			closed := false
			for i < len(raw) {
				if raw[i] == '*' && i+1 < len(raw) && raw[i+1] == '/' {
					out[i], out[i+1] = ' ', ' '
					i++
					closed = true
					break
				}
				if raw[i] != '\n' && raw[i] != '\r' {
					out[i] = ' '
				}
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated block comment")
			}
			continue
		}
	}
	return out, nil
}

// localeFileComments returns leading // comments attached to each key in a
// legacy JSONC locale file.
func localeFileComments(raw []byte) map[string][]string {
	comments := map[string][]string{}
	var pending []string
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if strings.HasPrefix(trimmed, "//") {
			pending = append(pending, trimmed)
			continue
		}
		if trimmed == "" {
			pending = nil
			continue
		}
		if m := localeKeyLinePattern.FindStringSubmatch(trimmed); m != nil {
			var key string
			if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &key); err == nil && len(pending) > 0 {
				comments[key] = append([]string(nil), pending...)
			}
		}
		pending = nil
	}
	return comments
}

func existingLocaleJSONPath(dir, locale string) string {
	path := filepath.Join(dir, locale+".json")
	if _, err := os.Stat(path); err == nil {
		return path
	}
	return ""
}

func localeBundlePath(dir string) string {
	for _, name := range []string{"all.i18n", "bundle.i18n"} {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}

func localeSplitFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".i18n" {
			continue
		}
		if entry.Name() == "all.i18n" || entry.Name() == "bundle.i18n" {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	sort.Strings(files)
	return files
}

func legacyJSONLocales(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		out = append(out, strings.TrimSuffix(entry.Name(), ".json"))
	}
	sort.Strings(out)
	return out
}

func (m *Manager) orderedLocales(localeSet map[string]bool, existingOrder []string) []string {
	out := make([]string, 0, len(localeSet))
	seen := map[string]bool{}
	add := func(locale string) {
		if locale == "" || seen[locale] || !localeSet[locale] {
			return
		}
		seen[locale] = true
		out = append(out, locale)
	}
	// The primary locale is always first; the remaining order is configurable.
	add(m.ResolveSourceLocale())
	for _, locale := range m.LocaleOrder {
		add(strings.TrimSpace(locale))
	}
	for _, locale := range existingOrder {
		add(locale)
	}
	rest := make([]string, 0, len(localeSet))
	for locale := range localeSet {
		if !seen[locale] {
			rest = append(rest, locale)
		}
	}
	sort.Strings(rest)
	for _, locale := range rest {
		add(locale)
	}
	return out
}

// .i18n source format:
//
//	# key-level comment
//	"3FjP":
//	  # translation comment
//	  en-US:
//	    "Coffee"
//	  zh-CN:
//	    "咖啡"
//
// Language markers are syntax, not comments; # lines are comments.
type localeBundle struct {
	locales        map[string]map[string]string
	keyComments    map[string][]string
	localeComments map[string]map[string][]string
	order          []string
	trailing       []string
}

var (
	bundleKeyLinePattern    = regexp.MustCompile(`^"((?:\\.|[^"\\])*)"\s*:\s*(?:#.*)?$`)
	bundleLocaleLinePattern = regexp.MustCompile(`^\s+([A-Za-z0-9][A-Za-z0-9_-]*)\s*:\s*(?:#.*)?$`)
)

func parseLocaleBundle(path string) (*localeBundle, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	b := &localeBundle{
		locales:        map[string]map[string]string{},
		keyComments:    map[string][]string{},
		localeComments: map[string]map[string][]string{},
	}
	lines := strings.Split(string(raw), "\n")
	currentKey, currentLocale := "", ""
	sawValue := false
	var pendingKeyComments, pendingLocaleComments, currentLocaleComments []string
	for i, line := range lines {
		lineNo := i + 1
		rawLine := strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			if currentKey != "" && sawValue {
				currentKey, currentLocale = "", ""
				sawValue = false
				pendingLocaleComments = nil
				currentLocaleComments = nil
			}
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if currentKey == "" {
				pendingKeyComments = append(pendingKeyComments, trimmed)
			} else if currentLocale == "" {
				pendingLocaleComments = append(pendingLocaleComments, trimmed)
			} else {
				currentLocaleComments = append(currentLocaleComments, trimmed)
			}
			continue
		}
		if len(rawLine) == len(strings.TrimLeft(rawLine, " \t")) {
			m := bundleKeyLinePattern.FindStringSubmatch(trimmed)
			if m == nil {
				return nil, fmt.Errorf("%s:%d: expected quoted message tag \"UNID\"", path, lineNo)
			}
			var key string
			if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &key); err != nil {
				return nil, fmt.Errorf("%s:%d: invalid message tag: %w", path, lineNo, err)
			}
			currentKey = key
			currentLocale = ""
			sawValue = false
			if len(pendingKeyComments) > 0 {
				b.keyComments[key] = append([]string(nil), pendingKeyComments...)
				pendingKeyComments = nil
			}
			if len(pendingLocaleComments) > 0 {
				if b.localeComments[key] == nil {
					b.localeComments[key] = map[string][]string{}
				}
				// Comments directly before a new key after a missing blank line
				// are treated as key comments, not locale comments.
				b.keyComments[key] = append(b.keyComments[key], pendingLocaleComments...)
				pendingLocaleComments = nil
			}
			// Reset current locale comments that belonged to a previous entry.
			currentLocaleComments = nil
			continue
		}
		if currentKey == "" {
			return nil, fmt.Errorf("%s:%d: indented line before any message tag", path, lineNo)
		}
		if m := bundleLocaleLinePattern.FindStringSubmatch(rawLine); m != nil {
			if currentLocale != "" {
				return nil, fmt.Errorf("%s:%d: expected a translation value before the next locale marker", path, lineNo)
			}
			if !strings.HasPrefix(rawLine, "  ") || strings.HasPrefix(rawLine, "   ") || strings.HasPrefix(rawLine, "  \t") {
				return nil, fmt.Errorf("%s:%d: locale marker must be indented exactly 2 spaces", path, lineNo)
			}
			locale := strings.TrimSpace(m[1])
			if !validLocaleTag(locale) {
				return nil, fmt.Errorf("%s:%d: invalid locale marker %q", path, lineNo, locale)
			}
			currentLocale = locale
			currentLocaleComments = append([]string(nil), pendingLocaleComments...)
			pendingLocaleComments = nil
			if b.locales[locale] == nil {
				b.locales[locale] = map[string]string{}
				b.order = append(b.order, locale)
			}
			continue
		}
		if currentLocale == "" {
			return nil, fmt.Errorf("%s:%d: expected a locale marker such as en-US", path, lineNo)
		}
		if !strings.HasPrefix(rawLine, "    ") || strings.HasPrefix(rawLine, "     ") || strings.HasPrefix(rawLine, "    \t") {
			return nil, fmt.Errorf("%s:%d: translation value must be indented exactly 4 spaces", path, lineNo)
		}
		var value string
		if err := json.Unmarshal([]byte(trimmed), &value); err != nil {
			return nil, fmt.Errorf("%s:%d: invalid double-quoted translation value: %w", path, lineNo, err)
		}
		if _, dup := b.locales[currentLocale][currentKey]; dup {
			return nil, fmt.Errorf("%s:%d: duplicate translation for tag %s locale %s", path, lineNo, currentKey, currentLocale)
		}
		b.locales[currentLocale][currentKey] = value
		if len(currentLocaleComments) > 0 {
			if b.localeComments[currentKey] == nil {
				b.localeComments[currentKey] = map[string][]string{}
			}
			b.localeComments[currentKey][currentLocale] = append([]string(nil), currentLocaleComments...)
		}
		currentLocaleComments = nil
		currentLocale = ""
		sawValue = true
	}
	b.trailing = append(b.trailing, pendingKeyComments...)
	b.trailing = append(b.trailing, pendingLocaleComments...)
	b.trailing = append(b.trailing, currentLocaleComments...)
	return b, nil
}

func (m *Manager) orderedLocaleTags(keys map[string]bool) []string {
	out := make([]string, 0, len(keys))
	for key := range keys {
		out = append(out, key)
	}
	shuffledKeyOrder(out)
	return out
}

const metadataCommentPrefix = "# ai18n "

func singleLineCommentValue(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

type localeMetadataContext struct {
	messages     map[string]ManifestMessage
	sourceCounts map[string]int
	mode         string
}

func (m *Manager) localeMetadataContext() localeMetadataContext {
	ctx := localeMetadataContext{messages: map[string]ManifestMessage{}, sourceCounts: map[string]int{}, mode: strings.ToLower(strings.TrimSpace(m.MetadataComments))}
	if ctx.mode == "" {
		ctx.mode = "compact"
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return ctx
	}
	for _, msg := range doc.Messages {
		ctx.messages[msg.Tag] = msg
		ctx.sourceCounts[msg.Source]++
	}
	return ctx
}

func metadataFields(msg ManifestMessage) [][2]string {
	var fields [][2]string
	add := func(label, value string) {
		if v := singleLineCommentValue(value); v != "" {
			fields = append(fields, [2]string{label, v})
		}
	}
	add("key", msg.Key)
	add("context", msg.Context)
	add("namespace", msg.Namespace)
	add("scope", msg.Scope)
	add("description", msg.Description)
	return fields
}

func (m *Manager) metadataCommentsForKey(ctx localeMetadataContext, tag string) []string {
	if ctx.mode == "off" {
		return nil
	}
	msg, found := ctx.messages[tag]
	if !found {
		return nil
	}
	fields := metadataFields(msg)
	if len(fields) == 0 {
		return nil
	}
	if ctx.mode != "all" {
		// compact (default) and the legacy "duplicates" alias emit one
		// single-line comment for every message that carries metadata, so
		// backend and unique entries are annotated just like frontend ones.
		parts := make([]string, 0, len(fields))
		for _, field := range fields {
			parts = append(parts, field[0]+"="+strconv.Quote(field[1]))
		}
		return []string{metadataCommentPrefix + strings.Join(parts, " ")}
	}
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		out = append(out, metadataCommentPrefix+field[0]+": "+field[1])
	}
	return out
}

func filterMetadataComments(comments []string) []string {
	out := make([]string, 0, len(comments))
	for _, c := range comments {
		if strings.HasPrefix(strings.TrimSpace(c), metadataCommentPrefix) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func marshalJSONNoHTMLEscape(value any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	out := buf.Bytes()
	if len(out) > 0 && out[len(out)-1] == '\n' {
		out = out[:len(out)-1]
	}
	return out, nil
}

func (m *Manager) formatLocaleBundle(b *localeBundle) (string, error) {
	localeSet := map[string]bool{}
	for name := range b.locales {
		localeSet[name] = true
	}
	ordered := m.orderedLocales(localeSet, b.order)
	keySet := map[string]bool{}
	for _, values := range b.locales {
		for key := range values {
			keySet[key] = true
		}
	}
	keys := m.orderedLocaleTags(keySet)
	metadata := m.localeMetadataContext()
	var out strings.Builder
	for i, key := range keys {
		if i > 0 {
			out.WriteString("\n")
		}
		for _, comment := range m.metadataCommentsForKey(metadata, key) {
			out.WriteString(comment)
			out.WriteString("\n")
		}
		for _, comment := range filterMetadataComments(b.keyComments[key]) {
			out.WriteString(comment)
			out.WriteString("\n")
		}
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return "", err
		}
		out.Write(keyJSON)
		out.WriteString(":\n")
		for _, loc := range ordered {
			for _, comment := range b.localeComments[key][loc] {
				out.WriteString("  ")
				out.WriteString(comment)
				out.WriteString("\n")
			}
			out.WriteString("  ")
			out.WriteString(loc)
			out.WriteString(":\n")
			valueJSON, err := marshalJSONNoHTMLEscape(b.locales[loc][key])
			if err != nil {
				return "", err
			}
			out.WriteString("    ")
			out.Write(valueJSON)
			out.WriteString("\n")
		}
	}
	if len(b.trailing) > 0 {
		if out.Len() > 0 {
			out.WriteString("\n")
		}
		for _, comment := range b.trailing {
			out.WriteString(comment)
			out.WriteString("\n")
		}
	}
	return out.String(), nil
}

func writeStringFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func (m *Manager) writeLocaleBundle(path, locale string, translations map[string]string) error {
	b, err := parseLocaleBundle(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		b = &localeBundle{
			locales:        map[string]map[string]string{},
			keyComments:    map[string][]string{},
			localeComments: map[string]map[string][]string{},
		}
	}
	if b.locales[locale] == nil {
		b.locales[locale] = map[string]string{}
		b.order = append(b.order, locale)
	}
	b.locales[locale] = translations
	content, err := m.formatLocaleBundle(b)
	if err != nil {
		return err
	}
	return writeStringFile(path, content)
}

type localeSplit struct {
	translations map[string]string
	comments     map[string][]string
}

func parseLocaleSplit(path string) (*localeSplit, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := &localeSplit{translations: map[string]string{}, comments: map[string][]string{}}
	var pending []string
	currentKey := ""
	for i, line := range strings.Split(string(raw), "\n") {
		lineNo := i + 1
		rawLine := strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if currentKey == "" {
				pending = append(pending, trimmed)
			}
			continue
		}
		if len(rawLine) == len(strings.TrimLeft(rawLine, " \t")) {
			m := bundleKeyLinePattern.FindStringSubmatch(trimmed)
			if m == nil {
				return nil, fmt.Errorf("%s:%d: expected quoted message tag \"UNID\"", path, lineNo)
			}
			var key string
			if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &key); err != nil {
				return nil, fmt.Errorf("%s:%d: invalid message tag: %w", path, lineNo, err)
			}
			currentKey = key
			if len(pending) > 0 {
				s.comments[key] = append([]string(nil), pending...)
				pending = nil
			}
			continue
		}
		if currentKey == "" {
			return nil, fmt.Errorf("%s:%d: translation value before any message tag", path, lineNo)
		}
		if !strings.HasPrefix(rawLine, "  ") || strings.HasPrefix(rawLine, "   ") || strings.HasPrefix(rawLine, "  \t") {
			return nil, fmt.Errorf("%s:%d: translation value must be indented exactly 2 spaces", path, lineNo)
		}
		var value string
		if err := json.Unmarshal([]byte(trimmed), &value); err != nil {
			return nil, fmt.Errorf("%s:%d: invalid double-quoted translation value: %w", path, lineNo, err)
		}
		if _, dup := s.translations[currentKey]; dup {
			return nil, fmt.Errorf("%s:%d: duplicate translation for tag %s", path, lineNo, currentKey)
		}
		s.translations[currentKey] = value
		currentKey = ""
	}
	return s, nil
}

func (m *Manager) writeLocaleSplitWithComments(path string, translations map[string]string, comments map[string][]string) error {
	keySet := map[string]bool{}
	for key := range translations {
		keySet[key] = true
	}
	keys := m.orderedLocaleTags(keySet)
	metadata := m.localeMetadataContext()
	var out strings.Builder
	for i, key := range keys {
		if i > 0 {
			out.WriteString("\n")
		}
		for _, comment := range m.metadataCommentsForKey(metadata, key) {
			out.WriteString(comment)
			out.WriteString("\n")
		}
		for _, comment := range filterMetadataComments(comments[key]) {
			out.WriteString(comment)
			out.WriteString("\n")
		}
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return err
		}
		valueJSON, err := marshalJSONNoHTMLEscape(translations[key])
		if err != nil {
			return err
		}
		out.Write(keyJSON)
		out.WriteString(":\n  ")
		out.Write(valueJSON)
		out.WriteString("\n")
	}
	return writeStringFile(path, out.String())
}

func (m *Manager) writeLocaleSplit(path string, translations map[string]string) error {
	comments := map[string][]string{}
	if parsed, err := parseLocaleSplit(path); err == nil {
		comments = parsed.comments
	}
	return m.writeLocaleSplitWithComments(path, translations, comments)
}

func hashComment(c string) string {
	c = strings.TrimSpace(c)
	if strings.HasPrefix(c, "//") {
		return "#" + strings.TrimPrefix(c, "//")
	}
	return c
}

func jsonComment(c string) string {
	c = strings.TrimSpace(c)
	if strings.HasPrefix(c, "#") {
		return "//" + strings.TrimPrefix(c, "#")
	}
	return c
}

func writeLocaleJSONWithComments(path string, translations map[string]string, comments map[string][]string) error {
	keys := make([]string, 0, len(translations))
	for key := range translations {
		keys = append(keys, key)
	}
	shuffledKeyOrder(keys)
	var b strings.Builder
	if len(keys) == 0 {
		b.WriteString("{}\n")
		return writeStringFile(path, b.String())
	}
	b.WriteString("{\n")
	for i, key := range keys {
		if i > 0 {
			b.WriteString("\n")
		}
		for _, comment := range comments[key] {
			b.WriteString("  ")
			b.WriteString(jsonComment(comment))
			b.WriteString("\n")
		}
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return err
		}
		valueJSON, err := marshalJSONNoHTMLEscape(translations[key])
		if err != nil {
			return err
		}
		b.WriteString("  ")
		b.Write(keyJSON)
		b.WriteString(": ")
		b.Write(valueJSON)
		if i < len(keys)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return writeStringFile(path, b.String())
}

func writeLocaleJSON(path string, translations map[string]string) error {
	comments := map[string][]string{}
	if raw, err := os.ReadFile(path); err == nil {
		comments = localeFileComments(raw)
	}
	keys := make([]string, 0, len(translations))
	for key := range translations {
		keys = append(keys, key)
	}
	shuffledKeyOrder(keys)
	var b strings.Builder
	if len(keys) == 0 {
		b.WriteString("{}\n")
		return os.WriteFile(path, []byte(b.String()), 0o644)
	}
	b.WriteString("{\n")
	for i, key := range keys {
		if i > 0 {
			b.WriteString("\n")
		}
		for _, comment := range comments[key] {
			b.WriteString("  ")
			b.WriteString(comment)
			b.WriteString("\n")
		}
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return err
		}
		valueJSON, err := marshalJSONNoHTMLEscape(translations[key])
		if err != nil {
			return err
		}
		b.WriteString("  ")
		b.Write(keyJSON)
		b.WriteString(": ")
		b.Write(valueJSON)
		if i < len(keys)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// loadLocales reads the authoritative locale source in dir: aggregate
// all.i18n/bundle.i18n when present, otherwise split <locale>.i18n files and
// legacy JSON/JSONC files. Split .i18n files override same-named JSON files.
func loadLocales(dir string) (map[string]map[string]string, error) {
	if _, err := os.ReadDir(dir); err != nil {
		return nil, err
	}
	if bundle := localeBundlePath(dir); bundle != "" {
		parsed, err := parseLocaleBundle(bundle)
		if err != nil {
			return nil, err
		}
		return parsed.locales, nil
	}
	locales := map[string]map[string]string{}
	for _, locale := range legacyJSONLocales(dir) {
		raw, err := os.ReadFile(filepath.Join(dir, locale+".json"))
		if err != nil {
			return nil, err
		}
		stripped, err := stripJSONComments(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid locale file %s.json: %w", locale, err)
		}
		translations := map[string]string{}
		if err := json.Unmarshal(stripped, &translations); err != nil {
			return nil, fmt.Errorf("invalid locale file %s.json: %w", locale, err)
		}
		locales[locale] = translations
	}
	for _, path := range localeSplitFiles(dir) {
		locale := strings.TrimSuffix(filepath.Base(path), ".i18n")
		parsed, err := parseLocaleSplit(path)
		if err != nil {
			return nil, err
		}
		locales[locale] = parsed.translations
	}
	return locales, nil
}

func (m *Manager) writeLocale(locale string, translations map[string]string) error {
	dir := m.localesDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if bundle := localeBundlePath(dir); bundle != "" {
		return m.writeLocaleBundle(bundle, locale, translations)
	}
	if len(localeSplitFiles(dir)) > 0 {
		return m.writeLocaleSplit(filepath.Join(dir, locale+".i18n"), translations)
	}
	if len(legacyJSONLocales(dir)) > 0 {
		if strings.EqualFold(strings.TrimSpace(m.LocaleFormat), "i18n") {
			return fmt.Errorf("locale_format is i18n but legacy JSON locale files exist; convert first with: ain convert --to i18n --layout bundle --replace")
		}
		return writeLocaleJSON(filepath.Join(dir, locale+".json"), translations)
	}
	switch strings.ToLower(strings.TrimSpace(m.LocaleFormat)) {
	case "i18n":
		if strings.ToLower(strings.TrimSpace(m.LocaleLayout)) == "split" {
			return m.writeLocaleSplit(filepath.Join(dir, locale+".i18n"), translations)
		}
		return m.writeLocaleBundle(filepath.Join(dir, "all.i18n"), locale, translations)
	case "json":
		return writeLocaleJSON(filepath.Join(dir, locale+".json"), translations)
	}
	return writeLocaleJSON(filepath.Join(dir, locale+".json"), translations)
}

func validateSource(sourceLocale, source string) error {
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("source message must not be empty")
	}
	if strings.HasPrefix(strings.ToLower(sourceLocale), "en") && containsCJK(source) {
		return fmt.Errorf("source message for %s must not contain CJK characters", sourceLocale)
	}
	return nil
}

var messageMetadataToken = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]*$`)

// validateMessageMetadata validates the optional semantic identity and
// organization fields of a message. Empty values are always accepted.
func validateMessageMetadata(msg ManifestMessage) error {
	if msg.Key != "" {
		if len(msg.Key) > 128 || !messageMetadataToken.MatchString(msg.Key) {
			return fmt.Errorf("invalid message key %q (expected 1-128 chars: letters, digits, _ . : / -)", msg.Key)
		}
	}
	if msg.Namespace != "" && (len(msg.Namespace) > 64 || !messageMetadataToken.MatchString(msg.Namespace)) {
		return fmt.Errorf("invalid message namespace %q (expected 1-64 chars: letters, digits, _ . : / -)", msg.Namespace)
	}
	if msg.Context != "" && strings.TrimSpace(msg.Context) == "" {
		return fmt.Errorf("message context must not be blank")
	}
	if msg.Scope != "" && msg.Scope != "frontend" && msg.Scope != "backend" && msg.Scope != "shared" {
		return fmt.Errorf("invalid message scope %q (expected frontend, backend, or shared)", msg.Scope)
	}
	return nil
}

func validateTranslation(sourceLocale, locale, source, translation, placeholderOrder string) string {
	if strings.TrimSpace(translation) == "" {
		return "empty translation"
	}
	if strings.HasPrefix(strings.ToLower(locale), "en") && containsCJK(translation) {
		return "CJK in en* translation"
	}
	if locale == sourceLocale && translation != source {
		return fmt.Sprintf("%s translation must equal canonical source", sourceLocale)
	}
	srcVerbs := formatVerbTokens(source)
	outVerbs := formatVerbTokens(translation)
	if len(srcVerbs) != len(outVerbs) {
		return "fmt verb count mismatch"
	}
	for i := range srcVerbs {
		if srcVerbs[i] != outVerbs[i] {
			return "fmt verb order mismatch"
		}
	}
	srcPlaceholders := placeholderToken.FindAllString(source, -1)
	outPlaceholders := placeholderToken.FindAllString(translation, -1)
	if len(srcPlaceholders) != len(outPlaceholders) {
		return "placeholder count mismatch"
	}
	if strings.EqualFold(strings.TrimSpace(placeholderOrder), "any") {
		counts := map[string]int{}
		for _, p := range srcPlaceholders {
			counts[p]++
		}
		for _, p := range outPlaceholders {
			counts[p]--
		}
		for _, n := range counts {
			if n != 0 {
				return "placeholder order mismatch (same placeholder names required)"
			}
		}
		return ""
	}
	for i := range srcPlaceholders {
		if srcPlaceholders[i] != outPlaceholders[i] {
			return "placeholder order mismatch (set placeholder_order: any to allow reordering)"
		}
	}
	return ""
}

// formatVerbTokens extracts Go fmt verbs used for translation validation.
// Escaped "%%" is treated as a literal percent and ignored; prose such as
// "100% organic" (percent preceded by alphanumeric and followed by a space +
// letter) is treated as literal text rather than a format verb.
func formatVerbTokens(text string) []string {
	var out []string
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			continue
		}
		if i+1 < len(text) && text[i+1] == '%' {
			i++
			continue
		}
		prevAlnum := i > 0 && ((text[i-1] >= '0' && text[i-1] <= '9') || (text[i-1] >= 'a' && text[i-1] <= 'z') || (text[i-1] >= 'A' && text[i-1] <= 'Z'))
		if prevAlnum && i+2 < len(text) && text[i+1] == ' ' && ((text[i+2] >= 'a' && text[i+2] <= 'z') || (text[i+2] >= 'A' && text[i+2] <= 'Z')) {
			continue
		}
		j := i + 1
		for j < len(text) && strings.ContainsRune("-+# 0", rune(text[j])) {
			j++
		}
		for j < len(text) && text[j] >= '0' && text[j] <= '9' {
			j++
		}
		if j < len(text) && text[j] == '.' {
			j++
			for j < len(text) && text[j] >= '0' && text[j] <= '9' {
				j++
			}
		}
		if j < len(text) && ((text[j] >= 'a' && text[j] <= 'z') || (text[j] >= 'A' && text[j] <= 'Z') || text[j] == '%') {
			j++
			out = append(out, text[i:j])
			i = j - 1
		}
	}
	return out
}

func (m *Manager) placeholderOrder() string {
	if strings.TrimSpace(m.PlaceholderOrder) == "" {
		return "strict"
	}
	return strings.TrimSpace(m.PlaceholderOrder)
}

func validateManifest(doc Manifest) error {
	if doc.SchemaVersion != 1 || doc.TagPrefix != tagPrefix || doc.TagLength != tagLength || strings.TrimSpace(doc.SourceLocale) == "" {
		return fmt.Errorf("unsupported manifest header: got schema_version=%d tag_prefix=%q tag_length=%d source_locale=%q (expected schema_version=1 tag_prefix=%q tag_length=%d and source_locale; legacy tag_prefix catalogs can be migrated with: ain convert --to i18n --layout bundle --replace)", doc.SchemaVersion, doc.TagPrefix, doc.TagLength, doc.SourceLocale, tagPrefix, tagLength)
	}
	if !validLocaleTag(doc.SourceLocale) {
		return fmt.Errorf("invalid source_locale %q", doc.SourceLocale)
	}
	if strings.TrimSpace(doc.Seed) == "" {
		return fmt.Errorf("manifest seed is required")
	}
	codec, err := NewTagCodec(doc.Seed)
	if err != nil {
		return fmt.Errorf("invalid manifest seed %q: %w", doc.Seed, err)
	}
	for key, code := range doc.LocaleCodes {
		if !validLocaleTag(strings.TrimSpace(key)) {
			return fmt.Errorf("invalid locale_codes key %q", key)
		}
		trimmed := strings.TrimSpace(code)
		if trimmed == "" || len(trimmed) > 16 || !validLocaleIdentifierToken(trimmed) {
			return fmt.Errorf("invalid locale_codes value %q for %q (expected 1-16 ASCII letters/digits starting with a letter)", code, key)
		}
	}
	seenTag := map[string]string{}
	seenKey := map[string]string{}
	seenIdentity := map[string]string{}
	seenSlot := map[int64]bool{}
	total := int64(len(doc.Messages))
	for _, msg := range doc.Messages {
		if msg.Tag == "" || msg.Source == "" {
			return fmt.Errorf("manifest contains empty tag/source")
		}
		slot, ok := codec.SlotForTag(msg.Tag)
		if !ok {
			return fmt.Errorf("invalid message tag %q for seed %s", msg.Tag, doc.Seed)
		}
		if slot < 1 || slot > total || seenSlot[slot] {
			return fmt.Errorf("message tag %q does not match the sequential slot for seed %s (changing the seed resets all tags)", msg.Tag, doc.Seed)
		}
		seenSlot[slot] = true
		if err := validateSource(doc.SourceLocale, msg.Source); err != nil {
			return fmt.Errorf("%w: %q", err, msg.Source)
		}
		if prev, dup := seenTag[msg.Tag]; dup {
			return fmt.Errorf("duplicate manifest message tag=%s (already used by %s)", msg.Tag, prev)
		}
		if err := validateMessageMetadata(msg); err != nil {
			return err
		}
		if msg.Key != "" {
			if prev, dup := seenKey[msg.Key]; dup {
				return fmt.Errorf("duplicate manifest message key %q (tags %s and %s)", msg.Key, prev, msg.Tag)
			}
			seenKey[msg.Key] = msg.Tag
		} else {
			identity := msg.Source + "\x00" + msg.Context
			if prev, dup := seenIdentity[identity]; dup {
				if msg.Context == "" {
					return fmt.Errorf("duplicate manifest message tag=%s source=%q (tags %s and %s); set a distinct key or context to disambiguate identical sources", msg.Tag, msg.Source, prev, msg.Tag)
				}
				return fmt.Errorf("duplicate manifest message tag=%s source=%q context=%q (tags %s and %s)", msg.Tag, msg.Source, msg.Context, prev, msg.Tag)
			}
			seenIdentity[identity] = msg.Tag
		}
		seenTag[msg.Tag] = msg.Tag
	}
	return nil
}

// LocaleIdentifierCode returns the uppercase identifier label for a primary
// locale, derived from its language subtag (for example en-US -> EN,
// zh-CN -> CN, ja-JP -> JP). Unknown language subtags are uppercased as-is and
// an empty locale becomes XX. It is the token used as the <PRIMARY> segment of
// generated variable names.
func LocaleIdentifierCode(locale string) string {
	return localeid.Code(locale)
}

func validLocaleIdentifierToken(value string) bool {
	if value == "" {
		return false
	}
	for i, r := range value {
		if i == 0 {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
				return false
			}
			continue
		}
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func wordsForIdent(source string) []string {
	var words []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			words = append(words, b.String())
			b.Reset()
		}
	}
	for _, r := range source {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return words
}

// originalIdentifierLanguages lists codegen targets whose compilers accept
// Unicode letters directly in identifiers. For these the original source words
// are kept (for example CN_eH3P_美好的一天); other targets fall back to
// romanized/pinyinized ASCII words.
var originalIdentifierLanguages = map[string]bool{
	"go": true, "python": true, "javascript": true, "js": true,
	"typescript": true, "ts": true, "react": true, "vue": true, "angular": true,
	"rust": true, "php": true, "java": true, "csharp": true, "cs": true,
	"c#": true, "ruby": true, "rb": true, "kotlin": true, "kt": true,
}

// romanizeSlug transliterates source words into lowercase ASCII identifier
// words (Chinese becomes pinyin, Japanese/Korean/Russian/etc. are romanized).
func romanizeSlug(source string) string {
	var words []string
	for _, raw := range wordsForIdent(source) {
		latin := unidecode.Unidecode(raw)
		var b strings.Builder
		flush := func() {
			if b.Len() > 0 {
				words = append(words, strings.ToLower(b.String()))
				b.Reset()
			}
		}
		for _, r := range latin {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
				b.WriteRune(r)
			} else {
				flush()
			}
		}
		flush()
	}
	if len(words) > 8 {
		words = words[:8]
	}
	slug := strings.Join(words, "_")
	if slug == "" {
		return "message"
	}
	runes := []rune(slug)
	if len(runes) > 64 {
		slug = strings.TrimRight(string(runes[:64]), "_")
		if slug == "" {
			return "message"
		}
	}
	return slug
}

// messageSlug derives the readable lowercase identifier words from the source
// text (up to 8 words, at most 64 runes). When allowOriginal is true and the
// source uses Unicode letters (such as CJK) the original words are kept;
// otherwise they are romanized/pinyinized to ASCII.
func messageSlug(source string, allowOriginal bool) string {
	if !allowOriginal {
		return romanizeSlug(source)
	}
	words := wordsForIdent(source)
	if len(words) > 8 {
		words = words[:8]
	}
	slug := strings.ToLower(strings.Join(words, "_"))
	if slug == "" {
		return "message"
	}
	runes := []rune(slug)
	if len(runes) > 64 {
		slug = strings.TrimRight(string(runes[:64]), "_")
		if slug == "" {
			return "message"
		}
	}
	return slug
}

// MessageVarName returns the generated exported Go variable name for a
// message: <PRIMARY>_<UNID>_<meaningful_words>, for example
// EN_DrFj_hello_world or CN_eH3P_美好的一天 (romanized when the
// target cannot accept the original characters). The UNID is the stable tag
// suffix and appears right after the primary locale code so two references on
// the same message are easy to compare; readable words follow and are derived
// from the semantic key (or source text), bounded to at most 8 words/64 runes.
func MessageVarName(sourceLocale, source, tag string) string {
	return messageVarNameWithCode(localeid.Code(sourceLocale), source, tag)
}

// buildMessageVarName assembles <PRIMARY>_<UNID>_<slug>; the UNID keeps names
// unique even when two messages share the same readable slug.
func buildMessageVarName(localeCode, tag, slug string) string {
	if localeCode == "" || localeCode[0] < 'A' || localeCode[0] > 'Z' {
		localeCode = "X" + localeCode
	}
	return localeCode + "_" + strings.TrimPrefix(tag, tagPrefix) + "_" + slug
}

// messageVarNameWithCode builds an exported Go variable name from an already
// resolved identifier language token (built-in or manifest locale_codes).
func messageVarNameWithCode(localeCode, source, tag string) string {
	return buildMessageVarName(localeCode, tag, messageSlug(source, originalIdentifierLanguages["go"]))
}

// messageSlugForMessage derives the identifier slug from the semantic key
// when present (for example sync.readiness.title -> sync_readiness_title) and
// otherwise from the canonical source text. Keys are short, stable semantic
// identifiers, so keyed messages keep compact, reviewable variable names even
// when their source copy is long or duplicated across contexts.
func messageSlugForMessage(msg ManifestMessage, allowOriginal bool) string {
	if slugKey := strings.TrimSpace(msg.Key); slugKey != "" && !isDerivedKeyForSource(slugKey, msg.Source) {
		return messageSlug(slugKey, allowOriginal)
	}
	// Empty keys and auto-derived source-slug keys keep the source-based slug so
	// existing generated variable names (including Unicode originals for
	// languages that support them) remain stable after key backfill.
	return messageSlug(msg.Source, allowOriginal)
}

// messageVarNameForMessage builds the exported Go variable name for a
// manifest message using its key (if present) or its source text.
func messageVarNameForMessage(doc Manifest, msg ManifestMessage) string {
	return buildMessageVarName(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Tag, messageSlugForMessage(msg, originalIdentifierLanguages["go"]))
}

func messageComment(source string) string {
	return strings.ReplaceAll(strings.ReplaceAll(source, "\r", " "), "\n", " ")
}

func messageMetaComment(msg ManifestMessage) string {
	parts := []string{}
	if msg.Key != "" {
		parts = append(parts, "key="+msg.Key)
	}
	if msg.Context != "" {
		parts = append(parts, "context="+messageComment(msg.Context))
	}
	if msg.Namespace != "" {
		parts = append(parts, "namespace="+msg.Namespace)
	}
	if msg.Scope != "" {
		parts = append(parts, "scope="+msg.Scope)
	}
	if msg.Description != "" {
		parts = append(parts, "description="+messageComment(msg.Description))
	}
	if len(parts) == 0 {
		return ""
	}
	return " [" + strings.Join(parts, "; ") + "]"
}

func (m *Manager) generatorVersion() string {
	v := strings.TrimSpace(m.GeneratorVersion)
	if v == "" {
		return "dev"
	}
	return v
}

// GeneratorVersionInfo returns the effective provenance version written into
// generated headers and its source: "config:generated_version" when pinned by
// config, "cli" when supplied by the CLI layer, or "default" otherwise.
func (m *Manager) GeneratorVersionInfo() (version, source string) {
	version = m.generatorVersion()
	switch {
	case m.GeneratedVersionPinned:
		source = "config:generated_version"
	case strings.TrimSpace(m.CLIVersion) != "":
		source = "cli"
	default:
		source = "default"
	}
	return version, source
}

// goOutputNeedsMessageKeyType reports whether messages_gen.go must define a
// minimal MessageKey type because no compatible go_runtime target and no
// handwritten Go file in the same directory provides one.
func (m *Manager) goOutputNeedsMessageKeyType(goPath string) bool {
	dir := filepath.Clean(filepath.Dir(goPath))
	for _, target := range m.CodegenTargets {
		lang := strings.ToLower(strings.TrimSpace(target.Language))
		if lang != "go_runtime" && lang != "go-runtime" {
			continue
		}
		pkg := strings.TrimSpace(target.Package)
		if pkg == "" {
			pkg = "i18n"
		}
		if pkg != "i18n" {
			continue
		}
		if filepath.Clean(filepath.Dir(m.resolve(target.Output))) == dir {
			return false
		}
	}
	return !packageDeclaresMessageKey(dir, goPath)
}

// packageDeclaresMessageKey reports whether any non-test .go file in dir other
// than excludePath declares a top-level type named MessageKey. Generated
// messages_gen.go and go_runtime files use it to avoid duplicate declarations.
func packageDeclaresMessageKey(dir, excludePath string) bool {
	exclude := filepath.Clean(excludePath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		if filepath.Clean(path) == exclude {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil || file == nil {
			continue
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if ok && ts.Name != nil && ts.Name.Name == "MessageKey" {
					return true
				}
			}
		}
	}
	return false
}

// generatedOutputPaths returns the resolved paths of configured generated
// outputs (go_output and generate targets) so source scanners skip them
// automatically.
func (m *Manager) generatedOutputPaths() map[string]bool {
	outputs := map[string]bool{}
	if goPath := m.generatedGoPath(); goPath != "" {
		outputs[filepath.Clean(goPath)] = true
	}
	for _, target := range m.CodegenTargets {
		if strings.TrimSpace(target.Output) == "" {
			continue
		}
		outputs[filepath.Clean(m.resolve(target.Output))] = true
	}
	return outputs
}

func renderMessagesGen(doc Manifest, version string, includeMessageKeyType bool, locales map[string]map[string]string, localeOrder []string) string {
	var b strings.Builder
	b.WriteString("// Code generated by ai18n. DO NOT EDIT.\n")
	fmt.Fprintf(&b, "// ai18n schema=1 seed=%s version=%s\n\n", doc.Seed, version)
	b.WriteString("package i18n\n\n")
	if includeMessageKeyType {
		b.WriteString("// MessageKey identifies a generated catalog message. Non-zero values come\n")
		b.WriteString("// only from generated EN_<UNID>_<slug> variables in this file.\n")
		b.WriteString("type MessageKey struct {\n\tsource string\n\ttag    string\n}\n\n")
	}
	b.WriteString("// Generated message keys (source text + stable variable-length tag suffix).\n")
	b.WriteString("var (\n")
	for _, msg := range doc.Messages {
		name := messageVarNameForMessage(doc, msg)
		commentSource := messageComment(msg.Source)
		comment := fmt.Sprintf("// %s is %s (%s)%s.", name, strconv.Quote(commentSource), msg.Tag, messageMetaComment(msg))
		comment = withCommentTranslations(comment, commentTranslations(doc, locales, localeOrder, msg))
		fmt.Fprintf(&b, "\t%s\n", comment)
		single := fmt.Sprintf("\t%s = MessageKey{source: %s, tag: %s}", name, strconv.Quote(msg.Source), strconv.Quote(msg.Tag))
		if len(single) <= generatedLineLimit {
			b.WriteString(single)
			b.WriteString("\n\n")
		} else {
			fmt.Fprintf(&b, "\t%s = MessageKey{\n\t\tsource: %s,\n\t\ttag:    %s,\n\t}\n\n", name, strconv.Quote(msg.Source), strconv.Quote(msg.Tag))
		}
	}
	b.WriteString(")\n")
	hasKeys := false
	for _, msg := range doc.Messages {
		if msg.Key != "" {
			hasKeys = true
			break
		}
	}
	if hasKeys {
		b.WriteString("\n// Semantic message keys (key -> generated MessageKey variable).\n")
		b.WriteString("var MessageKeys = map[string]MessageKey{\n")
		for _, msg := range doc.Messages {
			if msg.Key == "" {
				continue
			}
			fmt.Fprintf(&b, "\t%s: %s,\n", strconv.Quote(msg.Key), messageVarNameForMessage(doc, msg))
		}
		b.WriteString("}\n")
	}
	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		return b.String()
	}
	return string(formatted)
}

func (m *Manager) filteredGoOutputDoc(doc Manifest) (Manifest, error) {
	if strings.TrimSpace(m.GoOutputScope) == "" && strings.TrimSpace(m.GoOutputNamespace) == "" {
		return doc, nil
	}
	filtered, err := filterMessagesForOptions(doc.Messages, CodegenOptions{
		MessageNamespace: m.GoOutputNamespace,
		MessageScope:     m.GoOutputScope,
	})
	if err != nil {
		return doc, err
	}
	doc.Messages = filtered
	return doc, nil
}

func (m *Manager) syncGeneratedGo(doc Manifest) error {
	if err := validateManifest(doc); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}
	path := m.generatedGoPath()
	if path == "" {
		return nil
	}
	filteredDoc, err := m.filteredGoOutputDoc(doc)
	if err != nil {
		return err
	}
	commentLocales, _ := loadLocales(m.localesDir())
	want := renderMessagesGen(filteredDoc, m.generatorVersion(), m.goOutputNeedsMessageKeyType(path), commentLocales, m.LocaleOrder)
	raw, err := os.ReadFile(path)
	if err == nil && string(raw) == want {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(want), 0o644)
}

// unknownUsageError formats unknown generated-variable and semantic-key
// references with an accurate label while keeping the historical variable-only
// message unchanged.
func unknownUsageError(unknown []string) error {
	hasVar, hasKey := false, false
	for _, item := range unknown {
		if strings.Contains(item, " unknown message key ") {
			hasKey = true
		} else {
			hasVar = true
		}
	}
	label := "unknown message references"
	switch {
	case hasKey && !hasVar:
		label = "unknown message keys"
	case hasVar && !hasKey:
		label = "unknown message variables"
	}
	return fmt.Errorf("%s:\n  %s", label, strings.Join(unknown, "\n  "))
}

func manifestLocations(doc Manifest, usages []varUsage) (map[string][]string, []string) {
	byName := map[string]ManifestMessage{}
	byKey := map[string]ManifestMessage{}
	for _, msg := range doc.Messages {
		byName[messageVarNameForMessage(doc, msg)] = msg
		if msg.Key != "" {
			byKey[msg.Key] = msg
		}
	}
	locs := map[string]map[string]bool{}
	var unknown []string
	for _, u := range usages {
		var msg ManifestMessage
		var ok bool
		if u.key != "" {
			msg, ok = byKey[u.key]
			if !ok {
				unknown = append(unknown, fmt.Sprintf("%s:%d unknown message key %s", u.file, u.line, u.key))
				continue
			}
		} else {
			msg, ok = byName[u.name]
			if !ok {
				unknown = append(unknown, unknownGoMessageVariableLine(doc, u.file, u.line, u.name))
				continue
			}
		}
		if locs[msg.Tag] == nil {
			locs[msg.Tag] = map[string]bool{}
		}
		locs[msg.Tag][u.file] = true
	}
	out := map[string][]string{}
	for _, msg := range doc.Messages {
		files := make([]string, 0, len(locs[msg.Tag]))
		for file := range locs[msg.Tag] {
			files = append(files, file)
		}
		sort.Strings(files)
		out[msg.Tag] = files
	}
	sort.Strings(unknown)
	return out, unknown
}

// Add adds a canonical message in the primary language (or returns the existing
// one), auto-generates its tag, primary locale entry, empty scaffolds for every
// additional locale, and the Go variable, applies any provided additional
// language translations, and regenerates all configured codegen targets.
// translations maps any BCP-47 locale tag to its translation of source.
func (m *Manager) Add(source string, translations map[string]string) (MessageInfo, error) {
	return m.AddMessage(MessageInput{Source: source, Translations: translations})
}

func normalizeMessageInput(in MessageInput) MessageInput {
	in.Key = strings.TrimSpace(in.Key)
	in.Context = strings.TrimSpace(in.Context)
	in.Description = strings.TrimSpace(in.Description)
	in.Namespace = strings.TrimSpace(in.Namespace)
	in.Scope = strings.ToLower(strings.TrimSpace(in.Scope))
	in.Tag = normalizeTagSelector(in.Tag)
	return in
}

func sortedStringSet(set map[string]bool) []string {
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for value := range set {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func describeMessageChoice(msg ManifestMessage) string {
	parts := []string{"tag=" + msg.Tag}
	if msg.Key != "" {
		parts = append(parts, "key="+msg.Key)
	}
	if msg.Context != "" {
		parts = append(parts, "context="+strconv.Quote(msg.Context))
	}
	return strings.Join(parts, " ")
}

// AddOptions controls AddMessageWithOptions and AddBatch.
type AddOptions struct {
	DryRun     bool
	NoGenerate bool
}

// TranslationConflict reports one locale where duplicate-source messages in a
// migration batch carry differing translations.
type TranslationConflict struct {
	Locale string   `json:"locale"`
	Values []string `json:"values"`
	Tags   []string `json:"tags"`
}

// SourceCollision groups migrated messages that share canonical source text.
type SourceCollision struct {
	Source string `json:"source"`
	Count  int    `json:"count"`
	// Tags is sorted; Keys, Contexts, Namespaces, and Scopes are parallel
	// arrays aligned with Tags (empty string when that message has no value).
	Tags       []string              `json:"tags"`
	Keys       []string              `json:"keys,omitempty"`
	Contexts   []string              `json:"contexts,omitempty"`
	Namespaces []string              `json:"namespaces,omitempty"`
	Scopes     []string              `json:"scopes,omitempty"`
	Conflicts  []TranslationConflict `json:"conflicts,omitempty"`
}

// MessageMapping maps a semantic key to its generated tag and variable name.
type MessageMapping struct {
	Key      string `json:"key"`
	Tag      string `json:"tag"`
	Variable string `json:"variable"`
	Source   string `json:"source"`
	Existed  bool   `json:"existed"`
}

// AddBatchReport summarizes an AddBatch / AddMessageWithOptions run.
type AddBatchReport struct {
	DryRun           bool              `json:"dry_run"`
	Total            int               `json:"total"`
	Added            int               `json:"added"`
	Existing         int               `json:"existing"`
	Translations     int               `json:"translations"`
	SourceCollisions []SourceCollision `json:"source_collisions,omitempty"`
	Mappings         []MessageMapping  `json:"mappings,omitempty"`
	Items            []MessageInfo     `json:"items"`
}

// AddMessage adds or reuses one catalog message with default options.
func (m *Manager) AddMessage(in MessageInput) (MessageInfo, error) {
	return m.AddMessageWithOptions(in, AddOptions{})
}

// AddMessageWithOptions adds or reuses one catalog message. DryRun previews
// the allocated tag/variable and metadata without writing files; NoGenerate
// skips regenerating configured codegen targets (Go output is still refreshed).
func (m *Manager) AddMessageWithOptions(in MessageInput, opts AddOptions) (MessageInfo, error) {
	report, err := m.AddBatch([]MessageInput{in}, opts)
	if err != nil {
		return MessageInfo{}, err
	}
	return report.Items[0], nil
}

// AddBatch adds or reuses many catalog messages atomically and efficiently:
// the manifest and locale files are read once, validated in memory, written
// once, and configured codegen targets are regenerated once. On any error no
// files are changed. Source text is preserved byte-for-byte (including
// leading/trailing whitespace); only whitespace-only sources are rejected.
func (m *Manager) AddBatch(inputs []MessageInput, opts AddOptions) (AddBatchReport, error) {
	report := AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: make([]MessageInfo, 0, len(inputs))}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return report, err
	}
	sourceLocale := doc.SourceLocale
	if m.SourceLocale != "" {
		sourceLocale = m.SourceLocale
	}
	if sourceLocale == "" {
		return report, fmt.Errorf("no primary locale configured (initialize the catalog with \"ain init --source-locale <locale>\")")
	}
	doc.SourceLocale = sourceLocale
	keysAssigned := assignMissingKeys(&doc)
	if err := validateManifest(doc); err != nil {
		return report, fmt.Errorf("invalid existing manifest: %w", err)
	}
	usedKeys := make(map[string]string, len(doc.Messages))
	for _, msg := range doc.Messages {
		if msg.Key != "" {
			usedKeys[msg.Key] = messageIdentity(msg)
		}
	}
	codec, err := NewTagCodec(doc.Seed)
	if err != nil {
		return report, err
	}
	maxSlot := int64(0)
	for _, msg := range doc.Messages {
		if slot, ok := codec.SlotForTag(msg.Tag); ok && slot > maxSlot {
			maxSlot = slot
		}
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return report, err
	}
	providedByTag := map[string]map[string]string{}
	manifestChanged := keysAssigned

	fail := func(index int, err error) (AddBatchReport, error) {
		if len(inputs) > 1 {
			return AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: []MessageInfo{}}, fmt.Errorf("item %d: %w", index+1, err)
		}
		return AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: []MessageInfo{}}, err
	}
	for index, rawInput := range inputs {
		in := normalizeMessageInput(rawInput)
		if in.Tag != "" {
			var target *ManifestMessage
			for i := range doc.Messages {
				if doc.Messages[i].Tag == in.Tag {
					target = &doc.Messages[i]
					break
				}
			}
			if target == nil {
				return fail(index, fmt.Errorf("unknown message tag %s", in.Tag))
			}
			if in.Source == "" {
				in.Source = target.Source
			}
			if in.Key == "" {
				in.Key = target.Key
			}
			if in.Context == "" && in.Key == "" {
				in.Context = target.Context
			}
		}
		if err := validateSource(sourceLocale, in.Source); err != nil {
			return fail(index, err)
		}
		meta := ManifestMessage{Source: in.Source, Key: in.Key, Context: in.Context, Description: in.Description, Namespace: in.Namespace, Scope: in.Scope}
		if err := validateMessageMetadata(meta); err != nil {
			return fail(index, err)
		}
		provided := map[string]string{}
		for locale, text := range in.Translations {
			if !validLocaleTag(locale) {
				return fail(index, fmt.Errorf("invalid locale tag %q", locale))
			}
			if locale == sourceLocale {
				return fail(index, fmt.Errorf("cannot add a translation for the primary locale %s", locale))
			}
			if reason := validateTranslation(sourceLocale, locale, in.Source, text, m.placeholderOrder()); reason != "" {
				detail := fmt.Sprintf("source %q", in.Source)
				if in.Key != "" {
					detail = fmt.Sprintf("key %q, %s", in.Key, detail)
				}
				return fail(index, fmt.Errorf("invalid %s translation: %s (%s)", locale, reason, detail))
			}
			provided[locale] = text
		}

		matchIdx := -1
		if in.Key != "" {
			for i := range doc.Messages {
				if doc.Messages[i].Key != in.Key {
					continue
				}
				if doc.Messages[i].Source != in.Source {
					return fail(index, fmt.Errorf("message key %q is already used by source %q; choose a new --key or update the existing message", in.Key, doc.Messages[i].Source))
				}
				matchIdx = i
				break
			}
		} else {
			// Match an existing message with the same source+context even when
			// it already has a key (including auto-derived backfilled keys), so
			// repeated bare adds stay idempotent.
			var exact []int
			for i := range doc.Messages {
				msg := &doc.Messages[i]
				if msg.Source == in.Source && msg.Context == in.Context {
					exact = append(exact, i)
				}
			}
			if len(exact) == 1 {
				matchIdx = exact[0]
			} else if len(exact) > 1 {
				return fail(index, fmt.Errorf("source %q with context %q matches multiple messages; pass --key to select one", in.Source, in.Context))
			}
			if matchIdx == -1 {
				var candidates []string
				for _, msg := range doc.Messages {
					if msg.Source == in.Source {
						candidates = append(candidates, describeMessageChoice(msg))
					}
				}
				if len(candidates) > 0 && in.Context == "" {
					return fail(index, fmt.Errorf("source %q already exists with a different context or key (%s); pass --context or --key to distinguish this message", in.Source, strings.Join(candidates, "; ")))
				}
			}
		}

		existed := matchIdx >= 0
		var msg ManifestMessage
		if existed {
			msg = doc.Messages[matchIdx]
			tagUpdate := in.Tag != ""
			if !tagUpdate && in.Context != "" && msg.Context != in.Context {
				return fail(index, fmt.Errorf("message %s already has context %q; (key, source, context) is immutable for idempotent add (use a new key/context or an explicit tag-targeted batch update)", msg.Tag, msg.Context))
			}
			if !tagUpdate {
				for locale, text := range provided {
					if existing := locales[locale][msg.Tag]; existing != "" && existing != text {
						return fail(index, fmt.Errorf("translation for locale %s tag %s already exists (%q); use ain set or a batch item with tag/unid to update it", locale, msg.Tag, existing))
					}
				}
			}
			changed := false
			if in.Context != "" && msg.Context != in.Context {
				msg.Context = in.Context
				changed = true
			}
			if in.Description != "" && msg.Description != in.Description {
				msg.Description = in.Description
				changed = true
			}
			if in.Namespace != "" && msg.Namespace != in.Namespace {
				msg.Namespace = in.Namespace
				changed = true
			}
			if in.Scope != "" && msg.Scope != in.Scope {
				msg.Scope = in.Scope
				changed = true
			}
			if changed {
				doc.Messages[matchIdx] = msg
				manifestChanged = true
			}
			report.Existing++
		} else {
			if maxSlot >= codec.TotalSlots() {
				return fail(index, fmt.Errorf("tag space exhausted"))
			}
			maxSlot++
			tag := codec.TagForSlot(maxSlot)
			if tag == "" {
				return fail(index, fmt.Errorf("tag space exhausted"))
			}
			if in.Key == "" {
				identity := messageIdentity(ManifestMessage{Source: in.Source, Context: in.Context})
				in.Key = deriveMissingKey(ManifestMessage{Source: in.Source, Context: in.Context}, identity, usedKeys)
				usedKeys[in.Key] = identity
			}
			msg = ManifestMessage{
				Tag: tag, Source: in.Source, Key: in.Key, Context: in.Context,
				Description: in.Description, Namespace: in.Namespace, Scope: in.Scope,
				Locations: []string{},
			}
			doc.Messages = append(doc.Messages, msg)
			manifestChanged = true
			report.Added++
		}
		if len(provided) > 0 {
			if providedByTag[msg.Tag] == nil {
				providedByTag[msg.Tag] = map[string]string{}
			}
			for locale, text := range provided {
				providedByTag[msg.Tag][locale] = text
				report.Translations++
			}
		}
		report.Items = append(report.Items, MessageInfo{
			Tag: msg.Tag, Source: msg.Source, Key: msg.Key, Context: msg.Context,
			Description: msg.Description, Namespace: msg.Namespace, Scope: msg.Scope,
			VarName: messageVarNameForMessage(doc, msg), Existed: existed,
		})
	}
	if err := validateManifest(doc); err != nil {
		return AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: []MessageInfo{}}, err
	}
	// Build machine-readable key -> tag/variable mappings and a duplicate-source
	// collision report (including translation conflicts) for migration workflows.
	mappingSeen := map[string]bool{}
	for i, info := range report.Items {
		key := info.Key
		if key == "" && i < len(inputs) {
			key = strings.TrimSpace(inputs[i].Key)
		}
		if key == "" || mappingSeen[info.Tag] {
			continue
		}
		mappingSeen[info.Tag] = true
		report.Mappings = append(report.Mappings, MessageMapping{
			Key: key, Tag: info.Tag, Variable: info.VarName, Source: info.Source, Existed: info.Existed,
		})
	}
	type collisionTagInfo struct {
		key, context, namespace, scope string
	}
	type collisionAccum struct {
		tagInfo   map[string]collisionTagInfo
		valueTags map[string]map[string]map[string]bool
	}
	// Report duplicate-source groups that involve at least one message from
	// this batch, including existing messages in the catalog (for example a
	// frontend migration colliding with backend messages). This makes
	// cross-catalog source collisions and differing translations visible.
	batchSources := map[string]bool{}
	for _, info := range report.Items {
		batchSources[info.Source] = true
	}
	groupBySource := map[string]*collisionAccum{}
	var sourceOrder []string
	for _, msg := range doc.Messages {
		if !batchSources[msg.Source] {
			continue
		}
		acc := groupBySource[msg.Source]
		if acc == nil {
			acc = &collisionAccum{
				tagInfo:   map[string]collisionTagInfo{},
				valueTags: map[string]map[string]map[string]bool{},
			}
			groupBySource[msg.Source] = acc
			sourceOrder = append(sourceOrder, msg.Source)
		}
		if _, seen := acc.tagInfo[msg.Tag]; seen {
			continue
		}
		acc.tagInfo[msg.Tag] = collisionTagInfo{
			key: msg.Key, context: msg.Context, namespace: msg.Namespace, scope: msg.Scope,
		}
		localeSet := map[string]bool{sourceLocale: true}
		for locale := range locales {
			localeSet[locale] = true
		}
		for locale := range providedByTag[msg.Tag] {
			localeSet[locale] = true
		}
		for locale := range localeSet {
			text := ""
			if values := locales[locale]; values != nil {
				text = values[msg.Tag]
			}
			if locale == sourceLocale {
				// Source locale canonical value is the message source; new tags
				// may not be present in the pre-write locales map yet.
				text = msg.Source
			}
			if provided := providedByTag[msg.Tag]; provided != nil {
				if v, ok := provided[locale]; ok {
					text = v
				}
			}
			if text == "" {
				continue
			}
			if acc.valueTags[locale] == nil {
				acc.valueTags[locale] = map[string]map[string]bool{}
			}
			if acc.valueTags[locale][text] == nil {
				acc.valueTags[locale][text] = map[string]bool{}
			}
			acc.valueTags[locale][text][msg.Tag] = true
		}
	}
	sort.Strings(sourceOrder)
	for _, source := range sourceOrder {
		acc := groupBySource[source]
		if len(acc.tagInfo) < 2 {
			continue
		}
		tags := make([]string, 0, len(acc.tagInfo))
		for tag := range acc.tagInfo {
			tags = append(tags, tag)
		}
		sort.Strings(tags)
		group := SourceCollision{Source: source, Count: len(tags), Tags: tags}
		for _, tag := range tags {
			info := acc.tagInfo[tag]
			group.Keys = append(group.Keys, info.key)
			group.Contexts = append(group.Contexts, info.context)
			group.Namespaces = append(group.Namespaces, info.namespace)
			group.Scopes = append(group.Scopes, info.scope)
		}
		localesList := make([]string, 0, len(acc.valueTags))
		for locale := range acc.valueTags {
			localesList = append(localesList, locale)
		}
		sort.Strings(localesList)
		for _, locale := range localesList {
			values := acc.valueTags[locale]
			if len(values) < 2 {
				continue
			}
			conflict := TranslationConflict{Locale: locale}
			valList := make([]string, 0, len(values))
			for value := range values {
				valList = append(valList, value)
			}
			sort.Strings(valList)
			conflict.Values = valList
			allTags := map[string]bool{}
			for _, tags := range values {
				for tag := range tags {
					allTags[tag] = true
				}
			}
			conflict.Tags = sortedStringSet(allTags)
			group.Conflicts = append(group.Conflicts, conflict)
		}
		report.SourceCollisions = append(report.SourceCollisions, group)
	}
	if opts.DryRun {
		return report, nil
	}
	if manifestChanged {
		if err := writeManifest(m.manifestPath(), doc); err != nil {
			return AddBatchReport{}, err
		}
	}
	// Ensure every locale needed by translations exists, scaffold every current
	// tag, apply primary sources and provided translations, then write once.
	for _, translations := range providedByTag {
		for locale := range translations {
			if _, ok := locales[locale]; !ok {
				locales[locale] = map[string]string{}
			}
		}
	}
	if _, ok := locales[sourceLocale]; !ok {
		locales[sourceLocale] = map[string]string{}
	}
	localeNames := make([]string, 0, len(locales))
	for locale := range locales {
		localeNames = append(localeNames, locale)
	}
	sort.Strings(localeNames)
	for _, locale := range localeNames {
		messages := locales[locale]
		for _, msg := range doc.Messages {
			if _, ok := messages[msg.Tag]; !ok {
				if locale == sourceLocale {
					messages[msg.Tag] = msg.Source
				} else {
					messages[msg.Tag] = ""
				}
			}
			if locale == sourceLocale {
				messages[msg.Tag] = msg.Source
			}
		}
		for tag, translations := range providedByTag {
			if text, ok := translations[locale]; ok {
				messages[tag] = text
			}
		}
		if err := m.writeLocale(locale, messages); err != nil {
			return AddBatchReport{}, err
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return AddBatchReport{}, err
	}
	if !opts.NoGenerate {
		if _, err := m.generateTargets(); err != nil {
			return AddBatchReport{}, err
		}
	}
	return report, nil
}

// SetTranslation applies a translation by canonical source text (no manual tag/hash).
func (m *Manager) SetTranslation(locale, source, text string) error {
	return m.SetTranslationFor(locale, MessageSelector{Source: source}, text)
}

// SetTranslationForKey applies a translation by stable semantic key.
func (m *Manager) SetTranslationForKey(locale, key, text string) error {
	return m.SetTranslationFor(locale, MessageSelector{Key: key}, text)
}

// SetTranslationFor applies a translation selected by selector. Key selects a
// message by semantic key; otherwise Source (optionally narrowed by Context)
// selects it. Ambiguous sources return an error listing the candidate
// key/context values so callers can pick one explicitly.
func (m *Manager) SetTranslationFor(locale string, sel MessageSelector, text string) error {
	sel.Key = strings.TrimSpace(sel.Key)
	sel.Context = strings.TrimSpace(sel.Context)
	sel.Tag = normalizeTagSelector(sel.Tag)
	hasSelector := sel.Tag != "" || sel.Key != "" || strings.TrimSpace(sel.Source) != ""
	if strings.TrimSpace(locale) == "" || strings.TrimSpace(text) == "" || !hasSelector {
		if sel.Key != "" {
			return fmt.Errorf("locale, key and text are required")
		}
		if sel.Tag != "" {
			return fmt.Errorf("locale, tag and text are required")
		}
		return fmt.Errorf("locale, source and text are required")
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return err
	}
	if err := validateManifest(doc); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}
	var matches []*ManifestMessage
	if sel.Tag != "" {
		for i := range doc.Messages {
			if doc.Messages[i].Tag == sel.Tag {
				matches = append(matches, &doc.Messages[i])
				break
			}
		}
		if len(matches) == 0 {
			return fmt.Errorf("message tag %q not found", sel.Tag)
		}
	} else if sel.Key != "" {
		for i := range doc.Messages {
			msg := &doc.Messages[i]
			if msg.Key != sel.Key {
				continue
			}
			if strings.TrimSpace(sel.Source) != "" && msg.Source != sel.Source {
				return fmt.Errorf("message key %q has source %q, not %q", sel.Key, msg.Source, sel.Source)
			}
			matches = append(matches, msg)
		}
		if len(matches) == 0 {
			return fmt.Errorf("message key %q not found", sel.Key)
		}
	} else {
		for i := range doc.Messages {
			msg := &doc.Messages[i]
			if msg.Source != sel.Source {
				continue
			}
			if sel.Context != "" && msg.Context != sel.Context {
				continue
			}
			matches = append(matches, msg)
		}
		if len(matches) == 0 {
			return fmt.Errorf("source message not found: %q (add it first with: ain add %q)", sel.Source, sel.Source)
		}
		if len(matches) > 1 {
			choices := make([]string, 0, len(matches))
			for _, msg := range matches {
				choices = append(choices, describeMessageChoice(*msg))
			}
			return fmt.Errorf("source %q is ambiguous across multiple messages (%s); pass --key or --context to select one", sel.Source, strings.Join(choices, "; "))
		}
	}
	msg := matches[0]
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return err
	}
	translations, ok := locales[locale]
	if !ok {
		return fmt.Errorf("locale %s does not exist (create it with \"ain new-locale <locale>\")", locale)
	}
	if reason := validateTranslation(doc.SourceLocale, locale, msg.Source, text, m.placeholderOrder()); reason != "" {
		return fmt.Errorf("invalid translation for %s: %s", locale, reason)
	}
	translations[msg.Tag] = text
	if err := m.writeLocale(locale, translations); err != nil {
		return err
	}
	// Refresh the Go output (its hover comments include every locale's
	// translation) and configured codegen targets so generated freshness stays
	// valid after a set edit.
	if err := m.syncGeneratedGo(doc); err != nil {
		return err
	}
	_, err = m.generateTargets()
	return err
}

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
			add(m.resolve(target.Output))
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
	assignMissingKeys(&doc)
	if err := validateManifest(doc); err != nil {
		return UpdateReport{}, fmt.Errorf("invalid existing manifest: %w", err)
	}
	usages, err := m.refreshLocationsIndex(doc)
	if err != nil {
		return UpdateReport{}, err
	}
	locs, unknown := manifestLocations(doc, usages)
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

// Check validates manifest tags, usage locations, generated Go variables and
// configured codegen interfaces, locale completeness/verb order/source rules
// and raw-literal call absence.
func (m *Manager) Check() (CheckReport, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return CheckReport{}, err
	}
	report := CheckReport{Messages: len(doc.Messages), Vars: len(doc.Messages)}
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
		return CheckReport{}, err
	}
	report.Usages = len(usages)
	locs, unknown := manifestLocations(doc, usages)
	report.Violations = append(report.Violations, unknown...)
	frontendScan, err := m.scanFrontendUsages(doc)
	if err != nil {
		return CheckReport{}, err
	}
	frontendUsed := frontendScan.used
	report.FrontendUsages = frontendScan.usages
	report.FrontendDynamicUsages = frontendScan.dynamicUsages
	report.Violations = append(report.Violations, frontendScan.violations...)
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
		if len(want) == 0 && !frontendUsed[msg.Tag] {
			report.Unused++
		} else {
			report.Used++
		}
	}
	if m.UnusedThreshold != nil && report.Unused > *m.UnusedThreshold {
		report.Violations = append(report.Violations, fmt.Sprintf("unused message count %d exceeds unused_threshold %d", report.Unused, *m.UnusedThreshold))
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return CheckReport{}, err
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
	for _, locale := range localeNames {
		translations := locales[locale]
		known := map[string]bool{}
		for _, msg := range doc.Messages {
			known[msg.Tag] = true
			translation, ok := translations[msg.Tag]
			if !ok {
				report.Violations = append(report.Violations, fmt.Sprintf("locale %s missing tag %s (%q)", locale, msg.Tag, msg.Source))
				report.MissingHints = true
				continue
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
		} else if raw, err := os.ReadFile(goPath); err != nil || normalizeGeneratedVersion(string(raw)) != normalizeGeneratedVersion(renderMessagesGen(filteredDoc, m.generatorVersion(), m.goOutputNeedsMessageKeyType(goPath), locales, m.LocaleOrder)) {
			report.Violations = append(report.Violations, "messages_gen.go is stale or missing (run \"ain update\")")
		}
	}
	for _, target := range m.CodegenTargets {
		opts := codegenOptionsFromTarget(target)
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
		return CheckReport{}, err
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
	keysAssigned := assignMissingKeys(&doc)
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
				NewVariable: messageVarNameForMessage(doc, msg),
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
			Tag: msg.Tag, Unid: unid, Variable: messageVarNameForMessage(doc, msg),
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
