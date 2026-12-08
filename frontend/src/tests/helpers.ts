import type { Habit, RankedArticle } from '@/api/types'

export function makeHabit(over: Partial<Habit> = {}): Habit {
  return {
    id: 1,
    title: 'Вода утром',
    category: 'general',
    createdAt: '2026-12-08T00:00:00Z',
    completed: false,
    currentStreak: 0,
    bestStreak: 0,
    last7Days: [],
    ...over,
  }
}

export function makeArticle(over: Partial<RankedArticle> = {}): RankedArticle {
  return {
    id: 'a1',
    sourceId: 'habr',
    sourceName: 'Habr',
    lang: 'ru',
    primaryTopic: 'tech',
    topicLabel: 'Технологии',
    topics: ['tech'],
    keywords: ['golang'],
    title: 'Релиз Go 1.27',
    summary: 'Подробности оптимизации компилятора.',
    url: 'https://habr.com/ru/articles/1/',
    publishedAt: new Date().toISOString(),
    fetchedAt: new Date().toISOString(),
    score: 4.2,
    rank: 1,
    prevRank: 3,
    rankDelta: 2,
    userSignal: '',
    isSourceMuted: false,
    primaryReason: 'Интерес «Технологии»',
    factors: [
      { key: 'interest_primary', label: 'Интерес профиля', delta: 3.0, detail: 'Тема «Технологии»' },
      { key: 'freshness', label: 'Свежесть', delta: 1.2, detail: 'Опубликовано только что' },
    ],
    ...over,
  }
}
