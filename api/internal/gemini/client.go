// Package gemini encapsula chamadas HTTP à API REST do Gemini para geração
// de imagens comemorativas com suporte a imagens de referência (avatares).
package gemini

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"futdarapaziada/api/internal/awards"
)

const defaultBaseURL = "https://generativelanguage.googleapis.com"

// ReferenceImage é uma foto de referência (avatar) enviada junto ao prompt.
type ReferenceImage struct {
	MIMEType string
	Data     []byte
}

// GeneratedImage é o binário devolvido pelo modelo.
type GeneratedImage struct {
	MIMEType string
	Data     []byte
	Model    string
}

// Generator abstrai o provedor de geração de imagens para os jobs e testes.
type Generator interface {
	Enabled() bool
	ModelName() string
	GenerateImage(ctx context.Context, prompt string, refs []ReferenceImage) (GeneratedImage, error)
}

// Client chama o endpoint generateContent da API REST do Gemini.
type Client struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

func NewClient(apiKey, model string) *Client {
	if strings.TrimSpace(model) == "" {
		model = "gemini-2.5-flash-image"
	}
	return &Client{
		apiKey:  strings.TrimSpace(apiKey),
		model:   strings.TrimSpace(model),
		baseURL: defaultBaseURL,
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.apiKey != ""
}

func (c *Client) ModelName() string {
	if c == nil {
		return ""
	}
	return c.model
}

type generateRequest struct {
	Contents         []content        `json:"contents"`
	GenerationConfig generationConfig `json:"generationConfig"`
}

type content struct {
	Parts []part `json:"parts"`
}

type part struct {
	Text       string      `json:"text,omitempty"`
	InlineData *inlineData `json:"inlineData,omitempty"`
}

type inlineData struct {
	MIMEType string `json:"mimeType"`
	Data     string `json:"data"`
}

type generationConfig struct {
	ResponseModalities []string    `json:"responseModalities"`
	ImageConfig        imageConfig `json:"imageConfig"`
}

type imageConfig struct {
	AspectRatio string `json:"aspectRatio"`
}

type generateResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text       string      `json:"text,omitempty"`
				InlineData *inlineData `json:"inlineData,omitempty"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *Client) GenerateImage(ctx context.Context, prompt string, refs []ReferenceImage) (GeneratedImage, error) {
	if !c.Enabled() {
		return GeneratedImage{}, awards.ErrGeminiNotConfigured
	}

	parts := make([]part, 0, 1+len(refs))
	parts = append(parts, part{Text: prompt})
	for _, ref := range refs {
		if len(ref.Data) == 0 || ref.MIMEType == "" {
			continue
		}
		parts = append(parts, part{
			InlineData: &inlineData{
				MIMEType: ref.MIMEType,
				Data:     base64.StdEncoding.EncodeToString(ref.Data),
			},
		})
	}

	payload := generateRequest{
		Contents: []content{{Parts: parts}},
		GenerationConfig: generationConfig{
			ResponseModalities: []string{"IMAGE"},
			ImageConfig:        imageConfig{AspectRatio: "3:4"},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return GeneratedImage{}, err
	}

	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", strings.TrimRight(c.baseURL, "/"), c.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return GeneratedImage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return GeneratedImage{}, fmt.Errorf("gemini: %w", err)
	}
	defer resp.Body.Close()

	// Limite de 25 MB para resposta JSON com imagem em base64.
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return GeneratedImage{}, fmt.Errorf("gemini: lendo resposta: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return GeneratedImage{}, fmt.Errorf("gemini: status %d: %s", resp.StatusCode, truncate(string(respBody), 240))
	}

	var parsed generateResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return GeneratedImage{}, fmt.Errorf("gemini: resposta inválida: %w", err)
	}
	if parsed.Error != nil {
		return GeneratedImage{}, fmt.Errorf("gemini: erro %d: %s", parsed.Error.Code, parsed.Error.Message)
	}

	for _, cand := range parsed.Candidates {
		for _, p := range cand.Content.Parts {
			if p.InlineData == nil || p.InlineData.Data == "" {
				continue
			}
			mime := p.InlineData.MIMEType
			if !isAllowedImageMIME(mime) {
				continue
			}
			raw, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
			if err != nil {
				return GeneratedImage{}, fmt.Errorf("gemini: decodificando imagem: %w", err)
			}
			return GeneratedImage{
				MIMEType: mime,
				Data:     raw,
				Model:    c.model,
			}, nil
		}
	}
	return GeneratedImage{}, fmt.Errorf("gemini: resposta sem imagem gerada")
}

func isAllowedImageMIME(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/png", "image/jpeg", "image/webp":
		return true
	default:
		return false
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
