<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { errorMessage } from '../../api/client'
import { fetchMyAchievements } from '../../api/achievements'
import type { Achievement, MyAchievements } from '../../api/types'
import {
  formatRarity,
  formatUnlockedAt,
  hasProgress,
  isSingle,
  isUnlocked,
  nextLockedTier,
  progressPct,
  progressText,
  tierClass,
  unlockedTierCount,
} from '../../lib/achievements'
import MobileShell from '../../components/layout/MobileShell.vue'
import NavIcon from '../../components/layout/NavIcon.vue'
import BaseButton from '../../components/ui/BaseButton.vue'
import Card from '../../components/ui/Card.vue'
import EmptyState from '../../components/ui/EmptyState.vue'

const data = ref<MyAchievements | null>(null)
const loading = ref(false)
const error = ref('')

onMounted(load)

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await fetchMyAchievements()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    loading.value = false
  }
}

const achievements = computed(() => data.value?.achievements ?? [])
const overallPct = computed(() => {
  const total = data.value?.total_count ?? 0
  return total > 0 ? Math.round(((data.value?.unlocked_count ?? 0) / total) * 100) : 0
})
// Desbloqueios ainda não vistos ganham o selo "Nova".
const unseen = computed(() => new Set((data.value?.unseen ?? []).map((u) => `${u.key}:${u.level}`)))
const isNew = (a: Achievement, level: number) => unseen.value.has(`${a.key}:${level}`)
</script>

<template>
  <MobileShell>
    <template #header>
      <div class="text-[22px] font-bold">Minhas conquistas</div>
      <div class="text-[13.5px] text-white/65">
        <template v-if="data">{{ data.unlocked_count }} de {{ data.total_count }} conquistas</template>
        <template v-else>Presença, títulos, gols e notas</template>
      </div>
    </template>

    <div class="flex flex-col gap-3 px-4 pb-6 pt-3.5 lg:px-0 lg:pt-0">
      <!-- Cabeçalho desktop -->
      <div class="hidden lg:block">
        <div class="text-2xl font-extrabold">Minhas conquistas</div>
        <div class="mt-1 text-[14px] text-ink2">Presença, títulos da votação, gols e notas · as partidas já jogadas contam</div>
      </div>

      <div v-if="error" role="alert" class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-dangerBg px-4 py-3 text-[13px] font-medium text-danger">
        <span class="min-w-0">{{ error }}</span>
        <BaseButton size="sm" variant="outline" :loading="loading" @click="load">Tentar de novo</BaseButton>
      </div>

      <template v-if="data">
        <!-- Resumo -->
        <Card class="flex items-center gap-4 p-4" data-test="achievements-count">
          <span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-brandSoft text-brand">
            <NavIcon name="trophy" :size="22" />
          </span>
          <div class="min-w-0 flex-1">
            <div class="text-[15px] font-bold">
              <span class="font-condensed text-[24px] leading-none">{{ data.unlocked_count }}</span>
              de {{ data.total_count }} conquistas
            </div>
            <div
              class="mt-1.5 h-2 overflow-hidden rounded-full bg-surface2"
              role="progressbar"
              :aria-valuenow="data.unlocked_count"
              aria-valuemin="0"
              :aria-valuemax="data.total_count"
              aria-label="Conquistas desbloqueadas"
            >
              <div class="h-full rounded-full bg-brand" :style="{ width: `${overallPct}%` }" />
            </div>
          </div>
        </Card>

        <Card v-if="achievements.length === 0">
          <EmptyState>Nenhuma conquista disponível ainda.</EmptyState>
        </Card>

        <div v-else class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3" data-test="achievements-grid">
          <Card
            v-for="a in achievements"
            :key="a.key"
            class="flex min-w-0 flex-col p-4"
           
            :data-test="`achievement-${a.key}`"
            :data-unlocked="unlockedTierCount(a) > 0 ? 'true' : 'false'"
          >
            <div class="flex items-start gap-3">
              <span
                class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl text-[24px]"
                :class="unlockedTierCount(a) ? 'bg-brandSoft' : 'bg-surface2 opacity-50 grayscale'"
                aria-hidden="true"
              >{{ a.emoji }}</span>
              <div class="min-w-0 flex-1">
                <div class="break-words text-[15px] font-bold leading-tight" :class="unlockedTierCount(a) ? 'text-ink' : 'text-ink2'">{{ a.name }}</div>
                <div class="mt-0.5 text-[12.5px] leading-snug text-ink2">{{ a.description }}</div>
              </div>
            </div>

            <!-- Conquista única -->
            <div v-if="isSingle(a)" class="mt-3 flex flex-wrap items-center justify-between gap-x-2 gap-y-1">
              <span
                v-if="isUnlocked(a.tiers[0])"
                class="inline-flex items-center gap-1 rounded-full bg-brandSoft px-2.5 py-[3px] text-[12px] font-semibold text-brand"
                data-test="single-status"
              >
                <NavIcon name="check" :size="12" :stroke-width="2.4" aria-hidden="true" />
                Desbloqueada em {{ formatUnlockedAt(a.tiers[0].unlocked_at!) }}
                <span v-if="isNew(a, a.tiers[0].level)" class="ml-1 rounded-full bg-brand px-1.5 text-[10px] font-bold uppercase text-brandInk">Nova</span>
              </span>
              <span v-else class="inline-flex items-center gap-1 rounded-full bg-surface2 px-2.5 py-[3px] text-[12px] font-semibold text-ink3" data-test="single-status">
                Bloqueada
              </span>
              <span class="text-[11.5px] text-ink3">{{ formatRarity(a.tiers[0].rarity_pct) }}</span>
            </div>

            <!-- Níveis bronze, prata, ouro -->
            <ul v-else class="mt-3 grid grid-cols-3 gap-1.5" aria-label="Níveis">
              <li
                v-for="tier in a.tiers"
                :key="tier.level"
                class="flex min-w-0 flex-col items-center rounded-[10px] px-1 py-1.5 text-center"
                :class="isUnlocked(tier) ? tierClass(tier.level) : 'border border-dashed border-border bg-surface2 text-ink3'"
                :data-test="`tier-${a.key}-${tier.level}`"
                :aria-label="isUnlocked(tier)
                  ? `${tier.label}: desbloqueado em ${formatUnlockedAt(tier.unlocked_at!)}, ${formatRarity(tier.rarity_pct)}`
                  : `${tier.label}: bloqueado, meta ${tier.threshold}, ${formatRarity(tier.rarity_pct)}`"
              >
                <span class="inline-flex items-center gap-0.5 text-[12px] font-bold">
                  <NavIcon v-if="isUnlocked(tier)" name="check" :size="11" :stroke-width="2.6" aria-hidden="true" />
                  {{ tier.label }}
                </span>
                <span class="text-[11px] font-semibold" :class="isUnlocked(tier) ? '' : 'font-condensed text-[13px]'">
                  <template v-if="isUnlocked(tier)">{{ formatUnlockedAt(tier.unlocked_at!) }}</template>
                  <template v-else>Meta {{ tier.threshold }}</template>
                </span>
                <span class="text-[10.5px] opacity-80">{{ formatRarity(tier.rarity_pct) }}</span>
                <span v-if="isNew(a, tier.level)" class="mt-0.5 rounded-full bg-brand px-1.5 text-[9.5px] font-bold uppercase text-brandInk">Nova</span>
              </li>
            </ul>

            <!-- Progresso até o próximo nível -->
            <template v-if="hasProgress(a)">
              <div v-if="nextLockedTier(a)" class="mt-3" data-test="progress">
                <div class="flex items-baseline justify-between gap-2 text-[12px]">
                  <span class="min-w-0 truncate text-ink2">
                    <template v-if="!isSingle(a)">Rumo ao {{ nextLockedTier(a)!.label }} · </template>{{ a.unit }}
                  </span>
                  <span class="shrink-0 font-semibold text-ink">{{ progressText(a, nextLockedTier(a)!) }}</span>
                </div>
                <div
                  class="mt-1 h-1.5 overflow-hidden rounded-full bg-surface2"
                  role="progressbar"
                  :aria-valuenow="progressPct(a, nextLockedTier(a)!)"
                  aria-valuemin="0"
                  aria-valuemax="100"
                  :aria-label="`Progresso: ${progressText(a, nextLockedTier(a)!)}`"
                >
                  <div class="h-full rounded-full bg-brand" :style="{ width: `${progressPct(a, nextLockedTier(a)!)}%` }" />
                </div>
              </div>
              <p v-else-if="!isSingle(a)" class="mt-3 text-[12px] font-semibold text-brand" data-test="complete">Todos os níveis conquistados!</p>
            </template>
          </Card>
        </div>
      </template>
      <div v-else-if="loading" role="status" class="py-10 text-center text-sm text-ink3">Carregando…</div>
    </div>
  </MobileShell>
</template>
