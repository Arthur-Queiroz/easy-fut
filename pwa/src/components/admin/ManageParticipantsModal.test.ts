import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ManageParticipantsModal from './ManageParticipantsModal.vue'
import type { ActivePlayer, ConfirmationEntry } from '../../api/types'

const apiMock = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  delete: vi.fn(),
}))

vi.mock('../../api/client', () => ({
  api: apiMock,
  errorMessage: (e: unknown) => (e instanceof Error ? e.message : 'erro'),
}))

const players: ActivePlayer[] = [
  { id: 'u1', name: 'Arthur', avatar_color: '#0A3B28', role: 'admin', created_at: '2026-01-01T00:00:00Z' },
  { id: 'u2', name: 'Bruno Esquecido', avatar_color: '#1D4ED8', role: 'player', created_at: '2026-01-01T00:00:00Z' },
]

const participants: ConfirmationEntry[] = [
  { user_id: 'u1', name: 'Arthur', avatar_color: '#0A3B28', role: 'admin', kind: 'member', response: 'going' },
]

describe('ManageParticipantsModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    apiMock.get.mockResolvedValue({ data: players })
    apiMock.post.mockResolvedValue({ data: { ok: true } })
    apiMock.delete.mockResolvedValue({ data: { ok: true, removed_votes: 2 } })
    vi.spyOn(window, 'confirm').mockReturnValue(true)
  })

  it('adiciona mensalista ausente e remove participante existente emitindo changed', async () => {
    const wrapper = mount(ManageParticipantsModal, {
      props: { open: true, matchId: 'm1', matchStatus: 'voting', participants },
      global: {
        stubs: {
          Modal: { props: ['open'], template: '<div v-if="open"><slot /></div>' },
        },
      },
    })
    await flushPromises()

    await wrapper.find('[data-test="add-participant-u2"]').trigger('click')
    await flushPromises()
    expect(apiMock.post).toHaveBeenCalledWith('/admin/matches/m1/participants', { user_id: 'u2' })
    expect(wrapper.emitted('changed')).toHaveLength(1)

    await wrapper.find('[data-test="remove-participant-u1"]').trigger('click')
    await flushPromises()
    expect(apiMock.delete).toHaveBeenCalledWith('/admin/matches/m1/participants/u1')
    expect(wrapper.emitted('changed')).toHaveLength(2)
  })
})
