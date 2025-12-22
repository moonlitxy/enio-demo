package config

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	cli "github.com/milvus-io/milvus-sdk-go/v2/client"
)

func LoadEnv() {
	// 加载环境变量
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Error loading .env file,err:", err)
	}
}

//var MilvusCli cli.Client

func InitClient() cli.Client {
	//初始化客户端
	ctx := context.Background()
	client, err := cli.NewClient(ctx, cli.Config{
		Address: "192.168.9.132:19530",
		DBName:  "milvus_db",
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	//MilvusCli = client
	return client
}
