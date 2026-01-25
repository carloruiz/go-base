package embedding

import (
	"context"

	"github.com/cockroachdb/errors"
	"github.com/pgvector/pgvector-go"
	"google.golang.org/genai"
)

// GeminiEmbedder implements Embedder using Google's Gemini API.
type GeminiEmbedder struct {
	client     *genai.Client
	model      string
	dimensions int
}

// NewGeminiEmbedder creates a new Gemini-backed embedder.
func NewGeminiEmbedder(ctx context.Context, apiKey, model string, dimensions int) (*GeminiEmbedder, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create genai client")
	}

	return &GeminiEmbedder{
		client:     client,
		model:      model,
		dimensions: dimensions,
	}, nil
}

// EmbedText generates an embedding vector for the given text.
func (e *GeminiEmbedder) EmbedText(ctx context.Context, text string) (pgvector.Vector, error) {
	contents := []*genai.Content{
		genai.NewContentFromText(text, genai.RoleUser),
	}

	config := &genai.EmbedContentConfig{
		OutputDimensionality: genai.Ptr(int32(e.dimensions)),
	}

	result, err := e.client.Models.EmbedContent(ctx, e.model, contents, config)
	if err != nil {
		return pgvector.Vector{}, errors.Wrap(err, "failed to embed content")
	}

	if len(result.Embeddings) == 0 {
		return pgvector.Vector{}, errors.New("no embeddings returned")
	}

	// Convert []float64 to []float32 for pgvector
	values := result.Embeddings[0].Values
	floats := make([]float32, len(values))
	for i, v := range values {
		floats[i] = float32(v)
	}

	return pgvector.NewVector(floats), nil
}

