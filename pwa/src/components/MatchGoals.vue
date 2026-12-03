<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api, errorMessage } from '../api/client'
import type { ConfirmationEntry, Goal, GoalInput, MatchGoals, Team } from '../api/types'
import { useAuthStore } from '../stores/auth'
import { formatTimestamp } from '../lib/format'
import GoalEditor from './GoalEditor.vue'
import NavIcon from './layout/NavIcon.vue'
import Avatar from './ui/Avatar.vue'
import Badge from './ui/Badge.vue'
import BaseButton from './ui/BaseButton.vue'
import Card from './ui/Card.vue'
import SectionLabel from './ui/SectionLabel.vue'

// Card "Gols" do detalhe da partida (votação aberta ou encerrada). Todos veem
// a lista e o resumo por jogador; o admin lança, edita, remove e confirma.
const props = defineProps<{
  matchId: string
  participants: ConfirmationEntry[]
  teams: Team[]
}>()

// Avisa o pai para recarregar as notas depois de qualquer alteração.
const emit = defineEmits<{ changed: [] }>()

const auth = useAuthStore()

const data = ref<MatchGoals | null>(null)
const error = ref('')
const saving = ref(false)
const confirming = ref(false)
// null = fechado · 'new' = novo gol · id = editando esse gol
const editorFor = ref<string | null>(null)

onMounted(load)
watch(() => props.matchId, () => {
  editorFor.value = null
  data.value = null
  load()
})

async function load() {
  try {
    const { data: body } = await api.get<MatchGoals>(`/matches/${props.matchId}/goals`)
    data.value = body
  } catch (e) {
    error.value = errorMessage(e)
  }
}

const goals = computed<Goal[]>(() => (Array.isArray(data.value?.goals) ? data.value!.goals : []))
const players = computed(() => (Array.isArray(data.value?.players) ? data.value!.players.filter((p) => p.goals || p.assists) : []))
const leaders = computed(() => new Set(Array.isArray(data.value?.goal_leaders) ? data.value!.goal_leaders : []))
const confirmedAt = computed(() => data.value?.stats_confirmed_at ?? null)
const editingGoal = computed<Goal | null>(() => goals.value.find((g) => g.id === editorFor.value) ?? null)
const leaderNames = computed(() => players.value.filter((p) => leaders.value.has(p.user_id)))

function firstName(name: string): string {
  return name.split(' ')[0]
}

function openEditor(id: string) {
  error.value = ''
  editorFor.value = id
}

// Recarrega os gols e avisa o pai (a API recalcula as notas).
async function afterChange() {
  await load()
  emit('changed')
}

async function save(input: GoalInput) {
  error.value = ''
  saving.value = true
  try {
    if (editorFor.value === 'new') await api.post(`/admin/matches/${props.matchId}/goals`, input)
    else await api.patch(`/admin/matches/${props.matchId}/goals/${editorFor.value}`, input)
    editorFor.value = null
    await afterChange()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    saving.value = false
  }
}

async function remove(goal: Goal) {
  if (!window.confirm(`Remover o gol de ${firstName(goal.scorer_name)}?`)) return
  error.value = ''
  try {
    await api.delete(`/admin/matches/${props.matchId}/goals/${goal.id}`)
    if (editorFor.value === goal.id) editorFor.value = null
    await afterChange()
  } catch (e) {
    error.value = errorMessage(e)
  }
}

async function confirmStats() {
  error.value = ''
  confirming.value = true
  try {
    await api.post(`/admin/matches/${props.matchId}/stats/confirm`)
    await afterChange()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    confirming.value = false
  }
}
</script>

<template>
  <Card class="p-4" data-test="match-goals">
    <div class="mb-[11px] flex items-center justify-between gap-2">
      <span class="inline-flex items-center gap-[7px] text-[13px] font-bold">
        <span class="inline-flex h-7 w-7 items-center justify-center rounded-[9px] bg-brandSoft text-[15px]" aria-hidden="true">⚽</span>
        Gols
        <span v-if="goals.length" class="font-condensed text-[15px] font-bold text-brand">{{ goals.length }}</span>
      </span>
      <Badge v-if="data && !confirmedAt" tone="warn">Provisório</Badge>
    </div>

    <p v-if="error" role="alert" class="mb-2.5 rounded-xl bg-dangerBg px-3 py-2 text-[12.5px] font-medium text-danger">{{ error }}</p>

    <!-- Artilheiro em destaque -->
    <div v-if="leaderNames.length" class="mb-3 flex items-center gap-2.5 rounded-xl border-2 border-brand bg-brandSoft px-3 py-[9px]" data-test="goal-leader">
      <span class="text-[17px]" aria-hidden="true">⚽</span>
      <span class="min-w-0 flex-1 truncate text-sm">
        <span class="font-semibold text-brand">{{ leaderNames.length > 1 ? 'Artilheiros' : 'Artilheiro' }}</span>
        · <strong class="font-semibold">{{ leaderNames.map((p) => firstName(p.name)).join(', ') }}</strong>
      </span>
      <span class="shrink-0 text-[13px] font-bold text-brand">
        {{ leaderNames[0].goals }} {{ leaderNames[0].goals === 1 ? 'gol' : 'gols' }}
      </span>
    </div>

    <!-- Lista de gols, em ordem de lançamento -->
    <div v-if="goals.length" class="flex flex-col">
      <template v-for="(goal, i) in goals" :key="goal.id">
        <div class="flex items-center gap-2 py-[7px] text-[13.5px]" :class="i < goals.length - 1 || editorFor === goal.id ? 'border-b border-border' : ''">
          <span class="w-5 shrink-0 text-center text-[12px] font-semibold text-ink3">{{ i + 1 }}</span>
          <span class="min-w-0 flex-1 truncate">
            ⚽ <strong class="font-semibold">{{ firstName(goal.scorer_name) }}</strong>
            <span v-if="goal.assist_name" class="text-ink2"> · assist. {{ firstName(goal.assist_name) }}</span>
          </span>
          <span v-if="goal.replay_ref" class="shrink-0 text-[11.5px] text-ink3">{{ goal.replay_ref }}</span>
          <template v-if="auth.isAdmin">
            <button type="button" class="shrink-0 px-1 text-[12px] font-semibold text-brand" :aria-label="`Editar gol ${i + 1}`" @click="openEditor(goal.id)">
              Editar
            </button>
            <button
              type="button"
              class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-ink3 hover:bg-dangerBg hover:text-danger"
              :aria-label="`Remover gol ${i + 1}`"
              @click="remove(goal)"
            >
              <NavIcon name="x" :size="12" :stroke-width="2.4" />
            </button>
          </template>
        </div>
        <GoalEditor
          v-if="editorFor === goal.id && editingGoal"
          :key="`editor-${goal.id}`"
          class="my-2"
          :participants="participants"
          :teams="teams"
          :goal="editingGoal"
          :saving="saving"
          @save="save"
          @cancel="editorFor = null"
        />
      </template>
    </div>
    <p v-else-if="data" class="text-sm text-ink3">Nenhum gol lançado ainda.</p>

    <!-- Resumo por jogador -->
    <div v-if="players.length" class="mt-3 border-t border-border pt-3">
      <div class="mb-2 flex items-center justify-between">
        <SectionLabel>Por jogador</SectionLabel>
        <span class="flex gap-3 text-[10.5px] font-semibold text-ink3">
          <span class="w-8 text-center">Gols</span><span class="w-8 text-center">Assist.</span>
        </span>
      </div>
      <div class="flex flex-col gap-1.5">
        <div
          v-for="player in players"
          :key="player.user_id"
          class="flex items-center gap-2.5 rounded-xl px-2 py-1.5"
          :class="leaders.has(player.user_id) ? 'bg-brandSoft' : ''"
        >
          <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="xs" />
          <span class="min-w-0 flex-1 truncate text-[13px] font-medium">{{ player.name }}</span>
          <span v-if="leaders.has(player.user_id)" class="shrink-0 rounded-full bg-brand px-2 py-px text-[10.5px] font-bold text-brandInk">⚽ Artilheiro</span>
          <span class="flex gap-3 font-condensed text-[16px] font-bold">
            <span class="w-8 text-center" :class="player.goals ? 'text-ink' : 'text-ink3'">{{ player.goals }}</span>
            <span class="w-8 text-center" :class="player.assists ? 'text-ink' : 'text-ink3'">{{ player.assists }}</span>
          </span>
        </div>
      </div>
    </div>

    <!-- Ações do admin -->
    <template v-if="auth.isAdmin && data">
      <GoalEditor
        v-if="editorFor === 'new'"
        class="mt-3"
        :participants="participants"
        :teams="teams"
        :saving="saving"
        @save="save"
        @cancel="editorFor = null"
      />
      <div class="mt-3 flex flex-wrap items-center justify-between gap-2.5">
        <BaseButton v-if="editorFor !== 'new'" variant="outline-brand" size="sm" @click="openEditor('new')">
          <NavIcon name="plus" :size="14" :stroke-width="2.4" />
          Adicionar gol
        </BaseButton>
        <div class="ml-auto flex flex-wrap items-center justify-end gap-2.5">
          <span v-if="confirmedAt" class="text-[11.5px] font-medium text-ink3">Confirmado {{ formatTimestamp(confirmedAt) }}</span>
          <BaseButton size="sm" :loading="confirming" @click="confirmStats">
            {{ confirmedAt ? 'Confirmar de novo' : 'Confirmar estatísticas' }}
          </BaseButton>
        </div>
      </div>
      <p v-if="!confirmedAt" class="mt-2 text-[11.5px] text-ink3">
        Confirme depois de revisar o replay: o artilheiro fica oficial e as notas deixam de ser provisórias.
      </p>
    </template>
  </Card>
</template>
