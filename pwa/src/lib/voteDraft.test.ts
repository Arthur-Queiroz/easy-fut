import { describe, expect, it } from 'vitest'
import {
  ballotSubmission,
  candidatesFor,
  categoryHint,
  changedVotes,
  isBallotComplete,
  leaveSubmission,
  markedVotes,
  missingCategories,
  missingLabel,
  toggleCandidate,
} from './voteDraft'
import { VOTE_CATEGORY_DEFS } from './voteCategories'
import { formatRemaining } from './format'

const cats = VOTE_CATEGORY_DEFS
const full = { top_scorer: ['a'], best_defender: ['b'], best_passer: ['c'], worst_player: ['d'] }

describe('voteDraft', () => {
  it('marcado usa o rascunho da categoria e cai no gravado nas outras', () => {
    expect(markedVotes({ top_scorer: ['a'] }, { top_scorer: ['b'], worst_player: ['c'] })).toEqual({
      top_scorer: ['a'],
      best_defender: [],
      best_passer: [],
      worst_player: ['c'],
      best_goal: [],
    })
  })

  it('autovoto proibido sai do marcado; no melhor gol fica', () => {
    const marks = markedVotes({}, { top_scorer: ['me', 'a'], best_goal: ['me'] }, cats, 'me')
    expect(marks.top_scorer).toEqual(['a'])
    expect(marks.best_goal).toEqual(['me'])
  })

  it('só categorias diferentes do gravado entram no diff, sem ligar para a ordem', () => {
    const persisted = { top_scorer: ['a', 'b'], worst_player: ['c'] }
    expect(changedVotes({ top_scorer: ['b', 'a'], worst_player: [] }, persisted)).toEqual({ worst_player: [] })
    expect(changedVotes({}, persisted)).toEqual({})
  })

  it('toggle respeita o limite da categoria', () => {
    expect(toggleCandidate([], 'a')).toEqual(['a'])
    expect(toggleCandidate(['a', 'b'], 'a')).toEqual(['b'])
    expect(toggleCandidate(['a', 'b'], 'c')).toBeNull()
    expect(toggleCandidate(['a'], 'b', 1)).toBeNull()
  })

  it('candidatos escondem o eleitor só onde não vale autovoto', () => {
    const people = [{ user_id: 'me' }, { user_id: 'a' }]
    const mvp = cats.find((c) => c.key === 'top_scorer')!
    const goal = cats.find((c) => c.key === 'best_goal')!
    expect(candidatesFor(people, mvp, 'me')).toEqual([{ user_id: 'a' }])
    expect(candidatesFor(people, goal, 'me')).toEqual(people)
    expect(candidatesFor(people, mvp)).toEqual(people)
  })

  it('cédula completa exige 1 voto em cada obrigatória; melhor gol é opcional', () => {
    const marks = markedVotes({}, full)
    expect(isBallotComplete(marks, cats)).toBe(true)
    const partial = markedVotes({ best_passer: [] }, full)
    expect(isBallotComplete(partial, cats)).toBe(false)
    expect(missingCategories(partial, cats).map((c) => c.key)).toEqual(['best_passer'])
    expect(isBallotComplete({}, [])).toBe(false)
  })

  it('envio manda todas as categorias, inclusive vazias, com complete', () => {
    expect(ballotSubmission(markedVotes({}, full), cats)).toEqual({
      votes: { ...full, best_goal: [] },
      complete: true,
    })
  })

  it('ao sair: parcial vai só com o alterado e sem complete; completo vai como o botão', () => {
    expect(leaveSubmission({}, full, cats)).toBeNull()
    expect(leaveSubmission({ top_scorer: ['x'] }, {}, cats)).toEqual({ votes: { top_scorer: ['x'] } })
    expect(leaveSubmission({ best_goal: ['x'] }, full, cats)).toEqual({ votes: { ...full, best_goal: ['x'] }, complete: true })
  })

  it('dicas e rótulo do que falta', () => {
    expect(categoryHint(cats[0])).toBe('Escolha 1 jogador (obrigatório) e, se quiser, um 2º · sem voto em si mesmo')
    expect(categoryHint(cats[4])).toBe('Opcional · 1 voto')
    expect(missingLabel(1)).toBe('Falta 1 categoria')
    expect(missingLabel(3)).toBe('Faltam 3 categorias')
  })
})

describe('formatRemaining', () => {
  const now = Date.parse('2026-10-21T12:00:00Z')
  it('formata mm:ss e h:mm:ss, sem negativo', () => {
    expect(formatRemaining('2026-10-21T12:29:05Z', now)).toBe('29:05')
    expect(formatRemaining('2026-10-21T13:02:03Z', now)).toBe('1:02:03')
    expect(formatRemaining('2026-10-21T11:00:00Z', now)).toBe('00:00')
  })
})
