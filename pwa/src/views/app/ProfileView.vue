<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, errorMessage } from '../../api/client'
import type { Charge, User } from '../../api/types'
import { useAuthStore } from '../../stores/auth'
import { useThemeStore } from '../../stores/theme'
import { formatDMY, formatMonth, formatScore, parseISODate } from '../../lib/format'
import { scoreChipClass } from '../../lib/score'
import MobileShell from '../../components/layout/MobileShell.vue'
import NavIcon from '../../components/layout/NavIcon.vue'
import Avatar from '../../components/ui/Avatar.vue'
import BaseButton from '../../components/ui/BaseButton.vue'
import Card from '../../components/ui/Card.vue'
import Modal from '../../components/ui/Modal.vue'
import SectionLabel from '../../components/ui/SectionLabel.vue'
import PushSettings from '../../components/pwa/PushSettings.vue'
import PlayerStatsSummary from '../../components/PlayerStatsSummary.vue'

const router = useRouter()
const auth = useAuthStore()
const theme = useThemeStore()

const charges = ref<Charge[]>([])
const editing = ref<'phone' | 'email' | null>(null)
const editValue = ref('')
const error = ref('')
const saving = ref(false)
const avatarInput = ref<HTMLInputElement | null>(null)
const avatarBusy = ref(false)
const avatarError = ref('')

function chooseAvatar() {
  if (!avatarBusy.value) avatarInput.value?.click()
}

async function uploadAvatar(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  avatarError.value = ''
  if (!['image/jpeg', 'image/png'].includes(file.type) || file.size > 10 * 1024 * 1024) {
    avatarError.value = 'Escolha uma foto JPG ou PNG de até 10 MB.'
    return
  }
  avatarBusy.value = true
  try {
    const form = new FormData()
    form.append('file', file)
    const { data } = await api.put<User>('/me/avatar', form)
    auth.user = data
  } catch (e) {
    avatarError.value = errorMessage(e)
  } finally {
    avatarBusy.value = false
  }
}

async function removeAvatar() {
  avatarError.value = ''
  avatarBusy.value = true
  try {
    const { data } = await api.delete<User>('/me/avatar')
    auth.user = data
  } catch (e) {
    avatarError.value = errorMessage(e)
  } finally {
    avatarBusy.value = false
  }
}

onMounted(async () => {
  await auth.fetchMe()
  const { data } = await api.get<Charge[]>('/charges/me')
  charges.value = data ?? []
})

const recentScores = computed(() => auth.stats?.recent_scores ?? [])

const memberSince = computed(() => {
  if (!auth.user) return ''
  const d = parseISODate(auth.user.created_at.slice(0, 10))
  const months = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez']
  return `Desde ${months[d.getMonth()]}/${d.getFullYear()}`
})

function startEdit(field: 'phone' | 'email') {
  editing.value = field
  editValue.value = field === 'phone' ? (auth.user?.phone ?? '') : (auth.user?.email ?? '')
  error.value = ''
}

async function saveEdit() {
  if (!editing.value) return
  saving.value = true
  error.value = ''
  try {
    await api.patch('/me', { [editing.value]: editValue.value })
    await auth.fetchMe()
    editing.value = null
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    saving.value = false
  }
}

function chargeBadge(charge: Charge) {
  switch (charge.status) {
    case 'paid':
    case 'manual_paid':
      return { cls: 'bg-brandSoft text-brand', label: `Pago${charge.paid_at ? ' · ' + formatDMY(charge.paid_at.slice(0, 10)).slice(0, 5) : ''}` }
    case 'overdue':
      return { cls: 'bg-dangerBg text-danger', label: 'Vencida' }
    case 'exempt':
      return { cls: 'bg-surface2 text-ink2', label: 'Isento' }
    case 'cancelled':
      return { cls: 'bg-surface2 text-ink2', label: 'Cancelada' }
    default:
      return { cls: 'bg-warnBg text-warn', label: 'Aguardando' }
  }
}

async function logout() {
  await auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <MobileShell>
    <template #header>
      <div class="flex items-center gap-4">
        <button type="button" class="group relative shrink-0 rounded-full focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-white disabled:opacity-60" :aria-label="auth.user?.avatar_url ? 'Trocar foto de perfil' : 'Adicionar foto de perfil'" :disabled="avatarBusy" @click="chooseAvatar">
          <Avatar :name="auth.user?.name ?? ''" :url="auth.user?.avatar_url" color="#2EE07C" size="lg" ring />
          <span class="absolute -bottom-1 -right-1 flex h-7 w-7 items-center justify-center rounded-full border-2 border-white bg-brand text-brandInk shadow" aria-hidden="true">
            <NavIcon name="camera" :size="15" :stroke-width="2" />
          </span>
        </button>
        <div>
          <div class="text-[22px] font-bold">{{ auth.user?.name }}</div>
          <div class="mt-1.5 flex flex-wrap gap-[7px]">
            <span class="rounded-full bg-lime/15 px-2.5 py-[3px] text-[11.5px] font-semibold text-lime">● Ativo</span>
            <span class="rounded-full bg-white/10 px-2.5 py-[3px] text-[11.5px] font-semibold text-white/80">
              {{ auth.isAdmin ? 'Admin' : 'Jogador' }}
            </span>
            <span class="rounded-full bg-white/10 px-2.5 py-[3px] text-[11.5px] font-semibold text-white/80">
              {{ memberSince }}
            </span>
          </div>
        </div>
      </div>
    </template>

    <div class="flex flex-col gap-3.5 px-4 pt-4 lg:mx-auto lg:max-w-3xl lg:px-0 lg:pt-0">
      <input ref="avatarInput" type="file" accept="image/jpeg,image/png" class="sr-only" aria-label="Escolher foto de perfil" @change="uploadAvatar" />
      <!-- Cabeçalho desktop -->
      <div class="hidden items-center gap-5 lg:flex">
        <button type="button" class="group relative shrink-0 rounded-full focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-brand disabled:opacity-60" :aria-label="auth.user?.avatar_url ? 'Trocar foto de perfil' : 'Adicionar foto de perfil'" :disabled="avatarBusy" @click="chooseAvatar">
          <Avatar :name="auth.user?.name ?? ''" :url="auth.user?.avatar_url" color="#2EE07C" size="lg" ring />
          <span class="absolute -bottom-1 -right-1 flex h-7 w-7 items-center justify-center rounded-full border-2 border-surface bg-brand text-brandInk shadow" aria-hidden="true">
            <NavIcon name="camera" :size="15" :stroke-width="2" />
          </span>
        </button>
        <div>
          <div class="text-2xl font-extrabold">{{ auth.user?.name }}</div>
          <div class="mt-1.5 flex flex-wrap gap-[7px]">
            <span class="rounded-full bg-brandSoft px-2.5 py-[3px] text-[11.5px] font-semibold text-brand">● Ativo</span>
            <span class="rounded-full bg-surface2 px-2.5 py-[3px] text-[11.5px] font-semibold text-ink2">
              {{ auth.isAdmin ? 'Admin' : 'Jogador' }}
            </span>
            <span class="rounded-full bg-surface2 px-2.5 py-[3px] text-[11.5px] font-semibold text-ink2">
              {{ memberSince }}
            </span>
          </div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-ink3">
        <span>{{ avatarBusy ? 'Enviando foto…' : auth.user?.avatar_url ? 'Toque na foto para trocar' : 'Toque no círculo para adicionar foto' }}</span>
        <button v-if="auth.user?.avatar_url" type="button" class="font-semibold text-danger disabled:opacity-50" :disabled="avatarBusy" @click="removeAvatar">Remover foto</button>
        <p v-if="avatarError" role="alert" class="w-full font-medium text-danger">{{ avatarError }}</p>
      </div>

      <!-- Estatísticas e notas -->
      <Card class="p-4">
        <div class="mb-3 flex items-center justify-between gap-2">
          <SectionLabel>Suas estatísticas</SectionLabel>
          <div class="flex flex-wrap items-center justify-end gap-x-3 gap-y-1">
            <router-link to="/conquistas" class="inline-flex items-center gap-1 text-[12.5px] font-semibold text-brand hover:underline" data-test="profile-achievements-link">
              <NavIcon name="medal" :size="14" />
              Ver conquistas
            </router-link>
            <router-link to="/ranking" class="inline-flex items-center gap-1 text-[12.5px] font-semibold text-brand hover:underline" data-test="profile-ranking-link">
              <NavIcon name="trophy" :size="14" />
              Ver ranking
            </router-link>
          </div>
        </div>
        <PlayerStatsSummary :stats="auth.stats" />
        <div class="mt-4 border-t border-border pt-3" data-test="recent-scores">
          <div class="text-[12px] font-semibold text-ink2">Últimas notas</div>
          <div v-if="recentScores.length" class="mt-2 flex flex-wrap gap-2">
            <router-link
              v-for="item in recentScores"
              :key="item.match_id"
              :to="{ name: 'match-detail', params: { matchId: item.match_id } }"
              class="inline-flex items-center gap-1.5 rounded-[9px] px-2.5 py-1 text-[12.5px] font-semibold hover:brightness-95 focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand"
              :class="scoreChipClass(item.score)"
              :aria-label="`Nota ${formatScore(item.score)} na partida de ${formatDMY(item.match_date)}`"
            >
              <span class="font-normal opacity-75">{{ formatDMY(item.match_date).slice(0, 5) }}</span>
              <span class="font-condensed text-[15px] font-bold">{{ formatScore(item.score) }}</span>
            </router-link>
          </div>
          <p v-else class="mt-1.5 text-[12.5px] text-ink3">Ainda sem notas. Elas aparecem quando a votação de uma partida encerra.</p>
        </div>
      </Card>

      <div class="grid gap-3.5 lg:grid-cols-2">
        <!-- Contato -->
        <Card class="px-4 py-1.5">
          <div class="flex items-center gap-3 border-b border-border py-[11px]">
            <NavIcon name="chat" :size="17" class="text-ink3" />
            <div class="flex-1">
              <div class="text-[11.5px] text-ink3">WhatsApp</div>
              <div class="text-sm font-medium">{{ auth.user?.phone || '—' }}</div>
            </div>
            <button type="button" class="text-[12.5px] font-semibold text-brand" @click="startEdit('phone')">Editar</button>
          </div>
          <div class="flex items-center gap-3 py-[11px]">
            <NavIcon name="mail" :size="17" class="text-ink3" />
            <div class="flex-1">
              <div class="text-[11.5px] text-ink3">E-mail</div>
              <div class="text-sm font-medium">{{ auth.user?.email }}</div>
            </div>
            <button type="button" class="text-[12.5px] font-semibold text-brand" @click="startEdit('email')">Editar</button>
          </div>
        </Card>

        <!-- Tema -->
        <Card class="flex items-center justify-between px-4 py-3.5">
          <span class="text-sm font-medium">Modo escuro</span>
          <button
            type="button"
            class="relative h-7 w-12 rounded-full transition-colors"
            :class="theme.theme === 'dark' ? 'bg-brand' : 'bg-surface2 border border-border'"
            role="switch"
            :aria-checked="theme.theme === 'dark'"
            @click="theme.toggle()"
          >
            <span
              class="absolute top-1 h-5 w-5 rounded-full bg-white shadow transition-all"
              :class="theme.theme === 'dark' ? 'left-6' : 'left-1'"
            />
          </button>
        </Card>
      </div>

      <PushSettings />

      <!-- Pagamentos -->
      <Card class="p-4">
        <SectionLabel>Pagamentos</SectionLabel>
        <div class="mt-2 flex flex-col">
          <div
            v-for="(charge, i) in charges.slice(0, 6)"
            :key="charge.id"
            class="flex items-center justify-between py-2"
            :class="i < Math.min(charges.length, 6) - 1 ? 'border-b border-border' : ''"
          >
            <span class="text-[13.5px] font-medium">{{ formatMonth(charge.reference_month) }}</span>
            <span class="inline-flex rounded-full px-2.5 py-[3px] text-[11px] font-semibold" :class="chargeBadge(charge).cls">
              {{ chargeBadge(charge).label }}
            </span>
          </div>
          <p v-if="charges.length === 0" class="pt-2 text-sm text-ink3">Nenhuma cobrança até agora.</p>
        </div>
      </Card>

      <router-link
        v-if="auth.isAdmin"
        to="/admin"
        class="flex h-[50px] items-center justify-center gap-2 rounded-[13px] border-[1.5px] border-info text-[15px] font-bold text-info"
      >
        <NavIcon name="grid" :size="16" />
        Painel administrativo
      </router-link>

      <button type="button" class="py-2 text-center text-[13.5px] font-semibold text-danger" @click="logout">
        Sair da conta
      </button>
    </div>

    <Modal :open="editing !== null" :title="editing === 'phone' ? 'Editar WhatsApp' : 'Editar e-mail'" @close="editing = null">
      <form class="flex flex-col gap-4" @submit.prevent="saveEdit">
        <input
          v-model="editValue"
          :type="editing === 'email' ? 'email' : 'tel'"
          class="h-[50px] rounded-xl border border-border bg-bg px-4 text-[15px] text-ink outline-none focus:border-brand"
          required
        />
        <p v-if="error" class="text-[13px] font-medium text-danger">{{ error }}</p>
        <BaseButton size="lg" :loading="saving" @click="saveEdit">Salvar</BaseButton>
      </form>
    </Modal>
  </MobileShell>
</template>
