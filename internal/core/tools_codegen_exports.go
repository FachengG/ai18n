package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// CodegenOptions configures Generate.
type CodegenOptions struct {
	Language         string            // go, python, javascript, typescript, react, vue, angular, rust, php, java, csharp, ruby, kotlin, swift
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

// generatedLineLimit is shared by generators in this package.

// codeIdentForMessage builds the target-language identifier for msg, using the
// semantic key for the readable slug when present and the source text
// otherwise.
func codeIdentForMessage(localeCode string, msg ManifestMessage, upperSlug bool, language string) (string, error) {
	_ = upperSlug
	slug := messageSlugForMessage(msg, originalIdentifierLanguages[strings.ToLower(strings.TrimSpace(language))])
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

const reactKeyResolvePreamble = `/** Resolve a generated tag or semantic message key to a tag. */
const resolveMessageKey = (key: string): string => (messageKeys as Record<string, string>)[key] ?? key;

`

const angularKeyResolvePreamble = `/** Resolve a generated tag or semantic message key to a tag. */
const resolveMessageKey = (key: string): string => (messageKeys as Record<string, string>)[key] ?? key;

`

const reactRuntimePreamble = `/** Locale tag -> message tag -> translated text maps. */
export type LocaleCatalogs = Record<string, Record<string, string>>;

/** Context value shared by I18nProvider and useI18n. */
interface I18nContextValue {
  locale: string;
  catalogs: LocaleCatalogs;
  fallbackLocale: string;
}

/** Default context value; I18nProvider overrides locale, catalogs and fallback. */
const I18nContext = createContext<I18nContextValue>({ locale: "en-US", catalogs: {}, fallbackLocale: "en-US" });

/** Provide the active locale and catalogs to descendant components. */
export function I18nProvider(props: {
  locale: string;
  catalogs: LocaleCatalogs;
  fallbackLocale?: string;
  children?: ReactNode;
}) {
  const value = useMemo(
    () => ({ locale: props.locale, catalogs: props.catalogs, fallbackLocale: props.fallbackLocale || "en-US" }),
    [props.locale, props.catalogs, props.fallbackLocale],
  );
  return createElement(I18nContext.Provider, { value }, props.children);
}

/** Return { locale, t }; t(tag, params) resolves active locale -> fallback locale -> tag and interpolates {name} params. */
export function useI18n() {
  const ctx = useContext(I18nContext);
  return {
    locale: ctx.locale,
    t(key: string, params?: Record<string, string | number>): string {
      const value =
        ctx.catalogs[ctx.locale]?.[key] ?? ctx.catalogs[ctx.fallbackLocale]?.[key] ?? key;
      if (!params) return value;
      return value.replace(/\{([A-Za-z0-9_]+)\}/g, (_match, name: string) =>
        params[name] === undefined ? "{" + name + "}" : String(params[name]),
      );
    },
  };
}
`

const vueRuntimePreamble = `/** Locale tag -> message tag -> translated text maps. */
export type LocaleCatalogs = Record<string, Record<string, string>>;

/** Resolve a generated tag or semantic message key to a tag. */
const resolveMessageKey = (key: string): string => __AI18N_KEY_RESOLVER__;

/** Normalize a requested locale against available catalogs, falling back to fallbackLocale. */
export function resolveLocale(locale: string, catalogs: LocaleCatalogs, fallbackLocale = "en-US"): string {
  const available = Object.keys(catalogs);
  if (Object.prototype.hasOwnProperty.call(catalogs, locale)) return locale;
  const lower = locale.toLowerCase().replace(/_/g, "-");
  for (const name of available) {
    if (name.toLowerCase() === lower) return name;
  }
  const base = lower.split("-")[0];
  if (base) {
    for (const name of available) {
      if (name.toLowerCase().split("-")[0] === base) return name;
    }
  }
  return fallbackLocale;
}

export const normalizeLocale = resolveLocale;

/** Format a date using Intl with deterministic fallback for invalid dates. */
export function formatDate(
  value: Date | number | string,
  locale: string,
  options?: Intl.DateTimeFormatOptions,
): string {
  const date = value instanceof Date ? value : new Date(value);
  if (Number.isNaN(date.getTime())) return String(value);
  try {
    return new Intl.DateTimeFormat(locale, options).format(date);
  } catch {
    return date.toISOString();
  }
}

/** Format a number using Intl with fallback to String(value). */
export function formatNumber(value: number, locale: string, options?: Intl.NumberFormatOptions): string {
  try {
    return new Intl.NumberFormat(locale, options).format(value);
  } catch {
    return String(value);
  }
}

/** Format a relative time using Intl.RelativeTimeFormat. */
export function formatRelativeTime(
  value: number,
  unit: Intl.RelativeTimeFormatUnit,
  locale: string,
  options?: Intl.RelativeTimeFormatOptions,
): string {
  try {
    return new Intl.RelativeTimeFormat(locale, { numeric: "auto", ...options }).format(value, unit);
  } catch {
    return String(value) + " " + unit;
  }
}

/** i18n context provided by provideI18n and consumed by useI18n. */
export interface I18nContext {
  readonly locale: string;
  catalogs: LocaleCatalogs;
  fallbackLocale: string;
  t(key: string, params?: Record<string, string | number>): string;
  te(key: string): boolean;
  setLocale(locale: string): void;
  resolveLocale(locale: string): string;
  resolveKey(key: string): string;
  formatDate(value: Date | number | string, options?: Intl.DateTimeFormatOptions): string;
  formatNumber(value: number, options?: Intl.NumberFormatOptions): string;
  formatRelativeTime(
    value: number,
    unit: Intl.RelativeTimeFormatUnit,
    options?: Intl.RelativeTimeFormatOptions,
  ): string;
}

/** Optional key resolver for per-namespace modules (for example from a shared key_map module). */
export interface I18nOptions {
  resolveKey?: (key: string) => string;
}

function vueTranslate(
  catalogs: LocaleCatalogs,
  locale: string,
  fallbackLocale: string,
  key: string,
  params?: Record<string, string | number>,
  resolveKey: (key: string) => string = resolveMessageKey,
): string {
  const tag = resolveKey(key);
  const value =
    catalogs[locale]?.[tag] ??
    catalogs[locale]?.[key] ??
    catalogs[fallbackLocale]?.[tag] ??
    catalogs[fallbackLocale]?.[key] ??
    key;
  if (!params) return value;
  return value.replace(/\{([A-Za-z0-9_]+)\}/g, (_match, name: string) =>
    params[name] === undefined ? "{" + name + "}" : String(params[name]),
  );
}

function vueHasKey(
  catalogs: LocaleCatalogs,
  locale: string,
  fallbackLocale: string,
  key: string,
  resolveKey: (key: string) => string = resolveMessageKey,
): boolean {
  const tag = resolveKey(key);
  return Boolean(
    catalogs[locale]?.[tag] ??
      catalogs[locale]?.[key] ??
      catalogs[fallbackLocale]?.[tag] ??
      catalogs[fallbackLocale]?.[key],
  );
}

/** Vue injection key for the i18n context. */
export const I18nInjectionKey: InjectionKey<I18nContext> = Symbol.for("ai18n");

/** Create an i18n context for locale/catalogs with fallback locale (default: primary locale). */
export function createI18n(
  locale: string,
  catalogs: LocaleCatalogs,
  fallbackLocale = "en-US",
  options?: I18nOptions,
): I18nContext {
  const fallback = fallbackLocale || "en-US";
  const keyResolver = options?.resolveKey ?? resolveMessageKey;
  let active = resolveLocale(locale, catalogs, fallback);
  return {
    get locale(): string {
      return active;
    },
    catalogs,
    fallbackLocale: fallback,
    resolveLocale(value: string): string {
      return resolveLocale(value, catalogs, fallback);
    },
    resolveKey(key: string): string {
      return keyResolver(key);
    },
    setLocale(value: string): void {
      active = resolveLocale(value, catalogs, fallback);
    },
    te(key: string): boolean {
      return vueHasKey(catalogs, active, fallback, key, keyResolver);
    },
    t(key: string, params?: Record<string, string | number>): string {
      return vueTranslate(catalogs, active, fallback, key, params, keyResolver);
    },
    formatDate(value: Date | number | string, options?: Intl.DateTimeFormatOptions): string {
      return formatDate(value, active, options);
    },
    formatNumber(value: number, options?: Intl.NumberFormatOptions): string {
      return formatNumber(value, active, options);
    },
    formatRelativeTime(
      value: number,
      unit: Intl.RelativeTimeFormatUnit,
      options?: Intl.RelativeTimeFormatOptions,
    ): string {
      return formatRelativeTime(value, unit, active, options);
    },
  };
}

/** Provide the i18n context to descendant components (call in a parent setup). */
export function provideI18n(i18n: I18nContext): void {
  provide(I18nInjectionKey, i18n);
}

let globalPlainI18n: I18nContext | null = null;
let globalReactiveI18n: ReactiveI18nContext | null = null;

/** Inject the i18n context from the nearest ancestor provider or configured global fallback. */
export function useI18n(): I18nContext {
  const i18n = inject(I18nInjectionKey, null);
  if (i18n) return i18n;
  if (globalPlainI18n) return globalPlainI18n;
  throw new Error(
    "ai18n: provideI18n() must be called in a parent component (or set a global fallback with setGlobalI18n()/createI18nPlugin())",
  );
}

/** Reactive Vue i18n context whose locale is a Ref so locale switches update templates/computed values. */
export interface ReactiveI18nContext {
  readonly locale: Ref<string>;
  catalogs: LocaleCatalogs;
  fallbackLocale: string;
  t(key: string, params?: Record<string, string | number>): string;
  te(key: string): boolean;
  setLocale(locale: string): void;
  resolveLocale(locale: string): string;
  resolveKey(key: string): string;
  formatDate(value: Date | number | string, options?: Intl.DateTimeFormatOptions): string;
  formatNumber(value: number, options?: Intl.NumberFormatOptions): string;
  formatRelativeTime(
    value: number,
    unit: Intl.RelativeTimeFormatUnit,
    options?: Intl.RelativeTimeFormatOptions,
  ): string;
}

/** Create a reactive i18n context backed by shallowRef (use for dynamic locale switching). */
export function createReactiveI18n(
  locale: string,
  catalogs: LocaleCatalogs,
  fallbackLocale = "en-US",
  options?: I18nOptions,
): ReactiveI18nContext {
  const fallback = fallbackLocale || "en-US";
  const keyResolver = options?.resolveKey ?? resolveMessageKey;
  const localeRef = shallowRef(resolveLocale(locale, catalogs, fallback));
  return {
    locale: localeRef,
    catalogs,
    fallbackLocale: fallback,
    resolveLocale(value: string): string {
      return resolveLocale(value, catalogs, fallback);
    },
    resolveKey(key: string): string {
      return keyResolver(key);
    },
    setLocale(value: string): void {
      localeRef.value = resolveLocale(value, catalogs, fallback);
    },
    te(key: string): boolean {
      return vueHasKey(catalogs, localeRef.value, fallback, key, keyResolver);
    },
    t(key: string, params?: Record<string, string | number>): string {
      return vueTranslate(catalogs, localeRef.value, fallback, key, params, keyResolver);
    },
    formatDate(value: Date | number | string, options?: Intl.DateTimeFormatOptions): string {
      return formatDate(value, localeRef.value, options);
    },
    formatNumber(value: number, options?: Intl.NumberFormatOptions): string {
      return formatNumber(value, localeRef.value, options);
    },
    formatRelativeTime(
      value: number,
      unit: Intl.RelativeTimeFormatUnit,
      options?: Intl.RelativeTimeFormatOptions,
    ): string {
      return formatRelativeTime(value, unit, localeRef.value, options);
    },
  };
}

/** vue-i18n-compatible global facade (locale Ref + flat getLocaleMessage) over a reactive context. */
export function createVueI18nCompat(i18n: ReactiveI18nContext) {
  return {
    global: {
      locale: i18n.locale,
      t: (key: string, params?: Record<string, string | number>) => i18n.t(key, params),
      te: (key: string) => i18n.te(key),
      getLocaleMessage: (locale?: string) => i18n.catalogs[locale ?? i18n.locale.value] ?? {},
      setLocale: (locale: string) => i18n.setLocale(locale),
    },
  };
}

/** Vue injection key for reactive i18n contexts. */
export const ReactiveI18nInjectionKey: InjectionKey<ReactiveI18nContext> = Symbol.for("ai18n:reactive");

/** Provide a reactive i18n context to descendant components. */
export function provideReactiveI18n(i18n: ReactiveI18nContext): void {
  provide(ReactiveI18nInjectionKey, i18n);
}

function plainFromReactive(i18n: ReactiveI18nContext): I18nContext {
  return {
    get locale(): string {
      return i18n.locale.value;
    },
    catalogs: i18n.catalogs,
    fallbackLocale: i18n.fallbackLocale,
    t: (key: string, params?: Record<string, string | number>) => i18n.t(key, params),
    te: (key: string) => i18n.te(key),
    setLocale: (locale: string) => i18n.setLocale(locale),
    resolveLocale: (locale: string) => i18n.resolveLocale(locale),
    resolveKey: (key: string) => i18n.resolveKey(key),
    formatDate: (value: Date | number | string, options?: Intl.DateTimeFormatOptions) =>
      i18n.formatDate(value, options),
    formatNumber: (value: number, options?: Intl.NumberFormatOptions) => i18n.formatNumber(value, options),
    formatRelativeTime: (
      value: number,
      unit: Intl.RelativeTimeFormatUnit,
      options?: Intl.RelativeTimeFormatOptions,
    ) => i18n.formatRelativeTime(value, unit, options),
  };
}

/**
 * Configure a process-global fallback i18n context for standalone component
 * tests or trees that render without a parent provideI18n()/provideReactiveI18n()
 * call. Passing a reactive context also backs the plain context (live locale).
 */
export function setGlobalI18n(i18n: ReactiveI18nContext | I18nContext): void {
  if (typeof (i18n as I18nContext).locale === "string") {
    globalPlainI18n = i18n as I18nContext;
    globalReactiveI18n = null;
  } else {
    globalReactiveI18n = i18n as ReactiveI18nContext;
    globalPlainI18n = plainFromReactive(globalReactiveI18n);
  }
}

/** Clear the process-global fallback configured by setGlobalI18n(). */
export function clearGlobalI18n(): void {
  globalPlainI18n = null;
  globalReactiveI18n = null;
}

/** Vue plugin that can be passed to app.use(...). */
export interface I18nPlugin {
  install(app: import("vue").App): void;
}

/**
 * Create a Vue plugin that provides the i18n context to the whole app and sets
 * $t/$i18n on app.config.globalProperties.
 */
export function createI18nPlugin(i18n: ReactiveI18nContext | I18nContext): I18nPlugin {
  return {
    install(app: import("vue").App): void {
      const isPlain = typeof (i18n as I18nContext).locale === "string";
      const plain = isPlain ? (i18n as I18nContext) : plainFromReactive(i18n as ReactiveI18nContext);
      app.provide(I18nInjectionKey, plain);
      if (!isPlain) {
        app.provide(ReactiveI18nInjectionKey, i18n as ReactiveI18nContext);
      }
      const globalProperties = app.config?.globalProperties as Record<string, unknown> | undefined;
      if (globalProperties) {
        globalProperties.$t = (key: string, params?: Record<string, string | number>) => i18n.t(key, params);
        globalProperties.$i18n = i18n;
      }
    },
  };
}

function reactiveFromPlain(plain: I18nContext): ReactiveI18nContext {
  const locale = computed(() => plain.locale);
  return {
    locale,
    catalogs: plain.catalogs,
    fallbackLocale: plain.fallbackLocale,
    resolveLocale: (value: string) => plain.resolveLocale(value),
    resolveKey: (key: string) => plain.resolveKey(key),
    setLocale: (value: string) => plain.setLocale(value),
    te: (key: string) => plain.te(key),
    t: (key: string, params?: Record<string, string | number>) => plain.t(key, params),
    formatDate: (value, options) => plain.formatDate(value, options),
    formatNumber: (value, options) => plain.formatNumber(value, options),
    formatRelativeTime: (value, unit, options) => plain.formatRelativeTime(value, unit, options),
  };
}

/** Inject the nearest reactive i18n context; falls back to injected plain, then global, context. */
export function useReactiveI18n(): ReactiveI18nContext {
  const reactive = inject(ReactiveI18nInjectionKey, null);
  if (reactive) return reactive;
  const plainInjected = inject(I18nInjectionKey, null);
  if (plainInjected) return reactiveFromPlain(plainInjected);
  if (globalReactiveI18n) return globalReactiveI18n;
  return reactiveFromPlain(useI18n());
}

/** Render a translated message with named slots/components for {placeholder} parts. */
export const I18nT = defineComponent({
  name: "I18nT",
  props: {
    i18nKey: { type: String, default: "" },
    /** vue-i18n migration alias for i18nKey. */
    keypath: { type: String, default: "" },
    params: { type: Object as PropType<Record<string, string | number>>, default: () => ({}) },
    tag: { type: String, default: "span" },
  },
  setup(props, { slots }) {
    const injectedReactive = inject(ReactiveI18nInjectionKey, null);
    const injectedPlain = inject(I18nInjectionKey, null);
    const i18n = injectedReactive ?? (injectedPlain ? reactiveFromPlain(injectedPlain) : globalReactiveI18n ?? useI18n());
    return () => {
      const messageKey = props.i18nKey || props.keypath || "";
      const template = i18n.t(messageKey);
      const children: Array<VNode | string> = [];
      for (const part of template.split(/(\{[A-Za-z0-9_]+\})/g)) {
        if (!part) continue;
        const match = /^\{([A-Za-z0-9_]+)\}$/.exec(part);
        if (!match) {
          children.push(part);
          continue;
        }
        const name = match[1];
        const slot = slots[name];
        if (slot) {
          children.push(...slot());
        } else if (props.params[name] !== undefined) {
          children.push(String(props.params[name]));
        } else {
          children.push(part);
        }
      }
      return h(props.tag, null, children);
    };
  },
});
`

const angularRuntimePreamble = `/** Locale tag -> message tag -> translated text maps. */
export type LocaleCatalogs = Record<string, Record<string, string>>;

/** Injectable Angular i18n service backed by generated message constants. */
@Injectable({ providedIn: "root" })
export class I18nService {
  private locale = "en-US";
  private catalogs: LocaleCatalogs = {};
  private fallbackLocale = "en-US";

  /** Configure the active locale, catalogs and optional fallback locale (defaults to the primary locale). */
  configure(locale: string, catalogs: LocaleCatalogs, fallbackLocale = "en-US"): void {
    this.locale = locale;
    this.catalogs = catalogs;
    this.fallbackLocale = fallbackLocale || "en-US";
  }

  /** Translate a generated tag or key: active locale -> fallback locale -> key; interpolates {name} params. */
  t(key: string, params?: Record<string, string | number>): string {
    const value =
      this.catalogs[this.locale]?.[key] ??
      this.catalogs[this.fallbackLocale]?.[key] ??
      key;
    if (!params) return value;
    return value.replace(/\{([A-Za-z0-9_]+)\}/g, (_match, name: string) =>
      params[name] === undefined ? "{" + name + "}" : String(params[name]),
    );
  }
}
`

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
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "apple_strings", "apple-strings":
		return true
	}
	return false
}

// prepareAppleStringsFiles filters messages for an apple_strings target and
// renders every per-locale .strings file without writing them.
func (m *Manager) prepareAppleStringsFiles(doc Manifest, opts CodegenOptions) (map[string]string, error) {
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
