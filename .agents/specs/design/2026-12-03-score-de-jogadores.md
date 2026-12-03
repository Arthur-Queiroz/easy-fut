# Score de jogadores ("Cartola da pelada")

> Status: **aprovada e em implementação** · 2026-12-03
> Decisões tomadas com o Arthur entre 2026-11-19 e 2026-12-02. Abrange API e PWA.

## 1. Objetivo

Dar a cada jogador uma **nota de 0 a 10 (uma casa decimal) por partida**, a
partir de:

1. **Votação pós-partida**: conta a *quantidade* de votos recebidos, não só o
   vencedor. Quem é muito votado sem ser o mais votado ainda pontua bem.
2. **Gols e assistências** lançados pelo admin revendo o replay (Gravae).

Com as notas, montar **ranking** (mês, temporada, geral) e enriquecer o perfil.

## 2. Categorias de votação

| Chave | Rótulo | Votos | Autovoto | Entra na nota |
|---|---|---|---|---|
| `top_scorer` | **MVP da partida** | 1 obrigatório + 1 opcional | não | sim |
| `best_defender` | Melhor defensor | 1 obrigatório + 1 opcional | não | sim |
| `best_passer` | Melhores passes | 1 obrigatório + 1 opcional | não | sim |
| `worst_player` | Perna de pau | 1 obrigatório + 1 opcional | não | sim (desconta) |
| `best_goal` | Melhor gol | 0 ou 1 (opcional) | sim | não |

- **MVP e artilheiro são coisas distintas.** MVP é votado; artilheiro é quem
  fez mais gols (calculado, §4.3). A chave `top_scorer` é mantida no banco e
  na API **por compatibilidade** (a API sobe antes da PWA e a PWA anterior
  continua mandando `top_scorer`); só o rótulo muda para "MVP".
- `best_goal` (FUT-005) continua como está: opcional, 1 voto, autovoto
  permitido, fora da nota.
- **Cédula completa**: a PWA nova envia `complete: true` em
  `PUT /matches/{id}/votes` (membro) e `PUT /public/guest-vote/{token}/votes`
  (avulso) com todas as categorias. Com `complete`, a API exige ao menos 1
  voto em cada categoria obrigatória. Sem `complete` (PWA anterior, `POST`
  de um voto) valem as regras antigas de limite, para não travar quem está
  com a PWA em cache.
- Autovoto passa a ser bloqueado em MVP, defensor e passes (antes era
  permitido no "artilheiro").

## 3. Nota (0 a 10)

```
votantes(j) = cédulas enviadas na partida − (1 se j votou)
fração(c)   = votos de j na categoria c / votantes(j)      (0 se não há votantes)

bruta = 5,0
      + 3,0 × fração(MVP)
      + 1,0 se j foi o mais votado para MVP (empate: todos; sem votos: ninguém)
      + 1,5 × fração(melhor defensor)
      + 1,5 × fração(melhores passes)
      + min(0,5 × gols, 2,0)
      + min(0,3 × assistências, 1,2)
      − min(1,0 × votos de perna de pau, 4,0)

nota = arredonda_meio_para_cima(limita(bruta, 0, 10), 1 casa)
```

- Quem jogou e não teve voto, gol nem assistência fica com **5,0**.
- Pesos configuráveis pelo admin (tabela `settings`, chaves `score_*`).
- Contas em frações exatas (`math/big.Rat`): 9,05 vira 9,1, não 9,0.
- Gols contra são ignorados. Artilheiro não ganha bônus (os gols já pontuam).
- Avulsos que jogaram recebem nota na partida, mas não entram no ranking.

Exemplo (10 votantes, ninguém se votou):

| | A | B | C |
|---|---|---|---|
| Votos e gols | MVP 4, passes 6, defensor 3, 3 gols | MVP 7, passes 1, 2 assist. | defensor 1, perna de pau 3 |
| Nota | 9,1 (9,05) | 8,9 (8,85, com bônus MVP) | 2,2 (2,15) |

## 4. Gols e assistências

1. Lançados **gol a gol** pelo admin (só admin), com assistência opcional e
   trecho do replay opcional, com a partida em `voting` ou `finished`.
2. Assistente ≠ autor; ambos participantes; havendo times, do mesmo time.
3. **Artilheiro** = mais gols na partida (≥ 1; empate: todos). Oficial depois
   de "Confirmar estatísticas"; antes disso a nota aparece como provisória.

## 5. Quando a nota é calculada

- Gravada por partida (`match_player_scores`), com o detalhamento em JSON e
  a versão da fórmula: mudar os pesos não reescreve o histórico.
- Recalculada ao finalizar a votação (admin ou cron), ao lançar/editar/remover
  gol, ao confirmar estatísticas e pelo botão "Recalcular notas".
- Escondida enquanto a votação está aberta.
- **Partidas anteriores à feature não têm nota** (`matches.scoring_enabled`
  desligado na migration para as partidas em `voting`, `finished` e
  `cancelled`).

## 6. Ranking

Média das notas no período, só membros, só partidas `finished` com nota.
Mínimo de partidas = 50% das partidas do período (arredondado para cima,
configurável). Desempate: mais partidas, mais títulos de MVP, nome.

## 7. Contrato HTTP

Notas numéricas com 1 casa (`7.3`); pontos do detalhamento com 2 casas.

### 7.1 Categorias

`GET /api/vote-categories` (membro ativo)
```json
[{ "key": "top_scorer", "label": "MVP da partida", "title": "MVP",
   "polarity": "positive", "min_votes": 1, "max_votes": 2,
   "allow_self": false, "scored": true, "order": 1 }]
```
Ordem: `top_scorer`, `best_defender`, `best_passer`, `worst_player`, `best_goal`.
A apuração (`results`), `my_votes` e o painel `/admin/votos` passam a incluir
as categorias novas.

A página pública do avulso não chama `/vote-categories` (exige login) e usa
uma cópia estática da lista na PWA (`pwa/src/lib/voteCategories.ts`), a ser
mantida junto com `matches.Categories`. `GET /public/guest-vote/{token}`
passa a devolver `voter_id` (o próprio avulso), para a PWA escondê-lo onde
não vale autovoto.

### 7.2 Gols

`GET /api/matches/{id}/goals` (membro ativo)
```json
{
  "goals": [{ "id": "uuid", "scorer_id": "uuid", "scorer_name": "Bruno",
              "assist_id": "uuid|null", "assist_name": "",
              "replay_ref": "12:40", "created_at": "…" }],
  "players": [{ "user_id": "uuid", "name": "Bruno", "avatar_color": "#hex",
                "avatar_url": "", "goals": 2, "assists": 1 }],
  "goal_leaders": ["uuid"],
  "stats_confirmed_at": "timestamp|null"
}
```
Admin (partida em `voting`/`finished`, senão 409):
`POST /api/admin/matches/{id}/goals` `{scorer_id, assist_id|null, replay_ref}` → 201 ·
`PATCH /api/admin/matches/{id}/goals/{goalId}` (mesmo corpo) ·
`DELETE /api/admin/matches/{id}/goals/{goalId}` ·
`POST /api/admin/matches/{id}/stats/confirm`.

### 7.3 Notas

`GET /api/matches/{id}/scores` (membro ativo)
```json
{ "available": true, "reason": "", "provisional": false,
  "scores": [{ "user_id": "uuid", "name": "Bruno", "avatar_color": "#hex", "avatar_url": "",
    "score": 8.1,
    "breakdown": { "base": 5, "raw": 8.05, "voters": 9,
      "categories": { "top_scorer": {"votes": 4, "voters": 9, "share": 0.44, "points": 1.33},
                      "best_defender": {…}, "best_passer": {…}, "worst_player": {…} },
      "mvp_bonus": 0,
      "goals": {"count": 2, "points": 1, "capped": false},
      "assists": {"count": 0, "points": 0, "capped": false},
      "worst_capped": false } }] }
```
`available=false` com `reason`: `legacy` (partida anterior às notas) ou
`not_finished`. `provisional=true` enquanto os gols não foram confirmados.

Admin: `GET`/`PUT /api/admin/score-settings`
`{base, mvp_weight, mvp_bonus, defender_weight, passer_weight, goal_points, goal_cap, assist_points, assist_cap, worst_per_vote, worst_cap, ranking_min_pct}`
(PUT parcial ou completo, valores ≥ 0, base ≤ 10, percentual ≤ 100) ·
`POST /api/admin/matches/{id}/recompute-scores`.

### 7.4 Ranking

`GET /api/rankings?period=month&month=2026-12` · `?period=season&year=2026` · `?period=all`
```json
{ "period": "month", "label": "dezembro de 2026", "total_matches": 4, "min_matches": 2,
  "players": [{ "position": 1, "user_id": "uuid", "name": "Bruno", "avatar_color": "#hex",
    "avatar_url": "", "avg_score": 7.8, "matches": 4, "goals": 6, "assists": 3,
    "titles": { "top_scorer": 2, "best_defender": 0, "best_passer": 1,
                "worst_player": 0, "best_goal": 0, "goal_leader": 1 } }],
  "below_min": [] }
```

### 7.5 Perfil e histórico

`GET /api/me` → `stats` ganha `mvp_count` (= `top_scorer_count`, mantido por
compatibilidade), `best_defender_count`, `best_passer_count`,
`goal_leader_count`, `goals`, `assists`, `avg_score` (`null` sem notas) e
`recent_scores` (últimas 5: `{match_id, match_date, score}`).

`GET /api/matches` → partidas `finished` ganham
`goal_leaders: [{user_id, name, goals}]`.
