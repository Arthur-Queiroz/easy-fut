package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Goal struct {
	ID         string    `json:"id"`
	ScorerID   string    `json:"scorer_id"`
	ScorerName string    `json:"scorer_name"`
	AssistID   *string   `json:"assist_id"`
	AssistName string    `json:"assist_name"`
	ReplayRef  string    `json:"replay_ref"`
	CreatedAt  time.Time `json:"created_at"`
}

type GoalInput struct {
	ScorerID  string
	AssistID  *string
	ReplayRef string
}

// PlayerGoals resume gols e assistências de um jogador na partida.
type PlayerGoals struct {
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	AvatarColor string `json:"avatar_color"`
	AvatarURL   string `json:"avatar_url"`
	Goals       int    `json:"goals"`
	Assists     int    `json:"assists"`
}

const goalColumns = `
	g.id, g.scorer_id, s.name, g.assist_id, coalesce(a.name, ''), g.replay_ref, g.created_at
	from match_goals g
	join users s on s.id = g.scorer_id
	left join users a on a.id = g.assist_id`

func scanGoal(row pgx.Row) (Goal, error) {
	var g Goal
	err := row.Scan(&g.ID, &g.ScorerID, &g.ScorerName, &g.AssistID, &g.AssistName, &g.ReplayRef, &g.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return g, ErrNotFound
	}
	return g, err
}

// Goals lista os gols da partida na ordem em que foram lançados.
func (s *Store) Goals(ctx context.Context, matchID string) ([]Goal, error) {
	rows, err := s.pool.Query(ctx, `select `+goalColumns+` where g.match_id = $1 order by g.created_at, g.id`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var goals []Goal
	for rows.Next() {
		g, err := scanGoal(rows)
		if err != nil {
			return nil, err
		}
		goals = append(goals, g)
	}
	return goals, rows.Err()
}

func (s *Store) goalByID(ctx context.Context, matchID, goalID string) (Goal, error) {
	return scanGoal(s.pool.QueryRow(ctx,
		`select `+goalColumns+` where g.match_id = $1 and g.id = $2`, matchID, goalID))
}

func (s *Store) CreateGoal(ctx context.Context, matchID string, in GoalInput, createdBy string) (Goal, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
		insert into match_goals (match_id, scorer_id, assist_id, replay_ref, created_by)
		values ($1, $2, $3, $4, $5) returning id`,
		matchID, in.ScorerID, in.AssistID, in.ReplayRef, createdBy).Scan(&id)
	if err != nil {
		return Goal{}, err
	}
	return s.goalByID(ctx, matchID, id)
}

func (s *Store) UpdateGoal(ctx context.Context, matchID, goalID string, in GoalInput) (Goal, error) {
	tag, err := s.pool.Exec(ctx, `
		update match_goals set scorer_id = $3, assist_id = $4, replay_ref = $5
		where match_id = $1 and id = $2`,
		matchID, goalID, in.ScorerID, in.AssistID, in.ReplayRef)
	if err != nil {
		return Goal{}, err
	}
	if tag.RowsAffected() == 0 {
		return Goal{}, ErrNotFound
	}
	return s.goalByID(ctx, matchID, goalID)
}

func (s *Store) DeleteGoal(ctx context.Context, matchID, goalID string) error {
	tag, err := s.pool.Exec(ctx, `delete from match_goals where match_id = $1 and id = $2`, matchID, goalID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// PlayerGoalSummary resume gols e assistências por jogador (só quem tem algum),
// ordenado por gols, assistências e nome.
func (s *Store) PlayerGoalSummary(ctx context.Context, matchID string) ([]PlayerGoals, error) {
	rows, err := s.pool.Query(ctx, `
		with events as (
			select scorer_id as user_id, 1 as goal, 0 as assist from match_goals where match_id = $1
			union all
			select assist_id, 0, 1 from match_goals where match_id = $1 and assist_id is not null
		)
		select u.id, u.name, u.avatar_color, u.avatar_url, sum(e.goal)::int, sum(e.assist)::int
		from events e join users u on u.id = e.user_id
		group by u.id, u.name, u.avatar_color, u.avatar_url
		order by 5 desc, 6 desc, u.name`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PlayerGoals
	for rows.Next() {
		var p PlayerGoals
		if err := rows.Scan(&p.UserID, &p.Name, &p.AvatarColor, &p.AvatarURL, &p.Goals, &p.Assists); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ConfirmStats marca a revisão dos gols como concluída.
func (s *Store) ConfirmStats(ctx context.Context, matchID, userID string) error {
	tag, err := s.pool.Exec(ctx, `
		update matches set stats_confirmed_at = now(), stats_confirmed_by = $2 where id = $1`, matchID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
