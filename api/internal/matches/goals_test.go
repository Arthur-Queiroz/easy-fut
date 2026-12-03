package matches

import (
	"errors"
	"slices"
	"testing"
)

func TestCheckGoalsEditable(t *testing.T) {
	for _, status := range []string{StatusVoting, StatusFinished} {
		if err := CheckGoalsEditable(status); err != nil {
			t.Errorf("%s: %v", status, err)
		}
	}
	for _, status := range []string{"open", "closed", "teams_drawn", "cancelled"} {
		if err := CheckGoalsEditable(status); !errors.Is(err, ErrGoalsNotEditable) {
			t.Errorf("%s: err = %v", status, err)
		}
	}
}

func TestGoalValidate(t *testing.T) {
	teams := map[string]string{ana: "t1", bia: "t1", cai: "t2"}
	base := func() Goal {
		return Goal{ScorerID: ana, Participants: []string{ana, bia, cai}, TeamOf: teams}
	}
	cases := []struct {
		name   string
		change func(*Goal)
		want   error
	}{
		{"gol sem assistência", func(*Goal) {}, nil},
		{"assistência do mesmo time", func(g *Goal) { g.AssistID = bia }, nil},
		{"sem times, qualquer participante", func(g *Goal) { g.AssistID, g.TeamOf = cai, nil }, nil},
		{"autor vazio", func(g *Goal) { g.ScorerID = "" }, ErrGoalScorer},
		{"autor não jogou", func(g *Goal) { g.ScorerID = dav }, ErrGoalScorer},
		{"assistência do próprio autor", func(g *Goal) { g.AssistID = ana }, ErrGoalAssistIsSelf},
		{"assistente não jogou", func(g *Goal) { g.AssistID = dav }, ErrGoalAssist},
		{"assistente de outro time", func(g *Goal) { g.AssistID = cai }, ErrGoalAssistOtherTeam},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := base()
			tc.change(&g)
			if err := g.Validate(); !errors.Is(err, tc.want) {
				t.Fatalf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestGoalLeaders(t *testing.T) {
	if got := GoalLeaders(map[string]int{ana: 3, bia: 1}); !slices.Equal(got, []string{ana}) {
		t.Errorf("único = %v", got)
	}
	if got := GoalLeaders(map[string]int{bia: 2, ana: 2, cai: 1}); !slices.Equal(got, []string{ana, bia}) {
		t.Errorf("empate = %v", got)
	}
	if got := GoalLeaders(map[string]int{ana: 0}); len(got) != 0 {
		t.Errorf("sem gols = %v", got)
	}
	if got := GoalLeaders(nil); len(got) != 0 {
		t.Errorf("nil = %v", got)
	}
}
