import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '@/api/client'
import type { EntertainmentBundle } from '@/api/types'

export const useEntertainmentStore = defineStore('entertainment', () => {
  const bundle = ref<EntertainmentBundle | null>(null)
  const loading = ref(false)
  const drawingTarot = ref(false)
  const rollingDice = ref(false)
  const llmNote = ref<string>('')
  const llmLoading = ref(false)
  const error = ref<string | null>(null)

  async function load(date: string) {
    loading.value = true
    error.value = null
    llmNote.value = ''
    try {
      bundle.value = await api.getEntertainment(date)
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : 'Не удалось загрузить блок развлечений'
    } finally {
      loading.value = false
    }
  }

  async function drawTarot(date: string) {
    drawingTarot.value = true
    error.value = null
    try {
      const draw = await api.drawTarot(date)
      if (bundle.value && bundle.value.date === date) {
        bundle.value = {
          ...bundle.value,
          tarotDraws: [...bundle.value.tarotDraws, draw],
        }
      } else {
        await load(date)
      }
      return draw
    } finally {
      drawingTarot.value = false
    }
  }

  async function rollDice(date: string, sides: number, prompt: string) {
    rollingDice.value = true
    error.value = null
    try {
      const roll = await api.rollDice(date, sides, prompt)
      if (bundle.value && bundle.value.date === date) {
        bundle.value = {
          ...bundle.value,
          diceRolls: [roll, ...bundle.value.diceRolls],
        }
      } else {
        await load(date)
      }
      return roll
    } finally {
      rollingDice.value = false
    }
  }

  async function enhanceHoroscope(date: string, zodiacName: string) {
    if (!bundle.value?.horoscope) return
    llmLoading.value = true
    try {
      const res = await api.enhanceWithLLM({
        kind: 'horoscope',
        date,
        zodiac: zodiacName,
        baseText: `${bundle.value.horoscope.summary} ${bundle.value.horoscope.guidance}`,
      })
      llmNote.value = res.text
    } finally {
      llmLoading.value = false
    }
  }

  return {
    bundle,
    loading,
    drawingTarot,
    rollingDice,
    llmNote,
    llmLoading,
    error,
    load,
    drawTarot,
    rollDice,
    enhanceHoroscope,
  }
})
