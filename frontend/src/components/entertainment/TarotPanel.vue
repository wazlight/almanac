<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useCalendarStore } from '@/stores/calendar'
import { useEntertainmentStore } from '@/stores/entertainment'
import { useToastStore } from '@/stores/toast'
import { formatShortTime } from '@/utils/date'
import type { TarotDrawView } from '@/api/types'
import TarotCard from './TarotCard.vue'

const calendar = useCalendarStore()
const ent = useEntertainmentStore()
const toast = useToastStore()

const draws = computed(() => ent.bundle?.tarotDraws ?? [])
const limit = computed(() => ent.bundle?.tarotLimit ?? 0)
const limitReached = computed(() => limit.value > 0 && draws.value.length >= limit.value)

const shown = ref<TarotDrawView | null>(null)
const flipped = ref(false)
const swapping = ref(false)
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))

watch(
  () => ent.bundle?.date,
  () => {
    // Switching dates restores the persisted state instantly: no animation, no new draw.
    const last = draws.value[draws.value.length - 1] ?? null
    shown.value = last
    flipped.value = !!last
  },
  { immediate: true },
)

async function reveal(next: TarotDrawView) {
  if (swapping.value) return
  swapping.value = true
  if (flipped.value) {
    flipped.value = false
    await sleep(520)
  }
  shown.value = next
  await nextTick()
  await new Promise((r) => requestAnimationFrame(() => r(null)))
  flipped.value = true
  swapping.value = false
}

async function draw() {
  if (ent.drawingTarot || swapping.value) return
  try {
    const d = await ent.drawTarot(calendar.selectedDate)
    await reveal(d)
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось вытянуть карту', undefined, 'danger')
  }
}
</script>

<template>
  <div class="grid gap-8 lg:grid-cols-[auto_minmax(0,1fr)] lg:gap-14">
    <div class="flex flex-col items-center">
      <TarotCard :card="shown?.card ?? null" :reversed="shown?.reversed ?? false" :flipped="flipped" />
    </div>

    <div class="flex min-w-0 flex-col justify-center">
      <Transition name="fade" mode="out-in">
        <div v-if="shown && flipped" :key="shown.id" data-testid="tarot-reading">
          <p class="eyebrow">{{ shown.orientation }}</p>
          <h3 class="mt-1 text-[34px] leading-tight font-bold tracking-[-0.03em] text-ink">
            {{ shown.card.roman }} · {{ shown.card.name }}
          </h3>
          <p class="mt-5 text-[18px] leading-relaxed text-ink">{{ shown.activeText }}</p>
          <div class="inner-card mt-6 px-6 py-5">
            <p class="eyebrow">Вопрос для размышления</p>
            <p class="mt-1.5 text-[16px] leading-relaxed text-ink">{{ shown.card.question }}</p>
          </div>
        </div>
        <div v-else-if="!draws.length" key="empty">
          <h3 class="text-[34px] leading-tight font-bold tracking-[-0.03em] text-ink">Карта дня</h3>
          <p class="mt-4 max-w-md text-[17px] leading-relaxed text-ink-2">
            Сделайте вдох и задайте себе вопрос. Когда будете готовы — вытяните карту.
          </p>
        </div>
        <div v-else key="wait" class="min-h-[120px]" />
      </Transition>

      <div class="mt-8 flex flex-wrap items-center gap-4">
        <button type="button" class="btn btn-primary min-w-[200px]" :disabled="ent.drawingTarot || swapping || limitReached" @click="draw">
          {{ ent.drawingTarot ? 'Тасуем…' : draws.length ? 'Вытянуть ещё карту' : 'Вытянуть карту' }}
        </button>
        <p v-if="limit > 0" class="text-[14px] text-ink-2" data-testid="tarot-counter">
          Вытянуто {{ draws.length }} из {{ limit }}
        </p>
      </div>
      <p class="mt-4 max-w-lg text-[14px] leading-relaxed text-ink-2" data-testid="tarot-rule">
        {{ ent.bundle?.tarotRule }}
      </p>

      <div v-if="draws.length > 1" class="mt-8">
        <p class="eyebrow mb-3">Карты этого дня</p>
        <div class="flex flex-wrap gap-3">
          <button
            v-for="d in draws"
            :key="d.id"
            type="button"
            class="hist"
            :class="{ 'is-on': shown?.id === d.id }"
            @click="reveal(d)"
          >
            <span class="text-[15px] font-bold">{{ d.card.roman }}</span>
            <span class="text-[13px]">{{ d.card.name }}</span>
            <span class="text-[12px] opacity-60">{{ formatShortTime(d.drawnAt) }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.hist {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  padding: 12px 18px;
  border: 1.5px solid transparent;
  border-radius: 20px;
  background: var(--surface-2);
  color: var(--ink);
  text-align: left;
  transition:
    background-color 0.4s var(--ease-soft),
    border-color 0.4s var(--ease-soft),
    transform 0.4s var(--ease-out);
}
.hist:hover {
  background: var(--surface-3);
}
.hist:active {
  transform: scale(0.97);
}
.hist.is-on {
  border-color: var(--accent);
  color: var(--accent);
  background: var(--accent-soft);
}
</style>
