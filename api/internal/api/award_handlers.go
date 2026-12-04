package api

import (
	"errors"
	"net/http"
	"path/filepath"

	"futdarapaziada/api/internal/awards"
	"futdarapaziada/api/internal/store"
)

func (s *Server) handleListMatchAwards(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	match, err := s.store.MatchByID(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if match.Status != "finished" {
		writeJSON(w, http.StatusOK, []store.MatchAwardImage{})
		return
	}
	items, err := s.store.AwardImagesByMatch(r.Context(), matchID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	// Detalhes técnicos de erro ficam restritos ao admin.
	if currentUser(r).Role != "admin" {
		for i := range items {
			items[i].Error = ""
			items[i].WhatsAppError = ""
		}
	}
	writeJSON(w, http.StatusOK, orEmpty(items))
}

func (s *Server) handleServeAwardImage(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("matchId")
	filename := r.PathValue("filename")
	http.ServeFile(w, r, filepath.Join(s.cfg.MediaDir, "awards", matchID, filename))
}

func (s *Server) handleGenerateMatchAwards(w http.ResponseWriter, r *http.Request) {
	if s.cfg.GeminiAPIKey == "" {
		writeStoreError(w, awards.ErrGeminiNotConfigured)
		return
	}
	matchID := r.PathValue("id")
	var body struct {
		Category     string `json:"category"`
		SendWhatsApp bool   `json:"send_whatsapp"`
	}
	if r.ContentLength > 0 {
		if !decodeJSON(w, r, &body) {
			return
		}
	}
	items, err := s.store.EnqueueMatchAwardImages(r.Context(), matchID, body.Category, body.SendWhatsApp)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, orEmpty(items))
}

func (s *Server) handleSendAwardWhatsApp(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	category := r.PathValue("category")
	count, err := s.store.QueueAwardWhatsApp(r.Context(), matchID, category)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]int{"queued": count})
}

func (s *Server) handleSendAllAwardsWhatsApp(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	count, err := s.store.QueueAwardWhatsApp(r.Context(), matchID, "")
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]int{"queued": count})
}

func (s *Server) enqueueAwardsOnVotingClose(r *http.Request, matchID string) {
	if s.cfg.GeminiAPIKey == "" {
		return
	}
	autoSend := s.store.SettingString(r.Context(), "awards_whatsapp_auto_send", "true") == "true"
	if _, err := s.store.EnqueueMatchAwardImages(r.Context(), matchID, "", autoSend); err != nil && !errors.Is(err, awards.ErrNoVoteWinners) {
		// Não falha o encerramento da votação se a fila de cards falhar.
		return
	}
}
