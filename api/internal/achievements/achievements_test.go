package achievements

import (
	"fmt"
	"testing"
)

func score(v float64) *float64 { return &v }

// played devolve n partidas jogadas sem nada de especial.
func played(n int) []MatchFacts {
	out := make([]MatchFacts, n)
	for i := range out {
		out[i] = MatchFacts{MatchID: fmt.Sprintf("m%02d", i+1), MatchDate: fmt.Sprintf("2026-01-%02d", i+1), Played: true}
	}
	return out
}

func unlocked(r Result) map[string]Unlock {
	m := map[string]Unlock{}
	for _, u := range r.Unlocks {
		m[fmt.Sprintf("%s/%d", u.Key, u.Level)] = u
	}
	return m
}

func TestCatalog(t *testing.T) {
	seen := map[string]bool{}
	total := 0
	for _, a := range Catalog {
		if seen[a.Key] || a.Name == "" || a.Emoji == "" || a.Description == "" || len(a.Tiers) == 0 {
			t.Errorf("conquista inválida: %+v", a)
		}
		seen[a.Key] = true
		for i, tier := range a.Tiers {
			if tier.Level != i+1 || (i > 0 && tier.Threshold <= a.Tiers[i-1].Threshold) {
				t.Errorf("%s: níveis fora de ordem %+v", a.Key, a.Tiers)
			}
		}
		total += len(a.Tiers)
	}
	if total != 35 {
		t.Errorf("total de níveis = %d, want 35", total)
	}
	if a, ok := Get("matches_played"); !ok || a.Tiers[0].Threshold != 5 || a.Tiers[2].Threshold != 30 {
		t.Errorf("partidas jogadas = %+v", a)
	}
	if _, ok := Get("nao_existe"); ok {
		t.Error("chave inexistente encontrada")
	}
}

func TestEvaluatePresenca(t *testing.T) {
	r := Evaluate(played(15))
	got := unlocked(r)
	if u := got["debut/1"]; u.MatchID != "m01" {
		t.Errorf("estreia = %+v", u)
	}
	if u := got["matches_played/1"]; u.MatchID != "m05" || u.MatchDate != "2026-01-05" {
		t.Errorf("5 partidas = %+v", u)
	}
	if u := got["matches_played/2"]; u.MatchID != "m15" {
		t.Errorf("15 partidas = %+v", u)
	}
	if _, ok := got["matches_played/3"]; ok {
		t.Error("30 partidas não alcançado")
	}
	if r.Current["matches_played"] != 15 || r.Current["streak"] != 15 {
		t.Errorf("contadores = %v", r.Current)
	}
}

func TestEvaluateSequenciaQuebraQuandoNaoJoga(t *testing.T) {
	h := played(10)
	h[2].Played = false // joga 2, falta, joga 7
	r := Evaluate(h)
	got := unlocked(r)
	if u := got["streak/1"]; u.MatchID != "m06" {
		t.Errorf("3 seguidas = %+v (a sequência recomeça depois da falta)", u)
	}
	if u := got["streak/2"]; u.MatchID != "m08" {
		t.Errorf("5 seguidas = %+v", u)
	}
	if _, ok := got["streak/3"]; ok {
		t.Error("8 seguidas não alcançado")
	}
	if r.Current["streak"] != 7 || r.Current["matches_played"] != 9 {
		t.Errorf("contadores = %v", r.Current)
	}
}

func TestEvaluateTitulos(t *testing.T) {
	h := played(5)
	h[0].Titles = []string{"top_scorer", "worst_player"}
	h[1].Titles = []string{"top_scorer"}
	h[3].Titles = []string{"top_scorer", "best_passer", "best_goal"}
	h[4].Titles = []string{"best_defender"}
	got := unlocked(Evaluate(h))
	for key, match := range map[string]string{
		"mvp/1": "m01", "mvp/2": "m04", "worst_player/1": "m01",
		"best_passer/1": "m04", "best_goal/1": "m04", "best_defender/1": "m05",
	} {
		if got[key].MatchID != match {
			t.Errorf("%s = %+v, want partida %s", key, got[key], match)
		}
	}
	if _, ok := got["mvp/3"]; ok {
		t.Error("MVP ouro não alcançado")
	}
}

func TestEvaluateGolsSoComEstatisticasConfirmadas(t *testing.T) {
	h := played(3)
	h[0] = MatchFacts{MatchID: "m01", MatchDate: "2026-01-01", Played: true, Goals: 3, Assists: 1, GoalLeader: true}
	h[1] = MatchFacts{MatchID: "m02", MatchDate: "2026-01-02", Played: true, StatsConfirmed: true, Goals: 3, Assists: 2, GoalLeader: true}
	h[2] = MatchFacts{MatchID: "m03", MatchDate: "2026-01-03", Played: true, StatsConfirmed: true, Goals: 2, Assists: 3}
	r := Evaluate(h)
	got := unlocked(r)
	if got["hat_trick/1"].MatchID != "m02" || got["goal_leader/1"].MatchID != "m02" || got["goals/1"].MatchID != "m02" {
		t.Errorf("partida sem confirmação não conta: %+v %+v %+v", got["hat_trick/1"], got["goal_leader/1"], got["goals/1"])
	}
	if got["goals/2"].MatchID != "m03" || got["assists/2"].MatchID != "m03" {
		t.Errorf("5 gols/assistências = %+v %+v", got["goals/2"], got["assists/2"])
	}
	if r.Current["goals"] != 5 || r.Current["assists"] != 5 || r.Current["goal_leader"] != 1 {
		t.Errorf("contadores = %v", r.Current)
	}
}

func TestEvaluateNotas(t *testing.T) {
	h := played(6)
	notas := []float64{6.0, 8.0, 7.0, 6.5, 7.0, 10}
	for i, n := range notas {
		h[i].Score = score(n)
	}
	r := Evaluate(h)
	got := unlocked(r)
	if got["gala_night/1"].MatchID != "m02" || got["perfect/1"].MatchID != "m06" {
		t.Errorf("gala %+v perfeito %+v", got["gala_night/1"], got["perfect/1"])
	}
	// Média com 5 notas: 6,9 (não); com 6: 7,42 → desbloqueia na m06.
	if got["consistent/1"].MatchID != "m06" {
		t.Errorf("regular = %+v", got["consistent/1"])
	}
	if r.Current["consistent"] != 74 || r.ScoredMatches != 6 {
		t.Errorf("média ×10 = %d, partidas com nota = %d", r.Current["consistent"], r.ScoredMatches)
	}
}

func TestEvaluateRegularPrecisaDe5Notas(t *testing.T) {
	h := played(4)
	for i := range h {
		h[i].Score = score(9)
	}
	if _, ok := unlocked(Evaluate(h))["consistent/1"]; ok {
		t.Error("regular com 4 notas")
	}
}

func TestEvaluateSemPartidas(t *testing.T) {
	r := Evaluate(nil)
	if len(r.Unlocks) != 0 || r.Current["consistent"] != 0 {
		t.Errorf("sem histórico = %+v", r)
	}
}

func TestFeedMessage(t *testing.T) {
	cases := []struct {
		key   string
		level int
		want  string
	}{
		{"goal_leader", 2, "Bruno conquistou Artilheiro · Prata"},
		{"hat_trick", 1, "Bruno conquistou Hat-trick"},
	}
	for _, tc := range cases {
		if got := FeedMessage("Bruno", tc.key, tc.level); got != tc.want {
			t.Errorf("FeedMessage(%s, %d) = %q, want %q", tc.key, tc.level, got, tc.want)
		}
	}
	many := FeedMessageMany("Bruno", []Unlock{{Key: "hat_trick", Level: 1}, {Key: "goals", Level: 1}, {Key: "goal_leader", Level: 1}})
	if want := "Bruno conquistou Hat-trick, Goleador · Bronze e Artilheiro · Bronze"; many != want {
		t.Errorf("FeedMessageMany = %q, want %q", many, want)
	}
	if two := FeedMessageMany("Ana", []Unlock{{Key: "debut", Level: 1}, {Key: "assists", Level: 1}}); two != "Ana conquistou Estreia e Garçom · Bronze" {
		t.Errorf("dois = %q", two)
	}
}
