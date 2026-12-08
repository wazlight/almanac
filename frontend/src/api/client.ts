import type {
  AdaptationEvent,
  DailyHabitsSummary,
  DayOverview,
  DiceRollView,
  EntertainmentBundle,
  Habit,
  HabitHistory,
  InspectorData,
  LLMConfig,
  NewsResponse,
  NewsSource,
  Profile,
  ProfileUpdateInput,
  RankedArticle,
  TarotDrawView,
} from './types'

export class ApiError extends Error {
  status: number
  fields?: Record<string, string>

  constructor(message: string, status: number, fields?: Record<string, string>) {
    super(message)
    this.status = status
    this.fields = fields
  }
}

async function request<T>(url: string, options: RequestInit = {}): Promise<T> {
  const res = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(options.headers || {}),
    },
  })

  const text = await res.text()
  const data = text ? JSON.parse(text) : {}

  if (!res.ok) {
    throw new ApiError(
      data.error || `Ошибка запроса (HTTP ${res.status})`,
      res.status,
      data.fields,
    )
  }
  return data as T
}

export const api = {
  // Profile
  getProfile: () => request<Profile>('/api/profile'),
  saveProfile: (input: ProfileUpdateInput) =>
    request<Profile>('/api/profile', {
      method: 'PUT',
      body: JSON.stringify(input),
    }),
  setCohortEnabled: (enabled: boolean) =>
    request<Profile>('/api/profile/cohort', {
      method: 'PATCH',
      body: JSON.stringify({ enabled }),
    }),

  // Habits & Calendar
  getHabits: (date: string) =>
    request<DailyHabitsSummary>(`/api/habits?date=${encodeURIComponent(date)}`),
  createHabit: (title: string, category: string) =>
    request<Habit>('/api/habits', {
      method: 'POST',
      body: JSON.stringify({ title, category }),
    }),
  updateHabit: (id: number, title: string, category: string) =>
    request<{ ok: boolean }>(`/api/habits/${id}`, {
      method: 'PATCH',
      body: JSON.stringify({ title, category }),
    }),
  deleteHabit: (id: number) =>
    request<{ ok: boolean }>(`/api/habits/${id}`, {
      method: 'DELETE',
    }),
  checkHabit: (id: number, date: string, completed: boolean) =>
    request<DailyHabitsSummary>(
      `/api/habits/${id}/check?date=${encodeURIComponent(date)}`,
      {
        method: 'PUT',
        body: JSON.stringify({ completed }),
      },
    ),
  getHabitHistory: (id: number, endDate: string) =>
    request<HabitHistory>(
      `/api/habits/${id}/history?endDate=${encodeURIComponent(endDate)}`,
    ),
  getCalendarOverview: (month: string) =>
    request<{ month: string; days: DayOverview[] }>(
      `/api/calendar/overview?month=${encodeURIComponent(month)}`,
    ),

  // Entertainment
  getEntertainment: (date: string) =>
    request<EntertainmentBundle>(
      `/api/entertainment?date=${encodeURIComponent(date)}`,
    ),
  drawTarot: (date: string) =>
    request<TarotDrawView>('/api/entertainment/tarot/draw', {
      method: 'POST',
      body: JSON.stringify({ date }),
    }),
  rollDice: (date: string, sides: number, prompt: string) =>
    request<DiceRollView>('/api/entertainment/dice/roll', {
      method: 'POST',
      body: JSON.stringify({ date, sides, prompt }),
    }),

  // News & Sources
  getNews: (lang: string, topic: string, refresh = false) =>
    request<NewsResponse>(
      `/api/news?lang=${encodeURIComponent(lang)}&topic=${encodeURIComponent(topic)}&refresh=${refresh}`,
    ),
  refreshNews: (lang: string, topic: string) =>
    request<NewsResponse>(
      `/api/news/refresh?lang=${encodeURIComponent(lang)}&topic=${encodeURIComponent(topic)}`,
      { method: 'POST' },
    ),
  sendFeedback: (
    articleId: string,
    signal: 'like' | 'dislike',
    lang: string,
    topic: string,
  ) =>
    request<{
      event: AdaptationEvent
      articles: RankedArticle[]
      totalCount: number
      hasRankShift: boolean
    }>('/api/news/feedback', {
      method: 'POST',
      body: JSON.stringify({ articleId, signal, lang, topic }),
    }),
  muteSource: (id: string, muted: boolean, lang: string, topic: string) =>
    request<{
      event: AdaptationEvent
      articles: RankedArticle[]
      totalCount: number
      hasRankShift: boolean
    }>(`/api/news/sources/${encodeURIComponent(id)}/mute`, {
      method: 'POST',
      body: JSON.stringify({ muted, lang, topic }),
    }),
  getSources: () => request<{ sources: NewsSource[] }>('/api/news/sources'),
  addSource: (name: string, url: string, lang: 'ru' | 'en', topic: string) =>
    request<NewsSource>('/api/news/sources', {
      method: 'POST',
      body: JSON.stringify({ name, url, lang, topic }),
    }),
  toggleSource: (id: string, enabled: boolean) =>
    request<{ sources: NewsSource[] }>(
      `/api/news/sources/${encodeURIComponent(id)}`,
      {
        method: 'PATCH',
        body: JSON.stringify({ enabled }),
      },
    ),
  deleteSource: (id: string) =>
    request<{ sources: NewsSource[] }>(
      `/api/news/sources/${encodeURIComponent(id)}`,
      {
        method: 'DELETE',
      },
    ),

  // Adaptation
  getAdaptation: () => request<InspectorData>('/api/adaptation'),
  resetAdaptation: () =>
    request<{ event: AdaptationEvent; inspector: InspectorData }>(
      '/api/adaptation/reset',
      { method: 'POST' },
    ),

  // Optional BYOK LLM
  getLLMConfig: () => request<LLMConfig>('/api/llm/config'),
  saveLLMConfig: (baseUrl: string, model: string, apiKey: string) =>
    request<LLMConfig>('/api/llm/config', {
      method: 'PUT',
      body: JSON.stringify({ baseUrl, model, apiKey }),
    }),
  enhanceWithLLM: (payload: {
    kind: 'horoscope' | 'tarot'
    date: string
    zodiac: string
    baseText: string
    cardTitle?: string
  }) =>
    request<{ text: string }>('/api/llm/enhance', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  // System reset
  resetAll: () =>
    request<{ ok: boolean }>('/api/system/reset-all', { method: 'POST' }),
}
