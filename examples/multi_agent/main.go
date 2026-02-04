// 示例：多 Agent 协作（A2A 协议）
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-ai-agent/helloagents"
)

func main() {
	// 创建 LLM
	llm, err := helloagents.NewLLM(nil)
	if err != nil {
		fmt.Printf("Failed to create LLM: %v\n", err)
		fmt.Println("Please set OPENAI_API_KEY environment variable")
		os.Exit(1)
	}

	ctx := context.Background()

	// ==================== 创建多个 Agent ====================
	fmt.Println("=== 创建多个专业 Agent ===\n")

	// 创建写作 Agent
	writerAgent := helloagents.NewSimpleAgent(
		"writer",
		llm,
		helloagents.WithSystemPrompt("你是一个专业的技术文档写作者，擅长撰写清晰、准确的技术文章。"),
	)
	a2aWriter := helloagents.NewA2AAgent(writerAgent, "技术文档写作专家", []string{"writing", "documentation"})

	// 创建代码 Agent
	coderAgent := helloagents.NewSimpleAgent(
		"coder",
		llm,
		helloagents.WithSystemPrompt("你是一个资深的 Go 语言开发者，擅长编写高质量的代码。"),
	)
	a2aCoder := helloagents.NewA2AAgent(coderAgent, "Go 语言开发专家", []string{"coding", "review"})

	// 创建 Agent 网络
	network := helloagents.NewA2ANetwork()
	network.Register(a2aWriter)
	network.Register(a2aCoder)

	// 启动网络
	networkCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	network.Start(networkCtx)

	fmt.Printf("Network started with %d agents\n", network.AgentCount())

	// 列出所有 Agent
	fmt.Println("\nRegistered Agents:")
	for _, card := range network.ListAgents() {
		fmt.Printf("  - %s: %s (capabilities: %v)\n", card.Name, card.Description, card.Capabilities)
	}

	// ==================== 任务分发 ====================
	fmt.Println("\n=== 任务分发 ===\n")

	// 创建写作任务
	writeTask := helloagents.NewA2ATask("writing", "请写一段关于 Go 语言 goroutine 的简短介绍（50字以内）", a2aWriter.GetID())
	fmt.Printf("Submitted writing task: %s\n", writeTask.ID)

	// 提交任务
	network.SubmitTask(writeTask)

	// 等待任务完成
	time.Sleep(5 * time.Second)

	// 检查任务状态
	task, _ := network.GetTask(writeTask.ID)
	fmt.Printf("\nTask Status: %s\n", task.Status)
	if task.Status == "completed" {
		fmt.Printf("Result: %s\n", truncate(task.Result, 200))
	} else if task.Status == "failed" {
		fmt.Printf("Error: %s\n", task.Error)
	}

	// ==================== 直接调用 Agent ====================
	fmt.Println("\n=== 直接调用 Agent ===\n")

	// 查找编码 Agent
	coders := network.FindAgentsByCapability("coding")
	if len(coders) > 0 {
		coder := coders[0]
		fmt.Printf("Found coder agent: %s\n", coder.GetName())

		// 直接调用
		response, err := coder.Run(ctx, "写一个简单的 Go 函数来计算两个整数的和")
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Response:\n%s\n", response)
		}
	}

	// 停止网络
	network.Stop()
	fmt.Println("\nNetwork stopped")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
