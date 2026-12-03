// Package achievements é o domínio das conquistas (gamificação): o catálogo
// fixo e a avaliação do histórico de um membro
// (.agents/specs/design/2026-12-03-conquistas.md). Não conhece HTTP nem banco.
package achievements

import (
	"fmt"
	"strings"
)

// Tier é um nível da conquista. Conquistas únicas têm um só nível, sem rótulo.
type Tier struct {
	Level     int    `json:"level"`
	Label     string `json:"label"`
	Threshold int    `json:"threshold"`
}

type Achievement struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Emoji       string `json:"emoji"`
	Description string `json:"description"`
	Unit        string `json:"unit"` // como o progresso é contado ("partidas jogadas")
	Tiers       []Tier `json:"tiers"`
}

// tiers monta bronze, prata e ouro. Números para futebol semanal (~45
// partidas/ano): bronze nas primeiras semanas, ouro em cerca de uma temporada.
func tiers(bronze, silver, gold int) []Tier {
	return []Tier{{1, "Bronze", bronze}, {2, "Prata", silver}, {3, "Ouro", gold}}
}

var single = []Tier{{Level: 1, Threshold: 1}}

// Catalog lista as conquistas na ordem de exibição (as únicas no fim).
var Catalog = []Achievement{
	{"matches_played", "Figurinha carimbada", "🏟️", "Jogue partidas do grupo", "partidas jogadas", tiers(5, 15, 30)},
	{"streak", "Sem faltar", "🔥", "Jogue partidas seguidas, sem faltar", "partidas seguidas", tiers(3, 5, 8)},
	{"mvp", "Craque da galera", "🏆", "Seja eleito o MVP da partida", "vezes MVP", tiers(1, 3, 5)},
	{"best_defender", "Paredão", "🛡️", "Seja eleito o melhor defensor", "vezes melhor defensor", tiers(1, 3, 5)},
	{"best_passer", "Maestro", "🎯", "Seja eleito o dono dos melhores passes", "vezes melhores passes", tiers(1, 3, 5)},
	{"best_goal", "Golaço", "✨", "Faça o melhor gol da partida", "vezes melhor gol", tiers(1, 3, 5)},
	{"goal_leader", "Artilheiro", "👑", "Seja o artilheiro da partida", "vezes artilheiro", tiers(1, 3, 5)},
	{"goals", "Goleador", "⚽", "Marque gols", "gols", tiers(1, 5, 15)},
	{"assists", "Garçom", "🅰️", "Dê assistências", "assistências", tiers(1, 5, 15)},
	{"worst_player", "Perna de pau de carteirinha", "🥴", "Seja eleito o perna de pau (zoeira garantida)", "vezes perna de pau", tiers(1, 3, 5)},
	{"debut", "Estreia", "👟", "Jogue sua primeira partida", "", single},
	{"hat_trick", "Hat-trick", "🎩", "Marque 3 gols numa partida", "", single},
	{"gala_night", "Noite de gala", "🌟", "Tire nota 8,0 ou mais", "", single},
	{"perfect", "Perfeito", "💯", "Tire nota 10", "", single},
	{"consistent", "Regular", "📈", "Mantenha média 7,0 ou mais com pelo menos 5 partidas com nota", "média", single},
}

// Get busca a conquista pela chave.
func Get(key string) (Achievement, bool) {
	for _, a := range Catalog {
		if a.Key == key {
			return a, true
		}
	}
	return Achievement{}, false
}

// titleKeys liga a categoria de voto vencida à conquista.
var titleKeys = map[string]string{
	"top_scorer":    "mvp",
	"best_defender": "best_defender",
	"best_passer":   "best_passer",
	"best_goal":     "best_goal",
	"worst_player":  "worst_player",
}

// MatchFacts é o que um membro fez numa partida finalizada do grupo. A lista
// de MatchFacts cobre todas as partidas finalizadas, em ordem; Played falso
// marca uma partida a que o membro faltou.
type MatchFacts struct {
	MatchID        string
	MatchDate      string // YYYY-MM-DD
	Played         bool
	Titles         []string // categorias de voto vencidas (empate conta)
	StatsConfirmed bool     // gols revisados pelo admin
	GoalLeader     bool
	Goals          int
	Assists        int
	Score          *float64 // nota da partida, se houver
}

// Unlock é um nível alcançado, com a partida em que aconteceu.
type Unlock struct {
	Key       string
	Level     int
	MatchID   string
	MatchDate string
}

type Result struct {
	Unlocks []Unlock
	Current map[string]int // valor atual de cada contador (Regular: média × 10)
	// ScoredMatches é quantas partidas com nota o membro tem (a Regular exige
	// MinScoredMatches antes de olhar a média).
	ScoredMatches int
}

// Regular: média ≥ 7,0 (em décimos) com pelo menos 5 partidas com nota.
const (
	MinScoredMatches    = 5
	ConsistentAvgTenths = 70
)

// Evaluate reprocessa o histórico e devolve cada nível no momento em que foi
// alcançado.
func Evaluate(history []MatchFacts) Result {
	counts := map[string]int{}
	unlocked := map[string]bool{}
	var out []Unlock
	streak, scoreCount, scoreTenths := 0, 0, 0

	reach := func(key string, value int, m MatchFacts) {
		a, _ := Get(key)
		for _, tier := range a.Tiers {
			id := fmt.Sprintf("%s/%d", key, tier.Level)
			if value >= tier.Threshold && !unlocked[id] {
				unlocked[id] = true
				out = append(out, Unlock{Key: key, Level: tier.Level, MatchID: m.MatchID, MatchDate: m.MatchDate})
			}
		}
	}

	for _, m := range history {
		if !m.Played {
			streak = 0
			continue
		}
		streak++
		counts["matches_played"]++
		counts["streak"] = max(counts["streak"], streak)
		counts["debut"] = 1
		for _, title := range m.Titles {
			if key, ok := titleKeys[title]; ok {
				counts[key]++
			}
		}
		if m.StatsConfirmed {
			counts["goals"] += m.Goals
			counts["assists"] += m.Assists
			if m.GoalLeader {
				counts["goal_leader"]++
			}
			if m.Goals >= 3 {
				counts["hat_trick"] = 1
			}
		}
		if m.Score != nil {
			tenths := int(*m.Score*10 + 0.5)
			scoreCount++
			scoreTenths += tenths
			if tenths >= 80 {
				counts["gala_night"] = 1
			}
			if tenths >= 100 {
				counts["perfect"] = 1
			}
			// Média ≥ 7,0 com ≥ 5 notas, em décimos inteiros (sem float).
			if scoreCount >= MinScoredMatches && scoreTenths >= ConsistentAvgTenths*scoreCount {
				counts["consistent_ok"] = 1
			}
		}
		for _, a := range Catalog {
			value := counts[a.Key]
			if a.Key == "consistent" {
				value = counts["consistent_ok"]
			}
			reach(a.Key, value, m)
		}
	}

	current := map[string]int{}
	for _, a := range Catalog {
		current[a.Key] = counts[a.Key]
	}
	if scoreCount > 0 {
		current["consistent"] = (scoreTenths*2 + scoreCount) / (scoreCount * 2) // média × 10, meio para cima
	}
	return Result{Unlocks: out, Current: current, ScoredMatches: scoreCount}
}

// TierLabel devolve o rótulo do nível ("" nas únicas).
func TierLabel(key string, level int) string {
	a, _ := Get(key)
	for _, tier := range a.Tiers {
		if tier.Level == level {
			return tier.Label
		}
	}
	return ""
}

// unlockName é "Artilheiro · Prata" (ou só o nome, nas únicas).
func unlockName(key string, level int) string {
	a, _ := Get(key)
	if label := TierLabel(key, level); label != "" {
		return a.Name + " · " + label
	}
	return a.Name
}

// FeedMessage é a linha do feed para um desbloqueio novo.
func FeedMessage(memberName, key string, level int) string {
	return FeedMessageMany(memberName, []Unlock{{Key: key, Level: level}})
}

// FeedMessageMany junta numa linha só os desbloqueios de um membro na mesma
// sincronização, para o feed não ser tomado por conquistas depois de cada
// partida ("Bruno conquistou Hat-trick, Goleador · Bronze e Artilheiro · Bronze").
func FeedMessageMany(memberName string, unlocks []Unlock) string {
	names := make([]string, len(unlocks))
	for i, u := range unlocks {
		names[i] = unlockName(u.Key, u.Level)
	}
	list := names[0]
	if n := len(names); n > 1 {
		list = strings.Join(names[:n-1], ", ") + " e " + names[n-1]
	}
	return fmt.Sprintf("%s conquistou %s", memberName, list)
}
