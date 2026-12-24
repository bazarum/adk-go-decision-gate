package decider

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/adk/v2/exp/classifier"
	"google.golang.org/adk/v2/exp/classifier/geminidecisions"
)

// MeasureTimeout bounds every decision-measurement call to 5 seconds
// (spec 02). The decider makes exactly one measured call per Measure and
// never makes a second attempt.
const MeasureTimeout = 5 * time.Second

// NewClassifier builds the Gemini Decision 2 classifier client. The API key
// arrives as an explicit parameter from the caller (the program entrypoint is
// the single place that receives the key); nothing here reads the
// environment. The Gemini API backend is pinned by setting VertexAI
// explicitly to false, so no variable of the environment
// (GOOGLE_GENAI_USE_VERTEXAI and friends) can switch the backend to Vertex
// AI. The returned classifier performs a single HTTP request per Classify
// call and makes no second attempt; the caller measures the call under
// MeasureTimeout.
func NewClassifier(ctx context.Context, apiKey string) (classifier.Classifier, error) {
	return newClassifier(apiKey, "", MeasureTimeout)
}

// newClassifier is the single constructor of the classifier clients:
// NewClassifier uses the MeasureTimeout and the real Gemini API endpoint;
// the decider tests point it at an httptest server with a shorter timeout.
// An empty API key, a non-positive timeout or a backend error always fail.
func newClassifier(apiKey, baseURL string, timeout time.Duration) (classifier.Classifier, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("decider: API key is required")
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("decider: timeout must be positive")
	}
	vertexAI := false
	c, err := geminidecisions.New(geminidecisions.Config{
		APIKey:   apiKey,
		VertexAI: &vertexAI,
		BaseURL:  baseURL,
		Timeout:  timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("decider: build classifier: %w", err)
	}
	return c, nil
}
