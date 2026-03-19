package rag

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/embedding/ollama"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

type Embedder struct {
	embedder embedding.Embedder
}

func NewEmbedder(ctx context.Context, baseURL, model string) (*Embedder, error) {
	embedder, err := ollama.NewEmbedder(ctx, &ollama.EmbeddingConfig{
		BaseURL: baseURL,
		Model:   model,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Ollama embedder: %w", err)
	}

	return &Embedder{
		embedder: embedder,
	}, nil
}

func (e *Embedder) Embed(ctx context.Context, text string) ([]float32, error) {
	hlog.CtxInfof(ctx, "[Embedder] Embedding text (length: %d)", len(text))

	if e == nil || e.embedder == nil {
		hlog.CtxErrorf(ctx, "[Embedder] Embedder is nil")
		return nil, fmt.Errorf("embedder not initialized")
	}

	vectors, err := e.embedder.EmbedStrings(ctx, []string{text})
	if err != nil {
		hlog.CtxErrorf(ctx, "[Embedder] Failed to generate embedding: %v", err)
		return nil, fmt.Errorf("embedding failed: %w", err)
	}

	if len(vectors) == 0 || len(vectors[0]) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	result := make([]float32, len(vectors[0]))
	for i, v := range vectors[0] {
		result[i] = float32(v)
	}
	return result, nil
}

func (e *Embedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	hlog.CtxInfof(ctx, "[Embedder] Batch embedding (count: %d)", len(texts))

	if e == nil || e.embedder == nil {
		return nil, fmt.Errorf("embedder not initialized")
	}

	vectors, err := e.embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("batch embedding failed: %w", err)
	}

	results := make([][]float32, len(vectors))
	for i, vec := range vectors {
		results[i] = make([]float32, len(vec))
		for j, v := range vec {
			results[i][j] = float32(v)
		}
	}
	return results, nil
}

func (e *Embedder) GetDimension() int {
	return 768
}
