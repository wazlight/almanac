<script setup lang="ts">
import { computed } from 'vue'
import { WandSparkles } from '@lucide/vue'
import { useCalendarStore } from '@/stores/calendar'
import { useEntertainmentStore } from '@/stores/entertainment'
import { useProfileStore } from '@/stores/profile'
import { useToastStore } from '@/stores/toast'

const calendar = useCalendarStore()
const ent = useEntertainmentStore()
const profile = useProfileStore()
const toast = useToastStore()

const bundle = computed(() => ent.bundle)
const zodiac = computed(() => profile.data?.zodiac ?? null)
const canEnhance = computed(() => !!profile.llmConfig?.configured && !!bundle.value?.horoscope)

async function deepen() {
  try {
    await ent.enhanceHoroscope(calendar.selectedDate, zodiac.value?.name ?? '')
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'ИИ сейчас недоступен', 'Базовый гороскоп остаётся без изменений', 'warn')
  }
}
</script>

<template>
  <div v-if="bundle" class="space-y-6">
    <section class="tile px-7 py-10 sm:px-12 sm:py-14" aria-labelledby="intention-h">
      <p id="intention-h" class="eyebrow">Намерение дня</p>
      <p class="mt-5 text-[30px] leading-[1.2] font-bold tracking-[-0.03em] text-ink sm:text-[40px]" data-testid="intention-text">
        {{ bundle.intention.statement }}
      </p>
      <p class="mt-5 max-w-xl text-[17px] leading-relaxed text-ink-2">{{ bundle.intention.cue }}</p>
    </section>

    <section class="tile px-7 py-9 sm:px-12 sm:py-12" aria-labelledby="horo-h">
      <template v-if="bundle.horoscope">
        <div class="flex items-center gap-4">
          <span class="flex h-14 w-14 flex-none items-center justify-center rounded-full bg-surface-2 text-[28px] text-ink">
            {{ zodiac?.symbol }}
          </span>
          <div>
            <h2 id="horo-h" class="text-[24px] leading-tight font-bold tracking-tight text-ink">
              Гороскоп · {{ zodiac?.name }}
            </h2>
            <p class="text-[14px] text-ink-2">{{ zodiac?.dateRange }}</p>
          </div>
        </div>
        <p class="mt-7 text-[19px] leading-relaxed text-ink">{{ bundle.horoscope.summary }}</p>
        <p class="mt-4 text-[17px] leading-relaxed text-ink-2">{{ bundle.horoscope.guidance }}</p>

        <dl class="mt-8 grid grid-cols-1 gap-5 sm:grid-cols-3">
          <div>
            <dt class="eyebrow">Фокус</dt>
            <dd class="mt-1 text-[17px] font-semibold text-ink">{{ bundle.horoscope.focusArea }}</dd>
          </div>
          <div>
            <dt class="eyebrow">Ритм дня</dt>
            <dd class="mt-1 text-[17px] font-semibold text-ink">{{ bundle.horoscope.rhythm }}</dd>
          </div>
          <div>
            <dt class="eyebrow">Число дня</dt>
            <dd class="mt-1 text-[17px] font-semibold text-ink">{{ bundle.horoscope.luckyNumber }}</dd>
          </div>
        </dl>

        <div v-if="canEnhance" class="mt-9">
          <button type="button" class="btn btn-secondary btn-sm" :disabled="ent.llmLoading" @click="deepen">
            <WandSparkles :size="16" /> {{ ent.llmLoading ? 'Думаем…' : 'Углубить с ИИ' }}
          </button>
          <Transition name="fade">
            <p v-if="ent.llmNote" class="mt-5 rounded-[20px] bg-surface-2 px-6 py-5 text-[16px] leading-relaxed text-ink" data-testid="llm-note">
              {{ ent.llmNote }}
            </p>
          </Transition>
        </div>
      </template>
      <p v-else class="text-[16px] text-ink-2">
        Гороскоп появится после того, как вы укажете дату рождения в профиле.
      </p>
    </section>
  </div>
</template>
