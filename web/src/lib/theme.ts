import { useSyncExternalStore } from 'react'

const media = () => window.matchMedia('(prefers-color-scheme: dark)')

/** Follows the Mac's appearance, and marks <html> for the dark styles. */
export function initializeTheme() {
  const apply = () => document.documentElement.classList.toggle('dark', media().matches)
  apply()
  media().addEventListener('change', apply)
  return () => media().removeEventListener('change', apply)
}

const subscribe = (fn: () => void) => {
  media().addEventListener('change', fn)
  return () => media().removeEventListener('change', fn)
}

export function useTheme(): 'light' | 'dark' {
  return useSyncExternalStore(subscribe, () => (media().matches ? 'dark' : 'light'), () => 'light')
}
