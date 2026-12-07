package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"futdarapaziada/api/internal/matches"
)

func TestAdminAddAndRemoveParticipantDuringVoting(t *testing.T) {
	st := newTestStore(t, "participants")
	ctx := context.Background()

	admin, err := st.CreateUser(ctx, "Admin", "admin@part.test", "", "hash", "#0A3B28", "admin")
	if err != nil {
		t.Fatal(err)
	}
	forgot, err := st.CreateUser(ctx, "Esquecido", "forgot@part.test", "", "hash", "#112233", "player")
	if err != nil {
		t.Fatal(err)
	}
	noShow, err := st.CreateUser(ctx, "Faltoso", "noshow@part.test", "", "hash", "#332211", "player")
	if err != nil {
		t.Fatal(err)
	}

	m, err := st.CreateMatch(ctx, MatchInput{
		MatchDate:            "2026-12-06",
		StartTime:            "11:00",
		EndTime:              "12:30",
		Venue:                "Arena Futiba",
		ConfirmationDeadline: time.Now().Add(time.Hour),
	}, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Confirm(ctx, m.ID, admin.ID, "going"); err != nil {
		t.Fatal(err)
	}
	if err := st.Confirm(ctx, m.ID, noShow.ID, "going"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetMatchStatus(ctx, m.ID, "closed", "open"); err != nil {
		t.Fatal(err)
	}
	if err := st.FinishMatch(ctx, m.ID, admin.ID, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Admin adiciona quem esqueceu de confirmar durante a votação.
	if _, err := st.AdminAddParticipant(ctx, m.ID, forgot.ID); err != nil {
		t.Fatalf("AdminAddParticipant: %v", err)
	}
	isPart, err := st.IsParticipant(ctx, m.ID, forgot.ID)
	if err != nil || !isPart {
		t.Fatalf("esperava forgot como participante; isPart=%v err=%v", isPart, err)
	}

	// Registra votos envolvendo o faltoso (como votante e como candidato).
	if err := st.CastVote(ctx, m.ID, admin.ID, "top_scorer", noShow.ID, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.CastVote(ctx, m.ID, noShow.ID, "top_scorer", forgot.ID, nil); err != nil {
		t.Fatal(err)
	}

	// Admin remove o faltoso: sai de going e limpa os 2 votos dele/para ele.
	_, removedVotes, err := st.AdminRemoveParticipant(ctx, m.ID, noShow.ID)
	if err != nil {
		t.Fatalf("AdminRemoveParticipant: %v", err)
	}
	if removedVotes != 2 {
		t.Fatalf("removedVotes = %d; esperado 2", removedVotes)
	}
	isPart, err = st.IsParticipant(ctx, m.ID, noShow.ID)
	if err != nil || isPart {
		t.Fatalf("esperava noShow fora dos participantes; isPart=%v err=%v", isPart, err)
	}

	// Depois de encerrar a votação (finished), bloqueia alterações.
	if err := st.SetMatchStatus(ctx, m.ID, "finished", "voting"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AdminAddParticipant(ctx, m.ID, noShow.ID); !errors.Is(err, matches.ErrParticipantsLocked) {
		t.Fatalf("esperava ErrParticipantsLocked, veio %v", err)
	}
	if _, _, err := st.AdminRemoveParticipant(ctx, m.ID, forgot.ID); !errors.Is(err, matches.ErrParticipantsLocked) {
		t.Fatalf("esperava ErrParticipantsLocked, veio %v", err)
	}
}
