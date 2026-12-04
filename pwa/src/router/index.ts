import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    // Fluxo público (convite, cadastro, login)
    { path: '/convite/:token', name: 'invite', component: () => import('../views/auth/InviteView.vue'), meta: { public: true } },
    { path: '/cadastro/:token', name: 'signup', component: () => import('../views/auth/SignupView.vue'), meta: { public: true } },
    { path: '/login', name: 'login', component: () => import('../views/auth/LoginView.vue'), meta: { public: true } },
    { path: '/esqueci-minha-senha', name: 'forgot-password', component: () => import('../views/auth/ForgotPasswordView.vue'), meta: { public: true } },
    { path: '/redefinir-senha', name: 'reset-password', component: () => import('../views/auth/ResetPasswordView.vue'), meta: { public: true } },
    // Participação avulsa (sem login)
    { path: '/avulso', name: 'guest-matches', component: () => import('../views/guest/GuestMatchesView.vue'), meta: { public: true } },
    { path: '/avulso/inscricao/:id', name: 'guest-booking', component: () => import('../views/guest/GuestBookingView.vue'), meta: { public: true } },
    { path: '/votar/:token', name: 'guest-vote', component: () => import('../views/guest/GuestVoteView.vue'), meta: { public: true } },
    { path: '/bloqueado', name: 'blocked', component: () => import('../views/app/BlockedView.vue') },

    // Painel do usuário
    { path: '/', name: 'home', component: () => import('../views/app/HomeView.vue') },
    { path: '/partida', name: 'match', component: () => import('../views/app/MatchView.vue') },
    { path: '/partida/times', name: 'teams', component: () => import('../views/app/TeamsView.vue') },
    { path: '/pagamentos', name: 'payments', component: () => import('../views/app/PaymentsView.vue') },
    { path: '/historico', name: 'history', component: () => import('../views/app/HistoryView.vue') },
    { path: '/historico/:matchId', name: 'match-detail', component: () => import('../views/app/MatchDetailView.vue') },
    { path: '/ranking', name: 'ranking', component: () => import('../views/app/RankingView.vue') },
    { path: '/conquistas', name: 'achievements', component: () => import('../views/app/AchievementsView.vue') },
    { path: '/jogadores', name: 'players', component: () => import('../views/app/PlayersView.vue') },
    { path: '/perfil', name: 'profile', component: () => import('../views/app/ProfileView.vue') },

    // Painel administrativo
    { path: '/admin', name: 'admin-dashboard', component: () => import('../views/admin/DashboardView.vue'), meta: { admin: true } },
    { path: '/admin/partidas', name: 'admin-matches', component: () => import('../views/admin/MatchesView.vue'), meta: { admin: true } },
    { path: '/admin/usuarios', name: 'admin-users', component: () => import('../views/admin/UsersView.vue'), meta: { admin: true } },
    { path: '/admin/mensalidades', name: 'admin-charges', component: () => import('../views/admin/ChargesView.vue'), meta: { admin: true } },
    { path: '/admin/convites', name: 'admin-invites', component: () => import('../views/admin/InvitesView.vue'), meta: { admin: true } },
    { path: '/admin/avulsos', name: 'admin-guests', component: () => import('../views/admin/GuestsView.vue'), meta: { admin: true } },
    { path: '/admin/caixa', name: 'admin-cash', component: () => import('../views/admin/CashView.vue'), meta: { admin: true } },
    { path: '/admin/recorrencias', name: 'admin-recurring', component: () => import('../views/admin/RecurringView.vue'), meta: { admin: true } },
    { path: '/admin/votos', name: 'admin-votes', component: () => import('../views/admin/VotesView.vue'), meta: { admin: true } },
    { path: '/admin/avisos', name: 'admin-notifications', component: () => import('../views/admin/NotificationsView.vue'), meta: { admin: true } },
    { path: '/admin/configuracoes', name: 'admin-settings', component: () => import('../views/admin/SettingsView.vue'), meta: { admin: true } },

    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('../views/NotFoundView.vue') },
  ],
})

router.beforeEach(async (to) => {
  if (to.meta.public) return true

  const auth = useAuthStore()
  if (!auth.loaded) await auth.fetchMe()

  if (!auth.isLoggedIn) return { name: 'login', query: { redirect: to.fullPath } }
  if (to.name !== 'blocked' && to.name !== 'profile' && to.name !== 'payments' && !auth.isActive) {
    return { name: 'blocked' }
  }
  if (to.meta.admin && !auth.isAdmin) return { name: 'home' }
  return true
})
