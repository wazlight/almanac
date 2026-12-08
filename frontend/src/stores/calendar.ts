import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import type {
  DailyHabitsSummary,
  DayOverview,
  HabitHistory,
} from '@/api/types'
import { monthOfDate, shiftDateISO, shiftMonthISO, todayISO } from '@/utils/date'

export const useCalendarStore = defineStore('calendar', () => {
  const selectedDate = ref(todayISO())
  const visibleMonth = ref(monthOfDate(selectedDate.value))
  const overview = ref<Record<string, DayOverview>>({})
  const habitsSummary = ref<DailyHabitsSummary | null>(null)
  const loadingHabits = ref(false)
  const activeHistory = ref<HabitHistory | null>(null)

  const isToday = computed(() => selectedDate.value === todayISO())

  async function loadHabits() {
    loadingHabits.value = true
    try {
      habitsSummary.value = await api.getHabits(selectedDate.value)
    } finally {
      loadingHabits.value = false
    }
  }

  async function loadOverview(month = visibleMonth.value) {
    const res = await api.getCalendarOverview(month)
    const map: Record<string, DayOverview> = {}
    for (const d of res.days) {
      map[d.date] = d
    }
    overview.value = map
  }

  async function selectDate(isoDate: string) {
    selectedDate.value = isoDate
    const nextMonth = monthOfDate(isoDate)
    const monthChanged = nextMonth !== visibleMonth.value
    visibleMonth.value = nextMonth
    await Promise.all([
      loadHabits(),
      monthChanged ? loadOverview(nextMonth) : Promise.resolve(),
    ])
  }

  async function stepDate(deltaDays: number) {
    await selectDate(shiftDateISO(selectedDate.value, deltaDays))
  }

  async function changeMonth(deltaMonths: number) {
    visibleMonth.value = shiftMonthISO(visibleMonth.value, deltaMonths)
    await loadOverview(visibleMonth.value)
  }

  async function createHabit(title: string, category: string) {
    await api.createHabit(title, category)
    await Promise.all([loadHabits(), loadOverview()])
  }

  async function updateHabit(id: number, title: string, category: string) {
    await api.updateHabit(id, title, category)
    await loadHabits()
    if (activeHistory.value?.habit.id === id) {
      activeHistory.value = await api.getHabitHistory(id, selectedDate.value)
    }
  }

  async function deleteHabit(id: number) {
    await api.deleteHabit(id)
    if (activeHistory.value?.habit.id === id) {
      activeHistory.value = null
    }
    await Promise.all([loadHabits(), loadOverview()])
  }

  async function toggleHabit(id: number, completed: boolean) {
    habitsSummary.value = await api.checkHabit(id, selectedDate.value, completed)
    await loadOverview()
  }

  async function openHistory(id: number) {
    activeHistory.value = await api.getHabitHistory(id, selectedDate.value)
  }

  function closeHistory() {
    activeHistory.value = null
  }

  return {
    selectedDate,
    visibleMonth,
    overview,
    habitsSummary,
    loadingHabits,
    activeHistory,
    isToday,
    loadHabits,
    loadOverview,
    selectDate,
    stepDate,
    changeMonth,
    createHabit,
    updateHabit,
    deleteHabit,
    toggleHabit,
    openHistory,
    closeHistory,
  }
})
