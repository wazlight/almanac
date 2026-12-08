import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useThemeStore = defineStore('theme', () => {
  const isDark = ref(false)

  function init() {
    try {
      const saved = localStorage.getItem('almanac_theme')
      if (saved === 'dark') {
        isDark.value = true
      } else if (saved === 'light') {
        isDark.value = false
      } else {
        isDark.value =
          typeof window !== 'undefined' &&
          window.matchMedia?.('(prefers-color-scheme: dark)').matches
      }
    } catch {
      isDark.value = false
    }
    applyClass()
  }

  function set(dark: boolean) {
    isDark.value = dark
    try {
      localStorage.setItem('almanac_theme', dark ? 'dark' : 'light')
    } catch {
      // ignore storage failure
    }
    applyClass()
  }

  function toggle() {
    isDark.value = !isDark.value
    try {
      localStorage.setItem('almanac_theme', isDark.value ? 'dark' : 'light')
    } catch {
      // ignore storage failure
    }
    applyClass()
  }

  function applyClass() {
    if (typeof document !== 'undefined') {
      document.documentElement.classList.toggle('dark', isDark.value)
    }
  }

  return { isDark, init, set, toggle }
})
