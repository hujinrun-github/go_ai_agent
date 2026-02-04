// 示例：简单对话 Agent
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-ai-agent/helloagents"
	"github.com/go-ai-agent/helloagents/pkg/core"
)

func llmWithOpenAI() {
	// 创建 LLM（使用默认配置，从环境变量读取 API Key）
	llm, err := helloagents.NewLLM(nil)
	if err != nil {
		fmt.Printf("Failed to create LLM: %v\n", err)
		fmt.Println("Please set OPENAI_API_KEY environment variable")
		os.Exit(1)
	}

	// 创建简单 Agent
	agent := helloagents.NewSimpleAgent(
		"assistant",
		llm,
		helloagents.WithSystemPrompt("你是一个友好的AI助手，善于回答各种问题。"),
	)

	// 开始对话
	ctx := context.Background()

	// 第一轮对话
	response, err := agent.Run(ctx, "你好！请介绍一下你自己。")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Assistant: %s\n\n", response)

	// 第二轮对话（保持上下文）
	response, err = agent.Run(ctx, "你能帮我做什么？")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Assistant: %s\n\n", response)

	// 查看对话历史
	fmt.Println("=== 对话历史 ===")
	for i, msg := range agent.GetHistory() {
		fmt.Printf("%d. [%s]: %s\n", i+1, msg.Role, truncate(msg.Content, 100))
	}
}

func llmWithLocalModel() {
	// 创建 LLM（使用默认配置，从环境变量读取 API Key）
	llm, err := helloagents.NewLLM(&core.LLMConfig{
		Provider:    core.ProviderOllama,
		BaseURL:     "http://localhost:11434/v1",
		Model:       "qwen2:7b",
		APIKey:      "ollama",
		Temperature: 0.5,
	})
	if err != nil {
		fmt.Printf("Failed to create LLM: %v\n", err)
		fmt.Println("Please set OPENAI_API_KEY environment variable")
		os.Exit(1)
	}

	// 创建简单 Agent
	agent := helloagents.NewSimpleAgent(
		"assistant",
		llm,
		helloagents.WithSystemPrompt("你是一个友好的AI助手，善于回答各种问题。"),
	)

	// 开始对话
	ctx := context.Background()

	// 第一轮对话
	response, err := agent.Run(ctx, "你好！请介绍一下你自己。")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Assistant: %s\n\n", response)

	// 第二轮对话（保持上下文）
	response, err = agent.Run(ctx, "你能帮我做什么？")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Assistant: %s\n\n", response)

	// 查看对话历史
	fmt.Println("=== 对话历史 ===")
	for i, msg := range agent.GetHistory() {
		fmt.Printf("%d. [%s]: %s\n", i+1, msg.Role, truncate(msg.Content, 100))
	}
}

func main() {
	llmWithLocalModel()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
