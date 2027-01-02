package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestScanIgnoredCountsSplit(t *testing.T) {
	root := libNewRoot(t)
	libWriteFile(t, filepath.Join(root, "src", "pattern_ignored", "legacy.js"), "alert(\"Pattern ignored\");\n")
	libWriteFile(t, filepath.Join(root, "src", "config_ignored.ts"), "alert(\"Config ignored\");\n")
	libWriteFile(t, filepath.Join(root, "src", "ignore_file.js"), "// ai18n-ignore-file\nalert(\"File marker ignored\");\n")
	libWriteFile(t, filepath.Join(root, "src", "allow.js"), "message.success(\"Allowlisted copy\");\n")
	libWriteFile(t, filepath.Join(root, "src", "kinds.js"), "alert(\"Kind suppressed\");\n")
	libWriteFile(t, filepath.Join(root, "src", "lines.js"), "// ai18n-ignore\nalert(\"Line ignored\");\n")
	libWriteFile(t, filepath.Join(root, "src", "kept.js"), "message.success(\"Visible copy\");\n")

	m := ai18n.New(root)
	m.GoOutput = "none"
	m.ScanDirs = []string{"src"}
	m.ScanIgnore = []string{"src/pattern_ignored/**"}
	m.Ignore = []string{"src/config_ignored.ts"}
	m.ScanAllowlist = []string{"Allowlisted copy"}
	m.ScanIgnoreKinds = []string{"js_dialog"}

	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if report.IgnoredPaths != 3 || report.IgnoredAllowlist != 1 || report.IgnoredKinds != 1 || report.IgnoredLines != 1 {
		t.Fatalf("split ignored counts paths=%d allowlist=%d kinds=%d lines=%d, want 3/1/1/1 (report=%+v)",
			report.IgnoredPaths, report.IgnoredAllowlist, report.IgnoredKinds, report.IgnoredLines, report)
	}
	if report.Ignored != report.IgnoredPaths+report.IgnoredAllowlist+report.IgnoredKinds+report.IgnoredLines {
		t.Fatalf("Ignored=%d is not the sum of split counters: %+v", report.Ignored, report)
	}
	if report.Ignored != 6 {
		t.Fatalf("Ignored=%d, want 6", report.Ignored)
	}
	if len(report.Warnings) != 1 || report.Warnings[0].Text != "Visible copy" {
		t.Fatalf("scan warnings=%+v, want only Visible copy", report.Warnings)
	}
}

func TestGoHTMLTemplateScan(t *testing.T) {
	root := libNewRoot(t)
	source := "package backend\n\n" +
		"const notFoundPage = `<!DOCTYPE html>\n" +
		"<html>\n" +
		"<head><title>服务暂不可用</title><meta charset=\"utf-8\"></head>\n" +
		"<body>\n" +
		"  <h1>Service Unavailable</h1>\n" +
		"  <p>Please try again later. 请稍后重试。</p>\n" +
		"</body>\n" +
		"</html>`\n\n" +
		"var errorHTML = \"<div class=\\\"error\\\">Something went wrong</div>\"\n\n" +
		"var css = `body { margin: 0; color: red; }`\n" +
		"var re = `(?i)<p>.*</p>`\n" +
		"var onlyTemplate = `<div>{{ .Message }}</div>`\n" +
		"var emptyPage = `<html><body><div id=\"app\"></div></body></html>`\n"
	libWriteFile(t, filepath.Join(root, "backend", "html.go"), source)
	m := ai18n.New(root)
	m.GoOutput = "none"
	m.ScanDirs = []string{"backend"}

	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Errors) != 0 {
		t.Fatalf("unexpected scan errors: %+v", report.Errors)
	}
	var htmlWarnings []ai18n.ScanFinding
	for _, warning := range report.Warnings {
		if warning.Kind == "go_html_template" {
			htmlWarnings = append(htmlWarnings, warning)
		}
	}
	if len(htmlWarnings) != 2 {
		t.Fatalf("go_html_template warnings=%+v, want 2 (raw page + interpreted fragment)", htmlWarnings)
	}
	var rawWarning *ai18n.ScanFinding
	for i := range htmlWarnings {
		if strings.Contains(htmlWarnings[i].Text, "Service Unavailable") {
			rawWarning = &htmlWarnings[i]
		}
	}
	if rawWarning == nil {
		t.Fatalf("missing raw HTML 503 warning: %+v", htmlWarnings)
	}
	if rawWarning.Severity != "warning" || rawWarning.File != "backend/html.go" ||
		rawWarning.Message != "potential hardcoded user-facing HTML/template copy" ||
		rawWarning.Suggestion != "extract user-facing text into catalog messages and render HTML with a template using translated strings" {
		t.Fatalf("unexpected raw HTML warning: %+v", rawWarning)
	}
	if strings.HasPrefix(rawWarning.Suggestion, "ain add") || strings.Contains(rawWarning.Suggestion, "ain add <") {
		t.Fatalf("HTML template warning must not suggest ain add: %q", rawWarning.Suggestion)
	}
	if !strings.Contains(rawWarning.Text, "Service Unavailable") || !strings.Contains(rawWarning.Text, "请稍后重试") {
		t.Fatalf("raw HTML warning text missing visible copy: %q", rawWarning.Text)
	}
	if source[rawWarning.StartByte:rawWarning.EndByte] != rawWarning.Text {
		t.Fatalf("raw HTML warning offsets point at %q", source[rawWarning.StartByte:rawWarning.EndByte])
	}
	wantLine := strings.Count(source[:rawWarning.StartByte], "\n") + 1
	if rawWarning.Line != wantLine {
		t.Fatalf("raw HTML warning line=%d, want %d", rawWarning.Line, wantLine)
	}
	for _, warning := range htmlWarnings {
		if strings.Contains(warning.Text, "margin") || strings.Contains(warning.Text, "(?i)") ||
			strings.Contains(warning.Text, "{{ .Message }}") || strings.Contains(warning.Text, `id="app"`) {
			t.Fatalf("non-user-facing HTML/pattern was reported: %+v", warning)
		}
	}

	// New warning kinds are accepted by config validation.
	if err := ai18n.SaveConfig(filepath.Join(t.TempDir(), "valid.yaml"), ai18n.Config{
		SchemaVersion:   1,
		ScanIgnoreKinds: []string{"go_html_template", "swift_multiline_string"},
	}); err != nil {
		t.Fatalf("SaveConfig new scan kinds: %v", err)
	}
	m.ScanIgnoreKinds = []string{"go_html_template"}
	ignored, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(ignored.Warnings) != 0 || ignored.IgnoredKinds != 2 || ignored.Ignored != 2 {
		t.Fatalf("suppressed go_html_template report warnings=%+v ignored=%d kinds=%d", ignored.Warnings, ignored.Ignored, ignored.IgnoredKinds)
	}
}

func TestSwiftSingleParamHelperAndNSErrorKeys(t *testing.T) {
	root := libNewRoot(t)
	source := `import Foundation

func showSetupStatus(_ text: String, color: Int) -> String {
    return text
}

func log(_ text: String, tag: String) -> String {
    return text
}

func print(_ text: String, color: Int) -> String {
    return text
}

func run() {
    _ = showSetupStatus("Setup failed", color: 1)
    _ = showSetupStatus("设置失败", color: 1)
    _ = log("log entry should not warn", tag: "x")
    _ = print("print entry should not warn", color: 1)
    let info: [String: Any] = [
        NSLocalizedDescriptionKey: "Network connection lost",
        NSLocalizedFailureReasonErrorKey: "The server did not respond",
        NSLocalizedRecoverySuggestionErrorKey: "Check your connection",
        NSLocalizedFailureReason: "Fallback failure reason",
    ]
    let interpolated: [String: Any] = [
        NSLocalizedDescriptionKey: "Failed to load \(name)",
    ]
    let quoted = "NSLocalizedDescriptionKey: \"inside a string\""
    _ = info
    _ = interpolated
    _ = quoted
}
`
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Setup.swift"), source)
	m := ai18n.New(root)
	m.GoOutput = "none"
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	for _, text := range []string{"Setup failed", "设置失败"} {
		warning, ok := got[text]
		if !ok {
			t.Fatalf("missing single-param helper warning for %q (all: %+v)", text, report.Warnings)
		}
		if warning.Kind != "swift_ui_string" || !strings.HasPrefix(warning.Suggestion, "ain add ") {
			t.Fatalf("helper warning for %q = %+v, want swift_ui_string + ain add", text, warning)
		}
	}
	for text, kind := range map[string]string{
		"Network connection lost":    "swift_localized_error_text",
		"The server did not respond": "swift_localized_error_text",
		"Check your connection":      "swift_localized_error_text",
		"Fallback failure reason":    "swift_localized_error_text",
		"Failed to load \\(name)":    "swift_localized_error_text",
	} {
		warning, ok := got[text]
		if !ok {
			t.Fatalf("missing NSError userInfo warning for %q (all: %+v)", text, report.Warnings)
		}
		if warning.Kind != kind {
			t.Fatalf("NSError warning for %q kind = %q, want %q", text, warning.Kind, kind)
		}
		if text == "Failed to load \\(name)" {
			if strings.HasPrefix(warning.Suggestion, "ain add") || !strings.Contains(warning.Message, "I18n.t") {
				t.Fatalf("interpolated NSError warning lacks guidance: %+v", warning)
			}
		} else if !strings.HasPrefix(warning.Suggestion, "ain add ") {
			t.Fatalf("NSError warning for %q suggestion = %q, want ain add", text, warning.Suggestion)
		}
	}
	for _, absent := range []string{"log entry should not warn", "print entry should not warn", "inside a string"} {
		if warning, ok := got[absent]; ok {
			t.Fatalf("unexpected warning for %q: %+v", absent, warning)
		}
	}
}

func TestSwiftGenericStringHelpers(t *testing.T) {
	root := libNewRoot(t)
	source := `import Foundation

enum Helpers {
    static func tailOfLog(_ log: String) -> String {
        return "Tail of log complete"
    }

    static func brandTagline() -> String {
        return "MyApp keeps work calm"
    }

    static func formatStamp() -> String {
        return "YYYY-MM-DD"
    }

    static func timeToken() -> String {
        return "HH:mm:ss"
    }

    static func cacheKey() -> String {
        return "cache-key-not-copy"
    }

    static func errorMessage() -> String {
        return "Generic error"
    }

    static func helloHelper(_ name: String) -> String {
        return "Hello \(name)!"
    }
}
`
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Helpers.swift"), source)
	m := ai18n.New(root)
	m.GoOutput = "none"
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	for text, helper := range map[string]string{
		"Tail of log complete":  "tailOfLog",
		"MyApp keeps work calm": "brandTagline",
	} {
		warning, ok := got[text]
		if !ok {
			t.Fatalf("missing generic String helper warning for %q (all: %+v)", text, report.Warnings)
		}
		if warning.Kind != "swift_ui_string" {
			t.Fatalf("generic helper warning for %q kind = %q, want swift_ui_string", text, warning.Kind)
		}
		if !strings.Contains(warning.Message, "returned from String helper "+helper) {
			t.Fatalf("generic helper warning for %q message = %q, want helper name %s", text, warning.Message, helper)
		}
		if !strings.HasPrefix(warning.Suggestion, "ain add ") {
			t.Fatalf("generic helper warning for %q suggestion = %q, want ain add", text, warning.Suggestion)
		}
	}
	if warning, ok := got["Generic error"]; !ok || warning.Kind != "swift_localized_error_text" {
		t.Fatalf("error-named helper warning = %+v ok=%v, want swift_localized_error_text", warning, ok)
	}
	if warning, ok := got["Hello \\(name)!"]; !ok || warning.Kind != "swift_interpolated_string" || strings.HasPrefix(warning.Suggestion, "ain add") {
		t.Fatalf("interpolated generic helper warning = %+v ok=%v, want swift_interpolated_string without ain add", warning, ok)
	}
	for _, absent := range []string{"YYYY-MM-DD", "HH:mm:ss", "cache-key-not-copy"} {
		if warning, ok := got[absent]; ok {
			t.Fatalf("format/date/internal helper literal was reported: %+v", warning)
		}
	}
}

func TestSwiftMultilineStrings(t *testing.T) {
	root := libNewRoot(t)
	source := `import SwiftUI

let loadingHTML = """
<div class="loading">加载中，请稍候</div>
"""

let pageHTML = """
<html><head><style>body { color: red; }</style></head>
<body><h1>Service Unavailable</h1><p>Please retry.</p></body>
</html>
"""

let cssOnly = """
body { margin: 0; padding: 0; }
"""

let placeholderOnly = """
<div>{{ .Message }}</div>
"""

let rawCopy = #"Raw string user copy"#

let rawHTML = #"""
<div>原始模板文案</div>
"""#

let rawCSS = #"body { color: blue; }"#

// ai18n-ignore
let ignoredCopy = """
Ignored multiline copy
"""
`
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "HTML.swift"), source)
	m := ai18n.New(root)
	m.GoOutput = "none"
	m.ScanDirs = []string{"macapp"}

	defaultReport, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(defaultReport.Warnings) != 0 {
		t.Fatalf("multiline/raw Swift strings should be skipped by default: %+v", defaultReport.Warnings)
	}

	m.ScanSwiftMultiline = true
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	var multiline []ai18n.ScanFinding
	for _, warning := range report.Warnings {
		if warning.Kind == "swift_multiline_string" {
			multiline = append(multiline, warning)
		} else {
			t.Fatalf("unexpected non-multiline warning: %+v", warning)
		}
	}
	if len(multiline) != 4 {
		t.Fatalf("swift_multiline_string warnings=%+v, want 4", multiline)
	}
	for _, warning := range multiline {
		if warning.Message != "potential hardcoded user-facing copy in Swift multiline/raw string (scan_swift_multiline enabled)" {
			t.Fatalf("unexpected multiline warning message: %+v", warning)
		}
		if warning.Suggestion != "migrate user-facing text to a catalog message and render with I18n.t(Messages.…)" {
			t.Fatalf("unexpected multiline warning suggestion: %+v", warning)
		}
		if strings.HasPrefix(warning.Suggestion, "ain add") {
			t.Fatalf("multiline warning suggests ain add: %+v", warning)
		}
		if source[warning.StartByte:warning.EndByte] != warning.Text {
			t.Fatalf("multiline warning offsets point at %q", source[warning.StartByte:warning.EndByte])
		}
		wantLine := strings.Count(source[:warning.StartByte], "\n") + 1
		if warning.Line != wantLine {
			t.Fatalf("multiline warning line=%d, want %d for %q", warning.Line, wantLine, warning.Text)
		}
	}
	joined := map[string]bool{}
	for _, warning := range multiline {
		joined[strings.TrimSpace(warning.Text)] = true
	}
	for _, want := range []string{
		"<div class=\"loading\">加载中，请稍候</div>",
		"<div>原始模板文案</div>",
		"Raw string user copy",
	} {
		found := false
		for text := range joined {
			if strings.Contains(text, want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing multiline warning containing %q: %+v", want, multiline)
		}
	}
	if found := func() bool {
		for text := range joined {
			if strings.Contains(text, "Service Unavailable") {
				return true
			}
		}
		return false
	}(); !found {
		t.Fatalf("missing HTML visible-copy warning: %+v", multiline)
	}
	for _, absent := range []string{"margin", "padding", "{{ .Message }}", "Ignored multiline copy", "color: blue"} {
		for _, warning := range multiline {
			if strings.Contains(warning.Text, absent) {
				t.Fatalf("unexpected multiline warning for %q: %+v", absent, warning)
			}
		}
	}
	if report.IgnoredLines < 1 || report.Ignored != report.IgnoredLines {
		t.Fatalf("ignored multiline literal was not counted in ignored_lines: %+v", report)
	}
}

func TestSwiftDictionaryKeyRegression(t *testing.T) {
	root := libNewRoot(t)
	source := `import Foundation

enum DictError: LocalizedError {
    case failed(detail: String, title: String)

    var errorDescription: String? {
        switch self {
        case .failed(let detail, let title):
            let params = I18n.t(Messages.EN_DrFj_detail, ["detail": detail, "title": title])
            let raw = ["detail": "x", "message": title, "title": "x"]
            let values: [String: String] = ["detail": "alpha", "message": "beta"]
            return params
        }
    }
}

func dictionaryInfo(detail: String, title: String) -> String {
    let params = I18n.t(Messages.EN_DrFj_info, ["detail": detail, "title": title])
    let dict = ["detail": "x", "message": title]
    return params
}
`
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Dictionary.swift"), source)
	m := ai18n.New(root)
	m.GoOutput = "none"
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Errors) != 0 || len(report.Warnings) != 0 {
		t.Fatalf("dictionary keys/values in LocalizedError/helper bodies produced findings: errors=%+v warnings=%+v",
			report.Errors, report.Warnings)
	}
}

func TestSwiftHelperTokenFalsePositiveRegressions(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	source := `import Foundation

func touchIDReason(_ action: String) -> String {
    let name = "MyApp"
    return I18n.t(Messages.EN_55Ja_macapp_touchid_reason_with_user, ["name": name, "action": action])
}

func appLanguageCode() -> String {
    if let lang = UserDefaults.standard.string(forKey: "language"), lang == "zh" || lang == "en" {
        return lang
    }
    return "en"
}

func wizardLanguage() -> String { return "zh" }

func locationAuthorizationKey() -> String {
    switch status {
    case 1: return "authorized"
    case 2: return "denied"
    default: return "notDetermined"
    }
}

func brandTagline() -> String { return "MyApp" }
func tailOfLog() -> String { return "last log line" }

func use() {
    _ = touchIDReason(I18n.t(Messages.EN_T7F3_macapp_touchid_reason_enable, ["brand": "MyApp"]))
}
`
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Helper.swift"), source)
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	var warnings []string
	for _, w := range report.Warnings {
		warnings = append(warnings, w.Text)
	}
	joined := strings.Join(warnings, "|")
	for _, bad := range []string{"authorized", "denied", "notDetermined"} {
		if strings.Contains(joined, bad) {
			t.Fatalf("technical token %q was flagged: %v", bad, warnings)
		}
	}
	// Dictionary keys inside nested I18n.t calls passed to helpers are not copy.
	for _, bad := range []string{"brand", "action", "name"} {
		for _, w := range report.Warnings {
			if w.Text == bad {
				t.Fatalf("dictionary key %q was flagged: %+v", bad, w)
			}
		}
	}
	foundBrand, foundTail := false, false
	for _, w := range report.Warnings {
		if w.Text == "MyApp" {
			foundBrand = true
		}
		if w.Text == "last log line" {
			foundTail = true
		}
	}
	if !foundBrand || !foundTail {
		t.Fatalf("expected brand/tagline and tailOfLog warnings, got %v", warnings)
	}
}

func TestGoHTMLAndSwiftMultilineReviewRegressions(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	goSource := "package main\n" +
		"const pageWithScript = `<html><body><h1>Service Unavailable</h1><script>var re = /\\d+/;</script></body></html>`\n" +
		"const inputOnly = `<input placeholder=\"Enter your email\">`\n" +
		"const selectOnly = `<select><option>Choose one</option></select>`\n" +
		"const tagMention = `unexpected tag <div> in response`\n" +
		"const placeholderOnly = `<!doctype html>\n<html><body><h1>{{title}}</h1><p>{{body}}</p></body></html>`\n" +
		"var both = errors.New(\"<div>Something broke</div>\")\n"
	libWriteFile(t, filepath.Join(root, "backend", "page.go"), goSource)
	swiftSource := "let rawInterpOnly = #\"\"\"\n<div>\\#(message)</div>\n\"\"\"#\n" +
		"let greeting = \"\"\"\nHello {name}\n\"\"\"\n"
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Templates.swift"), swiftSource)
	m.ScanDirs = []string{"backend", "macapp"}
	m.ScanSwiftMultiline = true
	report, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	byText := map[string][]ai18n.ScanFinding{}
	for _, w := range report.Warnings {
		byText[w.Text] = append(byText[w.Text], w)
	}
	hasKind := func(text, kind string) bool {
		for _, f := range byText[text] {
			if f.Kind == kind {
				return true
			}
		}
		return false
	}
	for _, text := range []string{
		"<html><body><h1>Service Unavailable</h1><script>var re = /\\d+/;</script></body></html>",
		"<input placeholder=\"Enter your email\">",
		"<select><option>Choose one</option></select>",
		"<div>Something broke</div>",
	} {
		if !hasKind(text, "go_html_template") {
			t.Fatalf("missing go_html_template for %q (warnings: %+v)", text, report.Warnings)
		}
	}
	if !hasKind("<div>Something broke</div>", "go_error_text") {
		t.Fatalf("expected go_error_text to be retained alongside go_html_template: %+v", report.Warnings)
	}
	if len(byText["unexpected tag <div> in response"]) != 0 {
		t.Fatalf("tag-mention error text falsely flagged: %+v", byText["unexpected tag <div> in response"])
	}
	for text := range byText {
		if strings.Contains(text, "<!doctype html>") {
			t.Fatalf("placeholder-only doctype template falsely flagged: %+v", byText[text])
		}
	}
	foundGreeting := false
	for _, w := range report.Warnings {
		if w.Kind == "swift_multiline_string" && strings.Contains(w.Text, `\#(message)`) {
			t.Fatalf("raw interpolation-only template falsely flagged: %+v", w)
		}
		if w.Kind == "swift_multiline_string" && strings.Contains(w.Text, "Hello {name}") {
			foundGreeting = true
		}
	}
	if !foundGreeting {
		t.Fatalf("missing swift_multiline_string for user copy with braces: %+v", report.Warnings)
	}
}
