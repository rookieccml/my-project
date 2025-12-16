package chat

import (
	"context"
	"log"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

func CreateOpenAiChatModel(ctx context.Context) (model.ToolCallingChatModel, error) {
	APIKEY := "dda469fc-4218-4f93-8d77-77f450c29f8f"
	Model := "doubao-1-5-pro-32k-250115"
	BaseUrl := "https://ark.cn-beijing.volces.com/api/v3"

	chatmodel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  APIKEY,
		Model:   Model,
		BaseURL: BaseUrl,
	})
	if err != nil {
		log.Fatalf("创建OpenAI聊天模型失败：%v", err)
	}
	return chatmodel, nil
}
