package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("registro não encontrado")

// Tipos de usuário (users.kind). Avulso (guest) é quem comprou uma vaga numa
// partida: não tem conta, não faz parte do grupo e fica fora de tudo que fala
// do grupo (rateio, confirmações iniciais, push, painel, inadimplência).
const (
	KindMember = "member"
	KindGuest  = "guest"
)

// userColumns traz o usuário junto com o estado financeiro derivado das cobranças:
// delinquent = tem cobrança vencida; last_payment_at = último pagamento confirmado.
// O e-mail é nulo para avulsos; coalesce mantém o contrato de string vazia.
const userColumns = `
	u.id, u.name, coalesce(u.email, ''), u.phone, u.avatar_color, u.avatar_url, u.role, u.status, u.kind, u.inactive_reason, u.created_at, u.session_version,
	exists (select 1 from charges c where c.user_id = u.id and c.status = 'overdue') as delinquent,
	(select max(c.paid_at) from charges c where c.user_id = u.id and c.status in ('paid','manual_paid')) as last_payment_at`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.AvatarColor, &u.AvatarURL, &u.Role, &u.Status, &u.Kind,
		&u.InactiveReason, &u.CreatedAt, &u.SessionVersion, &u.Delinquent, &u.LastPaymentAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func (s *Store) UserByID(ctx context.Context, id string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `select `+userColumns+` from users u where u.id = $1`, id))
}

// UserByEmail é a leitura do login: só encontra membros, porque avulso não
// tem conta.
func (s *Store) UserByEmail(ctx context.Context, email string) (User, string, error) {
	var u User
	var hash string
	err := s.pool.QueryRow(ctx, `select `+userColumns+`, coalesce(u.password_hash, '') from users u
		where lower(u.email) = lower($1) and u.kind = 'member'`, email).
		Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.AvatarColor, &u.AvatarURL, &u.Role, &u.Status, &u.Kind,
			&u.InactiveReason, &u.CreatedAt, &u.SessionVersion, &u.Delinquent, &u.LastPaymentAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, "", ErrNotFound
	}
	return u, hash, err
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `select count(*) from users`).Scan(&n)
	return n, err
}

func (s *Store) CreateUser(ctx context.Context, name, email, phone, passwordHash, avatarColor, role string) (User, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
		insert into users (name, email, phone, password_hash, avatar_color, role, kind)
		values ($1, $2, $3, $4, $5, $6, 'member') returning id`,
		name, email, phone, passwordHash, avatarColor, role).Scan(&id)
	if err != nil {
		return User{}, err
	}
	return s.UserByID(ctx, id)
}

type UserFilter struct {
	Kind      string // "" (= member), "member", "guest"
	Search    string
	Role      string // "", "admin", "player"
	Status    string // "", "active", "inactive", "archived"
	Financial string // "", "paid", "pending", "overdue"
	Page      int
	PerPage   int
}

func (s *Store) ListUsers(ctx context.Context, f UserFilter) ([]User, int, error) {
	args := []any{}
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	// Sem tipo, só membros: a PWA anterior ao filtro não pode ver avulsos.
	if f.Kind == "" {
		f.Kind = KindMember
	}
	where := []string{"u.kind = " + arg(f.Kind)}

	if f.Search != "" {
		where = append(where, "(u.name ilike "+arg("%"+f.Search+"%")+" or u.email ilike "+arg("%"+f.Search+"%")+")")
	}
	if f.Role != "" {
		where = append(where, "u.role = "+arg(f.Role))
	}
	if f.Status != "" {
		where = append(where, "u.status = "+arg(f.Status))
	}
	switch f.Financial {
	case "paid":
		where = append(where, `not exists (select 1 from charges c where c.user_id = u.id and c.status in ('pending','overdue'))`)
	case "pending":
		where = append(where, `exists (select 1 from charges c where c.user_id = u.id and c.status = 'pending')`)
	case "overdue":
		where = append(where, `exists (select 1 from charges c where c.user_id = u.id and c.status = 'overdue')`)
	}

	cond := strings.Join(where, " and ")

	var total int
	if err := s.pool.QueryRow(ctx, `select count(*) from users u where `+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if f.PerPage <= 0 {
		f.PerPage = 20
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	query := `select ` + userColumns + ` from users u where ` + cond +
		` order by u.name limit ` + arg(f.PerPage) + ` offset ` + arg((f.Page-1)*f.PerPage)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

// ActiveUsers são os membros ativos: a base do rateio da mensalidade.
func (s *Store) ActiveUsers(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, `select `+userColumns+` from users u
		where u.status = 'active' and u.kind = 'member' order by u.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

type UserUpdate struct {
	Name  *string
	Phone *string
	Email *string
	Role  *string
}

func (s *Store) UpdateUser(ctx context.Context, id string, up UserUpdate) error {
	_, err := s.pool.Exec(ctx, `
		update users set
			name  = coalesce($2, name),
			phone = coalesce($3, phone),
			email = coalesce($4, email),
			role  = coalesce($5, role),
			updated_at = now()
		where id = $1`,
		id, up.Name, up.Phone, up.Email, up.Role)
	return err
}

func (s *Store) UpdatePassword(ctx context.Context, id, hash string) error {
	_, err := s.pool.Exec(ctx, `update users set password_hash = $2, session_version = session_version + 1, updated_at = now() where id = $1`, id, hash)
	return err
}

// SetAvatar troca a foto e devolve a URL anterior para limpeza do arquivo.
func (s *Store) SetAvatar(ctx context.Context, id, url string) (string, error) {
	var previous string
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if err := tx.QueryRow(ctx, `select avatar_url from users where id = $1 for update`, id).Scan(&previous); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `update users set avatar_url = $2, updated_at = now() where id = $1`, id, url); err != nil {
		return "", err
	}
	return previous, tx.Commit(ctx)
}

// ChangeUserStatus troca o status e registra a transição no histórico.
func (s *Store) ChangeUserStatus(ctx context.Context, userID, newStatus, reason string, changedBy *string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var previous string
	if err := tx.QueryRow(ctx, `select status from users where id = $1 for update`, userID).Scan(&previous); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if previous == newStatus {
		return tx.Commit(ctx)
	}

	reasonForUser := ""
	if newStatus == "inactive" {
		reasonForUser = reason
	}
	if _, err := tx.Exec(ctx, `update users set status = $2, inactive_reason = $3, updated_at = now() where id = $1`,
		userID, newStatus, reasonForUser); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		insert into user_status_history (user_id, previous_status, new_status, reason, changed_by)
		values ($1, $2, $3, $4, $5)`,
		userID, previous, newStatus, reason, changedBy); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type UserStats struct {
	MatchesPlayed int `json:"matches_played"`
	// TopScorerCount conta os títulos de MVP (chave antiga do voto); fica
	// para a PWA anterior. MVPCount é o mesmo número com o nome atual.
	TopScorerCount    int `json:"top_scorer_count"`
	MVPCount          int `json:"mvp_count"`
	BestDefenderCount int `json:"best_defender_count"`
	BestPasserCount   int `json:"best_passer_count"`
	WorstCount        int `json:"worst_count"`
	GoalLeaderCount   int `json:"goal_leader_count"`
	Goals             int `json:"goals"`
	Assists           int `json:"assists"`

	AvgScore     *float64      `json:"avg_score"`
	RecentScores []RecentScore `json:"recent_scores"`
}

type RecentScore struct {
	MatchID   string  `json:"match_id"`
	MatchDate string  `json:"match_date"`
	Score     float64 `json:"score"`
}

// UserStats conta participações e títulos em partidas finalizadas. Um "título" é
// estar entre os mais votados da categoria (empate conta para todos).
func (s *Store) UserStats(ctx context.Context, userID string) (UserStats, error) {
	var st UserStats
	err := s.pool.QueryRow(ctx, `
		select count(*) from match_confirmations mc
		join matches m on m.id = mc.match_id
		where mc.user_id = $1 and mc.response = 'going' and m.status = 'finished'`, userID).
		Scan(&st.MatchesPlayed)
	if err != nil {
		return st, err
	}

	countTitles := func(category string) (int, error) {
		var n int
		err := s.pool.QueryRow(ctx, `
			with tallies as (
				select v.match_id, v.candidate_id, count(*) as votes,
				       max(count(*)) over (partition by v.match_id) as max_votes
				from votes v
				join matches m on m.id = v.match_id and m.status = 'finished'
				where v.category = $1
				group by v.match_id, v.candidate_id
			)
			select count(*) from tallies where candidate_id = $2 and votes = max_votes`,
			category, userID).Scan(&n)
		return n, err
	}
	titles := map[string]*int{
		"top_scorer":    &st.TopScorerCount,
		"best_defender": &st.BestDefenderCount,
		"best_passer":   &st.BestPasserCount,
		"worst_player":  &st.WorstCount,
	}
	for category, dst := range titles {
		if *dst, err = countTitles(category); err != nil {
			return st, err
		}
	}
	st.MVPCount = st.TopScorerCount
	return st, s.scoreStats(ctx, userID, &st)
}

// scoreStats completa as estatísticas com artilharia, gols, assistências e notas.
func (s *Store) scoreStats(ctx context.Context, userID string, st *UserStats) error {
	err := s.pool.QueryRow(ctx, `
		with goals as (
			select g.match_id, g.scorer_id, count(*) as goals,
			       max(count(*)) over (partition by g.match_id) as max_goals
			from match_goals g
			join matches m on m.id = g.match_id
			where m.status = 'finished' and m.stats_confirmed_at is not null
			group by g.match_id, g.scorer_id
		)
		select count(*) from goals where scorer_id = $1 and goals = max_goals`, userID).Scan(&st.GoalLeaderCount)
	if err != nil {
		return err
	}
	err = s.pool.QueryRow(ctx, `
		select count(*) filter (where g.scorer_id = $1)::int,
		       count(*) filter (where g.assist_id = $1)::int
		from match_goals g join matches m on m.id = g.match_id and m.status = 'finished'
		where g.scorer_id = $1 or g.assist_id = $1`, userID).Scan(&st.Goals, &st.Assists)
	if err != nil {
		return err
	}
	err = s.pool.QueryRow(ctx, `
		select round(avg(score), 1)::float8 from match_player_scores where user_id = $1`, userID).Scan(&st.AvgScore)
	if err != nil {
		return err
	}

	rows, err := s.pool.Query(ctx, `
		select m.id, m.match_date::text, ps.score::float8
		from match_player_scores ps join matches m on m.id = ps.match_id
		where ps.user_id = $1
		order by m.match_date desc, m.created_at desc
		limit 5`, userID)
	if err != nil {
		return err
	}
	defer rows.Close()
	st.RecentScores = []RecentScore{}
	for rows.Next() {
		var r RecentScore
		if err := rows.Scan(&r.MatchID, &r.MatchDate, &r.Score); err != nil {
			return err
		}
		st.RecentScores = append(st.RecentScores, r)
	}
	return rows.Err()
}
