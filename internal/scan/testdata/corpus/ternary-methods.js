// Language-subject method, normalization, and slicing conditions (positive cases).
const lang = navigator.language
const starts = lang.startsWith('zh') ? 'Starts copy' : t('k') // want: js_language_ternary
const ends = lang.endsWith('zh') ? 'Ends copy' : t('k') // want: js_language_ternary
const includes = lang.includes('en') ? 'Includes copy' : t('k') // want: js_language_ternary
const optStarts = lang.startsWith?.('zh') ? 'Optional startsWith copy' : t('k') // want: js_language_ternary
const optLower = lang?.toLowerCase?.() === 'zh' ? 'Optional lower call copy' : t('k') // want: js_language_ternary
const reversedOpt = 'zh' === lang?.toLowerCase?.() ? 'Reversed optional call copy' : t('k') // want: js_language_ternary
const lowerChain = lang?.toLowerCase() === 'en' ? 'Lower chain copy' : t('k') // want: js_language_ternary
const upperChain = lang.toUpperCase() === 'EN' ? 'Upper chain copy' : t('k') // want: js_language_ternary
const trimmed = lang.trim().toLowerCase() === 'en' ? 'Trim lower copy' : t('k') // want: js_language_ternary
const lowerTrim = lang.toLowerCase().trim() === 'en' ? 'Lower trim copy' : t('k') // want: js_language_ternary
const localeLower = (lang || 'en').toLocaleLowerCase() === 'zh' ? 'Locale lower copy' : t('k') // want: js_language_ternary
const localeUpper = (lang || 'en').toLocaleUpperCase() === 'ZH' ? 'Locale upper copy' : t('k') // want: js_language_ternary
const parenLower = ((lang).toLowerCase() === 'en') ? 'Paren lower copy' : t('k') // want: js_language_ternary
const sliceLang = lang.slice(0, 2) === 'zh' ? 'Slice prefix copy' : t('k') // want: js_language_ternary
const substrLang = lang.substring(0, 2) === 'zh' ? 'Substring prefix copy' : t('k') // want: js_language_ternary
const splitLang = lang.split('-')[0] === 'zh' ? 'Split prefix copy' : t('k') // want: js_language_ternary
const wrapped = String(navigator.language || '').toLowerCase().startsWith('zh') ? 'Wrapped String copy' : t('k') // want: js_language_ternary
const defaultLower = (lang || 'en').toLowerCase() === 'zh' ? 'Default lowercase compare copy' : t('k') // want: js_language_ternary
const getterLower = getLang()?.toLowerCase() === 'en' ? 'Getter lower copy' : t('k') // want: js_language_ternary
const strIdx = lang.indexOf('zh') >= 0 ? 'String index copy' : t('k') // want: js_language_ternary
const idxFrom = lang.indexOf('zh', 0) >= 0 ? 'Index from copy' : t('k') // want: js_language_ternary
