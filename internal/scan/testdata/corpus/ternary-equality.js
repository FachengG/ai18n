// Basic language-equality ternaries (positive cases).
const lang = navigator.language
const both = lang === 'zh' ? '中文文案' : 'English copy' // want: js_language_ternary, js_language_ternary
const onlyFallback = lang !== 'zh' ? t('k') : '中文 fallback' // want: js_language_ternary
const reversed = 'en' === lang ? t('k') : 'English reversed' // want: js_language_ternary
const reversedZh = 'ZH-CN' === lang ? '中文 upper' : t('k') // want: js_language_ternary
const loose = lang == 'en' ? 'Loose equality' : t('k') // want: js_language_ternary
const parenSubject = (lang) === 'en' ? 'Paren subject' : t('k') // want: js_language_ternary
const upperLocale = lang === 'EN' ? 'Upper locale' : t('k') // want: js_language_ternary
const regionLocale = lang === 'en-US' ? 'Region locale' : t('k') // want: js_language_ternary
const scriptLocale = lang === 'zh-Hans' ? 'Script locale' : t('k') // want: js_language_ternary
const noSpace = lang=="en"?"No space copy":t('k') // want: js_language_ternary
