package api

import (
	"net/http"
	"time"
)

// Conquistas (.agents/specs/design/2026-12-03-conquistas.md).

func (s *Server) handleMyAchievements(w http.ResponseWriter, r *http.Request) {
	out, err := s.store.MemberAchievements(r.Context(), currentUser(r).ID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAchievementsSeen(w http.ResponseWriter, r *http.Request) {
	if err := s.store.MarkAchievementsSeen(r.Context(), currentUser(r).ID, time.Now()); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
