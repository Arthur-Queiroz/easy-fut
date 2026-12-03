<script setup lang="ts">
import { computed } from 'vue'
import type { UserStats } from '../api/types'
import { formatScore } from '../lib/format'
import { scoreTextClass } from '../lib/score'

// Média de nota em destaque + grade com os contadores do jogador. Usado na
// Home ("Sua temporada"), no Perfil e no perfil de outro membro (modal, com
// `awards` para mostrar também defensor e passes).
const props = defineProps<{ stats: UserStats | null | undefined; awards?: boolean }>()

const avg = computed(() => props.stats?.avg_score ?? null)

const tiles = computed(() => {
  const s = props.stats
  const list = [
    { key: 'matches', label: 'PARTIDAS', value: s?.matches_played ?? 0, cls: '' },
    { key: 'goals', label: 'GOLS', value: s?.goals ?? 0, cls: '' },
    { key: 'assists', label: 'ASSIST.', value: s?.assists ?? 0, cls: '' },
    // mvp_count é novo; top_scorer_count é o mesmo número (compatibilidade).
    { key: 'mvp', label: 'MVP', value: s?.mvp_count ?? s?.top_scorer_count ?? 0, cls: 'text-brand' },
    { key: 'goal_leader', label: 'ARTILHEIRO', value: s?.goal_leader_count ?? 0, cls: 'text-brand' },
    { key: 'worst', label: 'PERNA DE PAU', value: s?.worst_count ?? 0, cls: 'text-warn' },
  ]
  if (props.awards) {
    list.push(
      { key: 'defender', label: 'DEFENSOR', value: s?.best_defender_count ?? 0, cls: 'text-info' },
      { key: 'passer', label: 'PASSES', value: s?.best_passer_count ?? 0, cls: 'text-info' },
    )
  }
  return list
})
</script>

<template>
  <div>
    <div class="flex items-center justify-between rounded-xl bg-surface2 px-3.5 py-2.5" data-test="avg-score">
      <span class="text-[12px] font-semibold tracking-[.04em] text-ink2">MÉDIA DE NOTA</span>
      <span class="font-condensed text-[30px] font-bold leading-none" :class="scoreTextClass(avg)">{{ formatScore(avg) }}</span>
    </div>
    <div class="mt-3 grid gap-x-3 gap-y-3.5 text-center" :class="awards ? 'grid-cols-4' : 'grid-cols-3'">
      <div v-for="tile in tiles" :key="tile.key" :data-test="`stat-${tile.key}`">
        <div class="font-condensed text-[28px] font-bold leading-none" :class="tile.cls">{{ tile.value }}</div>
        <div class="mt-1 text-[10px] font-medium tracking-[.04em] text-ink3">{{ tile.label }}</div>
      </div>
    </div>
  </div>
</template>
