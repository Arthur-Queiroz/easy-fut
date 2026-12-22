<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, errorMessage } from '../api/client'
import type { MatchAwardImage, VoteCategory } from '../api/types'
import { useAuthStore } from '../stores/auth'
import { safeUrl } from '../lib/security'
import { categoryStyle, VOTE_RESULT_LABELS } from '../lib/voteCategories'
import Badge from './ui/Badge.vue'
import BaseButton from './ui/BaseButton.vue'
import Card from './ui/Card.vue'
import SectionLabel from './ui/SectionLabel.vue'
import NavIcon from './layout/NavIcon.vue'

const props = defineProps<{ matchId: string }>()

const auth = useAuthStore()
const items = ref<MatchAwardImage[]>([])
const loaded = ref(false)
const busy = ref(false)
const busyCategory = ref<string | null>(null)
const error = ref('')
const feedback = ref('')
const preview = ref<MatchAwardImage | null>(null)

let pollTimer: ReturnType<typeof setInterval> | undefined

const hasPending = computed(() =>
  items.value.some(
    (item) =>
      item.status === 'pending' ||
      item.status === 'generating' ||
      (item.status === 'ready' && (item.whatsapp_status === 'pending' || item.whatsapp_status === 'sending')),
  ),
)

const hasReady = computed(() => items.value.some((item) => item.status === 'ready'))

const visible = computed(() => loaded.value && (items.value.length > 0 || auth.isAdmin))

function syncPolling() {
  if (hasPending.value && !pollTimer) {
    pollTimer = setInterval(() => {
      void load()
    }, 5000)
  } else if (!hasPending.value && pollTimer) {
    clearInterval(pollTimer)
    pollTimer = undefined
  }
}

async function load() {
  if (!props.matchId) return
  try {
    const { data } = await api.get<MatchAwardImage[]>(`/matches/${props.matchId}/awards`)
    items.value = data
    loaded.value = true
    syncPolling()
  } catch (e) {
    if (auth.isAdmin) error.value = errorMessage(e)
  }
}

onMounted(() => {
  void load()
})

onBeforeUnmount(() => {
  if (pollTimer) clearInterval(pollTimer)
})

watch(
  () => props.matchId,
  () => {
    preview.value = null
    error.value = ''
    feedback.value = ''
    void load()
  },
)

function showFeedback(msg: string) {
  feedback.value = msg
  setTimeout(() => {
    if (feedback.value === msg) feedback.value = ''
  }, 3500)
}

async function generate(category?: VoteCategory) {
  error.value = ''
  if (category) busyCategory.value = category
  else busy.value = true
  try {
    const body = category ? { category, send_whatsapp: false } : { send_whatsapp: false }
    const { data } = await api.post<MatchAwardImage[]>(`/admin/matches/${props.matchId}/awards/generate`, body)
    items.value = data
    syncPolling()
    showFeedback(category ? 'Card colocado na fila de regeneração.' : 'Cards colocados na fila de geração.')
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = false
    busyCategory.value = null
  }
}

async function sendWhatsApp(category?: VoteCategory) {
  error.value = ''
  if (category) busyCategory.value = category
  else busy.value = true
  try {
    const url = category
      ? `/admin/matches/${props.matchId}/awards/${category}/send-whatsapp`
      : `/admin/matches/${props.matchId}/awards/send-whatsapp`
    await api.post(url)
    await load()
    showFeedback(category ? 'Card colocado na fila do WhatsApp.' : 'Cards colocados na fila do WhatsApp.')
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = false
    busyCategory.value = null
  }
}

function winnerNames(item: MatchAwardImage): string {
  return item.winners.map((w) => w.name).join(' · ')
}

function whatsappLabel(status: MatchAwardImage['whatsapp_status']): string {
  switch (status) {
    case 'sent':
      return 'WhatsApp enviado'
    case 'pending':
    case 'sending':
      return 'Enviando no WhatsApp…'
    case 'failed':
      return 'Falha no WhatsApp'
    default:
      return ''
  }
}

function whatsappTone(status: MatchAwardImage['whatsapp_status']): 'success' | 'info' | 'danger' | 'neutral' {
  switch (status) {
    case 'sent':
      return 'success'
    case 'pending':
    case 'sending':
      return 'info'
    case 'failed':
      return 'danger'
    default:
      return 'neutral'
  }
}

async function shareCard(item: MatchAwardImage) {
  if (!item.image_url) return
  const title = `${VOTE_RESULT_LABELS[item.category] ?? item.category} — ${winnerNames(item)}`
  try {
    if (typeof navigator !== 'undefined' && navigator.share) {
      await navigator.share({ title, url: window.location.origin + safeUrl(item.image_url) })
      return
    }
  } catch {
    // Usuário cancelou ou navegador não suportou share.
  }
}
</script>

<template>
  <Card v-if="visible" class="p-4" data-test="award-cards">
    <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
      <div>
        <SectionLabel>Cards da Premiação</SectionLabel>
        <p class="mt-0.5 text-[12px] text-ink3">Artes comemorativas geradas para os vencedores da votação.</p>
      </div>
      <div v-if="auth.isAdmin" class="flex flex-wrap items-center gap-2">
        <BaseButton
          v-if="hasReady"
          variant="outline"
          size="sm"
          :loading="busy"
          data-test="awards-send-all"
          @click="sendWhatsApp()"
        >
          Enviar todos no WhatsApp
        </BaseButton>
        <BaseButton
          size="sm"
          :loading="busy"
          data-test="awards-generate-all"
          @click="generate()"
        >
          {{ items.length ? 'Regenerar todos' : 'Gerar cards' }}
        </BaseButton>
      </div>
    </div>

    <p v-if="error" role="alert" class="mb-3 rounded-xl bg-dangerBg px-3.5 py-2.5 text-[12.5px] font-medium text-danger">
      {{ error }}
    </p>
    <p v-if="feedback" class="mb-3 rounded-xl bg-brandSoft px-3.5 py-2.5 text-[12.5px] font-medium text-brand">
      {{ feedback }}
    </p>

    <p v-if="items.length === 0" class="text-[13px] text-ink3">
      Nenhum card gerado para esta partida ainda. Clique em "Gerar cards" para criar as artes dos vencedores.
    </p>

    <div v-else class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
      <div
        v-for="item in items"
        :key="item.id"
        class="flex flex-col overflow-hidden rounded-xl border border-border bg-surface2/40"
        :data-test="`award-card-${item.category}`"
      >
        <button
          v-if="item.status === 'ready' && item.image_url"
          type="button"
          class="group relative aspect-[3/4] w-full overflow-hidden bg-surface2 text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand"
          :aria-label="`Ampliar card ${VOTE_RESULT_LABELS[item.category] ?? item.category}`"
          @click="preview = item"
        >
          <img
            :src="safeUrl(item.image_url)"
            :alt="`${VOTE_RESULT_LABELS[item.category] ?? item.category} - ${winnerNames(item)}`"
            class="h-full w-full object-cover transition duration-200 group-hover:scale-[1.02]"
            loading="lazy"
          />
        </button>

        <div
          v-else-if="item.status === 'pending' || item.status === 'generating'"
          class="flex aspect-[3/4] w-full flex-col items-center justify-center gap-2 bg-surface2 px-3 text-center"
        >
          <span class="h-6 w-6 animate-spin rounded-full border-2 border-brand border-t-transparent" />
          <span class="text-[12px] font-semibold text-ink2">
            {{ item.status === 'generating' ? 'Gerando arte…' : 'Na fila…' }}
          </span>
        </div>

        <div
          v-else
          class="flex aspect-[3/4] w-full flex-col items-center justify-center gap-1.5 bg-dangerBg/40 px-3 text-center"
        >
          <span class="text-[12.5px] font-semibold text-danger">Falha ao gerar</span>
          <span v-if="auth.isAdmin && item.error" class="line-clamp-3 w-full break-words text-[11px] text-ink3">{{ item.error }}</span>
        </div>

        <div class="flex flex-1 flex-col gap-1.5 p-2.5">
          <div class="flex items-center gap-1.5">
            <span
              class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-md text-[11px]"
              :class="[categoryStyle(item.category).soft, categoryStyle(item.category).text]"
            >
              <NavIcon v-if="categoryStyle(item.category).icon" :name="categoryStyle(item.category).icon!" :size="12" />
              <template v-else>{{ categoryStyle(item.category).emoji }}</template>
            </span>
            <span class="truncate text-[12px] font-bold">{{ VOTE_RESULT_LABELS[item.category] ?? item.category }}</span>
          </div>
          <p class="truncate text-[11.5px] text-ink2">{{ winnerNames(item) }}</p>

          <div v-if="auth.isAdmin && whatsappLabel(item.whatsapp_status)" class="mt-0.5">
            <Badge :tone="whatsappTone(item.whatsapp_status)">{{ whatsappLabel(item.whatsapp_status) }}</Badge>
            <p v-if="item.whatsapp_status === 'failed' && item.whatsapp_error" class="mt-1 line-clamp-2 break-words text-[10.5px] text-danger">
              {{ item.whatsapp_error }}
            </p>
          </div>

          <div v-if="auth.isAdmin" class="mt-auto flex flex-wrap gap-1.5 pt-1.5">
            <button
              type="button"
              class="rounded-lg border border-border bg-surface px-2 py-1 text-[11px] font-semibold text-ink2 hover:border-brand hover:text-brand disabled:opacity-50"
              :disabled="busy || busyCategory === item.category"
              :data-test="`award-regen-${item.category}`"
              @click="generate(item.category)"
            >
              Regenerar
            </button>
            <button
              v-if="item.status === 'ready'"
              type="button"
              class="rounded-lg border border-border bg-surface px-2 py-1 text-[11px] font-semibold text-brand hover:border-brand disabled:opacity-50"
              :disabled="busy || busyCategory === item.category"
              :data-test="`award-wa-${item.category}`"
              @click="sendWhatsApp(item.category)"
            >
              {{ item.whatsapp_status === 'sent' ? 'Reenviar WA' : 'Enviar WA' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Visualização em tela cheia -->
    <div
      v-if="preview"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4"
      role="dialog"
      aria-modal="true"
      data-test="award-lightbox"
      @click.self="preview = null"
    >
      <div class="relative flex max-h-[92vh] w-full max-w-md flex-col overflow-hidden rounded-2xl bg-surface shadow-2xl">
        <div class="flex items-center justify-between border-b border-border px-4 py-3">
          <div class="min-w-0">
            <div class="truncate text-sm font-bold">{{ VOTE_RESULT_LABELS[preview.category] ?? preview.category }}</div>
            <div class="truncate text-xs text-ink2">{{ winnerNames(preview) }}</div>
          </div>
          <button
            type="button"
            class="flex h-8 w-8 items-center justify-center rounded-full bg-surface2 text-ink2 hover:text-ink"
            aria-label="Fechar visualização"
            @click="preview = null"
          >
            <NavIcon name="x" :size="14" :stroke-width="2.4" />
          </button>
        </div>
        <div class="flex-1 overflow-auto bg-black/90 p-2">
          <img
            :src="safeUrl(preview.image_url)"
            :alt="`${VOTE_RESULT_LABELS[preview.category] ?? preview.category} - ${winnerNames(preview)}`"
            class="mx-auto max-h-[70vh] w-auto rounded-lg object-contain"
          />
        </div>
        <div class="flex items-center justify-end gap-2 border-t border-border px-4 py-3">
          <button
            type="button"
            class="rounded-xl border border-border px-3.5 py-2 text-xs font-semibold text-ink2 hover:border-brand hover:text-brand"
            @click="shareCard(preview)"
          >
            Compartilhar
          </button>
          <a
            :href="safeUrl(preview.image_url)"
            :download="`card-${preview.category}.png`"
            class="rounded-xl bg-brand px-3.5 py-2 text-xs font-bold text-brandInk"
          >
            Baixar imagem
          </a>
        </div>
      </div>
    </div>
  </Card>
</template>
