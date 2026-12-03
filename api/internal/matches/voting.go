// Package matches reúne as regras de domínio das partidas. Ele não conhece
// HTTP nem banco: recebe os fatos já carregados e decide se a ação vale.
package matches

import (
	"errors"
	"fmt"
	"slices"
)

// Estados da partida usados pelas regras de votação.
const (
	StatusVoting   = "voting"
	StatusFinished = "finished"
)

// Category é uma das categorias da votação pós-jogo.
type Category string

// TopScorer é o voto de MVP (melhor jogador). A chave continua "top_scorer"
// por compatibilidade com a PWA anterior; artilheiro agora é quem fez mais
// gols (ver goals.go), não um voto.
const (
	TopScorer    Category = "top_scorer"
	BestDefender Category = "best_defender"
	BestPasser   Category = "best_passer"
	WorstPlayer  Category = "worst_player"
	BestGoal     Category = "best_goal" // FUT-005: opcional, 1 voto, fora da nota
)

// Categories lista as categorias na ordem em que são apresentadas.
var Categories = []Category{TopScorer, BestDefender, BestPasser, WorstPlayer, BestGoal}

// MaxVotesPerCategory é quantos jogadores distintos cada participante pode
// votar em uma categoria. best_goal é exceção: apenas 1 voto (o gol da
// partida é único — decisão do Arthur em 2026-10-25).
const MaxVotesPerCategory = 2

// MaxVotesFor devolve o limite por categoria (2 votos; 1 no melhor gol).
func MaxVotesFor(c Category) int {
	if c == BestGoal {
		return 1
	}
	return MaxVotesPerCategory
}

// MinVotesFor é o mínimo exigido numa cédula completa: 1 voto obrigatório nas
// categorias que entram na nota; melhor gol é opcional.
func MinVotesFor(c Category) int {
	if c.Scored() {
		return 1
	}
	return 0
}

// Scored diz se a categoria entra na nota do jogador.
func (c Category) Scored() bool {
	return c != BestGoal
}

// AllowsSelfVote: só no melhor gol vale votar em si mesmo.
func (c Category) AllowsSelfVote() bool {
	return c == BestGoal
}

var (
	ErrInvalidCategory = errors.New("categoria inválida")
	ErrVotingClosed    = errors.New("a votação desta partida não está aberta")
	ErrNotParticipant  = errors.New("somente quem participou da partida pode votar e receber votos")
	ErrSelfVote        = errors.New("não vale votar em si mesmo nessa categoria")
	ErrDuplicateVote   = errors.New("você já votou neste jogador nesta categoria")
	// ErrVoteLimit é o sentinel; a mensagem exibida vem de VoteLimitError,
	// que envolve este erro com o número correto da categoria (2 ou 1).
	ErrVoteLimit = errors.New("você já usou seu(s) 2 voto(s) nesta categoria")
	// ErrIncompleteBallot: a cédula completa precisa de 1 voto em cada
	// categoria obrigatória; a mensagem final vem de IncompleteBallotError.
	ErrIncompleteBallot = errors.New("escolha ao menos 1 jogador em cada categoria")
)

// IncompleteBallotError diz qual categoria ficou sem voto.
func IncompleteBallotError(c Category) error {
	return fmt.Errorf("%w (falta %s)", ErrIncompleteBallot, c.Title())
}

// VoteLimitError envolve o sentinel com o número correto da categoria
// (2 votos; 1 no melhor gol). O texto do sentinel cobre o caso comum (2).
func VoteLimitError(c Category) error {
	n := MaxVotesFor(c)
	if n == MaxVotesPerCategory {
		return ErrVoteLimit
	}
	return fmt.Errorf("%w (melhor gol vale apenas %d voto)", ErrVoteLimit, n)
}

func ParseCategory(raw string) (Category, error) {
	if c := Category(raw); slices.Contains(Categories, c) {
		return c, nil
	}
	return "", ErrInvalidCategory
}

// Label é o nome da categoria como o grupo fala ("foi eleito <label>").
func (c Category) Label() string {
	switch c {
	case BestDefender:
		return "melhor defensor"
	case BestPasser:
		return "melhor passador"
	case WorstPlayer:
		return "perna de pau"
	case BestGoal:
		return "melhor gol"
	}
	return "MVP"
}

// Title é o nome da categoria na tela de votação e no resultado.
func (c Category) Title() string {
	switch c {
	case BestDefender:
		return "Melhor defensor"
	case BestPasser:
		return "Melhores passes"
	case WorstPlayer:
		return "Perna de pau"
	case BestGoal:
		return "Melhor gol"
	}
	return "MVP da partida"
}

// CategoryInfo descreve a categoria para a PWA (GET /vote-categories).
type CategoryInfo struct {
	Key       Category `json:"key"`
	Label     string   `json:"label"`
	Title     string   `json:"title"`
	Polarity  string   `json:"polarity"`
	MinVotes  int      `json:"min_votes"`
	MaxVotes  int      `json:"max_votes"`
	AllowSelf bool     `json:"allow_self"`
	Scored    bool     `json:"scored"`
	Order     int      `json:"order"`
}

// CategoryInfos lista as categorias com suas regras, na ordem de exibição.
func CategoryInfos() []CategoryInfo {
	out := make([]CategoryInfo, 0, len(Categories))
	for i, c := range Categories {
		polarity := "positive"
		if c == WorstPlayer {
			polarity = "negative"
		}
		out = append(out, CategoryInfo{
			Key: c, Label: c.Title(), Title: c.Label(), Polarity: polarity,
			MinVotes: MinVotesFor(c), MaxVotes: MaxVotesFor(c),
			AllowSelf: c.AllowsSelfVote(), Scored: c.Scored(), Order: i + 1,
		})
	}
	return out
}

// CheckVotingOpen vale para votar e para desfazer um voto.
func CheckVotingOpen(matchStatus string) error {
	if matchStatus != StatusVoting {
		return ErrVotingClosed
	}
	return nil
}

// ResultsVisible esconde a apuração enquanto a votação está aberta, para não
// influenciar quem ainda vai votar.
func ResultsVisible(matchStatus string) bool {
	return matchStatus == StatusFinished
}

// Ballot reúne o que é preciso saber para decidir se um voto vale.
// Participar da partida é ter confirmado presença (going).
type Ballot struct {
	MatchStatus     string
	VoterID         string
	CandidateID     string
	Category        Category
	VoterPlayed     bool
	CandidatePlayed bool
	PreviousVotes   []string // candidatos que o eleitor já votou nesta categoria
}

// Validate aplica as regras na ordem em que a mensagem é mais útil a quem
// vota: votação aberta, participação, voto em si mesmo, repetição e limite.
func (b Ballot) Validate() error {
	if err := CheckVotingOpen(b.MatchStatus); err != nil {
		return err
	}
	if !b.VoterPlayed || !b.CandidatePlayed {
		return ErrNotParticipant
	}
	if !b.Category.AllowsSelfVote() && b.CandidateID == b.VoterID {
		return ErrSelfVote
	}
	if slices.Contains(b.PreviousVotes, b.CandidateID) {
		return ErrDuplicateVote
	}
	if len(b.PreviousVotes) >= MaxVotesFor(b.Category) {
		return VoteLimitError(b.Category)
	}
	return nil
}

// Submission é o voto completo de um participante, como a PWA envia em
// "Enviar votos": para cada categoria, os candidatos que devem valer. Uma
// lista vazia desfaz os votos da categoria; uma categoria ausente fica como
// está.
//
// Complete marca a cédula completa da PWA atual: as categorias obrigatórias
// precisam de ao menos 1 voto. Sem Complete (PWA anterior em cache) valem só
// os limites, para não travar quem ainda não atualizou o app.
type Submission struct {
	MatchStatus  string
	VoterID      string
	Votes        map[Category][]string
	Participants []string // quem confirmou presença (going)
	Complete     bool
}

// Validate aplica a cada candidato as regras de Ballot, como se os votos da
// categoria fossem dados um a um na ordem enviada.
func (s Submission) Validate() error {
	if err := CheckVotingOpen(s.MatchStatus); err != nil {
		return err
	}
	if !slices.Contains(s.Participants, s.VoterID) {
		return ErrNotParticipant
	}
	for _, c := range Categories {
		candidates := s.Votes[c]
		for i, candidate := range candidates {
			b := Ballot{
				MatchStatus:     s.MatchStatus,
				VoterID:         s.VoterID,
				CandidateID:     candidate,
				Category:        c,
				VoterPlayed:     true,
				CandidatePlayed: slices.Contains(s.Participants, candidate),
				PreviousVotes:   candidates[:i],
			}
			if err := b.Validate(); err != nil {
				return err
			}
		}
	}
	if s.Complete {
		for _, c := range Categories {
			if len(s.Votes[c]) < MinVotesFor(c) {
				return IncompleteBallotError(c)
			}
		}
	}
	return nil
}

// WinnerAnnouncement é o texto do feed de atividade para cada vencedor.
func WinnerAnnouncement(c Category, winnerName string) string {
	return fmt.Sprintf("%s foi eleito %s da partida", winnerName, c.Label())
}
