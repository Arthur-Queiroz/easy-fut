package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"futdarapaziada/api/internal/matches"
)

// AdminAddParticipant inclui um jogador na lista de participantes ('going')
// mesmo depois do prazo de confirmação (inclusive durante a votação).
func (s *Store) AdminAddParticipant(ctx context.Context, matchID, userID string) (User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, `select status from matches where id = $1 for update`, matchID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	if err := matches.CheckParticipantsEditable(status); err != nil {
		return User{}, err
	}

	user, err := s.UserByID(ctx, userID)
	if err != nil {
		return User{}, err
	}

	_, err = tx.Exec(ctx, `
		insert into match_confirmations (match_id, user_id, response, responded_at)
		values ($1, $2, 'going', now())
		on conflict (match_id, user_id) do update
		set response = 'going', responded_at = now()`, matchID, userID)
	if err != nil {
		return User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return User{}, err
	}
	return user, nil
}

// AdminRemoveParticipant remove um jogador da lista de participantes ('not_going'),
// limpa sua vaga em times sorteados e apaga votos dados ou recebidos por ele na
// partida. Recusa se o jogador tiver gols ou assistências já lançados na partida.
func (s *Store) AdminRemoveParticipant(ctx context.Context, matchID, userID string) (User, int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, 0, err
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, `select status from matches where id = $1 for update`, matchID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, 0, ErrNotFound
	}
	if err != nil {
		return User{}, 0, err
	}
	if err := matches.CheckParticipantsEditable(status); err != nil {
		return User{}, 0, err
	}

	user, err := s.UserByID(ctx, userID)
	if err != nil {
		return User{}, 0, err
	}

	var hasGoals bool
	if err := tx.QueryRow(ctx, `
		select exists(
			select 1 from match_goals
			where match_id = $1 and (scorer_id = $2 or assist_id = $2)
		)`, matchID, userID).Scan(&hasGoals); err != nil {
		return User{}, 0, err
	}
	if hasGoals {
		return User{}, 0, matches.ErrParticipantHasGoals
	}

	_, err = tx.Exec(ctx, `
		insert into match_confirmations (match_id, user_id, response, responded_at)
		values ($1, $2, 'not_going', now())
		on conflict (match_id, user_id) do update
		set response = 'not_going', responded_at = now()`, matchID, userID)
	if err != nil {
		return User{}, 0, err
	}

	if _, err := tx.Exec(ctx, `
		delete from match_team_members
		where user_id = $2
		  and team_id in (select id from match_teams where match_id = $1)`, matchID, userID); err != nil {
		return User{}, 0, err
	}

	tag, err := tx.Exec(ctx, `
		delete from votes
		where match_id = $1 and (voter_id = $2 or candidate_id = $2)`, matchID, userID)
	if err != nil {
		return User{}, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return User{}, 0, err
	}
	return user, int(tag.RowsAffected()), nil
}
