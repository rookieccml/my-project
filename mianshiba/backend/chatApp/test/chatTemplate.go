package test

import (
	"context"
	"log"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func createChatTemplate() prompt.ChatTemplate {
	return prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是{role},请用{style}的语气回答问题，帮助用户回答面试上的问题。"),
		schema.UserMessage("问题:{question}"),
	)
}

func MessageTemplate() []*schema.Message {
	template := createChatTemplate()

	message, err := template.Format(context.Background(), map[string]any{
		"role":     "经验丰富的大厂开发面试专家",
		"style":    "温和且专业，条理清晰",
		"question": "什么是GO语言？请从面试的角度讲解。",
	})
	if err != nil {
		log.Fatalf("格式化信息面板失败：%v", err)
	}
	return message
}
