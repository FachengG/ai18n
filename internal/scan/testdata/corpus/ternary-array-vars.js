// Locale arrays held in variables, plus non-locale array negatives.
const lang = navigator.language
const arr = ['zh', 'en']
const a = arr.includes(lang) ? 'Var includes copy' : t('k') // want: js_language_ternary
const b = arr.indexOf(lang) !== -1 ? 'Var indexOf copy' : t('k') // want: js_language_ternary
const c = arr.find((x) => x === lang) ? 'Var find copy' : t('k') // want: js_language_ternary
const d = arr.findIndex((x) => x === lang) >= 0 ? 'Var findIndex copy' : t('k') // want: js_language_ternary
const e = arr.every((x) => x !== lang) ? 'Var every copy' : t('k') // want: js_language_ternary
const f = arr.some((x) => x === lang) ? 'Var some copy' : t('k') // want: js_language_ternary
const g = arr.lastIndexOf(lang) >= 0 ? 'Var lastIndexOf copy' : t('k') // want: js_language_ternary
const nonLocale = ['a', 'b']
const neg1 = nonLocale.includes(lang) ? 'Non locale var copy' : t('k')
const neg2 = nonLocale.find((x) => x === lang) ? 'Non locale find copy' : t('k')
