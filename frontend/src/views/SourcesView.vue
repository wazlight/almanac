<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { NewsSource } from '@/api/types'
import { useNewsStore } from '@/stores/news'
import { useProfileStore } from '@/stores/profile'
import { useToastStore } from '@/stores/toast'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import ErrorState from '@/components/ui/ErrorState.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import AddSourceForm from '@/components/news/AddSourceForm.vue'
import NewsTabs from '@/components/news/NewsTabs.vue'
import SourceRow from '@/components/news/SourceRow.vue'

const news = useNewsStore()
const profile = useProfileStore()
const toast = useToastStore()

const loading = ref(true)
const error = ref<string | null>(null)
const pendingDelete = ref<NewsSource | null>(null)

const custom = computed(() => news.sources.filter((s) => s.isCustom))
const catalog = computed(() => news.sources.filter((s) => !s.isCustom))
const topics = computed(() => profile.data?.availableTopics ?? [])

async function load() {
  loading.value = true
  error.value = null
  try {
    await news.loadSources()
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Не удалось загрузить источники'
  } finally {
    loading.value = false
  }
}

async function toggle(s: NewsSource, enabled: boolean) {
  try {
    await news.toggleSource(s.id, enabled)
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось изменить источник', undefined, 'danger')
  }
}

async function confirmDelete() {
  const s = pendingDelete.value
  pendingDelete.value = null
  if (!s) return
  try {
    await news.deleteSource(s.id)
    toast.push('Источник удалён', s.name)
  } catch (e: unknown) {
    toast.push(e instanceof Error ? e.message : 'Не удалось удалить источник', undefined, 'danger')
  }
}

const add = (name: string, url: string, lang: 'ru' | 'en', topic: string) => news.addSource(name, url, lang, topic)

onMounted(load)
</script>

<template>
  <div>
    <PageHeader title="Источники" subtitle="Честное состояние каждой ленты: что работает, что нет и почему." />
    <div class="mt-8"><NewsTabs /></div>

    <div class="mt-8 space-y-10">
      <div v-if="loading" class="tile space-y-5 p-9" aria-busy="true">
        <div v-for="i in 4" :key="i" class="skeleton h-14 w-full" />
      </div>
      <ErrorState v-else-if="error" :message="error" @retry="load" />
      <template v-else>
        <AddSourceForm :topics="topics" :submit="add" />

        <section v-if="custom.length" aria-labelledby="custom-h">
          <h2 id="custom-h" class="mb-4 px-2 text-[22px] font-bold tracking-tight text-ink">Свои источники</h2>
          <div class="tile divide-y divide-line overflow-hidden">
            <SourceRow v-for="s in custom" :key="s.id" :source="s" @toggle="toggle" @remove="pendingDelete = $event" />
          </div>
        </section>

        <section aria-labelledby="cat-h">
          <h2 id="cat-h" class="mb-4 px-2 text-[22px] font-bold tracking-tight text-ink">Каталог</h2>
          <div v-if="catalog.length" class="tile divide-y divide-line overflow-hidden">
            <SourceRow v-for="s in catalog" :key="s.id" :source="s" @toggle="toggle" @remove="pendingDelete = $event" />
          </div>
          <p v-else class="tile p-8 text-[15px] text-ink-2">Каталог источников пуст.</p>
        </section>
      </template>
    </div>

    <ConfirmDialog
      :open="!!pendingDelete"
      title="Удалить источник?"
      :message="`Лента «${pendingDelete?.name ?? ''}» будет удалена из вашего списка.`"
      confirm-label="Удалить"
      danger
      @confirm="confirmDelete"
      @cancel="pendingDelete = null"
    />
  </div>
</template>
