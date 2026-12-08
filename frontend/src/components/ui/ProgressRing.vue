<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{ ratio: number; size?: number; stroke?: number }>(),
  { size: 120, stroke: 10 },
)

const radius = computed(() => (props.size - props.stroke) / 2)
const circumference = computed(() => 2 * Math.PI * radius.value)
const offset = computed(
  () => circumference.value * (1 - Math.min(1, Math.max(0, props.ratio))),
)
</script>

<template>
  <svg :width="size" :height="size" :viewBox="`0 0 ${size} ${size}`" class="progress-ring" aria-hidden="true">
    <circle
      :cx="size / 2"
      :cy="size / 2"
      :r="radius"
      fill="none"
      :stroke-width="stroke"
      class="ring-track"
    />
    <circle
      :cx="size / 2"
      :cy="size / 2"
      :r="radius"
      fill="none"
      :stroke-width="stroke"
      stroke-linecap="round"
      class="ring-bar"
      :stroke-dasharray="circumference"
      :stroke-dashoffset="offset"
      :transform="`rotate(-90 ${size / 2} ${size / 2})`"
    />
  </svg>
</template>

<style scoped>
.ring-track {
  stroke: var(--surface-3);
}
.ring-bar {
  stroke: var(--accent);
  transition: stroke-dashoffset 1.1s var(--ease-soft);
}
</style>
