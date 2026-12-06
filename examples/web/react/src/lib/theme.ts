import { useCallback, useSyncExternalStore } from 'react'

const listeners = new Set<() => void>()

function isDark() {
  return document.documentElement.classList.contains('dark')
}

export function useTheme(): { dark: boolean; toggle: () => void } {
  const dark = useSyncExternalStore(
    (l) => {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    isDark,
  )
  const toggle = useCallback(() => {
    const next = !isDark()
    document.documentElement.classList.toggle('dark', next)
    localStorage.setItem('urlq.theme', next ? 'dark' : 'light')
    listeners.forEach((l) => l())
  }, [])
  return { dark, toggle }
}
