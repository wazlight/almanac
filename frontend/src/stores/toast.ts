import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface ToastItem {
  id: number
  message: string
  detail?: string
  tone?: 'neutral' | 'ok' | 'warn' | 'danger'
}

export const useToastStore = defineStore('toast', () => {
  const items = ref<ToastItem[]>([])
  let nextId = 1

  function push(
    message: string,
    detail?: string,
    tone: ToastItem['tone'] = 'neutral',
    durationMs = 4200,
  ) {
    const id = nextId++
    items.value.push({ id, message, detail, tone })
    if (items.value.length > 3) {
      items.value.shift()
    }
    setTimeout(() => dismiss(id), durationMs)
  }

  function dismiss(id: number) {
    items.value = items.value.filter((t) => t.id !== id)
  }

  return { items, push, dismiss }
})
