import { describe, expect, it } from 'vitest'
import { formatPercent, formatPoints, formatRawScore, formatScore } from './format'
import { SCORE_SETTING_FIELDS, scoreChipClass, scoreTextClass, validateScoreSettings } from './score'

describe('formatScore', () => {
  it('uma casa com vírgula', () => {
    expect(formatScore(7.3)).toBe('7,3')
    expect(formatScore(5)).toBe('5,0')
    expect(formatScore(10)).toBe('10,0')
    expect(formatScore(0)).toBe('0,0')
  })

  it('sem nota vira travessão', () => {
    expect(formatScore(null)).toBe('—')
    expect(formatScore(undefined)).toBe('—')
  })
})

describe('formatPoints', () => {
  it('sinal e vírgula, com o menos tipográfico', () => {
    expect(formatPoints(1.2)).toBe('+1,2')
    expect(formatPoints(-0.4)).toBe('−0,4')
    expect(formatPoints(-4)).toBe('−4,0')
  })

  it('arredonda os pontos do detalhamento para 1 casa', () => {
    expect(formatPoints(1.33)).toBe('+1,3')
    expect(formatPoints(0.45)).toBe('+0,5')
  })

  it('zero sem sinal', () => {
    expect(formatPoints(0)).toBe('0,0')
    expect(formatPoints(-0.01)).toBe('0,0')
  })
})

describe('outros formatos da nota', () => {
  it('bruta com 2 casas e fração em %', () => {
    expect(formatRawScore(8.05)).toBe('8,05')
    expect(formatRawScore(5)).toBe('5,00')
    expect(formatPercent(0.444)).toBe('44%')
  })
})

describe('cor da nota', () => {
  it('faixas: ≥ 7 marca, < 5 alerta, meio neutro, sem nota apagado', () => {
    expect(scoreTextClass(7)).toBe('text-brand')
    expect(scoreTextClass(6.9)).toBe('text-ink')
    expect(scoreTextClass(4.9)).toBe('text-warn')
    expect(scoreTextClass(null)).toBe('text-ink3')
    expect(scoreChipClass(8)).toContain('bg-brandSoft')
    expect(scoreChipClass(3)).toContain('bg-warnBg')
  })
})

describe('validateScoreSettings', () => {
  const valid = Object.fromEntries(SCORE_SETTING_FIELDS.map((f) => [f.key, 1]))

  it('aceita valores ≥ 0 dentro dos limites', () => {
    expect(validateScoreSettings(valid)).toBe('')
    expect(validateScoreSettings({ ...valid, base: 10, ranking_min_pct: 100 })).toBe('')
  })

  it('recusa vazio, negativo, base acima de 10 e percentual acima de 100', () => {
    expect(validateScoreSettings({ ...valid, goal_cap: '' })).toContain('Teto dos gols')
    expect(validateScoreSettings({ ...valid, mvp_weight: -1 })).toContain('MVP')
    expect(validateScoreSettings({ ...valid, base: 10.5 })).toBe('"Nota base" vai até 10.')
    expect(validateScoreSettings({ ...valid, ranking_min_pct: 101 })).toContain('até 100')
  })
})
