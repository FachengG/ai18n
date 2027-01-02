const lang = navigator.language
const pos = Object.fromEntries(Object.entries({ zh: '中文条目', en: 'English entry' }))[lang] // want: js_language_map, js_language_map
const neg = Object.fromEntries(Object.entries({ firstName: 'John', lastName: 'Smith' }))
const neg2 = Object.fromEntries(Object.entries({ label: 'Hello there', placeholder: 'Type here' }))
const comp = Object.fromEntries(Object.entries({ [lang]: 'Computed entry' })) // want: js_language_map
