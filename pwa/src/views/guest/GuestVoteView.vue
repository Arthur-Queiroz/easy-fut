<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import {
  getGuestVote,
  httpStatus,
  publicErrorMessage,
  submitGuestVotes,
  type GuestVote,
} from '../../api/publicGuests'
import type { VoteCategory } from '../../api/types'
import { formatDateShort, formatTimestamp } from '../../lib/format'
import { VOTE_CATEGORY_DEFS } from '../../lib/voteCategories'
import {
  ballotSubmission,
  changedVotes as diffVotes,
  isBallotComplete,
  limitMessage,
  markedVotes,
  missingCategories,
  missingLabel,
  toggleCandidate,
  type VoteMap,
} from '../../lib/voteDraft'
import PublicShell from '../../components/layout/PublicShell.vue'
import NavIcon from '../../components/layout/NavIcon.vue'
import Card from '../../components/ui/Card.vue'
import VoteBallot from '../../components/VoteBallot.vue'

const route = useRoute()
const token = String(route.params.token ?? '')

const vote = ref<GuestVote | null>(null)
const state = ref<'loading' | 'ready' | 'invalid' | 'closed' | 'error'>('loading')
const loadError = ref('')
const error = ref('')
const submitting = ref(false)
const savedToast = ref(false)
let savedToastTimer: ReturnType<typeof setTimeout> | undefined

// Sem sessão, o avulso não chama /vote-categories: usa a lista estática com
// os mesmos dados (src/lib/voteCategories.ts).
const categories = VOTE_CATEGORY_DEFS

// Rascunho local: toques alteram só a tela; "Enviar votos" manda a cédula
// completa (todas as categorias + complete). Fica no localStorage para
// sobreviver a um recarregar.
const draft = ref<VoteMap>({})
const draftKey = `fut-guest-vote-draft-${token}`

function loadDraft() {
  try {
    const raw = localStorage.getItem(draftKey)
    const parsed: unknown = raw ? JSON.parse(raw) : {}
    draft.value = parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? (parsed as VoteMap) : {}
  } catch {
    draft.value = {}
  }
}

function saveDraft() {
  try {
    if (dirty.value) localStorage.setItem(draftKey, JSON.stringify(draft.value))
    else localStorage.removeItem(draftKey)
  } catch {
    /* storage indisponível: rascunho fica só na tela */
  }
}

// voter_id é opcional no contrato: se a API mandar, o avulso some das
// categorias sem autovoto; senão, a API recusa (400) e a mensagem aparece.
const voterId = computed(() => vote.value?.voter_id || undefined)
const persisted = computed<VoteMap>(() => vote.value?.my_votes ?? {})
const marks = computed(() => markedVotes(draft.value, persisted.value, categories, voterId.value))
const changed = computed(() => diffVotes(draft.value, persisted.value, categories, voterId.value))
const dirty = computed(() => Object.keys(changed.value).length > 0)
const missing = computed(() => missingCategories(marks.value, categories))
const complete = computed(() => isBallotComplete(marks.value, categories))
const hasVotes = computed(() => Object.values(persisted.value).some((ids) => ids && ids.length > 0))

async function load() {
  try {
    vote.value = await getGuestVote(token)
    state.value = 'ready'
  } catch (e) {
    const status = httpStatus(e)
    if (status === 404) state.value = 'invalid'
    else if (status === 410) state.value = 'closed'
    else {
      state.value = 'error'
      loadError.value = publicErrorMessage(e)
    }
  }
}

onMounted(() => {
  loadDraft()
  void load()
})
onBeforeUnmount(() => {
  if (savedToastTimer) clearTimeout(savedToastTimer)
})

function toggle(category: VoteCategory, candidateId: string) {
  if (submitting.value) return
  const cat = categories.find((c) => c.key === category)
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

async function submit() {
  if (submitting.value) return
  if (!complete.value) {
    error.value = `Falta votar em: ${missing.value.map((c) => c.label).join(', ')}.`
    return
  }
  if (!dirty.value) {
    if (hasVotes.value) showToast()
    return
  }
  submitting.value = true
  error.value = ''
  try {
    await submitGuestVotes(token, ballotSubmission(marks.value, categories))
    draft.value = {}
    saveDraft()
    await load()
    showToast()
  } catch (e) {
    const status = httpStatus(e)
    if (status === 410) state.value = 'closed'
    else if (status === 404) state.value = 'invalid'
    // 400 inclui votar em si mesmo onde não vale: a API valida e explica.
    else error.value = publicErrorMessage(e)
  } finally {
    submitting.value = false
  }
}

function showToast() {
  savedToast.value = true
  if (savedToastTimer) clearTimeout(savedToastTimer)
  savedToastTimer = setTimeout(() => (savedToast.value = false), 3000)
}
</script>

<template>
  <PublicShell
    title="Votação da partida"
    :subtitle="vote && state === 'ready' ? `${formatDateShort(vote.match.match_date)}${vote.match.venue ? ' · ' + vote.match.venue : ''}` : undefined"
  >
    <div v-if="state === 'loading'" class="py-10 text-center text-sm text-ink3">Carregando…</div>

    <Card v-else-if="state === 'invalid'" class="p-5 text-center" data-test="invalid">
      <div class="text-[17px] font-bold">Link inválido</div>
      <p class="mt-2 text-[13.5px] leading-relaxed text-ink2">
        Esse link de votação não existe ou foi trocado por um novo. Confere a última mensagem no seu WhatsApp.
      </p>
    </Card>

    <Card v-else-if="state === 'closed'" class="p-5 text-center" data-test="closed">
      <div class="text-[17px] font-bold">Votação encerrada</div>
      <p class="mt-2 text-[13.5px] leading-relaxed text-ink2">O prazo pra votar nessa partida já acabou. Valeu por jogar!</p>
    </Card>

    <Card v-else-if="state === 'error'" class="p-4">
      <p class="rounded-xl bg-dangerBg px-4 py-3 text-[13px] font-medium text-danger">{{ loadError }}</p>
    </Card>

    <template v-else-if="vote">
      <div class="flex items-center gap-2.5 rounded-[14px] border border-info bg-infoBg px-3.5 py-[11px]">
        <NavIcon name="clock" :size="17" class="shrink-0 text-info" :stroke-width="1.9" />
        <span class="flex-1 text-[13px] font-medium text-info">
          Votação aberta<template v-if="vote.voting_closes_at"> até {{ formatTimestamp(vote.voting_closes_at) }}</template>
          · vote em todas as categorias obrigatórias
        </span>
      </div>

      <Card class="p-4">
        <VoteBallot
          :categories="categories"
          :participants="vote.participants"
          :marks="marks"
          :voter-id="voterId"
          :disabled="submitting"
          @toggle="toggle"
        />
      </Card>

      <div class="sticky bottom-[max(env(safe-area-inset-bottom),1rem)] z-10 flex flex-col gap-2">
        <p v-if="error" role="alert" class="rounded-xl bg-dangerBg px-4 py-3 text-[13px] font-medium text-danger">{{ error }}</p>
        <button
          type="button"
          :disabled="submitting || !complete"
          data-test="submit-votes"
          class="flex h-[50px] items-center justify-center gap-2 rounded-[13px] text-[15px] font-bold shadow-lg transition disabled:cursor-not-allowed"
          :class="complete && dirty ? 'bg-brand text-brandInk' : 'border border-border bg-surface text-ink3'"
          @click="submit"
        >
          <template v-if="submitting">Enviando…</template>
          <template v-else-if="!complete">{{ missingLabel(missing.length) }}</template>
          <template v-else-if="dirty">Enviar votos</template>
          <template v-else-if="hasVotes">Votos registrados ✓</template>
          <template v-else>Enviar votos</template>
        </button>
        <p v-if="!complete" class="text-center text-[12px] font-medium text-ink3">
          Falta: {{ missing.map((c) => c.label).join(', ') }}
        </p>
        <p v-if="savedToast" class="text-center text-[12.5px] font-semibold text-brand">Votos registrados ✓</p>
      </div>
    </template>
  </PublicShell>
</template>
