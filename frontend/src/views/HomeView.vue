<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { ArrowRight, ExternalLink } from '@lucide/vue'
import { useCalendarStore } from '@/stores/calendar'
import { useNewsStore } from '@/stores/news'
import { useProfileStore } from '@/stores/profile'
import { formatRelativeTime } from '@/utils/date'
import DateStepper from '@/components/ui/DateStepper.vue'
import ProgressRing from '@/components/ui/ProgressRing.vue'
import HabitList from '@/components/habits/HabitList.vue'

const calendar = useCalendarStore()
const news = useNewsStore()
const profile = useProfileStore()

const greeting = computed(() => {
  const h = new Date().getHours()
  const part = h < 5 ? 'Доброй ночи' : h < 12 ? 'Доброе утро' : h < 18 ? 'Добрый день' : 'Добрый вечер'
  const name = profile.data?.displayName?.trim()
  return name ? `${part}, ${name}` : part
})
const summary = computed(() => calendar.habitsSummary)
const top = computed(() => news.articles.slice(0, 3))

onMounted(() => {
  calendar.loadHabits().catch(() => undefined)
  if (news.articles.length === 0) news.loadFeed()
})
</script>

<template>
  <div>
    <p class="eyebrow">{{ greeting }}</p>
    <div class="mt-4 flex flex-col gap-6 sm:flex-row sm:items-center sm:justify-between">
      <h1 class="text-[40px] leading-[1.05] font-bold tracking-[-0.035em] text-ink sm:text-[56px]">
        <template v-if="calendar.isToday">Сегодня</template>
        <template v-else>Выбранный день</template>
      </h1>
      <DateStepper />
    </div>

    <section class="tile mt-10 p-6 sm:p-10" aria-labelledby="habits-h">
      <div class="flex items-center gap-6">
        <div class="relative flex-none">
          <ProgressRing :ratio="summary?.ratio ?? 0" :size="112" :stroke="11" />
          <span class="absolute inset-0 flex items-center justify-center text-[24px] font-bold tracking-tight text-ink">
            {{ Math.round((summary?.ratio ?? 0) * 100) }}%
          </span>
        </div>
        <div class="min-w-0">
          <h2 id="habits-h" class="text-[26px] leading-tight font-bold tracking-tight text-ink">Привычки</h2>
          <p class="mt-1 text-[16px] text-ink-2" data-testid="habit-progress">
            <template v-if="summary && summary.total > 0">
              {{ summary.completed }} из {{ summary.total }} выполнено
            </template>
            <template v-else>Отмечайте то, что важно для вас</template>
          </p>
        </div>
      </div>
      <div class="mt-8"><HabitList /></div>
      <RouterLink to="/calendar" class="btn btn-ghost btn-sm mt-5 !px-3">
        Управлять в календаре <ArrowRight :size="16" />
      </RouterLink>
    </section>

    <section class="mt-14" aria-labelledby="news-h">
      <div class="mb-5 flex items-end justify-between gap-4 px-2">
        <h2 id="news-h" class="text-[26px] font-bold tracking-tight text-ink">Из ваших новостей</h2>
        <RouterLink to="/news" class="btn btn-ghost btn-sm !px-3">Вся лента <ArrowRight :size="16" /></RouterLink>
      </div>

      <div v-if="news.loading" class="tile space-y-5 p-8" aria-busy="true">
        <div v-for="i in 3" :key="i" class="space-y-3">
          <div class="skeleton h-3 w-28" />
          <div class="skeleton h-5 w-full" />
        </div>
      </div>
      <p v-else-if="news.error" class="tile p-8 text-[15px] text-ink-2">
        Новости сейчас не загрузились: {{ news.error }}
      </p>
      <p v-else-if="!top.length" class="tile p-8 text-[15px] text-ink-2">
        Источники пока не отдали ни одной статьи. Откройте раздел «Новости», чтобы увидеть состояние каждого источника.
      </p>
      <ul v-else class="tile divide-y divide-line overflow-hidden">
        <li v-for="a in top" :key="a.id">
          <a :href="a.url" target="_blank" rel="noopener noreferrer" class="group flex items-start gap-4 px-6 py-6 transition-colors hover:bg-surface-2 sm:px-9">
            <div class="min-w-0 flex-1">
              <p class="text-[13px] text-ink-2">{{ a.sourceName }} · {{ formatRelativeTime(a.publishedAt) }}</p>
              <p class="mt-1.5 text-[18px] leading-snug font-semibold tracking-tight text-ink">{{ a.title }}</p>
            </div>
            <ExternalLink :size="18" class="mt-1 flex-none text-ink-3 transition-colors group-hover:text-accent" />
          </a>
        </li>
      </ul>
    </section>
  </div>
</template>
