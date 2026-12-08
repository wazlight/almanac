<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { ListChecks, Plus } from '@lucide/vue'
import type { Habit } from '@/api/types'
import { useCalendarStore } from '@/stores/calendar'
import { useToastStore } from '@/stores/toast'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import HabitHistorySheet from './HabitHistorySheet.vue'
import HabitRow from './HabitRow.vue'

defineProps<{ manage?: boolean }>()

const calendar = useCalendarStore()
const toast = useToastStore()

const adding = ref(false)
const newTitle = ref('')
const addError = ref('')
const addInput = ref<HTMLInputElement | null>(null)
const pendingDelete = ref<Habit | null>(null)

function fail(e: unknown, fallback: string) {
  toast.push(e instanceof Error ? e.message : fallback, undefined, 'danger')
}

async function openAdd() {
  adding.value = true
  addError.value = ''
  await nextTick()
  addInput.value?.focus()
}

async function submitNew() {
  const title = newTitle.value.trim()
  if (!title) {
    addError.value = 'Введите название привычки'
    return
  }
  try {
    await calendar.createHabit(title, 'general')
    newTitle.value = ''
    adding.value = false
    addError.value = ''
  } catch (e: unknown) {
    addError.value = e instanceof Error ? e.message : 'Не удалось создать привычку'
  }
}

async function toggle(habit: Habit) {
  try {
    await calendar.toggleHabit(habit.id, !habit.completed)
  } catch (e: unknown) {
    fail(e, 'Не удалось сохранить отметку')
  }
}

async function rename(habit: Habit, title: string) {
  try {
    await calendar.updateHabit(habit.id, title, habit.category)
  } catch (e: unknown) {
    fail(e, 'Не удалось переименовать')
  }
}

async function confirmDelete() {
  const habit = pendingDelete.value
  pendingDelete.value = null
  if (!habit) return
  try {
    await calendar.deleteHabit(habit.id)
    toast.push('Привычка удалена', habit.title)
  } catch (e: unknown) {
    fail(e, 'Не удалось удалить')
  }
}

async function openHistory(habit: Habit) {
  try {
    await calendar.openHistory(habit.id)
  } catch (e: unknown) {
    fail(e, 'Не удалось загрузить историю')
  }
}
</script>

<template>
  <div>
    <div v-if="calendar.loadingHabits && !calendar.habitsSummary" class="space-y-3" aria-busy="true">
      <div v-for="i in 3" :key="i" class="skeleton h-[72px] !rounded-[22px]" />
    </div>

    <template v-else>
      <TransitionGroup
        v-if="calendar.habitsSummary?.habits.length"
        name="rise"
        tag="div"
        class="relative space-y-3"
        data-testid="habit-list"
      >
        <HabitRow
          v-for="h in calendar.habitsSummary.habits"
          :key="h.id"
          :habit="h"
          :manage="!!manage"
          @toggle="toggle"
          @rename="rename"
          @remove="pendingDelete = $event"
          @history="openHistory"
        />
      </TransitionGroup>

      <EmptyState
        v-else-if="!adding"
        title="Пока нет привычек"
        text="Начните с одной маленькой — например, стакан воды утром."
      >
        <template #icon><ListChecks :size="28" :stroke-width="1.6" /></template>
      </EmptyState>

      <div class="mt-4">
        <Transition name="fade" mode="out-in">
          <form v-if="adding" key="form" class="inner-card p-4 sm:p-5" @submit.prevent="submitNew">
            <label for="new-habit" class="sr-only">Название привычки</label>
            <input
              id="new-habit"
              ref="addInput"
              v-model="newTitle"
              class="field !bg-surface"
              placeholder="Название привычки"
              maxlength="80"
              :aria-invalid="addError ? 'true' : 'false'"
              @keydown.esc="adding = false"
            />
            <p v-if="addError" class="mt-2 px-2 text-[14px] font-medium text-danger" role="alert">{{ addError }}</p>
            <div class="mt-3 flex gap-3">
              <button type="submit" class="btn btn-primary btn-sm flex-1">Добавить</button>
              <button type="button" class="btn btn-secondary btn-sm" @click="adding = false">Отмена</button>
            </div>
          </form>
          <button v-else key="btn" type="button" class="btn btn-secondary w-full" @click="openAdd">
            <Plus :size="18" /> Новая привычка
          </button>
        </Transition>
      </div>
    </template>

    <ConfirmDialog
      :open="!!pendingDelete"
      title="Удалить привычку?"
      :message="`«${pendingDelete?.title ?? ''}» и вся её история отметок будут удалены без возможности восстановления.`"
      confirm-label="Удалить"
      danger
      @confirm="confirmDelete"
      @cancel="pendingDelete = null"
    />
    <HabitHistorySheet v-if="manage" />
  </div>
</template>
