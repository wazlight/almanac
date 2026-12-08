<script setup lang="ts">
defineProps<{ title: string; subtitle?: string }>()
</script>

<template>
  <header class="flex flex-col gap-5 sm:flex-row sm:items-end sm:justify-between">
    <div class="min-w-0">
      <h1 class="text-[34px] leading-[1.05] font-bold tracking-[-0.03em] text-ink sm:text-[48px]">
        {{ title }}
      </h1>
      <p v-if="subtitle" class="mt-3 max-w-xl text-[17px] leading-relaxed text-ink-2">
        {{ subtitle }}
      </p>
    </div>
    <div v-if="$slots.default" class="flex flex-none items-center gap-3">
      <slot />
    </div>
  </header>
</template>
