import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const get = vi.hoisted(() => vi.fn())
vi.mock('../../api/client', () => ({ api: { get }, errorMessage: () => 'Erro de conexão' }))
vi.mock('../../stores/auth', () => ({ useAuthStore: () => ({ user: { id: 'u-me', name: 'Eu' } }) }))
import RankingView from './RankingView.vue'
import { currentMonth } from '../../lib/format'

const titles = { top_scorer: 0, best_defender: 0, best_passer: 0, worst_player: 0, best_goal: 0, goal_leader: 0 }
const ranking = {
  period: 'month',
  label: 'dezembro de 2026',
  total_matches: 4,
  min_matches: 2,
  players: [
    { position: 1, user_id: 'u-a', name: 'Ana', avatar_color: '#123456', avg_score: 7.8, matches: 4, goals: 6, assists: 3, titles: { ...titles, top_scorer: 2, goal_leader: 1 } },
    { position: 2, user_id: 'u-me', name: 'Eu', avatar_color: '#234567', avg_score: 6.2, matches: 3, goals: 1, assists: 0, titles },
  ],
  below_min: [{ user_id: 'u-b', name: 'Bruno', avatar_color: '#345678', avg_score: 9.1, matches: 1, goals: 2, assists: 0, titles }],
}

function mountView() {
  return mount(RankingView, {
    global: { stubs: { MobileShell: { template: '<div><slot name="header" /><slot /></div>' }, Teleport: true, MemberProfileModal: true } },
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  get.mockResolvedValue({ data: ranking })
})

describe('ranking', () => {
  it('carrega o mês atual, mostra o mínimo, títulos e destaca o usuário', async () => {
    const w = mountView()
    await flushPromises()
    expect(get).toHaveBeenCalledWith('/rankings', { params: { period: 'month', month: currentMonth() } })
    expect(w.get('[data-test="period-label"]').text()).toBe('Dezembro de 2026')
    expect(w.get('[data-test="min-matches"]').text()).toContain('Mínimo de 2 partidas')
    const list = w.get('[data-test="ranking-list"]').text()
    expect(list).toContain('7,8')
    expect(list).toContain('MVP 2')
    expect(list).toContain('Artilheiro 1')
    expect(w.get('[data-test="ranking-me"]').text()).toContain('você')
  })

  it('abaixo do mínimo começa recolhido', async () => {
    const w = mountView()
    await flushPromises()
    expect(w.find('[data-test="below-min"]').exists()).toBe(false)
    await w.findAll('button').find((b) => b.text().includes('Abaixo do mínimo de partidas · 1'))!.trigger('click')
    expect(w.get('[data-test="below-min"]').text()).toContain('Bruno')
  })

  it('troca de período e navega para a temporada anterior', async () => {
    const w = mountView()
    await flushPromises()
    await w.findAll('button').find((b) => b.text() === 'Temporada')!.trigger('click')
    await flushPromises()
    const year = new Date().getFullYear()
    expect(get).toHaveBeenLastCalledWith('/rankings', { params: { period: 'season', year } })
    expect(w.get('button[aria-label="Próxima temporada"]').attributes('disabled')).toBeDefined()
    await w.get('button[aria-label="Temporada anterior"]').trigger('click')
    await flushPromises()
    expect(get).toHaveBeenLastCalledWith('/rankings', { params: { period: 'season', year: year - 1 } })
    await w.findAll('button').find((b) => b.text() === 'Geral')!.trigger('click')
    await flushPromises()
    expect(get).toHaveBeenLastCalledWith('/rankings', { params: { period: 'all' } })
  })

  it('período sem partidas mostra o estado vazio', async () => {
    get.mockResolvedValue({ data: { ...ranking, total_matches: 0, min_matches: 0, players: [], below_min: [] } })
    const w = mountView()
    await flushPromises()
    expect(w.text()).toContain('Nenhuma partida com nota nesse período.')
  })
})
