import { describe, expect, it } from 'vitest'
import type { Achievement, UnseenAchievement } from '../api/types'
import {
  achievementTitle,
  buildHighlight,
  formatRarity,
  formatUnlockedAt,
  hasProgress,
  isSingle,
  nextLockedTier,
  progressPct,
  progressText,
  tierClass,
  unlockedTierCount,
} from './achievements'

const tiered: Achievement = {
  key: 'goals', name: 'Goleador', emoji: '⚽', description: 'Marque gols', unit: 'gols marcados', current: 7,
  tiers: [
    { level: 1, label: 'Bronze', threshold: 1, unlocked_at: '2026-10-02', match_id: 'm1', rarity_pct: 60 },
    { level: 2, label: 'Prata', threshold: 5, unlocked_at: '2026-11-28', match_id: 'm2', rarity_pct: 25 },
    { level: 3, label: 'Ouro', threshold: 15, unlocked_at: null, match_id: null, rarity_pct: 0 },
  ],
}
const consistent: Achievement = {
  key: 'consistent', name: 'Regular', emoji: '📈', description: 'Média 7,0', unit: 'média', current: 72,
  tiers: [{ level: 1, label: '', threshold: 1, unlocked_at: null, match_id: null, rarity_pct: 12 }],
}
const debut: Achievement = {
  key: 'debut', name: 'Estreia', emoji: '👟', description: 'Primeira partida', unit: '', current: 1,
  tiers: [{ level: 1, label: '', threshold: 1, unlocked_at: '2026-09-01', match_id: 'm0', rarity_pct: 100 }],
}

function unseen(partial: Partial<UnseenAchievement>): UnseenAchievement {
  return { key: 'mvp', level: 1, name: 'Craque da galera', emoji: '🏆', label: 'Bronze', unlocked_at: '2026-11-28', backfill: false, ...partial }
}

describe('cartões de conquista', () => {
  it('níveis, progresso e raridade', () => {
    expect(isSingle(tiered)).toBe(false)
    expect(unlockedTierCount(tiered)).toBe(2)
    expect(nextLockedTier(tiered)?.label).toBe('Ouro')
    expect(progressText(tiered, nextLockedTier(tiered)!)).toBe('7 de 15')
    expect(progressPct(tiered, nextLockedTier(tiered)!)).toBe(47)
    expect(formatRarity(12)).toBe('12% do grupo')
    expect(formatUnlockedAt('2026-11-28')).toBe('28/11/2026')
    expect(formatUnlockedAt('2026-11-28T21:00:00Z')).toBe('28/11/2026')
    expect(hasProgress(tiered)).toBe(true)
  })

  it('progresso não passa da meta', () => {
    const a = { ...tiered, current: 20 }
    expect(progressText(a, a.tiers[2])).toBe('15 de 15')
    expect(progressPct(a, a.tiers[2])).toBe(100)
  })

  it('Regular mostra a média contra 7,0', () => {
    expect(isSingle(consistent)).toBe(true)
    expect(hasProgress(consistent)).toBe(true)
    expect(progressText(consistent, consistent.tiers[0])).toBe('média 7,2 de 7,0')
    expect(progressPct(consistent, consistent.tiers[0])).toBe(100)
    expect(progressText({ ...consistent, current: 0 }, consistent.tiers[0])).toBe('média — de 7,0')
    expect(progressPct({ ...consistent, current: 63 }, consistent.tiers[0])).toBe(90)
  })

  it('Regular mostra as partidas com nota que faltam antes da média', () => {
    const early = { ...consistent, current: 100, scored_matches: 1, min_scored_matches: 5 }
    expect(progressText(early, consistent.tiers[0])).toBe('1 de 5 partidas com nota · média 10,0')
    expect(progressPct(early, consistent.tiers[0])).toBe(20)
    expect(progressText({ ...early, current: 0, scored_matches: 0 }, consistent.tiers[0])).toBe('0 de 5 partidas com nota')
    const enough = { ...consistent, current: 68, scored_matches: 6, min_scored_matches: 5 }
    expect(progressText(enough, consistent.tiers[0])).toBe('média 6,8 de 7,0')
  })

  it('única sem contador não tem barra', () => {
    expect(isSingle(debut)).toBe(true)
    expect(hasProgress(debut)).toBe(false)
    expect(nextLockedTier(debut)).toBeNull()
  })

  it('cores e títulos por nível', () => {
    expect(tierClass(1)).toContain('bronze')
    expect(tierClass(2)).toContain('silver')
    expect(tierClass(3)).toContain('gold')
    expect(achievementTitle({ name: 'Artilheiro', label: 'Bronze' })).toBe('Artilheiro · Bronze')
    expect(achievementTitle({ name: 'Hat-trick', label: '' })).toBe('Hat-trick')
  })
})

describe('destaque de conquista nova', () => {
  it('nada a mostrar', () => {
    expect(buildHighlight([], 3)).toBeNull()
  })

  it('uma conquista', () => {
    const h = buildHighlight([unseen({})], 1)!
    expect(h.kind).toBe('single')
    expect(h.title).toBe('Nova conquista!')
  })

  it('várias conquistas', () => {
    const h = buildHighlight([unseen({}), unseen({ key: 'goals', backfill: true })], 5)!
    expect(h.kind).toBe('multiple')
    expect(h.title).toBe('2 novas conquistas!')
    expect(h.items).toHaveLength(2)
  })

  it('só carga inicial', () => {
    const h = buildHighlight([unseen({ backfill: true }), unseen({ key: 'debut', label: '', backfill: true })], 7)!
    expect(h.kind).toBe('backfill')
    expect(h.title).toBe('Suas conquistas chegaram!')
    expect(h.subtitle).toContain('Você já tem 7 conquistas')
    expect(buildHighlight([unseen({ backfill: true })], 1)!.subtitle).toContain('Você já tem 1 conquista.')
  })
})
