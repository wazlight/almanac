<script setup lang="ts">
import { computed } from 'vue'
import type { WeightEntry } from '@/api/types'

const props = defineProps<{ weight: WeightEntry }>()

const LIMIT: Record<string, number> = { topic: 2.5, source: 2, keyword: 1, muted_source: 2 }
const limit = computed(() => LIMIT[props.weight.kind] ?? 2.5)
const fmt = (n: number) => (n > 0 ? '+' : n < 0 ? '−' : '') + Math.abs(n).toFixed(2)
const pct = (n: number) => Math.min(50, (Math.abs(n) / limit.value) * 50)
const fill = computed(() => ({
  width: `${pct(props.weight.current)}%`,
  [props.weight.current >= 0 ? 'left' : 'right']: '50%',
}))
const mark = computed(() => ({ left: `${50 + (Math.max(-limit.value, Math.min(limit.value, props.weight.initial)) / limit.value) * 50}%` }))
</script>

<template>
  <li class="py-4">
    <div class="flex items-baseline justify-between gap-4">
      <p class="min-w-0 truncate text-[16px] font-semibold tracking-tight text-ink">{{ weight.label }}</p>
      <p class="flex-none text-[14px] tabular-nums text-ink-2">
        {{ fmt(weight.initial) }} <span aria-hidden="true">→</span><span class="sr-only">на</span>
        <span class="font-bold text-ink">{{ fmt(weight.current) }}</span>
      </p>
    </div>
    <div class="bar mt-3" role="img" :aria-label="`${weight.label}: было ${fmt(weight.initial)}, стало ${fmt(weight.current)}`">
      <span class="axis" />
      <span class="fill" :class="weight.current >= 0 ? 'is-pos' : 'is-neg'" :style="fill" />
      <span class="mark" :style="mark" title="Начальное значение" />
    </div>
  </li>
</template>

<style scoped>
.bar {
  position: relative;
  height: 10px;
  border-radius: 9999px;
  background: var(--surface-2);
}
.axis {
  position: absolute;
  left: 50%;
  top: -3px;
  bottom: -3px;
  width: 2px;
  margin-left: -1px;
  border-radius: 2px;
  background: var(--ink-3);
  opacity: 0.5;
}
.fill {
  position: absolute;
  top: 0;
  bottom: 0;
  border-radius: 9999px;
  transition: width 0.9s var(--ease-soft);
}
.fill.is-pos {
  background: var(--accent);
}
.fill.is-neg {
  background: var(--ink-3);
}
.mark {
  position: absolute;
  top: -2px;
  width: 4px;
  height: 14px;
  margin-left: -2px;
  border-radius: 2px;
  background: var(--ink);
}
</style>
