<script setup lang="ts">
import { Check } from '@lucide/vue'
import type { TopicInfo } from '@/api/types'

const props = defineProps<{ topics: TopicInfo[]; modelValue: string[] }>()
const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()

function toggle(slug: string) {
  const set = new Set(props.modelValue)
  if (set.has(slug)) set.delete(slug)
  else set.add(slug)
  emit(
    'update:modelValue',
    props.topics.map((t) => t.slug).filter((s) => set.has(s)),
  )
}
</script>

<template>
  <div class="grid grid-cols-2 gap-3 sm:grid-cols-3" role="group" aria-label="Интересы">
    <button
      v-for="t in topics"
      :key="t.slug"
      type="button"
      class="topic"
      :class="{ 'is-on': modelValue.includes(t.slug) }"
      :aria-pressed="modelValue.includes(t.slug)"
      @click="toggle(t.slug)"
    >
      <span class="topic-label">{{ t.label }}</span>
      <span class="topic-check" aria-hidden="true"><Check :size="14" :stroke-width="3" /></span>
    </button>
  </div>
</template>

<style scoped>
.topic {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  min-height: 64px;
  padding: 0 1.125rem 0 1.25rem;
  border: 1.5px solid transparent;
  border-radius: 22px;
  background: var(--surface-2);
  color: var(--ink);
  text-align: left;
  font-size: 1rem;
  font-weight: 600;
  letter-spacing: -0.01em;
  transition:
    background-color 0.4s var(--ease-soft),
    border-color 0.4s var(--ease-soft),
    transform 0.4s var(--ease-out);
}
.topic:hover {
  background: var(--surface-3);
}
.topic:active {
  transform: scale(0.97);
}
.topic.is-on {
  background: var(--accent-soft);
  border-color: var(--accent);
  color: var(--accent);
}
.topic-check {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 22px;
  height: 22px;
  border-radius: 9999px;
  background: var(--accent);
  color: var(--accent-ink);
  opacity: 0;
  transform: scale(0.4);
  transition:
    opacity 0.35s var(--ease-soft),
    transform 0.5s var(--ease-out);
}
.topic.is-on .topic-check {
  opacity: 1;
  transform: scale(1);
}
</style>
