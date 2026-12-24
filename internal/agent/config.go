package agent

import (
	"fmt"

	"google.golang.org/genai"
)

// NewClientConfig builds the genai client configuration of the integrator
// agent: the API key arrives as an explicit parameter from the caller (the
// program entrypoint is the single place that receives the key; nothing here
// reads the environment) and the Gemini API backend is pinned explicitly
// with the literal backend genai.BackendGeminiAPI (spec 02), so that
// environment variables such as GOOGLE_GENAI_USE_VERTEXAI cannot switch the
// backend to Vertex AI.
func NewClientConfig(apiKey string) (*genai.ClientConfig, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("agent: API key is required")
	}
	return &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	}, nil
}
