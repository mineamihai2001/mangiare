package service

import (
	"context"

	"github.com/mineamihai2001/mangiare/lib/env"
	"google.golang.org/genai"
)

const defaultGeminiModel = "gemini-flash-latest"

// GenerateText sends a prompt to Gemini and returns the text response.
// It expects API key in GEMINI_API_KEY (or GOOGLE_API_KEY).
func GenerateText(ctx context.Context, prompt string) (string, error) {
	apiKey := env.Config.GeminiAPIKey

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return "", err
	}

	resp, err := client.Models.GenerateContent(
		ctx,
		defaultGeminiModel,
		genai.Text(prompt),
		nil,
	)
	if err != nil {
		return "", err
	}

	return resp.Text(), nil
}

