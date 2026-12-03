import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const get = vi.hoisted(() => vi.fn())
vi.mock('../../api/client', () => ({ api: { get }, errorMessage: () => 'Erro de conexão' }))
import AchievementsView from './AchievementsView.vue'
import type { MyAchievements } from '../../api/types'

const response: MyAchievements = {
  unlocked_count: 4,
  total_count: 35,
  unseen: [{ key: 'goal_leader', level: 1, name: 'Artilheiro', emoji: '👑', label: 'Bronze', unlocked_at: '2026-11-28', backfill: false }],
  achievements: [
    {
      key: 'goal_leader', name: 'Artilheiro', emoji: '👑', description: 'Seja o artilheiro da partida', unit: 'vezes artilheiro', current: 2,
      tiers: [
        { level: 1, label: 'Bronze', threshold: 1, unlocked_at: '2026-11-28', match_id: 'm1', rarity_pct: 40 },
        { level: 2, label: 'Prata', threshold: 3, unlocked_at: null, match_id: null, rarity_pct: 8 },
        { level: 3, label: 'Ouro', threshold: 5, unlocked_at: null, match_id: null, rarity_pct: 0 },
      ],
    },
    {
      key: 'matches_played', name: 'Figurinha carimbada', emoji: '🏟️', description: 'Jogue partidas', unit: 'partidas jogadas', current: 31,
      tiers: [
        { level: 1, label: 'Bronze', threshold: 5, unlocked_at: '2026-08-01', match_id: 'a', rarity_pct: 90 },
        { level: 2, label: 'Prata', threshold: 15, unlocked_at: '2026-09-12', match_id: 'b', rarity_pct: 50 },
        { level: 3, label: 'Ouro', threshold: 30, unlocked_at: '2026-11-20', match_id: 'c', rarity_pct: 12 },
      ],
    },
    {
      key: 'hat_trick', name: 'Hat-trick', emoji: '🎩', description: '3 gols numa partida', unit: '', current: 0,
      tiers: [{ level: 1, label: '', threshold: 1, unlocked_at: null, match_id: null, rarity_pct: 5 }],
    },
    {
      key: 'debut', name: 'Estreia', emoji: '👟', description: 'Primeira partida jogada', unit: '', current: 1,
      tiers: [{ level: 1, label: '', threshold: 1, unlocked_at: '2026-07-03', match_id: 'z', rarity_pct: 100 }],
    },
    {
      key: 'consistent', name: 'Regular', emoji: '📈', description: 'Média 7,0 ou mais com 5 partidas com nota', unit: 'média', current: 72,
      tiers: [{ level: 1, label: '', threshold: 1, unlocked_at: null, match_id: null, rarity_pct: 0 }],
    },
  ],
}

function mountView() {
  return mount(AchievementsView, {
    global: { stubs: { MobileShell: { template: '<div><slot name="header" /><slot /></div>' } } },
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  get.mockResolvedValue({ data: response })
})

describe('minhas conquistas', () => {
  it('mostra a contagem e as conquistas na ordem da API', async () => {
    const w = mountView()
    await flushPromises()
    expect(get).toHaveBeenCalledWith('/me/achievements')
    expect(w.get('[data-test="achievements-count"]').text()).toContain('4 de 35 conquistas')
    const keys = w.findAll('[data-unlocked]').map((c) => c.attributes('data-test'))
    expect(keys).toEqual(['achievement-goal_leader', 'achievement-matches_played', 'achievement-hat_trick', 'achievement-debut', 'achievement-consistent'])
  })

  it('níveis desbloqueados com data e bloqueados com progresso e raridade', async () => {
    const w = mountView()
    await flushPromises()
    const card = w.get('[data-test="achievement-goal_leader"]')
    expect(card.attributes('data-unlocked')).toBe('true')
    const bronze = card.get('[data-test="tier-goal_leader-1"]')
    expect(bronze.text()).toContain('28/11/2026')
    expect(bronze.text()).toContain('40% do grupo')
    expect(bronze.text()).toContain('Nova')
    expect(bronze.classes()).toContain('bg-bronzeBg')
    const prata = card.get('[data-test="tier-goal_leader-2"]')
    expect(prata.text()).toContain('Meta 3')
    expect(prata.text()).toContain('8% do grupo')
    expect(prata.classes()).toContain('border-dashed')
    const progress = card.get('[data-test="progress"]')
    expect(progress.text()).toContain('Rumo ao Prata')
    expect(progress.text()).toContain('2 de 3')
    expect(progress.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('67')
  })

  it('conquista completa não mostra progresso', async () => {
    const w = mountView()
    await flushPromises()
    const card = w.get('[data-test="achievement-matches_played"]')
    expect(card.find('[data-test="progress"]').exists()).toBe(false)
    expect(card.get('[data-test="complete"]').text()).toContain('Todos os níveis')
  })

  it('únicas: desbloqueada com data ou bloqueada', async () => {
    const w = mountView()
    await flushPromises()
    const hat = w.get('[data-test="achievement-hat_trick"]')
    expect(hat.attributes('data-unlocked')).toBe('false')
    expect(hat.get('[data-test="single-status"]').text()).toBe('Bloqueada')
    expect(hat.text()).toContain('5% do grupo')
    expect(hat.find('[data-test="progress"]').exists()).toBe(false)
    expect(w.get('[data-test="achievement-debut"] [data-test="single-status"]').text()).toContain('Desbloqueada em 03/07/2026')
  })

  it('Regular mostra a média', async () => {
    const w = mountView()
    await flushPromises()
    const card = w.get('[data-test="achievement-consistent"]')
    expect(card.get('[data-test="single-status"]').text()).toBe('Bloqueada')
    expect(card.get('[data-test="progress"]').text()).toContain('média 7,2 de 7,0')
  })

  it('erro com nova tentativa', async () => {
    get.mockRejectedValueOnce(new Error('x'))
    const w = mountView()
    await flushPromises()
    expect(w.get('[role="alert"]').text()).toContain('Erro de conexão')
    await w.findAll('button').find((b) => b.text() === 'Tentar de novo')!.trigger('click')
    await flushPromises()
    expect(w.find('[role="alert"]').exists()).toBe(false)
    expect(w.text()).toContain('4 de 35 conquistas')
  })

  it('lista vazia', async () => {
    get.mockResolvedValue({ data: { ...response, achievements: [], unseen: [], unlocked_count: 0, total_count: 0 } })
    const w = mountView()
    await flushPromises()
    expect(w.text()).toContain('Nenhuma conquista disponível ainda.')
  })
})
