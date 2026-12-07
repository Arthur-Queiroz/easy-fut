package matches

import "errors"

var (
	ErrParticipantsLocked  = errors.New("só é possível ajustar participantes antes do encerramento da votação")
	ErrParticipantHasGoals = errors.New("remova primeiro os gols ou assistências registrados para este jogador na partida")
)

// CheckParticipantsEditable permite que o admin ajuste quem jogou enquanto a
// partida não estiver finalizada nem cancelada (inclusive durante a votação).
func CheckParticipantsEditable(status string) error {
	switch status {
	case "open", "closed", "teams_drawn", StatusVoting:
		return nil
	default:
		return ErrParticipantsLocked
	}
}
