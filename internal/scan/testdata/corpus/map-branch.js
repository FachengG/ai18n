// Object literals inside language-condition ternary branches.
const lang = navigator.language
const name = 'Alex'
const field = getField()
const fieldMap = lang === 'zh' ? ({ name: '中文文案', email: '邮箱' }[field] || '') : t('k') // want: js_language_map, js_language_map
const directObject = lang === 'zh' ? { title: '分支对象标题', count: 2 } : t('k') // want: js_language_map
const technicalField = lang === 'zh' ? ({ title: '标题', ok: true }[field]) : t('k') // want: js_language_map
const templateField = lang === 'zh' ? ({ title: `中文 ${name}` }[field]) : t('k') // want: js_language_map
const computedField = lang === 'zh' ? ({ [field]: '键标题' }) : t('k') // want: js_language_map
const styleObject = lang === 'zh' ? { color: 'red', fontWeight: 'bold' } : t('k')
const callObject = lang === 'zh' ? foo({ method: 'POST', path: '/api/users', mode: 'cors' }) : t('k')
const nonLangBranch = isReady ? ({ name: '姓名' }[field]) : t('k')
