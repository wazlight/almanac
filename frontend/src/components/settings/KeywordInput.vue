<script setup lang="ts">
import { ref } from 'vue'
import { Plus, X } from '@lucide/vue'

const props = defineProps<{ modelValue: string[]; max?: number }>()
const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()

const draft = ref('')
const limit = props.max ?? 12

function add() {
  const word = draft.value.trim().toLowerCase()
  if (!word) return
  if (props.modelValue.length < limit && !props.modelValue.includes(word)) {
    emit('update:modelValue', [...props.modelValue, word])
  }
  draft.value = ''
}

function remove(word: string) {
  emit(
    'update:modelValue',
    props.modelValue.filter((w) => w !== word),
  )
}
</script>

<template>
  <div>
    <div class="flex gap-3">
      <input
        v-model="draft"
        type="text"
        class="field"
        placeholder="Например: космос, Go, шахматы"
        aria-label="Свое ключевое слово"
        maxlength="40"
        @keydown.enter.prevent="add"
      />
      <button type="button" class="icon-btn !h-[52px] !w-[52px]" aria-label="Добавить слово" @click="add">
        <Plus :size="20" />
      </button>
    </div>
    <TransitionGroup v-if="modelValue.length" name="rise" tag="ul" class="relative mt-4 flex flex-wrap gap-2">
      <li v-for="w in modelValue" :key="w">
        <button
          type="button"
          class="inline-flex min-h-[40px] items-center gap-2 rounded-full bg-surface-2 pr-3 pl-4 text-[15px] font-medium text-ink transition-colors hover:bg-surface-3"
          :aria-label="`Убрать «${w}»`"
          @click="remove(w)"
        >
          {{ w }}
          <X :size="14" class="text-ink-3" />
        </button>
      </li>
    </TransitionGroup>
  </div>
</template>
