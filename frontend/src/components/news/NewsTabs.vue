<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Segmented from '@/components/ui/Segmented.vue'

const route = useRoute()
const router = useRouter()

const options = [
  { value: '/news', label: 'Лента' },
  { value: '/news/sources', label: 'Источники' },
  { value: '/news/adaptation', label: 'Адаптация' },
]
const current = computed(() => options.find((o) => o.value === route.path)?.value ?? '/news')

function go(path: string) {
  if (path !== route.path) router.push(path)
}
</script>

<template>
  <div class="max-w-md">
    <Segmented :model-value="current" :options="options" label="Раздел новостей" @update:model-value="go" />
  </div>
</template>
