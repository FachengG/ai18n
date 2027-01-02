// Locale-object existence checks (positive) and non-locale object negatives.
const lang = navigator.language
const labels = { zh: true, en: true }
const inOp = (lang in labels) ? 'In operator copy' : t('k') // want: js_language_ternary
const hasOwn = Object.hasOwn(labels, lang) ? 'HasOwn copy' : t('k') // want: js_language_ternary
const protoCall = Object.prototype.hasOwnProperty.call(labels, lang) ? 'HasOwnProperty call copy' : t('k') // want: js_language_ternary
const directCall = labels.hasOwnProperty(lang) ? 'Direct hasOwnProperty copy' : t('k') // want: js_language_ternary
const keysIncludes = Object.keys(labels).includes(lang) ? 'Keys includes copy' : t('k') // want: js_language_ternary
const keysSome = Object.keys(labels).some((k) => k === lang) ? 'Keys some copy' : t('k') // want: js_language_ternary
const truthy = labels[lang] ? 'Truthy map exists copy' : t('k') // want: js_language_ternary
const optionalBracket = labels?.[lang] ? 'Optional bracket copy' : t('k') // want: js_language_ternary
const other = { a: true, b: false }
const negBracket = other[lang] ? 'Non locale bool copy' : t('k')
const negKeys = Object.keys(other).includes(lang) ? 'Non locale keys copy' : t('k')
const negHasOwn = Object.hasOwn(other, lang) ? 'Non locale hasOwn copy' : t('k')
const negDirect = other.hasOwnProperty(lang) ? 'Non locale hasOwnProperty copy' : t('k')
const negIn = (lang in other) ? 'Non locale in copy' : t('k')
