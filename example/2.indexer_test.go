package example

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino-ext/components/indexer/milvus"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
	cli "github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
)

var collection = "test"
var fields = []*entity.Field{
	{
		Name:     "id",
		DataType: entity.FieldTypeVarChar,
		TypeParams: map[string]string{
			"max_length": "255",
		},
		PrimaryKey: true,
	},
	{
		Name:     "vector", // 确保字段名匹配
		DataType: entity.FieldTypeBinaryVector,
		TypeParams: map[string]string{
			"dim": "81920",
		},
	},
	{
		Name:     "content",
		DataType: entity.FieldTypeVarChar,
		TypeParams: map[string]string{
			"max_length": "8192",
		},
	},
	{
		Name:     "metadata",
		DataType: entity.FieldTypeJSON,
	},
}

func TestIndexer(t *testing.T) {
	// 加载环境变量
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	// 测试索引器
	InitClient()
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

	indexer, err := milvus.NewIndexer(ctx, &milvus.IndexerConfig{
		Client:     MilvusCli,
		Collection: collection,
		Fields:     fields,
		Embedding:  embedder, // 传入文档的同时做好向量化
	})
	if err != nil {
		t.Fatal("初始化indexer失败:", err)
	}
	doc := []*schema.Document{
		/*{
			ID:       "milvus-1",
			Content:  "这是id 1的内容",
			MetaData: map[string]any{"h1": "milvus"},
		},
		{
			ID:       "milvus-2",
			Content:  "这是id 2的内容",
			MetaData: map[string]any{"h2": "milvus"},
		},*/
		{
			ID:       "milvus-3",
			Content:  "come on csgo",
			MetaData: map[string]any{"h1": "cs"},
		},
		{
			ID:       "milvus-4",
			Content:  "come on csgo2",
			MetaData: map[string]any{"h2": "cs2"},
		},
	}

	ids, err := indexer.Store(ctx, doc)
	if err != nil {
		t.Fatal("添加indexer失败:", err)
	}
	t.Log("ids:", ids)
}

// 全局变量
var MilvusCli cli.Client

func InitClient() {
	//初始化客户端
	ctx := context.Background()
	client, err := cli.NewClient(ctx, cli.Config{
		Address: "192.168.9.132:19530",
		DBName:  "milvus_db",
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	MilvusCli = client
}

func IndexerRAG() {
	ctx := context.Background()
	// 初始化嵌入器
	timeout := 30 * time.Second
	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey:  os.Getenv("ARK_API_KEY"),
		Model:   os.Getenv("EMBEDDER"),
		Timeout: &timeout,
	})
	if err != nil {
		panic(err)
	}

	indexer, err := milvus.NewIndexer(ctx, &milvus.IndexerConfig{
		Client:     MilvusCli,
		Collection: collection,
		Fields:     fields,
		Embedding:  embedder,
		//DocumentConverter: DocFunc(),
	})
	if err != nil {
		log.Fatalf("Failed to create indexer: %v", err)
	}

	docs := []*schema.Document{
		{
			ID:      "1",
			Content: "你说得对。但是原神是一款二次元开放大世界游戏",
			MetaData: map[string]any{
				"author": "木乔",
			},
		},
	}

	ids, err := indexer.Store(ctx, docs)
	if err != nil {
		log.Panicf("Failed to store documents: %v", err)

	}

	log.Printf("Stored documents with IDs: %v", ids)

}

func DocFunc(ctx context.Context, docs []*schema.Document, vectors [][]float64) ([]interface{}, error) {
	return nil, nil
}
