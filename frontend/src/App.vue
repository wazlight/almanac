<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ApiError } from '@/api/client'
import type { ProfileUpdateInput } from '@/api/types'
import { useNewsStore } from '@/stores/news'
import { useProfileStore } from '@/stores/profile'
import { useThemeStore } from '@/stores/theme'
import AppDock from '@/components/ui/AppDock.vue'
import ErrorState from '@/components/ui/ErrorState.vue'
import ToastHost from '@/components/ui/ToastHost.vue'
import OnboardingFlow from '@/components/settings/OnboardingFlow.vue'

const profile = useProfileStore()
const theme = useThemeStore()
const news = useNewsStore()
const fieldErrors = ref<Record<string, string>>({})
const saveError = ref<string | null>(null)

theme.init()
watch(
  () => profile.data?.preferredLang,
  (lang) => {
    if (lang) news.langFilter = lang
  },
  { immediate: true },
)
onMounted(() => profile.load())

const ready = computed(() => !!profile.data)
const needsOnboarding = computed(() => ready.value && !profile.data!.isComplete)

async function onboard(input: ProfileUpdateInput) {
  fieldErrors.value = {}
  saveError.value = null
  try {
    await profile.save(input)
  } catch (e: unknown) {
    if (e instanceof ApiError) {
      fieldErrors.value = e.fields ?? {}
      saveError.value = e.message
    } else {
      saveError.value = 'Не удалось сохранить профиль'
    }
  }
}
</script>

<template>
  <div class="min-h-screen bg-app text-ink">
    <!-- First load -->
    <div v-if="!ready && !profile.error" class="flex min-h-screen items-center justify-center" aria-busy="true">
      <div class="skeleton h-14 w-14 !rounded-full" />
    </div>

    <div v-else-if="!ready" class="mx-auto flex min-h-screen max-w-lg items-center px-5">
      <ErrorState class="w-full" :message="profile.error ?? ''" title="Нет связи с сервером" @retry="profile.load()" />
    </div>

    <OnboardingFlow
      v-else-if="needsOnboarding"
      :available-topics="profile.data!.availableTopics"
      :saving="profile.saving"
      :field-errors="fieldErrors"
      :error="saveError"
      @submit="onboard"
    />

    <template v-else>
      <div class="mx-auto w-full max-w-[1080px] px-5 pt-10 pb-[170px] sm:px-10 sm:pt-16">
        <RouterView v-slot="{ Component, route: r }">
          <Transition name="page" mode="out-in">
            <component :is="Component" :key="r.path" />
          </Transition>
        </RouterView>
      </div>
      <AppDock />
    </template>

    <ToastHost />
  </div>
</template>
