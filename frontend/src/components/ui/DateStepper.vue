<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { useCalendarStore } from '@/stores/calendar'
import { formatFullDate, todayISO } from '@/utils/date'

const calendar = useCalendarStore()
const label = computed(() => formatFullDate(calendar.selectedDate))
const weekday = computed(() => {
  const [y, m, d] = calendar.selectedDate.split('-').map(Number)
  const name = new Date(Date.UTC(y, m - 1, d)).toLocaleDateString('ru-RU', {
    weekday: 'long',
    timeZone: 'UTC',
  })
  return name.charAt(0).toUpperCase() + name.slice(1)
})
</script>

<template>
  <div class="flex items-center gap-3">
    <button type="button" class="icon-btn" aria-label="Предыдущий день" @click="calendar.stepDate(-1)">
      <ChevronLeft :size="20" />
    </button>
    <div class="min-w-0 flex-1 text-center sm:flex-none sm:min-w-[190px]">
      <p class="truncate text-[17px] font-semibold tracking-tight text-ink" data-testid="stepper-date">{{ label }}</p>
      <p class="text-[13px] text-ink-2">{{ calendar.isToday ? 'Сегодня' : weekday }}</p>
    </div>
    <button type="button" class="icon-btn" aria-label="Следующий день" @click="calendar.stepDate(1)">
      <ChevronRight :size="20" />
    </button>
    <button
      v-if="!calendar.isToday"
      type="button"
      class="btn btn-ghost btn-sm"
      @click="calendar.selectDate(todayISO())"
    >
      К сегодня
    </button>
  </div>
</template>
