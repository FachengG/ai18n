const lang = navigator.language
let late
late = new Map([['zh', '中文 late map'], ['en', 'English late map']]) // want: js_language_map, js_language_map
const got = late.get(lang)
let lateSet
lateSet = new Set(['zh', 'en'])
const hasLang = lateSet.has(lang) ? '中文 late set' : 'English late set' // want: js_language_ternary, js_language_ternary
let reassigned = new Map([['zh', '中文 initial'], ['en', 'English initial']]) // want: js_language_map, js_language_map
reassigned = new Map([['zh', '中文 second'], ['en', 'English second']]) // want: js_language_map, js_language_map
const gotRe = reassigned.get(lang)
