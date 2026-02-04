package core

import (
	"context"
	"sync"
)

// Agent 定义 Agent 接口
// 这是框架的核心抽象，所有具体 Agent 实现都需要实现此接口
type Agent interface {
	// Run 运行 Agent 处理用户输入
	Run(ctx context.Context, input string) (string, error)
	// RunWithHistory 使用自定义历史记录运行
	RunWithHistory(ctx context.Context, input string, history []*Message) (string, error)
	// Stream 流式运行 Agent
	Stream(ctx context.Context, input string) (<-chan string, <-chan error)

	// GetName 获取 Agent 名称
	GetName() string
	// GetConfig 获取 Agent 配置
	GetConfig() *AgentConfig
	// GetHistory 获取对话历史
	GetHistory() []*Message
	// AddMessage 添加消息到历史
	AddMessage(msg *Message)
	// ClearHistory 清空对话历史
	ClearHistory()

	// GetTools 获取工具列表
	GetTools() []Tool
	// AddTool 添加工具
	AddTool(tool Tool)
	// RemoveTool 移除工具
	RemoveTool(name string) bool
}

// BaseAgent 提供 Agent 的基础实现
// 具体的 Agent 类型（如 SimpleAgent、ReActAgent）应该嵌入此结构体
type BaseAgent struct {
	// config Agent 配置
	config *AgentConfig
	// llm LLM 实例
	llm LLM
	// tools 工具列表
	tools []Tool
	// toolMap 工具名称到工具的映射
	toolMap map[string]Tool
	// history 对话历史
	history []*Message
	// mutex 保护并发访问
	mutex sync.RWMutex
}

// NewBaseAgent 创建基础 Agent
func NewBaseAgent(config *AgentConfig, llm LLM) *BaseAgent {
	if config == nil {
		config = NewAgentConfig("default")
	}

	return &BaseAgent{
		config:  config,
		llm:     llm,
		tools:   make([]Tool, 0),
		toolMap: make(map[string]Tool),
		history: make([]*Message, 0),
	}
}

// GetName 获取 Agent 名称
func (a *BaseAgent) GetName() string {
	return a.config.Name
}

// GetConfig 获取 Agent 配置
func (a *BaseAgent) GetConfig() *AgentConfig {
	return a.config
}

// GetLLM 获取 LLM 实例
func (a *BaseAgent) GetLLM() LLM {
	return a.llm
}

// GetHistory 获取对话历史
func (a *BaseAgent) GetHistory() []*Message {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	// 返回历史的副本
	result := make([]*Message, len(a.history))
	copy(result, a.history)
	return result
}

// AddMessage 添加消息到历史
func (a *BaseAgent) AddMessage(msg *Message) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.history = append(a.history, msg)

	// 检查是否超过最大历史长度
	if a.config.MaxHistoryLength > 0 && len(a.history) > a.config.MaxHistoryLength {
		// 保留最新的消息
		a.history = a.history[len(a.history)-a.config.MaxHistoryLength:]
	}
}

// ClearHistory 清空对话历史
func (a *BaseAgent) ClearHistory() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.history = make([]*Message, 0)
}

// GetTools 获取工具列表
func (a *BaseAgent) GetTools() []Tool {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	result := make([]Tool, len(a.tools))
	copy(result, a.tools)
	return result
}

// AddTool 添加工具
func (a *BaseAgent) AddTool(tool Tool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	// 检查是否已存在
	if _, exists := a.toolMap[tool.GetName()]; exists {
		// 替换现有工具
		for i, t := range a.tools {
			if t.GetName() == tool.GetName() {
				a.tools[i] = tool
				break
			}
		}
	} else {
		a.tools = append(a.tools, tool)
	}
	a.toolMap[tool.GetName()] = tool
}

// RemoveTool 移除工具
func (a *BaseAgent) RemoveTool(name string) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if _, exists := a.toolMap[name]; !exists {
		return false
	}

	delete(a.toolMap, name)
	for i, t := range a.tools {
		if t.GetName() == name {
			a.tools = append(a.tools[:i], a.tools[i+1:]...)
			break
		}
	}
	return true
}

// GetTool 根据名称获取工具
func (a *BaseAgent) GetTool(name string) (Tool, bool) {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	tool, exists := a.toolMap[name]
	return tool, exists
}

// HasTools 检查是否有工具
func (a *BaseAgent) HasTools() bool {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return len(a.tools) > 0
}

// BuildMessages 构建消息列表（包含系统提示和历史）
func (a *BaseAgent) BuildMessages(input string) []*Message {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	messages := make([]*Message, 0, len(a.history)+2)

	// 添加系统提示
	if a.config.SystemPrompt != "" {
		messages = append(messages, NewSystemMessage(a.config.SystemPrompt))
	}

	// 添加历史消息
	messages = append(messages, a.history...)

	// 添加用户输入
	messages = append(messages, NewUserMessage(input))

	return messages
}

// ExecuteTool 执行工具
func (a *BaseAgent) ExecuteTool(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	tool, exists := a.GetTool(name)
	if !exists {
		return "", NewToolError(name, ErrToolNotFound)
	}

	result, err := tool.Execute(ctx, args)
	if err != nil {
		return "", NewToolError(name, err)
	}

	return result, nil
}

// AgentOption 定义 Agent 配置选项函数
type AgentOption func(*BaseAgent)

// WithTools 设置工具列表
func WithTools(tools ...Tool) AgentOption {
	return func(a *BaseAgent) {
		for _, tool := range tools {
			a.AddTool(tool)
		}
	}
}

// WithSystemPrompt 设置系统提示
func WithSystemPrompt(prompt string) AgentOption {
	return func(a *BaseAgent) {
		a.config.SystemPrompt = prompt
	}
}

// WithMaxIterations 设置最大迭代次数
func WithMaxIterations(n int) AgentOption {
	return func(a *BaseAgent) {
		a.config.MaxIterations = n
	}
}

// WithVerbose 设置详细日志
func WithVerbose(verbose bool) AgentOption {
	return func(a *BaseAgent) {
		a.config.Verbose = verbose
	}
}

// WithStreaming 设置流式输出
func WithStreaming(streaming bool) AgentOption {
	return func(a *BaseAgent) {
		a.config.EnableStreaming = streaming
	}
}
