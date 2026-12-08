<script setup lang="ts">
import { onBeforeUnmount, watch } from 'vue'

const props = defineProps<{ open: boolean; title: string; wide?: boolean }>()
const emit = defineEmits<{ close: [] }>()

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape') emit('close')
}

watch(
  () => props.open,
  (open) => {
    if (open) window.addEventListener('keydown', onKey)
    else window.removeEventListener('keydown', onKey)
  },
  { immediate: true },
)
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <Teleport to="body">
    <Transition name="sheet">
      <div
        v-if="open"
        class="sheet-root fixed inset-0 z-50 flex items-end justify-center sm:items-center sm:p-6"
        @click.self="emit('close')"
      >
        <div class="sheet-backdrop absolute inset-0" @click="emit('close')" />
        <section
          role="dialog"
          aria-modal="true"
          :aria-label="title"
          class="sheet-panel relative max-h-[88vh] w-full overflow-y-auto rounded-t-[32px] bg-surface p-7 sm:rounded-[32px] sm:p-9"
          :class="wide ? 'sm:max-w-2xl' : 'sm:max-w-md'"
        >
          <slot />
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.sheet-backdrop {
  background: rgba(0, 0, 0, 0.32);
  -webkit-backdrop-filter: blur(14px);
  backdrop-filter: blur(14px);
}
.sheet-panel {
  box-shadow: var(--shadow-float);
  padding-bottom: max(1.75rem, env(safe-area-inset-bottom));
}
.sheet-enter-active .sheet-backdrop,
.sheet-leave-active .sheet-backdrop {
  transition: opacity 0.5s var(--ease-soft);
}
.sheet-enter-active .sheet-panel {
  transition:
    transform 0.7s var(--ease-soft),
    opacity 0.5s var(--ease-soft);
}
.sheet-leave-active .sheet-panel {
  transition:
    transform 0.35s var(--ease-out),
    opacity 0.3s var(--ease-out);
}
.sheet-enter-from .sheet-backdrop,
.sheet-leave-to .sheet-backdrop {
  opacity: 0;
}
.sheet-enter-from .sheet-panel,
.sheet-leave-to .sheet-panel {
  opacity: 0;
  transform: translateY(40px) scale(0.98);
}
</style>
