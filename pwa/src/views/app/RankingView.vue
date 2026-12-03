<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api, errorMessage } from '../../api/client'
import type { Ranking, RankingPeriod, RankingPlayer, RankingTitles } from '../../api/types'
import { useAuthStore } from '../../stores/auth'
import { currentMonth, formatMonth, formatScore } from '../../lib/format'
import { scoreTextClass } from '../../lib/score'
import { categoryStyle } from '../../lib/voteCategories'
import MobileShell from '../../components/layout/MobileShell.vue'
import NavIcon from '../../components/layout/NavIcon.vue'
import Avatar from '../../components/ui/Avatar.vue'
import Card from '../../components/ui/Card.vue'
import EmptyState from '../../components/ui/EmptyState.vue'
import MemberProfileModal from '../../components/MemberProfileModal.vue'
import type { ProfilePreviewPerson } from '../../api/types'

const auth = useAuthStore()

const periods: { value: RankingPeriod; label: string }[] = [
  { value: 'month', label: 'Mês' },
  { value: 'season', label: 'Temporada' },
  { value: 'all', label: 'Geral' },
]

const period = ref<RankingPeriod>('month')
const month = ref(currentMonth())
const year = ref(new Date().getFullYear())
const ranking = ref<Ranking | null>(null)
const loading = ref(false)
const error = ref('')
const showBelow = ref(false)
const profilePerson = ref<ProfilePreviewPerson | null>(null)
let request = 0

onMounted(load)
watch([period, month, year], load)

async function load() {
  const current = ++request
  const params: Record<string, string | number> = { period: period.value }
  if (period.value === 'month') params.month = month.value
  if (period.value === 'season') params.year = year.value
  loading.value = true
  error.value = ''
  try {
    const { data } = await api.get<Ranking>('/rankings', { params })
    if (current === request) ranking.value = data
  } catch (e) {
    if (current === request) error.value = errorMessage(e)
  } finally {
    if (current === request) loading.value = false
  }
}

// Rótulo local da navegação; o oficial vem da API ('dezembro de 2026').
const navLabel = computed(() => {
  if (period.value === 'month') return formatMonth(month.value).replace(' / ', ' de ')
  if (period.value === 'season') return `Temporada ${year.value}`
  return 'Desde o início'
})
const periodLabel = computed(() => {
  const label = !loading.value && ranking.value?.period === period.value ? ranking.value.label : ''
  return label ? label.charAt(0).toUpperCase() + label.slice(1) : navLabel.value
})
// Não avança para o futuro.
const canGoNext = computed(() =>
  period.value === 'month' ? month.value < currentMonth() : year.value < new Date().getFullYear(),
)

function shift(delta: number) {
  if (period.value === 'season') {
    year.value += delta
    return
  }
  const [y, m] = month.value.split('-').map(Number)
  const d = new Date(y, m - 1 + delta, 1)
  month.value = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

const players = computed(() => ranking.value?.players ?? [])
const belowMin = computed(() => ranking.value?.below_min ?? [])

// Títulos do período, só os não zerados.
const TITLE_DEFS: { key: keyof RankingTitles; label: string; emoji: string; cls: string }[] = [
  { key: 'top_scorer', label: 'MVP', emoji: '🏆', cls: chipClass('top_scorer') },
  { key: 'goal_leader', label: 'Artilheiro', emoji: '⚽', cls: 'bg-surface2 text-ink' },
  { key: 'best_defender', label: 'Defensor', emoji: '🛡️', cls: chipClass('best_defender') },
  { key: 'best_passer', label: 'Passes', emoji: '🎯', cls: chipClass('best_passer') },
  { key: 'best_goal', label: 'Melhor gol', emoji: '🥅', cls: 'bg-surface2 text-ink' },
  { key: 'worst_player', label: 'Perna de pau', emoji: '🥴', cls: chipClass('worst_player') },
]

function chipClass(key: string): string {
  const style = categoryStyle(key)
  return `${style.soft} ${style.text}`
}

function titles(player: RankingPlayer) {
  return TITLE_DEFS.filter((t) => (player.titles?.[t.key] ?? 0) > 0)
}

function summary(player: RankingPlayer): string {
  const matches = player.matches === 1 ? '1 partida' : `${player.matches} partidas`
  return `${matches} · ${player.goals} ${player.goals === 1 ? 'gol' : 'gols'} · ${player.assists} assist.`
}

const isMe = (player: RankingPlayer) => player.user_id === auth.user?.id

function openProfile(player: RankingPlayer) {
  profilePerson.value = { user_id: player.user_id, name: player.name, avatar_color: player.avatar_color, avatar_url: player.avatar_url, kind: 'member' }
}
</script>

<template>
  <MobileShell>
    <template #header>
      <div class="text-[22px] font-bold">Ranking</div>
      <div class="text-[13.5px] text-white/65">Média das notas por período</div>
    </template>

    <div class="flex flex-col gap-3 px-4 pt-3.5 lg:mx-auto lg:max-w-3xl lg:px-0 lg:pt-0">
      <!-- Cabeçalho desktop -->
      <div class="hidden lg:block">
        <div class="text-2xl font-extrabold">Ranking</div>
        <div class="mt-1 text-[14px] text-ink2">Média das notas por período · só membros, só partidas encerradas</div>
      </div>

      <!-- Período -->
      <div class="flex rounded-xl border border-border bg-surface p-1" role="group" aria-label="Período">
        <button
          v-for="item in periods"
          :key="item.value"
          type="button"
          class="flex-1 rounded-[9px] py-2 text-[13px]"
          :class="period === item.value ? 'bg-ink font-semibold text-canvas' : 'font-medium text-ink2'"
          :aria-pressed="period === item.value"
          @click="period = item.value"
        >
          {{ item.label }}
        </button>
      </div>

      <div v-if="period !== 'all'" class="flex items-center justify-between">
        <button
          type="button"
          class="flex h-9 w-9 items-center justify-center rounded-[10px] border border-border bg-surface text-ink2"
          :aria-label="period === 'month' ? 'Mês anterior' : 'Temporada anterior'"
          @click="shift(-1)"
        >
          <NavIcon name="back" :size="16" :stroke-width="2" />
        </button>
        <span class="text-[15px] font-bold" data-test="period-label">{{ periodLabel }}</span>
        <button
          type="button"
          class="flex h-9 w-9 items-center justify-center rounded-[10px] border border-border bg-surface text-ink2 disabled:opacity-40"
          :aria-label="period === 'month' ? 'Próximo mês' : 'Próxima temporada'"
          :disabled="!canGoNext"
          @click="shift(1)"
        >
          <NavIcon name="back" :size="16" :stroke-width="2" class="rotate-180" />
        </button>
      </div>

      <p v-if="error" role="alert" class="rounded-xl bg-dangerBg px-4 py-3 text-[13px] font-medium text-danger">{{ error }}</p>

      <template v-if="ranking">
        <div class="text-center">
          <div v-if="period === 'all'" class="text-[15px] font-bold">{{ periodLabel }}</div>
          <div class="text-[12px] text-ink3" data-test="min-matches">
            Mínimo de {{ ranking.min_matches }} {{ ranking.min_matches === 1 ? 'partida' : 'partidas' }}
            para entrar · {{ ranking.total_matches }} {{ ranking.total_matches === 1 ? 'partida' : 'partidas' }} com nota no período
          </div>
        </div>

        <!-- Classificação -->
        <Card v-if="players.length" class="px-2 py-1.5 transition-opacity lg:px-3" :class="loading ? 'opacity-60' : ''" data-test="ranking-list">
          <button
            v-for="(player, i) in players"
            :key="player.user_id"
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-2 py-2.5 text-left hover:bg-surface2 focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand"
            :class="[isMe(player) ? 'bg-brandSoft hover:bg-brandSoft' : '', i < players.length - 1 && !isMe(player) ? 'border-b border-border' : '']"
            :aria-current="isMe(player) ? 'true' : undefined"
            :aria-label="`${player.position ?? i + 1}º ${player.name}, média ${formatScore(player.avg_score)}`"
            :data-test="isMe(player) ? 'ranking-me' : undefined"
            @click="openProfile(player)"
          >
            <span
              class="w-6 shrink-0 text-center font-condensed text-[19px] font-bold"
              :class="player.position === 1 ? 'text-brand' : 'text-ink3'"
            >
              <template v-if="player.position === 1"><NavIcon name="trophy" :size="16" class="inline" aria-hidden="true" /></template>
              <template v-else>{{ player.position ?? i + 1 }}</template>
            </span>
            <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="sm" />
            <div class="min-w-0 flex-1">
              <div class="truncate text-[14px]" :class="isMe(player) ? 'font-bold' : 'font-semibold'">
                {{ player.name }}<span v-if="isMe(player)" class="text-[11.5px] font-semibold text-brand"> · você</span>
              </div>
              <div class="text-[11.5px] text-ink2">{{ summary(player) }}</div>
              <div v-if="titles(player).length" class="mt-1 flex flex-wrap gap-1">
                <span
                  v-for="title in titles(player)"
                  :key="title.key"
                  class="inline-flex items-center gap-1 rounded-[7px] px-1.5 py-px text-[10.5px] font-semibold"
                  :class="title.cls"
                >
                  <span aria-hidden="true">{{ title.emoji }}</span> {{ title.label }} {{ player.titles[title.key] }}
                </span>
              </div>
            </div>
            <span class="font-condensed text-[28px] font-bold leading-none" :class="scoreTextClass(player.avg_score)">
              {{ formatScore(player.avg_score) }}
            </span>
          </button>
        </Card>

        <Card v-else-if="belowMin.length === 0">
          <EmptyState>
            {{ ranking.total_matches === 0 ? 'Nenhuma partida com nota nesse período.' : 'Ninguém atingiu o mínimo de partidas ainda.' }}
          </EmptyState>
        </Card>
        <p v-else class="text-center text-[13px] text-ink3">Ninguém atingiu o mínimo de partidas ainda.</p>

        <!-- Abaixo do mínimo -->
        <Card v-if="belowMin.length" class="px-4 py-1">
          <button
            type="button"
            class="flex w-full items-center justify-between py-3 text-left"
            :aria-expanded="showBelow"
            aria-controls="ranking-below-min"
            @click="showBelow = !showBelow"
          >
            <span class="text-[13px] font-semibold text-ink2">Abaixo do mínimo de partidas · {{ belowMin.length }}</span>
            <NavIcon name="back" :size="14" :stroke-width="2" class="text-ink3 transition-transform" :class="showBelow ? 'rotate-90' : '-rotate-90'" />
          </button>
          <div v-if="showBelow" id="ranking-below-min" class="pb-2" data-test="below-min">
            <div
              v-for="player in belowMin"
              :key="player.user_id"
              class="flex items-center gap-2.5 rounded-xl px-1 py-2"
              :class="isMe(player) ? 'bg-brandSoft px-2' : ''"
            >
              <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="xs" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-[13px]" :class="isMe(player) ? 'font-bold' : 'font-medium'">
                  {{ player.name }}<span v-if="isMe(player)" class="text-[11px] font-semibold text-brand"> · você</span>
                </div>
                <div class="text-[11px] text-ink3">{{ summary(player) }}</div>
              </div>
              <span class="font-condensed text-[20px] font-bold leading-none" :class="scoreTextClass(player.avg_score)">
                {{ formatScore(player.avg_score) }}
              </span>
            </div>
          </div>
        </Card>
      </template>
      <div v-else-if="loading" class="py-10 text-center text-sm text-ink3">Carregando…</div>
    </div>
    <MemberProfileModal :person="profilePerson" @close="profilePerson = null" />
  </MobileShell>
</template>
