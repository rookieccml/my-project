package main

import (
	"ai-eino-interview-agent/chatApp/agent/comprehensive"
	"ai-eino-interview-agent/chatApp/agent/resume"
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	schoolAgent, err := comprehensive.NewSchoolAgent()
	if err != nil {
		log.Fatalf("校招智能体创建失败: %v\n", err)
	}

	resumeAgent, err := resume.NewResumeAgent()
	if err != nil {
		log.Fatalf("简历智能体创建失败: %v\n", err)
	}

	// 按顺序只能先执行简历智能体，再执行校招智能体
	agent := &adk.SequentialAgentConfig{
		Name:        "SequentialAgent",
		Description: "按照顺序执行简历智能体和校招智能体",
		SubAgents: []adk.Agent{
			resumeAgent,
			schoolAgent,
		},
	}

	sequentialAgent, err := adk.NewSequentialAgent(ctx, agent)
	if err != nil {
		log.Fatalf("顺序智能体创建失败: %v\n", err)
	}

	AgentTest(sequentialAgent)
}

func AgentTest(agent adk.Agent) {
	ctx := context.Background()

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent: agent,
	})

	fmt.Println("=========Agent交互测试=========")
	fmt.Println("输入问题进行测试，输入 'exit' 或 'quit' 退出")
	fmt.Println("==============================")

	processInput := func(input string) {
		messages := []*schema.Message{
			schema.UserMessage(input),
		}

		// 启动智能体
		iter := runner.Run(ctx, messages)

		fmt.Println("Agent :")

		for {
			event, ok := iter.Next()

			if !ok {
				break
			}

			if event.Err != nil {
				log.Fatalf("智能体运行失败: %v\n", event.Err)
				break
			}

			//打印智能体输出
			if event.Output != nil && event.Output.MessageOutput != nil {
				content := event.Output.MessageOutput.Message.Content
				if content != "" {
					fmt.Printf("%s", content)
				}
			}
		}
		fmt.Println()
	}

	autoInput := "E:\\gotest\\mianshiba\\backend\\chatApp\\chenbaizhang.pdf"

	if autoInput != "" {
		fmt.Printf("自动输入: %s\n", autoInput)
		processInput(autoInput)
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n 用户输入: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("用户输入失败: %v\n", err)
			continue
		}
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			fmt.Println("退出测试")
			break
		}
		processInput(input)
	}
}
