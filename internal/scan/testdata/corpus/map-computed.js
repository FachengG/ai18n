// Computed-key locale maps (positive) and non-language computed keys (negative).
const lang = navigator.language
const name = 'Alex'
const computed = { [lang]: 'Computed key copy' } // want: js_language_map
const wrapped = { [(lang || 'en').toLowerCase()]: 'Computed wrapped copy' } // want: js_language_map
const navlang = { [navigator.language || 'en']: 'Computed navlang fallback copy' } // want: js_language_map
const templateKey = { [`${lang}`]: 'Computed template subject copy' } // want: js_language_map
const templateValue = { [lang]: `你好 ${name}` } // want: js_language_map
const mixed = { [lang]: 'Computed mixed copy', role: 'admin' } // want: js_language_map
const role = getRole()
const nonLang = { [role]: 'Not computed lang copy' }
