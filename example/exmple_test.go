package example

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/joho/godotenv"
	ark "github.com/sashabaranov/go-openai"
)

func TestChatCompletion(t *testing.T) {
	godotenv.Load("./.env")
	config := ark.DefaultConfig(os.Getenv("ARK_API_KEY"))
	config.BaseURL = "https://ark.cn-beijing.volces.com/api/v3"
	client := ark.NewClientWithConfig(config)

	fmt.Println("----- image input -----")
	req := ark.ChatCompletionRequest{
		Model: "doubao-seed-1-6-flash-250828",
		Messages: []ark.ChatCompletionMessage{
			{
				Role: ark.ChatMessageRoleUser,
				MultiContent: []ark.ChatMessagePart{
					{
						Type: ark.ChatMessagePartTypeImageURL,
						ImageURL: &ark.ChatMessageImageURL{
							URL: "https://ark-project.tos-cn-beijing.ivolces.com/images/view.jpeg",
						},
					},
					{

						Type: ark.ChatMessagePartTypeText,
						Text: "这是哪里？",
					},
				},
			},
		},
	}

	resp, err := client.CreateChatCompletion(context.Background(), req)
	if err != nil {
		fmt.Printf("ChatCompletion error: %v\n", err)
		return
	}
	fmt.Println(resp.Choices[0].Message.Content)
}
