<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { Activity, Check, Flame, Pencil, Trash2, X } from '@lucide/vue'
import type { Habit } from '@/api/types'
import { pluralize } from '@/utils/date'

const props = defineProps<{ habit: Habit; manage: boolean }>()
const emit = defineEmits<{
  toggle: [habit: Habit]
  rename: [habit: Habit, title: string]
  remove: [habit: Habit]
  history: [habit: Habit]
}>()

const editing = ref(false)
const draft = ref('')
const input = ref<HTMLInputElement | null>(null)

async function startEdit() {
  draft.value = props.habit.title
  editing.value = true
  await nextTick()
  input.value?.focus()
  input.value?.select()
}
function commit() {
  const title = draft.value.trim()
  editing.value = false
  if (title && title !== props.habit.title) emit('rename', props.habit, title)
}
</script>

<template>
  <div class="habit inner-card flex items-center gap-4 px-4 py-3.5 sm:px-5" :class="{ 'is-done': habit.completed }">
    <button
      type="button"
      class="check"
      :class="{ 'is-on': habit.completed }"
      role="checkbox"
      :aria-checked="habit.completed"
      :aria-label="`${habit.title}: ${habit.completed ? 'выполнено' : 'не выполнено'}`"
      @click="emit('toggle', habit)"
    >
      <Check :size="20" :stroke-width="3" class="check-icon" />
    </button>

    <div class="min-w-0 flex-1">
      <form v-if="editing" class="flex items-center gap-2" @submit.prevent="commit">
        <input
          ref="input"
          v-model="draft"
          class="field !min-h-[44px]"
          maxlength="80"
          aria-label="Название привычки"
          @keydown.esc="editing = false"
        />
        <button type="submit" class="icon-btn" aria-label="Сохранить название"><Check :size="18" /></button>
        <button type="button" class="icon-btn" aria-label="Отмена" @click="editing = false"><X :size="18" /></button>
      </form>
      <template v-else>
        <p class="title line-clamp-2 text-[17px] leading-snug font-semibold tracking-tight text-ink break-words">{{ habit.title }}</p>
        <p v-if="habit.currentStreak > 0" class="mt-0.5 flex items-center gap-1.5 text-[13px] text-ink-2">
          <Flame :size="14" class="text-accent" />
          {{ habit.currentStreak }} {{ pluralize(habit.currentStreak, 'день', 'дня', 'дней') }} подряд
        </p>
        <p v-else class="mt-0.5 text-[13px] text-ink-3">Серия начнётся с первой отметки</p>
      </template>
    </div>

    <div v-if="manage && !editing" class="actions flex flex-none items-center gap-1">
      <button type="button" class="icon-btn" aria-label="История за 30 дней" @click="emit('history', habit)">
        <Activity :size="18" />
      </button>
      <button type="button" class="icon-btn" aria-label="Переименовать" @click="startEdit">
        <Pencil :size="18" />
      </button>
      <button type="button" class="icon-btn" aria-label="Удалить" @click="emit('remove', habit)">
        <Trash2 :size="18" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.habit {
  transition:
    background-color 0.6s var(--ease-soft),
    transform 0.5s var(--ease-out);
}
.title {
  transition:
    color 0.5s var(--ease-soft),
    opacity 0.5s var(--ease-soft);
}
.habit.is-done .title {
  opacity: 0.55;
}
.actions .icon-btn {
  width: 38px;
  height: 38px;
  background: transparent;
  color: var(--ink-2);
}
.actions .icon-btn:hover {
  background: var(--control);
  color: var(--ink);
}
.check {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 9999px;
  border: 2px solid var(--ink-3);
  background: transparent;
  color: transparent;
  transition:
    background-color 0.45s var(--ease-soft),
    border-color 0.45s var(--ease-soft),
    transform 0.5s var(--ease-out);
}
.check:hover {
  border-color: var(--accent);
}
.check:active {
  transform: scale(0.88);
}
.check.is-on {
  background: var(--accent);
  border-color: var(--accent);
  color: var(--accent-ink);
}
.check-icon {
  transform: scale(0.4);
  opacity: 0;
  transition:
    transform 0.55s var(--ease-out),
    opacity 0.3s var(--ease-soft);
}
.check.is-on .check-icon {
  transform: scale(1);
  opacity: 1;
}
</style>
