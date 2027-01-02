// Locale array literals with includes/indexOf/lastIndexOf and their negatives.
const lang = navigator.language
const includes = ['en', 'zh'].includes(lang) ? 'Array includes copy' : t('k') // want: js_language_ternary
const includesLower = ['zh', 'en'].includes(lang.toLowerCase()) ? 'Includes lowercase copy' : t('k') // want: js_language_ternary
const includesParen = ['zh-CN', 'zh-Hans', 'zh'].includes((lang || '').toLowerCase()) ? 'Lowercased includes copy' : t('k') // want: js_language_ternary
const includesFrom = ['zh', 'en'].includes(lang, 0) ? 'Includes fromIndex copy' : t('k') // want: js_language_ternary
const indexGe = ['zh', 'en'].indexOf(lang) >= 0 ? 'IndexOf ge copy' : t('k') // want: js_language_ternary
const indexNe = ['zh', 'en'].indexOf(lang) !== -1 ? 'IndexOf neq copy' : t('k') // want: js_language_ternary
const indexGt = ['zh', 'en'].indexOf(lang) > -1 ? 'IndexOf gt copy' : t('k') // want: js_language_ternary
const indexEq = ['zh', 'en'].indexOf(lang) === -1 ? 'IndexOf eq copy' : t('k') // want: js_language_ternary
const indexRevGe = 0 <= ['zh', 'en'].indexOf(lang) ? 'IndexOf reversed copy' : t('k') // want: js_language_ternary
const indexRevNe = -1 !== ['zh', 'en'].indexOf(lang) ? 'IndexOf reversed neq copy' : t('k') // want: js_language_ternary
const indexParen = (['zh', 'en'].indexOf(lang)) >= 0 ? 'IndexOf paren copy' : t('k') // want: js_language_ternary
const indexFrom = ['zh', 'en'].indexOf(lang, 0) >= 0 ? 'Index fromIndex copy' : t('k') // want: js_language_ternary
const lastIndex = ['zh', 'en'].lastIndexOf(lang) !== -1 ? 'LastIndexOf copy' : t('k') // want: js_language_ternary
const lastFrom = ['zh', 'en'].lastIndexOf(lang, 1) !== -1 ? 'LastIndex fromIndex copy' : t('k') // want: js_language_ternary
const role = getRole()
const nonLangIndex = ['zh', 'en'].indexOf(role) >= 0 ? 'Non lang index copy' : t('k')
const nonLangIncludes = ['zh', 'en'].includes(role) ? 'Non lang includes copy' : t('k')
const nonLocale = ['a', 'b'].includes(lang) ? 'Non locale array copy' : t('k')
const nonLocaleIndex = ['read', 'write'].indexOf(lang) >= 0 ? 'Non locale index copy' : t('k')
