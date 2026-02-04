// Package agents 提供各种 Agent 实现
package agents

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// SimpleAgent 简单对话 Agent
// 最基础的 Agent 实现，支持对话和可选的工具调用
type SimpleAgent struct {
	*core.BaseAgent
}

// NewSimpleAgent 创建简单 Agent
func NewSimpleAgent(name string, llm core.LLM, opts ...core.AgentOption) *SimpleAgent {
	config := core.NewAgentConfig(name)
	agent := &SimpleAgent{
		BaseAgent: core.NewBaseAgent(config, llm),
	}

	// 应用选项
	for _, opt := range opts {
		opt(agent.BaseAgent)
	}

	return agent
}

// Run 运行 Agent
func (a *SimpleAgent) Run(ctx context.Context, input string) (string, error) {
	return a.RunWithHistory(ctx, input, nil)
}

// RunWithHistory 使用自定义历史记录运行
func (a *SimpleAgent) RunWithHistory(ctx context.Context, input string, history []*core.Message) (string, error) {
	// 构建消息
	messages := a.BuildMessages(input)

	// 如果提供了自定义历史，插入到系统消息之后
	if len(history) > 0 {
		if len(messages) > 0 && messages[0].Role == core.RoleSystem {
			// 保留系统消息，插入历史
			newMessages := make([]*core.Message, 0, 1+len(history)+1)
			newMessages = append(newMessages, messages[0])
			newMessages = append(newMessages, history...)
			newMessages = append(newMessages, messages[len(messages)-1])
			messages = newMessages
		} else {
			messages = append(history, messages...)
		}
	}

	// 获取工具
	tools := a.GetTools()

	var response *core.Message
	var err error

	if len(tools) > 0 {
		// 带工具调用
		response, err = a.GetLLM().InvokeWithTools(ctx, messages, tools)
		if err != nil {
			return "", core.NewAgentError(a.GetName(), "invoke", err)
		}

		// 处理工具调用
		if response.HasToolCalls() {
			response, err = a.handleToolCalls(ctx, messages, response)
			if err != nil {
				return "", err
			}
		}
	} else {
		// 无工具调用
		response, err = a.GetLLM().Invoke(ctx, messages)
		if err != nil {
			return "", core.NewAgentError(a.GetName(), "invoke", err)
		}
	}

	// 保存历史
	a.AddMessage(core.NewUserMessage(input))
	a.AddMessage(response)

	return response.Content, nil
}

// handleToolCalls 处理工具调用
func (a *SimpleAgent) handleToolCalls(ctx context.Context, messages []*core.Message, response *core.Message) (*core.Message, error) {
	// 将助手响应添加到消息中
	messages = append(messages, response)

	// 执行所有工具调用
	for _, toolCall := range response.ToolCalls {
		// 解析参数
		var args map[string]interface{}
		if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
			return nil, core.NewToolError(toolCall.Function.Name, fmt.Errorf("invalid arguments: %w", err))
		}

		// 执行工具
		result, err := a.ExecuteTool(ctx, toolCall.Function.Name, args)
		if err != nil {
			// 将错误作为工具结果返回给 LLM
			result = fmt.Sprintf("Error: %v", err)
		}

		// 添加工具结果消息
		toolMsg := core.NewToolMessage(toolCall.ID, result)
		messages = append(messages, toolMsg)
	}

	// 再次调用 LLM 获取最终响应
	return a.GetLLM().Invoke(ctx, messages)
}

// Stream 流式运行 Agent
func (a *SimpleAgent) Stream(ctx context.Context, input string) (<-chan string, <-chan error) {
	contentChan := make(chan string)
	errChan := make(chan error, 1)

	go func() {
		defer close(contentChan)
		defer close(errChan)

		messages := a.BuildMessages(input)

		// 注意：流式模式下不支持工具调用
		streamChan, streamErrChan := a.GetLLM().Stream(ctx, messages)

		var fullContent string
		for {
			select {
			case content, ok := <-streamChan:
				if !ok {
					// 保存历史
					a.AddMessage(core.NewUserMessage(input))
					a.AddMessage(core.NewAssistantMessage(fullContent))
					return
				}
				fullContent += content
				contentChan <- content
			case err, ok := <-streamErrChan:
				if ok && err != nil {
					errChan <- err
					return
				}
			}
		}
	}()

	return contentChan, errChan
}

// Chat 便捷的对话方法
func (a *SimpleAgent) Chat(input string) (string, error) {
	return a.Run(context.Background(), input)
}

// Reset 重置 Agent 状态
func (a *SimpleAgent) Reset() {
	a.ClearHistory()
}
