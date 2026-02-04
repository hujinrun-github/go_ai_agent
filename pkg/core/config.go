package core

import (
	"os"
	"strings"
	"time"
)

// Provider 定义 LLM 提供商类型
type Provider string

const (
	// ProviderOpenAI OpenAI 提供商
	ProviderOpenAI Provider = "openai"
	// ProviderDeepSeek DeepSeek 提供商
	ProviderDeepSeek Provider = "deepseek"
	// ProviderQwen 通义千问提供商
	ProviderQwen Provider = "qwen"
	// ProviderZhipu 智谱AI提供商
	ProviderZhipu Provider = "zhipu"
	// ProviderKimi Kimi 提供商
	ProviderKimi Provider = "kimi"
	// ProviderOllama Ollama 本地模型
	ProviderOllama Provider = "ollama"
	// ProviderCustom 自定义提供商
	ProviderCustom Provider = "custom"
)

// LLMConfig LLM 配置
type LLMConfig struct {
	// Provider LLM 提供商
	Provider Provider `json:"provider" yaml:"provider"`
	// Model 模型名称
	Model string `json:"model" yaml:"model"`
	// APIKey API 密钥
	APIKey string `json:"api_key" yaml:"api_key"`
	// BaseURL API 基础 URL
	BaseURL string `json:"base_url" yaml:"base_url"`
	// Temperature 温度参数
	Temperature float32 `json:"temperature" yaml:"temperature"`
	// MaxTokens 最大 token 数
	MaxTokens int `json:"max_tokens" yaml:"max_tokens"`
	// TopP Top P 参数
	TopP float32 `json:"top_p" yaml:"top_p"`
	// Timeout 请求超时时间
	Timeout time.Duration `json:"timeout" yaml:"timeout"`
	// RetryCount 重试次数
	RetryCount int `json:"retry_count" yaml:"retry_count"`
	// RetryDelay 重试延迟
	RetryDelay time.Duration `json:"retry_delay" yaml:"retry_delay"`
}

// NewLLMConfig 创建默认 LLM 配置
func NewLLMConfig() *LLMConfig {
	return &LLMConfig{
		Provider:    ProviderOpenAI,
		Model:       "gpt-4",
		Temperature: 0.7,
		MaxTokens:   4096,
		TopP:        1.0,
		Timeout:     60 * time.Second,
		RetryCount:  3,
		RetryDelay:  1 * time.Second,
	}
}

// WithProvider 设置提供商
func (c *LLMConfig) WithProvider(provider Provider) *LLMConfig {
	c.Provider = provider
	return c
}

// WithModel 设置模型
func (c *LLMConfig) WithModel(model string) *LLMConfig {
	c.Model = model
	return c
}

// WithAPIKey 设置 API Key
func (c *LLMConfig) WithAPIKey(key string) *LLMConfig {
	c.APIKey = key
	return c
}

// WithBaseURL 设置基础 URL
func (c *LLMConfig) WithBaseURL(url string) *LLMConfig {
	c.BaseURL = url
	return c
}

// WithTemperature 设置温度
func (c *LLMConfig) WithTemperature(temp float32) *LLMConfig {
	c.Temperature = temp
	return c
}

// WithMaxTokens 设置最大 token 数
func (c *LLMConfig) WithMaxTokens(tokens int) *LLMConfig {
	c.MaxTokens = tokens
	return c
}

// AgentConfig Agent 配置
type AgentConfig struct {
	// Name Agent 名称
	Name string `json:"name" yaml:"name"`
	// SystemPrompt 系统提示词
	SystemPrompt string `json:"system_prompt" yaml:"system_prompt"`
	// MaxIterations 最大迭代次数（用于 ReAct 等）
	MaxIterations int `json:"max_iterations" yaml:"max_iterations"`
	// MaxHistoryLength 最大历史长度
	MaxHistoryLength int `json:"max_history_length" yaml:"max_history_length"`
	// EnableMemory 是否启用记忆
	EnableMemory bool `json:"enable_memory" yaml:"enable_memory"`
	// EnableStreaming 是否启用流式输出
	EnableStreaming bool `json:"enable_streaming" yaml:"enable_streaming"`
	// Verbose 是否启用详细日志
	Verbose bool `json:"verbose" yaml:"verbose"`
	// LLM LLM 配置
	LLM *LLMConfig `json:"llm" yaml:"llm"`
}

// NewAgentConfig 创建默认 Agent 配置
func NewAgentConfig(name string) *AgentConfig {
	return &AgentConfig{
		Name:             name,
		MaxIterations:    10,
		MaxHistoryLength: 100,
		EnableMemory:     false,
		EnableStreaming:  false,
		Verbose:          false,
		LLM:              NewLLMConfig(),
	}
}

// WithSystemPrompt 设置系统提示词
func (c *AgentConfig) WithSystemPrompt(prompt string) *AgentConfig {
	c.SystemPrompt = prompt
	return c
}

// WithLLMConfig 设置 LLM 配置
func (c *AgentConfig) WithLLMConfig(llm *LLMConfig) *AgentConfig {
	c.LLM = llm
	return c
}

// WithMaxIterations 设置最大迭代次数
func (c *AgentConfig) WithMaxIterations(n int) *AgentConfig {
	c.MaxIterations = n
	return c
}

// WithMemory 启用记忆
func (c *AgentConfig) WithMemory(enable bool) *AgentConfig {
	c.EnableMemory = enable
	return c
}

// WithStreaming 启用流式输出
func (c *AgentConfig) WithStreaming(enable bool) *AgentConfig {
	c.EnableStreaming = enable
	return c
}

// WithVerbose 启用详细日志
func (c *AgentConfig) WithVerbose(enable bool) *AgentConfig {
	c.Verbose = enable
	return c
}

// MemoryConfig 记忆配置
type MemoryConfig struct {
	// WorkingMemorySize 工作记忆容量
	WorkingMemorySize int `json:"working_memory_size" yaml:"working_memory_size"`
	// EpisodicMemoryEnabled 是否启用情景记忆
	EpisodicMemoryEnabled bool `json:"episodic_memory_enabled" yaml:"episodic_memory_enabled"`
	// SemanticMemoryEnabled 是否启用语义记忆
	SemanticMemoryEnabled bool `json:"semantic_memory_enabled" yaml:"semantic_memory_enabled"`
	// StorageBackend 存储后端类型
	StorageBackend string `json:"storage_backend" yaml:"storage_backend"`
	// StorageConfig 存储配置
	StorageConfig map[string]interface{} `json:"storage_config" yaml:"storage_config"`
}

// NewMemoryConfig 创建默认记忆配置
func NewMemoryConfig() *MemoryConfig {
	return &MemoryConfig{
		WorkingMemorySize:     10,
		EpisodicMemoryEnabled: false,
		SemanticMemoryEnabled: false,
		StorageBackend:        "memory",
		StorageConfig:         make(map[string]interface{}),
	}
}

// DetectProvider 根据模型名称或环境变量自动检测提供商
func DetectProvider(model string) Provider {
	// 检查环境变量
	if baseURL := os.Getenv("OPENAI_BASE_URL"); baseURL != "" {
		if strings.Contains(baseURL, "deepseek") {
			return ProviderDeepSeek
		}
		if strings.Contains(baseURL, "dashscope") {
			return ProviderQwen
		}
		if strings.Contains(baseURL, "zhipu") {
			return ProviderZhipu
		}
		if strings.Contains(baseURL, "moonshot") {
			return ProviderKimi
		}
	}

	// 根据模型名称检测
	model = strings.ToLower(model)
	switch {
	case strings.HasPrefix(model, "gpt"):
		return ProviderOpenAI
	case strings.HasPrefix(model, "deepseek"):
		return ProviderDeepSeek
	case strings.HasPrefix(model, "qwen"):
		return ProviderQwen
	case strings.HasPrefix(model, "glm"):
		return ProviderZhipu
	case strings.HasPrefix(model, "moonshot"):
		return ProviderKimi
	default:
		return ProviderOpenAI
	}
}

// GetProviderBaseURL 获取提供商的默认 BaseURL
func GetProviderBaseURL(provider Provider) string {
	switch provider {
	case ProviderOpenAI:
		return "https://api.openai.com/v1"
	case ProviderDeepSeek:
		return "https://api.deepseek.com/v1"
	case ProviderQwen:
		return "https://dashscope.aliyuncs.com/compatible-mode/v1"
	case ProviderZhipu:
		return "https://open.bigmodel.cn/api/paas/v4"
	case ProviderKimi:
		return "https://api.moonshot.cn/v1"
	case ProviderOllama:
		return "http://localhost:11434/v1"
	default:
		return ""
	}
}
