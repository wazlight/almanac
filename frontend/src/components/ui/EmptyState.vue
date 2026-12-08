<script setup lang="ts">
defineProps<{ title: string; text?: string }>()
</script>

<template>
  <div class="flex flex-col items-center px-6 py-14 text-center">
    <div v-if="$slots.icon" class="mb-5 flex h-16 w-16 items-center justify-center rounded-full bg-surface-2 text-ink-2">
      <slot name="icon" />
    </div>
    <h3 class="text-[20px] font-semibold tracking-tight text-ink">{{ title }}</h3>
    <p v-if="text" class="mt-2 max-w-sm text-[15px] leading-relaxed text-ink-2">{{ text }}</p>
    <div v-if="$slots.default" class="mt-6"><slot /></div>
  </div>
</template>
