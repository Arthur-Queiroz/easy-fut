import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import PlayersView from './PlayersView.vue'
import type { ActivePlayer } from '../../api/types'

const apiMock = vi.hoisted(() => ({
  get: vi.fn(),
}))

vi.mock('../../api/client', () => ({
  api: apiMock,
  errorMessage: (e: unknown) => (e instanceof Error ? e.message : 'erro'),
}))

const samplePlayers: ActivePlayer[] = [
  { id: 'u1', name: 'Arthur Queiroz', avatar_color: '#0A3B28', role: 'admin', created_at: '2026-01-10T00:00:00Z' },
  { id: 'u2', name: 'João Silva', avatar_color: '#1D4ED8', role: 'player', created_at: '2026-03-15T00:00:00Z' },
]

describe('PlayersView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('lista mensalistas ativos, filtra por busca sem acento e abre o modal de perfil', async () => {
    apiMock.get.mockResolvedValue({ data: samplePlayers })

    const wrapper = mount(PlayersView, {
      global: {
        stubs: {
          MobileShell: { template: '<div><slot /></div>' },
          MemberProfileModal: {
            props: ['person'],
            template: '<div data-test="profile-modal">{{ person?.name }}</div>',
          },
        },
      },
    })
    await flushPromises()

    expect(apiMock.get).toHaveBeenCalledWith('/players')
    expect(wrapper.find('[data-test="players-count"]').text()).toContain('2 ativos')
    expect(wrapper.find('[data-test="player-card-u1"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="player-card-u2"]').exists()).toBe(true)

    await wrapper.find('[data-test="players-search"]').setValue('joao')
    expect(wrapper.find('[data-test="player-card-u1"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="player-card-u2"]').exists()).toBe(true)

    await wrapper.find('[data-test="player-card-u2"]').trigger('click')
    expect(wrapper.find('[data-test="profile-modal"]').text()).toBe('João Silva')
  })
})
