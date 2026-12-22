package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"futdarapaziada/api/internal/awards"
	"futdarapaziada/api/internal/matches"
)

// MatchAwardImage representa o card comemorativo gerado pelo Gemini para uma
// categoria votada de uma partida finalizada.
type MatchAwardImage struct {
	ID                string              `json:"id"`
	MatchID           string              `json:"match_id"`
	Category          string              `json:"category"`
	Winners           []awards.WinnerInfo `json:"winners"`
	Status            string              `json:"status"`
	ImageURL          string              `json:"image_url"`
	MIMEType          string              `json:"mime_type"`
	Model             string              `json:"model"`
	Attempts          int                 `json:"attempts"`
	Error             string              `json:"error,omitempty"`
	WhatsAppStatus    string              `json:"whatsapp_status"`
	WhatsAppSentAt    *time.Time          `json:"whatsapp_sent_at,omitempty"`
	WhatsAppMessageID string              `json:"whatsapp_message_id,omitempty"`
	WhatsAppError     string              `json:"whatsapp_error,omitempty"`
	CreatedAt         time.Time           `json:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"`
}

const awardImageColumns = `
	id, match_id, category, winners_json, status, image_url, mime_type, model,
	attempts, error, whatsapp_status, whatsapp_sent_at, whatsapp_message_id,
	whatsapp_error, created_at, updated_at`

const awardCategoryOrderSQL = `
	case category
		when 'top_scorer' then 1
		when 'best_defender' then 2
		when 'best_passer' then 3
		when 'worst_player' then 4
		when 'best_goal' then 5
		else 6
	end`

func scanAwardImage(row pgx.Row) (MatchAwardImage, error) {
	var a MatchAwardImage
	var winnersRaw []byte
	err := row.Scan(
		&a.ID, &a.MatchID, &a.Category, &winnersRaw, &a.Status, &a.ImageURL, &a.MIMEType, &a.Model,
		&a.Attempts, &a.Error, &a.WhatsAppStatus, &a.WhatsAppSentAt, &a.WhatsAppMessageID,
		&a.WhatsAppError, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return a, err
	}
	if len(winnersRaw) > 0 {
		_ = json.Unmarshal(winnersRaw, &a.Winners)
	}
	if a.Winners == nil {
		a.Winners = []awards.WinnerInfo{}
	}
	return a, nil
}

// EnqueueMatchAwardImages cria ou recoloca na fila os cards de uma partida
// finalizada (todas as categorias com vencedor, ou apenas onlyCategory).
func (s *Store) EnqueueMatchAwardImages(ctx context.Context, matchID, onlyCategory string, autoSendWhatsApp bool) ([]MatchAwardImage, error) {
	match, err := s.MatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if err := awards.CanGenerateForMatch(match.Status); err != nil {
		return nil, err
	}
	if onlyCategory != "" {
		if _, err := matches.ParseCategory(onlyCategory); err != nil {
			return nil, err
		}
	}

	results, err := s.VoteResults(ctx, matchID)
	if err != nil {
		return nil, err
	}

	waStatus := awards.WhatsAppSkipped
	if autoSendWhatsApp {
		groupJID := s.SettingString(ctx, "awards_whatsapp_group_jid", "")
		if valid, err := awards.ValidateGroupJID(groupJID); err == nil && valid != "" {
			waStatus = awards.WhatsAppPending
		}
	}

	enqueued := 0
	for _, res := range results {
		if len(res.Winners) == 0 {
			continue
		}
		if onlyCategory != "" && res.Category != onlyCategory {
			continue
		}
		winners := make([]awards.WinnerInfo, 0, len(res.Winners))
		for _, w := range res.Winners {
			winners = append(winners, awards.WinnerInfo{
				UserID:    w.UserID,
				Name:      w.Name,
				Votes:     w.Votes,
				HasAvatar: w.AvatarURL != "",
			})
		}
		winnersJSON, err := json.Marshal(winners)
		if err != nil {
			return nil, err
		}
		_, err = s.pool.Exec(ctx, `
			insert into match_award_images (match_id, category, winners_json, status, attempts, error, whatsapp_status, whatsapp_error)
			values ($1, $2, $3::jsonb, $4, 0, '', $5, '')
			on conflict (match_id, category) do update set
				winners_json = excluded.winners_json,
				status = $4,
				attempts = 0,
				error = '',
				whatsapp_status = $5,
				whatsapp_error = '',
				updated_at = now()`,
			matchID, res.Category, string(winnersJSON), awards.StatusPending, waStatus)
		if err != nil {
			return nil, err
		}
		enqueued++
	}
	if enqueued == 0 {
		return nil, awards.ErrNoVoteWinners
	}
	return s.AwardImagesByMatch(ctx, matchID)
}

func (s *Store) AwardImagesByMatch(ctx context.Context, matchID string) ([]MatchAwardImage, error) {
	rows, err := s.pool.Query(ctx, `
		select `+awardImageColumns+`
		from match_award_images
		where match_id = $1
		order by `+awardCategoryOrderSQL, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MatchAwardImage
	for rows.Next() {
		a, err := scanAwardImage(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

func (s *Store) AwardImageByCategory(ctx context.Context, matchID, category string) (MatchAwardImage, error) {
	a, err := scanAwardImage(s.pool.QueryRow(ctx, `
		select `+awardImageColumns+`
		from match_award_images
		where match_id = $1 and category = $2`, matchID, category))
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

// ClaimNextPendingAwardImage reserva um card pendente (ou preso em generating há
// mais de 5 minutos) de forma atômica para o worker de geração.
func (s *Store) ClaimNextPendingAwardImage(ctx context.Context) (MatchAwardImage, bool, error) {
	a, err := scanAwardImage(s.pool.QueryRow(ctx, `
		with next_job as (
			select id
			from match_award_images
			where status = 'pending'
			   or (status = 'generating' and updated_at < now() - interval '5 minutes')
			order by created_at asc
			limit 1
			for update skip locked
		)
		update match_award_images m
		set status = 'generating',
		    attempts = m.attempts + 1,
		    error = '',
		    updated_at = now()
		from next_job
		where m.id = next_job.id
		returning `+prefixedAwardColumns("m")))
	if errors.Is(err, pgx.ErrNoRows) {
		return MatchAwardImage{}, false, nil
	}
	if err != nil {
		return MatchAwardImage{}, false, err
	}
	return a, true, nil
}

func prefixedAwardColumns(alias string) string {
	return alias + `.id, ` + alias + `.match_id, ` + alias + `.category, ` + alias + `.winners_json, ` +
		alias + `.status, ` + alias + `.image_url, ` + alias + `.mime_type, ` + alias + `.model, ` +
		alias + `.attempts, ` + alias + `.error, ` + alias + `.whatsapp_status, ` + alias + `.whatsapp_sent_at, ` +
		alias + `.whatsapp_message_id, ` + alias + `.whatsapp_error, ` + alias + `.created_at, ` + alias + `.updated_at`
}

// MarkAwardImageReady grava a imagem gerada e devolve a URL anterior (se havia)
// para que o caller remova o arquivo obsoleto em disco.
func (s *Store) MarkAwardImageReady(ctx context.Context, id, imageURL, mimeType, model string) (string, error) {
	var previous string
	err := s.pool.QueryRow(ctx, `select image_url from match_award_images where id = $1`, id).Scan(&previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	_, err = s.pool.Exec(ctx, `
		update match_award_images
		set status = 'ready',
		    image_url = $2,
		    mime_type = $3,
		    model = $4,
		    error = '',
		    updated_at = now()
		where id = $1`, id, imageURL, mimeType, model)
	return previous, err
}

// MarkAwardImageFailed registra a falha; se ainda houver tentativas restantes,
// devolve o card para pending para nova tentativa no próximo ciclo do worker.
func (s *Store) MarkAwardImageFailed(ctx context.Context, id, errMsg string, maxAttempts int) error {
	_, err := s.pool.Exec(ctx, `
		update match_award_images
		set status = case when attempts < $3 then 'pending' else 'failed' end,
		    error = $2,
		    updated_at = now()
		where id = $1`, id, errMsg, maxAttempts)
	return err
}

// ClaimNextPendingWhatsAppAwardImage reserva de forma atômica o próximo card
// pronto aguardando envio no WhatsApp, mudando whatsapp_status para 'sending'
// antes da chamada externa ao Evolution Go (evita envios duplicados entre ticks
// sobrepostos do cron ou containers simultâneos em rolling deploy).
func (s *Store) ClaimNextPendingWhatsAppAwardImage(ctx context.Context) (MatchAwardImage, bool, error) {
	a, err := scanAwardImage(s.pool.QueryRow(ctx, `
		with next_wa as (
			select id
			from match_award_images
			where status = 'ready' and whatsapp_status = 'pending'
			order by match_id asc, `+awardCategoryOrderSQL+`
			limit 1
			for update skip locked
		)
		update match_award_images m
		set whatsapp_status = 'sending',
		    whatsapp_error = '',
		    updated_at = now()
		from next_wa
		where m.id = next_wa.id
		returning `+prefixedAwardColumns("m")))
	if errors.Is(err, pgx.ErrNoRows) {
		return MatchAwardImage{}, false, nil
	}
	if err != nil {
		return MatchAwardImage{}, false, err
	}
	return a, true, nil
}

func (s *Store) PendingWhatsAppAwardImages(ctx context.Context) ([]MatchAwardImage, error) {
	rows, err := s.pool.Query(ctx, `
		select `+awardImageColumns+`
		from match_award_images
		where status = 'ready' and whatsapp_status = 'pending'
		order by match_id asc, `+awardCategoryOrderSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MatchAwardImage
	for rows.Next() {
		a, err := scanAwardImage(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

// QueueAwardWhatsApp coloca um ou todos os cards prontos de uma partida na fila
// de envio para o grupo do WhatsApp.
func (s *Store) QueueAwardWhatsApp(ctx context.Context, matchID, onlyCategory string) (int, error) {
	groupJID := s.SettingString(ctx, "awards_whatsapp_group_jid", "")
	valid, err := awards.ValidateGroupJID(groupJID)
	if err != nil || valid == "" {
		return 0, awards.ErrWhatsAppGroupUnset
	}
	if onlyCategory != "" {
		if _, err := matches.ParseCategory(onlyCategory); err != nil {
			return 0, err
		}
		tag, err := s.pool.Exec(ctx, `
			update match_award_images
			set whatsapp_status = 'pending',
			    whatsapp_error = '',
			    updated_at = now()
			where match_id = $1 and category = $2 and status = 'ready'`, matchID, onlyCategory)
		if err != nil {
			return 0, err
		}
		if tag.RowsAffected() == 0 {
			if _, err := s.AwardImageByCategory(ctx, matchID, onlyCategory); err != nil {
				return 0, err
			}
			return 0, awards.ErrAwardNotReady
		}
		return int(tag.RowsAffected()), nil
	}
	tag, err := s.pool.Exec(ctx, `
		update match_award_images
		set whatsapp_status = 'pending',
		    whatsapp_error = '',
		    updated_at = now()
		where match_id = $1 and status = 'ready'`, matchID)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, awards.ErrAwardNotReady
	}
	return int(tag.RowsAffected()), nil
}

func (s *Store) MarkAwardWhatsAppSent(ctx context.Context, id, messageID string) error {
	_, err := s.pool.Exec(ctx, `
		update match_award_images
		set whatsapp_status = 'sent',
		    whatsapp_sent_at = now(),
		    whatsapp_message_id = $2,
		    whatsapp_error = '',
		    updated_at = now()
		where id = $1`, id, messageID)
	return err
}

func (s *Store) MarkAwardWhatsAppFailed(ctx context.Context, id, errMsg string) error {
	_, err := s.pool.Exec(ctx, `
		update match_award_images
		set whatsapp_status = 'failed',
		    whatsapp_error = $2,
		    updated_at = now()
		where id = $1`, id, errMsg)
	return err
}

// UserAvatarURLs devolve o avatar_url atual de cada usuário listado.
func (s *Store) UserAvatarURLs(ctx context.Context, userIDs []string) (map[string]string, error) {
	result := make(map[string]string, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	rows, err := s.pool.Query(ctx, `
		select id, coalesce(avatar_url, '')
		from users
		where id::text = any($1::text[])`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, url string
		if err := rows.Scan(&id, &url); err != nil {
			return nil, err
		}
		if url != "" {
			result[id] = url
		}
	}
	return result, rows.Err()
}
