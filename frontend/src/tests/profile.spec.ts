import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import BirthDateField from '@/components/settings/BirthDateField.vue'
import LLMSettings from '@/components/settings/LLMSettings.vue'
import AppDock from '@/components/ui/AppDock.vue'
import Segmented from '@/components/ui/Segmented.vue'
import { useProfileStore } from '@/stores/profile'
import { useThemeStore } from '@/stores/theme'
import { api } from '@/api/client'
import { createMemoryHistory, createRouter } from 'vue-router'
import { routes } from '@/router'

describe('BirthDateField', () => {
  it.each([
    ['2999-01-01', 'Дата рождения не может быть в будущем'],
    ['1850-05-05', 'Год рождения должен быть не раньше 1900'],
  ])('rejects %s with a clear message', async (value, message) => {
    const wrapper = mount(BirthDateField, { props: { modelValue: value } })
    expect(wrapper.text()).toContain(message)
  })

  it('stays quiet while empty and shows age + zodiac once valid', async () => {
    const wrapper = mount(BirthDateField, { props: { modelValue: '' } })
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    await wrapper.setProps({ modelValue: '2000-02-29' })
    expect(wrapper.find('[data-testid="zodiac-preview"]').text()).toContain('Рыбы')
  })
})

describe('Segmented', () => {
  it('emits the picked value and reflects aria-checked', async () => {
    const wrapper = mount(Segmented, {
      props: { modelValue: 'all', options: [{ value: 'all', label: 'Все' }, { value: 'ru', label: 'RU' }] },
    })
    const radios = wrapper.findAll('[role="radio"]')
    expect(radios[0].attributes('aria-checked')).toBe('true')
    await radios[1].trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['ru'])
  })
})

describe('theme store', () => {
  it('switches between light and dark and persists the choice', () => {
    setActivePinia(createPinia())
    const theme = useThemeStore()
    theme.set(true)
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(localStorage.getItem('almanac_theme')).toBe('dark')
    theme.set(false)
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })
})

describe('LLM settings are optional and off by default', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('hides the form until enabled and masks the key', async () => {
    const profile = useProfileStore()
    profile.llmConfig = { configured: false, source: 'none', baseUrl: '', model: '', maskedKey: '' }
    const wrapper = mount(LLMSettings)
    expect(wrapper.text()).toContain('Необязательно и по умолчанию выключено')
    expect(wrapper.find('input[type="password"]').exists()).toBe(false)

    await wrapper.find('[role="switch"]').trigger('click')
    expect(wrapper.find('input[type="password"]').exists()).toBe(true)

    const save = vi.spyOn(api, 'saveLLMConfig').mockResolvedValue({
      configured: true, source: 'db', baseUrl: 'https://x/v1', model: 'm', maskedKey: 'sk-…1234',
    })
    await wrapper.find('#llm-url').setValue('https://x/v1')
    await wrapper.find('#llm-model').setValue('m')
    await wrapper.find('#llm-key').setValue('sk-secret-1234')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()
    expect(save).toHaveBeenCalledWith('https://x/v1', 'm', 'sk-secret-1234')
    expect(profile.llmConfig?.maskedKey).toBe('sk-…1234')
  })
})

describe('AppDock', () => {
  it('is the primary navigation and highlights the active section', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    router.push('/news/adaptation')
    await router.isReady()
    const wrapper = mount(AppDock, { global: { plugins: [router] } })

    const links = wrapper.findAll('a')
    expect(links.map((l) => l.text())).toEqual(['Сегодня', 'Календарь', 'Новости', 'Досуг', 'Профиль'])
    // Sub-pages of news keep the "Новости" dock item active.
    const active = links.filter((l) => l.attributes('aria-current') === 'page')
    expect(active).toHaveLength(1)
    expect(active[0].text()).toBe('Новости')
  })
})
