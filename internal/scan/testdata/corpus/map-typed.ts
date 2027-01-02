// TypeScript assertions on locale maps and computed keys.
const lang: string = navigator.language
const field = 'title'
const branchAsConst = lang === 'zh' ? { title: '分支标题' as const, count: 1 }[field] : t('k') // want: js_language_map
const asConstFromEntries = Object.fromEntries([['zh', '中文 as const'], ['en', 'English as const']] as const) // want: js_language_map, js_language_map
const computedAssert = { [lang as string]: 'Computed assertion copy' } // want: js_language_map
const computedNonNull = { [lang!]: 'Computed nonnull copy' } // want: js_language_map
const computedUnion = { [lang.toLowerCase() as 'zh' | 'en']: 'Computed union copy' } // want: js_language_map
