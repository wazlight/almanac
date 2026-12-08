export interface TopicInfo {
  slug: string
  label: string
}

export interface ZodiacInfo {
  slug: string
  name: string
  symbol: string
  element: string
  dateRange: string
}

export interface AgeCohort {
  key: string
  label: string
  priors: Record<string, number>
}

export interface Profile {
  isComplete: boolean
  displayName: string
  birthDate: string
  age: number
  zodiac: ZodiacInfo | null
  cohort: AgeCohort | null
  interests: string[]
  customKeywords: string[]
  preferredLang: 'all' | 'ru' | 'en'
  useProfileCohort: boolean
  updatedAt: string
  availableTopics: TopicInfo[]
}

export interface ProfileUpdateInput {
  displayName: string
  birthDate: string
  interests: string[]
  customKeywords: string[]
  preferredLang: 'all' | 'ru' | 'en'
  useProfileCohort?: boolean
}

export interface DayCheck {
  date: string
  completed: boolean
}

export interface Habit {
  id: number
  title: string
  category: string
  createdAt: string
  completed: boolean
  currentStreak: number
  bestStreak: number
  last7Days: DayCheck[]
}

export interface DailyHabitsSummary {
  date: string
  total: number
  completed: number
  ratio: number
  habits: Habit[]
}

export interface DayOverview {
  date: string
  total: number
  completed: number
  ratio: number
}

export interface HabitHistory {
  habit: Habit
  days: DayCheck[]
  totalCheckIns: number
}

export interface DailyIntention {
  statement: string
  cue: string
}

export interface HoroscopeView {
  zodiacSlug: string
  summary: string
  guidance: string
  focusArea: string
  rhythm: string
  luckyNumber: number
}

export interface TarotCardDef {
  index: number
  roman: string
  name: string
  archetype: string
  uprightMeaning: string
  reversedMeaning: string
  question: string
}

export interface TarotDrawView {
  id: number
  date: string
  drawOrder: number
  isPrimary: boolean
  reversed: boolean
  orientation: string
  activeText: string
  drawnAt: string
  card: TarotCardDef
}

export interface DiceRollView {
  id: number
  date: string
  sides: number
  value: number
  prompt: string
  note: string
  rolledAt: string
}

export interface EntertainmentBundle {
  date: string
  disclaimer: string
  intention: DailyIntention
  horoscope: HoroscopeView | null
  tarotRule: string
  tarotDraws: TarotDrawView[]
  tarotLimit: number
  diceRule: string
  diceRolls: DiceRollView[]
}

export interface ScoreFactor {
  key: string
  label: string
  delta: number
  detail: string
}

export interface RankedArticle {
  id: string
  sourceId: string
  sourceName: string
  lang: 'ru' | 'en'
  primaryTopic: string
  topicLabel: string
  topics: string[]
  keywords: string[]
  title: string
  summary: string
  url: string
  publishedAt: string
  fetchedAt: string
  score: number
  rank: number
  prevRank: number
  rankDelta: number
  userSignal: '' | 'like' | 'dislike'
  isSourceMuted: boolean
  primaryReason: string
  factors: ScoreFactor[]
}

export type SourceStatus = 'pending' | 'ok' | 'stale_cache' | 'unavailable'

export interface NewsSource {
  id: string
  name: string
  url: string
  lang: 'ru' | 'en'
  topic: string
  topicLabel: string
  isCustom: boolean
  enabled: boolean
  status: SourceStatus
  lastError: string
  lastOkAt: string
  lastAttemptAt: string
  articleCount: number
}

export interface NewsResponse {
  articles: RankedArticle[]
  totalCount: number
  hasRankShift: boolean
  sources: NewsSource[]
}

export interface WeightEntry {
  kind: 'topic' | 'source' | 'keyword' | 'muted_source'
  target: string
  label: string
  initial: number
  current: number
  delta: number
}

export interface AdaptationEvent {
  id: number
  eventType: string
  summary: string
  details: Record<string, string>
  createdAt: string
}

export interface InspectorData {
  useProfileCohort: boolean
  totalLikes: number
  totalDislikes: number
  mutedCount: number
  hasAdaptation: boolean
  weights: WeightEntry[]
  events: AdaptationEvent[]
  rulesSummary: string[]
}

export interface LLMConfig {
  configured: boolean
  source: 'none' | 'env' | 'db'
  baseUrl: string
  model: string
  maskedKey: string
}
