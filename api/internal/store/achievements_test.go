package store

import (
	"context"
	"testing"
	"time"
)

func TestSyncAchievementsFromHistory(t *testing.T) {
	f := newScoreFixture(t)
	ctx := context.Background()
	f.finishAndScore()
	if err := f.s.ConfirmStats(ctx, f.match, f.ana); err != nil {
		t.Fatal(err)
	}

	// Carga inicial em silêncio, uma vez só.
	if err := f.s.BackfillAchievements(ctx); err != nil {
		t.Fatal(err)
	}
	var backfilled int
	if err := f.s.pool.QueryRow(ctx, `select count(*) from member_achievements where backfill`).Scan(&backfilled); err != nil || backfilled == 0 {
		t.Fatalf("carga inicial = %d, %v", backfilled, err)
	}
	if again, err := f.s.SyncAchievements(ctx, false); err != nil || len(again) != 0 {
		t.Fatalf("sincronizar de novo não cria nada: %v, %v", again, err)
	}

	my, err := f.s.MemberAchievements(ctx, f.bia)
	if err != nil {
		t.Fatal(err)
	}
	if my.TotalCount != 35 {
		t.Errorf("total = %d, want 35", my.TotalCount)
	}
	got := map[string]bool{}
	for _, a := range my.Achievements {
		for _, tier := range a.Tiers {
			if tier.UnlockedAt != nil {
				got[a.Key] = true
				if *tier.UnlockedAt != "2099-01-01" || tier.RarityPct == 0 {
					t.Errorf("%s nível %d: data %v raridade %d", a.Key, tier.Level, *tier.UnlockedAt, tier.RarityPct)
				}
			}
		}
		if a.Key == "goals" && a.Current != 3 {
			t.Errorf("gols atuais = %d, want 3", a.Current)
		}
	}
	// Bia: estreia, MVP, melhores passes, artilheiro, gol, assistência,
	// hat-trick, noite de gala e perfeito (nota 10).
	for _, key := range []string{"debut", "mvp", "best_passer", "goal_leader", "goals", "assists", "hat_trick", "gala_night", "perfect"} {
		if !got[key] {
			t.Errorf("Bia deveria ter %s (tem %v)", key, got)
		}
	}
	if got["worst_player"] || got["matches_played"] {
		t.Errorf("Bia não deveria ter perna de pau nem 5 partidas: %v", got)
	}
	if my.UnlockedCount != len(my.Unseen) || !my.Unseen[0].Backfill {
		t.Errorf("tudo da carga inicial está não visto: %d desbloqueadas, %+v", my.UnlockedCount, my.Unseen)
	}

	if err := f.s.MarkAchievementsSeen(ctx, f.bia, time.Now()); err != nil {
		t.Fatal(err)
	}
	if my, _ = f.s.MemberAchievements(ctx, f.bia); len(my.Unseen) != 0 {
		t.Errorf("depois de ver: %+v", my.Unseen)
	}

	profile, err := f.s.ProfileAchievements(ctx, f.edu)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]int{}
	for _, p := range profile {
		keys[p.Key] = p.Level
	}
	if keys["worst_player"] != 1 || keys["debut"] != 1 || len(keys) != 2 {
		t.Errorf("perfil de Edu = %+v", profile)
	}
}

func TestSyncAchievementsLogsOnlyNewUnlocks(t *testing.T) {
	f := newScoreFixture(t)
	ctx := context.Background()
	if err := f.s.BackfillAchievements(ctx); err != nil { // sem partidas finalizadas ainda
		t.Fatal(err)
	}
	f.finishAndScore()
	f.s.SyncAchievementsAndLog(ctx)

	var feed int
	if err := f.s.pool.QueryRow(ctx, `select count(*) from activity_log where kind = 'achievement'`).Scan(&feed); err != nil {
		t.Fatal(err)
	}
	var members int
	if err := f.s.pool.QueryRow(ctx, `select count(distinct user_id) from member_achievements where not backfill`).Scan(&members); err != nil {
		t.Fatal(err)
	}
	if feed == 0 || feed != members {
		t.Errorf("feed = %d linhas, want uma por membro (%d)", feed, members)
	}
	var msg string
	if err := f.s.pool.QueryRow(ctx, `select message from activity_log where kind = 'achievement' and message like 'Edu %' order by message limit 1`).Scan(&msg); err != nil {
		t.Fatal(err)
	}
	if msg != "Edu conquistou Perna de pau de carteirinha · Bronze e Estreia" {
		t.Errorf("mensagem = %q", msg)
	}

	// Sem estatísticas confirmadas, gols não contam; ao confirmar, entram.
	var goals int
	f.s.pool.QueryRow(ctx, `select count(*) from member_achievements where user_id = $1 and achievement = 'goals'`, f.bia).Scan(&goals)
	if goals != 0 {
		t.Fatalf("gols sem confirmação contaram: %d", goals)
	}
	if err := f.s.ConfirmStats(ctx, f.match, f.ana); err != nil {
		t.Fatal(err)
	}
	f.s.SyncAchievementsAndLog(ctx)
	f.s.pool.QueryRow(ctx, `select count(*) from member_achievements where user_id = $1 and achievement = 'goals'`, f.bia).Scan(&goals)
	if goals != 1 {
		t.Errorf("gols depois de confirmar = %d, want 1 (bronze)", goals)
	}
}
