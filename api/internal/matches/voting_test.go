package matches

import (
	"errors"
	"testing"
)

const (
	ana = "11111111-1111-1111-1111-111111111111"
	bia = "22222222-2222-2222-2222-222222222222"
	cai = "33333333-3333-3333-3333-333333333333"
	dav = "44444444-4444-4444-4444-444444444444"
)

// validBallot é um voto que passa em todas as regras; cada caso altera um campo.
func validBallot() Ballot {
	return Ballot{
		MatchStatus:     StatusVoting,
		VoterID:         ana,
		CandidateID:     bia,
		Category:        TopScorer,
		VoterPlayed:     true,
		CandidatePlayed: true,
	}
}

func TestBallotValidate(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Ballot)
		want   error
	}{
		{"voto válido", func(*Ballot) {}, nil},
		{"votação ainda não aberta", func(b *Ballot) { b.MatchStatus = "teams_drawn" }, ErrVotingClosed},
		{"votação encerrada", func(b *Ballot) { b.MatchStatus = StatusFinished }, ErrVotingClosed},
		{"eleitor não jogou", func(b *Ballot) { b.VoterPlayed = false }, ErrNotParticipant},
		{"candidato não jogou", func(b *Ballot) { b.CandidatePlayed = false }, ErrNotParticipant},
		{"perna de pau em si mesmo", func(b *Ballot) { b.Category, b.CandidateID = WorstPlayer, ana }, ErrSelfVote},
		{"MVP em si mesmo", func(b *Ballot) { b.CandidateID = ana }, ErrSelfVote},
		{"melhor defensor em si mesmo", func(b *Ballot) { b.Category, b.CandidateID = BestDefender, ana }, ErrSelfVote},
		{"melhores passes em si mesmo", func(b *Ballot) { b.Category, b.CandidateID = BestPasser, ana }, ErrSelfVote},
		{"melhor defensor: segundo voto vale", func(b *Ballot) { b.Category, b.PreviousVotes = BestDefender, []string{cai} }, nil},
		{"melhores passes: terceiro voto", func(b *Ballot) { b.Category, b.PreviousVotes = BestPasser, []string{cai, dav} }, ErrVoteLimit},
		{"melhor gol em si mesmo vale", func(b *Ballot) { b.Category, b.CandidateID = BestGoal, ana }, nil},
		{"melhor gol: segundo voto é bloqueado", func(b *Ballot) { b.Category, b.PreviousVotes = BestGoal, []string{cai} }, ErrVoteLimit},
		{"melhor gol: terceiro voto também", func(b *Ballot) { b.Category, b.PreviousVotes = BestGoal, []string{cai, dav} }, ErrVoteLimit},
		{"mesmo jogador de novo", func(b *Ballot) { b.PreviousVotes = []string{bia} }, ErrDuplicateVote},
		{"segundo voto vale", func(b *Ballot) { b.PreviousVotes = []string{cai} }, nil},
		{"terceiro voto", func(b *Ballot) { b.PreviousVotes = []string{cai, dav} }, ErrVoteLimit},
		// Ordem das regras: a resposta mais informativa vem primeiro.
		{"fechada vence não participante", func(b *Ballot) { b.MatchStatus, b.VoterPlayed = StatusFinished, false }, ErrVotingClosed},
		{"repetido vence limite", func(b *Ballot) { b.PreviousVotes = []string{bia, cai} }, ErrDuplicateVote},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := validBallot()
			tc.change(&b)
			if err := b.Validate(); !errors.Is(err, tc.want) {
				t.Fatalf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestParseCategory(t *testing.T) {
	for _, raw := range []string{"top_scorer", "best_defender", "best_passer", "worst_player", "best_goal"} {
		got, err := ParseCategory(raw)
		if err != nil || string(got) != raw {
			t.Errorf("ParseCategory(%q) = %q, %v", raw, got, err)
		}
	}
	for _, raw := range []string{"", "mvp", "best_player", "TOP_SCORER"} {
		if _, err := ParseCategory(raw); !errors.Is(err, ErrInvalidCategory) {
			t.Errorf("ParseCategory(%q) err = %v, want ErrInvalidCategory", raw, err)
		}
	}
}

func TestCheckVotingOpen(t *testing.T) {
	if err := CheckVotingOpen(StatusVoting); err != nil {
		t.Errorf("voting: %v", err)
	}
	for _, status := range []string{"open", "closed", "teams_drawn", StatusFinished, "cancelled"} {
		if err := CheckVotingOpen(status); !errors.Is(err, ErrVotingClosed) {
			t.Errorf("%s: err = %v, want ErrVotingClosed", status, err)
		}
	}
}

// O resultado só aparece depois do encerramento, para não influenciar votos.
func TestResultsVisible(t *testing.T) {
	if !ResultsVisible(StatusFinished) {
		t.Error("finished deveria mostrar o resultado")
	}
	if ResultsVisible(StatusVoting) {
		t.Error("voting não pode mostrar o resultado")
	}
}

func TestWinnerAnnouncement(t *testing.T) {
	cases := map[Category]string{
		TopScorer:    "Bia foi eleito MVP da partida",
		BestDefender: "Bia foi eleito melhor defensor da partida",
		BestPasser:   "Bia foi eleito melhor passador da partida",
		WorstPlayer:  "Bia foi eleito perna de pau da partida",
		BestGoal:     "Bia foi eleito melhor gol da partida",
	}
	for category, want := range cases {
		if got := WinnerAnnouncement(category, "Bia"); got != want {
			t.Errorf("WinnerAnnouncement(%s) = %q, want %q", category, got, want)
		}
	}
}

// validSubmission é um envio completo que passa em todas as regras.
func validSubmission() Submission {
	return Submission{
		MatchStatus:  StatusVoting,
		VoterID:      ana,
		Participants: []string{ana, bia, cai, dav},
		Votes: map[Category][]string{
			TopScorer:   {bia, cai},
			WorstPlayer: {dav},
		},
	}
}

func TestSubmissionValidate(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Submission)
		want   error
	}{
		{"envio válido", func(*Submission) {}, nil},
		{"lista vazia desfaz a categoria", func(s *Submission) { s.Votes[TopScorer] = nil }, nil},
		{"nada enviado", func(s *Submission) { s.Votes = nil }, nil},
		{"votação fechada", func(s *Submission) { s.MatchStatus = StatusFinished }, ErrVotingClosed},
		{"votação fechada mesmo sem votos", func(s *Submission) { s.MatchStatus, s.Votes = StatusFinished, nil }, ErrVotingClosed},
		{"eleitor não jogou", func(s *Submission) { s.Participants = []string{bia, cai, dav} }, ErrNotParticipant},
		{"candidato não jogou", func(s *Submission) { s.Participants = []string{ana, bia, dav} }, ErrNotParticipant},
		{"três na mesma categoria", func(s *Submission) { s.Votes[BestGoal] = []string{bia, cai, dav} }, ErrVoteLimit},
		{"mesmo jogador duas vezes", func(s *Submission) { s.Votes[TopScorer] = []string{bia, bia} }, ErrDuplicateVote},
		{"perna de pau em si mesmo", func(s *Submission) { s.Votes[WorstPlayer] = []string{ana} }, ErrSelfVote},
		{"parcial sem complete continua valendo", func(s *Submission) { delete(s.Votes, WorstPlayer) }, nil},
		{"melhor gol: 2 candidatos bloqueado", func(s *Submission) { s.Votes[BestGoal] = []string{bia, cai} }, ErrVoteLimit},
		{"melhor gol: 1 candidato vale", func(s *Submission) { s.Votes[BestGoal] = []string{bia} }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := validSubmission()
			tc.change(&s)
			if err := s.Validate(); !errors.Is(err, tc.want) {
				t.Fatalf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

// completeSubmission é a cédula completa da PWA atual.
func completeSubmission() Submission {
	return Submission{
		MatchStatus:  StatusVoting,
		VoterID:      ana,
		Participants: []string{ana, bia, cai, dav},
		Complete:     true,
		Votes: map[Category][]string{
			TopScorer:    {bia, cai},
			BestDefender: {cai},
			BestPasser:   {bia},
			WorstPlayer:  {dav},
			BestGoal:     {},
		},
	}
}

func TestSubmissionComplete(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Submission)
		want   error
	}{
		{"cédula completa", func(*Submission) {}, nil},
		{"melhor gol é opcional", func(s *Submission) { delete(s.Votes, BestGoal) }, nil},
		{"melhor gol com 1 voto, inclusive em si mesmo", func(s *Submission) { s.Votes[BestGoal] = []string{ana} }, nil},
		{"falta melhores passes", func(s *Submission) { delete(s.Votes, BestPasser) }, ErrIncompleteBallot},
		{"perna de pau vazio", func(s *Submission) { s.Votes[WorstPlayer] = nil }, ErrIncompleteBallot},
		{"MVP vazio", func(s *Submission) { s.Votes[TopScorer] = []string{} }, ErrIncompleteBallot},
		// Erro de regra do voto vem antes do de cédula incompleta.
		{"autovoto antes de incompleta", func(s *Submission) {
			s.Votes[TopScorer] = []string{ana}
			delete(s.Votes, BestPasser)
		}, ErrSelfVote},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := completeSubmission()
			tc.change(&s)
			if err := s.Validate(); !errors.Is(err, tc.want) {
				t.Fatalf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestIncompleteBallotErrorNamesCategory(t *testing.T) {
	err := IncompleteBallotError(BestPasser)
	want := "escolha ao menos 1 jogador em cada categoria (falta Melhores passes)"
	if !errors.Is(err, ErrIncompleteBallot) || err.Error() != want {
		t.Errorf("err = %q", err)
	}
}

func TestCategoryInfos(t *testing.T) {
	infos := CategoryInfos()
	want := []Category{TopScorer, BestDefender, BestPasser, WorstPlayer, BestGoal}
	if len(infos) != len(want) {
		t.Fatalf("infos = %+v", infos)
	}
	for i := range want {
		if infos[i].Key != want[i] || infos[i].Order != i+1 {
			t.Fatalf("infos[%d] = %+v", i, infos[i])
		}
	}
	mvp, worst, goal := infos[0], infos[3], infos[4]
	if mvp.Label != "MVP da partida" || mvp.MinVotes != 1 || mvp.MaxVotes != 2 || mvp.AllowSelf || !mvp.Scored {
		t.Errorf("MVP = %+v", mvp)
	}
	if goal.MinVotes != 0 || goal.MaxVotes != 1 || !goal.AllowSelf || goal.Scored {
		t.Errorf("melhor gol = %+v", goal)
	}
	if worst.Polarity != "negative" {
		t.Errorf("perna de pau = %+v", worst)
	}
}
