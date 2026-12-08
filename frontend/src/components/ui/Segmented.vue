<script setup lang="ts" generic="T extends string | number">
import { computed } from 'vue'

const props = defineProps<{
  modelValue: T
  options: { value: T; label: string }[]
  label?: string
}>()
const emit = defineEmits<{ 'update:modelValue': [value: T] }>()

const index = computed(() =>
  Math.max(0, props.options.findIndex((o) => o.value === props.modelValue)),
)
</script>

<template>
  <div
    role="radiogroup"
    :aria-label="label"
    class="seg relative grid w-full rounded-full p-1"
    :style="{ gridTemplateColumns: `repeat(${options.length}, minmax(0, 1fr))` }"
  >
    <span
      class="seg-thumb"
      aria-hidden="true"
      :style="{
        width: `calc((100% - 8px) / ${options.length})`,
        transform: `translateX(${index * 100}%)`,
      }"
    />
    <button
      v-for="o in options"
      :key="String(o.value)"
      type="button"
      role="radio"
      :aria-checked="o.value === modelValue"
      class="seg-btn"
      :class="{ 'is-on': o.value === modelValue }"
      @click="emit('update:modelValue', o.value)"
    >
      {{ o.label }}
    </button>
  </div>
</template>

<style scoped>
.seg {
  background: var(--control);
  transition: background-color 0.6s var(--ease-soft);
}
:global(.dark) .seg {
  background: var(--surface-2);
}
.seg-thumb {
  position: absolute;
  top: 4px;
  bottom: 4px;
  left: 4px;
  border-radius: 9999px;
  background: var(--surface);
  box-shadow:
    0 1px 3px rgba(0, 0, 0, 0.12),
    0 4px 12px rgba(0, 0, 0, 0.06);
  transition:
    transform 0.55s var(--ease-soft),
    background-color 0.6s var(--ease-soft);
}
:global(.dark) .seg-thumb {
  background: var(--surface-3);
  box-shadow: none;
}
.seg-btn {
  position: relative;
  min-height: 44px;
  padding: 0 0.75rem;
  border: 0;
  border-radius: 9999px;
  background: transparent;
  color: var(--ink-2);
  font-size: 0.9375rem;
  font-weight: 600;
  letter-spacing: -0.01em;
  transition: color 0.4s var(--ease-soft);
}
.seg-btn.is-on {
  color: var(--ink);
}
</style>
