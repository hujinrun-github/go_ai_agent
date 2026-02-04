package agents

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// FunctionCallAgent 使用 OpenAI 原生 Function Calling 的 Agent
// 这是最直接利用 OpenAI API 工具调用能力的 Agent 实现
type FunctionCallAgent struct {
	*core.BaseAgent
	// parallelToolCalls 是否允许并行工具调用
	parallelToolCalls bool
	// autoExecuteTools 是否自动执行工具调用
	autoExecuteTools bool
}

// NewFunctionCallAgent 创建 Function Call Agent
func NewFunctionCallAgent(name string, llm core.LLM, opts ...core.AgentOption) *FunctionCallAgent {
	config := core.NewAgentConfig(name)
	config.MaxIterations = 10

	agent := &FunctionCallAgent{
		BaseAgent:         core.NewBaseAgent(config, llm),
		parallelToolCalls: true,
		autoExecuteTools:  true,
	}

	// 应用选项
	for _, opt := range opts {
		opt(agent.BaseAgent)
	}

	return agent
}

// Run 运行 Function Call Agent
func (a *FunctionCallAgent) Run(ctx context.Context, input string) (string, error) {
	return a.RunWithHistory(ctx, input, nil)
}

// RunWithHistory 使用自定义历史记录运行
func (a *FunctionCallAgent) RunWithHistory(ctx context.Context, input string, history []*core.Message) (string, error) {
	// 构建消息
	messages := a.BuildMessages(input)

	// 如果提供了自定义历史，合并到消息中
	if len(history) > 0 {
		if len(messages) > 0 && messages[0].Role == core.RoleSystem {
			newMessages := make([]*core.Message, 0, 1+len(history)+1)
			newMessages = append(newMessages, messages[0])
			newMessages = append(newMessages, history...)
			newMessages = append(newMessages, messages[len(messages)-1])
			messages = newMessages
		} else {
			messages = append(history, messages...)
		}
	}

	tools := a.GetTools()
	maxIter := a.GetConfig().MaxIterations

	for i := 0; i < maxIter; i++ {
		if a.GetConfig().Verbose {
			fmt.Printf("\n=== Function Call Iteration %d ===\n", i+1)
		}

		// 调用 LLM
		var response *core.Message
		var err error

		if len(tools) > 0 {
			response, err = a.GetLLM().InvokeWithTools(ctx, messages, tools)
		} else {
			response, err = a.GetLLM().Invoke(ctx, messages)
		}

		if err != nil {
			return "", core.NewAgentError(a.GetName(), "invoke", err)
		}

		// 检查是否有工具调用
		if !response.HasToolCalls() {
			// 没有工具调用，返回最终结果
			a.AddMessage(core.NewUserMessage(input))
			a.AddMessage(response)
			return response.Content, nil
		}

		if a.GetConfig().Verbose {
			fmt.Printf("Tool calls: %d\n", len(response.ToolCalls))
		}

		// 添加助手响应到消息中
		messages = append(messages, response)

		// 执行工具调用
		if a.autoExecuteTools {
			toolResults := a.executeToolCalls(ctx, response.ToolCalls)
			messages = append(messages, toolResults...)
		} else {
			// 如果不自动执行，返回带有工具调用的响应
			return response.Content, nil
		}
	}

	return "", core.ErrMaxIterationsReached
}

// executeToolCalls 执行所有工具调用
func (a *FunctionCallAgent) executeToolCalls(ctx context.Context, toolCalls []core.ToolCall) []*core.Message {
	results := make([]*core.Message, len(toolCalls))

	if a.parallelToolCalls && len(toolCalls) > 1 {
		// 并行执行
		done := make(chan int, len(toolCalls))

		for i, tc := range toolCalls {
			go func(idx int, toolCall core.ToolCall) {
				result := a.executeSingleToolCall(ctx, toolCall)
				results[idx] = result
				done <- idx
			}(i, tc)
		}

		// 等待所有完成
		for range toolCalls {
			<-done
		}
	} else {
		// 串行执行
		for i, tc := range toolCalls {
			results[i] = a.executeSingleToolCall(ctx, tc)
		}
	}

	return results
}

// executeSingleToolCall 执行单个工具调用
func (a *FunctionCallAgent) executeSingleToolCall(ctx context.Context, toolCall core.ToolCall) *core.Message {
	if a.GetConfig().Verbose {
		fmt.Printf("Executing tool: %s with args: %s\n", toolCall.Function.Name, toolCall.Function.Arguments)
	}

	// 解析参数
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
		return core.NewToolMessage(toolCall.ID, fmt.Sprintf("Error parsing arguments: %v", err))
	}

	// 执行工具
	result, err := a.ExecuteTool(ctx, toolCall.Function.Name, args)
	if err != nil {
		return core.NewToolMessage(toolCall.ID, fmt.Sprintf("Error: %v", err))
	}

	if a.GetConfig().Verbose {
		fmt.Printf("Tool result: %s\n", truncateForLog(result, 100))
	}

	return core.NewToolMessage(toolCall.ID, result)
}

// Stream 流式运行
func (a *FunctionCallAgent) Stream(ctx context.Context, input string) (<-chan string, <-chan error) {
	contentChan := make(chan string)
	errChan := make(chan error, 1)

	go func() {
		defer close(contentChan)
		defer close(errChan)

		result, err := a.Run(ctx, input)
		if err != nil {
			errChan <- err
			return
		}
		contentChan <- result
	}()

	return contentChan, errChan
}

// SetParallelToolCalls 设置是否并行执行工具调用
func (a *FunctionCallAgent) SetParallelToolCalls(parallel bool) {
	a.parallelToolCalls = parallel
}

// SetAutoExecuteTools 设置是否自动执行工具
func (a *FunctionCallAgent) SetAutoExecuteTools(auto bool) {
	a.autoExecuteTools = auto
}

// Chat 便捷的对话方法
func (a *FunctionCallAgent) Chat(input string) (string, error) {
	return a.Run(context.Background(), input)
}
