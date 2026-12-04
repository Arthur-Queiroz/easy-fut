package awards

import (
	"errors"
	"strings"
	"testing"

	"futdarapaziada/api/internal/matches"
)

func TestCanGenerateForMatch(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   error
	}{
		{"partida finalizada permite", "finished", nil},
		{"partida em votacao recusa", "voting", ErrMatchNotFinished},
		{"partida aberta recusa", "open", ErrMatchNotFinished},
		{"partida cancelada recusa", "cancelled", ErrMatchNotFinished},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := CanGenerateForMatch(tc.status)
			if !errors.Is(err, tc.want) {
				t.Fatalf("CanGenerateForMatch(%q) = %v; esperado %v", tc.status, err, tc.want)
			}
		})
	}
}

func TestValidateGroupJID(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{"vazio desativa envio", "", "", nil},
		{"espacos vira vazio", "   ", "", nil},
		{"jid moderno valido", "120363123456789012@g.us", "120363123456789012@g.us", nil},
		{"jid antigo com hifen valido", "5511999999999-1620000000@g.us", "5511999999999-1620000000@g.us", nil},
		{"remove espacos ao redor", "  120363123456789012@g.us \n", "120363123456789012@g.us", nil},
		{"sem sufixo g.us recusa", "120363123456789012", "", ErrInvalidGroupJID},
		{"jid individual recusa", "5511999999999@s.whatsapp.net", "", ErrInvalidGroupJID},
		{"caracteres invalidos recusa", "grupo-legal@g.us", "", ErrInvalidGroupJID},
		{"so sufixo recusa", "@g.us", "", ErrInvalidGroupJID},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ValidateGroupJID(tc.raw)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateGroupJID(%q) erro = %v; esperado %v", tc.raw, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("ValidateGroupJID(%q) = %q; esperado %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestValidatePromptExtra(t *testing.T) {
	if err := ValidatePromptExtra(""); err != nil {
		t.Fatalf("vazio deveria ser aceito: %v", err)
	}
	if err := ValidatePromptExtra(strings.Repeat("a", MaxPromptExtraRunes)); err != nil {
		t.Fatalf("limite exato deveria ser aceito: %v", err)
	}
	if err := ValidatePromptExtra(strings.Repeat("a", MaxPromptExtraRunes+1)); !errors.Is(err, ErrPromptExtraTooLong) {
		t.Fatalf("acima do limite = %v; esperado %v", err, ErrPromptExtraTooLong)
	}
}

func TestBuildPrompt(t *testing.T) {
	t.Run("mvp com avatar unico", func(t *testing.T) {
		p := BuildPrompt(PromptInput{
			Category:      matches.TopScorer,
			MatchDate:     "2026-12-03",
			Venue:         "Arena Fut",
			Winners:       []WinnerInfo{{Name: "João Silva", HasAvatar: true}},
			AvatarCount:   1,
			ExtraGuidance: "Camisa verde e branca do Easy Fut",
		})
		for _, want := range []string{"MVP da Partida", "João Silva", "03/12/2026", "3:4", "foto de referência", "Camisa verde e branca do Easy Fut"} {
			if !strings.Contains(p, want) {
				t.Errorf("prompt não contém %q:\n%s", want, p)
			}
		}
		if strings.Contains(p, "Arena Fut") {
			t.Errorf("prompt não deveria incluir o local da partida:\n%s", p)
		}
	})

	t.Run("perna de pau sem avatar tem tom bem-humorado", func(t *testing.T) {
		p := BuildPrompt(PromptInput{
			Category:    matches.WorstPlayer,
			MatchDate:   "2026-12-03",
			Winners:     []WinnerInfo{{Name: "Carlos Souza", HasAvatar: false}},
			AvatarCount: 0,
		})
		for _, want := range []string{"Perna de Pau", "Carlos Souza", "bem-humorado", "sem rosto real"} {
			if !strings.Contains(p, want) {
				t.Errorf("prompt não contém %q:\n%s", want, p)
			}
		}
	})

	t.Run("empate junta todos os vencedores", func(t *testing.T) {
		p := BuildPrompt(PromptInput{
			Category:  matches.BestDefender,
			MatchDate: "2026-12-03",
			Winners: []WinnerInfo{
				{Name: "Bruno", HasAvatar: true},
				{Name: "Diego", HasAvatar: false},
			},
			AvatarCount: 1,
		})
		for _, want := range []string{"Melhor Defensor", "Bruno", "Diego", "empate"} {
			if !strings.Contains(p, want) {
				t.Errorf("prompt não contém %q:\n%s", want, p)
			}
		}
	})
}

func TestBuildCaption(t *testing.T) {
	single := BuildCaption(CaptionInput{
		Category:  matches.TopScorer,
		MatchDate: "2026-12-03",
		Winners:   []string{"João Silva"},
		Votes:     6,
	})
	if !strings.Contains(single, "MVP da Partida") || !strings.Contains(single, "03/12") || !strings.Contains(single, "João Silva") || !strings.Contains(single, "6 votos") {
		t.Fatalf("legenda inesperada: %q", single)
	}

	tie := BuildCaption(CaptionInput{
		Category:  matches.WorstPlayer,
		MatchDate: "2026-12-03",
		Winners:   []string{"Bruno", "Diego"},
		Votes:     1,
	})
	if !strings.Contains(tie, "Perna de Pau") || !strings.Contains(tie, "Bruno e Diego") || !strings.Contains(tie, "1 voto") {
		t.Fatalf("legenda de empate inesperada: %q", tie)
	}
}
