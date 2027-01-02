// Language subjects: navigator, Intl, document, localStorage, getters, parameters.
const lang = navigator.language
const navLangs = navigator.languages?.[0]?.startsWith('zh') ? 'Navigator languages copy' : t('k') // want: js_language_ternary
const navIncludes = navigator.languages.includes('zh') ? 'Navigator languages includes copy' : t('k') // want: js_language_ternary
const navSome = navigator.languages.some((l) => l.startsWith('zh')) ? 'Navigator languages some copy' : t('k') // want: js_language_ternary
const intl = Intl.DateTimeFormat().resolvedOptions().locale.startsWith('zh') ? 'Intl locale copy' : t('k') // want: js_language_ternary
const intlOpt = Intl.DateTimeFormat().resolvedOptions().locale?.startsWith?.('zh') ? 'Optional intl call copy' : t('k') // want: js_language_ternary
const docLang = document.documentElement.lang === 'zh' ? 'Document lang copy' : t('k') // want: js_language_ternary
const getter = getLanguage() === 'zh' ? 'Getter equality copy' : t('k') // want: js_language_ternary
const storedFallback = (localStorage.getItem('language') || lang) === 'zh' ? 'Stored fallback copy' : t('k') // want: js_language_ternary
const stored = localStorage.getItem('language')
const storedVar = stored === 'zh' ? 'Stored var copy' : t('k') // want: js_language_ternary
function byLocale(locale) { return locale === 'zh' ? 'Param copy' : 'English param' } // want: js_language_ternary, js_language_ternary
function byParam(l) { return l === 'zh' ? 'Short param copy' : 'English short param' } // want: js_language_ternary, js_language_ternary
