// Values that still warn (uppercase/slash copy) and suppressed technical values/keys.
const lang = navigator.language
const okValue = ({ zh: '确定', en: 'OK' })[lang] // want: js_language_map, js_language_map
const cancelValue = ({ zh: '取消', en: 'CANCEL' })[lang] // want: js_language_map, js_language_map
const slashCopy = ({ zh: '是/否', en: 'Yes/No' })[lang] // want: js_language_map, js_language_map
const naCopy = ({ zh: '不适用', en: 'N/A' })[lang] // want: js_language_map, js_language_map
const localeCodes = ({ zh: 'zh-CN', en: 'en-US' })[lang]
const classMap = ({ zh: 'btn-primary', en: 'bg-red' })[lang]
const timezoneMap = ({ zh: 'Asia/Shanghai', en: 'America/New_York' })[lang]
const currencyMap = ({ zh: 'CNY', en: 'USD' })[lang]
const directionMap = ({ zh: 'ltr', en: 'ltr' })[lang]
const cssTemplateMap = ({ zh: `btn-${size}`, en: `bg-red-${size}` })[lang]
const technicalKeys = ({ 'content-type': 'application/json', 'x-request-id': 'Request ID' })[header]
const methodKeys = ({ GET: 'ok', POST: 'created' })[method]
const httpValues = ({ zh: 'GET', en: 'POST' })[lang]
