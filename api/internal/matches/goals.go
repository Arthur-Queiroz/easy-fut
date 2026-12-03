package matches

import (
	"errors"
	"sort"
)

// Gols e assistências lançados pelo admin revendo o replay. Gols contra não
// são registrados.

var (
	ErrGoalsNotEditable    = errors.New("os gols só podem ser lançados depois que a partida termina")
	ErrGoalScorer          = errors.New("quem fez o gol precisa ter participado da partida")
	ErrGoalAssistIsSelf    = errors.New("quem fez o gol não pode ter dado a assistência")
	ErrGoalAssist          = errors.New("quem deu a assistência precisa ter participado da partida")
	ErrGoalAssistOtherTeam = errors.New("a assistência precisa ser de alguém do mesmo time")
)

// CheckGoalsEditable: gols entram com a partida encerrada (em votação ou
// finalizada), quando o replay já existe.
func CheckGoalsEditable(matchStatus string) error {
	if matchStatus != StatusVoting && matchStatus != StatusFinished {
		return ErrGoalsNotEditable
	}
	return nil
}

// Goal é o lançamento de um gol, com os fatos para validá-lo.
type Goal struct {
	ScorerID     string
	AssistID     string            // "" = sem assistência
	Participants []string          // quem confirmou presença (going)
	TeamOf       map[string]string // jogador → time; vazio quando não há times
}

// Validate: autor e assistente participaram, são pessoas diferentes e, se
// houver times, do mesmo time.
func (g Goal) Validate() error {
	played := func(id string) bool {
		for _, p := range g.Participants {
			if p == id {
				return true
			}
		}
		return false
	}
	if g.ScorerID == "" || !played(g.ScorerID) {
		return ErrGoalScorer
	}
	if g.AssistID == "" {
		return nil
	}
	if g.AssistID == g.ScorerID {
		return ErrGoalAssistIsSelf
	}
	if !played(g.AssistID) {
		return ErrGoalAssist
	}
	if len(g.TeamOf) > 0 && g.TeamOf[g.AssistID] != g.TeamOf[g.ScorerID] {
		return ErrGoalAssistOtherTeam
	}
	return nil
}

// GoalLeaders devolve o(s) artilheiro(s): mais gols, ao menos 1 (empate: todos).
func GoalLeaders(goalsByPlayer map[string]int) []string {
	best := 0
	for _, n := range goalsByPlayer {
		best = max(best, n)
	}
	var out []string
	if best == 0 {
		return out
	}
	for id, n := range goalsByPlayer {
		if n == best {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}
