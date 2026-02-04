package core

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Role 定义消息角色类型
type Role string

const (
	// RoleSystem 系统角色
	RoleSystem Role = "system"
	// RoleUser 用户角色
	RoleUser Role = "user"
	// RoleAssistant 助手角色
	RoleAssistant Role = "assistant"
	// RoleTool 工具角色
	RoleTool Role = "tool"
)

// Message 表示对话中的一条消息
type Message struct {
	// ID 消息唯一标识
	ID string `json:"id"`
	// Role 消息角色
	Role Role `json:"role"`
	// Content 消息内容
	Content string `json:"content"`
	// Name 消息发送者名称（可选）
	Name string `json:"name,omitempty"`
	// ToolCalls 工具调用列表（仅 assistant 角色）
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	// ToolCallID 工具调用 ID（仅 tool 角色）
	ToolCallID string `json:"tool_call_id,omitempty"`
	// Metadata 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
}

// ToolCall 表示一次工具调用
type ToolCall struct {
	// ID 工具调用的唯一标识
	ID string `json:"id"`
	// Type 调用类型，通常为 "function"
	Type string `json:"type"`
	// Function 函数调用详情
	Function FunctionCall `json:"function"`
}

// FunctionCall 表示函数调用详情
type FunctionCall struct {
	// Name 函数名称
	Name string `json:"name"`
	// Arguments 函数参数（JSON 字符串）
	Arguments string `json:"arguments"`
}

// NewMessage 创建新消息
func NewMessage(role Role, content string) *Message {
	return &Message{
		ID:        uuid.New().String(),
		Role:      role,
		Content:   content,
		CreatedAt: time.Now(),
		Metadata:  make(map[string]interface{}),
	}
}

// NewSystemMessage 创建系统消息
func NewSystemMessage(content string) *Message {
	return NewMessage(RoleSystem, content)
}

// NewUserMessage 创建用户消息
func NewUserMessage(content string) *Message {
	return NewMessage(RoleUser, content)
}

// NewAssistantMessage 创建助手消息
func NewAssistantMessage(content string) *Message {
	return NewMessage(RoleAssistant, content)
}

// NewToolMessage 创建工具消息
func NewToolMessage(toolCallID, content string) *Message {
	msg := NewMessage(RoleTool, content)
	msg.ToolCallID = toolCallID
	return msg
}

// WithToolCalls 添加工具调用
func (m *Message) WithToolCalls(calls []ToolCall) *Message {
	m.ToolCalls = calls
	return m
}

// WithMetadata 添加元数据
func (m *Message) WithMetadata(key string, value interface{}) *Message {
	if m.Metadata == nil {
		m.Metadata = make(map[string]interface{})
	}
	m.Metadata[key] = value
	return m
}

// HasToolCalls 检查是否有工具调用
func (m *Message) HasToolCalls() bool {
	return len(m.ToolCalls) > 0
}

// ToJSON 将消息转换为 JSON
func (m *Message) ToJSON() (string, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// MessageFromJSON 从 JSON 创建消息
func MessageFromJSON(data string) (*Message, error) {
	var msg Message
	if err := json.Unmarshal([]byte(data), &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// Conversation 表示一段对话
type Conversation struct {
	// ID 对话唯一标识
	ID string `json:"id"`
	// Messages 消息列表
	Messages []*Message `json:"messages"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 更新时间
	UpdatedAt time.Time `json:"updated_at"`
}

// NewConversation 创建新对话
func NewConversation() *Conversation {
	now := time.Now()
	return &Conversation{
		ID:        uuid.New().String(),
		Messages:  make([]*Message, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// AddMessage 添加消息
func (c *Conversation) AddMessage(msg *Message) {
	c.Messages = append(c.Messages, msg)
	c.UpdatedAt = time.Now()
}

// GetLastMessage 获取最后一条消息
func (c *Conversation) GetLastMessage() *Message {
	if len(c.Messages) == 0 {
		return nil
	}
	return c.Messages[len(c.Messages)-1]
}

// GetMessagesByRole 获取指定角色的消息
func (c *Conversation) GetMessagesByRole(role Role) []*Message {
	var result []*Message
	for _, msg := range c.Messages {
		if msg.Role == role {
			result = append(result, msg)
		}
	}
	return result
}

// Clear 清空对话
func (c *Conversation) Clear() {
	c.Messages = make([]*Message, 0)
	c.UpdatedAt = time.Now()
}

// Length 返回消息数量
func (c *Conversation) Length() int {
	return len(c.Messages)
}
