# Conquistas (gamificação)

> Status: **aprovada e em implementação** · 2026-12-03
> Decisões tomadas com o Arthur em 2026-12-03. Abrange API e PWA.

## 1. Objetivo

Deixar o Easy Fut mais gamificado: conquistas desbloqueadas pelo que o
jogador faz nas partidas (presença, títulos da votação, gols, notas), com a
área **Minhas conquistas** e destaque quando surge uma nova.

## 2. Decisões

- **Níveis** bronze, prata e ouro, com números pensados para futebol
  **semanal** (~45 partidas/ano): bronze nas primeiras semanas, prata em 2–3
  meses, ouro em cerca de uma temporada. Algumas conquistas são únicas.
- **Catálogo fixo no código** (`api/internal/achievements`). Sem XP/nível de
  jogador por enquanto.
- **Partidas já jogadas contam.** O histórico é reprocessado; a data de cada
  conquista é a da partida em que ela foi alcançada.
- **Sem avalanche na primeira carga:** o reprocessamento inicial não posta no
  feed nem notifica; o jogador vê um aviso único no app ("Suas conquistas
  chegaram") ao abrir.
- **Aviso de conquista nova:** uma linha no feed por membro e sincronização,
  juntando os desbloqueios ("Bruno conquistou Hat-trick e Artilheiro ·
  Bronze"), para o feed não ser tomado por conquistas depois de cada partida;
  e destaque no app na próxima abertura. **Sem push.**
- **Perna de pau** é conquista visível para todos, com tom de zoeira.
- **Minhas conquistas:** desbloqueadas com data; bloqueadas com progresso
  ("7 de 15"); raridade de cada nível ("12% do grupo").
- **Perfil de outros membros:** só as desbloqueadas.
- **Avulsos** não recebem conquistas.
- Conquista desbloqueada **não é retirada**. Por isso as de gols, assistências,
  artilheiro e hat-trick só contam partidas com as estatísticas confirmadas.

## 3. Catálogo

| Chave | Nome | Emoji | Conta | Bronze | Prata | Ouro |
|---|---|---|---|---|---|---|
| `matches_played` | Figurinha carimbada | 🏟️ | partidas jogadas | 5 | 15 | 30 |
| `streak` | Sem faltar | 🔥 | partidas seguidas | 3 | 5 | 8 |
| `mvp` | Craque da galera | 🏆 | títulos de MVP | 1 | 3 | 5 |
| `best_defender` | Paredão | 🛡️ | títulos de melhor defensor | 1 | 3 | 5 |
| `best_passer` | Maestro | 🎯 | títulos de melhores passes | 1 | 3 | 5 |
| `best_goal` | Golaço | ✨ | títulos de melhor gol | 1 | 3 | 5 |
| `goal_leader` | Artilheiro | 👑 | vezes artilheiro da partida | 1 | 3 | 5 |
| `goals` | Goleador | ⚽ | gols marcados | 1 | 5 | 15 |
| `assists` | Garçom | 🅰️ | assistências | 1 | 5 | 15 |
| `worst_player` | Perna de pau de carteirinha | 🥴 | títulos de perna de pau | 1 | 3 | 5 |

Únicas:

| Chave | Nome | Emoji | Regra |
|---|---|---|---|
| `debut` | Estreia | 👟 | primeira partida jogada |
| `hat_trick` | Hat-trick | 🎩 | 3 gols numa partida |
| `gala_night` | Noite de gala | 🌟 | nota 8,0 ou mais |
| `perfect` | Perfeito | 💯 | nota 10 |
| `consistent` | Regular | 📈 | média 7,0 ou mais com pelo menos 5 partidas com nota |

Regras de contagem:

- **Partida considerada:** do grupo, `finished` (canceladas não entram), em
  ordem de data e horário. "Jogou" = confirmou `going`.
- **Partidas seguidas:** a sequência cresce a cada partida considerada em que
  o membro jogou e zera quando ele não jogou. Vale a maior sequência.
- **Títulos votados:** ser o mais votado da categoria (empate conta para
  todos), como em `UserStats`.
- **Gols, assistências, artilheiro, hat-trick:** só partidas com
  `stats_confirmed_at`.
- **Notas:** só partidas com nota (`match_player_scores`).
- **Regular:** avaliada partida a partida; desbloqueia na primeira partida em
  que a média acumulada (com ≥ 5 notas) chega a 7,0.

## 4. Quando é calculado

`store.SyncAchievements(ctx, silent)` reprocessa o histórico de todos os
membros (o grupo é pequeno) e grava só o que falta
(`member_achievements`, chave `user_id + achievement + tier`). Chamado:

- ao finalizar a votação (admin e cron) e ao confirmar as estatísticas, com
  `silent=false`: os desbloqueios novos de cada membro viram uma linha no feed;
- uma vez no startup, se `achievements_backfilled` não estiver em `settings`,
  com `silent=true` (marca os desbloqueios como `backfill`), e então grava a
  configuração.

## 5. Contrato HTTP

### 5.1 `GET /api/me/achievements` (membro ativo)

```json
{
  "achievements": [
    {
      "key": "goal_leader", "name": "Artilheiro", "emoji": "👑",
      "description": "Seja o artilheiro da partida",
      "unit": "vezes artilheiro",
      "current": 2,
      "tiers": [
        { "level": 1, "label": "Bronze", "threshold": 1, "unlocked_at": "2026-11-28", "match_id": "uuid", "rarity_pct": 40 },
        { "level": 2, "label": "Prata",  "threshold": 3, "unlocked_at": null, "match_id": null, "rarity_pct": 8 },
        { "level": 3, "label": "Ouro",   "threshold": 5, "unlocked_at": null, "match_id": null, "rarity_pct": 0 }
      ]
    }
  ],
  "unseen": [
    { "key": "goal_leader", "level": 1, "name": "Artilheiro", "emoji": "👑",
      "label": "Bronze", "unlocked_at": "2026-11-28", "backfill": false }
  ],
  "unlocked_count": 7,
  "total_count": 35
}
```

- Ordem: a do catálogo (§3, com as únicas no fim). Conquistas únicas têm um
  só nível com `label: ""` e `threshold: 1`.
- `current`: valor atual do contador (para Regular, a média atual × 10 como
  inteiro, ex.: 72 = 7,2; para as únicas, 0 ou 1).
- Na Regular, `scored_matches` (partidas com nota) e `min_scored_matches`
  (5): enquanto faltarem partidas, o progresso é "1 de 5 partidas com nota".
- `rarity_pct`: % dos membros ativos com aquele nível (inteiro).
- `unseen`: desbloqueios ainda não vistos, mais recentes primeiro.
  `backfill: true` quando vieram da carga inicial.

### 5.2 `POST /api/me/achievements/seen` → `{ "ok": true }`

Marca todos os desbloqueios do usuário como vistos.

### 5.3 Perfil de outro membro

`GET /api/users/{id}/profile` ganha `achievements`: só as desbloqueadas, o
nível mais alto de cada uma, mais recentes primeiro:

```json
"achievements": [{ "key": "mvp", "name": "Craque da galera", "emoji": "🏆",
                   "level": 2, "label": "Prata", "unlocked_at": "2026-11-28" }]
```

### 5.4 Feed

`kind = "achievement"`, uma linha por membro:
`"Bruno conquistou Hat-trick, Goleador · Bronze e Artilheiro · Bronze"`.

## 6. PWA

- **Minhas conquistas** em `/conquistas`: contagem (7 de 35), grade de
  cartões por conquista com os três níveis (desbloqueado colorido com data,
  bloqueado em cinza com progresso), raridade; acesso pelo Perfil, pelo
  Início (card "Sua temporada") e pelo menu lateral do desktop.
- **Destaque de conquista nova:** ao abrir o app, se `unseen` não estiver
  vazio, um modal: uma conquista ("Nova conquista! 👑 Artilheiro · Bronze"),
  várias ("3 novas conquistas"), ou só `backfill` ("Suas conquistas
  chegaram! Você já tem N"). Ao fechar, `POST /me/achievements/seen`.
- **Perfil de outro membro** (`MemberProfileModal`): faixa com as
  conquistas desbloqueadas.
