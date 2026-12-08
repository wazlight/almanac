<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useCalendarStore } from '@/stores/calendar'
import { useEntertainmentStore } from '@/stores/entertainment'
import { useToastStore } from '@/stores/toast'
import { formatShortTime } from '@/utils/date'
import Segmented from '@/components/ui/Segmented.vue'
import DiceStage from './DiceStage.vue'

const calendar = useCalendarStore()
const ent = useEntertainmentStore()
const toast = useToastStore()

const rolls = computed(() => ent.bundle?.diceRolls ?? [])
const latest = computed(() => rolls.value[0] ?? null)

const sides = ref<6 | 20>(6)
const prompt = ref('')
const rollKey = ref(0)
const shownValue = ref<number | null>(null)
const resultNote = ref('')

const sideOptions = [
  { value: 6 as const, label: 'Куб · d6' },
  { value: 20 as const, label: 'Двадцатигранник · d20' },
]

watch(
  () => ent.bundle?.date,
  () => {
    const l = latest.value
    sides.value = l && (l.sides === 6 || l.sides === 20) ? l.sides : 6
    shownValue.value = l ? l.value : null
    resultNote.value = l ? l.note : ''
  },
  { immediate: true },
)

// The resting die only shows a value for the die type that was actually rolled last.
const stageValue = computed(() => {
  const l = latest.value
  if (shownValue.value === null) return null
  return l && l.sides === sides.value ? shownValue.value : null
})

async function roll() {
  if (ent.rollingDice) return
  try {
    const r = await ent.rollDice(calendar.selectedDate, sides.value, prompt.value.trim())
    shownValue.value = r.value
    resultNote.value = r.note
    rollKey.value++
    prompt.value = ''
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось бросить кости', undefined, 'danger')
  }
}
</script>

<template>
  <div>
    <div class="mx-auto max-w-md">
      <Segmented v-model="sides" :options="sideOptions" label="Тип кости" />
    </div>

    <DiceStage class="mt-4" :sides="sides" :value="stageValue" :roll-key="rollKey" />

    <div class="mx-auto -mt-1 min-h-[104px] max-w-lg text-center" aria-live="polite">
      <Transition name="fade" mode="out-in">
        <div v-if="stageValue !== null && latest" :key="latest.id" data-testid="dice-result">
          <p class="text-[56px] leading-none font-bold tracking-[-0.04em] text-ink">{{ stageValue }}</p>
          <p v-if="resultNote" class="mt-3 text-[16px] leading-relaxed text-ink-2">{{ resultNote }}</p>
        </div>
        <p v-else key="idle" class="pt-4 text-[17px] text-ink-2">Бросьте кость — результат появится здесь.</p>
      </Transition>
    </div>

    <form class="mx-auto mt-6 flex max-w-lg flex-col gap-3 sm:flex-row" @submit.prevent="roll">
      <input
        v-model="prompt"
        class="field"
        maxlength="120"
        placeholder="Вопрос или задача · необязательно"
        aria-label="Вопрос или задача к броску"
      />
      <button type="submit" class="btn btn-primary sm:min-w-[160px]" :disabled="ent.rollingDice">
        {{ ent.rollingDice ? 'Бросаем…' : 'Бросить' }}
      </button>
    </form>
    <p class="mx-auto mt-4 max-w-lg text-center text-[14px] leading-relaxed text-ink-2" data-testid="dice-rule">
      {{ ent.bundle?.diceRule }}
    </p>

    <div v-if="rolls.length" class="mx-auto mt-10 max-w-lg">
      <p class="eyebrow mb-3 px-2">Броски этого дня</p>
      <TransitionGroup name="rise" tag="ul" class="relative space-y-2">
        <li v-for="r in rolls" :key="r.id" class="inner-card flex items-center gap-4 px-5 py-3.5">
          <span class="w-14 flex-none text-[13px] font-semibold text-ink-2">d{{ r.sides }}</span>
          <span class="w-9 flex-none text-[24px] font-bold tracking-tight text-ink">{{ r.value }}</span>
          <span class="min-w-0 flex-1 truncate text-[14px] text-ink-2">{{ r.prompt || 'Без вопроса' }}</span>
          <span class="flex-none text-[13px] text-ink-3">{{ formatShortTime(r.rolledAt) }}</span>
        </li>
      </TransitionGroup>
    </div>
  </div>
</template>
