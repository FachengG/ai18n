package js

import (
	"strings"
	"testing"

	"github.com/FachengG/ai18n/internal/scan"
)

func kindsOf(findings []scan.Finding) map[string]int {
	out := map[string]int{}
	for _, f := range findings {
		out[f.Kind]++
	}
	return out
}

func TestParseFailureReportsKind(t *testing.T) {
	fs, err := ScanFile("broken.js", ".js", "const x = ;\nconst y = lang === 'zh' ? 'hello' : 'world'\n")
	if err != nil {
		t.Fatalf("ScanFile error: %v", err)
	}
	counts := kindsOf(fs)
	if counts[scan.KindJSParseError] != 1 {
		t.Fatalf("expected one js_parse_error, got %v (%+v)", counts, fs)
	}
	if counts[scan.KindJSLanguageTernary] != 0 {
		t.Fatalf("expected syntax-broken file not to emit ternary findings: %v", counts)
	}
}

func TestTSSyntaxInJSFileRecovers(t *testing.T) {
	src := "const lang: string = navigator.language\nconst x: string = lang === 'zh' ? '中文' : 'English'\n"
	fs, err := ScanFile("typed.js", ".js", src)
	if err != nil {
		t.Fatal(err)
	}
	counts := kindsOf(fs)
	if counts[scan.KindJSParseError] != 0 || counts[scan.KindJSLanguageTernary] != 2 {
		t.Fatalf("expected TS fallback for .js file, got %v (%+v)", counts, fs)
	}
}

func TestVueTSXScriptWithApostrophes(t *testing.T) {
	src := "<template>\n  <p title=\"it's fine\">{{ lang === 'zh' ? '中文模板' : 'English template' }}</p>\n</template>\n" +
		"<script setup lang=\"tsx\">\nconst lang = navigator.language\nconst el = <div>Don't panic</div>\nconst x = lang === 'zh' ? '中文脚本' : 'English script'\n</script>\n"
	fs, err := ScanFile("app.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	counts := kindsOf(fs)
	if counts[scan.KindJSParseError] != 0 {
		t.Fatalf("unexpected parse errors: %+v", fs)
	}
	if counts[scan.KindJSLanguageTernary] < 4 {
		t.Fatalf("expected template and script ternaries, got %v (%+v)", counts, fs)
	}
}

func TestVueBadTemplateExprPreservesScriptFindings(t *testing.T) {
	src := "<template>\n  <p>{{ (() => ) }}</p>\n</template>\n" +
		"<script setup>\nconst lang = navigator.language\nconst x = lang === 'zh' ? '中文脚本' : 'English script'\n</script>\n"
	fs, err := ScanFile("bad-expr.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	counts := kindsOf(fs)
	if counts[scan.KindJSLanguageTernary] != 2 {
		t.Fatalf("script findings must be preserved, got %v (%+v)", counts, fs)
	}
	if counts[scan.KindJSParseError] != 1 {
		t.Fatalf("expected a js_parse_error for the bad template expression, got %v (%+v)", counts, fs)
	}
}

func TestParseErrorMessageNotAttribution(t *testing.T) {
	fs, _ := ScanFile("x.js", ".js", "const = 1")
	for _, f := range fs {
		if strings.Contains(f.Message, "legacy") {
			t.Fatalf("parse error message should not mention removed legacy scanner: %q", f.Message)
		}
	}
}
