<script setup lang="ts">
import { computed, ref } from 'vue'
import type { ConfirmationEntry, Goal, GoalInput, Team } from '../api/types'
import { safeColor } from '../lib/security'
import NavIcon from './layout/NavIcon.vue'
import Avatar from './ui/Avatar.vue'
import BaseButton from './ui/BaseButton.vue'

// Painel (admin) para lançar ou editar um gol em 2 passos: 1) quem fez,
// agrupado por time; 2) assistência do mesmo time (padrão "Sem
// assistência") e trecho do replay opcional.
const props = defineProps<{
  participants: ConfirmationEntry[]
  teams: Team[]
  goal?: Goal | null
  saving?: boolean
}>()

const emit = defineEmits<{ save: [input: GoalInput]; cancel: [] }>()

const scorerId = ref(props.goal?.scorer_id ?? '')
const assistId = ref<string | null>(props.goal?.assist_id ?? null)
const replayRef = ref(props.goal?.replay_ref ?? '')
const step = ref<'scorer' | 'assist'>(props.goal ? 'assist' : 'scorer')

interface Group {
  key: string
  name: string
  color: string
  players: ConfirmationEntry[]
}

// Participantes por time; quem não está em time nenhum vai num grupo à
// parte. Sem times, uma lista única.
const groups = computed<Group[]>(() => {
  if (props.teams.length === 0) return [{ key: 'all', name: '', color: '', players: props.participants }]
  const placed = new Set<string>()
  const result: Group[] = props.teams.map((team) => {
    const ids = new Set(team.members.map((m) => m.user_id))
    const players = props.participants.filter((p) => ids.has(p.user_id))
    players.forEach((p) => placed.add(p.user_id))
    return { key: team.id, name: team.team_name, color: team.team_color, players }
  })
  const rest = props.participants.filter((p) => !placed.has(p.user_id))
  if (rest.length) result.push({ key: 'none', name: 'Sem time', color: '', players: rest })
  return result.filter((g) => g.players.length > 0)
})

const scorer = computed(() => props.participants.find((p) => p.user_id === scorerId.value) ?? null)

// Assistência: só companheiros do mesmo time (ou todos, sem times), sem o autor.
const assistOptions = computed(() => {
  const team = props.teams.find((t) => t.members.some((m) => m.user_id === scorerId.value))
  const pool = team ? props.participants.filter((p) => team.members.some((m) => m.user_id === p.user_id)) : props.participants
  return pool.filter((p) => p.user_id !== scorerId.value)
})

function pickScorer(id: string) {
  scorerId.value = id
  if (assistId.value && !assistOptions.value.some((p) => p.user_id === assistId.value)) assistId.value = null
  step.value = 'assist'
}

function submit() {
  if (!scorerId.value) return
  emit('save', { scorer_id: scorerId.value, assist_id: assistId.value, replay_ref: replayRef.value.trim() })
}
</script>

<template>
  <div class="rounded-xl border border-border bg-surface2 p-3" data-test="goal-editor">
    <div class="mb-2.5 flex items-center justify-between">
      <span class="text-[13px] font-bold">{{ goal ? 'Editar gol' : 'Novo gol' }}</span>
      <span class="text-[11.5px] font-medium text-ink3">Passo {{ step === 'scorer' ? 1 : 2 }} de 2</span>
    </div>

    <!-- 1. Quem fez -->
    <template v-if="step === 'scorer'">
      <p class="mb-2 text-[12px] text-ink3">Quem fez o gol?</p>
      <div class="flex flex-col gap-3">
        <div v-for="group in groups" :key="group.key">
          <div v-if="group.name" class="mb-1.5 flex items-center gap-2">
            <span v-if="group.color" class="h-3 w-3 rounded-full" :style="{ backgroundColor: safeColor(group.color) }" />
            <span class="font-condensed text-[13px] font-bold tracking-[.06em] text-ink2">{{ group.name.toUpperCase() }}</span>
          </div>
          <div class="grid grid-cols-2 gap-1.5 sm:grid-cols-3">
            <button
              v-for="player in group.players"
              :key="player.user_id"
              type="button"
              class="flex min-w-0 items-center gap-2 rounded-xl bg-surface px-2.5 py-2 text-left"
              :class="scorerId === player.user_id ? 'border-2 border-brand' : 'border border-border'"
              @click="pickScorer(player.user_id)"
            >
              <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="xs" />
              <span class="truncate text-[13px] font-medium">{{ player.name }}</span>
            </button>
          </div>
        </div>
      </div>
      <div class="mt-3 flex justify-end">
        <button type="button" class="px-2 py-1 text-[13px] font-semibold text-ink2" @click="emit('cancel')">Cancelar</button>
      </div>
    </template>

    <!-- 2. Assistência + replay -->
    <template v-else>
      <div class="mb-3 flex items-center gap-2 rounded-xl bg-surface px-3 py-2">
        <span class="text-[15px]" aria-hidden="true">⚽</span>
        <span class="min-w-0 flex-1 truncate text-[13.5px] font-semibold">{{ scorer?.name ?? '—' }}</span>
        <button type="button" class="text-[12px] font-semibold text-brand" @click="step = 'scorer'">Trocar</button>
      </div>

      <p class="mb-2 text-[12px] text-ink3">Quem deu a assistência?</p>
      <button
        type="button"
        class="mb-1.5 flex w-full items-center gap-2 rounded-xl px-3 py-2.5 text-left text-[13.5px] font-semibold"
        :class="assistId === null ? 'border-2 border-brand bg-brandSoft text-brand' : 'border border-border bg-surface text-ink2'"
        :aria-pressed="assistId === null"
        @click="assistId = null"
      >
        <NavIcon v-if="assistId === null" name="check" :size="14" :stroke-width="3" />
        Sem assistência
      </button>
      <div class="grid grid-cols-2 gap-1.5 sm:grid-cols-3">
        <button
          v-for="player in assistOptions"
          :key="player.user_id"
          type="button"
          class="flex min-w-0 items-center gap-2 rounded-xl bg-surface px-2.5 py-2 text-left"
          :class="assistId === player.user_id ? 'border-2 border-brand' : 'border border-border'"
          :aria-pressed="assistId === player.user_id"
          @click="assistId = player.user_id"
        >
          <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="xs" />
          <span class="truncate text-[13px] font-medium">{{ player.name }}</span>
        </button>
      </div>

      <label class="mt-3 flex flex-col gap-1.5">
        <span class="text-[12px] font-semibold text-ink2">Trecho do replay (opcional)</span>
        <input
          v-model="replayRef"
          type="text"
          maxlength="100"
          placeholder="Ex.: 12:40"
          class="h-10 rounded-[10px] border border-border bg-surface px-3 text-[13.5px] text-ink outline-none placeholder:text-ink3 focus:border-brand"
        />
      </label>

      <div class="mt-3 flex items-center justify-end gap-3">
        <button type="button" class="px-2 py-1 text-[13px] font-semibold text-ink2" @click="emit('cancel')">Cancelar</button>
        <BaseButton size="sm" :loading="saving" :disabled="!scorerId" @click="submit">
          {{ goal ? 'Salvar gol' : 'Lançar gol' }}
        </BaseButton>
      </div>
    </template>
  </div>
</template>
