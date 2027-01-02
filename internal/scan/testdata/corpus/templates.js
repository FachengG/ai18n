// Interpolated template branches, maps, and logical branches.
const lang = navigator.language
const name = 'Alex'
const count = 3
const total = 5
const value = 4
const value3 = 1
const a = { b: 2 }
const s = 'x'
const ternary = lang === 'zh' ? `中文 ${name}` : `Hello ${name}` // want: js_language_ternary, js_language_ternary
const oneBranch = lang === 'zh' ? `你好 ${name}` : t('k') // want: js_language_ternary
const mapValues = ({ zh: `你好 ${name}`, en: `Hello ${name}` })[lang] // want: js_language_map, js_language_map
const countItems = lang === 'zh' ? `${count} items` : t('k') // want: js_language_ternary
const multi = lang === 'zh' ? `${count} 次记录，共 ${total} 分钟` : t('k') // want: js_language_ternary
const branchTemplate = lang === 'zh' && `逻辑 ${name} 文案` // want: js_language_branch
const computedMap = { [lang]: `你好 ${name}` } // want: js_language_map
const escapedMix = lang === 'en' ? `K12 \${literal} and ${name} items` : t('k') // want: js_language_ternary
const escapedOnly = lang === 'en' ? `K11 total \${amount} items` : t('k') // want: js_language_ternary
const braceInterp = lang === 'en' ? `${s.replace('}', '')} items` : t('k') // want: js_language_ternary
const braceObject = lang === 'en' ? `K ${ {a: 1} } items` : t('k') // want: js_language_ternary
const duplicateExpr = lang === 'en' ? `${value3} y ${a.b} z ${value} w ${a.b} end` : t('k') // want: js_language_ternary
const complexOnly = lang === 'en' ? `${a.b} and ${a.b} end` : t('k') // want: js_language_ternary
const interpOnly = lang === 'en' ? `${name}` : t('k')
