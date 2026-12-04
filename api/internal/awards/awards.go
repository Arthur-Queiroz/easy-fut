// Package awards concentra as regras de domínio dos cards comemorativos da
// votação (validação de configurações, montagem de prompt e legenda WhatsApp).
package awards

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"futdarapaziada/api/internal/matches"
)

const (
	StatusPending    = "pending"
	StatusGenerating = "generating"
	StatusReady      = "ready"
	StatusFailed     = "failed"

	WhatsAppPending = "pending"
	WhatsAppSent    = "sent"
	WhatsAppFailed  = "failed"
	WhatsAppSkipped = "skipped"

	MaxPromptExtraRunes = 400
	MaxGenerationTries  = 3
)

var (
	ErrMatchNotFinished    = errors.New("os cards só podem ser gerados depois que a votação for encerrada")
	ErrInvalidGroupJID     = errors.New("informe o ID do grupo do WhatsApp terminando em @g.us")
	ErrPromptExtraTooLong  = errors.New("instruções extras de estilo devem ter no máximo 400 caracteres")
	ErrGeminiNotConfigured = errors.New("geração de imagens indisponível: GEMINI_API_KEY não configurada no servidor")
	ErrNoVoteWinners       = errors.New("não há vencedores registrados na votação desta partida")
	ErrAwardNotReady       = errors.New("o card ainda não está pronto para envio no WhatsApp")
	ErrWhatsAppGroupUnset  = errors.New("configure o ID do grupo do WhatsApp em Configurações antes de enviar")
)

// CanGenerateForMatch garante que os cards só nasçam após o encerramento da votação.
func CanGenerateForMatch(matchStatus string) error {
	if matchStatus != "finished" {
		return ErrMatchNotFinished
	}
	return nil
}

// ValidateGroupJID aceita vazio (desativado) ou um JID de grupo do WhatsApp
// (<digitos>@g.us ou <digitos>-<digitos>@g.us).
func ValidateGroupJID(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if !strings.HasSuffix(trimmed, "@g.us") {
		return "", ErrInvalidGroupJID
	}
	local := strings.TrimSuffix(trimmed, "@g.us")
	if local == "" {
		return "", ErrInvalidGroupJID
	}
	parts := strings.Split(local, "-")
	if len(parts) > 2 {
		return "", ErrInvalidGroupJID
	}
	for _, p := range parts {
		if p == "" {
			return "", ErrInvalidGroupJID
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return "", ErrInvalidGroupJID
			}
		}
	}
	return trimmed, nil
}

// ValidatePromptExtra valida o tamanho das instruções adicionais configuradas pelo admin.
func ValidatePromptExtra(text string) error {
	if utf8.RuneCountInString(strings.TrimSpace(text)) > MaxPromptExtraRunes {
		return ErrPromptExtraTooLong
	}
	return nil
}

type WinnerInfo struct {
	UserID    string `json:"user_id"`
	Name      string `json:"name"`
	Votes     int    `json:"votes"`
	HasAvatar bool   `json:"has_avatar"`
}

type PromptInput struct {
	Category      matches.Category
	MatchDate     string // YYYY-MM-DD
	Venue         string
	Winners       []WinnerInfo
	AvatarCount   int
	ExtraGuidance string
}

type categoryTheme struct {
	Title string
	Emoji string
	Style string
}

func themeFor(cat matches.Category) categoryTheme {
	switch cat {
	case matches.TopScorer:
		return categoryTheme{
			Title: "MVP da Partida",
			Emoji: "🏆",
			Style: "tom épico de premiação de futebol profissional, paleta dourada e verde esmeralda, luzes de estádio noturno, troféu brilhante ao fundo e destaque de craque do jogo",
		}
	case matches.BestDefender:
		return categoryTheme{
			Title: "Melhor Defensor",
			Emoji: "🛡️",
			Style: "tom épico e imponente, paleta azul royal e prata metálico, elementos de escudo e muralha impenetrável, holofotes de estádio",
		}
	case matches.BestPasser:
		return categoryTheme{
			Title: "Melhores Passes",
			Emoji: "🎯",
			Style: "tom épico de maestro do meio-campo, paleta turquesa e dourado, linhas luminosas de trajetória de passe e visão de jogo",
		}
	case matches.BestGoal:
		return categoryTheme{
			Title: "Melhor Gol",
			Emoji: "⚽",
			Style: "tom cinemático e explosivo de golaço, paleta laranja fogo e dourado, bola com rastro de energia indo no ângulo da rede",
		}
	case matches.WorstPlayer:
		return categoryTheme{
			Title: "Perna de Pau",
			Emoji: "🥴",
			Style: "tom bem-humorado e zoeira leve de pelada entre amigos (sem ofensa pesada), paleta roxa/amarela vibrante, estética cômica de card esportivo com detalhes divertidos como bola isolada na lua, cone de treino ou chuteira trocada",
		}
	default:
		return categoryTheme{
			Title: string(cat),
			Emoji: "🏅",
			Style: "card esportivo moderno de futebol com luzes de estádio",
		}
	}
}

// BuildPrompt monta o prompt de geração de imagem para o Gemini em formato retrato 3:4.
func BuildPrompt(in PromptInput) string {
	theme := themeFor(in.Category)
	names := make([]string, 0, len(in.Winners))
	for _, w := range in.Winners {
		if strings.TrimSpace(w.Name) != "" {
			names = append(names, strings.TrimSpace(w.Name))
		}
	}
	namesLabel := joinNames(names)
	dateLabel := formatDateFullBR(in.MatchDate)

	var b strings.Builder
	fmt.Fprintf(&b, "Crie um card/pôster esportivo moderno de futebol (estilo premiação FIFA/Ultimate Team), em formato retrato 3:4, com todos os textos em português do Brasil.\n")
	fmt.Fprintf(&b, "Categoria: %q.\n", theme.Title)
	fmt.Fprintf(&b, "Vencedor(es) em destaque: %q.\n", namesLabel)
	if dateLabel != "" {
		fmt.Fprintf(&b, "Data da partida: %s.\n", dateLabel)
	}
	if strings.TrimSpace(in.Venue) != "" {
		fmt.Fprintf(&b, "Local: %s.\n", strings.TrimSpace(in.Venue))
	}
	fmt.Fprintf(&b, "Estilo visual: %s.\n", theme.Style)

	if len(names) > 1 {
		fmt.Fprintf(&b, "Houve empate nesta categoria: componha todos os %d vencedores juntos no mesmo pôster, lado a lado, exibindo claramente todos os nomes (%s).\n", len(names), namesLabel)
	}

	if in.AvatarCount > 0 {
		fmt.Fprintf(&b, "Use a(s) %d foto de referência anexada(s) para preservar a fisionomia/rosto do(s) jogador(es) vencedor(es), integrando-o(s) com uniforme esportivo ao cenário do card.\n", in.AvatarCount)
	} else {
		fmt.Fprintf(&b, "Não há foto de referência: crie uma ilustração esportiva estilizada sem rosto real (silhueta dramática, jogador de costas com camisa ou troféu/escudo em destaque) valorizando o nome %q na tipografia.\n", namesLabel)
	}

	fmt.Fprintf(&b, "Tipografia limpa, legível e sem erros ortográficos em português: título %q no topo, nome %q em destaque na parte inferior e selo discreto \"Easy Fut\" com a data.\n", theme.Title, namesLabel)

	if extra := strings.TrimSpace(in.ExtraGuidance); extra != "" {
		fmt.Fprintf(&b, "Instruções extras do grupo: %s.\n", extra)
	}
	return b.String()
}

type CaptionInput struct {
	Category  matches.Category
	MatchDate string // YYYY-MM-DD
	Winners   []string
	Votes     int
}

// BuildCaption gera a legenda que acompanha a imagem no grupo do WhatsApp.
func BuildCaption(in CaptionInput) string {
	theme := themeFor(in.Category)
	dateShort := formatDateShortBR(in.MatchDate)
	names := joinNames(in.Winners)

	voteWord := "votos"
	if in.Votes == 1 {
		voteWord = "voto"
	}
	header := fmt.Sprintf("%s *%s*", theme.Emoji, theme.Title)
	if dateShort != "" {
		header += fmt.Sprintf(" (%s)", dateShort)
	}
	if in.Votes > 0 {
		return fmt.Sprintf("%s\n%s — %d %s", header, names, in.Votes, voteWord)
	}
	return fmt.Sprintf("%s\n%s", header, names)
}

func joinNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	case 2:
		return names[0] + " e " + names[1]
	default:
		return strings.Join(names[:len(names)-1], ", ") + " e " + names[len(names)-1]
	}
}

func formatDateFullBR(iso string) string {
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return t.Format("02/01/2006")
}

func formatDateShortBR(iso string) string {
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return t.Format("02/01")
}
