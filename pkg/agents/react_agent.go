package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// ReActStep 表示 ReAct 循环中的一个步骤
type ReActStep struct {
	Thought     string `json:"thought"`
	Action      string `json:"action"`
	ActionInput string `json:"action_input"`
	Observation string `json:"observation"`
}

// ReActAgent 实现 ReAct (Reasoning + Acting) 模式的 Agent
// ReAct 通过交替执行推理(Thought)和行动(Action)来解决复杂任务
type ReActAgent struct {
	*core.BaseAgent
	// steps 记录执行步骤
	steps []ReActStep
	// stopWords 停止词
	stopWords []string
}

// NewReActAgent 创建 ReAct Agent
func NewReActAgent(name string, llm core.LLM, opts ...core.AgentOption) *ReActAgent {
	config := core.NewAgentConfig(name)
	config.MaxIterations = 10

	agent := &ReActAgent{
		BaseAgent: core.NewBaseAgent(config, llm),
		steps:     make([]ReActStep, 0),
		stopWords: []string{"Final Answer:", "最终答案:"},
	}

	// 设置默认系统提示
	agent.GetConfig().SystemPrompt = defaultReActPrompt()

	// 应用选项
	for _, opt := range opts {
		opt(agent.BaseAgent)
	}

	return agent
}

// defaultReActPrompt 默认 ReAct 系统提示
func defaultReActPrompt() string {
	return `You are a helpful AI assistant that uses the ReAct (Reasoning + Acting) framework to solve problems.

For each step, you should:
1. **Thought**: Analyze the current situation and reason about what to do next
2. **Action**: Choose a tool to use (or respond with Final Answer if done)
3. **Action Input**: Provide the input for the chosen action

Available tools will be provided. Use this exact format:

Thought: [your reasoning]
Action: [tool_name]
Action Input: [input for the tool]

When you have enough information to answer, use:

Thought: [your final reasoning]
Final Answer: [your complete answer to the user]

Remember:
- Always start with a Thought
- Use tools when you need external information
- Provide a Final Answer when you're done`
}

// Run 运行 ReAct Agent
func (a *ReActAgent) Run(ctx context.Context, input string) (string, error) {
	a.steps = make([]ReActStep, 0) // 重置步骤

	// 构建初始消息
	messages := a.BuildMessages(input)

	// 添加工具描述
	toolsDesc := a.buildToolsDescription()
	if toolsDesc != "" {
		messages = append([]*core.Message{
			core.NewSystemMessage(a.GetConfig().SystemPrompt + "\n\n" + toolsDesc),
		}, messages[1:]...)
	}

	maxIter := a.GetConfig().MaxIterations

	for i := 0; i < maxIter; i++ {
		if a.GetConfig().Verbose {
			fmt.Printf("\n=== ReAct Iteration %d ===\n", i+1)
		}

		// 调用 LLM
		response, err := a.GetLLM().Invoke(ctx, messages)
		if err != nil {
			return "", core.NewAgentError(a.GetName(), "invoke", err)
		}

		content := response.Content

		if a.GetConfig().Verbose {
			fmt.Printf("LLM Response:\n%s\n", content)
		}

		// 解析响应
		step, finalAnswer, done := a.parseResponse(content)

		if done {
			// 保存历史
			a.AddMessage(core.NewUserMessage(input))
			a.AddMessage(core.NewAssistantMessage(finalAnswer))
			return finalAnswer, nil
		}

		// 执行动作
		observation, err := a.executeAction(ctx, step.Action, step.ActionInput)
		if err != nil {
			observation = fmt.Sprintf("Error: %v", err)
		}
		step.Observation = observation

		a.steps = append(a.steps, step)

		// 将结果添加到消息中
		messages = append(messages, core.NewAssistantMessage(content))
		messages = append(messages, core.NewUserMessage(fmt.Sprintf("Observation: %s", observation)))

		if a.GetConfig().Verbose {
			fmt.Printf("Action: %s\nAction Input: %s\nObservation: %s\n",
				step.Action, step.ActionInput, observation)
		}
	}

	return "", core.ErrMaxIterationsReached
}

// RunWithHistory 使用自定义历史记录运行
func (a *ReActAgent) RunWithHistory(ctx context.Context, input string, history []*core.Message) (string, error) {
	// ReAct Agent 通常不使用历史，直接运行
	return a.Run(ctx, input)
}

// Stream 流式运行（ReAct 不完全支持流式）
func (a *ReActAgent) Stream(ctx context.Context, input string) (<-chan string, <-chan error) {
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

// parseResponse 解析 LLM 响应
func (a *ReActAgent) parseResponse(content string) (ReActStep, string, bool) {
	step := ReActStep{}

	// 检查是否包含 Final Answer
	for _, stopWord := range a.stopWords {
		if idx := strings.Index(content, stopWord); idx != -1 {
			finalAnswer := strings.TrimSpace(content[idx+len(stopWord):])
			step.Thought = strings.TrimSpace(content[:idx])
			return step, finalAnswer, true
		}
	}

	// 解析 Thought
	if idx := strings.Index(content, "Thought:"); idx != -1 {
		endIdx := strings.Index(content[idx:], "Action:")
		if endIdx != -1 {
			step.Thought = strings.TrimSpace(content[idx+8 : idx+endIdx])
		} else {
			step.Thought = strings.TrimSpace(content[idx+8:])
		}
	}

	// 解析 Action
	if idx := strings.Index(content, "Action:"); idx != -1 {
		endIdx := strings.Index(content[idx:], "Action Input:")
		if endIdx != -1 {
			step.Action = strings.TrimSpace(content[idx+7 : idx+endIdx])
		} else {
			rest := content[idx+7:]
			if newlineIdx := strings.Index(rest, "\n"); newlineIdx != -1 {
				step.Action = strings.TrimSpace(rest[:newlineIdx])
			} else {
				step.Action = strings.TrimSpace(rest)
			}
		}
	}

	// 解析 Action Input
	if idx := strings.Index(content, "Action Input:"); idx != -1 {
		rest := content[idx+13:]
		// 找到下一个关键词或结尾
		endIdx := len(rest)
		for _, keyword := range []string{"Thought:", "Action:", "Observation:"} {
			if i := strings.Index(rest, keyword); i != -1 && i < endIdx {
				endIdx = i
			}
		}
		step.ActionInput = strings.TrimSpace(rest[:endIdx])
	}

	return step, "", false
}

// executeAction 执行动作
func (a *ReActAgent) executeAction(ctx context.Context, action, actionInput string) (string, error) {
	tool, exists := a.GetTool(action)
	if !exists {
		return "", core.NewToolError(action, core.ErrToolNotFound)
	}

	// 尝试解析 JSON 格式的输入
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(actionInput), &args); err != nil {
		// 如果不是 JSON，作为单一输入
		args = map[string]interface{}{
			"input": actionInput,
			"query": actionInput, // 兼容搜索工具
		}
	}

	return tool.Execute(ctx, args)
}

// buildToolsDescription 构建工具描述
func (a *ReActAgent) buildToolsDescription() string {
	tools := a.GetTools()
	if len(tools) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("Available Tools:\n")

	for _, tool := range tools {
		sb.WriteString(fmt.Sprintf("- %s: %s\n", tool.GetName(), tool.GetDescription()))
	}

	return sb.String()
}

// GetSteps 获取执行步骤
func (a *ReActAgent) GetSteps() []ReActStep {
	return a.steps
}

// SetStopWords 设置停止词
func (a *ReActAgent) SetStopWords(words []string) {
	a.stopWords = words
}
