// Derived and aliased language variables (positive) and non-language aliases (negative).
const lang = navigator.language
const lower = lang.toLowerCase()
const lowerEq = lower === 'zh' ? 'Lower eq copy' : t('k') // want: js_language_ternary
const lowerOr = (lower === 'zh' || lower === 'zh-cn') ? 'Lower or copy' : t('k') // want: js_language_ternary
const lowerStarts = lower.startsWith('zh') ? 'Lower starts copy' : t('k') // want: js_language_ternary
const l1 = lang.toLowerCase()
const l2 = l1
const alias = l2 === 'zh' ? 'Alias chain copy' : t('k') // want: js_language_ternary
const base = lang.split('-')[0]
const splitVar = base === 'zh' ? 'Split var copy' : t('k') // want: js_language_ternary
const short = lang.slice(0, 2)
const sliceVar = short === 'zh' ? 'Slice var copy' : t('k') // want: js_language_ternary
const navLower = navigator.language.toLowerCase()
const navLowerEq = navLower === 'zh' ? 'Navigator lower copy' : t('k') // want: js_language_ternary
const stored = localStorage.getItem('language')
const storedEq = stored === 'zh' ? 'Stored alias copy' : t('k') // want: js_language_ternary
const fooLower = 'Bar'.toLowerCase()
const nonLangAlias = fooLower === 'zh' ? 'Not lang alias copy' : t('k')
const theme = other.getItem('theme')
const nonLangTheme = theme === 'zh' ? 'Not stored lang copy' : t('k')
