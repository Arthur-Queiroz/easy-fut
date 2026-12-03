package matches

import (
	"errors"
	"math/big"
	"testing"
)

func scoresByUser(results []PlayerScore) map[string]PlayerScore {
	m := map[string]PlayerScore{}
	for _, r := range results {
		m[r.UserID] = r
	}
	return m
}

// Exemplo da spec (§3): 10 votantes, nenhum dos jogadores votou.
func TestComputeScoresExemploDaSpec(t *testing.T) {
	in := ScoreInput{Voters: 10, Players: []ScorePlayer{
		{UserID: "A", Votes: map[Category]int{TopScorer: 4, BestPasser: 6, BestDefender: 3}, Goals: 3},
		{UserID: "B", Votes: map[Category]int{TopScorer: 7, BestPasser: 1}, Assists: 2},
		{UserID: "C", Votes: map[Category]int{BestDefender: 1, WorstPlayer: 3}},
		{UserID: "D"},
	}}
	got := scoresByUser(ComputeScores(in, DefaultScoreWeights()))

	for user, want := range map[string]float64{"A": 9.1, "B": 8.9, "C": 2.2, "D": 5.0} {
		if got[user].Score != want {
			t.Errorf("%s: nota = %v, want %v (bruta %v)", user, got[user].Score, want, got[user].Breakdown.Raw)
		}
	}
	if got["A"].Breakdown.Raw != 9.05 {
		t.Errorf("A: bruta = %v, want 9.05", got["A"].Breakdown.Raw)
	}
	if got["B"].Breakdown.MVPBonus != 1 || got["A"].Breakdown.MVPBonus != 0 {
		t.Errorf("bônus MVP só para B: A=%v B=%v", got["A"].Breakdown.MVPBonus, got["B"].Breakdown.MVPBonus)
	}
	if c := got["C"].Breakdown.Categories[WorstPlayer]; c.Points != -3 || c.Votes != 3 {
		t.Errorf("C perna de pau = %+v", c)
	}
	if _, ok := got["A"].Breakdown.Categories[BestGoal]; ok {
		t.Error("melhor gol não entra na nota")
	}
}

func TestComputeScoresOrdenaPorNota(t *testing.T) {
	in := ScoreInput{Voters: 4, Players: []ScorePlayer{
		{UserID: "baixo", Votes: map[Category]int{WorstPlayer: 2}},
		{UserID: "alto", Votes: map[Category]int{TopScorer: 3}},
	}}
	got := ComputeScores(in, DefaultScoreWeights())
	if got[0].UserID != "alto" || got[1].UserID != "baixo" {
		t.Errorf("ordem = %s, %s", got[0].UserID, got[1].UserID)
	}
}

func TestComputeScoresTetos(t *testing.T) {
	in := ScoreInput{Voters: 8, Players: []ScorePlayer{
		{UserID: "perna", Votes: map[Category]int{WorstPlayer: 6}},
		{UserID: "quatro", Votes: map[Category]int{WorstPlayer: 4}},
		{UserID: "goleador", Goals: 5, Assists: 6},
		{UserID: "craque", Votes: map[Category]int{TopScorer: 8, BestPasser: 8, BestDefender: 8}, Goals: 4, Assists: 4},
	}}
	got := scoresByUser(ComputeScores(in, DefaultScoreWeights()))

	if got["perna"].Score != 1.0 || !got["perna"].Breakdown.WorstCapped {
		t.Errorf("perna de pau com teto: nota %v, teto %v", got["perna"].Score, got["perna"].Breakdown.WorstCapped)
	}
	if got["quatro"].Score != got["perna"].Score || got["quatro"].Breakdown.WorstCapped {
		t.Errorf("4 votos chegam ao teto sem ultrapassar: %+v", got["quatro"])
	}
	g := got["goleador"].Breakdown
	if g.Goals.Points != 2 || !g.Goals.Capped || g.Assists.Points != 1.2 || !g.Assists.Capped || got["goleador"].Score != 8.2 {
		t.Errorf("tetos de gol/assistência: %+v %+v nota %v", g.Goals, g.Assists, got["goleador"].Score)
	}
	if got["craque"].Score != 10 || got["craque"].Breakdown.Raw <= 10 {
		t.Errorf("nota limitada a 10: %v (bruta %v)", got["craque"].Score, got["craque"].Breakdown.Raw)
	}
}

func TestComputeScoresSemVotantes(t *testing.T) {
	got := ComputeScores(ScoreInput{Players: []ScorePlayer{{UserID: "A", Goals: 1}}}, DefaultScoreWeights())
	if got[0].Score != 5.5 || got[0].Breakdown.MVPBonus != 0 {
		t.Errorf("nota = %v, bônus %v", got[0].Score, got[0].Breakdown.MVPBonus)
	}
}

func TestComputeScoresEmpateNoMVP(t *testing.T) {
	in := ScoreInput{Voters: 6, Players: []ScorePlayer{
		{UserID: "A", Votes: map[Category]int{TopScorer: 3}},
		{UserID: "B", Votes: map[Category]int{TopScorer: 3}},
		{UserID: "C", Votes: map[Category]int{TopScorer: 1}},
	}}
	got := scoresByUser(ComputeScores(in, DefaultScoreWeights()))
	if got["A"].Breakdown.MVPBonus != 1 || got["B"].Breakdown.MVPBonus != 1 || got["C"].Breakdown.MVPBonus != 0 {
		t.Errorf("empate: A=%v B=%v C=%v", got["A"].Breakdown.MVPBonus, got["B"].Breakdown.MVPBonus, got["C"].Breakdown.MVPBonus)
	}
}

// Quem votou não vota em si: sai do denominador da própria fração.
func TestComputeScoresVotanteSaiDoDenominador(t *testing.T) {
	got := ComputeScores(ScoreInput{Voters: 3, Players: []ScorePlayer{
		{UserID: "A", Voted: true, Votes: map[Category]int{TopScorer: 2}},
	}}, DefaultScoreWeights())[0]
	if got.Breakdown.Voters != 2 || got.Breakdown.Categories[TopScorer].Share != 1 || got.Score != 9.0 {
		t.Errorf("voters %d share %v nota %v", got.Breakdown.Voters, got.Breakdown.Categories[TopScorer].Share, got.Score)
	}
}

func TestRoundHalfUp(t *testing.T) {
	cases := []struct {
		in     string
		places int
		want   float64
	}{
		{"7.25", 1, 7.3}, {"2.15", 1, 2.2}, {"9.05", 1, 9.1}, {"7.24", 1, 7.2}, {"-0.125", 2, -0.13},
	}
	for _, tc := range cases {
		r, _ := new(big.Rat).SetString(tc.in)
		if got := roundHalfUp(r, tc.places); got != tc.want {
			t.Errorf("roundHalfUp(%s, %d) = %v, want %v", tc.in, tc.places, got, tc.want)
		}
	}
}

func TestScoreWeightsValidate(t *testing.T) {
	if err := DefaultScoreWeights().Validate(); err != nil {
		t.Errorf("padrão: %v", err)
	}
	cases := map[string]func(*ScoreWeights){
		"peso negativo":       func(w *ScoreWeights) { w.GoalPoints = -1 },
		"base acima de 10":    func(w *ScoreWeights) { w.Base = 11 },
		"percentual acima de": func(w *ScoreWeights) { w.RankingMinPct = 101 },
	}
	for name, change := range cases {
		w := DefaultScoreWeights()
		change(&w)
		if err := w.Validate(); !errors.Is(err, ErrInvalidScoreWeights) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestRankingMinMatches(t *testing.T) {
	w := DefaultScoreWeights()
	for total, want := range map[int]int{0: 0, 1: 1, 3: 2, 4: 2, 5: 3} {
		if got := w.RankingMinMatches(total); got != want {
			t.Errorf("RankingMinMatches(%d) = %d, want %d", total, got, want)
		}
	}
}

func TestScoresUnavailableReason(t *testing.T) {
	cases := []struct {
		status  string
		enabled bool
		want    string
	}{
		{StatusFinished, true, ""},
		{StatusVoting, true, "not_finished"},
		{StatusFinished, false, "legacy"},
		{StatusVoting, false, "legacy"},
	}
	for _, tc := range cases {
		if got := ScoresUnavailableReason(tc.status, tc.enabled); got != tc.want {
			t.Errorf("(%s, %v) = %q, want %q", tc.status, tc.enabled, got, tc.want)
		}
	}
}
