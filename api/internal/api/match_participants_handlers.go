package api

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

func (s *Server) handleAdminAddParticipant(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	var body struct {
		UserID string `json:"user_id"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if _, err := uuid.Parse(body.UserID); err != nil {
		writeError(w, http.StatusBadRequest, "user_id inválido")
		return
	}
	target, err := s.store.AdminAddParticipant(r.Context(), matchID, body.UserID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	admin := currentUser(r)
	if m, err := s.store.MatchByID(r.Context(), matchID); err == nil {
		s.store.LogActivity(r.Context(), &admin.ID, "participant_added",
			fmt.Sprintf("%s adicionou %s aos participantes da partida de %s", admin.Name, target.Name, formatDateBR(m.MatchDate)))
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminRemoveParticipant(w http.ResponseWriter, r *http.Request) {
	matchID := r.PathValue("id")
	userID := r.PathValue("userId")
	if _, err := uuid.Parse(userID); err != nil {
		writeError(w, http.StatusBadRequest, "user_id inválido")
		return
	}
	target, removedVotes, err := s.store.AdminRemoveParticipant(r.Context(), matchID, userID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	admin := currentUser(r)
	if m, err := s.store.MatchByID(r.Context(), matchID); err == nil {
		s.store.LogActivity(r.Context(), &admin.ID, "participant_removed",
			fmt.Sprintf("%s removeu %s dos participantes da partida de %s", admin.Name, target.Name, formatDateBR(m.MatchDate)))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"removed_votes": removedVotes,
	})
}
