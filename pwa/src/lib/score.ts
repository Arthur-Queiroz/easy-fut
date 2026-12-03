// Apresentação e validação da nota (0 a 10) do score de jogadores.
import type { ScoreSettings } from '../api/types'

/** ≥ 7 verde da marca, 5–6,9 texto padrão, < 5 alerta. */
export function scoreTextClass(score: number | null | undefined): string {
  if (score === null || score === undefined) return 'text-ink3'
  if (score >= 7) return 'text-brand'
  if (score < 5) return 'text-warn'
  return 'text-ink'
}

/** Variante de chip (fundo suave) para listas compactas como "Últimas notas". */
export function scoreChipClass(score: number): string {
  if (score >= 7) return 'bg-brandSoft text-brand'
  if (score < 5) return 'bg-warnBg text-warn'
  return 'bg-surface2 text-ink'
}

export interface ScoreSettingField {
  key: keyof ScoreSettings
  label: string
  hint: string
  step: number
  max?: number
}

// Campos de "Pesos da nota" em /admin/configuracoes, na ordem da fórmula.
export const SCORE_SETTING_FIELDS: ScoreSettingField[] = [
  { key: 'base', label: 'Nota base', hint: 'Nota de quem jogou, antes de votos e gols (máx. 10).', step: 0.1, max: 10 },
  { key: 'mvp_weight', label: 'MVP (peso)', hint: 'Multiplica a fração de votos de MVP recebidos (todos os votantes = peso cheio).', step: 0.1 },
  { key: 'mvp_bonus', label: 'Bônus do mais votado MVP', hint: 'Extra para o mais votado como MVP (empate: todos).', step: 0.1 },
  { key: 'defender_weight', label: 'Melhor defensor (peso)', hint: 'Multiplica a fração de votos de melhor defensor.', step: 0.1 },
  { key: 'passer_weight', label: 'Melhores passes (peso)', hint: 'Multiplica a fração de votos de melhores passes.', step: 0.1 },
  { key: 'goal_points', label: 'Pontos por gol', hint: 'Gols contra não contam.', step: 0.1 },
  { key: 'goal_cap', label: 'Teto dos gols', hint: 'Máximo somado pelos gols (ex.: 2,0 = 4 gols de 0,5).', step: 0.1 },
  { key: 'assist_points', label: 'Pontos por assistência', hint: 'Somados por assistência lançada.', step: 0.1 },
  { key: 'assist_cap', label: 'Teto das assistências', hint: 'Máximo somado pelas assistências.', step: 0.1 },
  { key: 'worst_per_vote', label: 'Perna de pau (por voto)', hint: 'Desconto por voto de perna de pau recebido.', step: 0.1 },
  { key: 'worst_cap', label: 'Teto do perna de pau', hint: 'Desconto máximo pelos votos de perna de pau.', step: 0.1 },
  { key: 'ranking_min_pct', label: 'Mínimo no ranking (%)', hint: '% das partidas do período para entrar no ranking (arredondado para cima).', step: 1, max: 100 },
]

/** Primeiro erro dos pesos (mesmas regras da API), ou '' se está tudo certo. */
export function validateScoreSettings(settings: Partial<Record<keyof ScoreSettings, unknown>>): string {
  for (const field of SCORE_SETTING_FIELDS) {
    const value = settings[field.key]
    if (typeof value !== 'number' || !Number.isFinite(value) || value < 0) {
      return `Preencha "${field.label}" com um valor maior ou igual a zero.`
    }
    if (field.max !== undefined && value > field.max) {
      return `"${field.label}" vai até ${field.max}.`
    }
  }
  return ''
}
