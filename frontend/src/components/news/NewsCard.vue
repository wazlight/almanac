<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowDown, ArrowUp, BellOff, BellRing, ChevronDown, ExternalLink, ThumbsDown, ThumbsUp } from '@lucide/vue'
import type { RankedArticle } from '@/api/types'
import { formatRelativeTime } from '@/utils/date'

const props = defineProps<{ article: RankedArticle }>()
const emit = defineEmits<{
  feedback: [articleId: string, signal: 'like' | 'dislike']
  mute: [sourceId: string, muted: boolean]
}>()

const open = ref(false)
const sum = computed(() => props.article.factors.reduce((acc, f) => acc + f.delta, 0))
const fmt = (n: number) => (n > 0 ? '+' : n < 0 ? '−' : '') + Math.abs(n).toFixed(2)
const panelId = computed(() => `why-${props.article.id}`)
</script>

<template>
  <article class="tile p-6 sm:p-9" :class="{ 'is-muted': article.isSourceMuted }" :data-article-id="article.id">
    <div class="flex items-center gap-2 text-[13px] text-ink-2">
      <span class="truncate font-semibold text-ink">{{ article.sourceName }}</span>
      <span aria-hidden="true">·</span>
      <time :datetime="article.publishedAt" class="flex-none">{{ formatRelativeTime(article.publishedAt) }}</time>
      <span aria-hidden="true">·</span>
      <span class="truncate">{{ article.topicLabel }}</span>
    </div>

    <h3 class="mt-3 text-[22px] leading-[1.25] font-bold tracking-[-0.02em] text-ink sm:text-[26px]">
      <a :href="article.url" target="_blank" rel="noopener noreferrer" class="group inline hover:text-accent">
        {{ article.title }}
        <ExternalLink :size="16" class="ml-1 inline-block align-baseline text-ink-3 transition-colors group-hover:text-accent" />
      </a>
    </h3>
    <p v-if="article.summary" class="mt-3 line-clamp-3 text-[16px] leading-relaxed text-ink-2">{{ article.summary }}</p>

    <!-- Why it is here -->
    <div class="inner-card mt-6">
      <button
        type="button"
        class="flex w-full items-center gap-3 rounded-[22px] px-5 py-4 text-left"
        :aria-expanded="open"
        :aria-controls="panelId"
        @click="open = !open"
      >
        <div class="min-w-0 flex-1">
          <p class="text-[12px] font-semibold tracking-wide text-ink-3">Почему в ленте</p>
          <p class="mt-0.5 text-[15px] leading-snug font-medium text-ink" data-testid="primary-reason">{{ article.primaryReason }}</p>
        </div>
        <span
          v-if="article.rankDelta !== 0"
          class="flex flex-none items-center gap-0.5 text-[14px] font-semibold"
          :class="article.rankDelta > 0 ? 'text-accent' : 'text-ink-2'"
          :aria-label="article.rankDelta > 0 ? `Поднялась на ${article.rankDelta}` : `Опустилась на ${-article.rankDelta}`"
        >
          <component :is="article.rankDelta > 0 ? ArrowUp : ArrowDown" :size="16" :stroke-width="2.5" />
          {{ Math.abs(article.rankDelta) }}
        </span>
        <ChevronDown :size="20" class="chev flex-none text-ink-3" :class="{ 'is-open': open }" />
      </button>

      <div class="why" :class="{ 'is-open': open }" :id="panelId">
        <div class="why-inner">
          <ul class="space-y-3 px-5 pt-1 pb-5" data-testid="factors">
            <li v-for="f in article.factors" :key="f.key" class="flex items-start justify-between gap-4">
              <div class="min-w-0">
                <p class="text-[14px] font-semibold text-ink">{{ f.label }}</p>
                <p v-if="f.detail" class="text-[13px] leading-snug text-ink-2">{{ f.detail }}</p>
              </div>
              <span class="flex-none text-[14px] font-semibold tabular-nums" :class="f.delta >= 0 ? 'text-ink' : 'text-ink-2'">
                {{ fmt(f.delta) }}
              </span>
            </li>
            <li class="flex items-center justify-between gap-4 border-t border-line pt-3">
              <p class="text-[14px] font-bold text-ink">Итоговый балл ранжирования</p>
              <span class="text-[16px] font-bold tabular-nums text-ink" data-testid="score-sum">{{ sum.toFixed(2) }}</span>
            </li>
            <li v-if="article.rank">
              <p class="text-[13px] text-ink-2">
                Место в ленте: {{ article.rank }}<template v-if="article.prevRank && article.prevRank !== article.rank"> (было {{ article.prevRank }})</template>
              </p>
            </li>
          </ul>
        </div>
      </div>
    </div>

    <!-- Actions -->
    <div class="mt-5 flex flex-wrap items-center gap-2.5">
      <button
        type="button"
        class="btn btn-sm"
        :class="article.userSignal === 'like' ? 'btn-primary' : 'btn-secondary'"
        :aria-pressed="article.userSignal === 'like'"
        @click="emit('feedback', article.id, 'like')"
      >
        <ThumbsUp :size="16" /> Интересно
      </button>
      <button
        type="button"
        class="btn btn-sm"
        :class="article.userSignal === 'dislike' ? 'btn-primary' : 'btn-secondary'"
        :aria-pressed="article.userSignal === 'dislike'"
        @click="emit('feedback', article.id, 'dislike')"
      >
        <ThumbsDown :size="16" /> Не интересно
      </button>
      <button type="button" class="btn btn-ghost btn-sm ml-auto" @click="emit('mute', article.sourceId, !article.isSourceMuted)">
        <component :is="article.isSourceMuted ? BellRing : BellOff" :size="16" />
        {{ article.isSourceMuted ? 'Вернуть источник' : 'Скрыть источник' }}
      </button>
    </div>
  </article>
</template>

<style scoped>
.is-muted {
  opacity: 0.6;
}
.chev {
  transition: transform 0.6s var(--ease-soft);
}
.chev.is-open {
  transform: rotate(180deg);
}
.why {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 0.65s var(--ease-soft);
}
.why.is-open {
  grid-template-rows: 1fr;
}
.why-inner {
  overflow: hidden;
  min-height: 0;
}
</style>
