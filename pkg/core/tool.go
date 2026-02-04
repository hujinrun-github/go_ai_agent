package core

import (
	"context"

	openai "github.com/sashabaranov/go-openai"
)

// Tool 定义工具接口
// 框架核心理念："除了核心的 Agent 类，一切皆为 Tools"
type Tool interface {
	// GetName 获取工具名称
	GetName() string
	// GetDescription 获取工具描述
	GetDescription() string
	// GetParameters 获取工具参数定义
	GetParameters() ToolParameters
	// Execute 执行工具
	Execute(ctx context.Context, args map[string]interface{}) (string, error)
	// ToOpenAIFunction 转换为 OpenAI Function 格式
	ToOpenAIFunction() *openai.FunctionDefinition
	// IsExpandable 是否可展开（用于动态工具）
	IsExpandable() bool
	// GetExpandedTools 获取展开后的工具列表
	GetExpandedTools() []Tool
}

// ToolParameters 工具参数定义
type ToolParameters struct {
	// Type 参数类型，通常为 "object"
	Type string `json:"type"`
	// Properties 参数属性定义
	Properties map[string]ParameterProperty `json:"properties"`
	// Required 必需参数列表
	Required []string `json:"required,omitempty"`
}

// ParameterProperty 参数属性
type ParameterProperty struct {
	// Type 属性类型
	Type string `json:"type"`
	// Description 属性描述
	Description string `json:"description"`
	// Enum 枚举值（可选）
	Enum []string `json:"enum,omitempty"`
	// Default 默认值（可选）
	Default interface{} `json:"default,omitempty"`
	// Items 数组元素类型（当 Type 为 array 时）
	Items *ParameterProperty `json:"items,omitempty"`
}

// BaseTool 提供 Tool 的基础实现
type BaseTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  ToolParameters `json:"parameters"`
	Expandable  bool           `json:"expandable"`
	// ExecuteFunc 执行函数
	ExecuteFunc func(ctx context.Context, args map[string]interface{}) (string, error)
}

// GetName 获取工具名称
func (t *BaseTool) GetName() string {
	return t.Name
}

// GetDescription 获取工具描述
func (t *BaseTool) GetDescription() string {
	return t.Description
}

// GetParameters 获取工具参数
func (t *BaseTool) GetParameters() ToolParameters {
	return t.Parameters
}

// Execute 执行工具
func (t *BaseTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	if t.ExecuteFunc == nil {
		return "", ErrToolExecutionFailed
	}
	return t.ExecuteFunc(ctx, args)
}

// IsExpandable 是否可展开
func (t *BaseTool) IsExpandable() bool {
	return t.Expandable
}

// GetExpandedTools 获取展开后的工具
func (t *BaseTool) GetExpandedTools() []Tool {
	return nil
}

// ToOpenAIFunction 转换为 OpenAI Function 格式
func (t *BaseTool) ToOpenAIFunction() *openai.FunctionDefinition {
	return &openai.FunctionDefinition{
		Name:        t.Name,
		Description: t.Description,
		Parameters:  t.buildJSONSchema(),
	}
}

// buildJSONSchema 构建 JSON Schema
func (t *BaseTool) buildJSONSchema() interface{} {
	schema := map[string]interface{}{
		"type":       t.Parameters.Type,
		"properties": make(map[string]interface{}),
	}

	if t.Parameters.Type == "" {
		schema["type"] = "object"
	}

	for name, prop := range t.Parameters.Properties {
		propSchema := map[string]interface{}{
			"type":        prop.Type,
			"description": prop.Description,
		}
		if len(prop.Enum) > 0 {
			propSchema["enum"] = prop.Enum
		}
		if prop.Default != nil {
			propSchema["default"] = prop.Default
		}
		if prop.Items != nil {
			propSchema["items"] = map[string]interface{}{
				"type": prop.Items.Type,
			}
		}
		schema["properties"].(map[string]interface{})[name] = propSchema
	}

	if len(t.Parameters.Required) > 0 {
		schema["required"] = t.Parameters.Required
	}

	return schema
}

// ToolBuilder 工具构建器
type ToolBuilder struct {
	tool *BaseTool
}

// NewToolBuilder 创建工具构建器
func NewToolBuilder(name string) *ToolBuilder {
	return &ToolBuilder{
		tool: &BaseTool{
			Name: name,
			Parameters: ToolParameters{
				Type:       "object",
				Properties: make(map[string]ParameterProperty),
				Required:   make([]string, 0),
			},
		},
	}
}

// WithDescription 设置描述
func (b *ToolBuilder) WithDescription(desc string) *ToolBuilder {
	b.tool.Description = desc
	return b
}

// WithParameter 添加参数
func (b *ToolBuilder) WithParameter(name, paramType, description string, required bool) *ToolBuilder {
	b.tool.Parameters.Properties[name] = ParameterProperty{
		Type:        paramType,
		Description: description,
	}
	if required {
		b.tool.Parameters.Required = append(b.tool.Parameters.Required, name)
	}
	return b
}

// WithEnumParameter 添加枚举参数
func (b *ToolBuilder) WithEnumParameter(name, description string, enum []string, required bool) *ToolBuilder {
	b.tool.Parameters.Properties[name] = ParameterProperty{
		Type:        "string",
		Description: description,
		Enum:        enum,
	}
	if required {
		b.tool.Parameters.Required = append(b.tool.Parameters.Required, name)
	}
	return b
}

// WithExecutor 设置执行函数
func (b *ToolBuilder) WithExecutor(fn func(ctx context.Context, args map[string]interface{}) (string, error)) *ToolBuilder {
	b.tool.ExecuteFunc = fn
	return b
}

// Build 构建工具
func (b *ToolBuilder) Build() Tool {
	return b.tool
}

// FunctionTool 使用函数签名创建工具的辅助函数
func FunctionTool(name, description string, fn func(ctx context.Context, args map[string]interface{}) (string, error)) Tool {
	return &BaseTool{
		Name:        name,
		Description: description,
		Parameters: ToolParameters{
			Type:       "object",
			Properties: make(map[string]ParameterProperty),
		},
		ExecuteFunc: fn,
	}
}
