// Rascunho e cédula da votação pós-partida (FUT-003 + score de jogadores).
// Toques alteram o rascunho localmente; "Enviar votos" manda a cédula
// completa (todas as categorias + `complete: true`) num PUT só. Funções puras,
// usadas pelo membro (MatchDetailContent) e pelo avulso (GuestVoteView).
import type { VoteCategory } from '../api/types'
import { VOTE_CATEGORY_DEFS } from './voteCategories'

// Limite das categorias de 2 votos (o melhor gol aceita só 1).
export const MAX_VOTES_PER_CATEGORY = 2

/** Regras de uma categoria na cédula (subconjunto de VoteCategoryInfo). */
export interface BallotCategory {
  key: VoteCategory
  label: string
  min_votes: number
  max_votes: number
  allow_self: boolean
}

export type VoteMap = Partial<Record<VoteCategory, string[]>>
export type Ballot = Partial<Record<VoteCategory, string[]>>

/** Corpo de `PUT /matches/{id}/votes` e `PUT /public/guest-vote/{token}/votes`. */
export interface VoteSubmission {
  votes: Ballot
  complete?: true
}

const sameSet = (a: string[], b: string[]) => [...a].sort().join(',') === [...b].sort().join(',')

/** Tira o próprio eleitor onde não vale autovoto e corta o excesso do limite. */
function allowed(ids: string[], category: BallotCategory, voterId?: string): string[] {
  const out = category.allow_self || !voterId ? ids : ids.filter((id) => id !== voterId)
  return out.slice(0, category.max_votes)
}

/**
 * O que aparece marcado: o rascunho da categoria, se houver; senão, o que já
 * foi gravado. Autovoto proibido (ex.: MVP votado na PWA anterior) some.
 */
export function markedVotes(
  draft: VoteMap,
  persisted: VoteMap,
  categories: BallotCategory[] = VOTE_CATEGORY_DEFS,
  voterId?: string,
): Ballot {
  const out: Ballot = {}
  for (const c of categories) out[c.key] = allowed(draft[c.key] ?? persisted[c.key] ?? [], c, voterId)
  return out
}

/** Categorias em que o marcado difere do gravado, com a lista completa que deve valer. */
export function changedVotes(
  draft: VoteMap,
  persisted: VoteMap,
  categories: BallotCategory[] = VOTE_CATEGORY_DEFS,
  voterId?: string,
): VoteMap {
  const marks = markedVotes(draft, persisted, categories, voterId)
  const changed: VoteMap = {}
  for (const { key } of categories) {
    if (!sameSet(marks[key] ?? [], persisted[key] ?? [])) changed[key] = marks[key] ?? []
  }
  return changed
}

/** Marca ou desmarca um candidato; devolve null se passaria do limite. */
export function toggleCandidate(current: string[], candidateId: string, max = MAX_VOTES_PER_CATEGORY): string[] | null {
  if (current.includes(candidateId)) return current.filter((id) => id !== candidateId)
  if (current.length >= max) return null
  return [...current, candidateId]
}

/** Mensagem para quem tenta passar do limite da categoria. */
export function limitMessage(category: Pick<BallotCategory, 'max_votes'>): string {
  return category.max_votes === 1
    ? 'Nesta categoria você escolhe apenas 1 jogador. Desmarque para trocar.'
    : `Escolha no máximo ${category.max_votes} jogadores. Desmarque um para trocar.`
}

/** Candidatos da categoria: sem o próprio eleitor onde autovoto não vale. */
export function candidatesFor<T extends { user_id: string }>(
  participants: T[],
  category: Pick<BallotCategory, 'allow_self'>,
  voterId?: string,
): T[] {
  if (category.allow_self || !voterId) return participants
  return participants.filter((p) => p.user_id !== voterId)
}

/** Categorias obrigatórias ainda sem nenhum voto. */
export function missingCategories(marks: Ballot, categories: BallotCategory[]): BallotCategory[] {
  return categories.filter((c) => c.min_votes > 0 && (marks[c.key]?.length ?? 0) < c.min_votes)
}

/** Cédula pronta para envio: toda categoria obrigatória tem ao menos 1 voto. */
export function isBallotComplete(marks: Ballot, categories: BallotCategory[]): boolean {
  return categories.length > 0 && missingCategories(marks, categories).length === 0
}

/** Corpo do "Enviar votos": todas as categorias, inclusive as vazias, e complete. */
export function ballotSubmission(marks: Ballot, categories: BallotCategory[]): VoteSubmission {
  const votes: Ballot = {}
  for (const c of categories) votes[c.key] = [...(marks[c.key] ?? [])]
  return { votes, complete: true }
}

/**
 * Envio automático ao sair da tela com rascunho pendente. Cédula completa vai
 * como no botão; rascunho parcial vai só com as categorias alteradas e SEM
 * `complete` (a API aplica as regras antigas e não exige as obrigatórias).
 * Sem mudança, nada a enviar (null).
 */
export function leaveSubmission(
  draft: VoteMap,
  persisted: VoteMap,
  categories: BallotCategory[],
  voterId?: string,
): VoteSubmission | null {
  const changed = changedVotes(draft, persisted, categories, voterId)
  if (Object.keys(changed).length === 0) return null
  const marks = markedVotes(draft, persisted, categories, voterId)
  if (isBallotComplete(marks, categories)) return ballotSubmission(marks, categories)
  return { votes: changed }
}

/** Dica da categoria: "Escolha 1 jogador (obrigatório) e, se quiser, um 2º". */
export function categoryHint(category: Pick<BallotCategory, 'min_votes' | 'max_votes' | 'allow_self'>): string {
  const { min_votes: min, max_votes: max } = category
  let hint: string
  if (min === 0) hint = max === 1 ? 'Opcional · 1 voto' : `Opcional · até ${max} votos`
  else if (min === 1 && max === 2) hint = 'Escolha 1 jogador (obrigatório) e, se quiser, um 2º'
  else if (min === max) hint = min === 1 ? 'Escolha 1 jogador (obrigatório)' : `Escolha ${min} jogadores (obrigatório)`
  else hint = `Escolha de ${min} a ${max} jogadores`
  if (!category.allow_self && min > 0) hint += ' · sem voto em si mesmo'
  return hint
}

/** Texto do botão enquanto falta categoria obrigatória. */
export function missingLabel(missing: number): string {
  return missing === 1 ? 'Falta 1 categoria' : `Faltam ${missing} categorias`
}
