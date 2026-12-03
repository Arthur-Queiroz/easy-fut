package store

import (
	"context"
	"log"
	"time"

	"futdarapaziada/api/internal/achievements"
	"futdarapaziada/api/internal/matches"
)

// NewAchievement é um nível recém-desbloqueado por SyncAchievements.
type NewAchievement struct {
	UserID string
	Name   string
	Key    string
	Level  int
}

// achievementHistories monta, para cada membro, os fatos de todas as partidas
// finalizadas do grupo em ordem (achievements.MatchFacts). O grupo é pequeno:
// carregar tudo de uma vez é mais simples que calcular incrementalmente.
func (s *Store) achievementHistories(ctx context.Context) (map[string][]achievements.MatchFacts, map[string]string, error) {
	type matchRow struct {
		id, date  string
		confirmed bool
	}
	var finished []matchRow
	rows, err := s.pool.Query(ctx, `
		select id, match_date::text, stats_confirmed_at is not null
		from matches where status = 'finished'
		order by match_date, start_time, created_at`)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var m matchRow
		if err := rows.Scan(&m.id, &m.date, &m.confirmed); err != nil {
			rows.Close()
			return nil, nil, err
		}
		finished = append(finished, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	names := map[string]string{}
	rows, err = s.pool.Query(ctx, `select id, name from users where kind = 'member'`)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, nil, err
		}
		names[id] = name
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	// facts[match][user]
	facts := map[string]map[string]*achievements.MatchFacts{}
	get := func(matchID, userID string) *achievements.MatchFacts {
		if facts[matchID] == nil {
			facts[matchID] = map[string]*achievements.MatchFacts{}
		}
		f := facts[matchID][userID]
		if f == nil {
			f = &achievements.MatchFacts{}
			facts[matchID][userID] = f
		}
		return f
	}

	queries := []struct {
		sql   string
		apply func(rowScanner) error
	}{
		{`select mc.match_id, mc.user_id from match_confirmations mc
		  join matches m on m.id = mc.match_id and m.status = 'finished'
		  where mc.response = 'going'`,
			func(r rowScanner) error {
				var matchID, userID string
				if err := r.Scan(&matchID, &userID); err != nil {
					return err
				}
				get(matchID, userID).Played = true
				return nil
			}},
		{`with tallies as (
			select v.match_id, v.category, v.candidate_id, count(*) as votes,
			       max(count(*)) over (partition by v.match_id, v.category) as max_votes
			from votes v join matches m on m.id = v.match_id and m.status = 'finished'
			group by v.match_id, v.category, v.candidate_id
		  )
		  select match_id, candidate_id, category from tallies where votes = max_votes`,
			func(r rowScanner) error {
				var matchID, userID, category string
				if err := r.Scan(&matchID, &userID, &category); err != nil {
					return err
				}
				f := get(matchID, userID)
				f.Titles = append(f.Titles, category)
				return nil
			}},
		{`select g.match_id, g.scorer_id, 'goal' from match_goals g
		  join matches m on m.id = g.match_id and m.status = 'finished'
		  union all
		  select g.match_id, g.assist_id, 'assist' from match_goals g
		  join matches m on m.id = g.match_id and m.status = 'finished'
		  where g.assist_id is not null`,
			func(r rowScanner) error {
				var matchID, userID, kind string
				if err := r.Scan(&matchID, &userID, &kind); err != nil {
					return err
				}
				if kind == "goal" {
					get(matchID, userID).Goals++
				} else {
					get(matchID, userID).Assists++
				}
				return nil
			}},
		{`select ps.match_id, ps.user_id, ps.score::float8 from match_player_scores ps
		  join matches m on m.id = ps.match_id and m.status = 'finished'`,
			func(r rowScanner) error {
				var matchID, userID string
				var score float64
				if err := r.Scan(&matchID, &userID, &score); err != nil {
					return err
				}
				get(matchID, userID).Score = &score
				return nil
			}},
	}
	for _, q := range queries {
		rows, err := s.pool.Query(ctx, q.sql)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			if err := q.apply(rows); err != nil {
				rows.Close()
				return nil, nil, err
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
	}

	histories := make(map[string][]achievements.MatchFacts, len(names))
	for _, m := range finished {
		goals := map[string]int{}
		for userID, f := range facts[m.id] {
			goals[userID] = f.Goals
		}
		leaders := map[string]bool{}
		for _, id := range matches.GoalLeaders(goals) {
			leaders[id] = true
		}
		for userID := range names {
			f := achievements.MatchFacts{}
			if p := facts[m.id][userID]; p != nil {
				f = *p
			}
			f.MatchID, f.MatchDate, f.StatsConfirmed = m.id, m.date, m.confirmed
			f.GoalLeader = leaders[userID]
			histories[userID] = append(histories[userID], f)
		}
	}
	return histories, names, nil
}

type rowScanner interface{ Scan(...any) error }

// SyncAchievements reprocessa o histórico de todos os membros e grava os
// níveis que faltam. silent marca a carga inicial (backfill, sem feed).
// Devolve só o que foi gravado agora.
func (s *Store) SyncAchievements(ctx context.Context, silent bool) ([]NewAchievement, error) {
	histories, names, err := s.achievementHistories(ctx)
	if err != nil {
		return nil, err
	}
	var created []NewAchievement
	for userID, history := range histories {
		for _, u := range achievements.Evaluate(history).Unlocks {
			tag, err := s.pool.Exec(ctx, `
				insert into member_achievements (user_id, achievement, tier, match_id, unlocked_at, backfill)
				values ($1, $2, $3, $4, $5::date, $6)
				on conflict (user_id, achievement, tier) do nothing`,
				userID, u.Key, u.Level, u.MatchID, u.MatchDate, silent)
			if err != nil {
				return nil, err
			}
			if tag.RowsAffected() == 1 {
				created = append(created, NewAchievement{UserID: userID, Name: names[userID], Key: u.Key, Level: u.Level})
			}
		}
	}
	return created, nil
}

// AchievementTier é um nível no "Minhas conquistas".
type AchievementTier struct {
	achievements.Tier
	UnlockedAt *string `json:"unlocked_at"`
	MatchID    *string `json:"match_id"`
	RarityPct  int     `json:"rarity_pct"`
}

type MemberAchievement struct {
	Key         string            `json:"key"`
	Name        string            `json:"name"`
	Emoji       string            `json:"emoji"`
	Description string            `json:"description"`
	Unit        string            `json:"unit"`
	Current     int               `json:"current"`
	Tiers       []AchievementTier `json:"tiers"`
	// Só na Regular: partidas com nota e quantas são exigidas.
	ScoredMatches    *int `json:"scored_matches,omitempty"`
	MinScoredMatches *int `json:"min_scored_matches,omitempty"`
}

type UnseenAchievement struct {
	Key        string `json:"key"`
	Level      int    `json:"level"`
	Name       string `json:"name"`
	Emoji      string `json:"emoji"`
	Label      string `json:"label"`
	UnlockedAt string `json:"unlocked_at"`
	Backfill   bool   `json:"backfill"`
}

type MyAchievements struct {
	Achievements  []MemberAchievement `json:"achievements"`
	Unseen        []UnseenAchievement `json:"unseen"`
	UnlockedCount int                 `json:"unlocked_count"`
	TotalCount    int                 `json:"total_count"`
}

type unlockRow struct {
	key, date string
	level     int
	matchID   *string
	backfill  bool
	seen      bool
}

func (s *Store) unlockRows(ctx context.Context, userID string) ([]unlockRow, error) {
	rows, err := s.pool.Query(ctx, `
		select achievement, tier, unlocked_at::text, match_id, backfill, seen_at is not null
		from member_achievements where user_id = $1
		order by unlocked_at desc, created_at desc, achievement, tier desc`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []unlockRow
	for rows.Next() {
		var u unlockRow
		if err := rows.Scan(&u.key, &u.level, &u.date, &u.matchID, &u.backfill, &u.seen); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// MemberAchievements monta o "Minhas conquistas": catálogo, níveis
// desbloqueados, progresso atual, raridade e o que ainda não foi visto.
func (s *Store) MemberAchievements(ctx context.Context, userID string) (MyAchievements, error) {
	out := MyAchievements{Unseen: []UnseenAchievement{}}
	unlocks, err := s.unlockRows(ctx, userID)
	if err != nil {
		return out, err
	}
	byTier := map[[2]any]unlockRow{}
	for _, u := range unlocks {
		byTier[[2]any{u.key, u.level}] = u
		if !u.seen {
			a, _ := achievements.Get(u.key)
			out.Unseen = append(out.Unseen, UnseenAchievement{
				Key: u.key, Level: u.level, Name: a.Name, Emoji: a.Emoji,
				Label: achievements.TierLabel(u.key, u.level), UnlockedAt: u.date, Backfill: u.backfill,
			})
		}
	}

	// Raridade: % dos membros ativos com cada nível.
	var active int
	if err := s.pool.QueryRow(ctx,
		`select count(*) from users where kind = 'member' and status = 'active'`).Scan(&active); err != nil {
		return out, err
	}
	holders := map[[2]any]int{}
	rows, err := s.pool.Query(ctx, `
		select ma.achievement, ma.tier, count(*)::int from member_achievements ma
		join users u on u.id = ma.user_id and u.kind = 'member' and u.status = 'active'
		group by 1, 2`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var key string
		var level, n int
		if err := rows.Scan(&key, &level, &n); err != nil {
			rows.Close()
			return out, err
		}
		holders[[2]any{key, level}] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}

	histories, _, err := s.achievementHistories(ctx)
	if err != nil {
		return out, err
	}
	evaluated := achievements.Evaluate(histories[userID])
	current := evaluated.Current

	for _, a := range achievements.Catalog {
		ma := MemberAchievement{Key: a.Key, Name: a.Name, Emoji: a.Emoji, Description: a.Description,
			Unit: a.Unit, Current: current[a.Key]}
		if a.Key == "consistent" {
			scored, minimum := evaluated.ScoredMatches, achievements.MinScoredMatches
			ma.ScoredMatches, ma.MinScoredMatches = &scored, &minimum
		}
		for _, tier := range a.Tiers {
			t := AchievementTier{Tier: tier}
			if active > 0 {
				t.RarityPct = holders[[2]any{a.Key, tier.Level}] * 100 / active
			}
			if u, ok := byTier[[2]any{a.Key, tier.Level}]; ok {
				date := u.date
				t.UnlockedAt, t.MatchID = &date, u.matchID
				out.UnlockedCount++
			}
			out.TotalCount++
			ma.Tiers = append(ma.Tiers, t)
		}
		out.Achievements = append(out.Achievements, ma)
	}
	return out, nil
}

// MarkAchievementsSeen marca todos os desbloqueios do membro como vistos.
func (s *Store) MarkAchievementsSeen(ctx context.Context, userID string, now time.Time) error {
	_, err := s.pool.Exec(ctx,
		`update member_achievements set seen_at = $2 where user_id = $1 and seen_at is null`, userID, now)
	return err
}

// ProfileAchievement é a conquista no perfil de outro membro (nível mais alto).
type ProfileAchievement struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	Emoji      string `json:"emoji"`
	Level      int    `json:"level"`
	Label      string `json:"label"`
	UnlockedAt string `json:"unlocked_at"`
}

// ProfileAchievements lista as conquistas desbloqueadas do membro, só o
// nível mais alto de cada, mais recentes primeiro.
func (s *Store) ProfileAchievements(ctx context.Context, userID string) ([]ProfileAchievement, error) {
	unlocks, err := s.unlockRows(ctx, userID)
	if err != nil {
		return nil, err
	}
	best := map[string]unlockRow{}
	var order []string
	for _, u := range unlocks {
		if prev, ok := best[u.key]; !ok || u.level > prev.level {
			if !ok {
				order = append(order, u.key)
			}
			best[u.key] = u
		}
	}
	out := []ProfileAchievement{}
	for _, key := range order {
		u := best[key]
		a, _ := achievements.Get(key)
		out = append(out, ProfileAchievement{Key: key, Name: a.Name, Emoji: a.Emoji, Level: u.level,
			Label: achievements.TierLabel(key, u.level), UnlockedAt: u.date})
	}
	return out, nil
}

// SyncAchievementsAndLog sincroniza as conquistas e posta no feed uma linha
// por membro com os desbloqueios novos ("Bruno conquistou Hat-trick e
// Artilheiro · Bronze"). Falha só vai para o log: conquista nunca bloqueia o
// encerramento da votação.
func (s *Store) SyncAchievementsAndLog(ctx context.Context) {
	created, err := s.SyncAchievements(ctx, false)
	if err != nil {
		log.Printf("conquistas: %v", err)
		return
	}
	byUser := map[string][]achievements.Unlock{}
	var order []string
	names := map[string]string{}
	for _, a := range created {
		if _, ok := byUser[a.UserID]; !ok {
			order = append(order, a.UserID)
		}
		byUser[a.UserID] = append(byUser[a.UserID], achievements.Unlock{Key: a.Key, Level: a.Level})
		names[a.UserID] = a.Name
	}
	for _, userID := range order {
		id := userID
		s.LogActivity(ctx, &id, "achievement", achievements.FeedMessageMany(names[userID], byUser[userID]))
	}
}

// BackfillAchievements faz a carga inicial do histórico uma única vez, em
// silêncio (sem feed), e grava achievements_backfilled em settings.
func (s *Store) BackfillAchievements(ctx context.Context) error {
	if s.SettingString(ctx, "achievements_backfilled", "") != "" {
		return nil
	}
	created, err := s.SyncAchievements(ctx, true)
	if err != nil {
		return err
	}
	log.Printf("conquistas: carga inicial com %d desbloqueios", len(created))
	return s.SetSetting(ctx, "achievements_backfilled", time.Now().Format(time.RFC3339))
}
