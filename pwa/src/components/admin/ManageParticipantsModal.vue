<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api, errorMessage } from '../../api/client'
import type { ActivePlayer, ConfirmationEntry, MatchStatus } from '../../api/types'
import { normalizeSearch } from '../../lib/search'
import Avatar from '../ui/Avatar.vue'
import Badge from '../ui/Badge.vue'
import Modal from '../ui/Modal.vue'
import NavIcon from '../layout/NavIcon.vue'

const props = defineProps<{
  open: boolean
  matchId: string
  matchStatus: MatchStatus
  participants: ConfirmationEntry[]
}>()

const emit = defineEmits<{
  close: []
  changed: []
}>()

const allPlayers = ref<ActivePlayer[]>([])
const loadingPlayers = ref(false)
const search = ref('')
const busyId = ref<string | null>(null)
const error = ref('')
const feedback = ref('')

const participantIds = computed(() => new Set(props.participants.map((p) => p.user_id)))

const available = computed(() => {
  const q = normalizeSearch(search.value)
  return allPlayers.value.filter(
    (p) => !participantIds.value.has(p.id) && (!q || normalizeSearch(p.name).includes(q)),
  )
})

const sortedParticipants = computed(() =>
  [...props.participants].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR')),
)

async function loadPlayers() {
  loadingPlayers.value = true
  error.value = ''
  try {
    const { data } = await api.get<ActivePlayer[]>('/players')
    allPlayers.value = data
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    loadingPlayers.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      search.value = ''
      error.value = ''
      feedback.value = ''
      void loadPlayers()
    }
  },
  { immediate: true },
)

async function add(player: ActivePlayer) {
  error.value = ''
  feedback.value = ''
  busyId.value = player.id
  try {
    await api.post(`/admin/matches/${props.matchId}/participants`, { user_id: player.id })
    feedback.value = `${player.name} adicionado aos participantes.`
    emit('changed')
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busyId.value = null
  }
}

async function remove(entry: ConfirmationEntry) {
  const msg =
    props.matchStatus === 'voting'
      ? `Remover ${entry.name} da partida? Eventuais votos dados ou recebidos por ele nesta votação serão apagados.`
      : `Remover ${entry.name} dos participantes desta partida?`
  if (!window.confirm(msg)) return

  error.value = ''
  feedback.value = ''
  busyId.value = entry.user_id
  try {
    const { data } = await api.delete<{ ok: boolean; removed_votes?: number }>(
      `/admin/matches/${props.matchId}/participants/${entry.user_id}`,
    )
    const removedVotes = data?.removed_votes ?? 0
    feedback.value =
      removedVotes > 0
        ? `${entry.name} removido (${removedVotes} ${removedVotes === 1 ? 'voto limpo' : 'votos limpos'}).`
        : `${entry.name} removido dos participantes.`
    emit('changed')
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busyId.value = null
  }
}
</script>

<template>
  <Modal :open="open" title="Gerenciar participantes" size="xl" @close="emit('close')">
    <div class="flex flex-col gap-4">
      <p v-if="matchStatus === 'voting'" class="rounded-xl border border-info/40 bg-infoBg px-3.5 py-2.5 text-[12.5px] leading-relaxed text-info">
        Quem você adicionar entra imediatamente na cédula de votação. Quem você remover tem os votos dados e recebidos nesta partida apagados.
      </p>

      <p v-if="error" role="alert" class="rounded-xl bg-dangerBg px-3 py-2 text-[12.5px] font-medium text-danger">
        {{ error }}
      </p>
      <p v-if="feedback" class="rounded-xl bg-brandSoft px-3 py-2 text-[12.5px] font-medium text-brand">
        {{ feedback }}
      </p>

      <div class="grid gap-5 md:grid-cols-2">
        <!-- Adicionar jogador -->
        <div class="flex min-w-0 flex-col">
          <div class="mb-2 text-[12px] font-bold uppercase tracking-[.06em] text-ink3">Adicionar quem compareceu</div>
          <div class="relative mb-2.5">
            <NavIcon name="search" :size="15" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-ink3" />
            <input
              v-model="search"
              type="search"
              placeholder="Buscar mensalista pelo nome…"
              aria-label="Buscar mensalista para adicionar"
              data-test="manage-participants-search"
              class="h-10 w-full rounded-[10px] border border-border bg-bg pl-9 pr-3 text-sm text-ink outline-none focus:border-brand"
            />
          </div>

          <p v-if="loadingPlayers" class="text-xs text-ink3">Carregando jogadores…</p>
          <p v-else-if="available.length === 0" class="text-xs text-ink3">
            {{ search ? 'Nenhum mensalista encontrado com esse nome.' : 'Todos os mensalistas ativos já estão na partida.' }}
          </p>
          <div v-else class="flex max-h-52 flex-col gap-1.5 overflow-y-auto pr-1 md:max-h-[50vh]">
            <div
              v-for="player in available"
              :key="player.id"
              class="flex items-center justify-between gap-2 rounded-xl border border-border bg-surface2/40 px-3 py-2"
            >
              <div class="flex min-w-0 items-center gap-2">
                <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="xs" />
                <span class="truncate text-[13px] font-medium">{{ player.name }}</span>
              </div>
              <button
                type="button"
                :disabled="busyId === player.id"
                :data-test="`add-participant-${player.id}`"
                class="shrink-0 rounded-lg bg-brand px-2.5 py-1 text-[12px] font-bold text-brandInk disabled:opacity-50"
                @click="add(player)"
              >
                + Adicionar
              </button>
            </div>
          </div>
        </div>

        <!-- Remover participante -->
        <div class="flex min-w-0 flex-col border-t border-border pt-4 md:border-l md:border-t-0 md:pl-5 md:pt-0">
          <div class="mb-2 text-[12px] font-bold uppercase tracking-[.06em] text-ink3">
            Participantes atuais · {{ sortedParticipants.length }}
          </div>
          <p v-if="sortedParticipants.length === 0" class="text-xs text-ink3">Nenhum participante registrado.</p>
          <div v-else class="flex max-h-56 flex-col gap-1.5 overflow-y-auto pr-1 md:max-h-[calc(50vh+3.125rem)]">
            <div
              v-for="entry in sortedParticipants"
              :key="entry.user_id"
              class="flex items-center justify-between gap-2 rounded-xl border border-border px-3 py-2"
            >
              <div class="flex min-w-0 items-center gap-2">
                <Avatar :name="entry.name" :color="entry.avatar_color" :url="entry.avatar_url" size="xs" />
                <span class="truncate text-[13px] font-medium">{{ entry.name }}</span>
                <Badge v-if="entry.kind === 'guest'" tone="info">Avulso</Badge>
              </div>
              <button
                type="button"
                :disabled="busyId === entry.user_id"
                :data-test="`remove-participant-${entry.user_id}`"
                class="shrink-0 rounded-lg border border-danger/40 px-2.5 py-1 text-[12px] font-semibold text-danger hover:bg-dangerBg disabled:opacity-50"
                @click="remove(entry)"
              >
                Remover
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Modal>
</template>
