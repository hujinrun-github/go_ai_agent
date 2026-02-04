package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// PlanStep 计划步骤
type PlanStep struct {
	// ID 步骤 ID
	ID int `json:"id"`
	// Description 步骤描述
	Description string `json:"description"`
	// Tool 要使用的工具（可选）
	Tool string `json:"tool,omitempty"`
	// Dependencies 依赖的步骤 ID
	Dependencies []int `json:"dependencies,omitempty"`
	// Status 状态：pending, running, completed, failed
	Status string `json:"status"`
	// Result 执行结果
	Result string `json:"result,omitempty"`
}

// Plan 执行计划
type Plan struct {
	// Goal 目标
	Goal string `json:"goal"`
	// Steps 步骤列表
	Steps []PlanStep `json:"steps"`
}

// PlanAndSolveAgent 实现"先规划后执行"模式的 Agent
// 首先将复杂任务分解为可执行的步骤，然后逐步执行
type PlanAndSolveAgent struct {
	*core.BaseAgent
	// currentPlan 当前执行计划
	currentPlan *Plan
	// planPrompt 规划提示词
	planPrompt string
}

// NewPlanAndSolveAgent 创建规划执行 Agent
func NewPlanAndSolveAgent(name string, llm core.LLM, opts ...core.AgentOption) *PlanAndSolveAgent {
	config := core.NewAgentConfig(name)
	config.MaxIterations = 15

	agent := &PlanAndSolveAgent{
		BaseAgent:  core.NewBaseAgent(config, llm),
		planPrompt: defaultPlanPrompt(),
	}

	// 应用选项
	for _, opt := range opts {
		opt(agent.BaseAgent)
	}

	return agent
}

// defaultPlanPrompt 默认规划提示词
func defaultPlanPrompt() string {
	return `请为以下任务创建一个详细的执行计划。将任务分解为具体、可执行的步骤。

任务：%s

可用工具：%s

请以 JSON 格式返回计划，格式如下：
{
  "goal": "任务目标",
  "steps": [
    {
      "id": 1,
      "description": "步骤描述",
      "tool": "要使用的工具名称（如需要）",
      "dependencies": []
    }
  ]
}

注意：
1. 每个步骤应该是具体、可执行的
2. 如果步骤需要使用工具，请在 tool 字段指定
3. 如果步骤依赖其他步骤的结果，请在 dependencies 中指定步骤 ID
4. 最后一步应该是汇总结果并给出最终答案`
}

// Run 运行规划执行 Agent
func (a *PlanAndSolveAgent) Run(ctx context.Context, input string) (string, error) {
	// 第一阶段：生成计划
	plan, err := a.generatePlan(ctx, input)
	if err != nil {
		return "", core.NewAgentError(a.GetName(), "planning", err)
	}

	a.currentPlan = plan

	if a.GetConfig().Verbose {
		fmt.Printf("\n=== Generated Plan ===\n")
		fmt.Printf("Goal: %s\n", plan.Goal)
		for _, step := range plan.Steps {
			fmt.Printf("Step %d: %s (tool: %s)\n", step.ID, step.Description, step.Tool)
		}
	}

	// 第二阶段：执行计划
	results := make(map[int]string)
	
	for i := range plan.Steps {
		step := &plan.Steps[i]

		// 检查依赖
		if !a.checkDependencies(step, results) {
			step.Status = "failed"
			step.Result = "dependencies not satisfied"
			continue
		}

		step.Status = "running"

		if a.GetConfig().Verbose {
			fmt.Printf("\n=== Executing Step %d ===\n", step.ID)
			fmt.Printf("Description: %s\n", step.Description)
		}

		// 执行步骤
		result, err := a.executeStep(ctx, step, results)
		if err != nil {
			step.Status = "failed"
			step.Result = fmt.Sprintf("Error: %v", err)
			if a.GetConfig().Verbose {
				fmt.Printf("Step %d failed: %v\n", step.ID, err)
			}
		} else {
			step.Status = "completed"
			step.Result = result
			results[step.ID] = result
			if a.GetConfig().Verbose {
				fmt.Printf("Step %d completed: %s\n", step.ID, truncateForLog(result, 100))
			}
		}
	}

	// 第三阶段：生成最终答案
	finalAnswer, err := a.generateFinalAnswer(ctx, input, plan)
	if err != nil {
		return "", core.NewAgentError(a.GetName(), "final_answer", err)
	}

	// 保存历史
	a.AddMessage(core.NewUserMessage(input))
	a.AddMessage(core.NewAssistantMessage(finalAnswer))

	return finalAnswer, nil
}

// generatePlan 生成执行计划
func (a *PlanAndSolveAgent) generatePlan(ctx context.Context, input string) (*Plan, error) {
	// 构建工具描述
	toolsDesc := a.buildToolsDescription()

	// 构建规划消息
	planInput := fmt.Sprintf(a.planPrompt, input, toolsDesc)
	messages := []*core.Message{
		core.NewSystemMessage("你是一个专业的任务规划助手。请将复杂任务分解为可执行的步骤。"),
		core.NewUserMessage(planInput),
	}

	// 调用 LLM 生成计划
	response, err := a.GetLLM().Invoke(ctx, messages)
	if err != nil {
		return nil, err
	}

	// 解析计划
	plan, err := a.parsePlan(response.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse plan: %w", err)
	}

	// 初始化状态
	for i := range plan.Steps {
		plan.Steps[i].Status = "pending"
	}

	return plan, nil
}

// parsePlan 解析计划 JSON
func (a *PlanAndSolveAgent) parsePlan(content string) (*Plan, error) {
	// 提取 JSON 部分
	jsonStart := strings.Index(content, "{")
	jsonEnd := strings.LastIndex(content, "}")
	
	if jsonStart == -1 || jsonEnd == -1 {
		return nil, fmt.Errorf("no JSON found in response")
	}

	jsonStr := content[jsonStart : jsonEnd+1]

	var plan Plan
	if err := json.Unmarshal([]byte(jsonStr), &plan); err != nil {
		return nil, err
	}

	return &plan, nil
}

// checkDependencies 检查依赖是否满足
func (a *PlanAndSolveAgent) checkDependencies(step *PlanStep, results map[int]string) bool {
	for _, depID := range step.Dependencies {
		if _, exists := results[depID]; !exists {
			return false
		}
	}
	return true
}

// executeStep 执行单个步骤
func (a *PlanAndSolveAgent) executeStep(ctx context.Context, step *PlanStep, previousResults map[int]string) (string, error) {
	// 如果步骤指定了工具，直接执行工具
	if step.Tool != "" {
		tool, exists := a.GetTool(step.Tool)
		if !exists {
			// 如果工具不存在，使用 LLM 执行
			return a.executeStepWithLLM(ctx, step, previousResults)
		}

		// 构建工具参数
		args := map[string]interface{}{
			"query": step.Description,
			"input": step.Description,
		}

		// 添加依赖结果作为上下文
		for depID, result := range previousResults {
			args[fmt.Sprintf("step_%d_result", depID)] = result
		}

		return tool.Execute(ctx, args)
	}

	// 使用 LLM 执行步骤
	return a.executeStepWithLLM(ctx, step, previousResults)
}

// executeStepWithLLM 使用 LLM 执行步骤
func (a *PlanAndSolveAgent) executeStepWithLLM(ctx context.Context, step *PlanStep, previousResults map[int]string) (string, error) {
	// 构建上下文
	var contextBuilder strings.Builder
	if len(previousResults) > 0 {
		contextBuilder.WriteString("Previous results:\n")
		for depID := range step.Dependencies {
			if result, exists := previousResults[depID]; exists {
				contextBuilder.WriteString(fmt.Sprintf("- Step %d: %s\n", depID, truncateForLog(result, 200)))
			}
		}
		contextBuilder.WriteString("\n")
	}

	messages := []*core.Message{
		core.NewSystemMessage("你是一个专业的任务执行助手。请根据给定的步骤描述和上下文，完成具体任务。"),
		core.NewUserMessage(fmt.Sprintf("%sCurrent task: %s\n\nPlease complete this task and provide a clear result.", contextBuilder.String(), step.Description)),
	}

	response, err := a.GetLLM().Invoke(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

// generateFinalAnswer 生成最终答案
func (a *PlanAndSolveAgent) generateFinalAnswer(ctx context.Context, input string, plan *Plan) (string, error) {
	// 构建执行结果摘要
	var resultsBuilder strings.Builder
	resultsBuilder.WriteString("Execution Summary:\n")
	
	for _, step := range plan.Steps {
		resultsBuilder.WriteString(fmt.Sprintf("\nStep %d (%s): %s\n", step.ID, step.Status, step.Description))
		if step.Result != "" {
			resultsBuilder.WriteString(fmt.Sprintf("Result: %s\n", truncateForLog(step.Result, 300)))
		}
	}

	messages := []*core.Message{
		core.NewSystemMessage("你是一个专业的总结助手。请根据任务执行结果，给出简洁、准确的最终答案。"),
		core.NewUserMessage(fmt.Sprintf("Original question: %s\n\n%s\n\nPlease provide a comprehensive final answer based on the execution results.", input, resultsBuilder.String())),
	}

	response, err := a.GetLLM().Invoke(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

// buildToolsDescription 构建工具描述
func (a *PlanAndSolveAgent) buildToolsDescription() string {
	tools := a.GetTools()
	if len(tools) == 0 {
		return "No tools available"
	}

	var sb strings.Builder
	for _, tool := range tools {
		sb.WriteString(fmt.Sprintf("- %s: %s\n", tool.GetName(), tool.GetDescription()))
	}
	return sb.String()
}

// RunWithHistory 使用自定义历史记录运行
func (a *PlanAndSolveAgent) RunWithHistory(ctx context.Context, input string, history []*core.Message) (string, error) {
	return a.Run(ctx, input)
}

// Stream 流式运行
func (a *PlanAndSolveAgent) Stream(ctx context.Context, input string) (<-chan string, <-chan error) {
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

// GetPlan 获取当前计划
func (a *PlanAndSolveAgent) GetPlan() *Plan {
	return a.currentPlan
}

// SetPlanPrompt 设置规划提示词
func (a *PlanAndSolveAgent) SetPlanPrompt(prompt string) {
	a.planPrompt = prompt
}
