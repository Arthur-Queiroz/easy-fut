package store

import (
	"context"
	"encoding/json"
	"strconv"

	"futdarapaziada/api/internal/matches"
)

// scoreSettingKeys liga cada peso da nota à sua chave na tabela settings.
var scoreSettingKeys = []struct {
	key string
	ptr func(*matches.ScoreWeights) *float64
}{
	{"score_base", func(w *matches.ScoreWeights) *float64 { return &w.Base }},
	{"score_mvp_weight", func(w *matches.ScoreWeights) *float64 { return &w.MVPWeight }},
	{"score_mvp_bonus", func(w *matches.ScoreWeights) *float64 { return &w.MVPBonus }},
	{"score_defender_weight", func(w *matches.ScoreWeights) *float64 { return &w.DefenderWeight }},
	{"score_passer_weight", func(w *matches.ScoreWeights) *float64 { return &w.PasserWeight }},
	{"score_goal_points", func(w *matches.ScoreWeights) *float64 { return &w.GoalPoints }},
	{"score_goal_cap", func(w *matches.ScoreWeights) *float64 { return &w.GoalCap }},
	{"score_assist_points", func(w *matches.ScoreWeights) *float64 { return &w.AssistPoints }},
	{"score_assist_cap", func(w *matches.ScoreWeights) *float64 { return &w.AssistCap }},
	{"score_worst_per_vote", func(w *matches.ScoreWeights) *float64 { return &w.WorstPerVote }},
	{"score_worst_cap", func(w *matches.ScoreWeights) *float64 { return &w.WorstCap }},
	{"ranking_min_pct", func(w *matches.ScoreWeights) *float64 { return &w.RankingMinPct }},
}

// ScoreWeights lê os pesos configurados, com os padrões da spec no que faltar
// ou estiver inválido.
func (s *Store) ScoreWeights(ctx context.Context) (matches.ScoreWeights, error) {
	w := matches.DefaultScoreWeights()
	settings, err := s.Settings(ctx)
	if err != nil {
		return w, err
	}
	for _, k := range scoreSettingKeys {
		if raw, ok := settings[k.key]; ok {
			if v, err := strconv.ParseFloat(raw, 64); err == nil {
				*k.ptr(&w) = v
			}
		}
	}
	if w.Validate() != nil {
		return matches.DefaultScoreWeights(), nil
	}
	return w, nil
}

// SetScoreWeights grava todos os pesos.
func (s *Store) SetScoreWeights(ctx context.Context, w matches.ScoreWeights) error {
	for _, k := range scoreSettingKeys {
		if err := s.SetSetting(ctx, k.key, strconv.FormatFloat(*k.ptr(&w), 'f', -1, 64)); err != nil {
			return err
		}
	}
	return nil
}

// RecomputeScores recalcula e grava as notas da partida. Só partidas
// finalizadas e posteriores às notas têm nota; nas demais apaga o que houver.
func (s *Store) RecomputeScores(ctx context.Context, matchID string) error {
	match, err := s.MatchByID(ctx, matchID)
	if err != nil {
		return err
	}
	if matches.ScoresUnavailableReason(match.Status, match.ScoringEnabled) != "" {
		_, err := s.pool.Exec(ctx, `delete from match_player_scores where match_id = $1`, matchID)
		return err
	}

	weights, err := s.ScoreWeights(ctx)
	if err != nil {
		return err
	}
	input, err := s.scoreInput(ctx, matchID)
	if err != nil {
		return err
	}
	results := matches.ComputeScores(input, weights)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `delete from match_player_scores where match_id = $1`, matchID); err != nil {
		return err
	}
	for _, r := range results {
		breakdown, err := json.Marshal(r.Breakdown)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into match_player_scores (match_id, user_id, score, breakdown, formula_version)
			values ($1, $2, $3, $4, $5)`,
			matchID, r.UserID, r.Score, breakdown, matches.ScoreFormulaVersion); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// scoreInput junta participantes, eleitores, votos recebidos, gols e assistências.
func (s *Store) scoreInput(ctx context.Context, matchID string) (matches.ScoreInput, error) {
	var in matches.ScoreInput
	ids, err := s.MatchParticipants(ctx, matchID)
	if err != nil {
		return in, err
	}
	players := map[string]*matches.ScorePlayer{}
	for _, id := range ids {
		players[id] = &matches.ScorePlayer{UserID: id, Votes: map[matches.Category]int{}}
	}

	// Eleitor é quem votou em alguma categoria que entra na nota.
	rows, err := s.pool.Query(ctx, `
		select distinct voter_id from votes
		where match_id = $1 and category <> 'best_goal'`, matchID)
	if err != nil {
		return in, err
	}
	voters, err := collectIDs(rows)
	rows.Close()
	if err != nil {
		return in, err
	}
	in.Voters = len(voters)
	for _, voter := range voters {
		if p, ok := players[voter]; ok {
			p.Voted = true
		}
	}

	rows, err = s.pool.Query(ctx, `
		select candidate_id, category, count(*)::int from votes
		where match_id = $1 group by candidate_id, category`, matchID)
	if err != nil {
		return in, err
	}
	for rows.Next() {
		var candidate, category string
		var n int
		if err := rows.Scan(&candidate, &category, &n); err != nil {
			rows.Close()
			return in, err
		}
		if p, ok := players[candidate]; ok {
			p.Votes[matches.Category(category)] = n
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return in, err
	}

	summary, err := s.PlayerGoalSummary(ctx, matchID)
	if err != nil {
		return in, err
	}
	for _, g := range summary {
		if p, ok := players[g.UserID]; ok {
			p.Goals, p.Assists = g.Goals, g.Assists
		}
	}

	for _, id := range ids {
		in.Players = append(in.Players, *players[id])
	}
	return in, nil
}

type PlayerScore struct {
	UserID      string          `json:"user_id"`
	Name        string          `json:"name"`
	AvatarColor string          `json:"avatar_color"`
	AvatarURL   string          `json:"avatar_url"`
	Score       float64         `json:"score"`
	Breakdown   json.RawMessage `json:"breakdown"`
}

// MatchScores lista as notas gravadas da partida, da maior para a menor.
func (s *Store) MatchScores(ctx context.Context, matchID string) ([]PlayerScore, error) {
	rows, err := s.pool.Query(ctx, `
		select u.id, u.name, u.avatar_color, u.avatar_url, ps.score::float8, ps.breakdown
		from match_player_scores ps join users u on u.id = ps.user_id
		where ps.match_id = $1
		order by ps.score desc, u.name`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PlayerScore
	for rows.Next() {
		var p PlayerScore
		if err := rows.Scan(&p.UserID, &p.Name, &p.AvatarColor, &p.AvatarURL, &p.Score, &p.Breakdown); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
