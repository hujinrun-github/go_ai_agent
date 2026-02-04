// 示例：ReAct Agent 与工具使用
package main

import (
	"context"
	"fmt"
	"os"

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

	// 创建计算器工具
	calculator := helloagents.NewCalculatorTool()

	// 创建搜索工具
	searchTool := helloagents.NewSearchTool()

	// 创建 ReAct Agent
	agent := helloagents.NewReActAgent(
		"react-assistant",
		llm,
		helloagents.WithTools(calculator, searchTool),
		helloagents.WithVerbose(true),
		helloagents.WithMaxIterations(5),
	)

	ctx := context.Background()

	// 测试计算能力
	fmt.Println("=== 测试数学计算 ===")
	response, err := agent.Run(ctx, "请计算 (15 * 8 + 42) / 6 的结果")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Final Answer: %s\n\n", response)
	}

	// 查看执行步骤
	fmt.Println("=== 执行步骤 ===")
	for i, step := range agent.GetSteps() {
		fmt.Printf("Step %d:\n", i+1)
		fmt.Printf("  Thought: %s\n", truncate(step.Thought, 100))
		fmt.Printf("  Action: %s\n", step.Action)
		fmt.Printf("  Observation: %s\n\n", truncate(step.Observation, 100))
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
