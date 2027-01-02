package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestSwiftScanFeedbackLocalizedErrorsAndInterpolation(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	source := `import Foundation
import LocalAuthentication

// enum GhostError: LocalizedError { var errorDescription: String? { return "幽灵错误" } }
enum VaultError: LocalizedError {
    case commandFailed(String)
    case missingKey
    case notMounted

    var errorDescription: String? {
        switch self {
        case .commandFailed(let message):
            return message
        case .missingKey:
            return "找不到本地加密数据的解锁密钥。"
        case .notMounted:
            return "加密数据卷尚未挂载（}）。"
        }
    }
}

enum BackendError: LocalizedError {
    case missingBinary(String)
    case launchFailed(String, String)

    var errorDescription: String? {
        switch self {
        case .missingBinary(let path):
            return "找不到内置的 pgarmin 可执行文件：\(path)。请先运行 scripts/build-mac-app.sh 重新构建应用。"
        case .launchFailed(let message, let log):
            return "无法启动本地后端：\(message)\n\n\(log)"
        }
    }
}

enum CommentError: LocalizedError {
    var errorDescription: String? {
        // return "注释里的错误文案"
        /* return "块注释里的错误文案" */
        return nil
    }
}

enum KeychainStore {
    static func authenticate(reason: String) {
        let context = LAContext()
        context.localizedCancelTitle = "取消"
        context.localizedFallbackTitle = ""
        context.evaluatePolicy(.deviceOwnerAuthenticationWithBiometrics, localizedReason: "验证身份以打开 MyApp") { ok, err in
            if ok { return }
            _ = err
        }
    }

    private static func describeLAError(_ error: Error?) -> String {
        guard let error else { return "Touch ID 验证失败。" }
        let nsError = error as NSError
        let code = LAError.Code(rawValue: nsError.code)
        switch code {
        case .userCancel, .systemCancel, .appCancel:
            return "已取消 Touch ID 验证。"
        case .biometryNotAvailable:
            return "此设备无法使用 Touch ID。"
        default:
            return nsError.localizedDescription
        }
    }

    private static func cleanMessage(_ text: String) -> String {
        let fallback = "不应报告的非返回字面量"
        _ = fallback
        let trimmed = text.trimmingCharacters(in: .whitespacesAndNewlines)
        return trimmed.isEmpty ? "未知错误" : String(trimmed.prefix(300))
    }

    private static func errorMessage(for code: Int) -> String? {
        if code == 1 { return "操作失败。" }
        return nil
    }

    private static func failureMessage() -> String {
        return "请求失败，请稍后重试。"
    }

    private static func secErrorMessage(_ status: OSStatus) -> String {
        if let message = SecCopyErrorMessageString(status, nil) as String? {
            return "\(message)（\(status)）"
        }
        return "未知错误（\(status)）"
    }

    private static func cacheKey() -> String {
        return "cache-key-not-copy"
    }

    private static func ordinary() -> String {
        return "普通内部字符串"
    }

    private static func notHelper() -> String? {
        let text = "非返回字面量"
        return text
    }
}

let loadingHTML = """
<div>加载中，请稍候</div>
"""
`
	sourcePath := filepath.Join(root, "macapp", "Sources", "MyApp", "Feedback.swift")
	libWriteFile(t, sourcePath, source)
	m.ScanDirs = []string{"macapp"}

	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Errors) != 0 {
		t.Fatalf("unexpected scan errors: %+v", report.Errors)
	}

	wantKinds := map[string]string{
		"找不到本地加密数据的解锁密钥。": "swift_localized_error_text",
		"加密数据卷尚未挂载（}）。":   "swift_localized_error_text",
		"找不到内置的 pgarmin 可执行文件：\\(path)。请先运行 scripts/build-mac-app.sh 重新构建应用。": "swift_localized_error_text",
		"无法启动本地后端：\\(message)\\n\\n\\(log)":                                   "swift_localized_error_text",
		"Touch ID 验证失败。":          "swift_localized_error_text",
		"已取消 Touch ID 验证。":        "swift_localized_error_text",
		"此设备无法使用 Touch ID。":       "swift_localized_error_text",
		"未知错误":                    "swift_localized_error_text",
		"操作失败。":                   "swift_localized_error_text",
		"请求失败，请稍后重试。":             "swift_localized_error_text",
		"\\(message)（\\(status)）": "swift_localized_error_text",
		"未知错误（\\(status)）":        "swift_localized_error_text",
		"取消":                      "swift_ui_property",
		"验证身份以打开 MyApp":           "swift_ui_string",
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	for text, kind := range wantKinds {
		warning, ok := got[text]
		if !ok {
			t.Fatalf("missing Swift scan warning for %q (all warnings: %+v)", text, report.Warnings)
		}
		if warning.Kind != kind {
			t.Fatalf("Swift scan warning for %q kind = %q, want %q", text, warning.Kind, kind)
		}
		if warning.Severity != "warning" {
			t.Fatalf("Swift scan warning for %q severity = %q, want warning", text, warning.Severity)
		}
		if warning.StartByte < 0 || warning.EndByte > len(source) || warning.StartByte >= warning.EndByte {
			t.Fatalf("Swift scan warning for %q has invalid offsets %d-%d", text, warning.StartByte, warning.EndByte)
		}
		if source[warning.StartByte:warning.EndByte] != text {
			t.Fatalf("Swift scan warning for %q offsets %d-%d point at %q", text, warning.StartByte, warning.EndByte, source[warning.StartByte:warning.EndByte])
		}
		wantLine := strings.Count(source[:warning.StartByte], "\n") + 1
		if warning.Line != wantLine {
			t.Fatalf("Swift scan warning for %q line = %d, want %d", text, warning.Line, wantLine)
		}
		if warning.Kind == "swift_interpolated_string" || strings.Contains(text, "\\(") {
			if strings.HasPrefix(warning.Suggestion, "ain add") {
				t.Fatalf("interpolated warning for %q still suggests ain add: %q", text, warning.Suggestion)
			}
			if !strings.Contains(warning.Message, "interpolation") || !strings.Contains(warning.Message, "I18n.t") {
				t.Fatalf("interpolated warning for %q message lacks migration guidance: %q", text, warning.Message)
			}
		} else if !strings.HasPrefix(warning.Suggestion, "ain add ") {
			t.Fatalf("plain warning for %q suggestion = %q, want ain add", text, warning.Suggestion)
		}
	}

	for _, absent := range []string{
		"幽灵错误",
		"注释里的错误文案",
		"块注释里的错误文案",
		"不应报告的非返回字面量",
		"cache-key-not-copy",
		"普通内部字符串",
		"非返回字面量",
		"加载中，请稍候",
	} {
		if warning, ok := got[absent]; ok {
			t.Fatalf("unexpected Swift scan warning for %q: %+v", absent, warning)
		}
	}
	if _, ok := got[""]; ok {
		t.Fatalf("empty localizedFallbackTitle was reported: %+v", report.Warnings)
	}
	// Both value-less LocalizedError cases (return message / return nil) and
	// non-matching helpers must not be flagged.
	if warning, ok := got["message"]; ok {
		t.Fatalf("returned variable was reported as literal text: %+v", warning)
	}

	// New warning kinds are accepted by config validation and can be suppressed.
	if err := ai18n.SaveConfig(filepath.Join(t.TempDir(), "valid.yaml"), ai18n.Config{
		SchemaVersion:   1,
		ScanIgnoreKinds: []string{"swift_localized_error_text", "swift_interpolated_string"},
	}); err != nil {
		t.Fatalf("SaveConfig new swift scan kinds: %v", err)
	}
	m.ScanIgnoreKinds = []string{"swift_localized_error_text", "swift_interpolated_string"}
	ignoredReport, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	for _, warning := range ignoredReport.Warnings {
		if warning.Kind == "swift_localized_error_text" || warning.Kind == "swift_interpolated_string" {
			t.Fatalf("%s was not suppressed: %+v", warning.Kind, warning)
		}
	}
	if ignoredReport.Ignored == 0 {
		t.Fatalf("suppressing new swift kinds counted no ignored findings")
	}
	// Suppressing only the new kinds still reports UI strings/properties.
	remaining := map[string]bool{}
	for _, warning := range ignoredReport.Warnings {
		remaining[warning.Text] = true
	}
	if !remaining["取消"] || !remaining["验证身份以打开 MyApp"] {
		t.Fatalf("UI warnings disappeared after suppressing error/interpolation kinds: %+v", ignoredReport.Warnings)
	}
}

func TestSwiftScanInterpolatedUIStrings(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "View.swift"), `import SwiftUI

struct ContentView: View {
    let lat = 1.0
    let lon = 2.0
    var body: some View {
        Text("坐标：\(lat),\(lon)")
        Button("删除 \(count) 项") {}
        popup.addItems(withTitles: ["\(lat) 度", "静态标题"])
        alert.messageText = "可稍后在仪表盘「设置」中重新填写。\n\(error.localizedDescription)"
    }
}
`)
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	for _, text := range []string{
		"坐标：\\(lat),\\(lon)",
		"删除 \\(count) 项",
		"\\(lat) 度",
	} {
		warning, ok := got[text]
		if !ok {
			t.Fatalf("missing interpolated warning for %q (all: %+v)", text, report.Warnings)
		}
		if warning.Kind != "swift_interpolated_string" {
			t.Fatalf("warning for %q kind = %q, want swift_interpolated_string", text, warning.Kind)
		}
		if strings.HasPrefix(warning.Suggestion, "ain add") {
			t.Fatalf("interpolated warning for %q still suggests ain add: %q", text, warning.Suggestion)
		}
	}
	if warning, ok := got["静态标题"]; !ok || warning.Kind != "swift_ui_string" {
		t.Fatalf("plain title warning = %+v ok=%v, want swift_ui_string", warning, ok)
	}
	// A property-like string with interpolation must also use the dedicated kind.
	propText := "可稍后在仪表盘「设置」中重新填写。\\n\\(error.localizedDescription)"
	propWarning, ok := got[propText]
	if !ok {
		t.Fatalf("missing interpolated property warning for %q (all: %+v)", propText, report.Warnings)
	}
	if propWarning.Kind != "swift_interpolated_string" {
		t.Fatalf("property interpolation kind = %q, want swift_interpolated_string", propWarning.Kind)
	}
	if strings.HasPrefix(propWarning.Suggestion, "ain add") {
		t.Fatalf("interpolated property warning still suggests ain add: %q", propWarning.Suggestion)
	}
}

func TestSwiftScanExtensionErrorAndEscapedBackslash(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Edge.swift"), `import Foundation
import SwiftUI

extension CustomError: LocalizedError {
    var errorDescription: String? { return "扩展错误文案" }
}

struct EdgeView: View {
    var body: some View {
        Text("路径 C:\\(notInterpolation)")
    }
}
`)
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	ext, ok := got["扩展错误文案"]
	if !ok || ext.Kind != "swift_localized_error_text" {
		t.Fatalf("extension LocalizedError warning = %+v ok=%v, want swift_localized_error_text (all: %+v)", ext, ok, report.Warnings)
	}
	escaped, ok := got["路径 C:\\\\(notInterpolation)"]
	if !ok {
		t.Fatalf("missing escaped-backslash UI warning (all: %+v)", report.Warnings)
	}
	if escaped.Kind != "swift_ui_string" {
		t.Fatalf("escaped-backslash kind = %q, want swift_ui_string (not interpolated)", escaped.Kind)
	}
	if !strings.HasPrefix(escaped.Suggestion, "ain add ") {
		t.Fatalf("escaped-backslash suggestion = %q, want ain add", escaped.Suggestion)
	}
}

func TestSwiftScanNestedQuoteInterpolation(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	source := `import SwiftUI

let first = Text("嵌套 \(format("x")) 结束")
let second = Text("包含 \(foo("/* not comment */")) 尾部")
`
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Nested.swift"), source)
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	for _, text := range []string{
		"嵌套 \\(format(\"x\")) 结束",
		"包含 \\(foo(\"/* not comment */\")) 尾部",
	} {
		warning, ok := got[text]
		if !ok {
			t.Fatalf("missing warning for full interpolated text %q (all: %+v)", text, report.Warnings)
		}
		if warning.Kind != "swift_interpolated_string" {
			t.Fatalf("warning for %q kind = %q, want swift_interpolated_string", text, warning.Kind)
		}
		if source[warning.StartByte:warning.EndByte] != text {
			t.Fatalf("warning offsets for %q point at %q", text, source[warning.StartByte:warning.EndByte])
		}
		if strings.HasPrefix(warning.Suggestion, "ain add") {
			t.Fatalf("interpolated warning for %q still suggests ain add: %q", text, warning.Suggestion)
		}
	}
}

func TestSwiftScanTernaryHelpersAndErrorPayloads(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	source := `import Foundation
import AppKit

enum VaultError: LocalizedError {
    case commandFailed(String)
    case missingKey

    var errorDescription: String? {
        switch self {
        case .commandFailed(let message):
            return message
        case .missingKey:
            return "缺失密钥"
        }
    }
    var failureReason: String? { return "失败原因文案" }
    var recoverySuggestion: String? { return "恢复建议文案" }
}

func wizardText(_ zh: String, _ en: String) -> String { en ? "Wizard" : "向导" }
func helperSingle(_ text: String) -> String { return text }

func run() {
    let label = NSTextField(labelWithString: "")
    label.stringValue = en ? "Data Encryption · \(brand)" : "数据加密 · \(brand)"
    setupSubtitleLabel.stringValue = en
        ? "For your security \(brand)"
        : "为了安全 \(brand)"
    setupSaveButton.title = en ? "Enable encryption & continue" : "启用加密并继续"
    showSetupStatus(wizardText("提示文案", "Hint copy"), color: .systemRed)
    showSetupStatus(wizardText("无法启用：\(error.localizedDescription)", "Could not enable: \(error.localizedDescription)"), color: .systemRed)
    throw VaultError.commandFailed("无法创建加密卷：\(err)")
    throw VaultError.commandFailed("迁移失败")
    let ignored = helperSingle("内部字符串")
    _ = ignored
}
`
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "MyApp", "Patterns.swift"), source)
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	wantKinds := map[string]string{
		"Data Encryption · \\(brand)":                      "swift_interpolated_string",
		"数据加密 · \\(brand)":                                 "swift_interpolated_string",
		"For your security \\(brand)":                      "swift_interpolated_string",
		"为了安全 \\(brand)":                                   "swift_interpolated_string",
		"Enable encryption & continue":                     "swift_ui_property",
		"启用加密并继续":                                          "swift_ui_property",
		"提示文案":                                             "swift_ui_string",
		"Hint copy":                                        "swift_ui_string",
		"无法启用：\\(error.localizedDescription)":              "swift_interpolated_string",
		"Could not enable: \\(error.localizedDescription)": "swift_interpolated_string",
		"无法创建加密卷：\\(err)":                                  "swift_localized_error_text",
		"迁移失败":                                             "swift_localized_error_text",
		"失败原因文案":                                           "swift_localized_error_text",
		"恢复建议文案":                                           "swift_localized_error_text",
	}
	for text, kind := range wantKinds {
		warning, ok := got[text]
		if !ok {
			t.Fatalf("missing warning for %q kind %q (all: %+v)", text, kind, report.Warnings)
		}
		if warning.Kind != kind {
			t.Fatalf("warning for %q kind = %q, want %q", text, warning.Kind, kind)
		}
		if warning.Kind == "swift_interpolated_string" || strings.Contains(text, "\\(") {
			if strings.HasPrefix(warning.Suggestion, "ain add") {
				t.Fatalf("interpolated warning for %q suggests ain add: %q", text, warning.Suggestion)
			}
			if !strings.Contains(warning.Message, "interpolation") || !strings.Contains(warning.Message, "I18n.t") {
				t.Fatalf("interpolated warning for %q message lacks migration guidance: %q", text, warning.Message)
			}
		} else if !strings.HasPrefix(warning.Suggestion, "ain add ") {
			t.Fatalf("warning for %q suggestion = %q, want ain add", text, warning.Suggestion)
		}
	}
	if _, ok := got["内部字符串"]; ok {
		t.Fatalf("single-param helper call should not be reported: %+v", report.Warnings)
	}
	if _, ok := got["Wizard"]; ok {
		t.Fatalf("helper definition body should not be reported as a call: %+v", report.Warnings)
	}
}

func TestSwiftScanTernaryNoSpaceColonRawAndExtensionPayload(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	source := `import AppKit

enum SplitError: Error {
    case missing(String)
    case pair(title: String)
}
extension SplitError: LocalizedError {
    var errorDescription: String? { return "拆分错误" }
}

func wizardText(_ zh: String, _ en: String) -> String { en ? "Wizard" : "向导" }

func run() {
    setupTitleLabel.stringValue = en ? "ColonNoSpace A":"ColonNoSpace B"
    context.localizedCancelTitle = ""
    var optError: NSError?
    let afterOptional = describeSomething(optError) + "After optional type"
    let later = "Later non-UI literal"
    setupSubtitleLabel.stringValue = "Direct after"
    setupExtraLabel.stringValue = en ? #"Raw A"# : #"Raw B"#
    showSetupStatus(wizardText(#"Raw helper"#, "Plain helper"))
    _ = wizardText("""
    Multi line helper
    """, "Second plain")
    throw SplitError.missing("拆分载荷")
    throw SplitError.pair(title: "Payload title")
    _ = later
}
`
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Edge2.swift"), source)
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	for text, kind := range map[string]string{
		"ColonNoSpace A": "swift_ui_property",
		"ColonNoSpace B": "swift_ui_property",
		"Direct after":   "swift_ui_property",
		"Plain helper":   "swift_ui_string",
		"Second plain":   "swift_ui_string",
		"拆分错误":           "swift_localized_error_text",
		"拆分载荷":           "swift_localized_error_text",
		"Payload title":  "swift_localized_error_text",
	} {
		warning, ok := got[text]
		if !ok {
			t.Fatalf("missing warning for %q kind %q (all: %+v)", text, kind, report.Warnings)
		}
		if warning.Kind != kind {
			t.Fatalf("warning for %q kind = %q, want %q", text, warning.Kind, kind)
		}
	}
	for _, absent := range []string{
		"Later non-UI literal",
		"After optional type",
		"Raw A", "Raw B", "Raw helper",
		"Multi line helper",
	} {
		if warning, ok := got[absent]; ok {
			t.Fatalf("unexpected warning for %q: %+v", absent, warning)
		}
	}
}

func TestSwiftScanParenTernaryAndStringsInsideStrings(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	source := "import AppKit\n\nfunc run() {\n" +
		"    label1.stringValue = (en ? \"Paren A\" : \"Paren B\")\n" +
		"    label2.stringValue = format(en ? \"Call A\" : \"Call B\")\n" +
		"    let later = \"After paren literal\"\n" +
		"    let multi = \"\"\"\n" +
		"    Text(\"Inside multiline\")\n" +
		"    title: \"Inside multiline label\"\n" +
		"    \"\"\"\n" +
		"    let raw = #\"Text(\"Inside raw text\") title: \"Inside raw label\"\"#\n" +
		"    _ = later\n    _ = multi\n    _ = raw\n}\n"
	libWriteFile(t, filepath.Join(root, "macapp", "Sources", "Edge3.swift"), source)
	m.ScanDirs = []string{"macapp"}
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ai18n.ScanFinding{}
	for _, warning := range report.Warnings {
		got[warning.Text] = warning
	}
	for _, text := range []string{"Paren A", "Paren B", "Call A", "Call B"} {
		w, ok := got[text]
		if !ok {
			t.Fatalf("missing ternary branch warning %q (all: %+v)", text, report.Warnings)
		}
		if w.Kind != "swift_ui_property" {
			t.Fatalf("warning for %q kind = %q, want swift_ui_property", text, w.Kind)
		}
	}
	for _, absent := range []string{
		"After paren literal",
		"Inside multiline", "Inside multiline label",
		"Inside raw text", "Inside raw label",
	} {
		if w, ok := got[absent]; ok {
			t.Fatalf("unexpected warning %q: %+v", absent, w)
		}
	}
}
