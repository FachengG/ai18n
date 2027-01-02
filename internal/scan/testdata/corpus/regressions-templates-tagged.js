const lang = navigator.language
const x = lang === 'zh' ? tag`中文 tagged` : t('k') // want: js_language_ternary
