<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ApiError } from '@/api/client'
import { useCalendarStore } from '@/stores/calendar'
import { useEntertainmentStore } from '@/stores/entertainment'
import { useNewsStore } from '@/stores/news'
import { useProfileStore } from '@/stores/profile'
import { useThemeStore } from '@/stores/theme'
import { useToastStore } from '@/stores/toast'
import { pluralizeYears, validateBirthDateClient } from '@/utils/date'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Segmented from '@/components/ui/Segmented.vue'
import BirthDateField from '@/components/settings/BirthDateField.vue'
import InterestPicker from '@/components/settings/InterestPicker.vue'
import KeywordInput from '@/components/settings/KeywordInput.vue'
import LLMSettings from '@/components/settings/LLMSettings.vue'

const router = useRouter()
const profile = useProfileStore()
const theme = useThemeStore()
const toast = useToastStore()
const calendar = useCalendarStore()
const news = useNewsStore()
const ent = useEntertainmentStore()

const p = computed(() => profile.data!)
const form = reactive({
  displayName: '',
  birthDate: '',
  interests: [] as string[],
  customKeywords: [] as string[],
  preferredLang: 'all' as 'all' | 'ru' | 'en',
})
const fieldErrors = ref<Record<string, string>>({})
const submitted = ref(false)

function syncFromProfile() {
  form.displayName = p.value.displayName
  form.birthDate = p.value.birthDate
  form.interests = [...p.value.interests]
  form.customKeywords = [...p.value.customKeywords]
  form.preferredLang = p.value.preferredLang
}
watch(() => profile.data, syncFromProfile, { immediate: true })

const dirty = computed(
  () =>
    form.displayName !== p.value.displayName ||
    form.birthDate !== p.value.birthDate ||
    form.preferredLang !== p.value.preferredLang ||
    form.interests.join() !== p.value.interests.join() ||
    form.customKeywords.join() !== p.value.customKeywords.join(),
)
const valid = computed(() => validateBirthDateClient(form.birthDate) === null && form.interests.length > 0)

const langOptions = [
  { value: 'all' as const, label: 'Все' },
  { value: 'ru' as const, label: 'Русский' },
  { value: 'en' as const, label: 'English' },
]
const themeOptions = [
  { value: 'light', label: 'Светлая' },
  { value: 'dark', label: 'Тёмная' },
]
const themeValue = computed(() => (theme.isDark ? 'dark' : 'light'))

async function save() {
  submitted.value = true
  fieldErrors.value = {}
  if (!valid.value) return
  try {
    const prevBirth = p.value.birthDate
    await profile.save({
      displayName: form.displayName.trim(),
      birthDate: form.birthDate,
      interests: form.interests,
      customKeywords: form.customKeywords,
      preferredLang: form.preferredLang,
    })
    news.langFilter = form.preferredLang
    if (prevBirth !== form.birthDate) await ent.load(calendar.selectedDate).catch(() => undefined)
    submitted.value = false
    toast.push('Профиль сохранён')
  } catch (e: unknown) {
    if (e instanceof ApiError) {
      fieldErrors.value = e.fields ?? {}
      toast.push(e.message, undefined, 'danger')
    } else {
      toast.push('Не удалось сохранить профиль', undefined, 'danger')
    }
  }
}

const confirmReset = ref(false)
const resetting = ref(false)
async function doReset() {
  resetting.value = true
  try {
    await profile.resetAll()
    router.push('/')
    news.articles = []
    news.inspector = null
    calendar.habitsSummary = null
    calendar.overview = {}
    ent.bundle = null
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось удалить данные', undefined, 'danger')
  } finally {
    resetting.value = false
    confirmReset.value = false
  }
}
</script>

<template>
  <div>
    <PageHeader title="Профиль" subtitle="Всё, что Almanac знает о вас. Данные остаются на этом устройстве." />

    <section v-if="p.zodiac" class="tile mt-10 flex items-center gap-6 p-7 sm:p-10" aria-label="О вас">
      <span class="flex h-[72px] w-[72px] flex-none items-center justify-center rounded-full bg-surface-2 text-[38px] text-ink">{{ p.zodiac.symbol }}</span>
      <div class="min-w-0">
        <p class="truncate text-[26px] font-bold tracking-tight text-ink">{{ p.displayName || 'Без имени' }}</p>
        <p class="mt-1 text-[16px] text-ink-2">{{ p.zodiac.name }} · {{ pluralizeYears(p.age) }}</p>
      </div>
    </section>

    <form class="mt-6 space-y-6" novalidate @submit.prevent="save">
      <section class="tile space-y-6 p-7 sm:p-10" aria-labelledby="about-h">
        <h2 id="about-h" class="text-[24px] font-bold tracking-tight text-ink">О вас</h2>
        <div>
          <label for="pf-name" class="mb-2 block px-1 text-[14px] font-semibold text-ink">Имя</label>
          <input id="pf-name" v-model="form.displayName" class="field" maxlength="40" placeholder="Как к вам обращаться" />
        </div>
        <BirthDateField v-model="form.birthDate" :server-error="fieldErrors.birthDate" :force-validate="submitted" />
      </section>

      <section class="tile p-7 sm:p-10" aria-labelledby="int-h">
        <h2 id="int-h" class="text-[24px] font-bold tracking-tight text-ink">Интересы</h2>
        <p class="mt-1.5 mb-6 text-[15px] text-ink-2">С них начинается лента новостей. Нужна хотя бы одна тема.</p>
        <InterestPicker v-model="form.interests" :topics="p.availableTopics" />
        <p v-if="fieldErrors.interests || (submitted && !form.interests.length)" class="mt-3 px-1 text-[14px] font-medium text-danger" role="alert">
          {{ fieldErrors.interests || 'Выберите хотя бы один интерес' }}
        </p>
        <h3 class="mt-9 mb-3 px-1 text-[14px] font-semibold text-ink">Свои ключевые слова <span class="font-normal text-ink-3">· необязательно</span></h3>
        <KeywordInput v-model="form.customKeywords" />
      </section>

      <section class="tile p-7 sm:p-10" aria-labelledby="lang-h">
        <h2 id="lang-h" class="text-[24px] font-bold tracking-tight text-ink">Язык новостей</h2>
        <div class="mt-6 max-w-md"><Segmented v-model="form.preferredLang" :options="langOptions" label="Язык новостей" /></div>
      </section>

      <Transition name="fade">
        <div v-if="dirty" class="flex flex-col gap-3 sm:flex-row">
          <button type="submit" class="btn btn-primary sm:min-w-[200px]" :disabled="profile.saving">{{ profile.saving ? 'Сохраняем…' : 'Сохранить изменения' }}</button>
          <button type="button" class="btn btn-secondary" @click="syncFromProfile">Отменить</button>
        </div>
      </Transition>
    </form>

    <div class="mt-6 space-y-6">
      <section class="tile p-7 sm:p-10" aria-labelledby="theme-h">
        <h2 id="theme-h" class="text-[24px] font-bold tracking-tight text-ink">Оформление</h2>
        <div class="mt-6 max-w-md">
          <Segmented :model-value="themeValue" :options="themeOptions" label="Тема оформления" @update:model-value="theme.set($event === 'dark')" />
        </div>
      </section>

      <LLMSettings />

      <section class="tile flex flex-col gap-5 p-7 sm:flex-row sm:items-center sm:justify-between sm:p-10" aria-labelledby="reset-h">
        <div>
          <h2 id="reset-h" class="text-[20px] font-bold tracking-tight text-ink">Удалить все данные</h2>
          <p class="mt-1.5 max-w-lg text-[15px] leading-relaxed text-ink-2">Профиль, привычки, отметки, вытянутые карты, броски и обучение ленты будут стёрты. Это нельзя отменить.</p>
        </div>
        <button type="button" class="btn btn-danger flex-none" @click="confirmReset = true">Удалить всё</button>
      </section>
    </div>

    <ConfirmDialog
      :open="confirmReset"
      title="Удалить все данные?"
      message="Приложение вернётся к первому запуску. Восстановить данные будет невозможно."
      confirm-label="Удалить всё"
      danger
      :busy="resetting"
      @confirm="doReset"
      @cancel="confirmReset = false"
    />
  </div>
</template>
