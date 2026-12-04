import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import MatchAwardCards from './MatchAwardCards.vue'
import { useAuthStore } from '../stores/auth'
import type { MatchAwardImage } from '../api/types'

const apiMock = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
}))

vi.mock('../api/client', () => ({
  api: apiMock,
  errorMessage: (e: unknown) => (e instanceof Error ? e.message : 'erro'),
}))

function sampleCard(overrides: Partial<MatchAwardImage> = {}): MatchAwardImage {
  return {
    id: 'award-1',
    match_id: 'match-1',
    category: 'top_scorer',
    winners: [{ user_id: 'u1', name: 'João Silva', votes: 5, has_avatar: true }],
    status: 'ready',
    image_url: '/api/awards/files/match-1/card.png',
    mime_type: 'image/png',
    model: 'gemini-2.5-flash-image',
    attempts: 1,
    whatsapp_status: 'sent',
    created_at: '2026-12-03T20:00:00Z',
    updated_at: '2026-12-03T20:01:00Z',
    ...overrides,
  }
}

describe('MatchAwardCards', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  it('oculta a seção para jogador comum quando não há cards gerados', async () => {
    const auth = useAuthStore()
    auth.user = { id: 'u1', role: 'player', status: 'active' } as never
    apiMock.get.mockResolvedValue({ data: [] })

    const wrapper = mount(MatchAwardCards, { props: { matchId: 'match-1' } })
    await flushPromises()

    expect(wrapper.find('[data-test="award-cards"]').exists()).toBe(false)
  })

  it('exibe card pronto para jogador e abre lightbox ao clicar', async () => {
    const auth = useAuthStore()
    auth.user = { id: 'u1', role: 'player', status: 'active' } as never
    apiMock.get.mockResolvedValue({ data: [sampleCard()] })

    const wrapper = mount(MatchAwardCards, { props: { matchId: 'match-1' } })
    await flushPromises()

    expect(wrapper.find('[data-test="award-card-top_scorer"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('João Silva')
    expect(wrapper.find('[data-test="awards-generate-all"]').exists()).toBe(false)

    await wrapper.find('[data-test="award-card-top_scorer"] button').trigger('click')
    expect(wrapper.find('[data-test="award-lightbox"]').exists()).toBe(true)
  })

  it('permite admin gerar cards e enviar no WhatsApp', async () => {
    const auth = useAuthStore()
    auth.user = { id: 'admin-1', role: 'admin', status: 'active' } as never
    apiMock.get.mockResolvedValue({ data: [] })
    apiMock.post.mockResolvedValue({ data: [sampleCard({ status: 'ready', whatsapp_status: 'skipped' })] })

    const wrapper = mount(MatchAwardCards, { props: { matchId: 'match-1' } })
    await flushPromises()

    await wrapper.find('[data-test="awards-generate-all"]').trigger('click')
    await flushPromises()

    expect(apiMock.post).toHaveBeenCalledWith('/admin/matches/match-1/awards/generate', { send_whatsapp: false })
    expect(wrapper.find('[data-test="award-wa-top_scorer"]').exists()).toBe(true)

    apiMock.get.mockResolvedValue({ data: [sampleCard({ whatsapp_status: 'pending' })] })
    await wrapper.find('[data-test="award-wa-top_scorer"]').trigger('click')
    await flushPromises()

    expect(apiMock.post).toHaveBeenCalledWith('/admin/matches/match-1/awards/top_scorer/send-whatsapp')
  })
})
