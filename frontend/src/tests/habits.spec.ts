import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import HabitList from '@/components/habits/HabitList.vue'
import MonthGrid from '@/components/calendar/MonthGrid.vue'
import { useCalendarStore } from '@/stores/calendar'
import { api } from '@/api/client'
import { makeHabit } from './helpers'

function summary(date: string, habits = [makeHabit()]) {
  const completed = habits.filter((h) => h.completed).length
  return { date, total: habits.length, completed, ratio: habits.length ? completed / habits.length : 0, habits }
}

describe('HabitList (date-scoped)', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('shows check-in state for the selected date and refetches when date changes', async () => {
    const calendar = useCalendarStore()
    calendar.selectedDate = '2026-12-08'
    calendar.habitsSummary = summary('2026-12-08', [makeHabit({ completed: true, currentStreak: 3 })])

    const wrapper = mount(HabitList)
    const box = wrapper.find('[role="checkbox"]')
    expect(box.attributes('aria-checked')).toBe('true')
    expect(wrapper.text()).toContain('3 дня подряд')

    const getHabits = vi.spyOn(api, 'getHabits').mockResolvedValue(summary('2026-12-07', [makeHabit({ completed: false })]))
    vi.spyOn(api, 'getCalendarOverview').mockResolvedValue({ month: '2026-12', days: [] })
    await calendar.selectDate('2026-12-07')
    await flushPromises()

    expect(getHabits).toHaveBeenCalledWith('2026-12-07')
    expect(wrapper.find('[role="checkbox"]').attributes('aria-checked')).toBe('false')
  })

  it('toggles a check-in for the selected date only', async () => {
    const calendar = useCalendarStore()
    calendar.selectedDate = '2026-12-08'
    calendar.habitsSummary = summary('2026-12-08')
    const check = vi
      .spyOn(api, 'checkHabit')
      .mockResolvedValue(summary('2026-12-08', [makeHabit({ completed: true })]))
    vi.spyOn(api, 'getCalendarOverview').mockResolvedValue({ month: '2026-12', days: [] })

    const wrapper = mount(HabitList)
    await wrapper.find('[role="checkbox"]').trigger('click')
    await flushPromises()

    expect(check).toHaveBeenCalledWith(1, '2026-12-08', true)
    expect(wrapper.find('[role="checkbox"]').attributes('aria-checked')).toBe('true')
  })

  it('creates a habit through the inline form and validates empty titles', async () => {
    const calendar = useCalendarStore()
    calendar.habitsSummary = summary(calendar.selectedDate, [])
    const create = vi.spyOn(api, 'createHabit').mockResolvedValue(makeHabit())
    vi.spyOn(api, 'getHabits').mockResolvedValue(summary(calendar.selectedDate))
    vi.spyOn(api, 'getCalendarOverview').mockResolvedValue({ month: calendar.visibleMonth, days: [] })

    const wrapper = mount(HabitList)
    expect(wrapper.text()).toContain('Пока нет привычек')
    await wrapper.findAll('button').find((b) => b.text().includes('Новая привычка'))!.trigger('click')
    await wrapper.find('form').trigger('submit.prevent')
    expect(wrapper.text()).toContain('Введите название привычки')
    expect(create).not.toHaveBeenCalled()

    await wrapper.find('#new-habit').setValue('Вода утром')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()
    expect(create).toHaveBeenCalledWith('Вода утром', 'general')
  })

  it('manage mode exposes rename, history and delete actions', () => {
    const calendar = useCalendarStore()
    calendar.habitsSummary = summary(calendar.selectedDate)
    const wrapper = mount(HabitList, { props: { manage: true } })
    const labels = wrapper.findAll('button').map((b) => b.attributes('aria-label'))
    expect(labels).toEqual(expect.arrayContaining(['Переименовать', 'Удалить', 'История за 30 дней']))
  })
})

describe('MonthGrid', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('renders a 6-week grid, completion indicators and selects a date', async () => {
    const calendar = useCalendarStore()
    calendar.visibleMonth = '2026-12'
    calendar.selectedDate = '2026-12-08'
    calendar.overview = { '2026-12-08': { date: '2026-12-08', total: 2, completed: 1, ratio: 0.5 } }
    vi.spyOn(api, 'getHabits').mockResolvedValue(summary('2026-12-15'))

    const wrapper = mount(MonthGrid)
    expect(wrapper.find('[data-testid="month-title"]').text()).toBe('Декабрь 2026')
    expect(wrapper.findAll('button[data-date]')).toHaveLength(42)
    expect(wrapper.find('[data-date="2026-12-08"]').attributes('aria-label')).toContain('выполнено 1 из 2')
    expect(wrapper.find('[data-date="2026-12-08"]').attributes('aria-pressed')).toBe('true')

    await wrapper.find('[data-date="2026-12-15"]').trigger('click')
    await flushPromises()
    expect(calendar.selectedDate).toBe('2026-12-15')
    expect(wrapper.emitted('pick')?.[0]).toEqual(['2026-12-15'])
  })
})
