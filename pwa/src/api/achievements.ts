// Conquistas do usuário logado: `GET /me/achievements` e `POST /me/achievements/seen`.
import { api } from './client'
import type { MyAchievements } from './types'

export async function fetchMyAchievements(): Promise<MyAchievements> {
  const { data } = await api.get<MyAchievements>('/me/achievements')
  return data
}

/** Marca todos os desbloqueios do usuário como vistos. */
export async function markAchievementsSeen(): Promise<void> {
  await api.post('/me/achievements/seen')
}
