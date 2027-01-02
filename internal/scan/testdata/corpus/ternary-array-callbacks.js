// Locale array literals with some/every/find/findIndex callbacks.
const lang = navigator.language
const some = ['zh', 'en'].some((x) => lang.startsWith(x)) ? 'Some array copy' : t('k') // want: js_language_ternary
const someRev = ['zh', 'en'].some(x => x === lang) ? 'Some reversed copy' : t('k') // want: js_language_ternary
const someMulti = ['zh', 'en'].some((x, i) => lang.startsWith(x)) ? 'Some multi param copy' : t('k') // want: js_language_ternary
const someFn = ['zh', 'en'].some(function (x) { return lang.startsWith(x) }) ? 'Some function callback copy' : t('k') // want: js_language_ternary
const someLower = ['zh', 'en'].some(x => lang.startsWith(x.toLowerCase())) ? 'Some lower arg copy' : t('k') // want: js_language_ternary
const someExtra = ['zh', 'en'].some(x => lang.startsWith(x, 0)) ? 'Some extra arg copy' : t('k') // want: js_language_ternary
const someOpt = ['zh', 'en'].some?.(x => lang === x) ? 'Some optional call copy' : t('k') // want: js_language_ternary
const someParen = (['zh', 'en']).some(x => lang === x) ? 'Some paren array copy' : t('k') // want: js_language_ternary
const someString = ['zh', 'en'].some(x => lang === String(x)) ? 'Some String arg copy' : t('k') // want: js_language_ternary
const someNormRev = ['zh', 'en'].some(x => x.toLowerCase() === lang) ? 'Some normalized reversed copy' : t('k') // want: js_language_ternary
const every = ['zh', 'en'].every((x) => x !== lang) ? 'Every inequality copy' : t('k') // want: js_language_ternary
const everyEq = ['zh', 'en'].every(x => x === lang) ? 'Every equality copy' : t('k') // want: js_language_ternary
const find = ['zh', 'en'].find(x => lang === x) ? 'Find array copy' : t('k') // want: js_language_ternary
const findRev = ['zh', 'en'].find(x => x === lang) ? 'Find reversed copy' : t('k') // want: js_language_ternary
const findIndexGe = ['zh', 'en'].findIndex((x) => x === lang) >= 0 ? 'FindIndex ge copy' : t('k') // want: js_language_ternary
const findIndexNe = ['zh', 'en'].findIndex((x) => x === lang) !== -1 ? 'FindIndex neq copy' : t('k') // want: js_language_ternary
const findIndexEq = ['zh', 'en'].findIndex(x => x === lang) === -1 ? 'FindIndex eq copy' : t('k') // want: js_language_ternary
const findIndexRev1 = 0 <= ['zh', 'en'].findIndex(x => x === lang) ? 'FindIndex reversed le copy' : t('k') // want: js_language_ternary
const findIndexRev2 = -1 !== ['zh', 'en'].findIndex(x => x === lang) ? 'FindIndex reversed neq copy' : t('k') // want: js_language_ternary
const cbIdx = ['zh', 'en'].every(x => lang.toLowerCase().indexOf(x) >= 0) ? 'Callback indexOf copy' : t('k') // want: js_language_ternary
