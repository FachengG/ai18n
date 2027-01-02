package scan_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/FachengG/ai18n/internal/scan"
	"github.com/FachengG/ai18n/internal/scan/js"
	"github.com/FachengG/ai18n/internal/scan/text"
)

var (
	wantJSComment  = regexp.MustCompile(`//\s*want:\s*(.+)$`)
	wantHTML       = regexp.MustCompile(`<!--\s*want:\s*(.+?)\s*-->`)
	wantJSXComment = regexp.MustCompile(`\{/\*\s*want:\s*(.+?)\s*\*/\}`)
)

type lineExpect struct {
	line  int
	kinds map[string]int
}

func isLanguageKind(kind string) bool {
	switch kind {
	case scan.KindJSLanguageTernary, scan.KindJSLanguageMap, scan.KindJSLanguageBranch:
		return true
	}
	return false
}

func isGenericKind(kind string) bool {
	switch kind {
	case scan.KindJSXText, scan.KindJSXAttribute, scan.KindJSStringAssignment,
		scan.KindJSDialog, scan.KindJSToastMessage:
		return true
	}
	return false
}

func parseExpectations(t *testing.T, path string, src string) map[int]map[string]int {
	t.Helper()
	out := map[int]map[string]int{}
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		var marker string
		if m := wantHTML.FindStringSubmatch(line); len(m) > 1 {
			marker = m[1]
		} else if m := wantJSXComment.FindStringSubmatch(line); len(m) > 1 {
			marker = m[1]
		} else if m := wantJSComment.FindStringSubmatch(line); len(m) > 1 {
			marker = m[1]
		}
		if marker == "" {
			continue
		}
		counts := map[string]int{}
		for _, part := range strings.Split(marker, ",") {
			kind := strings.TrimSpace(part)
			if kind == "" {
				t.Fatalf("%s:%d empty want entry", path, i+1)
			}
			switch kind {
			case scan.KindJSLanguageTernary, scan.KindJSLanguageMap, scan.KindJSLanguageBranch,
				scan.KindJSXText, scan.KindJSXAttribute, scan.KindJSStringAssignment,
				scan.KindJSDialog, scan.KindJSToastMessage:
			default:
				t.Fatalf("%s:%d unknown want kind %q", path, i+1, kind)
			}
			counts[kind]++
		}
		out[i+1] = counts
	}
	return out
}

func runCorpus(tt *testing.T, dir string, keep func(string) bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		tt.Fatalf("read corpus dir: %v", err)
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".js", ".ts", ".tsx", ".jsx", ".vue":
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		tt.Fatal("no corpus files found")
	}
	for _, name := range files {
		name := name
		tt.Run(name, func(t *testing.T) {
			full := filepath.Join(dir, name)
			raw, err := os.ReadFile(full)
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			src := string(raw)
			expected := parseExpectations(t, full, src)
			findings, err := js.ScanFile(name, strings.ToLower(filepath.Ext(name)), src)
			if err != nil {
				t.Fatalf("scan: %v", err)
			}
			actual := map[int]map[string]int{}
			for _, f := range findings {
				if keep != nil && !keep(f.Kind) {
					continue
				}
				if f.Line < 1 || f.Line > len(strings.Split(src, "\n")) {
					t.Fatalf("finding line out of range: %+v", f)
				}
				if f.StartByte < 0 || f.EndByte <= f.StartByte || f.EndByte > len(src) {
					t.Fatalf("finding span out of range: %+v (file len %d)", f, len(src))
				}
				if f.Severity != "warning" || f.File != name {
					t.Fatalf("unexpected finding metadata: %+v", f)
				}
				if f.Text != "" {
					slice := src[f.StartByte:f.EndByte]
					// JSX/Vue text findings collapse whitespace, and
					// interpolated object-map values report a {name}
					// catalog sample; everything else must match the exact
					// byte range.
					matched := slice == f.Text ||
						strings.Join(strings.Fields(slice), " ") == f.Text
					if strings.Contains(slice, "\\") {
						decoded := text.DecodeTemplateText(slice)
						if decoded != slice {
							decodedMatched := decoded == f.Text ||
								strings.Join(strings.Fields(decoded), " ") == f.Text
							if isLanguageKind(f.Kind) {
								// Language rules report decoded text; the decoded
								// form must match when the source has escapes.
								matched = decodedMatched
							} else {
								// Generic rules report raw source text, so accept
								// either raw or decoded (future escaped fixtures).
								matched = matched || decodedMatched
							}
						}
					}
					if !matched && strings.Contains(slice, "${") {
						sample, _, _ := text.InterpolatedCatalogTemplate(slice)
						matched = sample == f.Text
					}
					if !matched {
						t.Fatalf("finding %s text %q does not match source span [%d:%d]=%q", f.Kind, f.Text, f.StartByte, f.EndByte, slice)
					}
				}
				if actual[f.Line] == nil {
					actual[f.Line] = map[string]int{}
				}
				actual[f.Line][f.Kind]++
			}
			lines := strings.Split(src, "\n")
			var problems []string
			allLines := map[int]bool{}
			for line := range expected {
				allLines[line] = true
			}
			for line := range actual {
				allLines[line] = true
			}
			var sortedLines []int
			for line := range allLines {
				sortedLines = append(sortedLines, line)
			}
			sort.Ints(sortedLines)
			for _, line := range sortedLines {
				exp := expected[line]
				got := actual[line]
				if fmt.Sprint(exp) == fmt.Sprint(got) {
					continue
				}
				problems = append(problems, fmt.Sprintf("line %d: want %v, got %v\n    %s", line, exp, got, lines[line-1]))
			}
			if len(problems) > 0 {
				t.Fatalf("corpus mismatches (%d):\n%s", len(problems), strings.Join(problems, "\n"))
			}
		})
	}
}

func TestCorpusJS(tt *testing.T) {
	runCorpus(tt, "testdata/corpus", isLanguageKind)
}

func TestCorpusGeneric(tt *testing.T) {
	if _, err := os.Stat("testdata/corpus_generic"); err != nil {
		tt.Skip("generic corpus not present")
	}
	runCorpus(tt, "testdata/corpus_generic", isGenericKind)
}
