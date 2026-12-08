import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import NewsCard from '@/components/news/NewsCard.vue'
import SourceHealthBanner from '@/components/news/SourceHealthBanner.vue'
import WeightRow from '@/components/adaptation/WeightRow.vue'
import { useNewsStore } from '@/stores/news'
import { api } from '@/api/client'
import type { NewsSource } from '@/api/types'
import { makeArticle } from './helpers'

const source = (over: Partial<NewsSource>): NewsSource => ({
  id: 's1',
  name: 'Источник',
  url: 'https://example.com/feed',
  lang: 'ru',
  topic: 'tech',
  topicLabel: 'Технологии',
  isCustom: false,
  enabled: true,
  status: 'ok',
  lastError: '',
  lastOkAt: '',
  lastAttemptAt: '',
  articleCount: 0,
  ...over,
})

describe('NewsCard', () => {
  it('explains why the article is shown and itemised factors sum to the score', async () => {
    const wrapper = mount(NewsCard, { props: { article: makeArticle() } })
    expect(wrapper.text()).toContain('Релиз Go 1.27')
    expect(wrapper.find('[data-testid="primary-reason"]').text()).toBe('Интерес «Технологии»')
    expect(wrapper.find('a[href="https://habr.com/ru/articles/1/"]').attributes('target')).toBe('_blank')

    const toggle = wrapper.find('button[aria-expanded]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.text()).toContain('Итоговый балл ранжирования')
    expect(wrapper.find('[data-testid="score-sum"]').text()).toBe('4.20')
    expect(wrapper.find('[data-testid="factors"]').text()).toContain('+3.00')
  })

  it('shows rank movement and emits feedback and mute events', async () => {
    const wrapper = mount(NewsCard, { props: { article: makeArticle({ rankDelta: -2 }) } })
    expect(wrapper.find('[aria-label="Опустилась на 2"]').exists()).toBe(true)

    const btn = (label: string) => wrapper.findAll('button').find((b) => b.text().includes(label))!
    await btn('Интересно').trigger('click')
    await btn('Не интересно').trigger('click')
    await btn('Скрыть источник').trigger('click')
    expect(wrapper.emitted('feedback')).toEqual([
      ['a1', 'like'],
      ['a1', 'dislike'],
    ])
    expect(wrapper.emitted('mute')?.[0]).toEqual(['habr', true])
  })
})

describe('SourceHealthBanner', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('stays hidden when all sources are healthy', () => {
    const news = useNewsStore()
    news.sources = [source({ status: 'ok' })]
    expect(mount(SourceHealthBanner, { global: { stubs: { RouterLink: true } } }).find('[data-testid="source-alert"]').exists()).toBe(false)
  })

  it('honestly reports unavailable and cached sources without inventing articles', async () => {
    const news = useNewsStore()
    news.sources = [
      source({ id: 'a', name: 'ТАСС', status: 'unavailable', lastError: 'timeout' }),
      source({ id: 'b', name: 'Лайфхакер', status: 'stale_cache' }),
      source({ id: 'c', status: 'ok' }),
    ]
    const wrapper = mount(SourceHealthBanner, { global: { stubs: { RouterLink: true } } })
    const alert = wrapper.find('[data-testid="source-alert"]')
    expect(alert.exists()).toBe(true)
    expect(alert.text()).toContain('не подставляем выдуманные статьи')

    await wrapper.find('button[aria-expanded]').trigger('click')
    expect(wrapper.text()).toContain('ТАСС')
    expect(wrapper.text()).toContain('Недоступен')
    expect(wrapper.text()).toContain('timeout')
    expect(wrapper.text()).toContain('Показан из кэша')
  })
})

describe('WeightRow', () => {
  it('renders initial → current values', () => {
    const wrapper = mount(WeightRow, {
      props: { weight: { kind: 'topic', target: 'tech', label: 'Технологии', initial: 1, current: 1.5, delta: 0.5 } },
    })
    expect(wrapper.text()).toContain('+1.00')
    expect(wrapper.text()).toContain('+1.50')
  })
})

describe('news store adaptation', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('replaces the ranked list after feedback and refreshes the inspector', async () => {
    const store = useNewsStore()
    vi.spyOn(api, 'sendFeedback').mockResolvedValue({
      event: { id: 1, eventType: 'like', summary: 'Интерес к теме усилен', details: {}, createdAt: '' },
      articles: [makeArticle({ id: 'b', rank: 1 }), makeArticle({ id: 'a1', rank: 2 })],
      totalCount: 2,
      hasRankShift: true,
    })
    vi.spyOn(api, 'getAdaptation').mockResolvedValue({
      useProfileCohort: true, totalLikes: 1, totalDislikes: 0, mutedCount: 0, hasAdaptation: true,
      weights: [], events: [], rulesSummary: [],
    })

    const ev = await store.sendFeedback('a1', 'like')
    expect(ev.summary).toBe('Интерес к теме усилен')
    expect(store.articles.map((a) => a.id)).toEqual(['b', 'a1'])
    expect(store.inspector?.totalLikes).toBe(1)
  })

  it('resets adaptation via the API and reloads the feed', async () => {
    const store = useNewsStore()
    const reset = vi.spyOn(api, 'resetAdaptation').mockResolvedValue({
      event: { id: 2, eventType: 'reset', summary: 'Параметры адаптации сброшены', details: {}, createdAt: '' },
      inspector: {
        useProfileCohort: true, totalLikes: 0, totalDislikes: 0, mutedCount: 0, hasAdaptation: false,
        weights: [], events: [], rulesSummary: [],
      },
    })
    const feed = vi.spyOn(api, 'getNews').mockResolvedValue({ articles: [makeArticle()], totalCount: 1, hasRankShift: false, sources: [] })

    await store.resetAdaptation()
    await flushPromises()
    expect(reset).toHaveBeenCalled()
    expect(feed).toHaveBeenCalled()
    expect(store.inspector?.hasAdaptation).toBe(false)
    expect(store.inspector?.weights).toHaveLength(0)
  })
})
