<script setup lang="ts">
import { TriangleAlert } from '@lucide/vue'

withDefaults(defineProps<{ message: string; title?: string; retryLabel?: string }>(), {
  title: 'Что-то пошло не так',
  retryLabel: 'Повторить',
})
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div role="alert" class="tile flex flex-col items-center px-8 py-14 text-center">
    <div class="mb-5 flex h-16 w-16 items-center justify-center rounded-full bg-danger-soft text-danger">
      <TriangleAlert :size="28" :stroke-width="1.8" />
    </div>
    <h3 class="text-[22px] font-semibold tracking-tight text-ink">{{ title }}</h3>
    <p class="mt-2 max-w-md text-[15px] leading-relaxed text-ink-2">{{ message }}</p>
    <button type="button" class="btn btn-primary mt-7" @click="emit('retry')">
      {{ retryLabel }}
    </button>
  </div>
</template>
