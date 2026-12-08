<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useCalendarStore } from '@/stores/calendar'
import { formatFullDate, pluralize } from '@/utils/date'
import PageHeader from '@/components/ui/PageHeader.vue'
import ProgressRing from '@/components/ui/ProgressRing.vue'
import ErrorState from '@/components/ui/ErrorState.vue'
import DateStepper from '@/components/ui/DateStepper.vue'
import MonthGrid from '@/components/calendar/MonthGrid.vue'
import HabitList from '@/components/habits/HabitList.vue'

const calendar = useCalendarStore()
const error = ref<string | null>(null)
const panel = ref<HTMLElement | null>(null)

const summary = computed(() => calendar.habitsSummary)

async function load() {
  error.value = null
  try {
    await Promise.all([calendar.loadOverview(), calendar.loadHabits()])
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить календарь'
  }
}

function onPick() {
  if (window.matchMedia?.('(max-width: 1023px)').matches) {
    panel.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }
}

onMounted(load)
</script>

<template>
  <div>
    <PageHeader title="Календарь" subtitle="Выберите день — привычки и досуг покажутся именно за него." />

    <ErrorState v-if="error" class="mt-10" :message="error" @retry="load" />

    <div v-else class="mt-10 grid grid-cols-[minmax(0,1fr)] gap-6 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)] lg:items-start">
      <div class="tile p-5 sm:p-9">
        <MonthGrid @pick="onPick" />
      </div>

      <div ref="panel" class="tile scroll-mt-8 p-6 sm:p-9 lg:sticky lg:top-8">
        <p class="eyebrow">Выбранный день</p>
        <h2 class="mt-1 text-[28px] leading-tight font-bold tracking-tight text-ink">
          {{ formatFullDate(calendar.selectedDate) }}
        </h2>

        <div class="mt-6 flex items-center gap-5">
          <div class="relative flex-none">
            <ProgressRing :ratio="summary?.ratio ?? 0" :size="84" :stroke="9" />
            <span class="absolute inset-0 flex items-center justify-center text-[18px] font-bold text-ink">
              {{ Math.round((summary?.ratio ?? 0) * 100) }}%
            </span>
          </div>
          <div>
            <p class="text-[20px] font-semibold tracking-tight text-ink" data-testid="habit-progress">
              <template v-if="summary && summary.total > 0">{{ summary.completed }} из {{ summary.total }}</template>
              <template v-else>Нет привычек</template>
            </p>
            <p class="text-[14px] text-ink-2">
              <template v-if="summary && summary.total > 0">
                {{ pluralize(summary.total, 'привычка', 'привычки', 'привычек') }} за этот день
              </template>
              <template v-else>Создайте первую ниже</template>
            </p>
          </div>
        </div>

        <div class="mt-8">
          <HabitList manage />
        </div>
        <div class="mt-6 lg:hidden"><DateStepper /></div>
      </div>
    </div>
  </div>
</template>
