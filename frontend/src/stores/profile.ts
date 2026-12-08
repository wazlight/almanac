import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '@/api/client'
import type { LLMConfig, Profile, ProfileUpdateInput } from '@/api/types'

export const useProfileStore = defineStore('profile', () => {
  const data = ref<Profile | null>(null)
  const llmConfig = ref<LLMConfig | null>(null)
  const loading = ref(false)
  const saving = ref(false)
  const error = ref<string | null>(null)

  async function load() {
    loading.value = true
    error.value = null
    try {
      const [prof, llm] = await Promise.all([
        api.getProfile(),
        api.getLLMConfig(),
      ])
      data.value = prof
      llmConfig.value = llm
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : 'Не удалось загрузить профиль'
    } finally {
      loading.value = false
    }
  }

  async function save(input: ProfileUpdateInput) {
    saving.value = true
    error.value = null
    try {
      data.value = await api.saveProfile(input)
      return data.value
    } finally {
      saving.value = false
    }
  }

  async function setCohortEnabled(enabled: boolean) {
    data.value = await api.setCohortEnabled(enabled)
  }

  async function saveLLM(baseUrl: string, model: string, apiKey: string) {
    llmConfig.value = await api.saveLLMConfig(baseUrl, model, apiKey)
    return llmConfig.value
  }

  async function resetAll() {
    await api.resetAll()
    await load()
  }

  return {
    data,
    llmConfig,
    loading,
    saving,
    error,
    load,
    save,
    setCohortEnabled,
    saveLLM,
    resetAll,
  }
})
