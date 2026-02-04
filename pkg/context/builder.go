// Package context 提供上下文工程相关组件
package context

import (
	"fmt"
	"strings"

	"github.com/go-ai-agent/helloagents/pkg/core"
	"github.com/go-ai-agent/helloagents/pkg/memory"
)

// Builder 上下文构建器
// 用于构建 Agent 的输入上下文
type Builder struct {
	config *Config
	// 组件
	systemPrompt    string
	userPrompt      string
	memories        []*memory.MemoryItem
	documents       []Document
	examples        []Example
	toolDescriptions []string
	customSections  map[string]string
}

// Config 上下文配置
type Config struct {
	// MaxTokens 最大 token 数
	MaxTokens int `json:"max_tokens"`
	// MaxMemories 最大记忆数量
	MaxMemories int `json:"max_memories"`
	// MaxDocuments 最大文档数量
	MaxDocuments int `json:"max_documents"`
	// MaxExamples 最大示例数量
	MaxExamples int `json:"max_examples"`
	// IncludeSystemPrompt 是否包含系统提示
	IncludeSystemPrompt bool `json:"include_system_prompt"`
	// IncludeMemories 是否包含记忆
	IncludeMemories bool `json:"include_memories"`
	// IncludeDocuments 是否包含文档
	IncludeDocuments bool `json:"include_documents"`
	// IncludeExamples 是否包含示例
	IncludeExamples bool `json:"include_examples"`
	// IncludeTools 是否包含工具描述
	IncludeTools bool `json:"include_tools"`
	// SectionSeparator 段落分隔符
	SectionSeparator string `json:"section_separator"`
}

// Document 文档
type Document struct {
	// Title 标题
	Title string `json:"title"`
	// Content 内容
	Content string `json:"content"`
	// Source 来源
	Source string `json:"source,omitempty"`
	// Relevance 相关性评分
	Relevance float64 `json:"relevance,omitempty"`
}

// Example 示例
type Example struct {
	// Input 输入
	Input string `json:"input"`
	// Output 输出
	Output string `json:"output"`
	// Explanation 解释
	Explanation string `json:"explanation,omitempty"`
}

// DefaultConfig 默认配置
func DefaultConfig() *Config {
	return &Config{
		MaxTokens:           4096,
		MaxMemories:         5,
		MaxDocuments:        3,
		MaxExamples:         3,
		IncludeSystemPrompt: true,
		IncludeMemories:     true,
		IncludeDocuments:    true,
		IncludeExamples:     true,
		IncludeTools:        true,
		SectionSeparator:    "\n\n---\n\n",
	}
}

// NewBuilder 创建上下文构建器
func NewBuilder(config *Config) *Builder {
	if config == nil {
		config = DefaultConfig()
	}
	return &Builder{
		config:         config,
		customSections: make(map[string]string),
	}
}

// WithSystemPrompt 设置系统提示
func (b *Builder) WithSystemPrompt(prompt string) *Builder {
	b.systemPrompt = prompt
	return b
}

// WithUserPrompt 设置用户提示
func (b *Builder) WithUserPrompt(prompt string) *Builder {
	b.userPrompt = prompt
	return b
}

// WithMemories 添加记忆
func (b *Builder) WithMemories(memories ...*memory.MemoryItem) *Builder {
	b.memories = append(b.memories, memories...)
	return b
}

// WithDocuments 添加文档
func (b *Builder) WithDocuments(docs ...Document) *Builder {
	b.documents = append(b.documents, docs...)
	return b
}

// WithExamples 添加示例
func (b *Builder) WithExamples(examples ...Example) *Builder {
	b.examples = append(b.examples, examples...)
	return b
}

// WithTools 添加工具描述
func (b *Builder) WithTools(tools ...core.Tool) *Builder {
	for _, tool := range tools {
		desc := fmt.Sprintf("- %s: %s", tool.GetName(), tool.GetDescription())
		b.toolDescriptions = append(b.toolDescriptions, desc)
	}
	return b
}

// WithCustomSection 添加自定义段落
func (b *Builder) WithCustomSection(name, content string) *Builder {
	b.customSections[name] = content
	return b
}

// Build 构建上下文消息
func (b *Builder) Build() []*core.Message {
	var messages []*core.Message

	// 构建系统消息
	if b.config.IncludeSystemPrompt && b.systemPrompt != "" {
		systemContent := b.buildSystemContent()
		messages = append(messages, core.NewSystemMessage(systemContent))
	}

	// 添加用户消息
	if b.userPrompt != "" {
		messages = append(messages, core.NewUserMessage(b.userPrompt))
	}

	return messages
}

// BuildSystemContent 构建系统消息内容
func (b *Builder) buildSystemContent() string {
	var sections []string

	// 系统提示
	if b.systemPrompt != "" {
		sections = append(sections, b.systemPrompt)
	}

	// 工具描述
	if b.config.IncludeTools && len(b.toolDescriptions) > 0 {
		toolSection := "## Available Tools\n" + strings.Join(b.toolDescriptions, "\n")
		sections = append(sections, toolSection)
	}

	// 记忆
	if b.config.IncludeMemories && len(b.memories) > 0 {
		memorySection := b.buildMemorySection()
		if memorySection != "" {
			sections = append(sections, memorySection)
		}
	}

	// 文档
	if b.config.IncludeDocuments && len(b.documents) > 0 {
		docSection := b.buildDocumentSection()
		if docSection != "" {
			sections = append(sections, docSection)
		}
	}

	// 示例
	if b.config.IncludeExamples && len(b.examples) > 0 {
		exampleSection := b.buildExampleSection()
		if exampleSection != "" {
			sections = append(sections, exampleSection)
		}
	}

	// 自定义段落
	for name, content := range b.customSections {
		sections = append(sections, fmt.Sprintf("## %s\n%s", name, content))
	}

	return strings.Join(sections, b.config.SectionSeparator)
}

// buildMemorySection 构建记忆段落
func (b *Builder) buildMemorySection() string {
	if len(b.memories) == 0 {
		return ""
	}

	// 限制数量
	memories := b.memories
	if b.config.MaxMemories > 0 && len(memories) > b.config.MaxMemories {
		memories = memories[:b.config.MaxMemories]
	}

	var lines []string
	lines = append(lines, "## Relevant Memories")

	for _, mem := range memories {
		lines = append(lines, fmt.Sprintf("- %s", mem.Content))
	}

	return strings.Join(lines, "\n")
}

// buildDocumentSection 构建文档段落
func (b *Builder) buildDocumentSection() string {
	if len(b.documents) == 0 {
		return ""
	}

	// 限制数量
	docs := b.documents
	if b.config.MaxDocuments > 0 && len(docs) > b.config.MaxDocuments {
		docs = docs[:b.config.MaxDocuments]
	}

	var lines []string
	lines = append(lines, "## Reference Documents")

	for i, doc := range docs {
		lines = append(lines, fmt.Sprintf("### Document %d: %s", i+1, doc.Title))
		lines = append(lines, doc.Content)
		if doc.Source != "" {
			lines = append(lines, fmt.Sprintf("Source: %s", doc.Source))
		}
	}

	return strings.Join(lines, "\n")
}

// buildExampleSection 构建示例段落
func (b *Builder) buildExampleSection() string {
	if len(b.examples) == 0 {
		return ""
	}

	// 限制数量
	examples := b.examples
	if b.config.MaxExamples > 0 && len(examples) > b.config.MaxExamples {
		examples = examples[:b.config.MaxExamples]
	}

	var lines []string
	lines = append(lines, "## Examples")

	for i, ex := range examples {
		lines = append(lines, fmt.Sprintf("### Example %d", i+1))
		lines = append(lines, fmt.Sprintf("Input: %s", ex.Input))
		lines = append(lines, fmt.Sprintf("Output: %s", ex.Output))
		if ex.Explanation != "" {
			lines = append(lines, fmt.Sprintf("Explanation: %s", ex.Explanation))
		}
	}

	return strings.Join(lines, "\n")
}

// BuildString 构建为单个字符串
func (b *Builder) BuildString() string {
	messages := b.Build()
	var parts []string
	for _, msg := range messages {
		parts = append(parts, msg.Content)
	}
	return strings.Join(parts, b.config.SectionSeparator)
}

// Packet 上下文数据包
type Packet struct {
	// SystemPrompt 系统提示
	SystemPrompt string `json:"system_prompt"`
	// UserInput 用户输入
	UserInput string `json:"user_input"`
	// Memories 记忆列表
	Memories []*memory.MemoryItem `json:"memories,omitempty"`
	// Documents 文档列表
	Documents []Document `json:"documents,omitempty"`
	// Examples 示例列表
	Examples []Example `json:"examples,omitempty"`
	// Tools 工具列表
	Tools []core.Tool `json:"tools,omitempty"`
	// CustomData 自定义数据
	CustomData map[string]interface{} `json:"custom_data,omitempty"`
}

// ToBuilder 将数据包转换为构建器
func (p *Packet) ToBuilder(config *Config) *Builder {
	builder := NewBuilder(config)
	builder.WithSystemPrompt(p.SystemPrompt)
	builder.WithUserPrompt(p.UserInput)
	builder.WithMemories(p.Memories...)
	builder.WithDocuments(p.Documents...)
	builder.WithExamples(p.Examples...)
	builder.WithTools(p.Tools...)
	return builder
}
