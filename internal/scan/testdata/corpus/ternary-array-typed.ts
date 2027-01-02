// TypeScript locale arrays: as const assertions, typed callbacks, rest/destructured params.
const lang: string = navigator.language
const asConstIncludes = (['zh', 'en'] as const).includes(lang) ? 'TS as const copy' : t('k') // want: js_language_ternary
const asConstSome = (['zh', 'en'] as const).some(x => lang.startsWith(x)) ? 'TS as const some copy' : t('k') // want: js_language_ternary
const typedOne = ['zh', 'en'].every((x: string) => x !== lang) ? 'Typed callback copy' : t('k') // want: js_language_ternary
const typedTwo = ['zh', 'en'].every((x, i: number) => x !== lang) ? 'Typed second copy' : t('k') // want: js_language_ternary
const typedSome = ['zh', 'en'].some((x: string) => x === lang) ? 'Typed some copy' : t('k') // want: js_language_ternary
const restCb = ['zh', 'en'].every((...args: string[]) => args[0] !== lang) ? 'Rest callback copy' : t('k') // want: js_language_ternary
const destructuredCb = ['zh', 'en'].every(([x]) => x !== lang) ? 'Destructured callback copy' : t('k') // want: js_language_ternary
