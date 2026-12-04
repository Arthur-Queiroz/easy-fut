<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, errorMessage } from '../../api/client'
import type { ActivePlayer, ProfilePreviewPerson } from '../../api/types'
import { normalizeSearch } from '../../lib/search'
import MobileShell from '../../components/layout/MobileShell.vue'
import NavIcon from '../../components/layout/NavIcon.vue'
import MemberProfileModal from '../../components/MemberProfileModal.vue'
import Avatar from '../../components/ui/Avatar.vue'
import Badge from '../../components/ui/Badge.vue'
import Card from '../../components/ui/Card.vue'
import EmptyState from '../../components/ui/EmptyState.vue'

const players = ref<ActivePlayer[]>([])
const loading = ref(true)
const error = ref('')
const search = ref('')
const selected = ref<ProfilePreviewPerson | null>(null)

const filtered = computed(() => {
  const q = normalizeSearch(search.value)
  if (!q) return players.value
  return players.value.filter((p) => normalizeSearch(p.name).includes(q))
})

function memberSince(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleDateString('pt-BR', { month: 'short', year: 'numeric' }).replace('.', '')
}

function openProfile(player: ActivePlayer) {
  selected.value = {
    user_id: player.id,
    name: player.name,
    avatar_color: player.avatar_color,
    avatar_url: player.avatar_url,
    kind: 'member',
  }
}

onMounted(async () => {
  try {
    const { data } = await api.get<ActivePlayer[]>('/players')
    players.value = data
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <MobileShell>
    <div class="mx-auto flex w-full max-w-[1100px] flex-col gap-4 px-4 pb-6 pt-3.5 lg:px-8 lg:py-8">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 class="text-[22px] font-bold tracking-[-0.02em] lg:text-[28px] lg:font-extrabold">Jogadores</h1>
          <p class="mt-0.5 text-[13px] text-ink2 lg:text-sm">
            Mensalistas ativos do grupo · toque em um jogador para ver perfil, estatísticas e conquistas
          </p>
        </div>
        <span
          v-if="!loading && !error"
          class="inline-flex items-center rounded-full bg-brandSoft px-3 py-1 text-[12.5px] font-semibold text-brand"
          data-test="players-count"
        >
          {{ players.length }} {{ players.length === 1 ? 'ativo' : 'ativos' }}
        </span>
      </div>

      <div class="relative max-w-sm">
        <NavIcon name="search" :size="16" class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-ink3" />
        <input
          v-model="search"
          type="search"
          placeholder="Buscar jogador pelo nome…"
          aria-label="Buscar jogador"
          data-test="players-search"
          class="h-11 w-full rounded-[12px] border border-border bg-surface pl-10 pr-3.5 text-sm text-ink outline-none focus:border-brand"
        />
      </div>

      <p v-if="error" role="alert" class="rounded-xl bg-dangerBg px-4 py-3 text-sm font-medium text-danger">
        {{ error }}
      </p>

      <div v-else-if="loading" class="grid gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
        <Card v-for="i in 6" :key="i" class="flex items-center gap-3 p-3.5">
          <div class="h-11 w-11 shrink-0 animate-pulse rounded-full bg-surface2" />
          <div class="flex-1 space-y-2">
            <div class="h-3.5 w-32 animate-pulse rounded bg-surface2" />
            <div class="h-3 w-20 animate-pulse rounded bg-surface2" />
          </div>
        </Card>
      </div>

      <EmptyState
        v-else-if="filtered.length === 0"
        title="Nenhum jogador encontrado"
        :subtitle="search ? 'Tente buscar por outro nome.' : 'Nenhum mensalista ativo no momento.'"
      />

      <div v-else class="grid gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
        <button
          v-for="player in filtered"
          :key="player.id"
          type="button"
          :aria-label="`Ver perfil de ${player.name}`"
          :data-test="`player-card-${player.id}`"
          class="group flex items-center gap-3 rounded-2xl border border-border bg-surface p-3.5 text-left transition hover:border-brand focus-visible:outline focus-visible:outline-2 focus-visible:outline-brand"
          @click="openProfile(player)"
        >
          <Avatar :name="player.name" :color="player.avatar_color" :url="player.avatar_url" size="md" />
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-1.5">
              <span class="truncate text-[14.5px] font-semibold text-ink group-hover:text-brand">{{ player.name }}</span>
              <Badge v-if="player.role === 'admin'" tone="success">Admin</Badge>
            </div>
            <div v-if="memberSince(player.created_at)" class="mt-0.5 text-[12px] text-ink3">
              No grupo desde {{ memberSince(player.created_at) }}
            </div>
          </div>
        </button>
      </div>
    </div>

    <MemberProfileModal :person="selected" @close="selected = null" />
  </MobileShell>
</template>
