// Locale-map lookalikes that must stay silent.
const lang = navigator.language
const role = getRole()
const singleLocale = ({ zh: '中文单键' })[lang]
const nonLocaleKeys = ({ name: 'Name copy', label: 'Label copy' })[lang]
const nonLocaleMap = { a: 'One', b: 'Two' }[lang]
const technicalMap = ({ 'content-type': 'application/json' })[header]
const mapGetRole = new Map([['zh', '中文 Map'], ['en', 'English Map']]).get(role)
const mapNoLookup = new Map([['zh', 'zh'], ['en', 'en']])
