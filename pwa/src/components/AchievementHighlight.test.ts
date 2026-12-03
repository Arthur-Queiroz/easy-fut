import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  push: vi.fn(),
  route: null as unknown as { name: string; meta: Record<string, unknown> },
  auth: null as unknown as { user: { id: string; kind: string } | null; isLoggedIn: boolean; isActive: boolean },
}))
vi.mock('../api/client', () => ({ api: { get: mocks.get, post: mocks.post }, errorMessage: () => 'Erro' }))
vi.mock('vue-router', async () => {
  const { reactive } = await import('vue')
  mocks.route = reactive({ name: 'home', meta: {} })
  return { useRoute: () => mocks.route, useRouter: () => ({ push: mocks.push }) }
})
vi.mock('../stores/auth', async () => {
  const { reactive } = await import('vue')
  mocks.auth = reactive({ user: { id: 'u1', kind: 'member' }, isLoggedIn: true, isActive: true })
  return { useAuthStore: () => mocks.auth }
})
import AchievementHighlight from './AchievementHighlight.vue'
import type { UnseenAchievement } from '../api/types'

function item(partial: Partial<UnseenAchievement> = {}): UnseenAchievement {
  return { key: 'goal_leader', level: 1, name: 'Artilheiro', emoji: '👑', label: 'Bronze', unlocked_at: '2026-11-28', backfill: false, ...partial }
}

function respond(unseen: UnseenAchievement[], unlocked = 3) {
  mocks.get.mockResolvedValue({ data: { achievements: [], unseen, unlocked_count: unlocked, total_count: 35 } })
}

function mountIt() {
  return mount(AchievementHighlight, { global: { stubs: { Teleport: true } } })
}

let userSeq = 0
enableAutoUnmount(afterEach)

beforeEach(() => {
  vi.clearAllMocks()
  mocks.post.mockResolvedValue({ data: { ok: true } })
  mocks.route.name = 'home'
  mocks.route.meta = {}
  // Usuário novo a cada teste: a checagem é uma vez por usuário e por carga.
  mocks.auth.user = { id: `u-${++userSeq}`, kind: 'member' }
  mocks.auth.isLoggedIn = true
  mocks.auth.isActive = true
})

describe('destaque de conquista nova', () => {
  it('uma conquista nova', async () => {
    respond([item()])
    const w = mountIt()
    await flushPromises()
    expect(mocks.get).toHaveBeenCalledWith('/me/achievements')
    expect(w.get('[data-test="achievement-highlight"]').attributes('data-kind')).toBe('single')
    expect(w.text()).toContain('Nova conquista!')
    expect(w.get('[data-test="highlight-item"]').text()).toBe('Artilheiro · Bronze')
  })

  it('várias conquistas novas', async () => {
    respond([item(), item({ key: 'hat_trick', name: 'Hat-trick', emoji: '🎩', label: '' })])
    const w = mountIt()
    await flushPromises()
    expect(w.text()).toContain('2 novas conquistas!')
    expect(w.findAll('[data-test="highlight-item"]').map((li) => li.text())).toEqual(['👑Artilheiro · Bronze', '🎩Hat-trick'])
  })

  it('carga inicial vai para Minhas conquistas e marca como visto', async () => {
    respond([item({ backfill: true }), item({ key: 'debut', label: '', backfill: true })], 7)
    const w = mountIt()
    await flushPromises()
    expect(w.text()).toContain('Suas conquistas chegaram!')
    expect(w.get('[data-test="highlight-subtitle"]').text()).toContain('Você já tem 7 conquistas')
    await w.get('[data-test="highlight-cta"]').trigger('click')
    await flushPromises()
    expect(mocks.post).toHaveBeenCalledWith('/me/achievements/seen')
    expect(mocks.post).toHaveBeenCalledTimes(1)
    expect(mocks.push).toHaveBeenCalledWith({ name: 'achievements' })
    expect(w.find('[data-test="achievement-highlight"]').exists()).toBe(false)
  })

  it('fechar marca como visto', async () => {
    respond([item()])
    const w = mountIt()
    await flushPromises()
    await w.get('button[aria-label="Fechar"]').trigger('click')
    await flushPromises()
    expect(mocks.post).toHaveBeenCalledWith('/me/achievements/seen')
    expect(mocks.push).not.toHaveBeenCalled()
    expect(w.find('[data-test="achievement-highlight"]').exists()).toBe(false)
  })

  it('sem novidades não mostra nada', async () => {
    respond([])
    const w = mountIt()
    await flushPromises()
    expect(w.find('[data-test="achievement-highlight"]').exists()).toBe(false)
    expect(mocks.post).not.toHaveBeenCalled()
  })

  it('falha na API não mostra nada', async () => {
    mocks.get.mockRejectedValue(new Error('offline'))
    const w = mountIt()
    await flushPromises()
    expect(w.find('[data-test="achievement-highlight"]').exists()).toBe(false)
  })

  it('não busca em telas de admin, públicas ou de inativo; busca ao voltar ao app, uma vez', async () => {
    respond([item()])
    mocks.route.name = 'admin-dashboard'
    mocks.route.meta = { admin: true }
    const w = mountIt()
    await flushPromises()
    expect(mocks.get).not.toHaveBeenCalled()

    mocks.route.name = 'login'
    mocks.route.meta = { public: true }
    await flushPromises()
    expect(mocks.get).not.toHaveBeenCalled()

    mocks.route.name = 'home'
    mocks.route.meta = {}
    mocks.auth.isActive = false
    await flushPromises()
    expect(mocks.get).not.toHaveBeenCalled()

    mocks.auth.isActive = true
    await flushPromises()
    expect(mocks.get).toHaveBeenCalledTimes(1)
    expect(w.text()).toContain('Nova conquista!')

    mocks.route.name = 'ranking'
    await flushPromises()
    expect(mocks.get).toHaveBeenCalledTimes(1)
  })
})
