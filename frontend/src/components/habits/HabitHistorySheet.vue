<script setup lang="ts">
import { computed } from 'vue'
import { useCalendarStore } from '@/stores/calendar'
import { formatReadableDate } from '@/utils/date'
import Sheet from '@/components/ui/Sheet.vue'

const calendar = useCalendarStore()
const history = computed(() => calendar.activeHistory)
</script>

<template>
  <Sheet :open="!!history" title="История привычки" wide @close="calendar.closeHistory()">
    <template v-if="history">
      <p class="eyebrow">Последние 30 дней</p>
      <h2 class="mt-1 text-[28px] leading-tight font-bold tracking-tight text-ink">{{ history.habit.title }}</h2>

      <dl class="mt-7 grid grid-cols-3 gap-3 text-center">
        <div class="inner-card px-2 py-5">
          <dd class="text-[28px] font-bold tracking-tight text-ink">{{ history.habit.currentStreak }}</dd>
          <dt class="mt-1 text-[13px] text-ink-2">Серия</dt>
        </div>
        <div class="inner-card px-2 py-5">
          <dd class="text-[28px] font-bold tracking-tight text-ink">{{ history.habit.bestStreak }}</dd>
          <dt class="mt-1 text-[13px] text-ink-2">Рекорд</dt>
        </div>
        <div class="inner-card px-2 py-5">
          <dd class="text-[28px] font-bold tracking-tight text-ink">{{ history.totalCheckIns }}</dd>
          <dt class="mt-1 text-[13px] text-ink-2">Всего отметок</dt>
        </div>
      </dl>

      <ol class="mt-7 grid grid-cols-10 gap-1.5 sm:gap-2" aria-label="Отметки по дням">
        <li
          v-for="d in history.days"
          :key="d.date"
          class="cell aspect-square rounded-[10px]"
          :class="{ 'is-on': d.completed, 'is-sel': d.date === calendar.selectedDate }"
          :title="`${formatReadableDate(d.date)} — ${d.completed ? 'выполнено' : 'пропуск'}`"
        >
          <span class="sr-only">{{ formatReadableDate(d.date) }}: {{ d.completed ? 'выполнено' : 'пропуск' }}</span>
        </li>
      </ol>
      <p class="mt-4 text-[13px] text-ink-3">Синим отмечены дни с выполнением. Контур — выбранная дата.</p>

      <button type="button" class="btn btn-secondary mt-8 w-full" @click="calendar.closeHistory()">Закрыть</button>
    </template>
  </Sheet>
</template>

<style scoped>
.cell {
  background: var(--surface-2);
  transition: background-color 0.5s var(--ease-soft);
}
.cell.is-on {
  background: var(--accent);
}
.cell.is-sel {
  outline: 2px solid var(--ink);
  outline-offset: 2px;
}
</style>
