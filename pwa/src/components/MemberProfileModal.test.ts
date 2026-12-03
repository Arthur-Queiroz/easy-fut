import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const get = vi.hoisted(() => vi.fn())
vi.mock('../api/client', () => ({ api: { get }, errorMessage: () => 'Erro' }))
import MemberProfileModal from './MemberProfileModal.vue'

const profile = {
  id: 'u-b', name: 'Bruno', avatar_color: '#123456', role: 'player', created_at: '2026-01-10T12:00:00Z',
  stats: { matches_played: 10, top_scorer_count: 1, worst_count: 0 },
}
const person = { user_id: 'u-b', name: 'Bruno', avatar_color: '#123456', kind: 'member' as const }

async function open(data: unknown) {
  get.mockResolvedValue({ data })
  const w = mount(MemberProfileModal, { props: { person: null }, global: { stubs: { Teleport: true, PlayerStatsSummary: true } } })
  await w.setProps({ person })
  await flushPromises()
  return w
}

beforeEach(() => vi.clearAllMocks())

describe('conquistas no perfil de outro membro', () => {
  it('lista as desbloqueadas com o nível', async () => {
    const w = await open({
      ...profile,
      achievements: [
        { key: 'mvp', name: 'Craque da galera', emoji: '🏆', level: 2, label: 'Prata', unlocked_at: '2026-11-28' },
        { key: 'hat_trick', name: 'Hat-trick', emoji: '🎩', level: 1, label: '', unlocked_at: '2026-11-01' },
      ],
    })
    const items = w.findAll('[data-test="profile-achievements"] li').map((li) => li.text())
    expect(items).toEqual(['🏆Craque da galera · Prata', '🎩Hat-trick'])
  })

  it('sem conquistas (ou API antiga)', async () => {
    const w = await open(profile)
    expect(w.get('[data-test="profile-achievements"]').text()).toContain('Nenhuma conquista ainda.')
  })
})
