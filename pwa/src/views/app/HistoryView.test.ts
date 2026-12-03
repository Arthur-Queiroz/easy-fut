import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import HistoryView from './HistoryView.vue'

const get = vi.hoisted(() => vi.fn())
vi.mock('../../api/client', () => ({ api: { get } }))
afterEach(() => vi.unstubAllGlobals())

async function mountHistory(extra: Record<string, unknown> = {}) {
  get.mockResolvedValue({ data: [{ id: 'm1', match_date: '2026-10-25', venue: 'Arena Futiba 1', going_count: 15, media_count: 2, status: 'finished', results: [], ...extra }] })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/historico', component: HistoryView },
      { path: '/historico/:matchId', name: 'match-detail', component: { template: '<div>Detalhes da partida</div>' } },
    ],
  })
  await router.push('/historico')
  await router.isReady()
  const wrapper = mount(HistoryView, {
    global: {
      plugins: [router],
      stubs: {
        MobileShell: { template: '<div><slot name="header" /><slot /></div>' },
        MatchDetailContent: { props: ['matchId'], template: '<div>Detalhe {{ matchId }}</div>' },
      },
    },
  })
  await flushPromises()
  return { router, wrapper }
}

describe('histórico de partidas', () => {
  it('abre a página de detalhes e fotos quando o painel está oculto', async () => {
    vi.stubGlobal('matchMedia', (query: string) => ({ matches: query === '(min-width: 1024px)' }))
    const { router, wrapper } = await mountHistory()
    const link = wrapper.get('a[href="/historico/m1"]')
    expect(link.text()).toContain('Ver detalhes e fotos')
    await link.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/historico/m1')
  })

  it('mostra o detalhe ao lado em tela larga', async () => {
    vi.stubGlobal('matchMedia', (query: string) => ({ matches: query === '(min-width: 1280px)' }))
    const { router, wrapper } = await mountHistory()
    await wrapper.get('a[href="/historico/m1"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.fullPath).toBe('/historico?detalhe=m1')
    expect(wrapper.text()).toContain('Detalhe m1')
  })

  it('mostra os destaques das categorias da nota e o artilheiro por gols', async () => {
    vi.stubGlobal('matchMedia', () => ({ matches: false }))
    const winner = (name: string) => ({ user_id: name, name: `${name} Silva`, avatar_color: '#123456', votes: 3 })
    const { wrapper } = await mountHistory({
      results: [
        { category: 'top_scorer', vote_count: 5, winners: [winner('Ana')] },
        { category: 'best_defender', vote_count: 5, winners: [winner('Bruno')] },
        { category: 'best_passer', vote_count: 5, winners: [winner('Caio')] },
        { category: 'worst_player', vote_count: 5, winners: [winner('Davi')] },
        { category: 'best_goal', vote_count: 1, winners: [winner('Edu')] },
      ],
      goal_leaders: [{ user_id: 'f', name: 'Fábio Lima', goals: 3 }, { user_id: 'g', name: 'Gil', goals: 3 }],
    })
    const chips = wrapper.get('[data-test="highlights"]').text()
    expect(chips).toContain('MVP · Ana')
    expect(chips).toContain('Defensor · Bruno')
    expect(chips).toContain('Passes · Caio')
    expect(chips).toContain('Perna de pau · Davi')
    expect(chips).toContain('Artilheiro · Fábio, Gil (3)')
    expect(chips).not.toContain('Edu') // melhor gol não entra na nota
  })
})
