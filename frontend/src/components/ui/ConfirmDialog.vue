<script setup lang="ts">
import Sheet from './Sheet.vue'

withDefaults(
  defineProps<{
    open: boolean
    title: string
    message: string
    confirmLabel?: string
    cancelLabel?: string
    danger?: boolean
    busy?: boolean
  }>(),
  { confirmLabel: 'Подтвердить', cancelLabel: 'Отмена', danger: false, busy: false },
)
const emit = defineEmits<{ confirm: []; cancel: [] }>()
</script>

<template>
  <Sheet :open="open" :title="title" @close="emit('cancel')">
    <h2 class="text-[26px] leading-tight font-bold tracking-tight text-ink">{{ title }}</h2>
    <p class="mt-3 text-[16px] leading-relaxed text-ink-2">{{ message }}</p>
    <div class="mt-8 flex flex-col gap-3 sm:flex-row-reverse">
      <button
        type="button"
        class="btn flex-1"
        :class="danger ? 'btn-danger' : 'btn-primary'"
        :disabled="busy"
        @click="emit('confirm')"
      >
        {{ confirmLabel }}
      </button>
      <button type="button" class="btn btn-secondary flex-1" @click="emit('cancel')">
        {{ cancelLabel }}
      </button>
    </div>
  </Sheet>
</template>
