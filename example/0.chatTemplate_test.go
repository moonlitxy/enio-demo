package example

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/cloudwego/eino-ext/components/model/ark"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func TestChatTemplate(t *testing.T) {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	ctx := context.Background()
	newMomdel, err := ark.NewChatModel(ctx, &ark.ChatModelConfig{
		APIKey: os.Getenv("ARK_API_KEY"),
		Model:  os.Getenv("MODEL"),
	})
	if err != nil {
		log.Fatal("Error creating chatTemplate")
	}
	template := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个{role}"),
		&schema.Message{
			Role:    schema.User,
			Content: "请帮帮我，帮我解决{task}",
		},
	)
	params := map[string]any{
		"role": "智能问答助手",
		"task": "帮我查看今天北京天气",
	}

	//inputs := []*schema.Message{
	//	schema.SystemMessage("你是一个高中生"),
	//	schema.UserMessage("你好"),
	//}
	result, err := template.Format(ctx, params)
	if err != nil {
		log.Fatal("生成 result 错误:", err)
	}

	outMsg, err := newMomdel.Generate(ctx, result)
	if err != nil {
		log.Fatal("模型输出问题:", err)
	}
	println(outMsg.Content)
}
