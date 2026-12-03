<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api, errorMessage } from '../api/client'
import type { MatchScores, PlayerScore } from '../api/types'
import { useVoteCategories } from '../api/voteCategories'
import { useAuthStore } from '../stores/auth'
import { formatPercent, formatPoints, formatRawScore, formatScore } from '../lib/format'
import { scoreTextClass } from '../lib/score'
import { categoryStyle } from '../lib/voteCategories'
import NavIcon from './layout/NavIcon.vue'
import Avatar from './ui/Avatar.vue'
import Badge from './ui/Badge.vue'
import Card from './ui/Card.vue'

// Card "Notas" da partida encerrada: lista ordenada e, ao tocar num jogador,
// o detalhamento (base, votos por categoria, bônus MVP, gols, assistências).
const props = defineProps<{
  matchId: string
  reloadKey?: number // incrementado pelo pai quando os gols mudam
}>()

const auth = useAuthStore()
const categories = useVoteCategories()

const data = ref<MatchScores | null>(null)
const expanded = ref<string | null>(null)
const error = ref('')
const recomputing = ref(false)

onMounted(load)
watch(() => props.matchId, () => {
  expanded.value = null
  data.value = null
  load()
})
watch(() => props.reloadKey, load)

async function load() {
  error.value = ''
  try {
    const { data: body } = await api.get<MatchScores>(`/matches/${props.matchId}/scores`)
    data.value = body
  } catch (e) {
    error.value = errorMessage(e)
  }
}

// "not_finished" esconde o card; "legacy" mostra só o aviso.
const visible = computed(() => !!data.value && (data.value.available === true || data.value.reason === 'legacy'))
const scores = computed(() => (Array.isArray(data.value?.scores) ? data.value!.scores : []))
const scoredCategories = computed(() => categories.value.filter((c) => c.scored))

function toggle(userId: string) {
  expanded.value = expanded.value === userId ? null : userId
}

function votesLabel(votes: number, voters: number): string {
  return `${votes} de ${voters} ${voters === 1 ? 'votante' : 'votantes'}`
}

function categoryRows(player: PlayerScore) {
  return scoredCategories.value
    .map((c) => ({ key: c.key, label: c.label, item: player.breakdown?.categories?.[c.key] }))
    .filter((row) => row.item)
}

const pointsClass = (points: number) => (points < 0 ? 'text-warn' : points > 0 ? 'text-brand' : 'text-ink3')

async function recompute() {
  error.value = ''
  recomputing.value = true
  try {
    await api.post(`/admin/matches/${props.matchId}/recompute-scores`)
    await load()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    recomputing.value = false
  }
}
</script>

<template>
  <Card v-if="visible && data" class="p-4" data-test="match-scores">
    <div class="mb-[11px] flex flex-wrap items-center justify-between gap-2">
      <span class="inline-flex items-center gap-[7px] text-[13px] font-bold">
        <span class="inline-flex h-7 w-7 items-center justify-center rounded-[9px] bg-brandSoft text-brand">
          <NavIcon name="trophy" :size="15" />
        </span>
        Notas
      </span>
      <div class="flex items-center gap-2.5">
        <Badge v-if="data.available && data.provisional" tone="warn">Provisório</Badge>
        <button
          v-if="auth.isAdmin && data.available"
          type="button"
          class="inline-flex items-center gap-1 rounded-lg px-1.5 py-1 text-[12px] font-semibold text-ink2 hover:text-brand disabled:opacity-50"
          :disabled="recomputing"
          @click="recompute"
        >
          <NavIcon name="redo" :size="13" :stroke-width="2" />
          {{ recomputing ? 'Recalculando…' : 'Recalcular notas' }}
        </button>
      </div>
    </div>

    <p v-if="error" role="alert" class="mb-2.5 rounded-xl bg-dangerBg px-3 py-2 text-[12.5px] font-medium text-danger">{{ error }}</p>

    <p v-if="!data.available" class="text-sm text-ink3">
      Esta partida é anterior ao sistema de notas, então não tem nota.
    </p>

    <template v-else>
      <p v-if="data.provisional" class="mb-2.5 text-[12px] text-ink3">
        Os gols ainda não foram confirmados pelo admin: as notas podem mudar.
      </p>
      <div class="flex flex-col lg:grid lg:grid-cols-2 lg:gap-x-6">
        <div v-for="(player, i) in scores" :key="player.user_id" class="border-b border-border">
          <button
            type="button"
            class="flex w-full items-center gap-2.5 py-2 text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand"
            :aria-expanded="expanded === player.user_id"
            :aria-controls="`score-breakdown-${player.user_id}`"
            @click="toggle(player.user_id)"
          >
            <span class="w-5 shrink-0 text-center font-condensed text-[15px] font-bold text-ink3">{{ i + 1 }}</span>
            <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="sm" />
            <span class="min-w-0 flex-1 truncate text-sm" :class="player.user_id === auth.user?.id ? 'font-bold' : 'font-medium'">
              {{ player.name }}<span v-if="player.user_id === auth.user?.id" class="text-[11.5px] font-semibold text-brand"> · você</span>
            </span>
            <span class="font-condensed text-[26px] font-bold leading-none" :class="scoreTextClass(player.score)">
              {{ formatScore(player.score) }}
            </span>
            <NavIcon
              name="back"
              :size="13"
              :stroke-width="2.2"
              class="shrink-0 text-ink3 transition-transform"
              :class="expanded === player.user_id ? 'rotate-90' : '-rotate-90'"
            />
          </button>

          <!-- Detalhamento -->
          <div
            v-if="expanded === player.user_id && player.breakdown"
            :id="`score-breakdown-${player.user_id}`"
            class="mb-2.5 rounded-xl bg-surface2 px-3 py-2.5 text-[12.5px]"
            data-test="score-breakdown"
          >
            <div class="flex justify-between py-[3px]">
              <span class="text-ink2">Base</span>
              <span class="font-semibold">{{ formatScore(player.breakdown.base) }}</span>
            </div>
            <div v-for="row in categoryRows(player)" :key="row.key" class="flex items-center justify-between gap-2 py-[3px]">
              <span class="min-w-0 text-ink2">
                {{ categoryStyle(row.key).emoji }} {{ row.label }}
                <span class="text-ink3">
                  · {{ votesLabel(row.item!.votes, row.item!.voters) }}<template v-if="row.key !== 'worst_player' && row.item!.voters"> ({{ formatPercent(row.item!.share) }})</template>
                </span>
                <span v-if="row.key === 'worst_player' && player.breakdown.worst_capped" class="text-warn"> (teto)</span>
              </span>
              <span class="shrink-0 font-semibold" :class="pointsClass(row.item!.points)">{{ formatPoints(row.item!.points) }}</span>
            </div>
            <div class="flex justify-between py-[3px]">
              <span class="text-ink2">🏆 Bônus de mais votado MVP</span>
              <span class="font-semibold" :class="pointsClass(player.breakdown.mvp_bonus)">{{ formatPoints(player.breakdown.mvp_bonus) }}</span>
            </div>
            <div class="flex justify-between py-[3px]">
              <span class="text-ink2">
                ⚽ Gols <span class="text-ink3">· {{ player.breakdown.goals.count }}</span>
                <span v-if="player.breakdown.goals.capped" class="text-ink3"> (teto)</span>
              </span>
              <span class="font-semibold" :class="pointsClass(player.breakdown.goals.points)">{{ formatPoints(player.breakdown.goals.points) }}</span>
            </div>
            <div class="flex justify-between py-[3px]">
              <span class="text-ink2">
                👟 Assistências <span class="text-ink3">· {{ player.breakdown.assists.count }}</span>
                <span v-if="player.breakdown.assists.capped" class="text-ink3"> (teto)</span>
              </span>
              <span class="font-semibold" :class="pointsClass(player.breakdown.assists.points)">{{ formatPoints(player.breakdown.assists.points) }}</span>
            </div>
            <div class="mt-1 flex justify-between border-t border-border pt-1.5">
              <span class="text-ink3">Soma {{ formatRawScore(player.breakdown.raw) }} → nota (0 a 10)</span>
              <span class="font-bold" :class="scoreTextClass(player.score)">{{ formatScore(player.score) }}</span>
            </div>
          </div>
        </div>
      </div>
      <p v-if="scores.length === 0" class="text-sm text-ink3">Nenhuma nota calculada para esta partida.</p>
    </template>
  </Card>
</template>
