<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RotateCcw } from '@lucide/vue'
import type { WeightEntry } from '@/api/types'
import { useNewsStore } from '@/stores/news'
import { useProfileStore } from '@/stores/profile'
import { useToastStore } from '@/stores/toast'
import { formatDateTime } from '@/utils/date'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import ErrorState from '@/components/ui/ErrorState.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Switch from '@/components/ui/Switch.vue'
import WeightRow from '@/components/adaptation/WeightRow.vue'
import NewsTabs from '@/components/news/NewsTabs.vue'

const news = useNewsStore()
const profile = useProfileStore()
const toast = useToastStore()

const loading = ref(true)
const error = ref<string | null>(null)
const confirmReset = ref(false)
const resetting = ref(false)

const data = computed(() => news.inspector)
const groups = computed(() => {
  const w = data.value?.weights ?? []
  const by = (kind: WeightEntry['kind']) => w.filter((x) => x.kind === kind)
  return [
    { key: 'topic', title: 'Темы', items: by('topic') },
    { key: 'source', title: 'Источники', items: by('source') },
    { key: 'keyword', title: 'Ключевые слова', items: by('keyword') },
    { key: 'muted_source', title: 'Скрытые источники', items: by('muted_source') },
  ].filter((g) => g.items.length)
})

async function load() {
  loading.value = true
  error.value = null
  try {
    await news.loadInspector()
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить данные адаптации'
  } finally {
    loading.value = false
  }
}

async function setCohort(enabled: boolean) {
  try {
    await profile.setCohortEnabled(enabled)
    await news.loadInspector()
    toast.push(enabled ? 'Возрастная группа учитывается' : 'Возрастная группа не учитывается')
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось изменить настройку', undefined, 'danger')
  }
}

async function doReset() {
  resetting.value = true
  try {
    const ev = await news.resetAdaptation()
    toast.push('Адаптация сброшена', ev.summary)
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось сбросить адаптацию', undefined, 'danger')
  } finally {
    resetting.value = false
    confirmReset.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader title="Адаптация" subtitle="Лента учится на ваших реакциях. Здесь — всё, что она запомнила, и всё это можно отменить." />
    <div class="mt-8"><NewsTabs /></div>

    <div v-if="loading && !data" class="mt-8 space-y-6" aria-busy="true">
      <div class="tile skeleton !rounded-[32px] h-40" />
      <div class="tile skeleton !rounded-[32px] h-64" />
    </div>
    <ErrorState v-else-if="error && !data" class="mt-8" :message="error" @retry="load" />

    <div v-else-if="data" class="mt-8 space-y-6">
      <!-- Numbers -->
      <section class="tile grid grid-cols-3 divide-x divide-line px-2 py-8 text-center sm:px-6" aria-label="Сводка реакций">
        <div>
          <p class="text-[40px] leading-none font-bold tracking-[-0.04em] text-ink" data-testid="likes">{{ data.totalLikes }}</p>
          <p class="mt-2 text-[14px] text-ink-2">Интересно</p>
        </div>
        <div>
          <p class="text-[40px] leading-none font-bold tracking-[-0.04em] text-ink" data-testid="dislikes">{{ data.totalDislikes }}</p>
          <p class="mt-2 text-[14px] text-ink-2">Не интересно</p>
        </div>
        <div>
          <p class="text-[40px] leading-none font-bold tracking-[-0.04em] text-ink" data-testid="muted">{{ data.mutedCount }}</p>
          <p class="mt-2 text-[14px] text-ink-2">Скрыто источников</p>
        </div>
      </section>

      <!-- Rules -->
      <section v-if="data.rulesSummary.length" class="tile p-7 sm:p-10" aria-labelledby="rules-h">
        <h2 id="rules-h" class="text-[24px] font-bold tracking-tight text-ink">Как считается порядок</h2>
        <ol class="mt-5 space-y-3">
          <li v-for="(r, i) in data.rulesSummary" :key="i" class="flex gap-4 text-[16px] leading-relaxed text-ink-2">
            <span class="mt-0.5 flex h-6 w-6 flex-none items-center justify-center rounded-full bg-surface-2 text-[12px] font-bold text-ink">{{ i + 1 }}</span>
            <span>{{ r }}</span>
          </li>
        </ol>
      </section>

      <!-- Cohort -->
      <section class="tile flex items-center gap-6 p-7 sm:p-10" aria-labelledby="cohort-h">
        <div class="min-w-0 flex-1">
          <h2 id="cohort-h" class="text-[20px] font-bold tracking-tight text-ink">Возрастная группа</h2>
          <p class="mt-1.5 text-[15px] leading-relaxed text-ink-2">
            <template v-if="profile.data?.cohort">Ваша группа — «{{ profile.data.cohort.label }}». </template>
            Небольшая стартовая подсказка для ленты. Ваши собственные реакции всегда важнее.
          </p>
        </div>
        <Switch :model-value="data.useProfileCohort" label="Учитывать возрастную группу" @update:model-value="setCohort" />
      </section>

      <!-- Weights -->
      <section class="tile p-7 sm:p-10" aria-labelledby="weights-h">
        <h2 id="weights-h" class="text-[24px] font-bold tracking-tight text-ink">Что изменилось</h2>
        <p class="mt-1.5 text-[14px] text-ink-2">Метка — начальное значение, заливка — текущее.</p>
        <div v-if="groups.length" class="mt-4 space-y-8">
          <div v-for="g in groups" :key="g.key">
            <h3 class="eyebrow mt-4">{{ g.title }}</h3>
            <ul class="divide-y divide-line">
              <WeightRow v-for="w in g.items" :key="`${w.kind}:${w.target}`" :weight="w" />
            </ul>
          </div>
        </div>
        <p v-else class="mt-6 rounded-[22px] bg-surface-2 px-6 py-8 text-center text-[15px] leading-relaxed text-ink-2">
          Пока вы ничего не оценивали. Лента опирается только на интересы из профиля и свежесть статей.
        </p>
      </section>

      <!-- Events -->
      <section class="tile p-7 sm:p-10" aria-labelledby="events-h">
        <h2 id="events-h" class="text-[24px] font-bold tracking-tight text-ink">История изменений</h2>
        <TransitionGroup v-if="data.events.length" name="rise" tag="ol" class="relative mt-6 space-y-0" data-testid="events">
          <li v-for="e in data.events" :key="e.id" class="relative border-l-2 border-line pb-6 pl-6 last:pb-0">
            <span class="absolute top-1.5 -left-[7px] h-3 w-3 rounded-full bg-accent" />
            <p class="text-[13px] text-ink-3">{{ formatDateTime(e.createdAt) }}</p>
            <p class="mt-0.5 text-[16px] leading-snug font-medium text-ink">{{ e.summary }}</p>
          </li>
        </TransitionGroup>
        <p v-else class="mt-6 rounded-[22px] bg-surface-2 px-6 py-8 text-center text-[15px] text-ink-2">Изменений пока не было.</p>
      </section>

      <!-- Reset -->
      <section class="tile flex flex-col gap-5 p-7 sm:flex-row sm:items-center sm:justify-between sm:p-10">
        <div>
          <h2 class="text-[20px] font-bold tracking-tight text-ink">Начать с чистого листа</h2>
          <p class="mt-1.5 max-w-lg text-[15px] leading-relaxed text-ink-2">
            Сбросит все оценки, веса и скрытые источники. Профиль и привычки останутся.
          </p>
        </div>
        <button type="button" class="btn btn-danger flex-none" :disabled="!data.hasAdaptation && !data.events.length" @click="confirmReset = true">
          <RotateCcw :size="18" /> Сбросить адаптацию
        </button>
      </section>
    </div>

    <ConfirmDialog
      :open="confirmReset"
      title="Сбросить адаптацию?"
      message="Ранжирование вернётся к начальному: оценки, веса и скрытые источники будут очищены. Профиль и привычки не изменятся."
      confirm-label="Сбросить"
      danger
      :busy="resetting"
      @confirm="doReset"
      @cancel="confirmReset = false"
    />
  </div>
</template>
