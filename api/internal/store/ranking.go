package store

import (
	"context"
	"sort"
)

// RankingEntry é a linha de um membro no ranking do período.
type RankingEntry struct {
	Position    int            `json:"position,omitempty"`
	UserID      string         `json:"user_id"`
	Name        string         `json:"name"`
	AvatarColor string         `json:"avatar_color"`
	AvatarURL   string         `json:"avatar_url"`
	AvgScore    float64        `json:"avg_score"`
	Matches     int            `json:"matches"`
	Goals       int            `json:"goals"`
	Assists     int            `json:"assists"`
	Titles      map[string]int `json:"titles"`
}

// rankingTitleKeys sempre aparecem no JSON, mesmo zerados.
var rankingTitleKeys = []string{"top_scorer", "best_defender", "best_passer", "worst_player", "best_goal", "goal_leader"}

// scoredMatchesCTE filtra as partidas com nota no intervalo [$1, $2).
const scoredMatchesCTE = `
	scored as (
		select id from matches
		where status = 'finished' and scoring_enabled
		  and match_date >= $1::date and match_date < $2::date
	)`

// ScoredMatchCount conta as partidas com nota no período [from, to).
func (s *Store) ScoredMatchCount(ctx context.Context, from, to string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `with`+scoredMatchesCTE+` select count(*) from scored`, from, to).Scan(&n)
	return n, err
}

// Ranking agrega notas, gols, assistências e títulos dos membros no período
// [from, to), ordenado por média, partidas, títulos de MVP e nome. Avulsos
// têm nota na partida, mas não entram no ranking do grupo.
func (s *Store) Ranking(ctx context.Context, from, to string) ([]RankingEntry, error) {
	entries := map[string]*RankingEntry{}

	rows, err := s.pool.Query(ctx, `with`+scoredMatchesCTE+`
		select u.id, u.name, u.avatar_color, u.avatar_url, round(avg(ps.score), 1)::float8, count(*)::int
		from match_player_scores ps
		join scored sm on sm.id = ps.match_id
		join users u on u.id = ps.user_id and u.kind = 'member'
		group by u.id, u.name, u.avatar_color, u.avatar_url`, from, to)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		e := &RankingEntry{Titles: map[string]int{}}
		if err := rows.Scan(&e.UserID, &e.Name, &e.AvatarColor, &e.AvatarURL, &e.AvgScore, &e.Matches); err != nil {
			rows.Close()
			return nil, err
		}
		for _, key := range rankingTitleKeys {
			e.Titles[key] = 0
		}
		entries[e.UserID] = e
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Gols e assistências nas partidas com nota.
	err = s.applyUserCounts(ctx, `with`+scoredMatchesCTE+`
		select g.scorer_id, 'goals', count(*)::int from match_goals g join scored sm on sm.id = g.match_id group by 1
		union all
		select g.assist_id, 'assists', count(*)::int from match_goals g join scored sm on sm.id = g.match_id
		where g.assist_id is not null group by 1`, from, to, entries,
		func(e *RankingEntry, kind string, n int) {
			if kind == "goals" {
				e.Goals = n
			} else {
				e.Assists = n
			}
		})
	if err != nil {
		return nil, err
	}

	// Títulos: mais votados de cada categoria (empate conta para todos) e
	// artilheiro (só com os gols confirmados).
	err = s.applyUserCounts(ctx, `with`+scoredMatchesCTE+`,
		tallies as (
			select v.match_id, v.category, v.candidate_id, count(*) as votes,
			       max(count(*)) over (partition by v.match_id, v.category) as max_votes
			from votes v join scored sm on sm.id = v.match_id
			group by v.match_id, v.category, v.candidate_id
		),
		goals as (
			select g.match_id, g.scorer_id, count(*) as goals,
			       max(count(*)) over (partition by g.match_id) as max_goals
			from match_goals g
			join scored sm on sm.id = g.match_id
			join matches m on m.id = g.match_id and m.stats_confirmed_at is not null
			group by g.match_id, g.scorer_id
		)
		select candidate_id, category, count(*)::int from tallies where votes = max_votes group by 1, 2
		union all
		select scorer_id, 'goal_leader', count(*)::int from goals where goals = max_goals group by 1`,
		from, to, entries, func(e *RankingEntry, kind string, n int) { e.Titles[kind] = n })
	if err != nil {
		return nil, err
	}

	out := make([]RankingEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, *e)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.AvgScore != b.AvgScore {
			return a.AvgScore > b.AvgScore
		}
		if a.Matches != b.Matches {
			return a.Matches > b.Matches
		}
		if a.Titles["top_scorer"] != b.Titles["top_scorer"] {
			return a.Titles["top_scorer"] > b.Titles["top_scorer"]
		}
		return a.Name < b.Name
	})
	return out, nil
}

// applyUserCounts aplica linhas (user_id, tipo, n) às entradas que já existem.
func (s *Store) applyUserCounts(ctx context.Context, query, from, to string,
	entries map[string]*RankingEntry, apply func(*RankingEntry, string, int)) error {
	rows, err := s.pool.Query(ctx, query, from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var userID, kind string
		var n int
		if err := rows.Scan(&userID, &kind, &n); err != nil {
			return err
		}
		if e, ok := entries[userID]; ok {
			apply(e, kind, n)
		}
	}
	return rows.Err()
}
