const lang = navigator.language
const cond = getCond()
const b = (cond ? true : lang === 'zh') ? '中文condtern2' : t('k') // want: js_language_ternary
