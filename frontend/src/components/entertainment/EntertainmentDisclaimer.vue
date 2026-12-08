<script setup lang="ts">
import { computed } from 'vue'
import { Info } from '@lucide/vue'

const STANDARD = 'Развлечение · не является прогнозом'
const props = defineProps<{ extra?: string }>()
// The server may extend the standard wording (e.g. "... или рекомендацией"); never weaken it.
const text = computed(() => (props.extra && props.extra.startsWith(STANDARD) ? props.extra : STANDARD))
</script>

<template>
  <div class="flex items-start gap-3 rounded-[22px] border border-line px-5 py-4" role="note" data-testid="entertainment-disclaimer">
    <Info :size="18" class="mt-0.5 flex-none text-ink-2" />
    <div>
      <p class="text-[15px] leading-snug font-semibold tracking-tight text-ink">{{ text }}</p>
    </div>
  </div>
</template>
