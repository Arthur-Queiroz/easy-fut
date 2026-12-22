// Tipos espelhando o JSON da API Go.

export interface User {
  id: string
  name: string
  email: string
  phone: string
  avatar_color: string
  avatar_url?: string
  role: 'admin' | 'player'
  status: 'active' | 'inactive' | 'archived'
  kind: UserKind
  inactive_reason: string
  delinquent: boolean
  last_payment_at?: string
  created_at: string
}

// member: integrante do grupo; guest: avulso que pagou uma vaga (sem conta).
export type UserKind = 'member' | 'guest'

export interface UserStats {
  matches_played: number
  top_scorer_count: number // = mvp_count, mantido por compatibilidade
  worst_count: number
  // Score de jogadores (2026-12-03). Opcionais: o perfil público de outro
  // membro e respostas antigas podem não trazê-los.
  mvp_count?: number
  best_defender_count?: number
  best_passer_count?: number
  goal_leader_count?: number
  goals?: number
  assists?: number
  avg_score?: number | null // null sem nenhuma nota
  recent_scores?: RecentScore[] // últimas 5, mais recente primeiro
}

export interface RecentScore {
  match_id: string
  match_date: string
  score: number
}

export interface ActivePlayer {
  id: string
  name: string
  avatar_color: string
  avatar_url?: string
  role: 'admin' | 'player'
  created_at: string
}

export interface MemberProfile {
  id: string
  name: string
  avatar_color: string
  avatar_url?: string
  role: 'admin' | 'player'
  created_at: string
  stats: UserStats
  // Conquistas (2026-12-03): só as desbloqueadas, nível mais alto de cada uma,
  // mais recentes primeiro. Opcional para respostas antigas da API.
  achievements?: ProfileAchievement[]
}

export interface ProfilePreviewPerson {
  user_id: string
  name: string
  avatar_color: string
  avatar_url?: string
  kind?: UserKind
}

export interface Invite {
  id: string
  token: string
  invited_name: string
  phone: string
  role: 'admin' | 'player'
  creator_name: string
  expires_at: string
  used_at?: string
  revoked_at?: string
  access_count: number
  created_at: string
}

export type InvitePublicStatus = 'pending' | 'used' | 'revoked' | 'expired'

export interface InvitePublic {
  invited_name: string
  creator_name: string
  expires_at: string
  status: InvitePublicStatus
}

export type MatchStatus = 'open' | 'closed' | 'teams_drawn' | 'voting' | 'finished' | 'cancelled'

export interface Match {
  id: string
  match_date: string
  start_time: string
  end_time: string
  venue: string
  address: string
  confirmation_deadline: string
  status: MatchStatus
  cancel_reason: string
  notes: string
  voting_closes_at?: string
  finished_at?: string
  going_count: number
  not_going_count: number
  no_response_count: number
  media_count: number
  results?: VoteResult[]
  goal_leaders?: GoalLeader[] // só em partidas finished de GET /matches
  // Participação avulsa: venda por partida, com preço e total congelados ao abrir.
  guest_sale_open: boolean
  guest_slots: number
  guest_price_cents: number // valor base que vai para o caixa
  guest_total_cents: number // o que o avulso paga (taxa do Pix embutida)
  guest_confirmed_count: number // inscrições confirmadas
  guest_pending_count: number // reserved + pending_payment
}

export type Response = 'going' | 'not_going' | 'no_response'

export interface ConfirmationEntry {
  user_id: string
  name: string
  avatar_color: string
  avatar_url?: string
  role: 'admin' | 'player'
  kind: UserKind
  response: Response
  responded_at?: string
}

export interface Team {
  id: string
  match_id: string
  team_name: string
  team_color: string
  position: number
  members: TeamMember[]
}

export interface TeamMember {
  user_id: string
  name: string
  avatar_color: string
  avatar_url?: string
  kind: UserKind
}

// Grupo salvo de jogadores para agilizar a escalação manual (admin).
export interface TeamPreset {
  id: string
  name: string
  member_ids: string[]
  created_at: string
}

export type ChargeStatus = 'pending' | 'paid' | 'manual_paid' | 'overdue' | 'cancelled' | 'exempt'

export interface Charge {
  id: string
  user_id: string
  user_name: string
  user_role: 'admin' | 'player'
  avatar_color: string
  avatar_url?: string
  batch_id: string
  batch_kind: 'monthly' | 'match'
  batch_title: string
  reference_month: string
  amount_cents: number // rateio
  pix_fee_cents: number // taxa do Pix repassada (0 em cobranças antigas)
  pix_total_cents: number // o que o jogador paga no Pix
  status: ChargeStatus
  due_date: string
  paid_at?: string
  paid_method: string
  registered_by_name?: string
  pix_payload: string
  pix_ticket_url: string
  pix_qr_code_base64: string
}

export interface ChargeBatch {
  id: string
  kind: 'monthly' | 'match'
  title: string
  reference_month: string
  total_amount_cents: number
  user_count: number
  individual_amount_cents: number
  pix_fee_bps: number // taxa congelada no lote; 99 = 0,99%
  pix_fee_cents: number // taxa por pessoa no Pix
  due_date: string
  generated_by_name: string
  created_at: string
}

// top_scorer é o MVP votado (chave mantida por compatibilidade); o
// artilheiro (mais gols) é calculado a partir dos gols, não é categoria.
export type VoteCategory = 'top_scorer' | 'best_defender' | 'best_passer' | 'worst_player' | 'best_goal'

/** `GET /vote-categories`, na ordem da cédula. */
export interface VoteCategoryInfo {
  key: VoteCategory
  label: string
  title: string
  polarity: 'positive' | 'negative'
  min_votes: number
  max_votes: number
  allow_self: boolean
  scored: boolean
  order: number
}

export interface VoteResult {
  category: VoteCategory
  vote_count: number
  winners: Winner[]
}

export interface Winner {
  user_id: string
  name: string
  avatar_color: string
  avatar_url?: string
  votes: number
}

export type AwardImageStatus = 'pending' | 'generating' | 'ready' | 'failed'
export type AwardWhatsAppStatus = 'pending' | 'sending' | 'sent' | 'failed' | 'skipped'

export interface AwardImageWinner {
  user_id: string
  name: string
  votes: number
  has_avatar: boolean
}

export interface MatchAwardImage {
  id: string
  match_id: string
  category: VoteCategory
  winners: AwardImageWinner[]
  status: AwardImageStatus
  image_url: string
  mime_type: string
  model: string
  attempts: number
  error?: string
  whatsapp_status: AwardWhatsAppStatus
  whatsapp_sent_at?: string
  whatsapp_message_id?: string
  whatsapp_error?: string
  created_at: string
  updated_at: string
}

export interface Media {
  id: string
  match_id: string
  uploaded_by: string
  uploader_name: string
  type: 'photo' | 'video'
  url: string
  caption: string
  created_at: string
}

export interface Activity {
  id: string
  kind: string
  message: string
  created_at: string
}

export interface Dashboard {
  stats: {
    active_users: number
    inactive_users: number
    delinquents: number
    pending_invites: number
    month_paid_cents: number
    month_due_cents: number
    paid_count: number
    pending_count: number
    charge_count: number
  }
  delinquents: Charge[]
  activity: Activity[]
  next_match: Match | null
}

export interface MatchDetail {
  match: Match
  confirmations: ConfirmationEntry[]
  teams: Team[]
  media: Media[]
  is_participant: boolean
  my_votes: Record<string, string[]>
  results: VoteResult[] | null
}

export interface NextMatch {
  match: Match | null
  my_response?: Response
  confirmations?: ConfirmationEntry[]
}

export interface PushRecipient {
  id: string
  name: string
  status: User['status']
  avatar_color: string
  avatar_url?: string
  devices: number
}

export interface MatchReminderRecipient {
  id: string
  name: string
  avatar_color: string
  avatar_url?: string
  has_whatsapp: boolean
  reminder_status: '' | 'scheduled' | 'sent' | 'failed'
}

export interface PushBroadcast {
  id: string
  title: string
  body: string
  audience: 'all' | 'selected'
  creator_name: string
  created_at: string
  users: number
  devices: number
  sent: number
  pending: number
  failed: number
}

// --- Gols e assistências ---

export interface GoalLeader {
  user_id: string
  name: string
  goals: number
}

export interface Goal {
  id: string
  scorer_id: string
  scorer_name: string
  assist_id: string | null
  assist_name: string // '' sem assistência
  replay_ref: string
  created_at: string
}

export interface PlayerGoalSummary {
  user_id: string
  name: string
  avatar_color: string
  avatar_url?: string
  goals: number
  assists: number
}

/** `GET /matches/{id}/goals`. */
export interface MatchGoals {
  goals: Goal[]
  players: PlayerGoalSummary[]
  goal_leaders: string[] // user_ids do(s) artilheiro(s)
  stats_confirmed_at: string | null
}

export interface GoalInput {
  scorer_id: string
  assist_id: string | null
  replay_ref: string
}

// --- Notas ---

export interface ScoreCategoryBreakdown {
  votes: number
  voters: number
  share: number
  points: number
}

export interface ScoreCountBreakdown {
  count: number
  points: number
  capped: boolean
}

export interface ScoreBreakdown {
  base: number
  raw: number
  voters: number
  categories: Partial<Record<VoteCategory, ScoreCategoryBreakdown>>
  mvp_bonus: number
  goals: ScoreCountBreakdown
  assists: ScoreCountBreakdown
  worst_capped: boolean
}

export interface PlayerScore {
  user_id: string
  name: string
  avatar_color: string
  avatar_url?: string
  score: number
  breakdown: ScoreBreakdown
}

/** `GET /matches/{id}/scores`. */
export interface MatchScores {
  available: boolean
  reason: '' | 'legacy' | 'not_finished'
  provisional: boolean
  scores: PlayerScore[]
}

/** `GET`/`PUT /admin/score-settings`. */
export interface ScoreSettings {
  base: number
  mvp_weight: number
  mvp_bonus: number
  defender_weight: number
  passer_weight: number
  goal_points: number
  goal_cap: number
  assist_points: number
  assist_cap: number
  worst_per_vote: number
  worst_cap: number
  ranking_min_pct: number
}

// --- Ranking ---

export type RankingPeriod = 'month' | 'season' | 'all'

export interface RankingTitles {
  top_scorer: number // MVP
  best_defender: number
  best_passer: number
  worst_player: number
  best_goal: number
  goal_leader: number // artilheiro
}

export interface RankingPlayer {
  position?: number // ausente em below_min
  user_id: string
  name: string
  avatar_color: string
  avatar_url?: string
  avg_score: number
  matches: number
  goals: number
  assists: number
  titles: RankingTitles
}

/** `GET /rankings`. */
export interface Ranking {
  period: RankingPeriod
  label: string
  total_matches: number
  min_matches: number
  players: RankingPlayer[]
  below_min: RankingPlayer[]
}

// Conquistas (2026-12-03) — ver .agents/specs/design/2026-12-03-conquistas.md §5.

export interface AchievementTier {
  level: number // 1 bronze, 2 prata, 3 ouro; únicas têm só o nível 1
  label: string // 'Bronze' | 'Prata' | 'Ouro'; '' nas conquistas únicas
  threshold: number
  unlocked_at: string | null // 'YYYY-MM-DD'
  match_id: string | null
  rarity_pct: number // % dos membros ativos com este nível (inteiro)
}

export interface Achievement {
  key: string
  name: string
  emoji: string
  description: string
  unit: string
  current: number // Regular (`consistent`): média × 10 (72 = 7,2); únicas: 0 ou 1
  tiers: AchievementTier[]
  scored_matches?: number // só na Regular: partidas com nota
  min_scored_matches?: number // só na Regular: partidas com nota exigidas (5)
}

export interface UnseenAchievement {
  key: string
  level: number
  name: string
  emoji: string
  label: string
  unlocked_at: string
  backfill: boolean // veio da carga inicial do histórico
}

export interface MyAchievements {
  achievements: Achievement[]
  unseen: UnseenAchievement[] // mais recentes primeiro
  unlocked_count: number
  total_count: number
}

export interface ProfileAchievement {
  key: string
  name: string
  emoji: string
  level: number
  label: string
  unlocked_at: string
}
