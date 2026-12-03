// Categorias da votação pós-partida (score de jogadores, 2026-12-03).
// A fonte da verdade é `GET /vote-categories` (membro logado). A página
// pública do avulso não tem sessão, então usa VOTE_CATEGORY_DEFS, que repete
// os mesmos dados da spec (§2 e §7.1): mantenha os dois em sincronia.
// O carregamento da API fica em src/api/voteCategories.ts.
import type { VoteCategory, VoteCategoryInfo } from '../api/types'

export const VOTE_CATEGORY_DEFS: VoteCategoryInfo[] = [
  { key: 'top_scorer', label: 'MVP da partida', title: 'MVP', polarity: 'positive', min_votes: 1, max_votes: 2, allow_self: false, scored: true, order: 1 },
  { key: 'best_defender', label: 'Melhor defensor', title: 'Melhor defensor', polarity: 'positive', min_votes: 1, max_votes: 2, allow_self: false, scored: true, order: 2 },
  { key: 'best_passer', label: 'Melhores passes', title: 'Melhores passes', polarity: 'positive', min_votes: 1, max_votes: 2, allow_self: false, scored: true, order: 3 },
  { key: 'worst_player', label: 'Perna de pau', title: 'Perna de pau', polarity: 'negative', min_votes: 1, max_votes: 2, allow_self: false, scored: true, order: 4 },
  { key: 'best_goal', label: 'Melhor gol', title: 'Melhor gol', polarity: 'positive', min_votes: 0, max_votes: 1, allow_self: true, scored: false, order: 5 },
]

export const VOTE_CATEGORY_KEYS: VoteCategory[] = VOTE_CATEGORY_DEFS.map((c) => c.key)

/** Rótulo curto (abas, chips e tabelas): "MVP", "Defensor"… */
export const VOTE_CATEGORY_SHORT: Record<VoteCategory, string> = {
  top_scorer: 'MVP',
  best_defender: 'Defensor',
  best_passer: 'Passes',
  worst_player: 'Perna de pau',
  best_goal: 'Melhor gol',
}

/** Rótulo completo, com "MVP da partida" no lugar do antigo "Artilheiro". */
export const VOTE_CATEGORY_LABELS: Record<VoteCategory, string> = {
  top_scorer: 'MVP da partida',
  best_defender: 'Melhor defensor',
  best_passer: 'Melhores passes',
  worst_player: 'Perna de pau',
  best_goal: 'Melhor gol',
}

/** Título do resultado na partida encerrada. */
export const VOTE_RESULT_LABELS: Record<VoteCategory, string> = {
  top_scorer: 'MVP da partida',
  best_defender: 'Melhor defensor da partida',
  best_passer: 'Melhores passes da partida',
  worst_player: 'Perna de pau da partida',
  best_goal: 'Melhor gol da partida',
}

// Visual de cada categoria, só com tokens do tema (claro e escuro).
export interface CategoryStyle {
  icon?: 'trophy' | 'ball' // ícone do NavIcon; sem ícone usa o emoji
  emoji: string
  soft: string // fundo suave (chip/selecionado)
  text: string // cor do texto
  border: string // borda do selecionado
  solid: string // bolinha de check
}

const STYLES: Record<VoteCategory, CategoryStyle> = {
  top_scorer: { icon: 'trophy', emoji: '🏆', soft: 'bg-brandSoft', text: 'text-brand', border: 'border-brand', solid: 'bg-brand' },
  best_defender: { emoji: '🛡️', soft: 'bg-infoBg', text: 'text-info', border: 'border-info', solid: 'bg-info' },
  best_passer: { emoji: '🎯', soft: 'bg-infoBg', text: 'text-info', border: 'border-info', solid: 'bg-info' },
  worst_player: { emoji: '🥴', soft: 'bg-warnBg', text: 'text-warn', border: 'border-warn', solid: 'bg-warn' },
  best_goal: { icon: 'ball', emoji: '⚽', soft: 'bg-brandSoft', text: 'text-brand', border: 'border-brand', solid: 'bg-brand' },
}

export function categoryStyle(key: string): CategoryStyle {
  return STYLES[key as VoteCategory] ?? STYLES.best_passer
}
