<script setup lang="ts">
import { computed } from 'vue'
import { Trash2 } from '@lucide/vue'
import type { NewsSource } from '@/api/types'
import { formatRelativeTime } from '@/utils/date'
import Switch from '@/components/ui/Switch.vue'

const props = defineProps<{ source: NewsSource }>()
const emit = defineEmits<{ toggle: [source: NewsSource, enabled: boolean]; remove: [source: NewsSource] }>()

const STATUS = {
  ok: 'Работает',
  stale_cache: 'Показан из кэша',
  unavailable: 'Недоступен',
  pending: 'Ожидает первой загрузки',
} as const
const statusText = computed(() => STATUS[props.source.status] ?? props.source.status)
const host = computed(() => {
  try {
    return new URL(props.source.url).host
  } catch {
    return props.source.url
  }
})
</script>

<template>
  <div class="flex items-start gap-4 px-6 py-5 sm:px-9" :data-source-id="source.id">
    <div class="min-w-0 flex-1" :class="{ 'opacity-55': !source.enabled }">
      <p class="truncate text-[17px] font-semibold tracking-tight text-ink">{{ source.name }}</p>
      <p class="mt-0.5 truncate text-[13px] text-ink-2">
        {{ host }} · {{ source.lang.toUpperCase() }} · {{ source.topicLabel }}
      </p>
      <p class="mt-2 flex flex-wrap items-center gap-x-2 text-[14px]">
        <span class="inline-flex items-center gap-2 font-medium" :class="{
          'text-ink': source.status === 'ok' || source.status === 'pending',
          'text-warn': source.status === 'stale_cache',
          'text-danger': source.status === 'unavailable',
        }">
          <span class="dot" :class="`dot-${source.status}`" />
          {{ source.enabled ? statusText : 'Выключен' }}
        </span>
        <template v-if="source.enabled && source.status !== 'pending'">
          <span class="text-ink-3" aria-hidden="true">·</span>
          <span class="text-ink-2">статей: {{ source.articleCount }}</span>
          <template v-if="source.lastOkAt">
            <span class="text-ink-3" aria-hidden="true">·</span>
            <span class="text-ink-2">обновлён {{ formatRelativeTime(source.lastOkAt) }}</span>
          </template>
        </template>
      </p>
      <p v-if="source.lastError && source.status !== 'ok'" class="mt-2 text-[13px] leading-snug break-words text-ink-2">
        Ошибка: {{ source.lastError }}
      </p>
    </div>
    <div class="flex flex-none items-center gap-3 pt-0.5">
      <button v-if="source.isCustom" type="button" class="icon-btn" :aria-label="`Удалить ${source.name}`" @click="emit('remove', source)">
        <Trash2 :size="18" />
      </button>
      <Switch :model-value="source.enabled" :label="`Источник ${source.name}`" @update:model-value="emit('toggle', source, $event)" />
    </div>
  </div>
</template>

<style scoped>
.dot {
  width: 8px;
  height: 8px;
  border-radius: 9999px;
  background: var(--ink-3);
}
.dot-ok {
  background: var(--accent);
}
.dot-stale_cache {
  background: var(--warn);
}
.dot-unavailable {
  background: var(--danger);
}
</style>
