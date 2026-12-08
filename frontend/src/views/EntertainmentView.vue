<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useCalendarStore } from '@/stores/calendar'
import { useEntertainmentStore } from '@/stores/entertainment'
import DateStepper from '@/components/ui/DateStepper.vue'
import ErrorState from '@/components/ui/ErrorState.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import Segmented from '@/components/ui/Segmented.vue'
import DayPanel from '@/components/entertainment/DayPanel.vue'
import DicePanel from '@/components/entertainment/DicePanel.vue'
import EntertainmentDisclaimer from '@/components/entertainment/EntertainmentDisclaimer.vue'
import TarotPanel from '@/components/entertainment/TarotPanel.vue'

const calendar = useCalendarStore()
const ent = useEntertainmentStore()

type Tab = 'day' | 'tarot' | 'dice'
const tab = ref<Tab>('day')
const tabs = [
  { value: 'day' as const, label: 'День' },
  { value: 'tarot' as const, label: 'Таро' },
  { value: 'dice' as const, label: 'Кости' },
]
const hasBundle = computed(() => !!ent.bundle)

const load = () => ent.load(calendar.selectedDate)
watch(() => calendar.selectedDate, load)
onMounted(load)
</script>

<template>
  <div>
    <PageHeader title="Досуг" subtitle="Спокойное место для небольших ритуалов. Всё привязано к выбранному дню." />

    <div class="mt-8"><DateStepper /></div>

    <div class="mt-8 flex flex-col gap-4">
      <div class="max-w-md"><Segmented v-model="tab" :options="tabs" label="Раздел досуга" /></div>
      <EntertainmentDisclaimer :extra="ent.bundle?.disclaimer" />
    </div>

    <div class="mt-8">
      <div v-if="ent.loading && !hasBundle" class="tile space-y-4 p-10" aria-busy="true">
        <div class="skeleton h-4 w-32" />
        <div class="skeleton h-10 w-full" />
        <div class="skeleton h-10 w-2/3" />
      </div>
      <ErrorState v-else-if="ent.error && !hasBundle" :message="ent.error" @retry="load" />
      <div v-else-if="hasBundle" class="relative">
        <Transition name="fade" mode="out-in">
          <div v-if="tab === 'day'" key="day"><DayPanel /></div>
          <div v-else-if="tab === 'tarot'" key="tarot" class="tile p-7 sm:p-12"><TarotPanel /></div>
          <div v-else key="dice" class="tile p-7 sm:p-12"><DicePanel /></div>
        </Transition>
      </div>
    </div>
  </div>
</template>
