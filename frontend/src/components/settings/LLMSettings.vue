<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useProfileStore } from '@/stores/profile'
import { useToastStore } from '@/stores/toast'
import Switch from '@/components/ui/Switch.vue'

const profile = useProfileStore()
const toast = useToastStore()

const cfg = computed(() => profile.llmConfig)
const enabled = ref(false)
const baseUrl = ref('')
const model = ref('')
const apiKey = ref('')
const busy = ref(false)

watch(
  cfg,
  (c) => {
    enabled.value = !!c?.configured
    baseUrl.value = c?.baseUrl ?? ''
    model.value = c?.model ?? ''
    apiKey.value = ''
  },
  { immediate: true },
)

const fromEnv = computed(() => cfg.value?.source === 'env')

async function save() {
  busy.value = true
  try {
    const key = apiKey.value.trim() || (cfg.value?.configured ? '__KEEP__' : '')
    await profile.saveLLM(baseUrl.value.trim(), model.value.trim(), key)
    toast.push('Настройки ИИ сохранены')
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось сохранить', undefined, 'danger')
  } finally {
    busy.value = false
  }
}

async function disable() {
  busy.value = true
  try {
    await profile.saveLLM(baseUrl.value.trim(), model.value.trim(), '')
    enabled.value = false
    toast.push('ИИ выключен', 'Ключ удалён из базы')
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось выключить', undefined, 'danger')
  } finally {
    busy.value = false
  }
}

function onSwitch(v: boolean) {
  if (!v && cfg.value?.configured && !fromEnv.value) disable()
  else enabled.value = v
}
</script>

<template>
  <section class="tile p-7 sm:p-10" aria-labelledby="ai-h">
    <div class="flex items-start gap-6">
      <div class="min-w-0 flex-1">
        <h2 id="ai-h" class="text-[24px] font-bold tracking-tight text-ink">ИИ-помощник</h2>
        <p class="mt-1.5 text-[15px] leading-relaxed text-ink-2">
          Необязательно и по умолчанию выключено. Без него всё работает полностью. С ключом появится кнопка «Углубить с ИИ» в гороскопе.
        </p>
      </div>
      <Switch :model-value="enabled" label="Включить ИИ-помощника" :disabled="fromEnv" @update:model-value="onSwitch" />
    </div>

    <p v-if="fromEnv" class="mt-5 rounded-[20px] bg-surface-2 px-5 py-4 text-[14px] leading-relaxed text-ink-2">
      Ключ задан через переменные окружения сервера ({{ cfg?.maskedKey }}). Изменить его можно только там.
    </p>

    <Transition name="fade">
      <form v-if="enabled && !fromEnv" class="mt-7 space-y-5" @submit.prevent="save">
        <div>
          <label for="llm-url" class="mb-2 block px-1 text-[14px] font-semibold text-ink">Адрес API</label>
          <input id="llm-url" v-model="baseUrl" class="field" placeholder="https://api.openai.com/v1" autocomplete="off" />
        </div>
        <div>
          <label for="llm-model" class="mb-2 block px-1 text-[14px] font-semibold text-ink">Модель</label>
          <input id="llm-model" v-model="model" class="field" placeholder="gpt-4o-mini" autocomplete="off" />
        </div>
        <div>
          <label for="llm-key" class="mb-2 block px-1 text-[14px] font-semibold text-ink">API-ключ</label>
          <input
            id="llm-key"
            v-model="apiKey"
            type="password"
            class="field"
            :placeholder="cfg?.configured ? `Сохранён: ${cfg.maskedKey}` : 'sk-…'"
            autocomplete="off"
          />
          <p class="mt-2 px-1 text-[13px] text-ink-3">Ключ хранится только в локальной базе и никогда не показывается целиком.</p>
        </div>
        <button type="submit" class="btn btn-primary" :disabled="busy || (!cfg?.configured && !apiKey.trim())">
          {{ busy ? 'Сохраняем…' : 'Сохранить' }}
        </button>
      </form>
    </Transition>
  </section>
</template>
