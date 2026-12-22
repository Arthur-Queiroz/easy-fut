package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"futdarapaziada/api/internal/awards"
	"futdarapaziada/api/internal/matches"
)

func TestAwardImagesLifecycle(t *testing.T) {
	st := newTestStore(t, "awards")
	ctx := context.Background()

	admin, err := st.CreateUser(ctx, "Admin", "admin@awards.test", "", "hash", "#0A3B28", "admin")
	if err != nil {
		t.Fatal(err)
	}
	p1, err := st.CreateUser(ctx, "João", "joao@awards.test", "", "hash", "#112233", "player")
	if err != nil {
		t.Fatal(err)
	}
	p2, err := st.CreateUser(ctx, "Bruno", "bruno@awards.test", "", "hash", "#332211", "player")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetAvatar(ctx, p1.ID, "/api/avatars/"+p1.ID+"/foto.jpg"); err != nil {
		t.Fatal(err)
	}

	m, err := st.CreateMatch(ctx, MatchInput{
		MatchDate:            "2026-12-03",
		StartTime:            "20:00",
		EndTime:              "21:00",
		Venue:                "Arena Fut",
		ConfirmationDeadline: time.Now().Add(time.Hour),
	}, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, uid := range []string{admin.ID, p1.ID, p2.ID} {
		if err := st.Confirm(ctx, m.ID, uid, "going"); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetMatchStatus(ctx, m.ID, "closed", "open"); err != nil {
		t.Fatal(err)
	}
	if err := st.FinishMatch(ctx, m.ID, admin.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Antes de encerrar a votação, recusa.
	if _, err := st.EnqueueMatchAwardImages(ctx, m.ID, "", true); !errors.Is(err, awards.ErrMatchNotFinished) {
		t.Fatalf("esperava ErrMatchNotFinished, veio %v", err)
	}

	// Empate em MVP (p1 e p2), vencedor único em Perna de Pau (p2).
	if err := st.ReplaceVotes(ctx, m.ID, admin.ID, map[matches.Category][]string{
		matches.TopScorer:   {p1.ID, p2.ID},
		matches.WorstPlayer: {p2.ID},
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetMatchStatus(ctx, m.ID, "finished", "voting"); err != nil {
		t.Fatal(err)
	}

	if err := st.SetSetting(ctx, "awards_whatsapp_group_jid", "120363123456789012@g.us"); err != nil {
		t.Fatal(err)
	}

	items, err := st.EnqueueMatchAwardImages(ctx, m.ID, "", true)
	if err != nil {
		t.Fatalf("EnqueueMatchAwardImages: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("esperava 2 categorias com vencedor, veio %d", len(items))
	}
	if items[0].Category != "top_scorer" || len(items[0].Winners) != 2 {
		t.Fatalf("primeiro card inesperado: %+v", items[0])
	}
	if items[0].WhatsAppStatus != awards.WhatsAppPending {
		t.Fatalf("whatsapp_status = %q; esperado pending", items[0].WhatsAppStatus)
	}

	claimed, ok, err := st.ClaimNextPendingAwardImage(ctx)
	if err != nil || !ok {
		t.Fatalf("ClaimNextPendingAwardImage: ok=%v err=%v", ok, err)
	}
	if claimed.Status != awards.StatusGenerating || claimed.Attempts != 1 {
		t.Fatalf("claimed inesperado: %+v", claimed)
	}

	prev, err := st.MarkAwardImageReady(ctx, claimed.ID, "/api/awards/files/"+m.ID+"/card1.png", "image/png", "gemini-2.5-flash-image")
	if err != nil || prev != "" {
		t.Fatalf("MarkAwardImageReady: prev=%q err=%v", prev, err)
	}

	waPending, err := st.PendingWhatsAppAwardImages(ctx)
	if err != nil || len(waPending) != 1 || waPending[0].ID != claimed.ID {
		t.Fatalf("PendingWhatsAppAwardImages inesperado: %+v err=%v", waPending, err)
	}
	// Claim atômico reserva uma única vez (segunda reserva não retorna o mesmo card).
	waClaimed, ok, err := st.ClaimNextPendingWhatsAppAwardImage(ctx)
	if err != nil || !ok || waClaimed.ID != claimed.ID || waClaimed.WhatsAppStatus != awards.WhatsAppSending {
		t.Fatalf("ClaimNextPendingWhatsAppAwardImage: ok=%v item=%+v err=%v", ok, waClaimed, err)
	}
	if _, ok2, err := st.ClaimNextPendingWhatsAppAwardImage(ctx); err != nil || ok2 {
		t.Fatalf("segunda reserva deveria vir vazia: ok=%v err=%v", ok2, err)
	}
	if err := st.MarkAwardWhatsAppSent(ctx, claimed.ID, "MSG-999"); err != nil {
		t.Fatal(err)
	}

	// Regeneração manual de 1 categoria não agenda WhatsApp automaticamente.
	regen, err := st.EnqueueMatchAwardImages(ctx, m.ID, "top_scorer", false)
	if err != nil {
		t.Fatalf("regeneração: %v", err)
	}
	if regen[0].Status != awards.StatusPending || regen[0].WhatsAppStatus != awards.WhatsAppSkipped {
		t.Fatalf("estado pós-regeneração inesperado: %+v", regen[0])
	}
}
