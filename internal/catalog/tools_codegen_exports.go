package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/FachengG/ai18n/internal/codegen"
)

// CodegenOptions configures Generate.
type CodegenOptions struct {
	Language         string            // codegen target canonical name or alias (see internal/codegen/registry.go, e.g. go, go_runtime, javascript/js, react, vue, vue_runtime, swift, apple_strings, markdown, template)
	Output           string            // absolute, or relative to the manager root
	Package          string            // go/java/kotlin package
	Namespace        string            // php namespace / csharp namespace
	Class            string            // php/java/csharp/kotlin/swift type name
	Locale           string            // language-specific target locale (locale_json/markdown; default primary locale)
	Template         string            // template path for markdown/template target
	RuntimeImport    string            // vue target: re-export shared runtime instead of inlining it
	MessageNamespace string            // optional comma-separated namespace filter/globs
	MessageScope     string            // optional strict scope filter (frontend/backend/shared)
	MessageKeys      string            // optional comma-separated semantic-key/tag filter/globs
	MessageKeysFile  string            // optional path (relative to root) to a keys/globs file; mutually exclusive with MessageKeys
	ExcludeShared    bool              // exclude shared-scoped messages even when message_scope is set (or unset)
	AllowEmpty       bool              // allow filters that select zero messages (default: error)
	LocaleDirs       map[string]string // apple_strings: locale -> output locale directory name
}

// codegenOptionsFromTarget converts a configured target into generation
// options.
func codegenOptionsFromTarget(target CodegenTarget) CodegenOptions {
	return CodegenOptions{
		Language:         target.Language,
		Output:           target.Output,
		Package:          target.Package,
		Namespace:        target.Namespace,
		Class:            target.Class,
		Locale:           target.Locale,
		Template:         target.Template,
		RuntimeImport:    target.RuntimeImport,
		MessageNamespace: target.MessageNamespace,
		MessageScope:     target.MessageScope,
		MessageKeys:      string(target.MessageKeys),
		MessageKeysFile:  target.MessageKeysFile,
		ExcludeShared:    target.ExcludeShared,
		AllowEmpty:       target.AllowEmpty,
		LocaleDirs:       target.LocaleDirs,
	}
}

var templatePlaceholder = regexp.MustCompile(`\{\{[A-Za-z0-9_.:/\-]+\}\}`)

func quoteCodeString(s string, escapeDollar bool) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '$':
			if escapeDollar {
				b.WriteString(`\$`)
			} else {
				b.WriteRune(r)
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func commentSource(source string) string {
	return strings.ReplaceAll(strings.ReplaceAll(source, "\r", " "), "\n", " ")
}

// codeIdentForMessage builds the target-language identifier for msg, using the
// semantic key for the readable slug when present and the source text
// otherwise.
func codeIdentForMessage(localeCode string, msg ManifestMessage, language string, keyMaxLength int) (string, error) {
	slug := messageSlugForMessage(msg, originalIdentifierLanguagesAllows(language), keyMaxLength)
	return buildMessageVarName(localeCode, msg.Tag, slug), nil
}

func hasMessageKeys(messages []ManifestMessage) bool {
	for _, msg := range messages {
		if msg.Key != "" {
			return true
		}
	}
	return false
}

var reactKeyResolvePreamble = codegen.Template("react_key_resolve.tmpl")

var angularKeyResolvePreamble = codegen.Template("angular_key_resolve.tmpl")

var reactRuntimePreamble = codegen.Template("react_runtime.tmpl")

var vueRuntimePreamble = codegen.Template("vue_runtime.tmpl")

var angularRuntimePreamble = codegen.Template("angular_runtime.tmpl")

// Generate writes a generated message interface for a target language and
// returns its resolved output path.
func (m *Manager) Generate(opts CodegenOptions) (string, error) {
	paths, err := m.GenerateFiles(opts)
	if err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", nil
	}
	return paths[0], nil
}

// GenerateFiles generates one interface and returns every written output path.
// Multi-file targets such as apple_strings return one path per locale; all
// other targets return a single path.
func (m *Manager) GenerateFiles(opts CodegenOptions) ([]string, error) {
	if err := validateCodegenRuntimeImport(strings.ToLower(strings.TrimSpace(opts.Language)), opts); err != nil {
		return nil, err
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return nil, err
	}
	if err := validateManifest(doc); err != nil {
		return nil, fmt.Errorf("invalid manifest: %w", err)
	}
	if isAppleStringsLanguage(opts.Language) {
		return m.writeAppleStringsTarget(doc, opts)
	}
	content, err := m.renderCodegenDocument(doc, opts)
	if err != nil {
		return nil, err
	}
	path, err := m.writeCodegenOutput(opts, content)
	if err != nil {
		return nil, err
	}
	return []string{path}, nil
}

func isAppleStringsLanguage(language string) bool {
	return codegenTargetIsAppleStrings(language)
}

// prepareAppleStringsFiles filters messages for an apple_strings target and
// renders every per-locale .strings file without writing them.
func (m *Manager) prepareAppleStringsFiles(doc Manifest, opts CodegenOptions) (map[string]string, error) {
	if err := validateCodegenRuntimeImport(strings.ToLower(strings.TrimSpace(opts.Language)), opts); err != nil {
		return nil, err
	}
	if strings.TrimSpace(opts.Output) == "" {
		return nil, fmt.Errorf("output path is required")
	}
	resolvedKeys, err := m.effectiveMessageKeys(opts)
	if err != nil {
		return nil, err
	}
	opts.MessageKeys = resolvedKeys
	filtered, err := filterMessagesForOptions(doc.Messages, opts)
	if err != nil {
		return nil, err
	}
	if len(filtered) == 0 && hasCodegenMessageFilter(opts) && !opts.AllowEmpty {
		return nil, fmt.Errorf("target apple_strings (%s) filter selected 0 messages; check message_scope/message_namespace/message_keys/exclude_shared or set allow_empty: true (--allow-empty)%s", opts.Output, emptyTargetMigrationHint)
	}
	filteredDoc := doc
	filteredDoc.Messages = filtered
	return m.renderAppleStringsFiles(filteredDoc, opts, filtered)
}

// writeAppleStringsTarget renders and writes all apple_strings files.
func (m *Manager) writeAppleStringsTarget(doc Manifest, opts CodegenOptions) ([]string, error) {
	files, err := m.prepareAppleStringsFiles(doc, opts)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, []byte(files[path]), 0o644); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func (m *Manager) writeCodegenOutput(opts CodegenOptions, content string) (string, error) {
	output := m.resolve(opts.Output)
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(output, []byte(content), 0o644); err != nil {
		return "", err
	}
	return output, nil
}
