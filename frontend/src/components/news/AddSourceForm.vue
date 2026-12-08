<script setup lang="ts">
import { reactive, ref } from 'vue'
import { Plus } from '@lucide/vue'
import { ApiError } from '@/api/client'
import type { TopicInfo } from '@/api/types'
import Segmented from '@/components/ui/Segmented.vue'

const props = defineProps<{ topics: TopicInfo[]; submit: (name: string, url: string, lang: 'ru' | 'en', topic: string) => Promise<unknown> }>()

const open = ref(false)
const busy = ref(false)
const error = ref('')
const fields = ref<Record<string, string>>({})
const form = reactive({ name: '', url: '', lang: 'ru' as 'ru' | 'en', topic: props.topics[0]?.slug ?? 'tech' })
const langOptions = [
  { value: 'ru' as const, label: 'Русский' },
  { value: 'en' as const, label: 'English' },
]

async function onSubmit() {
  error.value = ''
  fields.value = {}
  if (!form.url.trim()) {
    fields.value = { url: 'Укажите адрес RSS-ленты' }
    return
  }
  busy.value = true
  try {
    await props.submit(form.name.trim() || form.url.trim(), form.url.trim(), form.lang, form.topic)
    form.name = ''
    form.url = ''
    open.value = false
  } catch (e: unknown) {
    if (e instanceof ApiError) {
      error.value = e.message
      fields.value = e.fields ?? {}
    } else {
      error.value = 'Не удалось добавить источник'
    }
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div>
    <Transition name="fade" mode="out-in">
      <button v-if="!open" key="b" type="button" class="btn btn-secondary w-full sm:w-auto" @click="open = true">
        <Plus :size="18" /> Добавить свой RSS
      </button>
      <form v-else key="f" class="tile space-y-5 p-6 sm:p-9" novalidate @submit.prevent="onSubmit">
        <h3 class="text-[22px] font-bold tracking-tight text-ink">Новый источник</h3>
        <div>
          <label for="src-url" class="mb-2 block px-1 text-[14px] font-semibold text-ink">Адрес ленты</label>
          <input id="src-url" v-model="form.url" type="url" class="field" placeholder="https://example.com/feed.xml" :aria-invalid="fields.url ? 'true' : 'false'" />
          <p v-if="fields.url" class="mt-2 px-2 text-[14px] font-medium text-danger" role="alert">{{ fields.url }}</p>
        </div>
        <div>
          <label for="src-name" class="mb-2 block px-1 text-[14px] font-semibold text-ink">Название <span class="font-normal text-ink-3">· необязательно</span></label>
          <input id="src-name" v-model="form.name" class="field" maxlength="60" placeholder="Мой источник" />
        </div>
        <div class="grid gap-5 sm:grid-cols-2">
          <div>
            <p class="mb-2 px-1 text-[14px] font-semibold text-ink">Язык</p>
            <Segmented v-model="form.lang" :options="langOptions" label="Язык источника" />
          </div>
          <div>
            <label for="src-topic" class="mb-2 block px-1 text-[14px] font-semibold text-ink">Тема</label>
            <select id="src-topic" v-model="form.topic" class="field">
              <option v-for="t in topics" :key="t.slug" :value="t.slug">{{ t.label }}</option>
            </select>
          </div>
        </div>
        <p v-if="error" class="px-1 text-[14px] font-medium text-danger" role="alert">{{ error }}</p>
        <div class="flex gap-3">
          <button type="submit" class="btn btn-primary flex-1 sm:flex-none" :disabled="busy">{{ busy ? 'Проверяем…' : 'Добавить' }}</button>
          <button type="button" class="btn btn-secondary" @click="open = false">Отмена</button>
        </div>
      </form>
    </Transition>
  </div>
</template>
