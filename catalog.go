// Package ai18n maintains a tagged message catalog with a configurable
// canonical source locale, per-locale JSON translations, and generated message
// variables that give compile-time checking and IDE hover documentation across
// Go backends and React/Vue frontends.
package ai18n

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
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
	tagPrefix = "m_"
	// tagLength bounds the shortest generated tag width (4..12).
	tagLength = handyid.MinLength
	// DefaultSeed is the built-in stable seed used when no custom seed is
	// requested. It is stored in the manifest; changing it later would reset
	// every tag.
	DefaultSeed = "ai18n"
)

// RandomSeed generates a cryptographically random catalog seed for projects
// that explicitly want a custom seed (for example to keep tag namespaces
// separate across projects). The seed is stored in the manifest; changing it
// later resets every tag.
func RandomSeed() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random seed: %w", err)
	}
	return DefaultSeed + "-" + hex.EncodeToString(buf), nil
}

// TagCodec maps sequential 1-based catalog slots to stable variable-length
// tags for one catalog seed using the frozen github.com/FachengG/handyid
// format. Tags are deterministic, collision-free and reversible to their slot.
type TagCodec struct {
	generator *handyid.Generator
}

// NewTagCodec builds the deterministic tag codec for seed. Any non-blank seed
// is accepted; the codec is bound to that seed, so changing it changes every
// tag.
func NewTagCodec(seed string) (*TagCodec, error) {
	if err := handyid.ValidateSeed(seed); err != nil {
		return nil, fmt.Errorf("invalid catalog seed: %w", err)
	}
	generator, err := handyid.NewChecked(seed)
	if err != nil {
		return nil, fmt.Errorf("invalid catalog seed: %w", err)
	}
	return &TagCodec{generator: generator}, nil
}

// Seed returns the seed this codec was created with.
func (c *TagCodec) Seed() string { return c.generator.Seed() }

// Alphabet returns the deterministic shuffled alphabet for this seed.
func (c *TagCodec) Alphabet() string { return c.generator.Alphabet() }

// TotalSlots returns the number of addressable 1-based slots (all widths).
func (c *TagCodec) TotalSlots() int64 { return c.generator.Format().TotalSlots }

// TagForSlot returns the stable tag for a 1-based sequential catalog slot.
// Four-character tags are allocated first, then 5 through 12 characters as
// each width fills. Out-of-range slots return "".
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
	Tag       string   `json:"tag"`
	Source    string   `json:"source"`
	Locations []string `json:"locations"`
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
	Tag     string `json:"tag"`
	Source  string `json:"source"`
	VarName string `json:"var_name"`
	Existed bool   `json:"existed"`
}

// MissingTranslation is an untranslated message in one locale.
type MissingTranslation struct {
	Locale string `json:"locale"`
	Tag    string `json:"tag"`
	Source string `json:"source"`
}

// UpdateReport summarizes an Update call.
type UpdateReport struct {
	Messages int            `json:"messages"`
	Usages   int            `json:"usages"`
	Vars     int            `json:"vars"`
	Added    map[string]int `json:"added"`
}

// CheckReport summarizes a Check call; empty Violations means success.
type CheckReport struct {
	Locales      []string `json:"locales"`
	Messages     int      `json:"messages"`
	Vars         int      `json:"vars"`
	Usages       int      `json:"usages"`
	Unused       int      `json:"unused"`
	Violations   []string `json:"violations"`
	MissingHints bool     `json:"-"`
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
	ManifestFile string
	LocalesPath  string
	GoOutput     string
	// TableOutput optionally sets the default path for "ai18n export" when no
	// path argument is supplied (default: translations.csv).
	TableOutput string
	// GoSourceDirs optionally overrides the directories scanned for Go
	// i18n.M_* generated message variables (default: backend, cmd). Relative paths resolve
	// against Root; absolute paths are used as-is.
	GoSourceDirs []string
	// GoSkipDirs adds directory base names skipped while scanning Go sources,
	// in addition to the built-in defaults.
	GoSkipDirs []string
	// ScanDirs optionally overrides the directories scanned by Scan
	// (default: project root).
	ScanDirs []string
	// ScanIgnore lists relative paths, directory prefixes, or simple glob
	// patterns ignored while scanning.
	ScanIgnore []string
	// Ignore lists project-relative paths, directory prefixes, or glob patterns
	// ignored by Go source scanning, the SQLite location index, watch, and the
	// hardcoded-copy scanner. Directory-level .ai18nignore / ai18nIgnore files
	// are also honored.
	Ignore []string
	// LocationsDB optionally overrides the SQLite variable-location index path
	// maintained by Update (default: backend/i18n/locations.sqlite).
	LocationsDB string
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

var verbToken = regexp.MustCompile(`%[-+# 0]*\d*(?:\.\d+)?[a-zA-Z%]`)

// placeholderToken matches brace interpolation placeholders such as {name} or
// {count}, shared by the generated React/Vue helpers and backend glue.
var placeholderToken = regexp.MustCompile(`\{[A-Za-z0-9_]+\}`)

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
	name      string
	file      string
	line      int
	startByte int
	endByte   int
}

func (m *Manager) extractVarUsages() ([]varUsage, error) {
	var out []varUsage
	for _, path := range m.sourceFiles() {
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		usages, err := extractUsagesFromSource(m.Root, path, src)
		if err != nil {
			return nil, err
		}
		out = append(out, usages...)
	}
	sortVarUsages(out)
	return out, nil
}

// extractUsagesFromSource parses one Go source file and returns every
// `i18n.M_*` selector reference with its file path, 1-based line, and 0-based
// [startByte,endByte) selector range. Files without an ai18n import yield nil.
func extractUsagesFromSource(root, path string, src []byte) ([]varUsage, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	localNames := i18nImportNames(file)
	if len(localNames) == 0 {
		return nil, nil
	}
	rel, _ := filepath.Rel(root, path)
	rel = filepath.ToSlash(rel)
	var out []varUsage
	seen := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok || !localNames[ident.Name] || !strings.HasPrefix(sel.Sel.Name, "M_") {
			return true
		}
		pos := fset.Position(sel.Pos())
		end := fset.Position(sel.End())
		key := sel.Sel.Name + "\x00" + rel + "\x00" + strconv.Itoa(pos.Offset)
		if !seen[key] {
			seen[key] = true
			out = append(out, varUsage{
				name: sel.Sel.Name, file: rel, line: pos.Line,
				startByte: pos.Offset, endByte: end.Offset,
			})
		}
		return true
	})
	sortVarUsages(out)
	return out, nil
}

// sortVarUsages orders usages deterministically by file, line, byte offset and
// variable name.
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
		return out[i].name < out[j].name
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

func loadLocales(dir string) (map[string]map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	locales := map[string]map[string]string{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		translations := map[string]string{}
		if err := json.Unmarshal(raw, &translations); err != nil {
			return nil, fmt.Errorf("invalid locale file %s: %w", entry.Name(), err)
		}
		locales[name] = translations
	}
	return locales, nil
}

func writeLocale(dir, locale string, translations map[string]string) error {
	raw, err := json.MarshalIndent(translations, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, locale+".json"), append(raw, '\n'), 0o644)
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

func validateTranslation(sourceLocale, locale, source, translation string) string {
	if strings.TrimSpace(translation) == "" {
		return "empty translation"
	}
	if strings.HasPrefix(strings.ToLower(locale), "en") && containsCJK(translation) {
		return "CJK in en* translation"
	}
	if locale == sourceLocale && translation != source {
		return fmt.Sprintf("%s translation must equal canonical source", sourceLocale)
	}
	srcVerbs := verbToken.FindAllString(source, -1)
	outVerbs := verbToken.FindAllString(translation, -1)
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
	for i := range srcPlaceholders {
		if srcPlaceholders[i] != outPlaceholders[i] {
			return "placeholder order mismatch"
		}
	}
	return ""
}

func validateManifest(doc Manifest) error {
	if doc.SchemaVersion != 1 || doc.TagPrefix != tagPrefix || doc.TagLength != tagLength || strings.TrimSpace(doc.SourceLocale) == "" {
		return fmt.Errorf("unsupported manifest header")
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
	seenTag := map[string]bool{}
	seenSource := map[string]bool{}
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
		if seenTag[msg.Tag] || seenSource[msg.Source] {
			return fmt.Errorf("duplicate manifest message tag=%s source=%q", msg.Tag, msg.Source)
		}
		seenTag[msg.Tag] = true
		seenSource[msg.Source] = true
	}
	return nil
}

func nextManifestTag(doc Manifest) (string, error) {
	codec, err := NewTagCodec(doc.Seed)
	if err != nil {
		return "", err
	}
	var maxSlot int64
	for _, msg := range doc.Messages {
		if slot, ok := codec.SlotForTag(msg.Tag); ok && slot > maxSlot {
			maxSlot = slot
		}
	}
	if maxSlot >= codec.TotalSlots() {
		return "", fmt.Errorf("tag space exhausted")
	}
	tag := codec.TagForSlot(maxSlot + 1)
	if tag == "" {
		return "", fmt.Errorf("tag space exhausted")
	}
	return tag, nil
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
// are kept (for example M_CN_美好的一天__eH3P); other targets fall back to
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
// message: M_<PRIMARY>_<meaningful_words>__<tag suffix>, for example
// M_EN_repay_shareholder_loan__DrFj or M_CN_美好的一天__eH3P (romanized when
// the target cannot accept the original characters). The readable words come
// from the source text (so IDE hover/jump is self-explanatory) and the tag
// suffix keeps names unique and stable in the manifest, so stale references
// fail compilation.
func MessageVarName(sourceLocale, source, tag string) string {
	return messageVarNameWithCode(localeid.Code(sourceLocale), source, tag)
}

// messageVarNameWithCode builds an exported Go variable name from an already
// resolved identifier language token (built-in or manifest locale_codes).
func messageVarNameWithCode(localeCode, source, tag string) string {
	return "M_" + localeCode + "_" + messageSlug(source, originalIdentifierLanguages["go"]) + "__" + strings.TrimPrefix(tag, tagPrefix)
}

func renderMessagesGen(doc Manifest) string {
	var b strings.Builder
	b.WriteString("// Code generated by ai18n. DO NOT EDIT.\n\n")
	b.WriteString("package i18n\n\n")
	b.WriteString("// Generated message keys (source text + stable variable-length tag suffix).\n")
	b.WriteString("var (\n")
	for _, msg := range doc.Messages {
		name := messageVarNameWithCode(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag)
		commentSource := strings.ReplaceAll(strings.ReplaceAll(msg.Source, "\n", " "), "\r", " ")
		fmt.Fprintf(&b, "\t// %s is %s (%s).\n", name, strconv.Quote(commentSource), msg.Tag)
		fmt.Fprintf(&b, "\t%s = MessageKey{source: %s}\n\n", name, strconv.Quote(msg.Source))
	}
	b.WriteString(")\n")
	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		return b.String()
	}
	return string(formatted)
}

func (m *Manager) syncGeneratedGo(doc Manifest) error {
	path := m.generatedGoPath()
	if path == "" {
		return nil
	}
	want := renderMessagesGen(doc)
	raw, err := os.ReadFile(path)
	if err == nil && string(raw) == want {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(want), 0o644)
}

func manifestLocations(doc Manifest, usages []varUsage) (map[string][]string, []string) {
	byName := map[string]ManifestMessage{}
	for _, msg := range doc.Messages {
		byName[messageVarNameWithCode(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Source, msg.Tag)] = msg
	}
	locs := map[string]map[string]bool{}
	var unknown []string
	for _, u := range usages {
		msg, ok := byName[u.name]
		if !ok {
			unknown = append(unknown, fmt.Sprintf("%s:%d unknown message variable %s", u.file, u.line, u.name))
			continue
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
	source = strings.TrimSpace(source)
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return MessageInfo{}, err
	}
	sourceLocale := doc.SourceLocale
	if m.SourceLocale != "" {
		sourceLocale = m.SourceLocale
	}
	if sourceLocale == "" {
		return MessageInfo{}, fmt.Errorf("no primary locale configured (initialize the catalog with \"ai18n init --source-locale <locale>\")")
	}
	doc.SourceLocale = sourceLocale
	if err := validateSource(sourceLocale, source); err != nil {
		return MessageInfo{}, err
	}
	if err := validateManifest(doc); err != nil {
		return MessageInfo{}, fmt.Errorf("invalid existing manifest: %w", err)
	}
	provided := map[string]string{}
	localesToAdd := make([]string, 0, len(translations))
	for locale, text := range translations {
		if !validLocaleTag(locale) {
			return MessageInfo{}, fmt.Errorf("invalid locale tag %q", locale)
		}
		if locale == sourceLocale {
			return MessageInfo{}, fmt.Errorf("cannot add a translation for the primary locale %s", locale)
		}
		if reason := validateTranslation(sourceLocale, locale, source, text); reason != "" {
			return MessageInfo{}, fmt.Errorf("invalid %s translation: %s", locale, reason)
		}
		provided[locale] = text
		localesToAdd = append(localesToAdd, locale)
	}
	sort.Strings(localesToAdd)
	tag := ""
	existed := false
	for _, msg := range doc.Messages {
		if msg.Source == source {
			tag = msg.Tag
			existed = true
			break
		}
	}
	if !existed {
		nextTag, err := nextManifestTag(doc)
		if err != nil {
			return MessageInfo{}, err
		}
		tag = nextTag
		doc.Messages = append(doc.Messages, ManifestMessage{Tag: tag, Source: source, Locations: []string{}})
		if err := writeManifest(m.manifestPath(), doc); err != nil {
			return MessageInfo{}, err
		}
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return MessageInfo{}, err
	}
	if _, ok := locales[sourceLocale]; !ok {
		locales[sourceLocale] = map[string]string{}
	}
	for _, locale := range localesToAdd {
		if _, ok := locales[locale]; !ok {
			scaffold := make(map[string]string, len(doc.Messages))
			for _, msg := range doc.Messages {
				scaffold[msg.Tag] = ""
			}
			locales[locale] = scaffold
		}
	}
	for locale, messages := range locales {
		if _, ok := messages[tag]; !ok {
			if locale == sourceLocale {
				messages[tag] = source
			} else {
				messages[tag] = ""
			}
		}
		if locale == sourceLocale {
			messages[tag] = source
		}
		if text, ok := provided[locale]; ok {
			messages[tag] = text
		}
		if err := writeLocale(m.localesDir(), locale, messages); err != nil {
			return MessageInfo{}, err
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return MessageInfo{}, err
	}
	if _, err := m.generateTargets(); err != nil {
		return MessageInfo{}, err
	}
	return MessageInfo{Tag: tag, Source: source, VarName: messageVarNameWithCode(doc.LocaleIdentifierCode(sourceLocale), source, tag), Existed: existed}, nil
}

// SetTranslation applies a translation by canonical source text (no manual tag/hash).
func (m *Manager) SetTranslation(locale, source, text string) error {
	if strings.TrimSpace(locale) == "" || strings.TrimSpace(source) == "" || strings.TrimSpace(text) == "" {
		return fmt.Errorf("locale, source and text are required")
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return err
	}
	var msg *ManifestMessage
	for i := range doc.Messages {
		if doc.Messages[i].Source == source {
			msg = &doc.Messages[i]
			break
		}
	}
	if msg == nil {
		return fmt.Errorf("source message not found: %q (add with -add first)", source)
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return err
	}
	translations, ok := locales[locale]
	if !ok {
		return fmt.Errorf("locale %s does not exist (create it with \"ai18n new-locale <locale>\")", locale)
	}
	if reason := validateTranslation(doc.SourceLocale, locale, msg.Source, text); reason != "" {
		return fmt.Errorf("invalid translation for %s: %s", locale, reason)
	}
	translations[msg.Tag] = text
	return writeLocale(m.localesDir(), locale, translations)
}

// Update refreshes manifest usage locations, regenerates messages_gen.go and
// all configured codegen targets, and scaffolds missing locale tags (source
// locale auto-filled with source, other locales empty).
func (m *Manager) Update() (UpdateReport, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return UpdateReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return UpdateReport{}, fmt.Errorf("invalid existing manifest: %w", err)
	}
	usages, err := m.refreshLocationsIndex(doc)
	if err != nil {
		return UpdateReport{}, err
	}
	locs, unknown := manifestLocations(doc, usages)
	if len(unknown) > 0 {
		return UpdateReport{}, fmt.Errorf("unknown message variables:\n  %s", strings.Join(unknown, "\n  "))
	}
	for i := range doc.Messages {
		msg := &doc.Messages[i]
		msg.Locations = locs[msg.Tag]
		if msg.Locations == nil {
			msg.Locations = []string{}
		}
	}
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
		if err := writeLocale(m.localesDir(), locale, next); err != nil {
			return UpdateReport{}, err
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return UpdateReport{}, err
	}
	if _, err := m.generateTargets(); err != nil {
		return UpdateReport{}, err
	}
	return UpdateReport{Messages: len(doc.Messages), Usages: len(usages), Vars: len(doc.Messages), Added: added}, nil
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
	if err := validateManifest(doc); err != nil {
		report.Violations = append(report.Violations, err.Error())
	}
	if strings.TrimSpace(m.SourceLocale) != "" && strings.TrimSpace(doc.SourceLocale) != "" && m.SourceLocale != doc.SourceLocale {
		report.Violations = append(report.Violations, fmt.Sprintf("configured source_locale %s does not match manifest source_locale %s", m.SourceLocale, doc.SourceLocale))
	}
	usages, err := m.extractVarUsages()
	if err != nil {
		return CheckReport{}, err
	}
	report.Usages = len(usages)
	locs, unknown := manifestLocations(doc, usages)
	report.Violations = append(report.Violations, unknown...)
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
			report.Violations = append(report.Violations, fmt.Sprintf("manifest locations stale for %s (run \"ai18n update\"): want %v got %v", msg.Tag, want, have))
		}
		if len(want) == 0 {
			report.Unused++
		}
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return CheckReport{}, err
	}
	if _, ok := locales[doc.SourceLocale]; !ok {
		report.Violations = append(report.Violations, fmt.Sprintf("missing source locale file %s", doc.SourceLocale))
	}
	localeNames := make([]string, 0, len(locales))
	for name := range locales {
		localeNames = append(localeNames, name)
	}
	sort.Strings(localeNames)
	report.Locales = localeNames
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
			if reason := validateTranslation(doc.SourceLocale, locale, msg.Source, translation); reason != "" {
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
		if raw, err := os.ReadFile(goPath); err != nil || string(raw) != renderMessagesGen(doc) {
			report.Violations = append(report.Violations, "messages_gen.go is stale or missing (run \"ai18n update\")")
		}
	}
	for _, target := range m.CodegenTargets {
		want, err := m.renderCodegen(CodegenOptions(target))
		if err != nil {
			report.Violations = append(report.Violations, fmt.Sprintf("codegen %s: %v", target.Language, err))
			continue
		}
		path := m.resolve(target.Output)
		raw, err := os.ReadFile(path)
		if err != nil || string(raw) != want {
			report.Violations = append(report.Violations, fmt.Sprintf("generated %s interface %s is stale or missing (run \"ai18n generate\")", strings.ToLower(target.Language), path))
		}
	}
	if badCalls, err := m.findLiteralMCalls(); err != nil {
		return CheckReport{}, err
	} else {
		report.Violations = append(report.Violations, badCalls...)
	}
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
	dir := m.localesDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, locale+".json")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("locale %s already exists", locale)
	}
	scaffold := make(map[string]string, len(doc.Messages))
	for _, msg := range doc.Messages {
		scaffold[msg.Tag] = ""
	}
	return writeLocale(dir, locale, scaffold)
}
