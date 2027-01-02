// new Map locale maps activated by .get(lang) and wrapped/optional lookups.
const lang = navigator.language
const name = 'Alex'
const newMap = new Map([['zh', '中文 new Map'], ['en', 'English new Map']]); const picked = newMap.get(lang) // want: js_language_map, js_language_map
const inlineMap = new Map([['zh', '中文 inline map'], ['en', 'English inline map']]).get(lang) // want: js_language_map, js_language_map
const optMap = new Map([['zh', '中文 opt map'], ['en', 'English opt map']]); const a = optMap?.get(lang) // want: js_language_map, js_language_map
const optCallMap = new Map([['zh', '中文 opt call'], ['en', 'English opt call']]); const b = optCallMap.get?.(lang) // want: js_language_map, js_language_map
const stringMap = new Map([['zh', '中文 String'], ['en', 'English String']]); const c = stringMap.get(String(lang)) // want: js_language_map, js_language_map
const normMap = new Map([['zh', '中文 norm'], ['en', 'English norm']]); const d = normMap.get((lang || 'en').toLowerCase()) // want: js_language_map, js_language_map
const lowerMap = new Map([['zh', '中文 lower'], ['en', 'English lower']]); const e = lowerMap.get(lang.toLowerCase()) // want: js_language_map, js_language_map
const navMap = new Map([['zh', '中文 nav'], ['en', 'English nav']]); const f = navMap.get(navigator.language) // want: js_language_map, js_language_map
const templateMap = new Map([['zh', `你好 ${name}`], ['en', `Hello ${name}`]]).get(lang) // want: js_language_map, js_language_map
const localeKeyMap = new Map([['zh-CN', '中文 locale map'], ['en-US', 'English locale map']]).get(lang) // want: js_language_map, js_language_map
const role = getRole()
const nonLangLookup = new Map([['zh', '中文 silent'], ['en', 'English silent']]).get(role)
const nonLocaleMap = new Map([['a', 'Alice'], ['b', 'Bob']]).get(lang)
const cssMap = new Map([['zh', 'btn-primary'], ['en', 'btn-secondary']]).get(lang)
const noLookup = new Map([['zh', 'zh'], ['en', 'en']])
