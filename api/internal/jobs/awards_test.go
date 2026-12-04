package jobs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"futdarapaziada/api/internal/awards"
	"futdarapaziada/api/internal/gemini"
	"futdarapaziada/api/internal/matches"
	"futdarapaziada/api/internal/store"
)

type fakeGemini struct {
	calls int
	refs  []gemini.ReferenceImage
}

func (f *fakeGemini) Enabled() bool     { return true }
func (f *fakeGemini) ModelName() string { return "gemini-2.5-flash-image" }
func (f *fakeGemini) GenerateImage(_ context.Context, _ string, refs []gemini.ReferenceImage) (gemini.GeneratedImage, error) {
	f.calls++
	f.refs = append([]gemini.ReferenceImage(nil), refs...)
	return gemini.GeneratedImage{
		MIMEType: "image/png",
		Data:     []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A},
		Model:    "gemini-2.5-flash-image",
	}, nil
}

type sentMedia struct {
	recipient string
	caption   string
	mimeType  string
	filename  string
}

type fakeMediaSender struct {
	media []sentMedia
}

func (f *fakeMediaSender) Send(_, _ string) (string, error) { return "text-ok", nil }
func (f *fakeMediaSender) SendMedia(recipient, _ string, mimeType, filename, caption string) (string, error) {
	f.media = append(f.media, sentMedia{
		recipient: recipient,
		caption:   caption,
		mimeType:  mimeType,
		filename:  filename,
	})
	return "wa-media-1", nil
}

func TestProcessAwardImagesGeneratesAndSendsWhatsApp(t *testing.T) {
	st, _ := jobsTestStore(t)
	ctx := context.Background()

	admin, err := st.CreateUser(ctx, "Admin", "admin@job-awards.test", "", "hash", "#0A3B28", "admin")
	if err != nil {
		t.Fatal(err)
	}
	winner, err := st.CreateUser(ctx, "João Silva", "joao@job-awards.test", "", "hash", "#112233", "player")
	if err != nil {
		t.Fatal(err)
	}

	mediaDir := t.TempDir()
	avatarDir := filepath.Join(mediaDir, "avatars", winner.ID)
	if err := os.MkdirAll(avatarDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(avatarDir, "foto.jpg"), []byte("fake-jpeg"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetAvatar(ctx, winner.ID, "/api/avatars/"+winner.ID+"/foto.jpg"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(ctx, "awards_whatsapp_group_jid", "120363123456789012@g.us"); err != nil {
		t.Fatal(err)
	}

	m, err := st.CreateMatch(ctx, store.MatchInput{
		MatchDate:            "2026-12-03",
		StartTime:            "20:00",
		EndTime:              "21:00",
		Venue:                "Arena Fut",
		ConfirmationDeadline: time.Now().Add(time.Hour),
	}, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, uid := range []string{admin.ID, winner.ID} {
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
	if err := st.ReplaceVotes(ctx, m.ID, admin.ID, map[matches.Category][]string{
		matches.TopScorer: {winner.ID},
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetMatchStatus(ctx, m.ID, "finished", "voting"); err != nil {
		t.Fatal(err)
	}

	if _, err := st.EnqueueMatchAwardImages(ctx, m.ID, "", true); err != nil {
		t.Fatal(err)
	}

	gen := &fakeGemini{}
	sender := &fakeMediaSender{}
	runner := New(st, sender, "https://fut.devarthur.com.br")
	runner.ConfigureAwards(gen, mediaDir)
	runner.awardSendDelay = 0

	runner.processAwardImages()

	if gen.calls != 1 {
		t.Fatalf("gemini calls = %d; esperado 1", gen.calls)
	}
	if len(gen.refs) != 1 || gen.refs[0].MIMEType != "image/jpeg" {
		t.Fatalf("avatar de referência não foi enviado ao Gemini: %+v", gen.refs)
	}
	if len(sender.media) != 1 {
		t.Fatalf("envios de mídia WhatsApp = %d; esperado 1", len(sender.media))
	}
	if sender.media[0].recipient != "120363123456789012@g.us" || !strings.Contains(sender.media[0].caption, "João Silva") {
		t.Fatalf("envio WhatsApp inesperado: %+v", sender.media[0])
	}

	items, err := st.AwardImagesByMatch(ctx, m.ID)
	if err != nil || len(items) != 1 {
		t.Fatalf("AwardImagesByMatch: %+v err=%v", items, err)
	}
	if items[0].Status != awards.StatusReady || items[0].WhatsAppStatus != awards.WhatsAppSent {
		t.Fatalf("estado final inesperado: status=%q wa=%q", items[0].Status, items[0].WhatsAppStatus)
	}
}
