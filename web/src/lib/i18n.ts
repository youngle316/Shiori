import { isMyGo, locale } from 'mygo-runtime'

/** Whether the app shows Chinese: it follows the language of the Mac, as the menu does. */
export const zh = (() => {
  try {
    return (isMyGo() ? locale() : navigator.language).toLowerCase().startsWith('zh')
  } catch {
    return navigator.language.toLowerCase().startsWith('zh')
  }
})()

/** The Chinese or the English text. */
export const tr = (cn: string, en: string) => (zh ? cn : en)
