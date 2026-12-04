package gemini

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"futdarapaziada/api/internal/awards"
)

func TestClientDisabledWithoutKey(t *testing.T) {
	c := NewClient("", "")
	if c.Enabled() {
		t.Fatal("esperava cliente desabilitado sem api key")
	}
	if c.ModelName() != "gemini-2.5-flash-image" {
		t.Fatalf("modelo padrão = %q", c.ModelName())
	}
	_, err := c.GenerateImage(context.Background(), "teste", nil)
	if !errors.Is(err, awards.ErrGeminiNotConfigured) {
		t.Fatalf("erro = %v; esperado %v", err, awards.ErrGeminiNotConfigured)
	}
}

func TestClientGenerateImageSuccess(t *testing.T) {
	fakePNG := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	var gotKey string
	var gotParts int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-goog-api-key")
		var req generateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotParts = len(req.Contents[0].Parts)
		if req.GenerationConfig.ImageConfig.AspectRatio != "3:4" {
			t.Errorf("aspectRatio = %q; esperado 3:4", req.GenerationConfig.ImageConfig.AspectRatio)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{
				{
					"content": map[string]any{
						"parts": []map[string]any{
							{
								"inlineData": map[string]string{
									"mimeType": "image/png",
									"data":     base64.StdEncoding.EncodeToString(fakePNG),
								},
							},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	c := NewClient("secret-key", "gemini-2.5-flash-image")
	c.baseURL = srv.URL

	img, err := c.GenerateImage(context.Background(), "Card MVP", []ReferenceImage{
		{MIMEType: "image/jpeg", Data: []byte("avatar-bytes")},
	})
	if err != nil {
		t.Fatalf("GenerateImage erro: %v", err)
	}
	if gotKey != "secret-key" {
		t.Fatalf("header x-goog-api-key = %q", gotKey)
	}
	if gotParts != 2 {
		t.Fatalf("parts enviados = %d; esperado 2 (prompt + avatar)", gotParts)
	}
	if img.MIMEType != "image/png" || string(img.Data) != string(fakePNG) {
		t.Fatalf("imagem devolvida inesperada: mime=%q len=%d", img.MIMEType, len(img.Data))
	}
}

func TestClientGenerateImageHTTPFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"code":429,"message":"quota"}}`))
	}))
	defer srv.Close()

	c := NewClient("secret-key", "gemini-2.5-flash-image")
	c.baseURL = srv.URL

	if _, err := c.GenerateImage(context.Background(), "Card MVP", nil); err == nil {
		t.Fatal("esperava erro em HTTP 429")
	}
}
