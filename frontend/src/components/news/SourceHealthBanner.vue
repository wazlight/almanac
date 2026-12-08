<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDown, TriangleAlert } from '@lucide/vue'
import { useNewsStore } from '@/stores/news'

const news = useNewsStore()
const open = ref(false)

const total = computed(() => news.sources.filter((s) => s.enabled).length)
const unavailable = computed(() => news.unavailableSources.filter((s) => s.status === 'unavailable'))
const stale = computed(() => news.unavailableSources.filter((s) => s.status === 'stale_cache'))
const headline = computed(() => {
  if (unavailable.value.length === total.value && total.value > 0) return 'Ни один источник сейчас не отвечает'
  if (unavailable.value.length && stale.value.length) return 'Часть источников недоступна или показана из кэша'
  if (unavailable.value.length) return `Недоступно источников: ${unavailable.value.length} из ${total.value}`
  return `Из кэша показано источников: ${stale.value.length}`
})
const statusLabel = (s: string) => (s === 'unavailable' ? 'Недоступен' : 'Показан из кэша')
</script>

<template>
  <section
    v-if="news.unavailableSources.length"
    class="rounded-[28px] bg-warn-soft px-6 py-5 sm:px-8"
    role="status"
    data-testid="source-alert"
  >
    <div class="flex items-start gap-4">
      <TriangleAlert :size="22" class="mt-0.5 flex-none text-warn" />
      <div class="min-w-0 flex-1">
        <p class="text-[16px] font-semibold tracking-tight text-ink">{{ headline }}</p>
        <p class="mt-1 text-[14px] leading-relaxed text-ink-2">
          Мы не подставляем выдуманные статьи вместо недоступных лент — вы видите только то, что реально получено.
        </p>
        <div class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1">
          <button type="button" class="inline-flex items-center gap-1 text-[14px] font-semibold text-accent" :aria-expanded="open" @click="open = !open">
            Подробности
            <ChevronDown :size="16" class="transition-transform duration-500" :class="{ 'rotate-180': open }" />
          </button>
          <RouterLink to="/news/sources" class="text-[14px] font-semibold text-accent">Управлять источниками</RouterLink>
        </div>
        <Transition name="fade">
          <ul v-if="open" class="mt-4 space-y-2.5">
            <li v-for="s in news.unavailableSources" :key="s.id" class="text-[14px] leading-snug">
              <span class="font-semibold text-ink">{{ s.name }}</span>
              <span class="text-ink-2"> — {{ statusLabel(s.status) }}</span>
              <span v-if="s.lastError" class="block text-[13px] break-words text-ink-2">{{ s.lastError }}</span>
            </li>
          </ul>
        </Transition>
      </div>
    </div>
  </section>
</template>
