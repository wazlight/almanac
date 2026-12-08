<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ArrowLeft, ArrowRight } from '@lucide/vue'
import type { ProfileUpdateInput, TopicInfo } from '@/api/types'
import { validateBirthDateClient } from '@/utils/date'
import Segmented from '@/components/ui/Segmented.vue'
import BirthDateField from './BirthDateField.vue'
import InterestPicker from './InterestPicker.vue'
import KeywordInput from './KeywordInput.vue'

const props = defineProps<{
  availableTopics: TopicInfo[]
  saving: boolean
  fieldErrors?: Record<string, string>
  error?: string | null
}>()
const emit = defineEmits<{ submit: [input: ProfileUpdateInput] }>()

const step = ref(0)
const direction = ref<'forward' | 'back'>('forward')
const form = reactive({
  displayName: '',
  birthDate: '',
  interests: [] as string[],
  customKeywords: [] as string[],
  preferredLang: 'all' as 'all' | 'ru' | 'en',
})

const steps = ['Вы', 'Интересы', 'Язык']
const dateValid = computed(() => validateBirthDateClient(form.birthDate) === null)
const canNext = computed(() => {
  if (step.value === 0) return dateValid.value
  if (step.value === 1) return form.interests.length > 0
  return true
})

function next() {
  if (!canNext.value) return
  direction.value = 'forward'
  step.value = Math.min(steps.length - 1, step.value + 1)
}
function back() {
  direction.value = 'back'
  step.value = Math.max(0, step.value - 1)
}

function onSubmit() {
  if (!dateValid.value) {
    step.value = 0
    return
  }
  if (step.value < steps.length - 1) {
    next()
    return
  }
  emit('submit', {
    displayName: form.displayName.trim(),
    birthDate: form.birthDate.trim(),
    interests: [...form.interests],
    customKeywords: [...form.customKeywords],
    preferredLang: form.preferredLang,
    useProfileCohort: true,
  })
}

const langOptions = [
  { value: 'all' as const, label: 'Все' },
  { value: 'ru' as const, label: 'Русский' },
  { value: 'en' as const, label: 'English' },
]
void props
</script>

<template>
  <main class="mx-auto flex min-h-screen w-full max-w-[640px] flex-col justify-center px-5 py-12 sm:px-8">
    <div class="mb-10 text-center">
      <p class="text-[15px] font-semibold tracking-wide text-accent">Almanac</p>
      <div class="mt-5 flex items-center justify-center gap-2" aria-hidden="true">
        <span
          v-for="(_, i) in steps"
          :key="i"
          class="h-1.5 rounded-full transition-all duration-700"
          :class="i <= step ? 'w-10 bg-accent' : 'w-6 bg-surface-3'"
          style="transition-timing-function: var(--ease-soft)"
        />
      </div>
    </div>

    <form class="tile relative overflow-hidden p-7 sm:p-11" novalidate @submit.prevent="onSubmit">
      <Transition :name="direction === 'forward' ? 'step-fwd' : 'step-back'" mode="out-in">
        <section v-if="step === 0" key="s0">
          <h1 class="text-[32px] leading-[1.1] font-bold tracking-[-0.03em] sm:text-[40px]">
            Давайте знакомиться
          </h1>
          <p class="mt-3 text-[17px] leading-relaxed text-ink-2">
            Дата рождения нужна, чтобы считать возраст и знак зодиака.
          </p>
          <div class="mt-9 space-y-6">
            <div>
              <label for="display-name" class="mb-2 block px-1 text-[14px] font-semibold text-ink">
                Как вас зовут <span class="font-normal text-ink-3">· необязательно</span>
              </label>
              <input id="display-name" v-model="form.displayName" type="text" class="field" maxlength="40" placeholder="Имя" autocomplete="given-name" />
            </div>
            <BirthDateField v-model="form.birthDate" :server-error="fieldErrors?.birthDate" />
          </div>
        </section>

        <section v-else-if="step === 1" key="s1">
          <h1 class="text-[32px] leading-[1.1] font-bold tracking-[-0.03em] sm:text-[40px]">
            Что вам интересно
          </h1>
          <p class="mt-3 text-[17px] leading-relaxed text-ink-2">
            Выберите хотя бы одну тему — с них начнётся лента новостей. Потом она подстроится под ваши реакции.
          </p>
          <div class="mt-8">
            <InterestPicker v-model="form.interests" :topics="availableTopics" />
            <p v-if="fieldErrors?.interests" class="mt-3 px-1 text-[14px] font-medium text-danger" role="alert">{{ fieldErrors.interests }}</p>
          </div>
          <div class="mt-9">
            <p class="mb-3 px-1 text-[14px] font-semibold text-ink">
              Свои слова <span class="font-normal text-ink-3">· необязательно</span>
            </p>
            <KeywordInput v-model="form.customKeywords" />
          </div>
        </section>

        <section v-else key="s2">
          <h1 class="text-[32px] leading-[1.1] font-bold tracking-[-0.03em] sm:text-[40px]">
            На каком языке читать
          </h1>
          <p class="mt-3 text-[17px] leading-relaxed text-ink-2">
            Источники есть на русском и английском. Это можно поменять в любой момент.
          </p>
          <div class="mt-9">
            <Segmented v-model="form.preferredLang" :options="langOptions" label="Язык новостей" />
          </div>
          <p v-if="error" class="mt-6 px-1 text-[14px] font-medium text-danger" role="alert">{{ error }}</p>
        </section>
      </Transition>

      <div class="mt-10 flex items-center justify-between gap-3">
        <button v-if="step > 0" type="button" class="btn btn-secondary" @click="back">
          <ArrowLeft :size="18" /> Назад
        </button>
        <span v-else />
        <button
          v-if="step < steps.length - 1"
          type="button"
          class="btn btn-primary min-w-[148px]"
          :disabled="!canNext"
          @click="next"
        >
          Далее <ArrowRight :size="18" />
        </button>
        <button v-else type="submit" class="btn btn-primary min-w-[148px]" :disabled="saving || !dateValid">
          {{ saving ? 'Сохраняем…' : 'Начать' }}
        </button>
      </div>
    </form>
  </main>
</template>

<style scoped>
.step-fwd-enter-active,
.step-back-enter-active {
  transition:
    opacity 0.6s var(--ease-soft),
    transform 0.7s var(--ease-soft);
}
.step-fwd-leave-active,
.step-back-leave-active {
  transition:
    opacity 0.2s var(--ease-out),
    transform 0.25s var(--ease-out);
}
.step-fwd-enter-from {
  opacity: 0;
  transform: translateX(32px);
}
.step-fwd-leave-to {
  opacity: 0;
  transform: translateX(-24px);
}
.step-back-enter-from {
  opacity: 0;
  transform: translateX(-32px);
}
.step-back-leave-to {
  opacity: 0;
  transform: translateX(24px);
}
</style>
