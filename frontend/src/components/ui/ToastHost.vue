<script setup lang="ts">
import { useToastStore } from '@/stores/toast'

const toast = useToastStore()
</script>

<template>
  <div
    class="pointer-events-none fixed inset-x-0 z-[60] flex flex-col items-center gap-3 px-4"
    style="bottom: calc(112px + env(safe-area-inset-bottom))"
    aria-live="polite"
  >
    <TransitionGroup name="toast" tag="div" class="flex w-full flex-col items-center gap-3">
      <button
        v-for="t in toast.items"
        :key="t.id"
        type="button"
        class="toast pointer-events-auto max-w-md rounded-[24px] px-6 py-4 text-left"
        :class="{ 'is-danger': t.tone === 'danger', 'is-warn': t.tone === 'warn' }"
        @click="toast.dismiss(t.id)"
      >
        <p class="text-[15px] font-semibold leading-snug">{{ t.message }}</p>
        <p v-if="t.detail" class="mt-1 text-[13px] leading-snug opacity-70">{{ t.detail }}</p>
      </button>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toast {
  border: 1px solid var(--dock-line);
  background: var(--dock-bg);
  color: var(--ink);
  box-shadow: var(--shadow-float);
  -webkit-backdrop-filter: blur(28px) saturate(180%);
  backdrop-filter: blur(28px) saturate(180%);
}
.toast.is-danger {
  color: var(--danger);
}
.toast.is-warn {
  color: var(--warn);
}
.toast-enter-active {
  transition:
    opacity 0.5s var(--ease-soft),
    transform 0.6s var(--ease-soft);
}
.toast-leave-active {
  transition:
    opacity 0.3s var(--ease-out),
    transform 0.3s var(--ease-out);
  position: absolute;
}
.toast-enter-from {
  opacity: 0;
  transform: translateY(20px) scale(0.96);
}
.toast-leave-to {
  opacity: 0;
  transform: scale(0.96);
}
.toast-move {
  transition: transform 0.5s var(--ease-soft);
}
</style>
