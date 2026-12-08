<script setup lang="ts">
import { computed, ref } from 'vue'
import { computeClientZodiacPreview, pluralizeYears, todayISO, validateBirthDateClient } from '@/utils/date'

const props = defineProps<{
  modelValue: string
  serverError?: string
  forceValidate?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const touched = ref(false)
const maxDate = todayISO()

const clientError = computed(() => validateBirthDateClient(props.modelValue))
const error = computed(() => {
  if (props.serverError) return props.serverError
  if (!clientError.value) return ''
  if (touched.value || props.forceValidate) return clientError.value
  // Show impossible values (future, ancient) right away, but stay quiet while the field is empty.
  return props.modelValue.trim() ? clientError.value : ''
})
const preview = computed(() => computeClientZodiacPreview(props.modelValue))

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLInputElement).value)
}
</script>

<template>
  <div>
    <label for="birth-date" class="mb-2 block px-1 text-[14px] font-semibold text-ink">
      Дата рождения
    </label>
    <input
      id="birth-date"
      type="date"
      class="field"
      min="1900-01-01"
      :max="maxDate"
      :value="modelValue"
      :aria-invalid="error ? 'true' : 'false'"
      aria-describedby="birth-date-msg"
      @input="onInput"
      @change="onInput"
      @blur="touched = true"
    />
    <div id="birth-date-msg" class="mt-3 min-h-[28px] px-1">
      <Transition name="fade" mode="out-in">
        <p v-if="error" key="err" class="text-[14px] font-medium text-danger" role="alert">
          {{ error }}
        </p>
        <p v-else-if="preview" key="ok" class="text-[15px] text-ink-2" data-testid="zodiac-preview">
          <span class="text-[22px] align-middle text-ink">{{ preview.symbol }}</span>
          <span class="ml-2 font-semibold text-ink">{{ preview.zodiacName }}</span>
          <span class="mx-1.5">·</span>{{ pluralizeYears(preview.age) }}
        </p>
        <p v-else key="hint" class="text-[14px] text-ink-3">
          Нужна для возраста и знака зодиака. Хранится только на вашем устройстве.
        </p>
      </Transition>
    </div>
  </div>
</template>
