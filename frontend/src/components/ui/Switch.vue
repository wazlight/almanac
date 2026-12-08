<script setup lang="ts">
defineProps<{ modelValue: boolean; label: string; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean] }>()
</script>

<template>
  <button
    type="button"
    role="switch"
    :aria-checked="modelValue"
    :aria-label="label"
    :disabled="disabled"
    class="sw"
    :class="{ 'is-on': modelValue }"
    @click="emit('update:modelValue', !modelValue)"
  >
    <span class="sw-knob" />
  </button>
</template>

<style scoped>
.sw {
  position: relative;
  flex: none;
  width: 56px;
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: 9999px;
  background: var(--surface-3);
  transition: background-color 0.45s var(--ease-soft);
}
.sw:disabled {
  opacity: 0.4;
}
.sw.is-on {
  background: var(--accent);
}
.sw-knob {
  position: absolute;
  top: 3px;
  left: 3px;
  width: 26px;
  height: 26px;
  border-radius: 9999px;
  background: #fff;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.25);
  transition: transform 0.5s var(--ease-soft);
}
.sw.is-on .sw-knob {
  transform: translateX(24px);
}
</style>
