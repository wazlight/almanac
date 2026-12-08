import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import type { InspectorData, NewsSource, RankedArticle } from '@/api/types'

export const useNewsStore = defineStore('news', () => {
  const articles = ref<RankedArticle[]>([])
  const sources = ref<NewsSource[]>([])
  const inspector = ref<InspectorData | null>(null)

  const langFilter = ref<'all' | 'ru' | 'en'>('all')
  const topicFilter = ref<string>('all')

  const loading = ref(false)
  const refreshing = ref(false)
  const error = ref<string | null>(null)

  const unavailableSources = computed(() =>
    sources.value.filter(
      (s) => s.enabled && (s.status === 'unavailable' || s.status === 'stale_cache'),
    ),
  )

  const activeWeightCount = computed(
    () => inspector.value?.weights.length ?? 0,
  )

  async function loadFeed(refresh = false) {
    loading.value = !refresh && articles.value.length === 0
    refreshing.value = refresh
    error.value = null
    try {
      const res = await api.getNews(langFilter.value, topicFilter.value, refresh)
      articles.value = res.articles
      sources.value = res.sources
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : 'Не удалось загрузить новости'
    } finally {
      loading.value = false
      refreshing.value = false
    }
  }

  async function forceRefresh() {
    refreshing.value = true
    error.value = null
    try {
      const res = await api.refreshNews(langFilter.value, topicFilter.value)
      articles.value = res.articles
      sources.value = res.sources
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : 'Ошибка обновления лент'
    } finally {
      refreshing.value = false
    }
  }

  async function loadSources() {
    const res = await api.getSources()
    sources.value = res.sources
  }

  async function loadInspector() {
    inspector.value = await api.getAdaptation()
  }

  async function setLang(lang: 'all' | 'ru' | 'en') {
    langFilter.value = lang
    await loadFeed(false)
  }

  async function setTopic(topic: string) {
    topicFilter.value = topic
    await loadFeed(false)
  }

  async function sendFeedback(articleId: string, signal: 'like' | 'dislike') {
    const res = await api.sendFeedback(
      articleId,
      signal,
      langFilter.value,
      topicFilter.value,
    )
    articles.value = res.articles
    await loadInspector()
    return res.event
  }

  async function muteSource(sourceId: string, muted: boolean) {
    const res = await api.muteSource(
      sourceId,
      muted,
      langFilter.value,
      topicFilter.value,
    )
    articles.value = res.articles
    await loadInspector()
    return res.event
  }

  async function resetAdaptation() {
    const res = await api.resetAdaptation()
    inspector.value = res.inspector
    await loadFeed(false)
    return res.event
  }

  async function addSource(
    name: string,
    url: string,
    lang: 'ru' | 'en',
    topic: string,
  ) {
    const created = await api.addSource(name, url, lang, topic)
    await loadFeed(false)
    return created
  }

  async function toggleSource(id: string, enabled: boolean) {
    const res = await api.toggleSource(id, enabled)
    sources.value = res.sources
    await loadFeed(false)
  }

  async function deleteSource(id: string) {
    const res = await api.deleteSource(id)
    sources.value = res.sources
    await loadFeed(false)
  }

  return {
    articles,
    sources,
    inspector,
    langFilter,
    topicFilter,
    loading,
    refreshing,
    error,
    unavailableSources,
    activeWeightCount,
    loadFeed,
    forceRefresh,
    loadInspector,
    loadSources,
    setLang,
    setTopic,
    sendFeedback,
    muteSource,
    resetAdaptation,
    addSource,
    toggleSource,
    deleteSource,
  }
})
