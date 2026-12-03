import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }))
vi.mock('../../api/client', () => ({
  api: { get: mocks.get, put: mocks.put },
  errorMessage: (e: { response?: { data?: { error?: string } } }) => e?.response?.data?.error ?? 'Erro de conexão',
}))
vi.mock('vue-router', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useRoute: () => ({ params: { token: 'vt-1' } }),
}))
import GuestVoteView from './GuestVoteView.vue'

const vote = (myVotes: Record<string, string[]> = {}, extra: Record<string, unknown> = {}) => ({
  match: { match_date: '2026-10-24', venue: 'Arena Central' },
  participants: [
    { user_id: 'u-a', name: 'Ana', avatar_color: '#123456' },
    { user_id: 'u-b', name: 'Bruno', avatar_color: '#234567' },
    { user_id: 'u-c', name: 'Caio', avatar_color: '#345678' },
  ],
  my_votes: myVotes,
  voting_closes_at: '2026-10-26T12:00:00Z',
  ...extra,
})

function mountView() {
  return mount(GuestVoteView, { global: { stubs: { RouterLink: true } } })
}

type W = ReturnType<typeof mountView>
const openTab = (w: W, key: string) => w.get(`[data-test="tab-${key}"]`).trigger('click')
const candidates = (w: W) => w.get('[role="tabpanel"]').findAll('button[aria-pressed]')
const candidate = (w: W, name: string) => candidates(w).find((b) => b.text().includes(name))
async function pick(w: W, key: string, ...names: string[]) {
  await openTab(w, key)
  for (const n of names) await candidate(w, n)!.trigger('click')
}
const submit = (w: W) => w.get('[data-test="submit-votes"]')
const complete = { top_scorer: ['u-a'], best_defender: ['u-b'], best_passer: ['u-c'], worst_player: ['u-c'] }

beforeEach(() => {
  vi.clearAllMocks()
  localStorage.clear()
  mocks.get.mockResolvedValue({ data: vote() })
  mocks.put.mockResolvedValue({ data: { ok: true } })
})

describe('/votar/:token', () => {
  it('mostra as 5 categorias da lista estática com os participantes', async () => {
    const w = mountView()
    await flushPromises()
    expect(mocks.get).toHaveBeenCalledWith('/public/guest-vote/vt-1')
    expect(mocks.get).toHaveBeenCalledTimes(1) // sem sessão: não chama /vote-categories
    const tabs = w.findAll('[role="tab"]')
    expect(tabs).toHaveLength(5)
    for (const key of ['top_scorer', 'best_defender', 'best_passer', 'worst_player', 'best_goal']) {
      await openTab(w, key)
      expect(candidates(w)).toHaveLength(3)
    }
    await openTab(w, 'top_scorer')
    expect(w.text()).toContain('MVP da partida')
    expect(w.text()).toContain('Escolha 1 jogador (obrigatório) e, se quiser, um 2º')
    await openTab(w, 'best_goal')
    expect(w.text()).toContain('Opcional · 1 voto')
  })

  it('só envia com a cédula completa, com todas as categorias e complete', async () => {
    const w = mountView()
    await flushPromises()
    expect(submit(w).attributes('disabled')).toBeDefined()
    expect(submit(w).text()).toBe('Faltam 4 categorias')
    await pick(w, 'top_scorer', 'Ana', 'Bruno')
    await pick(w, 'best_defender', 'Bruno')
    await pick(w, 'best_passer', 'Caio')
    expect(submit(w).text()).toBe('Falta 1 categoria')
    await pick(w, 'worst_player', 'Caio')
    await pick(w, 'best_goal', 'Caio')
    await submit(w).trigger('click')
    await flushPromises()
    expect(mocks.put).toHaveBeenCalledTimes(1)
    expect(mocks.put).toHaveBeenCalledWith('/public/guest-vote/vt-1/votes', {
      votes: { top_scorer: ['u-a', 'u-b'], best_defender: ['u-b'], best_passer: ['u-c'], worst_player: ['u-c'], best_goal: ['u-c'] },
      complete: true,
    })
    expect(localStorage.getItem('fut-guest-vote-draft-vt-1')).toBeNull()
  })

  it('cédula gravada: trocar um voto reenvia a cédula inteira', async () => {
    mocks.get.mockResolvedValue({ data: vote(complete) })
    const w = mountView()
    await flushPromises()
    expect(submit(w).text()).toBe('Votos registrados ✓')
    await pick(w, 'worst_player', 'Caio', 'Ana')
    await submit(w).trigger('click')
    await flushPromises()
    expect(mocks.put).toHaveBeenCalledWith('/public/guest-vote/vt-1/votes', {
      votes: { ...complete, worst_player: ['u-a'], best_goal: [] },
      complete: true,
    })
  })

  it('não deixa marcar mais de 2 (ou 1 no melhor gol)', async () => {
    const w = mountView()
    await flushPromises()
    await pick(w, 'top_scorer', 'Ana', 'Bruno', 'Caio')
    expect(w.text()).toContain('Escolha no máximo 2 jogadores')
    expect(candidate(w, 'Caio')!.attributes('aria-pressed')).toBe('false')
    await pick(w, 'best_goal', 'Ana', 'Bruno')
    expect(w.text()).toContain('apenas 1 jogador')
  })

  it('com voter_id, o avulso some das categorias sem autovoto', async () => {
    mocks.get.mockResolvedValue({ data: vote({}, { voter_id: 'u-a' }) })
    const w = mountView()
    await flushPromises()
    expect(candidate(w, 'Ana')).toBeUndefined()
    await openTab(w, 'best_goal')
    expect(candidate(w, 'Você')).toBeDefined()
  })

  it('rascunho sobrevive a recarregar a página', async () => {
    const w = mountView()
    await flushPromises()
    await pick(w, 'best_goal', 'Bruno')
    w.unmount()
    const again = mountView()
    await flushPromises()
    await openTab(again, 'best_goal')
    expect(candidate(again, 'Bruno')!.attributes('aria-pressed')).toBe('true')
  })

  it('400 da API (voto em si mesmo) aparece perto do botão', async () => {
    mocks.put.mockRejectedValue({ response: { status: 400, data: { error: 'não vale votar em si mesmo como MVP' } } })
    mocks.get.mockResolvedValue({ data: vote(complete) })
    const w = mountView()
    await flushPromises()
    await pick(w, 'top_scorer', 'Bruno')
    await submit(w).trigger('click')
    await flushPromises()
    expect(w.get('[role="alert"]').text()).toBe('não vale votar em si mesmo como MVP')
    expect(submit(w).text()).toBe('Enviar votos') // rascunho continua para corrigir
  })

  it('404 mostra link inválido', async () => {
    mocks.get.mockRejectedValue({ response: { status: 404, data: {} } })
    const w = mountView()
    await flushPromises()
    expect(w.find('[data-test="invalid"]').text()).toContain('Link inválido')
  })

  it('410 mostra votação encerrada', async () => {
    mocks.get.mockRejectedValue({ response: { status: 410, data: {} } })
    const w = mountView()
    await flushPromises()
    expect(w.find('[data-test="closed"]').text()).toContain('Votação encerrada')
  })

  it('410 ao enviar troca a tela para votação encerrada', async () => {
    mocks.put.mockRejectedValue({ response: { status: 410, data: {} } })
    mocks.get.mockResolvedValue({ data: vote(complete) })
    const w = mountView()
    await flushPromises()
    await pick(w, 'top_scorer', 'Bruno')
    await submit(w).trigger('click')
    await flushPromises()
    expect(w.find('[data-test="closed"]').exists()).toBe(true)
  })
})
