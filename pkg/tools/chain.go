package tools

import (
	"context"
	"fmt"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// ChainStep 工具链步骤
type ChainStep struct {
	// Tool 要执行的工具
	Tool core.Tool
	// Args 静态参数
	Args map[string]interface{}
	// InputMapping 输入映射（从上一步结果映射）
	InputMapping map[string]string
	// OutputKey 输出键名
	OutputKey string
	// Condition 条件函数（返回 false 则跳过）
	Condition func(ctx context.Context, results map[string]string) bool
}

// ToolChain 工具链
// 支持串联多个工具，前一个工具的输出可以作为后一个工具的输入
type ToolChain struct {
	name        string
	description string
	steps       []ChainStep
	verbose     bool
}

// NewToolChain 创建新的工具链
func NewToolChain(name, description string) *ToolChain {
	return &ToolChain{
		name:        name,
		description: description,
		steps:       make([]ChainStep, 0),
	}
}

// AddStep 添加步骤
func (c *ToolChain) AddStep(step ChainStep) *ToolChain {
	c.steps = append(c.steps, step)
	return c
}

// Add 简化的添加步骤方法
func (c *ToolChain) Add(tool core.Tool, args map[string]interface{}, outputKey string) *ToolChain {
	return c.AddStep(ChainStep{
		Tool:      tool,
		Args:      args,
		OutputKey: outputKey,
	})
}

// AddWithMapping 添加带输入映射的步骤
func (c *ToolChain) AddWithMapping(tool core.Tool, inputMapping map[string]string, outputKey string) *ToolChain {
	return c.AddStep(ChainStep{
		Tool:         tool,
		InputMapping: inputMapping,
		OutputKey:    outputKey,
	})
}

// SetVerbose 设置详细日志
func (c *ToolChain) SetVerbose(verbose bool) *ToolChain {
	c.verbose = verbose
	return c
}

// Execute 执行工具链
func (c *ToolChain) Execute(ctx context.Context, initialArgs map[string]interface{}) (map[string]string, error) {
	results := make(map[string]string)

	for i, step := range c.steps {
		// 检查条件
		if step.Condition != nil && !step.Condition(ctx, results) {
			if c.verbose {
				fmt.Printf("[ToolChain] Step %d (%s) skipped by condition\n", i+1, step.Tool.GetName())
			}
			continue
		}

		// 构建参数
		args := make(map[string]interface{})

		// 复制静态参数
		for k, v := range step.Args {
			args[k] = v
		}

		// 应用输入映射
		for argName, resultKey := range step.InputMapping {
			if val, exists := results[resultKey]; exists {
				args[argName] = val
			}
		}

		// 合并初始参数（如果是第一步）
		if i == 0 {
			for k, v := range initialArgs {
				if _, exists := args[k]; !exists {
					args[k] = v
				}
			}
		}

		if c.verbose {
			fmt.Printf("[ToolChain] Executing step %d: %s with args: %v\n", i+1, step.Tool.GetName(), args)
		}

		// 执行工具
		result, err := step.Tool.Execute(ctx, args)
		if err != nil {
			return results, fmt.Errorf("step %d (%s) failed: %w", i+1, step.Tool.GetName(), err)
		}

		// 存储结果
		if step.OutputKey != "" {
			results[step.OutputKey] = result
		}

		if c.verbose {
			fmt.Printf("[ToolChain] Step %d result: %s\n", i+1, truncateString(result, 100))
		}
	}

	return results, nil
}

// ExecuteToString 执行工具链并返回最后一步的结果
func (c *ToolChain) ExecuteToString(ctx context.Context, initialArgs map[string]interface{}) (string, error) {
	results, err := c.Execute(ctx, initialArgs)
	if err != nil {
		return "", err
	}

	// 返回最后一步的结果
	if len(c.steps) > 0 {
		lastKey := c.steps[len(c.steps)-1].OutputKey
		if lastKey != "" {
			return results[lastKey], nil
		}
	}

	return "", nil
}

// GetName 获取工具链名称
func (c *ToolChain) GetName() string {
	return c.name
}

// GetDescription 获取工具链描述
func (c *ToolChain) GetDescription() string {
	return c.description
}

// Length 获取步骤数量
func (c *ToolChain) Length() int {
	return len(c.steps)
}

// truncateString 截断字符串
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// ParallelExecutor 并行工具执行器
type ParallelExecutor struct {
	tools   []core.Tool
	verbose bool
}

// NewParallelExecutor 创建并行执行器
func NewParallelExecutor(tools ...core.Tool) *ParallelExecutor {
	return &ParallelExecutor{
		tools: tools,
	}
}

// ExecuteResult 执行结果
type ExecuteResult struct {
	ToolName string
	Result   string
	Error    error
}

// Execute 并行执行所有工具
func (p *ParallelExecutor) Execute(ctx context.Context, args map[string]interface{}) []ExecuteResult {
	results := make([]ExecuteResult, len(p.tools))
	done := make(chan int, len(p.tools))

	for i, tool := range p.tools {
		go func(idx int, t core.Tool) {
			result, err := t.Execute(ctx, args)
			results[idx] = ExecuteResult{
				ToolName: t.GetName(),
				Result:   result,
				Error:    err,
			}
			done <- idx
		}(i, tool)
	}

	// 等待所有执行完成
	for range p.tools {
		<-done
	}

	return results
}
