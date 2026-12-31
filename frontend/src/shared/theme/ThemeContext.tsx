import { createContext, useContext, useEffect, useState, ReactNode } from 'react'
import { ThemeType, ResolvedThemeType, DEFAULT_THEME } from './types'

interface ThemeContextValue {
  /** 用户选择的主题（可能是 system） */
  theme: ThemeType
  /** 实际应用到页面的主题（system 解析为 light/dark） */
  resolvedTheme: ResolvedThemeType
  setTheme: (theme: ThemeType) => void
}

const ThemeContext = createContext<ThemeContextValue | undefined>(undefined)

const THEME_STORAGE_KEY = 'app-theme'
const THEME_IDS: ThemeType[] = ['system', 'dark', 'light', 'cream', 'mint', 'ocean']
const DARK_MEDIA_QUERY = '(prefers-color-scheme: dark)'

function resolveTheme(theme: ThemeType, systemDark: boolean): ResolvedThemeType {
  if (theme === 'system') return systemDark ? 'dark' : 'light'
  return theme
}

function readSystemDark(): boolean {
  try {
    return window.matchMedia(DARK_MEDIA_QUERY).matches
  } catch {
    return false
  }
}

interface ThemeProviderProps {
  children: ReactNode
  defaultTheme?: ThemeType
}

export function ThemeProvider({ children, defaultTheme = DEFAULT_THEME }: ThemeProviderProps) {
  const [theme, setThemeState] = useState<ThemeType>(() => {
    // 从 localStorage 读取保存的主题
    const saved = localStorage.getItem(THEME_STORAGE_KEY)
    if (saved && THEME_IDS.includes(saved as ThemeType)) {
      return saved as ThemeType
    }
    return defaultTheme
  })
  const [systemDark, setSystemDark] = useState<boolean>(readSystemDark)

  const setTheme = (newTheme: ThemeType) => {
    setThemeState(newTheme)
    localStorage.setItem(THEME_STORAGE_KEY, newTheme)
  }

  useEffect(() => {
    if (theme !== 'system') return
    let media: MediaQueryList
    try {
      media = window.matchMedia(DARK_MEDIA_QUERY)
    } catch {
      return
    }
    const update = (event: MediaQueryListEvent | MediaQueryList) => setSystemDark(event.matches)
    update(media)
    if (typeof media.addEventListener === 'function') {
      media.addEventListener('change', update)
      return () => media.removeEventListener('change', update)
    }
    // 兼容较老内核
    media.addListener(update)
    return () => media.removeListener(update)
  }, [theme])

  const resolvedTheme = resolveTheme(theme, systemDark)

  // 应用主题到 document
  useEffect(() => {
    document.documentElement.setAttribute('data-theme', resolvedTheme)
  }, [resolvedTheme])

  return (
    <ThemeContext.Provider value={{ theme, resolvedTheme, setTheme }}>
      {children}
    </ThemeContext.Provider>
  )
}

export function useTheme() {
  const context = useContext(ThemeContext)
  if (!context) {
    throw new Error('useTheme must be used within a ThemeProvider')
  }
  return context
}
