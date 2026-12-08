import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import OnboardingFlow from '@/components/settings/OnboardingFlow.vue'
import { validateBirthDateClient } from '@/utils/date'

const topics = [
  { slug: 'tech', label: 'Технологии' },
  { slug: 'science', label: 'Наука' },
]

describe('birth date validation', () => {
  it('rejects empty, malformed, impossible, future and pre-1900 dates in Russian', () => {
    expect(validateBirthDateClient('')).toBe('Укажите дату рождения')
    expect(validateBirthDateClient('08.12.1996')).toBe('Используйте формат ГГГГ-ММ-ДД')
    expect(validateBirthDateClient('2023-02-30')).toBe('Такой даты нет в календаре')
    expect(validateBirthDateClient('2999-01-01')).toBe('Дата рождения не может быть в будущем')
    expect(validateBirthDateClient('1899-12-31')).toBe('Год рождения должен быть не раньше 1900')
    expect(validateBirthDateClient('1996-12-08')).toBeNull()
  })
})

describe('OnboardingFlow', () => {
  function mountFlow() {
    return mount(OnboardingFlow, { props: { availableTopics: topics, saving: false } })
  }

  it('shows an inline error for a future date and blocks continuing', async () => {
    const wrapper = mountFlow()
    const date = wrapper.find('input[type="date"]')
    await date.setValue('2040-01-01')
    await date.trigger('blur')

    expect(wrapper.text()).toContain('Дата рождения не может быть в будущем')
    const next = wrapper.findAll('button').find((b) => b.text().includes('Далее'))!
    expect(next.attributes('disabled')).toBeDefined()
  })

  it('previews age and zodiac, then walks through all steps and emits the profile', async () => {
    const wrapper = mountFlow()
    await wrapper.find('#display-name').setValue('Анна')
    await wrapper.find('input[type="date"]').setValue('1996-12-08')
    expect(wrapper.find('[data-testid="zodiac-preview"]').text()).toContain('Стрелец')

    const click = async (label: string) => {
      const btn = wrapper.findAll('button').find((b) => b.text().includes(label))!
      await btn.trigger('click')
      await new Promise((r) => setTimeout(r, 0))
    }

    await click('Далее')
    // Step 2 needs at least one interest.
    const next = wrapper.findAll('button').find((b) => b.text().includes('Далее'))!
    expect(next.attributes('disabled')).toBeDefined()
    await click('Наука')
    await click('Далее')
    await click('English')
    await wrapper.find('form').trigger('submit.prevent')

    const emitted = wrapper.emitted('submit')
    expect(emitted).toBeTruthy()
    expect(emitted![0][0]).toMatchObject({
      displayName: 'Анна',
      birthDate: '1996-12-08',
      interests: ['science'],
      preferredLang: 'en',
    })
  })
})
