import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import EntertainmentDisclaimer from '@/components/entertainment/EntertainmentDisclaimer.vue'
import TarotPanel from '@/components/entertainment/TarotPanel.vue'
import DicePanel from '@/components/entertainment/DicePanel.vue'
import { useEntertainmentStore } from '@/stores/entertainment'
import { useCalendarStore } from '@/stores/calendar'
import { api } from '@/api/client'
import type { EntertainmentBundle, TarotDrawView } from '@/api/types'

const draw: TarotDrawView = {
  id: 1,
  date: '2026-12-08',
  drawOrder: 1,
  isPrimary: true,
  reversed: false,
  orientation: 'Прямое положение',
  activeText: 'Время действовать смело.',
  drawnAt: '2026-12-08T09:00:00Z',
  card: { index: 0, roman: '0', name: 'Шут', archetype: 'Начало', uprightMeaning: '', reversedMeaning: '', question: 'Что вы готовы начать?' },
}

function bundle(over: Partial<EntertainmentBundle> = {}): EntertainmentBundle {
  return {
    date: '2026-12-08',
    disclaimer: 'Развлечение · не является прогнозом',
    intention: { statement: 'Сегодня я двигаюсь спокойно', cue: 'Сделайте паузу' },
    horoscope: null,
    tarotRule: 'Одна основная карта в день, до 3 дополнительных.',
    tarotDraws: [],
    tarotLimit: 3,
    diceRule: 'Бросайте сколько угодно раз.',
    diceRolls: [],
    ...over,
  }
}

describe('Entertainment', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('always carries the explicit entertainment disclaimer', () => {
    const wrapper = mount(EntertainmentDisclaimer)
    expect(wrapper.text()).toContain('Развлечение · не является прогнозом')
  })

  it('tarot: shows rule and no card until the user draws, then reveals it', async () => {
    const ent = useEntertainmentStore()
    useCalendarStore().selectedDate = '2026-12-08'
    ent.bundle = bundle()
    const spy = vi.spyOn(api, 'drawTarot').mockResolvedValue(draw)

    const wrapper = mount(TarotPanel)
    expect(wrapper.find('[data-testid="tarot-rule"]').text()).toContain('Одна основная карта')
    expect(wrapper.find('[data-testid="tarot-card"]').attributes('data-flipped')).toBe('false')
    expect(wrapper.find('[data-testid="tarot-reading"]').exists()).toBe(false)
    expect(spy).not.toHaveBeenCalled()

    await wrapper.findAll('button').find((b) => b.text().includes('Вытянуть карту'))!.trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 50))
    await flushPromises()

    expect(spy).toHaveBeenCalledWith('2026-12-08')
    expect(wrapper.find('[data-testid="tarot-card"]').attributes('data-flipped')).toBe('true')
    expect(wrapper.text()).toContain('Шут')
    expect(wrapper.find('[data-testid="tarot-counter"]').text()).toContain('1 из 3')
  })

  it('tarot: restores a persisted draw instantly and disables drawing at the limit', () => {
    const ent = useEntertainmentStore()
    ent.bundle = bundle({ tarotLimit: 1, tarotDraws: [draw] })
    const wrapper = mount(TarotPanel)
    expect(wrapper.find('[data-testid="tarot-card"]').attributes('data-flipped')).toBe('true')
    const btn = wrapper.findAll('button').find((b) => b.text().includes('Вытянуть'))!
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('dice: shows rule, requires a click to roll and logs the roll', async () => {
    const ent = useEntertainmentStore()
    useCalendarStore().selectedDate = '2026-12-08'
    ent.bundle = bundle()
    const spy = vi.spyOn(api, 'rollDice').mockResolvedValue({
      id: 5, date: '2026-12-08', sides: 6, value: 4, prompt: 'Что приготовить?', note: 'Четвёрка', rolledAt: '2026-12-08T10:00:00Z',
    })

    const wrapper = mount(DicePanel)
    expect(wrapper.find('[data-testid="dice-rule"]').text()).toContain('Бросайте')
    expect(wrapper.find('[data-testid="dice-result"]').exists()).toBe(false)

    await wrapper.find('input.field').setValue('Что приготовить?')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()

    expect(spy).toHaveBeenCalledWith('2026-12-08', 6, 'Что приготовить?')
    expect(wrapper.find('[data-testid="dice-result"]').text()).toContain('4')
    expect(wrapper.text()).toContain('Броски этого дня')
    expect(ent.bundle?.diceRolls).toHaveLength(1)
  })
})
