package matches

import (
	"errors"
	"math"
	"math/big"
	"sort"
	"strconv"
)

// Nota de 0 a 10 de cada jogador numa partida, a partir dos votos, gols e
// assistências (.agents/specs/design/2026-12-03-score-de-jogadores.md §3).
// As contas são feitas em frações exatas (math/big.Rat) para o arredondamento
// "meio para cima" não sofrer com ponto flutuante (9,05 → 9,1).

// ScoreFormulaVersion vai gravada com cada nota.
const ScoreFormulaVersion = 1

// ScoreWeights são os pesos configuráveis da nota.
type ScoreWeights struct {
	Base           float64 `json:"base"`
	MVPWeight      float64 `json:"mvp_weight"`
	MVPBonus       float64 `json:"mvp_bonus"`
	DefenderWeight float64 `json:"defender_weight"`
	PasserWeight   float64 `json:"passer_weight"`
	GoalPoints     float64 `json:"goal_points"`
	GoalCap        float64 `json:"goal_cap"`
	AssistPoints   float64 `json:"assist_points"`
	AssistCap      float64 `json:"assist_cap"`
	WorstPerVote   float64 `json:"worst_per_vote"`
	WorstCap       float64 `json:"worst_cap"`
	RankingMinPct  float64 `json:"ranking_min_pct"`
}

// DefaultScoreWeights são os pesos aprovados na spec.
func DefaultScoreWeights() ScoreWeights {
	return ScoreWeights{
		Base: 5, MVPWeight: 3, MVPBonus: 1, DefenderWeight: 1.5, PasserWeight: 1.5,
		GoalPoints: 0.5, GoalCap: 2, AssistPoints: 0.3, AssistCap: 1.2,
		WorstPerVote: 1, WorstCap: 4, RankingMinPct: 50,
	}
}

var ErrInvalidScoreWeights = errors.New("os pesos precisam ser números maiores ou iguais a zero, base até 10 e mínimo do ranking até 100%")

// Validate recusa pesos negativos, base acima de 10 e percentual acima de 100.
func (w ScoreWeights) Validate() error {
	for _, v := range []float64{w.Base, w.MVPWeight, w.MVPBonus, w.DefenderWeight, w.PasserWeight,
		w.GoalPoints, w.GoalCap, w.AssistPoints, w.AssistCap, w.WorstPerVote, w.WorstCap, w.RankingMinPct} {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return ErrInvalidScoreWeights
		}
	}
	if w.Base > 10 || w.RankingMinPct > 100 {
		return ErrInvalidScoreWeights
	}
	return nil
}

// RankingMinMatches é o mínimo de partidas para entrar no ranking do período.
func (w ScoreWeights) RankingMinMatches(totalMatches int) int {
	return int(math.Ceil(float64(totalMatches) * w.RankingMinPct / 100))
}

// ScorePlayer é o que um participante fez na partida.
type ScorePlayer struct {
	UserID  string
	Voted   bool             // enviou votos (não vota em si, então sai do denominador)
	Votes   map[Category]int // votos recebidos por categoria
	Goals   int
	Assists int
}

// ScoreInput reúne os fatos de uma partida.
type ScoreInput struct {
	Voters  int // eleitores que votaram na partida
	Players []ScorePlayer
}

type CategoryPoints struct {
	Votes  int     `json:"votes"`
	Voters int     `json:"voters"`
	Share  float64 `json:"share"`
	Points float64 `json:"points"`
}

type CountPoints struct {
	Count  int     `json:"count"`
	Points float64 `json:"points"`
	Capped bool    `json:"capped"`
}

// ScoreBreakdown explica a nota, item a item.
type ScoreBreakdown struct {
	Base        float64                     `json:"base"`
	Raw         float64                     `json:"raw"`
	Voters      int                         `json:"voters"`
	Categories  map[Category]CategoryPoints `json:"categories"`
	MVPBonus    float64                     `json:"mvp_bonus"`
	Goals       CountPoints                 `json:"goals"`
	Assists     CountPoints                 `json:"assists"`
	WorstCapped bool                        `json:"worst_capped"`
}

type PlayerScore struct {
	UserID    string
	Score     float64
	Breakdown ScoreBreakdown
}

// rat converte o peso decimal para fração exata ("0.3" → 3/10).
func rat(f float64) *big.Rat {
	r, _ := new(big.Rat).SetString(strconv.FormatFloat(f, 'f', -1, 64))
	return r
}

func ratInt(n int) *big.Rat { return new(big.Rat).SetInt64(int64(n)) }

// roundHalfUp arredonda para places casas, meio para longe do zero.
func roundHalfUp(r *big.Rat, places int) float64 {
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)
	scaled := new(big.Rat).Mul(r, new(big.Rat).SetInt(scale))
	num, den := scaled.Num(), scaled.Denom()
	q, m := new(big.Int).QuoRem(new(big.Int).Abs(num), den, new(big.Int))
	if new(big.Int).Mul(m, big.NewInt(2)).Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if num.Sign() < 0 {
		q.Neg(q)
	}
	f, _ := new(big.Rat).SetFrac(q, scale).Float64()
	return f
}

// capped devolve min(points, limit) e se o limite cortou algo.
func capped(points, limit *big.Rat) (*big.Rat, bool) {
	if points.Cmp(limit) > 0 {
		return limit, true
	}
	return points, false
}

// ComputeScores calcula a nota de todos os participantes, da maior para a menor.
func ComputeScores(in ScoreInput, w ScoreWeights) []PlayerScore {
	shareWeights := map[Category]float64{
		TopScorer:    w.MVPWeight,
		BestDefender: w.DefenderWeight,
		BestPasser:   w.PasserWeight,
	}

	// MVP: o(s) mais votado(s), com ao menos 1 voto.
	maxMVP := 0
	for _, p := range in.Players {
		maxMVP = max(maxMVP, p.Votes[TopScorer])
	}

	zero, ten := new(big.Rat), ratInt(10)
	out := make([]PlayerScore, 0, len(in.Players))
	for _, p := range in.Players {
		voters := in.Voters
		if p.Voted {
			voters--
		}
		bd := ScoreBreakdown{Base: w.Base, Voters: voters, Categories: map[Category]CategoryPoints{}}
		total := rat(w.Base)

		for _, c := range Categories {
			if !c.Scored() {
				continue
			}
			votes := p.Votes[c]
			share := new(big.Rat)
			if voters > 0 {
				share.SetFrac64(int64(votes), int64(voters))
			}
			var points *big.Rat
			if c == WorstPlayer {
				points, bd.WorstCapped = capped(new(big.Rat).Mul(rat(w.WorstPerVote), ratInt(votes)), rat(w.WorstCap))
				points = new(big.Rat).Neg(points)
			} else {
				points = new(big.Rat).Mul(rat(shareWeights[c]), share)
			}
			total.Add(total, points)
			bd.Categories[c] = CategoryPoints{
				Votes: votes, Voters: voters,
				Share: roundHalfUp(share, 2), Points: roundHalfUp(points, 2),
			}
		}

		if maxMVP > 0 && p.Votes[TopScorer] == maxMVP {
			total.Add(total, rat(w.MVPBonus))
			bd.MVPBonus = w.MVPBonus
		}

		goals, goalsCapped := capped(new(big.Rat).Mul(rat(w.GoalPoints), ratInt(p.Goals)), rat(w.GoalCap))
		bd.Goals = CountPoints{Count: p.Goals, Points: roundHalfUp(goals, 2), Capped: goalsCapped}
		total.Add(total, goals)

		assists, assistsCapped := capped(new(big.Rat).Mul(rat(w.AssistPoints), ratInt(p.Assists)), rat(w.AssistCap))
		bd.Assists = CountPoints{Count: p.Assists, Points: roundHalfUp(assists, 2), Capped: assistsCapped}
		total.Add(total, assists)

		bd.Raw = roundHalfUp(total, 2)
		if total.Cmp(zero) < 0 {
			total = zero
		}
		if total.Cmp(ten) > 0 {
			total = ten
		}
		out = append(out, PlayerScore{UserID: p.UserID, Score: roundHalfUp(total, 1), Breakdown: bd})
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

// ScoresUnavailableReason diz por que a nota não aparece: "legacy" (partida
// anterior às notas) ou "not_finished" (votação aberta); "" quando aparece.
func ScoresUnavailableReason(matchStatus string, scoringEnabled bool) string {
	if !scoringEnabled {
		return "legacy"
	}
	if matchStatus != StatusFinished {
		return "not_finished"
	}
	return ""
}
