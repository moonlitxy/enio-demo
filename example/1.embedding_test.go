package example

import (
	"context"
	"os"
	"testing"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/joho/godotenv"
)

func TestEmbedding(t *testing.T) {
	godotenv.Load("../.env")
	ctx := context.Background()
	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: os.Getenv("ARK_API_KEY"),
		Model:  os.Getenv("EMBEDDER"),
	})
	if err != nil {
		t.Errorf("NewEmbedder failed: %v", err)
	}
	input := []string{"你好"}
	embeddings, err := embedder.EmbedStrings(ctx, input)
	if err != nil {
		t.Errorf("Embedding failed: %v", err)
	}
	if len(embeddings) != 1 {
		t.Errorf("Expected 1 embedding, got %d", len(embeddings))
	}
	for i, embedding := range embeddings {
		println("文本", i+1, "的向量维度:", len(embedding))
	}
}
