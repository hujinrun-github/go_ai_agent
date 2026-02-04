// Package core 提供 HelloAgents 框架的核心组件
package core

import (
	"errors"
	"fmt"
)

// 框架定义的标准错误
var (
	// ErrLLMNotConfigured LLM 未配置错误
	ErrLLMNotConfigured = errors.New("llm not configured")
	// ErrToolNotFound 工具未找到错误
	ErrToolNotFound = errors.New("tool not found")
	// ErrToolExecutionFailed 工具执行失败错误
	ErrToolExecutionFailed = errors.New("tool execution failed")
	// ErrInvalidMessage 无效消息错误
	ErrInvalidMessage = errors.New("invalid message")
	// ErrContextTooLong 上下文过长错误
	ErrContextTooLong = errors.New("context too long")
	// ErrMaxIterationsReached 达到最大迭代次数错误
	ErrMaxIterationsReached = errors.New("max iterations reached")
	// ErrAgentNotReady Agent 未就绪错误
	ErrAgentNotReady = errors.New("agent not ready")
	// ErrMemoryFull 记忆已满错误
	ErrMemoryFull = errors.New("memory full")
	// ErrProviderNotSupported 不支持的提供商错误
	ErrProviderNotSupported = errors.New("provider not supported")
)

// AgentError 表示 Agent 运行时的错误
type AgentError struct {
	AgentName string
	Operation string
	Err       error
}

func (e *AgentError) Error() string {
	return fmt.Sprintf("agent [%s] %s failed: %v", e.AgentName, e.Operation, e.Err)
}

func (e *AgentError) Unwrap() error {
	return e.Err
}

// NewAgentError 创建新的 Agent 错误
func NewAgentError(agentName, operation string, err error) *AgentError {
	return &AgentError{
		AgentName: agentName,
		Operation: operation,
		Err:       err,
	}
}

// ToolError 表示工具执行时的错误
type ToolError struct {
	ToolName string
	Err      error
}

func (e *ToolError) Error() string {
	return fmt.Sprintf("tool [%s] execution failed: %v", e.ToolName, e.Err)
}

func (e *ToolError) Unwrap() error {
	return e.Err
}

// NewToolError 创建新的工具错误
func NewToolError(toolName string, err error) *ToolError {
	return &ToolError{
		ToolName: toolName,
		Err:      err,
	}
}

// LLMError 表示 LLM 调用时的错误
type LLMError struct {
	Provider string
	Model    string
	Err      error
}

func (e *LLMError) Error() string {
	return fmt.Sprintf("llm [%s/%s] call failed: %v", e.Provider, e.Model, e.Err)
}

func (e *LLMError) Unwrap() error {
	return e.Err
}

// NewLLMError 创建新的 LLM 错误
func NewLLMError(provider, model string, err error) *LLMError {
	return &LLMError{
		Provider: provider,
		Model:    model,
		Err:      err,
	}
}
