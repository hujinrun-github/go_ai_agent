package agents

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// ReflectionResult 反思结果
type ReflectionResult struct {
	// Iteration 迭代次数
	Iteration int `json:"iteration"`
	// Response 当前响应
	Response string `json:"response"`
	// Reflection 反思内容
	Reflection string `json:"reflection"`
	// Improvements 改进建议
	Improvements []string `json:"improvements"`
	// Score 质量评分 (0-10)
	Score float64 `json:"score"`
	// IsSatisfactory 是否满足要求
	IsSatisfactory bool `json:"is_satisfactory"`
}

// ReflectionAgent 实现自我反思模式的 Agent
// 通过迭代生成和反思来提高输出质量
type ReflectionAgent struct {
	*core.BaseAgent
	// results 反思历史记录
	results []ReflectionResult
	// reflectionPrompt 反思提示词模板
	reflectionPrompt string
	// satisfactionThreshold 满意度阈值
	satisfactionThreshold float64
}

// NewReflectionAgent 创建反思 Agent
func NewReflectionAgent(name string, llm core.LLM, opts ...core.AgentOption) *ReflectionAgent {
	config := core.NewAgentConfig(name)
	config.MaxIterations = 3

	agent := &ReflectionAgent{
		BaseAgent:             core.NewBaseAgent(config, llm),
		results:               make([]ReflectionResult, 0),
		reflectionPrompt:      defaultReflectionPrompt(),
		satisfactionThreshold: 7.0,
	}

	// 应用选项
	for _, opt := range opts {
		opt(agent.BaseAgent)
	}

	return agent
}

// defaultReflectionPrompt 默认反思提示词
func defaultReflectionPrompt() string {
	return `请仔细分析以下回答，并提供反思和改进建议：

原始问题：%s

当前回答：%s

请按以下格式回复：

## 反思分析
[对回答质量的分析]

## 改进建议
1. [具体改进建议1]
2. [具体改进建议2]
...

## 质量评分
分数：[0-10的数字]/10

## 是否满足要求
[是/否]

## 改进后的回答
[如果需要改进，提供改进后的完整回答]`
}

// Run 运行反思 Agent
func (a *ReflectionAgent) Run(ctx context.Context, input string) (string, error) {
	a.results = make([]ReflectionResult, 0)

	// 第一次生成
	messages := a.BuildMessages(input)
	response, err := a.GetLLM().Invoke(ctx, messages)
	if err != nil {
		return "", core.NewAgentError(a.GetName(), "initial_generation", err)
	}

	currentResponse := response.Content
	maxIter := a.GetConfig().MaxIterations

	for i := 0; i < maxIter; i++ {
		if a.GetConfig().Verbose {
			fmt.Printf("\n=== Reflection Iteration %d ===\n", i+1)
			fmt.Printf("Current Response:\n%s\n", truncateForLog(currentResponse, 200))
		}

		// 进行反思
		result, err := a.reflect(ctx, input, currentResponse, i+1)
		if err != nil {
			return "", core.NewAgentError(a.GetName(), "reflection", err)
		}

		a.results = append(a.results, result)

		if a.GetConfig().Verbose {
			fmt.Printf("Score: %.1f, Satisfactory: %v\n", result.Score, result.IsSatisfactory)
		}

		// 检查是否满足要求
		if result.IsSatisfactory || result.Score >= a.satisfactionThreshold {
			break
		}

		// 使用改进后的回答继续
		if result.Response != "" {
			currentResponse = result.Response
		}
	}

	// 保存历史
	a.AddMessage(core.NewUserMessage(input))
	a.AddMessage(core.NewAssistantMessage(currentResponse))

	return currentResponse, nil
}

// reflect 执行反思
func (a *ReflectionAgent) reflect(ctx context.Context, input, response string, iteration int) (ReflectionResult, error) {
	result := ReflectionResult{
		Iteration: iteration,
		Response:  response,
	}

	// 构建反思消息
	reflectionInput := fmt.Sprintf(a.reflectionPrompt, input, response)
	messages := []*core.Message{
		core.NewSystemMessage("你是一个专业的内容审核和改进助手。请仔细分析给定的内容并提供建设性的反馈。"),
		core.NewUserMessage(reflectionInput),
	}

	// 调用 LLM 进行反思
	reflectionResponse, err := a.GetLLM().Invoke(ctx, messages)
	if err != nil {
		return result, err
	}

	// 解析反思结果
	a.parseReflection(reflectionResponse.Content, &result)

	return result, nil
}

// parseReflection 解析反思结果
func (a *ReflectionAgent) parseReflection(content string, result *ReflectionResult) {
	result.Reflection = content

	// 解析质量评分
	if idx := strings.Index(content, "分数："); idx != -1 {
		scoreStr := content[idx+len("分数："):]
		if slashIdx := strings.Index(scoreStr, "/"); slashIdx != -1 {
			var score float64
			fmt.Sscanf(scoreStr[:slashIdx], "%f", &score)
			result.Score = score
		}
	} else if idx := strings.Index(strings.ToLower(content), "score:"); idx != -1 {
		scoreStr := content[idx+6:]
		var score float64
		fmt.Sscanf(scoreStr, "%f", &score)
		result.Score = score
	}

	// 解析是否满足要求
	lowerContent := strings.ToLower(content)
	if strings.Contains(lowerContent, "是否满足要求") {
		if strings.Contains(content, "是") && !strings.Contains(content, "否") {
			result.IsSatisfactory = true
		}
	}
	if strings.Contains(lowerContent, "satisfactory: yes") || strings.Contains(lowerContent, "satisfactory: true") {
		result.IsSatisfactory = true
	}

	// 解析改进建议
	if idx := strings.Index(content, "## 改进建议"); idx != -1 {
		endIdx := strings.Index(content[idx:], "## 质量评分")
		var suggestionsText string
		if endIdx != -1 {
			suggestionsText = content[idx+len("## 改进建议"):idx+endIdx]
		} else {
			suggestionsText = content[idx+len("## 改进建议"):]
		}

		// 解析列表项
		lines := strings.Split(suggestionsText, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "1.") || strings.HasPrefix(line, "2.") ||
				strings.HasPrefix(line, "3.") || strings.HasPrefix(line, "-") {
				suggestion := strings.TrimLeft(line, "0123456789.-) ")
				if suggestion != "" {
					result.Improvements = append(result.Improvements, suggestion)
				}
			}
		}
	}

	// 解析改进后的回答
	if idx := strings.Index(content, "## 改进后的回答"); idx != -1 {
		improvedResponse := strings.TrimSpace(content[idx+len("## 改进后的回答"):])
		if improvedResponse != "" {
			result.Response = improvedResponse
		}
	}
}

// RunWithHistory 使用自定义历史记录运行
func (a *ReflectionAgent) RunWithHistory(ctx context.Context, input string, history []*core.Message) (string, error) {
	return a.Run(ctx, input)
}

// Stream 流式运行
func (a *ReflectionAgent) Stream(ctx context.Context, input string) (<-chan string, <-chan error) {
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

// GetResults 获取反思结果历史
func (a *ReflectionAgent) GetResults() []ReflectionResult {
	return a.results
}

// SetReflectionPrompt 设置反思提示词
func (a *ReflectionAgent) SetReflectionPrompt(prompt string) {
	a.reflectionPrompt = prompt
}

// SetSatisfactionThreshold 设置满意度阈值
func (a *ReflectionAgent) SetSatisfactionThreshold(threshold float64) {
	a.satisfactionThreshold = threshold
}

// truncateForLog 截断日志输出
func truncateForLog(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
