package catalog

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var swiftTypeNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// swiftRawStringLiteral returns a Swift multi-line raw string literal whose
// value is exactly s. The hash delimiter count is increased when s contains a
// conflicting backslash-hash or closing-delimiter sequence, so arbitrary JSON
// payloads embed safely without escaping. The closing delimiter stays at column
// zero so Swift's indentation stripping leaves the payload untouched.
func swiftRawStringLiteral(s string) string {
	for hashes := 1; ; hashes++ {
		delimiter := strings.Repeat("#", hashes)
		if strings.Contains(s, `\`+delimiter) || strings.Contains(s, `"""`+delimiter) {
			continue
		}
		return delimiter + `"""` + "\n" + s + "\n" + `"""` + delimiter
	}
}

type swiftRuntimeMessage struct {
	Tag    string `json:"tag"`
	Source string `json:"source"`
	Key    string `json:"key,omitempty"`
}

type swiftRuntimePayload struct {
	SourceLocale string                       `json:"source_locale"`
	Messages     []swiftRuntimeMessage        `json:"messages"`
	Locales      map[string]map[string]string `json:"locales"`
}

const swiftRuntimeTemplate = `
// I18n is a self-contained Swift runtime for the embedded ai18n catalog.
// It has no dependencies beyond Foundation and works in AppKit/SwiftUI apps
// and command-line tools. Lookups accept generated constants, semantic keys,
// or unique source text.
public enum I18n {
    /// Catalog primary locale embedded at generation time.
    public static let sourceLocale: String = AI18nRuntimeData.payload.sourceLocale

    /// Sorted locale tags present in the embedded catalog.
    public static let locales: [String] = AI18nRuntimeData.localeNames

    /// Posted through NotificationCenter.default when the active locale
    /// changes. Object and userInfo["locale"] contain the resolved locale tag.
    public static let didChangeNotification = Notification.Name("ai18n.didChangeLocale")

    private static let state = AI18nRuntimeState()

    /// Active locale override (or the system-preferred catalog locale when
    /// no override has been set). Assigning an unknown locale is ignored; use
    /// setLocale(_:) for an explicit success result.
    public static var locale: String {
        get { state.currentLocale() }
        set { _ = setLocale(newValue) }
    }

    /// Resolve a requested locale tag or Accept-Language style value against
    /// the embedded catalog, falling back to the primary locale.
    public static func normalize(_ requested: String) -> String {
        matchLocale(requested) ?? sourceLocale
    }

    /// Set the active locale to a catalog locale. Returns false when the
    /// requested locale does not match any embedded catalog locale.
    @discardableResult
    public static func setLocale(_ locale: String) -> Bool {
        state.setLocale(locale) != nil
    }

    /// Clear any explicit override and return to the system-preferred locale.
    @discardableResult
    public static func resetLocale() -> String {
        state.resetLocale()
    }

    /// Report whether value resolves to a catalog message (generated tag,
    /// semantic key, or unique source text).
    public static func has(_ value: String) -> Bool {
        resolveTag(value) != nil
    }

    /// Localize a generated tag, semantic key, or unique source text. Missing
    /// translations fall back to the primary locale and then to the source
    /// text; unknown values are returned unchanged.
    public static func translate(_ value: String, locale: String? = nil) -> String {
        let active = locale.map { normalize($0) } ?? state.currentLocale()
        guard let tag = resolveTag(value) else { return value }
        if let text = AI18nRuntimeData.catalogs[active]?[tag], !text.isEmpty {
            return text
        }
        if let text = AI18nRuntimeData.catalogs[sourceLocale]?[tag], !text.isEmpty {
            return text
        }
        if let text = AI18nRuntimeData.sourceByTag[tag], !text.isEmpty {
            return text
        }
        return value
    }

    /// Localize value and interpolate {name} placeholders in the active locale.
    public static func t(_ key: String, _ params: [String: Any] = [:]) -> String {
        interpolate(translate(key), params)
    }

    /// Localize value and interpolate {name} placeholders in the active locale
    /// using an explicit params label.
    public static func t(_ key: String, params: [String: Any]) -> String {
        interpolate(translate(key), params)
    }

    /// Localize value for an explicit locale and interpolate {name} placeholders.
    public static func t(_ key: String, locale: String, params: [String: Any] = [:]) -> String {
        interpolate(translate(key, locale: locale), params)
    }

    /// Replace {name} placeholders with params values. Unknown placeholders are
    /// left intact.
    public static func interpolate(_ text: String, _ params: [String: Any] = [:]) -> String {
        guard !params.isEmpty, text.contains("{") else { return text }
        var result = ""
        var index = text.startIndex
        while index < text.endIndex {
            if text[index] == "{" {
                let afterOpen = text.index(after: index)
                if let close = text[afterOpen...].firstIndex(of: "}") {
                    let name = String(text[afterOpen..<close])
                    if !name.isEmpty, let value = params[name] {
                        result += String(describing: value)
                        index = text.index(after: close)
                        continue
                    }
                }
            }
            result.append(text[index])
            index = text.index(after: index)
        }
        return result
    }

    /// Return a merged tag -> translation catalog for locale (falling back to
    /// the primary locale for missing entries).
    public static func catalog(_ locale: String? = nil) -> [String: String] {
        let active = locale.map { normalize($0) } ?? state.currentLocale()
        var out = AI18nRuntimeData.catalogs[sourceLocale] ?? [:]
        for (tag, text) in AI18nRuntimeData.catalogs[active] ?? [:] where !text.isEmpty {
            out[tag] = text
        }
        return out
    }

    /// Return a semantic-key -> translation map for locale (messages without a
    /// semantic key are omitted).
    public static func catalogKeyed(_ locale: String? = nil) -> [String: String] {
        let activeCatalog = catalog(locale)
        var out: [String: String] = [:]
        for message in AI18nRuntimeData.payload.messages {
            if let key = message.key, !key.isEmpty, let text = activeCatalog[message.tag] {
                out[key] = text
            }
        }
        return out
    }

    fileprivate static func matchLocale(_ requested: String) -> String? {
        var raw = requested.trimmingCharacters(in: .whitespacesAndNewlines)
        if let cut = raw.firstIndex(where: { $0 == "," || $0 == ";" }) {
            raw = String(raw[..<cut])
        }
        raw = raw.replacingOccurrences(of: "_", with: "-")
        if raw.isEmpty { return nil }
        if AI18nRuntimeData.catalogs[raw] != nil { return raw }
        let lower = raw.lowercased()
        for name in AI18nRuntimeData.localeNames where name.lowercased() == lower {
            return name
        }
        let parts = lower.split(separator: "-").map(String.init)
        let language = parts.first ?? ""
        guard !language.isEmpty else { return nil }
        let catalogParts: [(String, [String])] = AI18nRuntimeData.localeNames.map { name in
            (name, name.lowercased().split(separator: "-").map(String.init))
        }
        if parts.count > 1 {
            if let regionPart = parts.last,
               regionPart.count == 2 || (regionPart.count == 3 && regionPart.allSatisfy({ $0.isNumber })) {
                for (name, cp) in catalogParts where cp.first == language && cp.last == regionPart {
                    return name
                }
            }
            for part in parts.dropFirst() where part.count == 4 && part.allSatisfy({ $0.isLetter }) {
                for (name, cp) in catalogParts where cp.first == language && cp.contains(part) {
                    return name
                }
            }
        }
        for (name, cp) in catalogParts where cp.first == language {
            return name
        }
        return nil
    }

    fileprivate static func systemLocale() -> String {
        for candidate in Locale.preferredLanguages {
            if let match = matchLocale(candidate) { return match }
        }
        for candidate in Bundle.main.preferredLocalizations {
            if let match = matchLocale(candidate) { return match }
        }
        return sourceLocale
    }

    fileprivate static func resolveTag(_ value: String) -> String? {
        if AI18nRuntimeData.knownTags.contains(value) { return value }
        if let tag = AI18nRuntimeData.tagByKey[value] { return tag }
        if let tag = AI18nRuntimeData.tagBySource[value], !tag.isEmpty { return tag }
        return nil
    }
}

private struct AI18nRuntimeMessage: Decodable, Sendable {
    let tag: String
    let source: String
    let key: String?
}

private struct AI18nRuntimePayload: Decodable, Sendable {
    let sourceLocale: String
    let messages: [AI18nRuntimeMessage]
    let locales: [String: [String: String]]

    enum CodingKeys: String, CodingKey {
        case sourceLocale = "source_locale"
        case messages
        case locales
    }
}

private enum AI18nRuntimeData {
    static let payloadJSON = __AI18N_PAYLOAD__

    static let payload: AI18nRuntimePayload = {
        guard let data = payloadJSON.data(using: .utf8) else {
            fatalError("ai18n: embedded catalog is not valid UTF-8")
        }
        do {
            return try JSONDecoder().decode(AI18nRuntimePayload.self, from: data)
        } catch {
            fatalError("ai18n: failed to decode embedded catalog: \(error)")
        }
    }()

    static let catalogs: [String: [String: String]] = payload.locales
    static let localeNames: [String] = payload.locales.keys.sorted()
    static let knownTags: Set<String> = Set(payload.messages.map { $0.tag })
    static let sourceByTag: [String: String] = {
        var out: [String: String] = [:]
        for message in payload.messages {
            out[message.tag] = message.source
        }
        return out
    }()
    static let tagByKey: [String: String] = {
        var out: [String: String] = [:]
        for message in payload.messages {
            if let key = message.key, !key.isEmpty {
                out[key] = message.tag
            }
        }
        return out
    }()
    static let tagBySource: [String: String] = {
        var out: [String: String] = [:]
        for message in payload.messages {
            if out[message.source] != nil {
                if out[message.source] != message.tag {
                    out[message.source] = ""
                }
            } else {
                out[message.source] = message.tag
            }
        }
        return out
    }()
}

private final class AI18nRuntimeState: @unchecked Sendable {
    private let lock = NSLock()
    private var explicitLocale: String?
    private var defaultLocaleCache: String?

    func currentLocale() -> String {
        lock.lock()
        defer { lock.unlock() }
        if let locale = explicitLocale { return locale }
        if let locale = defaultLocaleCache { return locale }
        let resolved = I18n.systemLocale()
        defaultLocaleCache = resolved
        return resolved
    }

    func setLocale(_ locale: String) -> String? {
        guard let matched = I18n.matchLocale(locale) else { return nil }
        lock.lock()
        let previous = explicitLocale ?? defaultLocaleCache ?? I18n.systemLocale()
        explicitLocale = matched
        if defaultLocaleCache == nil {
            defaultLocaleCache = previous
        }
        lock.unlock()
        if previous != matched {
            postChange(matched)
        }
        return matched
    }

    func resetLocale() -> String {
        lock.lock()
        let previous = explicitLocale ?? defaultLocaleCache ?? I18n.systemLocale()
        explicitLocale = nil
        defaultLocaleCache = nil
        let resolved = I18n.systemLocale()
        defaultLocaleCache = resolved
        lock.unlock()
        if previous != resolved {
            postChange(resolved)
        }
        return resolved
    }

    private func postChange(_ locale: String) {
        NotificationCenter.default.post(
            name: I18n.didChangeNotification,
            object: locale,
            userInfo: ["locale": locale]
        )
    }
}
`

// renderSwiftCodegen renders the Swift target: generated message constants and
// a self-contained Foundation-only runtime embedding the manifest and locale
// catalogs. opts.Class names the constants enum (default Messages).
func (m *Manager) renderSwiftCodegen(doc Manifest, opts CodegenOptions, messages []ManifestMessage, commentLocales map[string]map[string]string) (string, error) {
	className := strings.TrimSpace(opts.Class)
	if className == "" {
		className = "Messages"
	}
	if !swiftTypeNamePattern.MatchString(className) {
		return "", fmt.Errorf("invalid swift class name %q (expected a Swift identifier)", opts.Class)
	}
	if className == "I18n" {
		return "", fmt.Errorf("swift class name I18n is reserved for the generated runtime type")
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return "", err
	}
	subset := localeSubset(locales, doc.Messages)
	localeNames := make([]string, 0, len(subset))
	for name := range subset {
		localeNames = append(localeNames, name)
	}
	sort.Strings(localeNames)
	payload := swiftRuntimePayload{SourceLocale: doc.SourceLocale, Locales: map[string]map[string]string{}}
	for _, msg := range messages {
		payload.Messages = append(payload.Messages, swiftRuntimeMessage{
			Tag: msg.Tag, Source: msg.Source, Key: msg.Key,
		})
	}
	for _, name := range localeNames {
		values := subset[name]
		if values == nil {
			values = map[string]string{}
		}
		payload.Locales[name] = values
	}
	rawPayload, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("// Code generated by ai18n for swift. DO NOT EDIT.\n\n")
	b.WriteString("import Foundation\n\n")
	fmt.Fprintf(&b, "public enum %s {\n", className)
	for _, msg := range messages {
		ident, err := codeIdentForMessage(doc.LocaleIdentifierCode(doc.SourceLocale), msg, "swift", m.KeyMaxLength)
		if err != nil {
			return "", err
		}
		comment := withCommentTranslations(commentSource(msg.Source)+messageMetaComment(msg), commentTranslations(doc, commentLocales, m.LocaleOrder, msg))
		fmt.Fprintf(&b, "    // %s\n    public static let %s = %s\n\n", comment, ident, quoteCodeString(msg.Tag, false))
	}
	b.WriteString("}\n")
	b.WriteString(strings.Replace(swiftRuntimeTemplate, "__AI18N_PAYLOAD__", swiftRawStringLiteral(string(rawPayload)), 1))
	return b.String(), nil
}
