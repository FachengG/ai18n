package ai18n

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// IgnoreFileNames are directory-level ignore files read by Go source scanning,
// the scanner, the SQLite location index, and watch. Each file contains one
// pattern per line (# starts a comment); patterns are relative to the
// directory containing the ignore file.
var IgnoreFileNames = []string{".ai18nignore", "ai18nIgnore"}

// ignorePattern is one compiled ignore rule with the directory it is relative
// to (slash-separated relative to the project root, "" for project config).
type ignorePattern struct {
	base    string
	raw     string
	re      *regexp.Regexp
	anyDir  bool // unanchored pattern without '/': match any path segment
	dirOnly bool
	negated bool
}

// ignoreMatcher evaluates project `ignore` patterns plus directory-level
// `.ai18nignore` / `ai18nIgnore` files.
type ignoreMatcher struct {
	root      string
	config    []ignorePattern
	fileCache map[string][]ignorePattern
}

func newIgnoreMatcher(root string, configPatterns []string) *ignoreMatcher {
	m := &ignoreMatcher{root: root, fileCache: map[string][]ignorePattern{}}
	for _, raw := range configPatterns {
		if p, ok := compileIgnorePattern("", raw); ok {
			m.config = append(m.config, p)
		}
	}
	return m
}

// ignored reports whether absPath should be ignored, checking project
// patterns and ignore files in every ancestor directory from the project root
// down to the file/directory itself.
func (m *ignoreMatcher) ignored(absPath string, isDir bool) bool {
	base := path.Base(filepath.ToSlash(absPath))
	if base == ".ai18nignore" || base == "ai18nIgnore" {
		return true
	}
	relRoot, err := filepath.Rel(m.root, absPath)
	if err != nil {
		return false
	}
	relRoot = filepath.ToSlash(relRoot)
	ignored := false
	for _, p := range m.config {
		if p.matches(relRoot, isDir) {
			ignored = !p.negated
		}
	}
	for _, p := range m.config {
		if p.matches(relRoot, isDir) {
			ignored = !p.negated
		}
	}
	rootAbs, err := filepath.Abs(m.root)
	if err != nil {
		rootAbs = m.root
	}
	absDir := filepath.Dir(absPath)
	if isDir {
		absDir = absPath
	}
	// Gitignore-style layering: project config first, then ignore files from
	// the project root down to the file's directory; later matches win and
	// "!" rules re-include.
	ancestors := []string{rootAbs}
	if rel, err := filepath.Rel(rootAbs, absDir); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
		cur := rootAbs
		for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
			cur = filepath.Join(cur, part)
			ancestors = append(ancestors, cur)
		}
	}
	for _, d := range ancestors {
		for _, p := range m.patternsInDir(d) {
			rel, err := filepath.Rel(d, absPath)
			if err != nil {
				continue
			}
			rel = filepath.ToSlash(rel)
			if rel == "." || strings.HasPrefix(rel, "..") {
				continue
			}
			if p.matches(rel, isDir) {
				ignored = !p.negated
			}
		}
	}
	return ignored
}

func (m *ignoreMatcher) patternsInDir(dir string) []ignorePattern {
	if cached, ok := m.fileCache[dir]; ok {
		return cached
	}
	var patterns []ignorePattern
	for _, name := range IgnoreFileNames {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if p, ok := compileIgnorePattern("", line); ok {
				patterns = append(patterns, p)
			}
		}
	}
	m.fileCache[dir] = patterns
	return patterns
}

func compileIgnorePattern(base, raw string) (ignorePattern, bool) {
	pattern := strings.TrimSpace(raw)
	if pattern == "" || strings.HasPrefix(pattern, "#") {
		return ignorePattern{}, false
	}
	negated := false
	if strings.HasPrefix(pattern, "!") {
		negated = true
		pattern = strings.TrimSpace(strings.TrimPrefix(pattern, "!"))
		if pattern == "" {
			return ignorePattern{}, false
		}
	}
	pattern = filepath.ToSlash(pattern)
	dirOnly := false
	if strings.HasSuffix(pattern, "/") {
		dirOnly = true
		pattern = strings.TrimSuffix(pattern, "/")
	}
	anchored := strings.HasPrefix(pattern, "/")
	pattern = strings.TrimPrefix(pattern, "/")
	if strings.HasSuffix(pattern, "/**") {
		pattern = strings.TrimSuffix(pattern, "/**") + "/**"
	}
	anyDir := !anchored && !strings.Contains(pattern, "/")
	re, ok := globToRegexp(pattern, anyDir, dirOnly)
	if !ok {
		return ignorePattern{}, false
	}
	return ignorePattern{base: base, raw: raw, re: re, anyDir: anyDir, dirOnly: dirOnly, negated: negated}, true
}

func (p ignorePattern) matches(rel string, isDir bool) bool {
	rel = strings.TrimPrefix(filepath.ToSlash(rel), "./")
	if rel == "" || strings.HasPrefix(rel, "..") {
		return false
	}
	if p.re.MatchString(rel) {
		return true
	}
	if p.anyDir {
		parts := strings.Split(rel, "/")
		for i := 1; i <= len(parts); i++ {
			candidate := parts[i-1]
			if !p.dirOnly && i < len(parts) {
				continue
			}
			if p.re.MatchString(candidate) {
				return true
			}
		}
	}
	return false
}

// globToRegexp converts an ignore glob to an anchored regexp. Supported
// syntax: `*` (non-slash chars), `**` (any chars including slash), `?` (one
// non-slash char), `[...]` char classes. A trailing `/**` matches the whole
// subtree.
func globToRegexp(pattern string, anyDir, dirOnly bool) (*regexp.Regexp, bool) {
	var b strings.Builder
	if anyDir {
		b.WriteString(`(?:^|.*/)`)
	} else {
		b.WriteString(`^`)
	}
	for i := 0; i < len(pattern); {
		c := pattern[i]
		switch c {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				for i+1 < len(pattern) && pattern[i+1] == '*' {
					i++
				}
				if i+1 < len(pattern) && pattern[i+1] == '/' {
					i++
					b.WriteString(`(?:.*/)?`)
				} else {
					b.WriteString(`.*`)
				}
			} else {
				b.WriteString(`[^/]*`)
			}
		case '?':
			b.WriteString(`[^/]`)
		case '[':
			end := strings.IndexByte(pattern[i:], ']')
			if end < 0 {
				b.WriteString(`\[`)
			} else {
				class := pattern[i+1 : i+end]
				if strings.HasPrefix(class, "!") {
					class = "^" + class[1:]
				}
				b.WriteString("[" + class + "]")
				i += end
			}
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
		i++
	}
	if dirOnly {
		b.WriteString(`(?:/.*)?$`)
	} else {
		b.WriteString(`$`)
	}
	re, err := regexp.Compile(b.String())
	if err != nil {
		return nil, false
	}
	return re, true
}
