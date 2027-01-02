package scan

import "strings"

// Rule describes one declarative scanner rule. The registry is the single
// source of truth for rule identifiers, finding kinds and severities.
type Rule struct {
	ID       string
	Kind     string
	Severity string
	Summary  string
}

// Rules is the registry of all scanner rules: the parser-backed JS/TS/Vue
// rules and the Go/Python/Swift heuristic rules (which share the same report,
// ignore and scan_ignore_kinds pipeline).
var Rules = []Rule{
	{
		ID:       "js.language.ternary",
		Kind:     KindJSLanguageTernary,
		Severity: "warning",
		Summary:  "hardcoded user-facing literal in either branch of a language-conditioned ternary",
	},
	{
		ID:       "js.language.map",
		Kind:     KindJSLanguageMap,
		Severity: "warning",
		Summary:  "hardcoded copy in a locale-keyed map or in an object literal inside a language-conditioned branch",
	},
	{
		ID:       "js.language.branch",
		Kind:     KindJSLanguageBranch,
		Severity: "warning",
		Summary:  "hardcoded copy in a language-conditioned if/switch/logical branch",
	},
	{
		ID:       "js.copy.jsx_text",
		Kind:     KindJSXText,
		Severity: "warning",
		Summary:  "hardcoded user-facing text in JSX or Vue template text",
	},
	{
		ID:       "js.copy.jsx_attribute",
		Kind:     KindJSXAttribute,
		Severity: "warning",
		Summary:  "hardcoded user-facing text in a JSX or Vue attribute",
	},
	{
		ID:       "js.copy.js_string_assignment",
		Kind:     KindJSStringAssignment,
		Severity: "warning",
		Summary:  "hardcoded user-facing string assigned to a copy-like variable name",
	},
	{
		ID:       "js.copy.js_dialog",
		Kind:     KindJSDialog,
		Severity: "warning",
		Summary:  "hardcoded text passed to alert/confirm/prompt",
	},
	{
		ID:       "js.copy.js_toast_message",
		Kind:     KindJSToastMessage,
		Severity: "warning",
		Summary:  "hardcoded text passed to a toast/notification helper",
	},
	{
		ID:       "js.parse.error",
		Kind:     KindJSParseError,
		Severity: "warning",
		Summary:  "source could not be parsed, so JS/TS/Vue copy rules were not evaluated for it",
	},
	{
		ID:       "go.i18n.raw_literal",
		Kind:     "raw_i18n_literal",
		Severity: "error",
		Summary:  "raw i18n.M literal call in Go source",
	},
	{
		ID:       "go.copy.error_text",
		Kind:     "go_error_text",
		Severity: "warning",
		Summary:  "hardcoded errors.New/fmt.Errorf message in Go",
	},
	{
		ID:       "go.copy.http_error",
		Kind:     "go_http_error",
		Severity: "warning",
		Summary:  "hardcoded http.Error message in Go",
	},
	{
		ID:       "go.copy.response_message",
		Kind:     "go_response_message",
		Severity: "warning",
		Summary:  "hardcoded gin.H message field in Go",
	},
	{
		ID:       "go.copy.html_template",
		Kind:     "go_html_template",
		Severity: "warning",
		Summary:  "HTML/template copy in a Go string literal",
	},
	{
		ID:       "python.copy.error_text",
		Kind:     "python_error_text",
		Severity: "warning",
		Summary:  "hardcoded raise Error/Exception message in Python",
	},
	{
		ID:       "python.copy.http_error",
		Kind:     "python_http_error",
		Severity: "warning",
		Summary:  "hardcoded abort() description in Python",
	},
	{
		ID:       "python.copy.response_message",
		Kind:     "python_response_message",
		Severity: "warning",
		Summary:  "hardcoded flash/jsonify message in Python",
	},
	{
		ID:       "swift.copy.ui_string",
		Kind:     "swift_ui_string",
		Severity: "warning",
		Summary:  "hardcoded user-facing SwiftUI/AppKit string argument or helper return",
	},
	{
		ID:       "swift.copy.ui_property",
		Kind:     "swift_ui_property",
		Severity: "warning",
		Summary:  "hardcoded UI property assignment in Swift",
	},
	{
		ID:       "swift.copy.i18n_literal",
		Kind:     "swift_i18n_literal",
		Severity: "warning",
		Summary:  "literal user-facing text passed to I18n.t/I18n.translate",
	},
	{
		ID:       "swift.copy.localized_error_text",
		Kind:     "swift_localized_error_text",
		Severity: "warning",
		Summary:  "hardcoded LocalizedError/NSError description text in Swift",
	},
	{
		ID:       "swift.copy.interpolated_string",
		Kind:     "swift_interpolated_string",
		Severity: "warning",
		Summary:  "interpolated Swift UI string literal in a non-LocalizedError context",
	},
	{
		ID:       "swift.copy.multiline_string",
		Kind:     "swift_multiline_string",
		Severity: "warning",
		Summary:  "opt-in hardcoded Swift multiline/raw string literal",
	},
}

var ruleByKind = func() map[string]Rule {
	out := make(map[string]Rule, len(Rules))
	for _, r := range Rules {
		out[r.Kind] = r
	}
	return out
}()

// RuleByKind returns the registered rule for a finding kind.
func RuleByKind(kind string) (Rule, bool) {
	r, ok := ruleByKind[kind]
	return r, ok
}

// IsWarningKind reports whether kind is a registered suppressible warning
// kind (scan_ignore_kinds validation). Errors such as raw_i18n_literal are
// never suppressible.
func IsWarningKind(kind string) bool {
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "raw_i18n_literal" {
		return false
	}
	r, ok := RuleByKind(kind)
	return ok && r.Severity == "warning"
}
