<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, errorMessage } from '../../api/client'
import { feePercentToBasisPoints, formatBasisPoints } from '../../lib/charges'
import { centsToReaisInput, reaisInputToCents } from '../../lib/guests'
import { SCORE_SETTING_FIELDS, validateScoreSettings } from '../../lib/score'
import type { ScoreSettings } from '../../api/types'
import AdminLayout from '../../components/layout/AdminLayout.vue'
import BaseButton from '../../components/ui/BaseButton.vue'
import Card from '../../components/ui/Card.vue'
import SectionLabel from '../../components/ui/SectionLabel.vue'

const settings = ref<Record<string, string>>({})
const error = ref('')
const saved = ref(false)
const saving = ref(false)

// A API guarda pix_fee_bps (99); o admin edita em porcentagem (0,99).
const pixFeeInput = ref('')
const pixFeeBps = computed(() => feePercentToBasisPoints(pixFeeInput.value))

// A API guarda guest_price_cents (2500) e valida de 100 a 100000; o admin edita em reais (25,00).
const guestPriceInput = ref('')

const geminiConfigured = computed(() => settings.value.gemini_configured === 'true')
const geminiModel = computed(() => settings.value.gemini_image_model || 'gemini-2.5-flash-image')
const awardsAutoSend = computed({
  get: () => settings.value.awards_whatsapp_auto_send !== 'false',
  set: (v: boolean) => {
    settings.value.awards_whatsapp_auto_send = v ? 'true' : 'false'
  },
})

// Ficam aqui e não no template porque as chaves duplas colidem com a
// interpolação do Vue.
const templateVars = ['{{nome}}', '{{mes_referencia}}', '{{valor}}', '{{data_vencimento}}', '{{codigo_pix}}']

onMounted(async () => {
  const { data } = await api.get<Record<string, string>>('/admin/settings')
  settings.value = data
  pixFeeInput.value = formatBasisPoints(data.pix_fee_bps)
  guestPriceInput.value = centsToReaisInput(data.guest_price_cents)
})

// --- Pesos da nota (endpoint próprio, salvo separado) ---

const scoreSettings = ref<ScoreSettings | null>(null)
const scoreError = ref('')
const scoreSaved = ref(false)
const scoreSaving = ref(false)

onMounted(async () => {
  try {
    const { data } = await api.get<ScoreSettings>('/admin/score-settings')
    scoreSettings.value = data
  } catch (e) {
    scoreError.value = errorMessage(e)
  }
})

async function saveScoreSettings() {
  if (!scoreSettings.value) return
  // Campo apagado vira '' no v-model.number: não envia valor inválido.
  scoreError.value = validateScoreSettings(scoreSettings.value)
  if (scoreError.value) return
  scoreSaving.value = true
  try {
    const { data } = await api.put<ScoreSettings>('/admin/score-settings', scoreSettings.value)
    scoreSettings.value = data
    scoreSaved.value = true
    setTimeout(() => (scoreSaved.value = false), 2500)
  } catch (e) {
    scoreError.value = errorMessage(e)
  } finally {
    scoreSaving.value = false
  }
}

async function save() {
  error.value = ''
  saving.value = true
  try {
    const body = { ...settings.value }
    if (pixFeeInput.value.trim() !== '') body.pix_fee_bps = pixFeeBps.value
    if (guestPriceInput.value.trim() !== '') body.guest_price_cents = reaisInputToCents(guestPriceInput.value)
    const { data } = await api.put<Record<string, string>>('/admin/settings', body)
    settings.value = data
    pixFeeInput.value = formatBasisPoints(data.pix_fee_bps)
    guestPriceInput.value = centsToReaisInput(data.guest_price_cents)
    saved.value = true
    setTimeout(() => (saved.value = false), 2500)
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <AdminLayout>
    <template #title>Configurações</template>
    <template #subtitle>Regras de cobrança, votação, notas e convites</template>

    <div class="grid max-w-3xl gap-4">
      <Card class="px-5 py-[18px]">
        <SectionLabel>Cobrança</SectionLabel>
        <div class="mt-3 flex flex-col gap-4">
          <label class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">Dias de tolerância antes de inativar</span>
            <input v-model="settings.overdue_inactivate_days" type="number" min="0" class="field max-w-[160px]" />
            <span class="text-[11.5px] text-ink3">
              Contados após o vencimento. Com 0, o usuário é inativado no dia seguinte ao 5º dia útil.
            </span>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">Taxa do Pix repassada ao jogador (%)</span>
            <input v-model="pixFeeInput" inputmode="decimal" placeholder="0,99" class="field max-w-[160px]" aria-label="Taxa do Pix (%)" />
            <span class="text-[11.5px] text-ink3">
              Somada ao valor de cada cobrança nas próximas gerações, para o grupo receber o rateio inteiro depois da
              tarifa do Mercado Pago. Cobranças já geradas não mudam. Com 0, não há repasse.
            </span>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">Modelo da mensagem de lembrete</span>
            <textarea v-model="settings.reminder_template" rows="4" class="field h-auto py-2.5" />
            <span class="text-[11.5px] leading-relaxed text-ink3">
              Variáveis disponíveis:
              <template v-for="(variable, i) in templateVars" :key="variable">
                <code>{{ variable }}</code><span v-if="i < templateVars.length - 1">, </span>
              </template>.
              O envio é agendado para um dia útil antes do vencimento.
            </span>
          </label>
        </div>
      </Card>

      <Card class="px-5 py-[18px]">
        <SectionLabel>Participação avulsa</SectionLabel>
        <div class="mt-3 flex flex-col gap-4">
          <label class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">Valor da vaga avulsa (R$)</span>
            <input
              v-model="guestPriceInput"
              inputmode="decimal"
              placeholder="25,00"
              class="field max-w-[160px]"
              aria-label="Valor da vaga avulsa (R$)"
            />
            <span class="text-[11.5px] leading-relaxed text-ink3">
              Valor que vai para o caixa, de R$ 1,00 a R$ 1.000,00. A taxa do Pix é embutida no total que o avulso paga.
              O valor fica congelado em cada partida quando você abre a venda: mudar aqui só vale para as próximas
              aberturas.
            </span>
          </label>
        </div>
      </Card>

      <Card class="px-5 py-[18px]">
        <SectionLabel>Votação e convites</SectionLabel>
        <div class="mt-3 grid gap-4 sm:grid-cols-2">
          <div class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">Encerramento da votação</span>
            <p class="rounded-[11px] border border-border bg-surface2/60 px-3.5 py-2.5 text-sm font-medium text-ink">
              Segunda-feira às 12h (Brasília)
            </p>
            <span class="text-[11.5px] text-ink3">O resultado só aparece depois do encerramento.</span>
          </div>
          <label class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">Validade padrão do convite (dias)</span>
            <input v-model="settings.invite_valid_days" type="number" min="1" class="field" />
            <span class="text-[11.5px] text-ink3">Pode ser alterada na hora de gerar cada convite.</span>
          </label>
        </div>
      </Card>

      <Card class="px-5 py-[18px]" data-test="awards-settings">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <SectionLabel>Cards da Premiação (Gemini + WhatsApp)</SectionLabel>
          <span
            class="inline-flex items-center rounded-full px-2.5 py-0.5 text-[11px] font-semibold"
            :class="geminiConfigured ? 'bg-brandSoft text-brand' : 'bg-dangerBg text-danger'"
          >
            {{ geminiConfigured ? `Gemini ativo · ${geminiModel}` : 'GEMINI_API_KEY ausente no servidor' }}
          </span>
        </div>
        <div class="mt-3 flex flex-col gap-4">
          <label class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">ID do grupo do WhatsApp (JID)</span>
            <input
              v-model="settings.awards_whatsapp_group_jid"
              type="text"
              placeholder="120363123456789012@g.us"
              class="field max-w-md font-mono text-[13px]"
              aria-label="ID do grupo do WhatsApp"
            />
            <span class="text-[11.5px] leading-relaxed text-ink3">
              Grupo onde os cards gerados serão enviados via Evolution Go (termina com <code>@g.us</code>). Deixe vazio
              para apenas salvar os cards no app sem enviar no WhatsApp.
            </span>
          </label>
          <label class="flex items-start gap-2.5">
            <input v-model="awardsAutoSend" type="checkbox" class="mt-0.5 h-4 w-4 accent-brand" />
            <span class="text-[13px] leading-snug text-ink2">
              Enviar automaticamente no grupo do WhatsApp ao encerrar a votação
              <span class="block text-[11.5px] text-ink3">
                Regenerações manuais pelo admin nunca enviam automaticamente — você pode aprovar e enviar depois.
              </span>
            </span>
          </label>
          <label class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">Instruções extras de estilo (opcional)</span>
            <textarea
              v-model="settings.awards_prompt_extra"
              rows="3"
              maxlength="400"
              placeholder="Ex.: Uniforme verde e branco, referências à nossa pelada de quinta-feira..."
              class="field h-auto py-2.5"
            />
            <span class="text-[11.5px] text-ink3">
              Até 400 caracteres. Adicionado ao prompt do Gemini em todas as categorias.
            </span>
          </label>
        </div>
      </Card>

      <Card class="px-5 py-[18px]" data-test="score-settings">
        <SectionLabel>Pesos da nota</SectionLabel>
        <p class="mt-1.5 text-[12px] leading-relaxed text-ink3">
          Nota de 0 a 10 por partida: base + votos recebidos (fração dos votantes) + gols e assistências − perna de pau.
          Mudar os pesos <strong class="font-semibold text-ink2">não muda notas já calculadas</strong>: vale para as
          próximas apurações. Para refazer uma partida, use "Recalcular notas" no detalhe dela.
        </p>
        <div v-if="scoreSettings" class="mt-3 grid gap-4 sm:grid-cols-2">
          <label v-for="field in SCORE_SETTING_FIELDS" :key="field.key" class="flex flex-col gap-1.5">
            <span class="text-[13px] font-semibold text-ink2">{{ field.label }}</span>
            <input
              v-model.number="scoreSettings[field.key]"
              type="number"
              min="0"
              :max="field.max"
              :step="field.step"
              inputmode="decimal"
              class="field max-w-[160px]"
              :aria-label="field.label"
            />
            <span class="text-[11.5px] leading-relaxed text-ink3">{{ field.hint }}</span>
          </label>
        </div>
        <p v-else-if="!scoreError" class="mt-3 text-sm text-ink3">Carregando…</p>
        <div class="mt-4 flex flex-wrap items-center gap-3">
          <BaseButton :loading="scoreSaving" :disabled="!scoreSettings" @click="saveScoreSettings">Salvar pesos</BaseButton>
          <span v-if="scoreSaved" class="text-[13px] font-semibold text-brand">Salvo!</span>
          <span v-if="scoreError" role="alert" class="text-[13px] font-medium text-danger">{{ scoreError }}</span>
        </div>
      </Card>

      <Card class="border-info/40 bg-infoBg px-5 py-4">
        <div class="text-[13px] font-semibold text-info">Pendentes de integração</div>
        <ul class="mt-2 list-inside list-disc text-[12.5px] leading-relaxed text-ink2">
          <li>Geração automática do código PIX: aguardando a definição do provedor (BR Code próprio ou gateway).</li>
          <li>WhatsApp: os lembretes saem pela instância Evolution Go configurada no servidor — envio manual pelo app e lembrete automático de cobranças vencidas.</li>
          <li>Feriados não entram no cálculo dos dias úteis — apenas fins de semana.</li>
        </ul>
      </Card>

      <div class="flex items-center gap-3">
        <BaseButton :loading="saving" @click="save">Salvar configurações</BaseButton>
        <span v-if="saved" class="text-[13px] font-semibold text-brand">Salvo!</span>
        <span v-if="error" class="text-[13px] font-medium text-danger">{{ error }}</span>
      </div>
    </div>
  </AdminLayout>
</template>

<style scoped>
.field {
  @apply h-11 rounded-[11px] border border-border bg-bg px-3.5 text-sm text-ink outline-none focus:border-brand;
}
code {
  @apply rounded bg-surface2 px-1 py-px font-mono text-[11px] text-ink2;
}
</style>
