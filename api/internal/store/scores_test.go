package store

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"futdarapaziada/api/internal/matches"
)

// scoreFixture monta uma partida em votação com cinco jogadores, as cédulas
// de quatro deles e quatro gols; Edu não vota.
type scoreFixture struct {
	s                         *Store
	match                     string
	ana, bia, cai, dav, edu   string
	scoresByName              map[string]float64
	breakdownByName           map[string]matches.ScoreBreakdown
	recompute, finishAndScore func()
}

func newScoreFixture(t *testing.T) *scoreFixture {
	t.Helper()
	s := newTestStore(t, "scores_test")
	ctx := context.Background()
	f := &scoreFixture{s: s}
	f.ana, f.bia, f.cai = voteTestUser(t, s, "Ana"), voteTestUser(t, s, "Bia"), voteTestUser(t, s, "Cai")
	f.dav, f.edu = voteTestUser(t, s, "Dav"), voteTestUser(t, s, "Edu")
	f.match = voteTestMatch(t, s, f.ana, f.ana, f.bia, f.cai, f.dav, f.edu)

	ballots := map[string]map[matches.Category][]string{
		f.ana: {matches.TopScorer: {f.bia, f.cai}, matches.BestDefender: {f.cai}, matches.BestPasser: {f.bia}, matches.WorstPlayer: {f.edu}},
		f.bia: {matches.TopScorer: {f.cai}, matches.BestDefender: {f.dav}, matches.BestPasser: {f.ana, f.cai}, matches.WorstPlayer: {f.edu}},
		f.cai: {matches.TopScorer: {f.bia}, matches.BestDefender: {f.dav}, matches.BestPasser: {f.bia}, matches.WorstPlayer: {f.edu, f.dav}, matches.BestGoal: {f.cai}},
		f.dav: {matches.TopScorer: {f.bia}, matches.BestDefender: {f.cai}, matches.BestPasser: {f.bia}, matches.WorstPlayer: {f.edu}},
	}
	for voter, votes := range ballots {
		if err := s.ReplaceVotes(ctx, f.match, voter, votes); err != nil {
			t.Fatal(err)
		}
	}
	for _, g := range []GoalInput{
		{ScorerID: f.bia, AssistID: &f.ana}, {ScorerID: f.bia}, {ScorerID: f.cai, AssistID: &f.bia}, {ScorerID: f.bia, AssistID: &f.dav},
	} {
		if _, err := s.CreateGoal(ctx, f.match, g, f.ana); err != nil {
			t.Fatal(err)
		}
	}
	f.recompute = func() {
		t.Helper()
		if err := s.RecomputeScores(ctx, f.match); err != nil {
			t.Fatal(err)
		}
		scores, err := s.MatchScores(ctx, f.match)
		if err != nil {
			t.Fatal(err)
		}
		f.scoresByName = map[string]float64{}
		f.breakdownByName = map[string]matches.ScoreBreakdown{}
		for _, sc := range scores {
			f.scoresByName[sc.Name] = sc.Score
			var bd matches.ScoreBreakdown
			if err := json.Unmarshal(sc.Breakdown, &bd); err != nil {
				t.Fatal(err)
			}
			f.breakdownByName[sc.Name] = bd
		}
	}
	f.finishAndScore = func() {
		t.Helper()
		if err := s.SetMatchStatus(ctx, f.match, "finished", "voting"); err != nil {
			t.Fatal(err)
		}
		f.recompute()
	}
	return f
}

// Votantes: 4 (Edu não votou; melhor gol não conta como eleitor).
// Bia: MVP 3/3·3 + bônus 1 + passes 3/3·1,5 + 3 gols 1,5 + 1 assist 0,3 = 12,3 → 10
// Cai: MVP 2/3·3 = 2 + defensor 2/3·1,5 = 1 + passes 1/3·1,5 = 0,5 + 1 gol 0,5 → 9,0
// Ana: passes 1/3·1,5 = 0,5 + 1 assist 0,3 → 5,8
// Dav: defensor 2/3·1,5 = 1 + 1 assist 0,3 − 1 perna de pau → 5,3
// Edu: 4 votos de perna de pau, teto −4 → 1,0
func TestRecomputeScoresMatchesFormula(t *testing.T) {
	f := newScoreFixture(t)
	f.recompute()
	if len(f.scoresByName) != 0 {
		t.Fatalf("votação aberta não pode ter nota: %v", f.scoresByName)
	}

	f.finishAndScore()
	want := map[string]float64{"Bia": 10, "Cai": 9, "Ana": 5.8, "Dav": 5.3, "Edu": 1}
	for name, score := range want {
		if f.scoresByName[name] != score {
			t.Errorf("%s: nota = %v, want %v (detalhe %+v)", name, f.scoresByName[name], score, f.breakdownByName[name])
		}
	}
	if bd := f.breakdownByName["Bia"]; bd.MVPBonus != 1 || bd.Goals.Count != 3 || bd.Assists.Count != 1 || bd.Voters != 3 {
		t.Errorf("detalhe de Bia = %+v", bd)
	}
	if bd := f.breakdownByName["Edu"]; bd.Voters != 4 || bd.Categories[matches.WorstPlayer].Points != -4 {
		t.Errorf("detalhe de Edu = %+v", bd)
	}

	// Recalcular é idempotente.
	f.recompute()
	if f.scoresByName["Cai"] != 9 || len(f.scoresByName) != 5 {
		t.Errorf("recálculo mudou as notas: %v", f.scoresByName)
	}
}

func TestRecomputeScoresUsesCurrentWeights(t *testing.T) {
	f := newScoreFixture(t)
	f.finishAndScore()
	ctx := context.Background()

	w, err := f.s.ScoreWeights(ctx)
	if err != nil {
		t.Fatal(err)
	}
	w.GoalPoints = 0.6
	if err := f.s.SetScoreWeights(ctx, w); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.s.ScoreWeights(ctx); got.GoalPoints != 0.6 || got.Base != 5 {
		t.Fatalf("pesos gravados = %+v", got)
	}
	// A nota gravada só muda com o recálculo explícito.
	scores, _ := f.s.MatchScores(ctx, f.match)
	for _, sc := range scores {
		if sc.Name == "Cai" && sc.Score != 9 {
			t.Fatalf("Cai mudou sem recálculo: %v", sc.Score)
		}
	}
	f.recompute()
	if f.scoresByName["Cai"] != 9.1 {
		t.Errorf("Cai com gol a 0,6 = %v, want 9.1", f.scoresByName["Cai"])
	}
}

func TestLegacyMatchHasNoScore(t *testing.T) {
	f := newScoreFixture(t)
	ctx := context.Background()
	if _, err := f.s.pool.Exec(ctx, `update matches set scoring_enabled = false where id = $1`, f.match); err != nil {
		t.Fatal(err)
	}
	f.finishAndScore()
	if len(f.scoresByName) != 0 {
		t.Errorf("partida antiga não tem nota: %v", f.scoresByName)
	}
}

func TestGoalSummaryAndStats(t *testing.T) {
	f := newScoreFixture(t)
	ctx := context.Background()

	summary, err := f.s.PlayerGoalSummary(ctx, f.match)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][2]int{}
	for _, p := range summary {
		got[p.Name] = [2]int{p.Goals, p.Assists}
	}
	want := map[string][2]int{"Bia": {3, 1}, "Cai": {1, 0}, "Ana": {0, 1}, "Dav": {0, 1}}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s = %v, want %v", name, got[name], w)
		}
	}
	if summary[0].Name != "Bia" {
		t.Errorf("ordem: primeiro = %s", summary[0].Name)
	}

	goals, err := f.s.Goals(ctx, f.match)
	if err != nil || len(goals) != 4 {
		t.Fatalf("gols = %d, %v", len(goals), err)
	}
	updated, err := f.s.UpdateGoal(ctx, f.match, goals[1].ID, GoalInput{ScorerID: f.bia, AssistID: &f.cai, ReplayRef: "12:40"})
	if err != nil || updated.AssistName != "Cai" || updated.ReplayRef != "12:40" {
		t.Fatalf("editar gol = %+v, %v", updated, err)
	}
	if err := f.s.DeleteGoal(ctx, f.match, goals[1].ID); err != nil {
		t.Fatal(err)
	}
	if err := f.s.DeleteGoal(ctx, f.match, goals[1].ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("remover de novo: %v", err)
	}

	f.finishAndScore()
	if err := f.s.ConfirmStats(ctx, f.match, f.ana); err != nil {
		t.Fatal(err)
	}
	st, err := f.s.UserStats(ctx, f.bia)
	if err != nil {
		t.Fatal(err)
	}
	if st.MVPCount != 1 || st.TopScorerCount != 1 || st.BestPasserCount != 1 || st.GoalLeaderCount != 1 ||
		st.Goals != 2 || st.Assists != 1 || st.AvgScore == nil || len(st.RecentScores) != 1 {
		t.Errorf("stats de Bia = %+v", st)
	}
	st, err = f.s.UserStats(ctx, f.edu)
	if err != nil {
		t.Fatal(err)
	}
	if st.WorstCount != 1 || st.AvgScore == nil || *st.AvgScore != 1 {
		t.Errorf("stats de Edu = %+v", st)
	}
}

func TestRankingOrdersMembersByAverage(t *testing.T) {
	f := newScoreFixture(t)
	ctx := context.Background()
	f.finishAndScore()
	if err := f.s.ConfirmStats(ctx, f.match, f.ana); err != nil {
		t.Fatal(err)
	}

	total, err := f.s.ScoredMatchCount(ctx, "2099-01-01", "2099-02-01")
	if err != nil || total != 1 {
		t.Fatalf("partidas no período = %d, %v", total, err)
	}
	entries, err := f.s.Ranking(ctx, "2099-01-01", "2099-02-01")
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name)
	}
	want := []string{"Bia", "Cai", "Ana", "Dav", "Edu"}
	if len(names) != len(want) {
		t.Fatalf("ranking = %v", names)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("ranking = %v, want %v", names, want)
		}
	}
	bia := entries[0]
	if bia.AvgScore != 10 || bia.Goals != 3 || bia.Titles["top_scorer"] != 1 || bia.Titles["goal_leader"] != 1 || bia.Titles["best_defender"] != 0 {
		t.Errorf("Bia = %+v", bia)
	}

	if entries, _ := f.s.Ranking(ctx, "2020-01-01", "2020-02-01"); len(entries) != 0 {
		t.Errorf("período sem partidas = %+v", entries)
	}

	// Avulso tem nota na partida, mas não entra no ranking.
	if _, err := f.s.pool.Exec(ctx, `update users set kind = 'guest', email = null, password_hash = null where id = $1`, f.edu); err != nil {
		t.Fatal(err)
	}
	entries, _ = f.s.Ranking(ctx, "2099-01-01", "2099-02-01")
	for _, e := range entries {
		if e.Name == "Edu" {
			t.Error("avulso no ranking")
		}
	}
}
