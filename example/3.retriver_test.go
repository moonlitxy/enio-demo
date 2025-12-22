package example

import (
	"context"
	"enio-demo/config"
	"os"
	"testing"
	"time"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino-ext/components/retriever/milvus"
)

// 召回选择器
func TestRetriever(t *testing.T) {
	// 加载环境变量
	config.LoadEnv()
	client := config.InitClient()
	ctx := context.Background()
	// 初始化 embedder
	timeout := 30 * time.Second
	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey:  os.Getenv("ARK_API_KEY"),
		Model:   os.Getenv("EMBEDDER"),
		Timeout: &timeout,
	})
	if err != nil {
		t.Fatal("初始化embedder失败:", err)
	}
	// func NewRetriever(ctx context.Context, config *RetrieverConfig) (*Retriever, error) {
	retriever, err := milvus.NewRetriever(ctx, &milvus.RetrieverConfig{
		Client:      client,
		Collection:  "test",
		Partition:   nil,
		VectorField: "vector",
		OutputFields: []string{
			"id", "content", "metadata",
		},
		TopK:      2,
		Embedding: embedder,
	})
	if err != nil {
		t.Fatal("retriever init failed:", err)
	}
	docs, err := retriever.Retrieve(ctx, "csgo")
	if err != nil {
		t.Fatal("retriever retrieve failed:", err)
	}
	t.Log("retriever docs:", docs[0].Content)
	t.Log("retriever docs 2:", docs[1].Content)
	t.Log("retriever data:", docs[0])
}
