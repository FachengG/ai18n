// Regex-based language conditions (positive) and non-language subjects (negative).
const lang = navigator.language
const test = /^zh/i.test(navigator.language) ? 'Regex test copy' : t('k') // want: js_language_ternary
const match = navigator.language.match(/^zh/i) ? 'Regex match copy' : t('k') // want: js_language_ternary
const alt = /^(zh|en)/i.test(String(navigator.language || '')) ? 'Regex alternation copy' : t('k') // want: js_language_ternary
const paren = (navigator.language || '').match(/^zh/i) ? 'Regex paren match copy' : t('k') // want: js_language_ternary
const neq = navigator.language.match(/^zh/i) !== null ? 'Regex not null copy' : t('k') // want: js_language_ternary
const eqTrue = /^zh/i.test(lang) === true ? 'Regex eq true copy' : t('k') // want: js_language_ternary
const exec = /^zh/i.exec(lang) ? 'Regex exec copy' : t('k') // want: js_language_ternary
const search = lang.search(/^zh/i) >= 0 ? 'Regex search copy' : t('k') // want: js_language_ternary
const and = /^zh/i.test(navigator.language) && ready ? 'Regex and copy' : t('k') // want: js_language_ternary
const wrapped = (/^zh/i).test(lang) ? 'Wrapped regex test copy' : t('k') // want: js_language_ternary
const rhs = /^zh/i.test(lang) && /^en?/i.test(other) ? 'RHS regex copy' : t('k') // want: js_language_ternary
const role = getRole()
const nonLang = /^zh/i.test(role) ? 'Non lang regex copy' : t('k')
