package jobs

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"futdarapaziada/api/internal/awards"
	"futdarapaziada/api/internal/gemini"
	"futdarapaziada/api/internal/matches"
	"futdarapaziada/api/internal/notify"
	"futdarapaziada/api/internal/store"
)

// ConfigureAwards liga a geração de cards comemorativos (Gemini) e o diretório
// onde os avatares são lidos e os cards são gravados.
func (r *Runner) ConfigureAwards(gen gemini.Generator, mediaDir string) {
	r.gemini = gen
	r.mediaDir = mediaDir
	r.awardSendDelay = 2 * time.Second
}

func (r *Runner) enqueueMatchAwards(ctx context.Context, matchID string) {
	if r.gemini == nil || !r.gemini.Enabled() {
		return
	}
	autoSend := r.store.SettingString(ctx, "awards_whatsapp_auto_send", "true") == "true"
	if _, err := r.store.EnqueueMatchAwardImages(ctx, matchID, "", autoSend); err != nil && !errors.Is(err, awards.ErrNoVoteWinners) {
		log.Printf("cards da votação: enfileirando partida %s: %v", matchID, err)
	}
}

func (r *Runner) processAwardImages() {
	if !r.awardRunning.CompareAndSwap(false, true) {
		return
	}
	defer r.awardRunning.Store(false)

	ctx := context.Background()
	r.generatePendingAwards(ctx)
	r.sendPendingAwardWhatsApps(ctx)
}

func (r *Runner) generatePendingAwards(ctx context.Context) {
	if r.gemini == nil || !r.gemini.Enabled() || r.mediaDir == "" {
		return
	}
	extraGuidance := r.store.SettingString(ctx, "awards_prompt_extra", "")
	// Até 5 cards por ciclo (uma partida inteira) sem travar indefinidamente.
	for range 5 {
		item, ok, err := r.store.ClaimNextPendingAwardImage(ctx)
		if err != nil {
			log.Printf("job cards: reservando item: %v", err)
			return
		}
		if !ok {
			return
		}
		if err := r.generateOneAward(ctx, item, extraGuidance); err != nil {
			log.Printf("job cards: gerando %s/%s: %v", item.MatchID, item.Category, err)
			_ = r.store.MarkAwardImageFailed(ctx, item.ID, err.Error(), awards.MaxGenerationTries)
		}
	}
}

func (r *Runner) generateOneAward(ctx context.Context, item store.MatchAwardImage, extraGuidance string) error {
	match, err := r.store.MatchByID(ctx, item.MatchID)
	if err != nil {
		return err
	}

	userIDs := make([]string, 0, len(item.Winners))
	for _, w := range item.Winners {
		if w.UserID != "" {
			userIDs = append(userIDs, w.UserID)
		}
	}
	avatarURLs, err := r.store.UserAvatarURLs(ctx, userIDs)
	if err != nil {
		return err
	}

	refs := make([]gemini.ReferenceImage, 0, len(item.Winners))
	for i := range item.Winners {
		url := avatarURLs[item.Winners[i].UserID]
		if url == "" {
			item.Winners[i].HasAvatar = false
			continue
		}
		ref, ok := r.readAvatarReference(item.Winners[i].UserID, url)
		if ok {
			item.Winners[i].HasAvatar = true
			refs = append(refs, ref)
		} else {
			item.Winners[i].HasAvatar = false
		}
	}

	prompt := awards.BuildPrompt(awards.PromptInput{
		Category:      matches.Category(item.Category),
		MatchDate:     match.MatchDate,
		Venue:         match.Venue,
		Winners:       item.Winners,
		AvatarCount:   len(refs),
		ExtraGuidance: extraGuidance,
	})

	genCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()

	img, err := r.gemini.GenerateImage(genCtx, prompt, refs)
	if err != nil {
		return err
	}

	ext := extForMIME(img.MIMEType)
	dir := filepath.Join(r.mediaDir, "awards", item.MatchID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	filename := uuid.NewString() + ext
	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, img.Data, 0o644); err != nil {
		return err
	}

	url := fmt.Sprintf("/api/awards/files/%s/%s", item.MatchID, filename)
	prevURL, err := r.store.MarkAwardImageReady(ctx, item.ID, url, img.MIMEType, img.Model)
	if err != nil {
		_ = os.Remove(fullPath)
		return err
	}
	r.removeOldAwardFile(item.MatchID, prevURL)
	return nil
}

func (r *Runner) readAvatarReference(userID, avatarURL string) (gemini.ReferenceImage, bool) {
	prefix := "/api/avatars/" + userID + "/"
	if !strings.HasPrefix(avatarURL, prefix) {
		return gemini.ReferenceImage{}, false
	}
	name := strings.TrimPrefix(avatarURL, prefix)
	if name == "" || name != filepath.Base(name) {
		return gemini.ReferenceImage{}, false
	}
	data, err := os.ReadFile(filepath.Join(r.mediaDir, "avatars", userID, name))
	if err != nil || len(data) == 0 {
		return gemini.ReferenceImage{}, false
	}
	mime := "image/jpeg"
	if strings.HasSuffix(strings.ToLower(name), ".png") {
		mime = "image/png"
	}
	return gemini.ReferenceImage{MIMEType: mime, Data: data}, true
}

func (r *Runner) removeOldAwardFile(matchID, prevURL string) {
	prefix := "/api/awards/files/" + matchID + "/"
	if !strings.HasPrefix(prevURL, prefix) {
		return
	}
	name := strings.TrimPrefix(prevURL, prefix)
	if name != "" && name == filepath.Base(name) {
		_ = os.Remove(filepath.Join(r.mediaDir, "awards", matchID, name))
	}
}

func (r *Runner) sendPendingAwardWhatsApps(ctx context.Context) {
	if r.mediaDir == "" {
		return
	}
	mediaSender, ok := r.sender.(notify.MediaSender)
	if !ok {
		return
	}

	groupJID, groupErr := awards.ValidateGroupJID(r.store.SettingString(ctx, "awards_whatsapp_group_jid", ""))
	matchCache := make(map[string]store.Match)

	// Até 10 envios por ciclo, sempre reservando atomicamente cada card em
	// 'sending' antes de chamar o Evolution Go para impedir duplicidade.
	for i := range 10 {
		item, claimed, err := r.store.ClaimNextPendingWhatsAppAwardImage(ctx)
		if err != nil {
			log.Printf("job cards whatsapp: reservando pendente: %v", err)
			return
		}
		if !claimed {
			return
		}
		if groupErr != nil || groupJID == "" {
			_ = r.store.MarkAwardWhatsAppFailed(ctx, item.ID, awards.ErrWhatsAppGroupUnset.Error())
			continue
		}
		if i > 0 && r.awardSendDelay > 0 {
			time.Sleep(r.awardSendDelay)
		}
		m, cached := matchCache[item.MatchID]
		if !cached {
			m, err = r.store.MatchByID(ctx, item.MatchID)
			if err != nil {
				_ = r.store.MarkAwardWhatsAppFailed(ctx, item.ID, err.Error())
				continue
			}
			matchCache[item.MatchID] = m
		}
		data, filename, err := r.readAwardFile(item.MatchID, item.ImageURL)
		if err != nil {
			_ = r.store.MarkAwardWhatsAppFailed(ctx, item.ID, err.Error())
			continue
		}
		winnerNames := make([]string, 0, len(item.Winners))
		votes := 0
		for _, w := range item.Winners {
			winnerNames = append(winnerNames, w.Name)
			if w.Votes > votes {
				votes = w.Votes
			}
		}
		caption := awards.BuildCaption(awards.CaptionInput{
			Category:  matches.Category(item.Category),
			MatchDate: m.MatchDate,
			Winners:   winnerNames,
			Votes:     votes,
		})
		mime := item.MIMEType
		if mime == "" {
			mime = "image/png"
		}
		msgID, err := mediaSender.SendMedia(groupJID, base64.StdEncoding.EncodeToString(data), mime, filename, caption)
		if err != nil {
			log.Printf("job cards whatsapp: enviando %s/%s: %v", item.MatchID, item.Category, err)
			_ = r.store.MarkAwardWhatsAppFailed(ctx, item.ID, err.Error())
			continue
		}
		_ = r.store.MarkAwardWhatsAppSent(ctx, item.ID, msgID)
	}
}

func (r *Runner) readAwardFile(matchID, imageURL string) ([]byte, string, error) {
	prefix := "/api/awards/files/" + matchID + "/"
	if !strings.HasPrefix(imageURL, prefix) {
		return nil, "", errors.New("arquivo do card inválido")
	}
	name := strings.TrimPrefix(imageURL, prefix)
	if name == "" || name != filepath.Base(name) {
		return nil, "", errors.New("nome de arquivo do card inválido")
	}
	data, err := os.ReadFile(filepath.Join(r.mediaDir, "awards", matchID, name))
	if err != nil {
		return nil, "", err
	}
	return data, name, nil
}

func extForMIME(mime string) string {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	default:
		return ".png"
	}
}
