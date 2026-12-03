<script setup lang="ts">
// Destaque de conquista nova: ao abrir o app (uma vez por carga e por usuário),
// busca `/me/achievements` e, se houver desbloqueios não vistos, mostra um
// modal. Fechar ou ir para "Minhas conquistas" marca tudo como visto. Só em
// telas do jogador ativo; falha de rede nunca bloqueia a interface.
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchMyAchievements, markAchievementsSeen } from '../api/achievements'
import { useAuthStore } from '../stores/auth'
import { achievementTitle, buildHighlight, type Highlight } from '../lib/achievements'
import BaseButton from './ui/BaseButton.vue'
import Modal from './ui/Modal.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const highlight = ref<Highlight | null>(null)
const open = ref(false)
let checkedFor: string | null = null

// Telas sem o destaque: públicas, admin, bloqueado e 404.
const SKIP_ROUTES = new Set(['blocked', 'not-found'])

const eligible = computed(
  () =>
    !!route.name &&
    !route.meta.public &&
    !route.meta.admin &&
    !SKIP_ROUTES.has(String(route.name)) &&
    auth.isLoggedIn &&
    auth.isActive &&
    auth.user?.kind !== 'guest',
)

watch(
  [eligible, () => auth.user?.id],
  async ([ok, userId]) => {
    if (!ok || !userId || checkedFor === userId) return
    checkedFor = userId
    try {
      const data = await fetchMyAchievements()
      const h = buildHighlight(data.unseen ?? [], data.unlocked_count ?? 0)
      if (h && auth.user?.id === userId) {
        highlight.value = h
        open.value = true
      }
    } catch {
      // Sem destaque desta vez; não atrapalha o uso do app.
    }
  },
  { immediate: true },
)

function close() {
  if (!open.value) return
  open.value = false
  markAchievementsSeen().catch(() => {})
}

function goToAchievements() {
  close()
  router.push({ name: 'achievements' })
}
</script>

<template>
  <Modal :open="open && highlight !== null" :title="highlight?.title ?? ''" @close="close">
    <div v-if="highlight" class="flex flex-col items-center text-center" data-test="achievement-highlight" :data-kind="highlight.kind">
      <template v-if="highlight.kind === 'single'">
        <span class="flex h-24 w-24 items-center justify-center rounded-full bg-brandSoft text-[52px]" aria-hidden="true">{{ highlight.items[0].emoji }}</span>
        <p class="mt-3 text-sm text-ink2">{{ highlight.subtitle }}</p>
        <p class="mt-1 break-words text-[20px] font-extrabold leading-tight text-ink" data-test="highlight-item">{{ achievementTitle(highlight.items[0]) }}</p>
      </template>

      <template v-else-if="highlight.kind === 'backfill'">
        <span class="flex h-24 w-24 items-center justify-center rounded-full bg-brandSoft text-[52px]" aria-hidden="true">🏅</span>
        <p class="mt-3 text-[15px] font-semibold text-ink" data-test="highlight-subtitle">{{ highlight.subtitle }}</p>
        <p class="mt-1 text-[13px] text-ink2">Contamos as partidas que você já jogou: presença, títulos, gols e notas.</p>
      </template>

      <template v-else>
        <p class="text-sm text-ink2">{{ highlight.subtitle }}</p>
        <ul class="mt-3 flex w-full flex-col gap-1.5 text-left">
          <li
            v-for="item in highlight.items"
            :key="`${item.key}:${item.level}`"
            class="flex min-w-0 items-center gap-3 rounded-xl bg-surface2 px-3 py-2"
            data-test="highlight-item"
          >
            <span class="text-[24px]" aria-hidden="true">{{ item.emoji }}</span>
            <span class="min-w-0 flex-1 break-words text-[14px] font-semibold text-ink">{{ achievementTitle(item) }}</span>
          </li>
        </ul>
      </template>

      <BaseButton class="mt-5 w-full" data-test="highlight-cta" @click="goToAchievements">Ver minhas conquistas</BaseButton>
      <button type="button" class="mt-2 py-1.5 text-[13px] font-semibold text-ink3 hover:text-ink2" @click="close">Depois</button>
    </div>
  </Modal>
</template>
