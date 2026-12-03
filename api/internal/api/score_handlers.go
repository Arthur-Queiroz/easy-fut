package api

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"futdarapaziada/api/internal/matches"
	"futdarapaziada/api/internal/store"
)

// Score de jogadores: gols, notas, pesos e ranking
// (.agents/specs/design/2026-12-03-score-de-jogadores.md).

func (s *Server) handleVoteCategories(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, matches.CategoryInfos())
}

// goalLeaderIDs aplica a regra do artilheiro ao resumo de gols da partida.
func goalLeaderIDs(summary []store.PlayerGoals) []string {
	goals := make(map[string]int, len(summary))
	for _, p := range summary {
		goals[p.UserID] = p.Goals
	}
	return matches.GoalLeaders(goals)
}

// --- Gols e assistências ---

func (s *Server) handleListGoals(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	match, err := s.store.MatchByID(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	goals, err := s.store.Goals(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	summary, err := s.store.PlayerGoalSummary(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"goals":              orEmpty(goals),
		"players":            orEmpty(summary),
		"goal_leaders":       orEmpty(goalLeaderIDs(summary)),
		"stats_confirmed_at": match.StatsConfirmedAt,
	})
}

// decodeGoal lê o corpo do gol, carrega os fatos da partida e aplica o
// domínio. Responde o erro e devolve false se não der.
func (s *Server) decodeGoal(w http.ResponseWriter, r *http.Request, matchID string) (store.GoalInput, bool) {
	var body struct {
		ScorerID  string  `json:"scorer_id"`
		AssistID  *string `json:"assist_id"`
		ReplayRef string  `json:"replay_ref"`
	}
	if !decodeJSON(w, r, &body) {
		return store.GoalInput{}, false
	}
	assist := ""
	if body.AssistID != nil {
		assist = *body.AssistID
	}
	if _, err := uuid.Parse(body.ScorerID); err != nil {
		writeStoreError(w, matches.ErrGoalScorer)
		return store.GoalInput{}, false
	}
	if _, err := uuid.Parse(assist); assist != "" && err != nil {
		writeStoreError(w, matches.ErrGoalAssist)
		return store.GoalInput{}, false
	}
	if len(body.ReplayRef) > 60 {
		writeError(w, http.StatusBadRequest, "o trecho do replay tem no máximo 60 caracteres")
		return store.GoalInput{}, false
	}

	match, err := s.store.MatchByID(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return store.GoalInput{}, false
	}
	if err := matches.CheckGoalsEditable(match.Status); err != nil {
		writeStoreError(w, err)
		return store.GoalInput{}, false
	}
	participants, err := s.store.MatchParticipants(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return store.GoalInput{}, false
	}
	teams, err := s.store.Teams(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return store.GoalInput{}, false
	}
	teamOf := map[string]string{}
	for _, t := range teams {
		for _, m := range t.Members {
			teamOf[m.UserID] = t.ID
		}
	}
	goal := matches.Goal{ScorerID: body.ScorerID, AssistID: assist, Participants: participants, TeamOf: teamOf}
	if err := goal.Validate(); err != nil {
		writeStoreError(w, err)
		return store.GoalInput{}, false
	}
	in := store.GoalInput{ScorerID: body.ScorerID, ReplayRef: strings.TrimSpace(body.ReplayRef)}
	if assist != "" {
		in.AssistID = &assist
	}
	return in, true
}

func (s *Server) handleCreateGoal(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	in, ok := s.decodeGoal(w, r, matchID)
	if !ok {
		return
	}
	goal, err := s.store.CreateGoal(r.Context(), matchID, in, currentUser(r).ID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := s.store.RecomputeScores(r.Context(), matchID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, goal)
}

func (s *Server) handleUpdateGoal(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	in, ok := s.decodeGoal(w, r, matchID)
	if !ok {
		return
	}
	goal, err := s.store.UpdateGoal(r.Context(), matchID, r.PathValue("goalId"), in)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := s.store.RecomputeScores(r.Context(), matchID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, goal)
}

func (s *Server) handleDeleteGoal(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	match, err := s.store.MatchByID(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := matches.CheckGoalsEditable(match.Status); err != nil {
		writeStoreError(w, err)
		return
	}
	if err := s.store.DeleteGoal(r.Context(), matchID, r.PathValue("goalId")); err != nil {
		writeStoreError(w, err)
		return
	}
	if err := s.store.RecomputeScores(r.Context(), matchID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleConfirmStats encerra a revisão do replay: o artilheiro vira oficial e
// as notas deixam de ser provisórias. Pode ser repetido após correções.
func (s *Server) handleConfirmStats(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	user := currentUser(r)
	match, err := s.store.MatchByID(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err := matches.CheckGoalsEditable(match.Status); err != nil {
		writeStoreError(w, err)
		return
	}
	if err := s.store.ConfirmStats(r.Context(), matchID, user.ID); err != nil {
		writeStoreError(w, err)
		return
	}
	if match.StatsConfirmedAt == nil {
		s.logGoalLeaders(r, matchID)
	}
	if err := s.store.RecomputeScores(r.Context(), matchID); err != nil {
		writeStoreError(w, err)
		return
	}
	s.store.SyncAchievementsAndLog(r.Context())
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) logGoalLeaders(r *http.Request, matchID string) {
	summary, err := s.store.PlayerGoalSummary(r.Context(), matchID)
	if err != nil {
		return
	}
	leaders := goalLeaderIDs(summary)
	for _, p := range summary {
		for _, id := range leaders {
			if p.UserID == id {
				unit := "gols"
				if p.Goals == 1 {
					unit = "gol"
				}
				s.store.LogActivity(r.Context(), nil, "goal_leader",
					fmt.Sprintf("%s foi o artilheiro da partida com %d %s", p.Name, p.Goals, unit))
			}
		}
	}
}

// --- Notas ---

func (s *Server) handleMatchScores(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	match, err := s.store.MatchByID(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if reason := matches.ScoresUnavailableReason(match.Status, match.ScoringEnabled); reason != "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"available": false, "reason": reason, "provisional": false, "scores": []any{},
		})
		return
	}
	scores, err := s.store.MatchScores(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"available":   true,
		"reason":      "",
		"provisional": match.StatsConfirmedAt == nil,
		"scores":      orEmpty(scores),
	})
}

func (s *Server) handleRecomputeScores(w http.ResponseWriter, r *http.Request) {
	if err := s.store.RecomputeScores(r.Context(), r.PathValue("id")); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// recomputeScores é chamado ao finalizar a votação; uma falha não desfaz o
// encerramento, só fica no log (o admin pode recalcular depois).
func (s *Server) recomputeScores(r *http.Request, matchID string) {
	if err := s.store.RecomputeScores(r.Context(), matchID); err != nil {
		log.Printf("notas da partida %s: %v", matchID, err)
	}
}

func (s *Server) handleGetScoreSettings(w http.ResponseWriter, r *http.Request) {
	weights, err := s.store.ScoreWeights(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, weights)
}

// handleUpdateScoreSettings aceita o objeto completo ou parcial: o corpo é
// decodificado por cima dos pesos atuais.
func (s *Server) handleUpdateScoreSettings(w http.ResponseWriter, r *http.Request) {
	weights, err := s.store.ScoreWeights(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if !decodeJSON(w, r, &weights) {
		return
	}
	if err := weights.Validate(); err != nil {
		writeStoreError(w, err)
		return
	}
	if err := s.store.SetScoreWeights(r.Context(), weights); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, weights)
}

// --- Ranking ---

var monthNames = []string{"janeiro", "fevereiro", "março", "abril", "maio", "junho",
	"julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}

var errRankingPeriod = errors.New("período inválido: use period=month&month=AAAA-MM, period=season&year=AAAA ou period=all")

// rankingPeriod traduz a query string em intervalo [from, to) e rótulo.
func rankingPeriod(q map[string][]string, now time.Time) (period, label, from, to string, err error) {
	get := func(k string) string {
		if v := q[k]; len(v) > 0 {
			return v[0]
		}
		return ""
	}
	switch period = get("period"); period {
	case "", "month":
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		if m := get("month"); m != "" {
			if start, err = time.Parse("2006-01", m); err != nil {
				return "", "", "", "", errRankingPeriod
			}
		}
		label = fmt.Sprintf("%s de %d", monthNames[start.Month()-1], start.Year())
		return "month", label, start.Format("2006-01-02"), start.AddDate(0, 1, 0).Format("2006-01-02"), nil
	case "season":
		year := now.Year()
		if y := get("year"); y != "" {
			if year, err = strconv.Atoi(y); err != nil || year < 2000 || year > 9998 {
				return "", "", "", "", errRankingPeriod
			}
		}
		return period, fmt.Sprintf("temporada %d", year),
			fmt.Sprintf("%04d-01-01", year), fmt.Sprintf("%04d-01-01", year+1), nil
	case "all":
		return period, "geral", "0001-01-01", "9999-12-31", nil
	}
	return "", "", "", "", errRankingPeriod
}

func (s *Server) handleRankings(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		now = now.In(loc)
	}
	period, label, from, to, err := rankingPeriod(r.URL.Query(), now)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	total, err := s.store.ScoredMatchCount(r.Context(), from, to)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	weights, err := s.store.ScoreWeights(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	entries, err := s.store.Ranking(r.Context(), from, to)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	minMatches := weights.RankingMinMatches(total)

	players, below := []store.RankingEntry{}, []store.RankingEntry{}
	for _, e := range entries {
		if e.Matches >= minMatches {
			e.Position = len(players) + 1
			players = append(players, e)
		} else {
			below = append(below, e)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"period":        period,
		"label":         label,
		"total_matches": total,
		"min_matches":   minMatches,
		"players":       players,
		"below_min":     below,
	})
}
