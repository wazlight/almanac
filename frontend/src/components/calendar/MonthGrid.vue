<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { useCalendarStore } from '@/stores/calendar'
import { buildMonthGrid, formatMonthTitle, getWeekdayLabels, monthOfDate, todayISO } from '@/utils/date'

const emit = defineEmits<{ pick: [date: string] }>()
const calendar = useCalendarStore()

const cells = computed(() => buildMonthGrid(calendar.visibleMonth))
const today = todayISO()
const weekdays = getWeekdayLabels()

function ratioOf(date: string) {
  const o = calendar.overview[date]
  return o && o.completed > 0 ? o.ratio : null
}
function label(date: string, day: number) {
  const o = calendar.overview[date]
  const base = `${day}`
  return o && o.total > 0 ? `${base}, выполнено ${o.completed} из ${o.total}` : base
}
async function pick(date: string) {
  await calendar.selectDate(date)
  emit('pick', date)
}
</script>

<template>
  <section aria-label="Календарь месяца">
    <div class="flex items-center justify-between gap-3">
      <h2 class="min-w-0 truncate text-[24px] font-bold tracking-tight text-ink sm:text-[28px]" data-testid="month-title">
        {{ formatMonthTitle(calendar.visibleMonth) }}
      </h2>
      <div class="flex items-center gap-2">
        <button type="button" class="icon-btn" aria-label="Предыдущий месяц" @click="calendar.changeMonth(-1)">
          <ChevronLeft :size="20" />
        </button>
        <button
          v-if="calendar.visibleMonth !== monthOfDate(today)"
          type="button"
          class="btn btn-ghost btn-sm"
          @click="pick(today)"
        >
          Сегодня
        </button>
        <button type="button" class="icon-btn" aria-label="Следующий месяц" @click="calendar.changeMonth(1)">
          <ChevronRight :size="20" />
        </button>
      </div>
    </div>

    <div class="mt-6 grid grid-cols-7 text-center text-[12px] font-semibold text-ink-3">
      <span v-for="w in weekdays" :key="w" class="pb-3">{{ w }}</span>
    </div>

    <div class="grid grid-cols-7 gap-y-1">
      <button
        v-for="c in cells"
        :key="c.date"
        type="button"
        class="day"
        :class="{
          'is-out': !c.inCurrentMonth,
          'is-today': c.date === today,
          'is-sel': c.date === calendar.selectedDate,
        }"
        :aria-label="label(c.date, c.day)"
        :aria-pressed="c.date === calendar.selectedDate"
        :data-date="c.date"
        @click="pick(c.date)"
      >
        <span class="day-num">{{ c.day }}</span>
        <span
          class="day-dot"
          :class="{ 'is-visible': ratioOf(c.date) !== null }"
          :style="{ '--r': `${(ratioOf(c.date) ?? 0) * 360}deg` }"
        />
      </button>
    </div>

    <p class="mt-5 text-[13px] leading-relaxed text-ink-3">
      Кружок под числом — доля выполненных за день привычек. Нет кружка — отметок не было.
    </p>
  </section>
</template>

<style scoped>
.day {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  height: 58px;
  border: 0;
  border-radius: 20px;
  background: transparent;
  color: var(--ink);
  transition:
    background-color 0.4s var(--ease-soft),
    color 0.4s var(--ease-soft),
    transform 0.4s var(--ease-out);
}
.day:hover {
  background: var(--surface-2);
}
.day:active {
  transform: scale(0.92);
}
.day-num {
  font-size: 17px;
  font-weight: 500;
  letter-spacing: -0.02em;
  line-height: 1;
}
.day.is-out {
  color: var(--ink-3);
}
.day.is-today .day-num {
  color: var(--accent);
  font-weight: 700;
}
.day.is-sel {
  background: var(--accent);
  color: var(--accent-ink);
}
.day.is-sel .day-num {
  color: var(--accent-ink);
  font-weight: 700;
}
.day-dot {
  width: 9px;
  height: 9px;
  border-radius: 9999px;
  opacity: 0;
  background: conic-gradient(var(--accent) var(--r), var(--surface-3) 0);
  transition: opacity 0.5s var(--ease-soft);
}
.day-dot.is-visible {
  opacity: 1;
}
.day.is-sel .day-dot {
  background: conic-gradient(var(--accent-ink) var(--r), color-mix(in srgb, var(--accent-ink) 35%, transparent) 0);
}
@media (max-width: 440px) {
  .day {
    height: 52px;
    border-radius: 16px;
  }
}
</style>
