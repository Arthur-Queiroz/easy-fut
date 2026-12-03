import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  delete: vi.fn(),
}))
vi.mock('../api/client', () => ({
  api: { get: mocks.get, post: mocks.post, put: mocks.put, delete: mocks.delete },
  errorMessage: () => 'Erro de conexão',
}))
import MatchDetailContent from './MatchDetailContent.vue'

// stub de router (o componente usa useRouter; outras partes importam o router real)
vi.mock('vue-router', async (importOriginal) => {
  const actual = await importOriginal<{ useRouter: unknown }>()
  return { ...(actual as object), useRouter: () => ({ push: vi.fn() }) }
})

const meId = 'u-hero'

const detail = () => ({
  match: { id: 'm1', status: 'voting', match_date: '2026-10-18', start_time: '08:00', end_time: '10:00' },
  my_response: 'going',
  confirmations: [
    { user_id: meId, name: 'Eu', avatar_color: '#123', response: 'going', role: 'player' },
    { user_id: 'u-a', name: 'Ana', avatar_color: '#234', response: 'going', role: 'player' },
    { user_id: 'u-b', name: 'Bruno', avatar_color: '#345', response: 'going', role: 'player' },
    { user_id: 'u-c', name: 'Caio', avatar_color: '#456', response: 'going', role: 'player' },
  ],
  teams: [],
  media: [],
  is_participant: true,
  my_votes: { top_scorer: [], worst_player: [] },
  results: [],
})

const authMock = vi.hoisted(() => ({ user: { id: 'u-hero', name: 'Eu' } }))
vi.mock('../stores/auth', () => ({ useAuthStore: () => authMock }))
// tema store também é pinia
vi.mock('../stores/theme', () => ({ useThemeStore: () => ({ isDark: false }) }))

const mounted: { unmount: () => void }[] = []
function mountC() {
  const w = mount(MatchDetailContent, {
    props: { matchId: 'm1' },
    global: {
      stubs: {
        Teleport: true,
        NavIcon: defineComponent({ setup: (_, { attrs }) => () => h('i', { ...attrs }) }),
      },
    },
  })
  mounted.push(w)
  return w
}

// fetch é usado só pelo envio com keepalive ao sair da tela.
const fetchMock = vi.fn()

beforeEach(() => {
  vi.clearAllMocks()
  localStorage.clear()
  fetchMock.mockResolvedValue(new Response('{"ok":true}'))
  vi.stubGlobal('fetch', fetchMock)
  mocks.get.mockResolvedValue({ data: detail() })
  mocks.post.mockResolvedValue({ data: { ok: true } })
  mocks.put.mockResolvedValue({ data: { ok: true } })
  mocks.delete.mockResolvedValue({ data: { ok: true } })
})

afterEach(() => {
  // desmonta o que sobrou (o pagehide de uma tela não pode vazar para outra)
  for (const w of mounted.splice(0)) {
    try { w.unmount() } catch { /* já desmontado */ }
  }
  vi.unstubAllGlobals()
})

describe('fotos e vídeos da partida', () => {
  it('abre a foto ampliada a partir da miniatura', async () => {
    const d = { ...detail(), media: [{ id: 'foto-1', match_id: 'm1', uploaded_by: meId, uploader_name: 'Eu', type: 'photo', url: '/api/media/files/m1/foto.jpg', caption: 'Jogo', created_at: '' }] }
    mocks.get.mockResolvedValue({ data: d })
    const w = mountC()
    await flushPromises()
    await w.get('[aria-label="Ampliar foto da partida"]').trigger('click')
    await flushPromises()
    expect(w.get('[role="dialog"] img').attributes('src')).toBe('/api/media/files/m1/foto.jpg')
    w.unmount()
  })
})

describe('perfil de jogadores na partida', () => {
  it('abre o perfil pelo participante e mostra a foto ampliada e as estatísticas', async () => {
    const avatar = '/api/avatars/11111111-1111-4111-8111-111111111111/22222222-2222-4222-8222-222222222222.jpg'
    mocks.get.mockImplementation((path: string) => Promise.resolve({ data: path === '/matches/m1' ? detail() : {
      id: 'u-a', name: 'Ana', avatar_color: '#3B82A0', avatar_url: avatar,
      role: 'player', created_at: '2026-07-10T12:00:00Z',
      stats: { matches_played: 7, top_scorer_count: 2, worst_count: 1 },
    } }))
    const w = mountC()
    await flushPromises()
    await w.get('button[aria-label="Ver perfil de Ana"]').trigger('click')
    await flushPromises()
    expect(mocks.get).toHaveBeenCalledWith('/users/u-a/profile')
    expect(w.text()).toContain('No grupo desde jul/2026')
    expect(w.text()).toContain('ARTILHEIRO')
    expect(w.find(`img[src="${avatar}"]`).exists()).toBe(true)
    w.unmount()
  })

  it('mostra participante avulso sem consultar perfil de membro', async () => {
    const d = detail()
    d.confirmations[1] = { ...d.confirmations[1], kind: 'guest' } as typeof d.confirmations[number]
    mocks.get.mockResolvedValue({ data: d })
    const w = mountC()
    await flushPromises()
    await w.get('button[aria-label="Ver perfil de Ana"]').trigger('click')
    await flushPromises()
    expect(w.text()).toContain('Participou como avulso nesta partida.')
    expect(mocks.get).not.toHaveBeenCalledWith('/users/u-a/profile')
    w.unmount()
  })

  it('abre o perfil de quem ganhou destaque no histórico', async () => {
    const d = detail()
    d.match.status = 'finished'
    d.results = [{ category: 'top_scorer', winners: [{ user_id: 'u-a', name: 'Ana', avatar_color: '#3B82A0', votes: 2 }] }] as typeof d.results
    mocks.get.mockImplementation((path: string) => Promise.resolve({ data: path === '/matches/m1' ? d : {
      id: 'u-a', name: 'Ana', avatar_color: '#3B82A0', role: 'player', created_at: '2026-07-10T12:00:00Z',
      stats: { matches_played: 7, top_scorer_count: 2, worst_count: 1 },
    } }))
    const w = mountC()
    await flushPromises()
    await w.findAll('button[aria-label="Ver perfil de Ana"]')[0].trigger('click')
    await flushPromises()
    expect(mocks.get).toHaveBeenCalledWith('/users/u-a/profile')
    expect(w.text()).toContain('Perfil do jogador')
    w.unmount()
  })
})

const withVotes = (votes: Record<string, string[]>) => {
  const d = detail()
  Object.assign(d.my_votes, votes)
  mocks.get.mockResolvedValue({ data: d })
}
const panel = (w: ReturnType<typeof mountC>) => w.get('[role="tabpanel"]')
const openTab = (w: ReturnType<typeof mountC>, key: string) => w.get(`[data-test="tab-${key}"]`).trigger('click')
const candidate = (w: ReturnType<typeof mountC>, name: string) =>
  panel(w).findAll('button[aria-pressed]').find((b) => b.text().includes(name))
async function pick(w: ReturnType<typeof mountC>, key: string, ...names: string[]) {
  await openTab(w, key)
  for (const n of names) await candidate(w, n)!.trigger('click')
}
const submit = (w: ReturnType<typeof mountC>) => w.get('[data-test="submit-votes"]')
const complete = { top_scorer: ['u-a'], best_defender: ['u-b'], best_passer: ['u-c'], worst_player: ['u-c'], best_goal: [] }

describe('cédula da votação (FUT-003 + score)', () => {
  it('mostra as 5 categorias em abas, com MVP no lugar de artilheiro', async () => {
    const w = mountC()
    await flushPromises()
    const tabs = w.findAll('[role="tab"]').map((t) => t.text())
    expect(tabs).toHaveLength(5)
    expect(tabs[0]).toContain('MVP')
    expect(w.text()).toContain('MVP da partida')
    expect(w.text().toLowerCase()).not.toContain('artilheiro')
    expect(w.get('[data-test="ballot-hint"]').text()).toContain('Escolha 1 jogador (obrigatório) e, se quiser, um 2º')
    await openTab(w, 'best_goal')
    expect(w.get('[data-test="ballot-hint"]').text()).toBe('Opcional · 1 voto')
  })

  it('esconde o próprio eleitor onde não vale autovoto e mostra no melhor gol', async () => {
    const w = mountC()
    await flushPromises()
    for (const key of ['top_scorer', 'best_defender', 'best_passer', 'worst_player']) {
      await openTab(w, key)
      expect(candidate(w, 'Você')).toBeUndefined()
      expect(panel(w).findAll('button[aria-pressed]')).toHaveLength(3)
    }
    await openTab(w, 'best_goal')
    expect(candidate(w, 'Você')).toBeDefined()
  })

  it('enviar só libera com todas as obrigatórias e manda a cédula completa', async () => {
    const w = mountC()
    await flushPromises()
    expect(submit(w).attributes('disabled')).toBeDefined()
    expect(submit(w).text()).toBe('Faltam 4 categorias')
    await pick(w, 'top_scorer', 'Ana', 'Bruno')
    await pick(w, 'best_defender', 'Bruno')
    await pick(w, 'best_passer', 'Caio')
    expect(submit(w).text()).toBe('Falta 1 categoria')
    expect(w.text()).toContain('Falta: Perna de pau')
    await pick(w, 'worst_player', 'Caio')
    expect(w.get('[data-test="ballot-progress"]').text()).toBe('4 de 4')
    expect(submit(w).attributes('disabled')).toBeUndefined()
    expect(submit(w).text()).toBe('Enviar votos')
    await submit(w).trigger('click')
    await flushPromises()
    expect(mocks.put).toHaveBeenCalledTimes(1)
    expect(mocks.put).toHaveBeenCalledWith('/matches/m1/votes', {
      votes: { top_scorer: ['u-a', 'u-b'], best_defender: ['u-b'], best_passer: ['u-c'], worst_player: ['u-c'], best_goal: [] },
      complete: true,
    })
    expect(mocks.post).not.toHaveBeenCalled()
    expect(mocks.delete).not.toHaveBeenCalled()
  })

  it('trocar um voto com os 2 usados é um envio só, com a cédula inteira', async () => {
    withVotes({ ...complete, top_scorer: ['u-a', 'u-b'] })
    const w = mountC()
    await flushPromises()
    await pick(w, 'top_scorer', 'Bruno', 'Caio') // desmarca Bruno, marca Caio
    await submit(w).trigger('click')
    await flushPromises()
    expect(mocks.put).toHaveBeenCalledWith('/matches/m1/votes', {
      votes: { ...complete, top_scorer: ['u-a', 'u-c'] },
      complete: true,
    })
  })

  it('desmarcar o único voto de uma obrigatória bloqueia o envio', async () => {
    withVotes(complete)
    const w = mountC()
    await flushPromises()
    await pick(w, 'best_defender', 'Bruno')
    expect(submit(w).attributes('disabled')).toBeDefined()
    expect(submit(w).text()).toBe('Falta 1 categoria')
  })

  it('sem mudança no rascunho o botão mostra votos registrados', async () => {
    withVotes(complete)
    const w = mountC()
    await flushPromises()
    await pick(w, 'top_scorer', 'Bruno', 'Bruno') // marca e desmarca: volta ao gravado
    expect(submit(w).text()).toBe('Votos registrados ✓')
    await submit(w).trigger('click')
    expect(mocks.put).not.toHaveBeenCalled()
  })

  it('não permite passar do limite: 2 nas obrigatórias, 1 no melhor gol', async () => {
    const w = mountC()
    await flushPromises()
    await pick(w, 'top_scorer', 'Ana', 'Bruno', 'Caio')
    expect(w.text()).toContain('Escolha no máximo 2')
    expect(candidate(w, 'Caio')!.attributes('aria-pressed')).toBe('false')
    await pick(w, 'best_goal', 'Ana', 'Bruno')
    expect(w.text()).toContain('apenas 1 jogador')
  })

  it('voto antigo em si mesmo como MVP sai da cédula', async () => {
    withVotes({ ...complete, top_scorer: [meId, 'u-a'] })
    const w = mountC()
    await flushPromises()
    await submit(w).trigger('click')
    await flushPromises()
    expect(mocks.put).toHaveBeenCalledWith('/matches/m1/votes', { votes: { ...complete, top_scorer: ['u-a'] }, complete: true })
  })

  it('sair da tela com rascunho parcial envia só o alterado, sem complete', async () => {
    const w = mountC()
    await flushPromises()
    await pick(w, 'top_scorer', 'Ana')
    w.unmount()
    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe('/api/matches/m1/votes')
    expect(init).toMatchObject({ method: 'PUT', keepalive: true })
    expect(JSON.parse(init.body)).toEqual({ votes: { top_scorer: ['u-a'] } })
  })

  it('sair da tela com a cédula completa envia com complete', async () => {
    withVotes({ ...complete, best_defender: [] })
    const w = mountC()
    await flushPromises()
    await pick(w, 'best_defender', 'Ana')
    window.dispatchEvent(new Event('pagehide'))
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(JSON.parse(fetchMock.mock.calls[0][1].body)).toEqual({ votes: { ...complete, best_defender: ['u-a'] }, complete: true })
    w.unmount()
  })

  it('sair da tela sem rascunho não envia nada', async () => {
    const w = mountC()
    await flushPromises()
    w.unmount()
    window.dispatchEvent(new Event('pagehide'))
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('restaura rascunho do localStorage após remount (auto-envio fallback)', async () => {
    const w = mountC()
    await flushPromises()
    await pick(w, 'top_scorer', 'Ana')
    const w2 = mountC()
    await flushPromises()
    expect(candidate(w2, 'Ana')!.attributes('aria-pressed')).toBe('true')
  })
})

describe('notas e gols da partida', () => {
  const finished = () => {
    const d = detail()
    d.match.status = 'finished'
    return d
  }
  const scores = {
    available: true, reason: '', provisional: true,
    scores: [{
      user_id: 'u-a', name: 'Ana', avatar_color: '#123456', score: 8.1,
      breakdown: {
        base: 5, raw: 8.05, voters: 9,
        categories: { top_scorer: { votes: 4, voters: 9, share: 0.44, points: 1.33 }, worst_player: { votes: 1, voters: 9, share: 0.11, points: -1 } },
        mvp_bonus: 1, goals: { count: 2, points: 1, capped: false }, assists: { count: 0, points: 0, capped: false }, worst_capped: false,
      },
    }],
  }
  const goals = {
    goals: [{ id: 'g1', scorer_id: 'u-a', scorer_name: 'Ana', assist_id: 'u-b', assist_name: 'Bruno', replay_ref: '12:40', created_at: '' }],
    players: [{ user_id: 'u-a', name: 'Ana', avatar_color: '#123456', goals: 1, assists: 0 }, { user_id: 'u-b', name: 'Bruno', avatar_color: '#123456', goals: 0, assists: 1 }],
    goal_leaders: ['u-a'],
    stats_confirmed_at: null,
  }
  const respond = (overrides: Record<string, unknown> = {}) => (path: string) => {
    const table: Record<string, unknown> = { '/matches/m1': finished(), '/matches/m1/scores': scores, '/matches/m1/goals': goals, ...overrides }
    return Promise.resolve({ data: table[path] ?? [] })
  }

  it('partida encerrada mostra notas, gols e artilheiro antes dos resultados', async () => {
    mocks.get.mockImplementation(respond())
    const w = mountC()
    await flushPromises()
    const html = w.html()
    expect(html.indexOf('data-test="match-scores"')).toBeLessThan(html.indexOf('data-test="match-goals"'))
    expect(html.indexOf('data-test="match-goals"')).toBeLessThan(html.indexOf('data-test="result-top_scorer"'))
    expect(w.get('[data-test="match-scores"]').text()).toContain('8,1')
    expect(w.get('[data-test="match-scores"]').text()).toContain('Provisório')
    expect(w.get('[data-test="goal-leader"]').text()).toContain('Artilheiro · Ana')
    expect(w.get('[data-test="result-top_scorer"]').text()).toContain('MVP da partida')
    await w.get('[data-test="match-scores"] button[aria-expanded]').trigger('click')
    const breakdown = w.get('[data-test="score-breakdown"]').text()
    expect(breakdown).toContain('+1,3')
    expect(breakdown).toContain('−1,0')
    expect(breakdown).toContain('8,05')
  })

  it('partida antiga mostra o aviso de sem nota', async () => {
    mocks.get.mockImplementation(respond({ '/matches/m1/scores': { available: false, reason: 'legacy', provisional: false, scores: [] } }))
    const w = mountC()
    await flushPromises()
    expect(w.get('[data-test="match-scores"]').text()).toContain('anterior ao sistema de notas')
  })

  it('votação aberta mostra gols e não mostra notas', async () => {
    mocks.get.mockImplementation((path: string) => Promise.resolve({ data: path === '/matches/m1' ? detail() : path === '/matches/m1/goals' ? goals : [] }))
    const w = mountC()
    await flushPromises()
    expect(w.find('[data-test="match-goals"]').exists()).toBe(true)
    expect(w.find('[data-test="match-scores"]').exists()).toBe(false)
    expect(mocks.get).not.toHaveBeenCalledWith('/matches/m1/scores')
  })
})
