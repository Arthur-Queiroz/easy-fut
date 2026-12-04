# Cards comemorativos da votação (Gemini + WhatsApp)

> Status: **aprovada e implementada** · 2026-12-03
> Decisões alinhadas com o Arthur em 2026-12-03. Abrange API, PWA e `vps-infra`.

## 1. Objetivo

Ao encerrar a votação semanal de uma partida, gerar automaticamente imagens comemorativas (cards) para os vencedores de cada categoria votada usando a API do Gemini, salvá-las no registro da partida para visualização/download na PWA e enviá-las automaticamente no grupo de WhatsApp do fut via Evolution Go.

## 2. Decisões fechadas

- **Escopo por partida:** 1 imagem por categoria que teve vencedor (até 5 cards: `top_scorer`/MVP, `best_defender`, `best_passer`, `worst_player`/Perna de Pau e `best_goal`). Categorias sem votos (ex.: `best_goal`, que é opcional) são puladas.
- **Foto de referência (avatar):** quando o vencedor possui foto de perfil (`users.avatar_url`), o arquivo local do avatar (`MediaDir/avatars/...`) é enviado como imagem de referência ao Gemini. Quando não possui avatar, gera-se uma arte estilizada sem rosto real (silhueta/camisa/troféu com o nome).
- **Empates:** 1 imagem única por categoria reunindo todos os vencedores empatados juntos (nomes exibidos juntos e todos os avatares disponíveis enviados como referência).
- **Estilo e formato:** card/pôster esportivo moderno (estilo premiação de futebol/FIFA), em formato retrato (`3:4`), textos em português (categoria, nome(s) do(s) vencedor(es), data da partida). Tom épico nas 4 categorias positivas e tom bem-humorado/zoeira leve em `worst_player` (Perna de Pau).
- **Registro na PWA:** seção dedicada **"Cards da Premiação"** em `MatchDetailContent.vue` (junto ao resultado da votação, visível para membros ativos quando `status = 'finished'`), com visualização em tela cheia, download/compartilhamento e, para o admin, ações de **gerar/regenerar** (por categoria ou para a partida toda) e **enviar/reenviar no WhatsApp**.
- **WhatsApp (Evolution Go):** envio das imagens para o **grupo de WhatsApp do fut**, cujo JID (`...@g.us`) é configurado em **Admin → Configurações**.
- **Gatilho do WhatsApp:** envio automático assim que cada imagem da primeira geração (encerramento da votação) fica pronta, controlado por uma chave liga/desliga em **Admin → Configurações** (`awards_whatsapp_auto_send`). Regenerações manuais pelo admin **não** disparam envio automático (evita spam no grupo); o admin clica em "Enviar/Reenviar no WhatsApp" quando aprovar.
- **Modelo e configuração Gemini:** chave em variável de ambiente `GEMINI_API_KEY` (nunca no banco nem no browser), modelo configurável em `GEMINI_IMAGE_MODEL` com padrão **`gemini-2.5-flash-image`** (modelo mais simples/econômico com geração de imagem + entrada multimodal de avatar). Campo opcional de "instruções extras de estilo" em **Admin → Configurações**.
- **Deploy e testes em produção:** deploy feito via **PR com merge na `main`**, acionando o CI/CD (`.github/workflows/ci.yml` → `release-api` → `release-web` via `deployctl`). Validação E2E no navegador em **`https://fut.devarthur.com.br`** após o deploy.

## 3. Arquitetura e fluxo

```text
Encerramento da votação (admin handleCloseVoting OU cron closeExpiredVoting)
  │
  └─▶ Enfileira registros em match_award_images (status = 'pending', auto_send = setting)
        (não bloqueia a resposta HTTP nem o fechamento da votação)

Worker cron (a cada 1 min, com lock/claim atômico)
  ├─ 1. Geração (status = 'pending'):
  │     - Carrega partida, vencedores da categoria e avatares locais em disco
  │     - Monta prompt (pacote de domínio internal/awards)
  │     - Chama Gemini REST API (generateContent, responseModalities: ["IMAGE"], aspectRatio: "3:4")
  │     - Salva PNG/JPEG em MediaDir/awards/{matchID}/{uuid}.{ext}
  │     - Atualiza registro para status = 'ready' (ou 'failed' após até 3 tentativas)
  │
  └─ 2. Envio WhatsApp (status = 'ready' AND whatsapp_status = 'pending'):
        - Verifica se há JID configurado e se EvolutionSender está ativo
        - Lê a imagem do disco e envia em base64 via POST /send/media (com caption em PT-BR)
        - Espaçamento curto (~2s) entre envios da mesma partida para evitar rate-limit/desordem
        - Marca whatsapp_status = 'sent' (com provider_message_id) ou 'failed' (com erro)
```

### Sem configuração externa
- **Sem `GEMINI_API_KEY`:** `awards.Generator` usa um stub desabilitado (`DisabledGenerator`); o job não gera imagens (ou marca como indisponível se acionado manualmente pelo admin, devolvendo erro claro). Testes automatizados sempre usam mock, nunca chamam a rede.
- **Sem `EVOLUTION_API_URL` / `EVOLUTION_API_KEY`:** `LogSender` registra o envio de mídia apenas no log, mantendo o fluxo testável ponta a ponta.
- **Sem `awards_whatsapp_group_jid` ou `awards_whatsapp_auto_send = false`:** as imagens são geradas normalmente e ficam com `whatsapp_status = 'skipped'`, podendo ser enviadas manualmente depois.

## 4. Domínio (`api/internal/awards`) — TDD primeiro

Seguindo `.agents/specs/design/2026-10-19-dominio-e-tdd.md`, as regras puras ficam em `api/internal/awards` (Go puro, sem `store`, `api`, `net/http` ou `pgx`):

- `BuildPrompt(input PromptInput) string`: gera o prompt determinístico em português/inglês estruturado por categoria:
  - `top_scorer`: MVP da Partida (dourado/épico, troféu, luzes de estádio)
  - `best_defender`: Melhor Defensor (escudo/muralha, azul/prata, pose heroica)
  - `best_passer`: Melhores Passes (maestro, linhas de passe luminosas, verde/turquesa)
  - `best_goal`: Melhor Gol (golaço, bola em chamas/efeito cinemático, laranja/dourado)
  - `worst_player`: Perna de Pau (tom bem-humorado/zoeira leve de pelada, chuteira trocada/bola na lua/placa cômica, sem ofensa pesada)
  - Inclui instruções explícitas para: usar o(s) rosto(s) da(s) foto(s) de referência quando fornecidas; quando não houver foto, criar personagem estilizado/camisa sem rosto real; no empate, compor todos os vencedores no mesmo pôster; anexar `ExtraInstructions` (se preenchido nas configurações).
- `BuildCaption(input CaptionInput) string`: legenda curta para o WhatsApp (ex.: `🏆 *MVP da Partida* (03/12)\nJoão Silva — 6 votos`).
- `ValidateGroupJID(jid string) (string, error)`: valida JID de grupo do WhatsApp (`<digitos ou digitos-digitos>@g.us`) ou string vazia para desativar.
- `ValidatePromptExtra(text string) error`: limite de tamanho (ex.: até 400 caracteres) para instruções extras.
- `CanGenerateForMatch(matchStatus string) error`: só permite gerar/regenerar para partidas `finished` (`ErrMatchNotFinished`).

## 5. Banco de dados (Migration `022_match_award_images.sql`, aditiva)

```sql
create table match_award_images (
    id                  uuid primary key default gen_random_uuid(),
    match_id            uuid not null references matches (id) on delete cascade,
    category            text not null check (category in ('top_scorer', 'best_defender', 'best_passer', 'worst_player', 'best_goal')),
    winners_json        jsonb not null default '[]'::jsonb,
    status              text not null default 'pending' check (status in ('pending', 'generating', 'ready', 'failed')),
    image_url           text not null default '',
    mime_type           text not null default '',
    model               text not null default '',
    attempts            int not null default 0,
    error               text not null default '',
    whatsapp_status     text not null default 'skipped' check (whatsapp_status in ('pending', 'sent', 'failed', 'skipped')),
    whatsapp_sent_at    timestamptz,
    whatsapp_message_id text not null default '',
    whatsapp_error      text not null default '',
    created_at          timestamptz not null default now(),
    updated_at          timestamptz not null default now(),
    unique (match_id, category)
);

create index idx_match_award_images_pending on match_award_images (status, updated_at) where status in ('pending', 'generating');
create index idx_match_award_images_wa_pending on match_award_images (whatsapp_status, updated_at) where status = 'ready' and whatsapp_status = 'pending';

insert into settings (key, value) values
    ('awards_whatsapp_group_jid', ''),
    ('awards_whatsapp_auto_send', 'true'),
    ('awards_prompt_extra', '')
on conflict (key) do nothing;
```

Notas:
- `unique (match_id, category)` garante 1 card ativo por categoria por partida. Ao regenerar, atualiza a linha (`status = 'pending'`, `attempts = 0`, `error = ''`, `whatsapp_status = 'skipped'`), e ao gravar a nova imagem remove o arquivo antigo do disco.
- Os arquivos ficam em `MediaDir/awards/{matchID}/{uuid}.{ext}` e são servidos via rota autenticada `/api/awards/files/{matchId}/{filename}`.

## 6. Integrações externas

### 6.1 Gemini (`api/internal/gemini`)
- Cliente HTTP fino (`net/http`, timeout 60s) chamando:
  `POST https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent`
  com header `x-goog-api-key: {GEMINI_API_KEY}`.
- Payload:
  - `contents[0].parts`: primeiro o texto do prompt, seguido de 0..N partes `inlineData` (`mimeType` + `data` em base64) correspondentes aos avatares dos vencedores que possuem foto.
  - `generationConfig`: `responseModalities: ["IMAGE"]` e `imageConfig: { aspectRatio: "3:4" }`.
- Resposta: extrai o primeiro `inlineData` de imagem (`mimeType` + `data` base64), decodifica e valida que é PNG/JPEG/WebP válido antes de gravar no disco.

### 6.2 Evolution Go (`api/internal/notify`)
- Estender `notify.Sender` (ou adicionar interface `MediaSender` implementada por `EvolutionSender` e `LogSender`):
  - `SendMedia(recipient, mediaBase64, mimeType, filename, caption string) (string, error)`
  - Chama `POST {baseURL}/send/media` com header `apikey: {apiKey}` e body JSON:
    ```json
    {
      "number": "120363...@g.us",
      "mediatype": "image",
      "mimetype": "image/png",
      "media": "<base64>",
      "caption": "...",
      "filename": "mvp-2026-12-03.png"
    }
    ```
  - Timeout maior para upload de imagem (30s).
  - Opcionalmente, método `ListGroups() ([]Group, error)` (se disponível na versão do Evolution Go na VPS) ou fallback gracioso para entrada manual do JID na tela de configurações.

## 7. Contratos HTTP

### Rotas de leitura / arquivo
- `GET /api/matches/{id}/awards` (`requireAuth` + `requireActive`): lista os `MatchAwardImage` da partida (só expõe quando `match.status = 'finished'`; para não-admin, omite detalhes internos de erro técnico).
- `GET /api/awards/files/{matchId}/{filename}` (`requireAuth`): serve o arquivo físico de `MediaDir/awards/{matchId}/{filename}` (mesmo padrão de segurança de `/api/media/files/...`).

### Rotas administrativas (`requireAuth` + `requireActive` + `requireAdmin`)
- `POST /api/admin/matches/{id}/awards/generate`: enfileira geração (ou regeneração) de todas as categorias com vencedor da partida `finished` (aceita opcional `{"category": "top_scorer"}` para regenerar apenas uma categoria). Não dispara auto-send no WhatsApp quando é regeneração manual (ou aceita `send_whatsapp: false` por padrão).
- `POST /api/admin/matches/{id}/awards/{category}/send-whatsapp`: enfileira (ou envia) o card já `ready` daquela categoria no grupo configurado (`whatsapp_status = 'pending'`).
- `POST /api/admin/matches/{id}/awards/send-whatsapp`: enfileira envio no WhatsApp de todos os cards `ready` da partida.
- Configurações em `GET/PUT /api/admin/settings` (reaproveitando o endpoint existente de `/admin/configuracoes`):
  - `awards_whatsapp_group_jid` (string)
  - `awards_whatsapp_auto_send` (`"true"` / `"false"`)
  - `awards_prompt_extra` (string, opcional, até 400 chars)
  - Campo informativo somente leitura `gemini_configured` (bool) para a PWA avisar se `GEMINI_API_KEY` está configurada no servidor.

## 8. Interface PWA

1. **Detalhe da partida (`MatchDetailContent.vue`):**
   - Novo componente `MatchAwardCards.vue` exibido quando `match.status === 'finished'` logo junto ao bloco de resultado da votação.
   - Grid responsivo (2 colunas no mobile, 3–5 no desktop) com os cards em proporção `3:4`:
     - Estado `ready`: exibe a imagem, badge da categoria, nome(s) do(s) vencedor(es), clique abre lightbox em tela cheia com botão **Baixar** e **Compartilhar** (Web Share API quando suportado).
     - Estado `pending` / `generating`: card com skeleton/loader ("Gerando card...") e polling leve (ex.: a cada 5s enquanto houver card pendente).
     - Estado `failed`: visível para o admin com mensagem curta e botão **Tentar novamente**.
   - **Ações do admin no bloco:**
     - Botão **"Gerar cards"** (quando ainda não existem, útil inclusive para partidas antigas já `finished`) ou **"Regenerar todos"**.
     - Em cada card: botão discreto **Regenerar** e **Enviar/Reenviar no WhatsApp** (com badge de status do WhatsApp: enviado / na fila / falha).
2. **Admin → Configurações (`AdminSettingsView.vue`):**
   - Nova seção **"Cards da Premiação (Gemini + WhatsApp)"**:
     - Status da integração Gemini (`Configurado` / `GEMINI_API_KEY ausente`).
     - Campo **ID do grupo do WhatsApp** (`120363...@g.us`) com explicação curta de formato.
     - Switch **Enviar cards automaticamente no grupo ao encerrar votação**.
     - Textarea opcional **Instruções extras de estilo** (ex.: nome do grupo, cores da camisa, piadas internas).

## 9. Variáveis de ambiente, `vps-infra` e Deploy

### Novas variáveis da API
Documentar em `api/.env.example`, carregar em `api/internal/config/config.go` e adicionar em `vps-infra` (`apps/fut-app.yaml` + `/var/lib/vps-apps/fut-app/secrets.env`) **antes do merge**:

- `GEMINI_API_KEY` (`fromSecret` no `vps-infra`)
- `GEMINI_IMAGE_MODEL` (opcional, padrão `gemini-2.5-flash-image`)

### Pipeline de Deploy (CI/CD)
1. Implementar API (TDD no domínio `internal/awards`, testes de banco com `bash scripts/test-db.sh`, `gofmt -l .`, `go vet ./...`) e PWA (`npm test`, `npm run build`), atualizando `.agents/specs/BUSINESS_RULES.md` no mesmo PR.
2. Garantir `GEMINI_API_KEY` configurada no `vps-infra` / VPS antes da publicação.
3. Abrir PR e fazer **merge na `main`**, acionando `.github/workflows/ci.yml`:
   - `api-backend`, `api-compose`, `pwa-frontend`, `pwa-compose`
   - `release-api` (publica imagem no GHCR e faz deploy via `deployctl`)
   - `release-web` (aguarda `release-api` e publica a PWA)
4. Acompanhar o GitHub Actions até confirmar deploy concluído e `/api/healthz` saudável.

### Validação no navegador (`https://fut.devarthur.com.br`)
Após o deploy em produção, validar diretamente no navegador na aba `https://fut.devarthur.com.br`:
1. Login como admin → abrir **Admin → Configurações**: confirmar indicador do Gemini ativo, salvar `awards_whatsapp_group_jid` (pode testar primeiro com auto-send desligado ou grupo de testes) e instruções extras.
2. Abrir uma partida `finished` no histórico → clicar em **"Gerar cards"** (ou gerar 1 categoria) → acompanhar o status `pending → generating → ready` → validar renderização do card em tela cheia e download.
3. Testar envio manual para o WhatsApp no card gerado e confirmar entrega da imagem + legenda no grupo via Evolution Go.
4. Confirmar responsividade mobile/desktop e ausência de erros no console ou na API.
