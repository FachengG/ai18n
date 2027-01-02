// Object.fromEntries locale maps: pair arrays, new Map, nested values, templates.
const lang = navigator.language
const name = 'Alex'
const fromEntries = Object.fromEntries([['zh', '中文 fromEntries'], ['en', 'English fromEntries']]) // want: js_language_map, js_language_map
const fromEntriesMap = Object.fromEntries(new Map([['zh', '中文 fromEntries Map'], ['en', 'English fromEntries Map']])) // want: js_language_map, js_language_map
const fromEntriesNested = Object.fromEntries([['zh', { title: '中文 nested value' }], ['en', { title: 'English nested value' }]]) // want: js_language_map, js_language_map
const fromEntriesTemplate = Object.fromEntries([['zh', `你好 ${name}`], ['en', `Hello ${name}`]]) // want: js_language_map, js_language_map
const fromEntriesNestedTpl = Object.fromEntries([['zh', { title: `中文 ${name}` }], ['en', { title: `English ${name}` }]]) // want: js_language_map, js_language_map
const fromEntriesLookup = Object.fromEntries([['zh', '中文查找'], ['en', 'English lookup']])[lang] // want: js_language_map, js_language_map
const fromEntriesOptional = Object?.fromEntries([['zh', '中文可选调用'], ['en', 'English optional call']]) // want: js_language_map, js_language_map
const fromEntriesTrailing = Object.fromEntries([['zh', '中文 trailing',], ['en', 'English trailing',],]) // want: js_language_map, js_language_map
const role = getRole()
const nonLocale = Object.fromEntries([['a', 'Hello there'], ['b', 'Goodbye there']])
const css = Object.fromEntries([['zh', 'btn-primary'], ['en', 'btn-secondary']])
