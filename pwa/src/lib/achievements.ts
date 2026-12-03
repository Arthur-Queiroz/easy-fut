// Regras de exibição das conquistas (cartões de "Minhas conquistas" e o
// destaque de conquista nova). A API é dona do cálculo; aqui só formatamos.
import type { Achievement, AchievementTier, UnseenAchievement } from '../api/types'
import { formatDMY } from './format'

/** Chave da conquista "Regular": `current` é a média × 10 e a meta é 7,0. */
export const CONSISTENT_KEY = 'consistent'
export const CONSISTENT_TARGET = 70

/** Conquista única: um só nível, sem rótulo (Bronze/Prata/Ouro). */
export function isSingle(achievement: Achievement): boolean {
  return achievement.tiers.length === 1 && !achievement.tiers[0].label
}

export function isUnlocked(tier: AchievementTier): boolean {
  return !!tier.unlocked_at
}

export function unlockedTierCount(achievement: Achievement): number {
  return achievement.tiers.filter(isUnlocked).length
}

/** Primeiro nível ainda bloqueado (o próximo a conquistar); null se completa. */
export function nextLockedTier(achievement: Achievement): AchievementTier | null {
  return achievement.tiers.find((t) => !isUnlocked(t)) ?? null
}

/** 'YYYY-MM-DD' (ou timestamp) → '28/11/2026'. */
export function formatUnlockedAt(date: string): string {
  return formatDMY(date.slice(0, 10))
}

/** 12 → '12% do grupo'. */
export function formatRarity(pct: number): string {
  return `${Math.round(pct)}% do grupo`
}

/** Média × 10 → '7,2'. */
function formatTenths(value: number): string {
  return (value / 10).toFixed(1).replace('.', ',')
}

/** Regular ainda sem o mínimo de partidas com nota: devolve [tem, exigidas]. */
function missingScoredMatches(achievement: Achievement): [number, number] | null {
  const have = achievement.scored_matches
  const need = achievement.min_scored_matches
  if (have === undefined || need === undefined || have >= need) return null
  return [have, need]
}

/**
 * Texto do progresso até o próximo nível: '7 de 15'. Na Regular, primeiro
 * as partidas com nota ('1 de 5 partidas com nota · média 10,0'), depois a
 * média ('média 7,2 de 7,0').
 */
export function progressText(achievement: Achievement, tier: AchievementTier): string {
  if (achievement.key === CONSISTENT_KEY) {
    const avg = achievement.current > 0 ? formatTenths(achievement.current) : '—'
    const missing = missingScoredMatches(achievement)
    if (missing) {
      const suffix = achievement.current > 0 ? ` · média ${avg}` : ''
      return `${missing[0]} de ${missing[1]} partidas com nota${suffix}`
    }
    return `média ${avg} de ${formatTenths(CONSISTENT_TARGET)}`
  }
  return `${Math.min(achievement.current, tier.threshold)} de ${tier.threshold}`
}

/** Fração 0–100 do progresso até o nível. */
export function progressPct(achievement: Achievement, tier: AchievementTier): number {
  const missing = achievement.key === CONSISTENT_KEY ? missingScoredMatches(achievement) : null
  if (missing) return Math.round((missing[0] / missing[1]) * 100)
  const target = achievement.key === CONSISTENT_KEY ? CONSISTENT_TARGET : tier.threshold
  if (target <= 0) return 0
  return Math.max(0, Math.min(100, Math.round((achievement.current / target) * 100)))
}

/** Mostra barra de progresso? Únicas só quando há contador útil (Regular). */
export function hasProgress(achievement: Achievement): boolean {
  return !isSingle(achievement) || achievement.key === CONSISTENT_KEY
}

/** Classes do chip do nível desbloqueado (bronze, prata, ouro). */
export function tierClass(level: number): string {
  if (level >= 3) return 'bg-goldBg text-gold'
  if (level === 2) return 'bg-silverBg text-silver'
  return 'bg-bronzeBg text-bronze'
}

/** 'Artilheiro · Bronze' (únicas: só o nome). */
export function achievementTitle(item: { name: string; label: string }): string {
  return item.label ? `${item.name} · ${item.label}` : item.name
}

export function pluralConquistas(n: number): string {
  return n === 1 ? '1 conquista' : `${n} conquistas`
}

export type HighlightKind = 'single' | 'multiple' | 'backfill'

export interface Highlight {
  kind: HighlightKind
  title: string
  subtitle: string
  items: UnseenAchievement[]
}

/**
 * Conteúdo do modal de conquista nova; null sem nada a mostrar.
 * Só carga inicial (backfill) → "Suas conquistas chegaram!", sem listar uma por uma.
 */
export function buildHighlight(unseen: UnseenAchievement[], unlockedCount: number): Highlight | null {
  if (!unseen.length) return null
  if (unseen.every((u) => u.backfill)) {
    return {
      kind: 'backfill',
      title: 'Suas conquistas chegaram!',
      subtitle: `Você já tem ${pluralConquistas(Math.max(unlockedCount, unseen.length))}. Bora ver?`,
      items: unseen,
    }
  }
  if (unseen.length === 1) {
    return { kind: 'single', title: 'Nova conquista!', subtitle: 'Mandou bem! Olha o que você desbloqueou:', items: unseen }
  }
  return {
    kind: 'multiple',
    title: `${unseen.length} novas conquistas!`,
    subtitle: 'Tá voando! Olha o que você desbloqueou:',
    items: unseen,
  }
}
