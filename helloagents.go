// Package helloagents 是一个专为学习和教学设计的多智能体框架
//
// 核心设计理念："除了核心的 Agent 类，一切皆为 Tools"
//
// 基本使用:
//
//	llm, _ := helloagents.NewLLM(nil)
//	agent := helloagents.NewSimpleAgent("assistant", llm)
//	response, _ := agent.Run(context.Background(), "Hello!")
//
// 更多示例请参考 examples 目录
package helloagents

import (
	"github.com/go-ai-agent/helloagents/pkg/agents"
	"github.com/go-ai-agent/helloagents/pkg/context"
	"github.com/go-ai-agent/helloagents/pkg/core"
	"github.com/go-ai-agent/helloagents/pkg/memory"
	"github.com/go-ai-agent/helloagents/pkg/protocols/a2a"
	"github.com/go-ai-agent/helloagents/pkg/protocols/mcp"
	"github.com/go-ai-agent/helloagents/pkg/rag"
	"github.com/go-ai-agent/helloagents/pkg/tools"
	"github.com/go-ai-agent/helloagents/pkg/tools/builtin"
)

// Version 框架版本
const Version = "0.1.0"

// ==================== Core ====================

// LLM 相关类型别名
type (
	// LLM 大语言模型接口
	LLM = core.LLM
	// LLMConfig LLM 配置
	LLMConfig = core.LLMConfig
	// Provider LLM 提供商
	Provider = core.Provider
)

// Provider 常量
const (
	ProviderOpenAI   = core.ProviderOpenAI
	ProviderDeepSeek = core.ProviderDeepSeek
	ProviderQwen     = core.ProviderQwen
	ProviderZhipu    = core.ProviderZhipu
	ProviderKimi     = core.ProviderKimi
	ProviderOllama   = core.ProviderOllama
	ProviderCustom   = core.ProviderCustom
)

// NewLLM 创建新的 LLM 实例
var NewLLM = core.NewLLM

// NewLLMWithModel 使用模型名称创建 LLM
var NewLLMWithModel = core.NewLLMWithModel

// NewLLMConfig 创建默认 LLM 配置
var NewLLMConfig = core.NewLLMConfig

// 消息相关类型别名
type (
	// Message 消息
	Message = core.Message
	// Role 消息角色
	Role = core.Role
	// ToolCall 工具调用
	ToolCall = core.ToolCall
)

// Role 常量
const (
	RoleSystem    = core.RoleSystem
	RoleUser      = core.RoleUser
	RoleAssistant = core.RoleAssistant
	RoleTool      = core.RoleTool
)

// 消息创建函数
var (
	NewMessage          = core.NewMessage
	NewSystemMessage    = core.NewSystemMessage
	NewUserMessage      = core.NewUserMessage
	NewAssistantMessage = core.NewAssistantMessage
	NewToolMessage      = core.NewToolMessage
)

// Agent 相关类型别名
type (
	// Agent Agent 接口
	Agent = core.Agent
	// AgentConfig Agent 配置
	AgentConfig = core.AgentConfig
	// AgentOption Agent 配置选项
	AgentOption = core.AgentOption
)

// NewAgentConfig 创建 Agent 配置
var NewAgentConfig = core.NewAgentConfig

// Agent 选项函数
var (
	WithTools         = core.WithTools
	WithSystemPrompt  = core.WithSystemPrompt
	WithMaxIterations = core.WithMaxIterations
	WithVerbose       = core.WithVerbose
	WithStreaming     = core.WithStreaming
)

// ==================== Agents ====================

// NewSimpleAgent 创建简单 Agent
var NewSimpleAgent = agents.NewSimpleAgent

// NewReActAgent 创建 ReAct Agent
var NewReActAgent = agents.NewReActAgent

// NewReflectionAgent 创建反思 Agent
var NewReflectionAgent = agents.NewReflectionAgent

// NewPlanAndSolveAgent 创建规划执行 Agent
var NewPlanAndSolveAgent = agents.NewPlanAndSolveAgent

// NewFunctionCallAgent 创建 Function Call Agent
var NewFunctionCallAgent = agents.NewFunctionCallAgent

// ==================== Tools ====================

// Tool 相关类型别名
type (
	// Tool 工具接口
	Tool = core.Tool
	// ToolParameters 工具参数
	ToolParameters = core.ToolParameters
	// ToolRegistry 工具注册中心
	ToolRegistry = tools.Registry
	// ToolChain 工具链
	ToolChain = tools.ToolChain
)

// 工具函数
var (
	NewToolBuilder   = core.NewToolBuilder
	FunctionTool     = core.FunctionTool
	NewToolRegistry  = tools.NewRegistry
	NewToolChain     = tools.NewToolChain
)

// 内置工具
var (
	NewCalculatorTool = builtin.NewCalculatorTool
	NewSearchTool     = builtin.NewSearchTool
)

// ==================== Memory ====================

// Memory 相关类型别名
type (
	// MemoryItem 记忆条目
	MemoryItem = memory.MemoryItem
	// MemoryType 记忆类型
	MemoryType = memory.MemoryType
	// MemoryManager 记忆管理器
	MemoryManager = memory.Manager
	// WorkingMemory 工作记忆
	WorkingMemory = memory.WorkingMemory
	// EpisodicMemory 情景记忆
	EpisodicMemory = memory.EpisodicMemory
	// SemanticMemory 语义记忆
	SemanticMemory = memory.SemanticMemory
)

// MemoryType 常量
const (
	MemoryTypeWorking    = memory.MemoryTypeWorking
	MemoryTypeEpisodic   = memory.MemoryTypeEpisodic
	MemoryTypeSemantic   = memory.MemoryTypeSemantic
	MemoryTypePerceptual = memory.MemoryTypePerceptual
)

// Memory 函数
var (
	NewMemoryItem      = memory.NewMemoryItem
	NewMemoryManager   = memory.NewManager
	NewWorkingMemory   = memory.NewWorkingMemory
	NewEpisodicMemory  = memory.NewEpisodicMemory
	NewSemanticMemory  = memory.NewSemanticMemory
)

// ==================== Context ====================

// Context 相关类型别名
type (
	// ContextBuilder 上下文构建器
	ContextBuilder = context.Builder
	// ContextConfig 上下文配置
	ContextConfig = context.Config
	// Document 文档
	Document = context.Document
	// Example 示例
	Example = context.Example
)

// Context 函数
var (
	NewContextBuilder    = context.NewBuilder
	DefaultContextConfig = context.DefaultConfig
)

// ==================== RAG ====================

// RAG 相关类型别名
type (
	// RAGDocument RAG 文档
	RAGDocument = rag.Document
	// RAGChunk 文档块
	RAGChunk = rag.Chunk
	// RAGPipeline RAG 流水线
	RAGPipeline = rag.Pipeline
	// DocumentStore 文档存储
	DocumentStore = rag.DocumentStore
)

// RAG 函数
var (
	NewRAGDocument    = rag.NewDocument
	NewRAGPipeline    = rag.NewPipeline
	NewInMemoryStore  = rag.NewInMemoryStore
	NewChunker        = rag.NewChunker
	NewSimpleEmbedder = rag.NewSimpleEmbedder
)

// ==================== Protocols ====================

// MCP 相关类型别名
type (
	// MCPClient MCP 客户端
	MCPClient = mcp.Client
)

// MCP 函数
var NewMCPClient = mcp.NewClient

// A2A 相关类型别名
type (
	// A2AAgent A2A Agent
	A2AAgent = a2a.A2AAgent
	// A2ANetwork Agent 网络
	A2ANetwork = a2a.Network
	// A2ATask 任务
	A2ATask = a2a.Task
	// A2AMessage 消息
	A2AMessage = a2a.Message
)

// A2A 函数
var (
	NewA2AAgent   = a2a.NewA2AAgent
	NewA2ANetwork = a2a.NewNetwork
	NewA2ATask    = a2a.NewTask
	NewA2AMessage = a2a.NewMessage
)
