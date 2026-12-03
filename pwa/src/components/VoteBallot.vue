<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { VoteCategory } from '../api/types'
import { categoryStyle, VOTE_CATEGORY_SHORT } from '../lib/voteCategories'
import { candidatesFor, categoryHint, type Ballot, type BallotCategory } from '../lib/voteDraft'
import NavIcon from './layout/NavIcon.vue'
import Avatar from './ui/Avatar.vue'
import Badge from './ui/Badge.vue'

// Cédula da votação, uma categoria por vez (abas que rolam no celular).
// Só exibe: quem usa guarda o rascunho e trata o "toggle" (limites, envio).
export interface BallotCandidate {
  user_id: string
  name: string
  avatar_color: string
  avatar_url?: string
  kind?: string
}

const props = defineProps<{
  categories: BallotCategory[]
  participants: BallotCandidate[]
  marks: Ballot
  voterId?: string
  disabled?: boolean
}>()

const emit = defineEmits<{ toggle: [category: VoteCategory, candidateId: string] }>()

const active = ref<VoteCategory | null>(props.categories[0]?.key ?? null)
watch(
  () => props.categories.map((c) => c.key).join(','),
  () => {
    if (!props.categories.some((c) => c.key === active.value)) active.value = props.categories[0]?.key ?? null
  },
)

const current = computed(() => props.categories.find((c) => c.key === active.value) ?? props.categories[0] ?? null)
const currentIndex = computed(() => props.categories.findIndex((c) => c.key === current.value?.key))
const picks = (key: VoteCategory) => props.marks[key] ?? []
const candidates = computed(() => (current.value ? candidatesFor(props.participants, current.value, props.voterId) : []))
const nextCategory = computed(() => props.categories[currentIndex.value + 1] ?? null)
const style = computed(() => categoryStyle(current.value?.key ?? ''))

const required = computed(() => props.categories.filter((c) => c.min_votes > 0))
const requiredDone = computed(() => required.value.filter((c) => picks(c.key).length >= c.min_votes).length)
const progress = computed(() => (required.value.length ? Math.round((requiredDone.value / required.value.length) * 100) : 100))

function done(c: BallotCategory): boolean {
  return c.min_votes > 0 ? picks(c.key).length >= c.min_votes : picks(c.key).length > 0
}

function go(delta: number) {
  const next = props.categories[currentIndex.value + delta]
  if (next) active.value = next.key
}

function displayName(p: BallotCandidate): string {
  return p.user_id === props.voterId ? 'Você' : p.name
}
</script>

<template>
  <div v-if="current" class="flex min-w-0 flex-col gap-3">
    <!-- Progresso -->
    <div>
      <div class="flex items-center justify-between text-[12px] font-semibold">
        <span class="text-ink2">Categorias obrigatórias</span>
        <span :class="requiredDone === required.length ? 'text-brand' : 'text-ink3'" data-test="ballot-progress">
          {{ requiredDone }} de {{ required.length }}
        </span>
      </div>
      <div class="mt-1.5 h-[6px] overflow-hidden rounded-full bg-surface2">
        <div class="h-full rounded-full bg-brand transition-all" :style="{ width: `${progress}%` }" />
      </div>
    </div>

    <!-- Abas das categorias -->
    <div role="tablist" aria-label="Categorias da votação" class="-mx-1 flex gap-1.5 overflow-x-auto px-1 pb-1">
      <button
        v-for="c in categories"
        :id="`ballot-tab-${c.key}`"
        :key="c.key"
        type="button"
        role="tab"
        :aria-selected="c.key === current.key"
        :aria-controls="`ballot-panel-${c.key}`"
        :data-test="`tab-${c.key}`"
        class="inline-flex shrink-0 items-center gap-1.5 rounded-full border px-3 py-[6px] text-[12.5px] font-semibold transition-colors"
        :class="c.key === current.key
          ? [categoryStyle(c.key).border, categoryStyle(c.key).soft, categoryStyle(c.key).text]
          : 'border-border bg-surface text-ink2 hover:bg-surface2'"
        @click="active = c.key"
      >
        <span aria-hidden="true">{{ categoryStyle(c.key).emoji }}</span>
        {{ VOTE_CATEGORY_SHORT[c.key] ?? c.label }}
        <NavIcon v-if="done(c)" name="check" :size="11" :stroke-width="3" aria-label="feito" />
        <span v-else-if="c.min_votes > 0" class="text-danger" aria-label="obrigatória">*</span>
      </button>
    </div>

    <!-- Categoria ativa -->
    <div
      :id="`ballot-panel-${current.key}`"
      role="tabpanel"
      :aria-labelledby="`ballot-tab-${current.key}`"
      :data-test="`cat-${current.key}`"
    >
      <div class="mb-1 flex items-center justify-between gap-2">
        <span class="inline-flex items-center gap-[7px] text-[14px] font-bold">
          <span class="inline-flex h-7 w-7 items-center justify-center rounded-[9px] text-[15px]" :class="[style.soft, style.text]">
            <NavIcon v-if="style.icon" :name="style.icon" :size="15" />
            <template v-else>{{ style.emoji }}</template>
          </span>
          {{ current.label }}
        </span>
        <span class="shrink-0 font-condensed text-[15px] font-bold" :class="picks(current.key).length ? style.text : 'text-ink3'">
          {{ picks(current.key).length }}/{{ current.max_votes }}
        </span>
      </div>
      <p class="mb-2.5 text-[12px] text-ink3" data-test="ballot-hint">{{ categoryHint(current) }}</p>

      <div class="flex flex-col gap-2">
        <button
          v-for="player in candidates"
          :key="player.user_id"
          type="button"
          :disabled="disabled"
          :aria-pressed="picks(current.key).includes(player.user_id)"
          class="flex items-center gap-2.5 rounded-xl px-3 py-[9px] text-left disabled:opacity-60"
          :class="picks(current.key).includes(player.user_id) ? ['border-2', style.border, style.soft] : 'border border-border'"
          @click="emit('toggle', current.key, player.user_id)"
        >
          <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="sm" />
          <span class="min-w-0 flex-1 truncate text-sm" :class="picks(current.key).includes(player.user_id) ? 'font-semibold' : 'font-medium'">
            {{ displayName(player) }}
          </span>
          <Badge v-if="player.kind === 'guest'" tone="info">Avulso</Badge>
          <span
            v-if="picks(current.key).includes(player.user_id)"
            class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full"
            :class="style.solid"
          >
            <NavIcon name="check" :size="11" :stroke-width="3" class="text-white" />
          </span>
          <span v-else class="h-5 w-5 shrink-0 rounded-full border-2 border-border" />
        </button>
        <p v-if="candidates.length === 0" class="text-sm text-ink3">Nenhum jogador para votar nesta categoria.</p>
      </div>

      <div class="mt-3 flex items-center justify-between gap-2">
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-lg px-2 py-1.5 text-[12.5px] font-semibold text-ink2 disabled:invisible"
          :disabled="currentIndex <= 0"
          @click="go(-1)"
        >
          <NavIcon name="back" :size="13" :stroke-width="2.2" />
          Anterior
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-lg px-2 py-1.5 text-[12.5px] font-semibold text-brand disabled:invisible"
          :disabled="!nextCategory"
          @click="go(1)"
        >
          Próxima<template v-if="nextCategory">: {{ VOTE_CATEGORY_SHORT[nextCategory.key] ?? nextCategory.label }}</template>
          <NavIcon name="back" :size="13" :stroke-width="2.2" class="rotate-180" />
        </button>
      </div>
    </div>
  </div>
</template>
