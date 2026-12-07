<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { api, errorMessage } from '../api/client'
import type { ConfirmationEntry, MatchDetail, ProfilePreviewPerson, VoteCategory } from '../api/types'
import { useVoteCategories } from '../api/voteCategories'
import { useAuthStore } from '../stores/auth'
import { formatDateShort, formatTimestamp } from '../lib/format'
import { safeColor, safeUrl, validateMediaFile } from '../lib/security'
import { categoryStyle, VOTE_RESULT_LABELS } from '../lib/voteCategories'
import {
  ballotSubmission, changedVotes, isBallotComplete, leaveSubmission, limitMessage,
  markedVotes, missingCategories, missingLabel, toggleCandidate, type VoteMap,
} from '../lib/voteDraft'
import NavIcon from './layout/NavIcon.vue'
import Avatar from './ui/Avatar.vue'
import Badge from './ui/Badge.vue'
import Card from './ui/Card.vue'
import SectionLabel from './ui/SectionLabel.vue'
import MatchAwardCards from './MatchAwardCards.vue'
import MatchGoals from './MatchGoals.vue'
import MatchMediaViewer from './MatchMediaViewer.vue'
import MatchScores from './MatchScores.vue'
import VoteBallot from './VoteBallot.vue'
import MemberProfileModal from './MemberProfileModal.vue'
import ManageParticipantsModal from './admin/ManageParticipantsModal.vue'

const props = defineProps<{ matchId: string }>()

const router = useRouter()
const auth = useAuthStore()

const detail = ref<MatchDetail | null>(null)
const error = ref('')
const uploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)
const viewerIndex = ref<number | null>(null)
const profilePerson = ref<ProfilePreviewPerson | null>(null)
const manageParticipantsOpen = ref(false)

// Categorias da cédula: vêm de /vote-categories (lista estática até chegar).
const categories = useVoteCategories()
const resultCategories = computed(() => categories.value.filter((c) => c.key !== 'best_goal' || resultFor('best_goal')))

// Rascunho de votos { top_scorer: [...], best_defender: [...], ... }.
// Toques alteram o rascunho localmente; "Enviar votos" manda a cédula
// completa (todas as categorias + complete) numa requisição só.
const draft = ref<VoteMap>({})
const submitting = ref(false)
const savedToast = ref(false)
let savedToastTimer: ReturnType<typeof setTimeout> | undefined
// Incrementado quando os gols mudam, para o card de notas recarregar.
const scoresReloadKey = ref(0)

function draftKey(): string {
  return `fut-vote-draft-${props.matchId}-${auth.user?.id ?? 'anon'}`
}

function loadDraft() {
  try {
    const raw = localStorage.getItem(draftKey())
    const parsed: unknown = raw ? JSON.parse(raw) : {}
    draft.value = parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? (parsed as VoteMap) : {}
  } catch {
    draft.value = {}
  }
}

function saveDraft() {
  try {
    if (draftIsDirty.value) localStorage.setItem(draftKey(), JSON.stringify(draft.value))
    else localStorage.removeItem(draftKey())
  } catch { /* storage cheio/indisponível: rascunho fica só na tela */ }
}

const voterId = computed(() => auth.user?.id)
// votos efetivos (persistidos) por categoria
const persisted = computed<VoteMap>(() => (detail.value?.my_votes ?? {}) as VoteMap)
// o que o usuário vê marcado: rascunho se existe, senão o persistido
const marks = computed(() => markedVotes(draft.value, persisted.value, categories.value, voterId.value))
const changed = computed(() => changedVotes(draft.value, persisted.value, categories.value, voterId.value))
const draftIsDirty = computed(() => Object.keys(changed.value).length > 0)
const missing = computed(() => missingCategories(marks.value, categories.value))
const ballotComplete = computed(() => isBallotComplete(marks.value, categories.value))

function toggleMark(category: VoteCategory, candidateId: string) {
  if (!canVote.value) return
  const cat = categories.value.find((c) => c.key === category)
  if (!cat) return
  const next = toggleCandidate(marks.value[category] ?? [], candidateId, cat.max_votes)
  if (!next) {
    error.value = limitMessage(cat)
    return
  }
  draft.value = { ...draft.value, [category]: next }
  error.value = ''
  saveDraft()
}

// PUT substitui o voto da categoria de uma vez: trocar um jogador com os 2
// votos usados não depende da ordem entre remover e adicionar.
async function submitVotes() {
  if (submitting.value || !votingOpen.value) return
  if (!ballotComplete.value) {
    error.value = `Falta votar em: ${missing.value.map((c) => c.label).join(', ')}.`
    return
  }
  if (!draftIsDirty.value) {
    savedToast.value = true
    resetToastTimer()
    return
  }
  submitting.value = true
  error.value = ''
  try {
    await api.put(`/matches/${props.matchId}/votes`, ballotSubmission(marks.value, categories.value))
    draft.value = {}
    saveDraft()
    await load()
    savedToast.value = true
    resetToastTimer()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    submitting.value = false
  }
}

// Auto-envio: sair da tela ou fechar o app com rascunho pendente envia o que
// falta. fetch com keepalive termina mesmo com a página fechando (o Axios
// não). Cédula incompleta vai só com as categorias alteradas e sem
// `complete`. Se falhar, o rascunho continua no localStorage.
function flushDraft() {
  if (submitting.value || !votingOpen.value || !detail.value?.is_participant) return
  const body = leaveSubmission(draft.value, persisted.value, categories.value, voterId.value)
  if (!body) return
  void fetch(`/api/matches/${props.matchId}/votes`, {
    method: 'PUT',
    keepalive: true,
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  }).catch(() => {})
}

function resetToastTimer() {
  if (savedToastTimer) clearTimeout(savedToastTimer)
  savedToastTimer = setTimeout(() => { savedToast.value = false }, 3000)
}

onMounted(() => {
  load()
  loadDraft()
  window.addEventListener('pagehide', flushDraft)
})
onBeforeUnmount(() => {
  window.removeEventListener('pagehide', flushDraft)
  flushDraft()
})
watch(() => props.matchId, () => { viewerIndex.value = null; profilePerson.value = null; load(); loadDraft() })

async function load() {
  if (!props.matchId) return
  const { data } = await api.get<MatchDetail>(`/matches/${props.matchId}`)
  detail.value = data
}

const match = computed(() => detail.value?.match ?? null)
const participants = computed<ConfirmationEntry[]>(
  () => detail.value?.confirmations.filter((c) => c.response === 'going') ?? [],
)

function openProfile(person: ProfilePreviewPerson) {
  profilePerson.value = {
    ...person,
    kind: person.kind ?? participants.value.find((entry) => entry.user_id === person.user_id)?.kind ?? 'member',
  }
}
const votingOpen = computed(() => match.value?.status === 'voting')
const finished = computed(() => match.value?.status === 'finished')
const canManageParticipants = computed(
  () => auth.isAdmin && !!match.value && ['open', 'closed', 'teams_drawn', 'voting'].includes(match.value.status),
)
const showGoals = computed(() => votingOpen.value || finished.value)
const canVote = computed(() => votingOpen.value && detail.value?.is_participant)

async function uploadMedia(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  const validation = validateMediaFile(file)
  if (!validation.ok) {
    error.value = validation.error ?? 'Arquivo inválido.'
    input.value = ''
    return
  }

  error.value = ''
  uploading.value = true
  try {
    const form = new FormData()
    form.append('file', file)
    await api.post(`/matches/${props.matchId}/media`, form)
    await load()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    uploading.value = false
    input.value = ''
  }
}

async function removeMedia(id: string) {
  await api.delete(`/media/${id}`)
  await load()
}

function resultFor(category: string) {
  return detail.value?.results?.find((r) => r.category === category) ?? null
}

const submitLabel = computed(() => {
  if (submitting.value) return 'Enviando…'
  if (!ballotComplete.value) return missingLabel(missing.value.length)
  if (draftIsDirty.value) return 'Enviar votos'
  return 'Votos registrados ✓'
})
</script>

<template>
  <div v-if="detail && match" class="flex flex-col gap-3 lg:gap-4">
    <!-- Cabeçalho mobile do detalhe -->
    <div class="flex items-center gap-2.5 lg:hidden">
      <button type="button" aria-label="Voltar" @click="router.back()">
        <NavIcon name="back" :size="20" :stroke-width="2" />
      </button>
      <div>
        <div class="text-[21px] font-bold">Partida de {{ formatDateShort(match.match_date) }}</div>
        <div class="text-[13px] text-ink2">{{ match.venue }} · {{ participants.length }} jogadores</div>
      </div>
    </div>

    <!-- Cabeçalho desktop -->
    <div class="hidden items-start justify-between lg:flex">
      <div>
        <div class="text-2xl font-extrabold">Partida de {{ formatDateShort(match.match_date) }}</div>
        <div class="mt-1 text-[14px] text-ink2">{{ match.venue }} · {{ participants.length }} jogadores</div>
      </div>
      <span
        v-if="match.status === 'voting'"
        class="inline-flex items-center gap-1.5 rounded-full bg-infoBg px-3 py-[5px] text-[13px] font-semibold text-info"
      >● Votação aberta</span>
      <span
        v-else-if="match.status === 'finished'"
        class="inline-flex items-center gap-1.5 rounded-full bg-surface2 px-3 py-[5px] text-[13px] font-semibold text-ink2"
      >Finalizada</span>
    </div>

    <a href="#fotos-da-partida" class="inline-flex w-fit items-center gap-2 rounded-xl border border-border bg-surface px-3.5 py-2.5 text-[13px] font-semibold text-brand hover:border-brand">
      Fotos e vídeos · {{ detail.media.length }}
      <span aria-hidden="true">↓</span>
    </a>

    <!-- Aviso de votação -->
    <div
      v-if="votingOpen"
      class="flex items-center gap-2.5 rounded-[14px] border border-info bg-infoBg px-3.5 py-[11px]"
    >
      <NavIcon name="clock" :size="17" class="shrink-0 text-info" :stroke-width="1.9" />
      <span class="flex-1 text-[13px] font-medium text-info">
        Votação aberta<template v-if="match.voting_closes_at"> até {{ formatTimestamp(match.voting_closes_at) }}</template>
        · resultado sai depois do encerramento
      </span>
    </div>

    <p v-if="error" class="rounded-xl bg-dangerBg px-4 py-3 text-[13px] font-medium text-danger">{{ error }}</p>

    <div class="grid gap-3 lg:grid-cols-2 lg:items-start lg:gap-4">
      <!-- Notas e gols (partida encerrada): primeiro o que mais interessa -->
      <MatchScores v-if="finished" :match-id="matchId" :reload-key="scoresReloadKey" class="lg:col-span-2" />
      <MatchGoals
        v-if="finished"
        :match-id="matchId"
        :participants="participants"
        :teams="detail.teams"
        @changed="scoresReloadKey++"
      />

      <!-- Resultados da votação (partida encerrada) -->
      <template v-if="finished">
        <Card v-for="cat in resultCategories" :key="cat.key" class="p-4" :data-test="`result-${cat.key}`">
          <div class="mb-[11px] flex items-center gap-[7px] text-[13px] font-bold">
            <span
              class="inline-flex h-7 w-7 items-center justify-center rounded-[9px] text-[15px]"
              :class="[categoryStyle(cat.key).soft, categoryStyle(cat.key).text]"
            >
              <NavIcon v-if="categoryStyle(cat.key).icon" :name="categoryStyle(cat.key).icon!" :size="15" />
              <template v-else>{{ categoryStyle(cat.key).emoji }}</template>
            </span>
            {{ VOTE_RESULT_LABELS[cat.key] ?? cat.label }}
          </div>
          <template v-if="resultFor(cat.key)?.winners.length">
            <button
              v-for="winner in resultFor(cat.key)!.winners"
              :key="winner.user_id"
              type="button"
              :aria-label="`Ver perfil de ${winner.name}`"
              class="mb-2 flex w-full min-w-0 items-center gap-2.5 rounded-xl border-2 px-3 py-[9px] text-left hover:brightness-110 focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand"
              :class="[categoryStyle(cat.key).border, categoryStyle(cat.key).soft]"
              @click="openProfile(winner)"
            >
              <Avatar :name="winner.name" :color="winner.avatar_color" :url="winner.avatar_url" size="sm" />
              <span class="min-w-0 flex-1 truncate text-sm font-semibold">{{ winner.name }}</span>
              <span class="shrink-0 text-[13px] font-bold" :class="categoryStyle(cat.key).text">
                {{ winner.votes }} {{ winner.votes === 1 ? 'voto' : 'votos' }}
              </span>
            </button>
          </template>
          <p v-else class="text-sm text-ink3">Sem votos nesta categoria.</p>
        </Card>

        <MatchAwardCards :match-id="matchId" class="lg:col-span-2" />
      </template>

      <!-- Votação aberta: cédula com as 5 categorias -->
      <template v-else-if="votingOpen">
        <Card class="min-w-0 p-4" data-test="ballot">
          <div class="mb-3 flex items-center justify-between gap-2">
            <span class="inline-flex items-center gap-[7px] text-[13px] font-bold">
              <span class="inline-flex h-7 w-7 items-center justify-center rounded-[9px] bg-brandSoft text-brand">
                <NavIcon name="trophy" :size="15" />
              </span>
              Sua votação
            </span>
            <Badge v-if="canVote && !draftIsDirty && ballotComplete" tone="success">Votos enviados</Badge>
          </div>
          <VoteBallot
            :categories="categories"
            :participants="participants"
            :marks="marks"
            :voter-id="auth.user?.id"
            :disabled="!canVote"
            @toggle="toggleMark"
          />
          <p v-if="!detail.is_participant" class="mt-3 text-xs text-ink3">
            Somente quem participou da partida pode votar.
          </p>
        </Card>

        <!-- Botão de envio (FUT-003) -->
        <div v-if="canVote" class="sticky bottom-[calc(3.5rem+max(env(safe-area-inset-bottom),1.25rem))] z-10 flex flex-col gap-2 lg:bottom-4 lg:col-start-1">
          <button
            type="button"
            :disabled="submitting || !ballotComplete"
            data-test="submit-votes"
            class="flex h-[50px] items-center justify-center gap-2 rounded-[13px] text-[15px] font-bold shadow-lg transition disabled:cursor-not-allowed"
            :class="ballotComplete && draftIsDirty ? 'bg-brand text-brandInk' : 'border border-border bg-surface text-ink3'"
            @click="submitVotes"
          >
            {{ submitLabel }}
          </button>
          <p v-if="!ballotComplete" class="text-center text-[12px] font-medium text-ink3">
            Falta: {{ missing.map((c) => c.label).join(', ') }}
          </p>
          <p v-if="savedToast" class="text-center text-[12.5px] font-semibold text-brand">Votos registrados ✓</p>
        </div>

        <!-- Gols durante a votação (o replay costuma sair depois do jogo) -->
        <MatchGoals
          v-if="showGoals"
          :match-id="matchId"
          :participants="participants"
          :teams="detail.teams"
          class="lg:col-start-2 lg:row-start-1"
        />
      </template>

      <!-- Participantes -->
      <Card class="p-4">
        <div class="mb-[11px] flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <SectionLabel>Participantes</SectionLabel>
            <span class="font-condensed text-[15px] font-bold text-brand">{{ participants.length }}</span>
          </div>
          <button
            v-if="canManageParticipants"
            type="button"
            data-test="manage-participants-btn"
            class="text-[12.5px] font-semibold text-brand hover:underline"
            @click="manageParticipantsOpen = true"
          >
            Gerenciar
          </button>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <button v-for="player in participants" :key="player.user_id" type="button" :aria-label="`Ver perfil de ${player.name}`" class="flex min-w-0 items-center gap-2 rounded-lg text-left hover:text-brand focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand" @click="openProfile(player)">
            <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="xs" />
            <span class="truncate text-[13px] font-medium">{{ player.name }}</span>
            <Badge v-if="player.kind === 'guest'" tone="info">Avulso</Badge>
          </button>
        </div>
      </Card>

      <!-- Times -->
      <Card v-if="detail.teams.length" class="p-4">
        <SectionLabel>Times</SectionLabel>
        <div class="mt-2.5 flex flex-col gap-3">
          <div v-for="team in detail.teams" :key="team.id">
            <div class="mb-1.5 flex items-center gap-2">
              <span class="h-3.5 w-3.5 rounded-full" :style="{ backgroundColor: safeColor(team.team_color) }" />
              <span class="font-condensed text-sm font-bold tracking-[.06em]">{{ team.team_name.toUpperCase() }}</span>
            </div>
            <div class="flex flex-wrap items-center gap-x-1 gap-y-1 text-[13px] leading-relaxed text-ink2">
              <span v-for="(m, i) in team.members" :key="m.user_id" class="inline-flex items-center gap-1">
                <button type="button" :aria-label="`Ver perfil de ${m.name}`" class="rounded font-medium hover:text-brand focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand" @click="openProfile(m)">{{ m.name.split(' ')[0] }}</button><Badge v-if="m.kind === 'guest'" tone="info">Avulso</Badge><template v-if="i < team.members.length - 1">,</template>
              </span>
            </div>
          </div>
        </div>
      </Card>

      <!-- Fotos e vídeos -->
      <Card id="fotos-da-partida" class="scroll-mt-4 p-4" :class="match.status === 'finished' || match.status === 'voting' ? 'lg:col-span-2' : ''">
        <div class="mb-[11px] flex items-center justify-between">
          <SectionLabel>Fotos e vídeos · {{ detail.media.length }}</SectionLabel>
          <button
            v-if="detail.is_participant"
            type="button"
            class="text-[12.5px] font-semibold text-brand disabled:opacity-50"
            :disabled="uploading"
            @click="fileInput?.click()"
          >
            {{ uploading ? 'Enviando…' : '+ Adicionar' }}
          </button>
          <input ref="fileInput" type="file" accept="image/*,video/*" class="hidden" @change="uploadMedia" />
        </div>
        <div class="grid grid-cols-4 gap-2">
          <div v-for="(item, index) in detail.media" :key="item.id" class="group relative aspect-square overflow-hidden rounded-[10px] bg-surface2">
            <button type="button" class="relative h-full w-full text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand" :aria-label="item.type === 'video' ? 'Reproduzir vídeo da partida' : 'Ampliar foto da partida'" @click="viewerIndex = index">
              <img v-if="item.type === 'photo'" :src="safeUrl(item.url)" :alt="item.caption || 'Foto da partida'" class="h-full w-full object-cover" loading="lazy" />
              <video v-else :src="safeUrl(item.url)" class="pointer-events-none h-full w-full object-cover" preload="metadata" muted playsinline />
              <span v-if="item.type === 'video'" aria-hidden="true" class="absolute inset-0 flex items-center justify-center bg-black/20 text-3xl text-white">▶</span>
            </button>
            <button
              v-if="item.uploaded_by === auth.user?.id || auth.isAdmin"
              type="button"
              class="absolute right-1 top-1 z-10 flex h-6 w-6 items-center justify-center rounded-full bg-black/60 text-white opacity-80 hover:opacity-100"
              aria-label="Remover mídia"
              @click="removeMedia(item.id)"
            >
              <NavIcon name="x" :size="10" :stroke-width="2.6" />
            </button>
          </div>
          <button
            v-if="detail.is_participant"
            type="button"
            class="flex aspect-square items-center justify-center rounded-[10px] border-[1.5px] border-dashed border-border text-xl font-semibold text-ink3"
            :disabled="uploading"
            @click="fileInput?.click()"
          >
            +
          </button>
        </div>
        <p v-if="detail.media.length === 0 && !detail.is_participant" class="text-sm text-ink3">Sem mídias nesta partida.</p>
      </Card>
    </div>
    <MatchMediaViewer v-if="viewerIndex !== null && detail.media.length" :media="detail.media" :initial-index="viewerIndex" @close="viewerIndex = null" />
    <MemberProfileModal :person="profilePerson" @close="profilePerson = null" />
    <ManageParticipantsModal
      v-if="match && canManageParticipants"
      :open="manageParticipantsOpen"
      :match-id="matchId"
      :match-status="match.status"
      :participants="participants"
      @close="manageParticipantsOpen = false"
      @changed="load"
    />
  </div>
  <div v-else class="flex h-full items-center justify-center text-sm text-ink3">
    Carregando…
  </div>
</template>
