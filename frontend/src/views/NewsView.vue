<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Newspaper, RefreshCw } from '@lucide/vue'
import { useNewsStore } from '@/stores/news'
import { useProfileStore } from '@/stores/profile'
import { useToastStore } from '@/stores/toast'
import EmptyState from '@/components/ui/EmptyState.vue'
import ErrorState from '@/components/ui/ErrorState.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Segmented from '@/components/ui/Segmented.vue'
import NewsCard from '@/components/news/NewsCard.vue'
import NewsTabs from '@/components/news/NewsTabs.vue'
import SourceHealthBanner from '@/components/news/SourceHealthBanner.vue'

const news = useNewsStore()
const profile = useProfileStore()
const toast = useToastStore()

const PAGE = 12
const visible = ref(PAGE)

const langOptions = [
  { value: 'all' as const, label: 'Все' },
  { value: 'ru' as const, label: 'RU' },
  { value: 'en' as const, label: 'EN' },
]
const topics = computed(() => [{ slug: 'all', label: 'Все темы' }, ...(profile.data?.availableTopics ?? [])])
const shown = computed(() => news.articles.slice(0, visible.value))

async function setLang(l: 'all' | 'ru' | 'en') {
  visible.value = PAGE
  await news.setLang(l)
}
async function setTopic(t: string) {
  visible.value = PAGE
  await news.setTopic(t)
}

async function feedback(id: string, signal: 'like' | 'dislike') {
  try {
    const ev = await news.sendFeedback(id, signal)
    toast.push(ev.summary, 'Лента пересчитана. Подробности — во вкладке «Адаптация».')
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось сохранить реакцию', undefined, 'danger')
  }
}
async function mute(sourceId: string, muted: boolean) {
  try {
    const ev = await news.muteSource(sourceId, muted)
    toast.push(ev.summary)
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось изменить источник', undefined, 'danger')
  }
}

onMounted(() => news.loadFeed())
</script>

<template>
  <div>
    <PageHeader title="Новости" subtitle="Живые ленты с объяснением, почему каждая статья оказалась в вашей подборке.">
      <button type="button" class="btn btn-secondary" :disabled="news.refreshing" @click="news.forceRefresh()">
        <RefreshCw :size="18" :class="{ 'animate-spin': news.refreshing }" />
        {{ news.refreshing ? 'Обновляем…' : 'Обновить' }}
      </button>
    </PageHeader>

    <div class="mt-8"><NewsTabs /></div>

    <div class="mt-6 flex flex-col gap-4">
      <div class="max-w-xs"><Segmented :model-value="news.langFilter" :options="langOptions" label="Язык" @update:model-value="setLang" /></div>
      <div class="rail -mx-5 flex gap-2 overflow-x-auto px-5 pb-1 sm:mx-0 sm:flex-wrap sm:px-0" role="group" aria-label="Тема">
        <button
          v-for="t in topics"
          :key="t.slug"
          type="button"
          class="topic-btn"
          :class="{ 'is-on': news.topicFilter === t.slug }"
          :aria-pressed="news.topicFilter === t.slug"
          @click="setTopic(t.slug)"
        >
          {{ t.label }}
        </button>
      </div>
    </div>

    <div class="mt-8 space-y-6">
      <SourceHealthBanner />

      <div v-if="news.loading" class="space-y-6" aria-busy="true">
        <div v-for="i in 3" :key="i" class="tile space-y-4 p-9">
          <div class="skeleton h-3 w-40" />
          <div class="skeleton h-7 w-4/5" />
          <div class="skeleton h-4 w-full" />
          <div class="skeleton h-4 w-2/3" />
        </div>
      </div>

      <ErrorState v-else-if="news.error && !news.articles.length" :message="news.error" @retry="news.loadFeed()" />

      <div v-else-if="!news.articles.length" class="tile">
        <EmptyState
          title="В ленте пока пусто"
          text="Источники не отдали статей для выбранных языка и темы. Попробуйте «Все темы» или проверьте состояние источников."
        >
          <template #icon><Newspaper :size="28" :stroke-width="1.6" /></template>
          <RouterLink to="/news/sources" class="btn btn-secondary btn-sm">Состояние источников</RouterLink>
        </EmptyState>
      </div>

      <template v-else>
        <TransitionGroup name="flip" tag="div" class="relative space-y-6" data-testid="feed">
          <NewsCard v-for="a in shown" :key="a.id" :article="a" @feedback="feedback" @mute="mute" />
        </TransitionGroup>
        <div v-if="news.articles.length > visible" class="flex justify-center pt-2">
          <button type="button" class="btn btn-secondary" @click="visible += PAGE">
            Показать ещё · {{ news.articles.length - visible }}
          </button>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.topic-btn {
  flex: none;
  min-height: 40px;
  padding: 0 1.125rem;
  border: 0;
  border-radius: 9999px;
  background: transparent;
  color: var(--ink-2);
  font-size: 0.9375rem;
  font-weight: 600;
  letter-spacing: -0.01em;
  transition:
    background-color 0.4s var(--ease-soft),
    color 0.4s var(--ease-soft),
    transform 0.4s var(--ease-out);
}
.topic-btn:hover {
  color: var(--ink);
  background: var(--control);
}
.topic-btn:active {
  transform: scale(0.96);
}
.topic-btn.is-on {
  background: var(--ink);
  color: var(--bg);
}
</style>
