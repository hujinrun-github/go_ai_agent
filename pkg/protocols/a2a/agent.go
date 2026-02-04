// Package a2a 提供 A2A (Agent-to-Agent) 协议实现
package a2a

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/go-ai-agent/helloagents/pkg/core"
)

// A2AAgent 支持 A2A 协议的 Agent
type A2AAgent struct {
	core.Agent
	// id Agent 唯一标识
	id string
	// name Agent 名称
	name string
	// description Agent 描述
	description string
	// capabilities Agent 能力
	capabilities []string
	// metadata 元数据
	metadata map[string]interface{}
}

// NewA2AAgent 创建 A2A Agent
func NewA2AAgent(agent core.Agent, description string, capabilities []string) *A2AAgent {
	return &A2AAgent{
		Agent:        agent,
		id:           uuid.New().String(),
		name:         agent.GetName(),
		description:  description,
		capabilities: capabilities,
		metadata:     make(map[string]interface{}),
	}
}

// GetID 获取 Agent ID
func (a *A2AAgent) GetID() string {
	return a.id
}

// GetDescription 获取描述
func (a *A2AAgent) GetDescription() string {
	return a.description
}

// GetCapabilities 获取能力列表
func (a *A2AAgent) GetCapabilities() []string {
	return a.capabilities
}

// HasCapability 检查是否具有指定能力
func (a *A2AAgent) HasCapability(capability string) bool {
	for _, cap := range a.capabilities {
		if cap == capability {
			return true
		}
	}
	return false
}

// GetMetadata 获取元数据
func (a *A2AAgent) GetMetadata() map[string]interface{} {
	return a.metadata
}

// SetMetadata 设置元数据
func (a *A2AAgent) SetMetadata(key string, value interface{}) {
	a.metadata[key] = value
}

// ToAgentCard 生成 Agent 卡片
func (a *A2AAgent) ToAgentCard() *AgentCard {
	return &AgentCard{
		ID:           a.id,
		Name:         a.name,
		Description:  a.description,
		Capabilities: a.capabilities,
		Metadata:     a.metadata,
	}
}

// AgentCard Agent 卡片（用于服务发现）
type AgentCard struct {
	// ID Agent 唯一标识
	ID string `json:"id"`
	// Name Agent 名称
	Name string `json:"name"`
	// Description 描述
	Description string `json:"description"`
	// Capabilities 能力列表
	Capabilities []string `json:"capabilities"`
	// Endpoint 服务端点
	Endpoint string `json:"endpoint,omitempty"`
	// Metadata 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Task A2A 任务
type Task struct {
	// ID 任务唯一标识
	ID string `json:"id"`
	// Type 任务类型
	Type string `json:"type"`
	// Input 任务输入
	Input string `json:"input"`
	// Status 任务状态
	Status TaskStatus `json:"status"`
	// Result 任务结果
	Result string `json:"result,omitempty"`
	// Error 错误信息
	Error string `json:"error,omitempty"`
	// RequesterID 请求者 ID
	RequesterID string `json:"requester_id"`
	// ExecutorID 执行者 ID
	ExecutorID string `json:"executor_id,omitempty"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
	// CompletedAt 完成时间
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// Metadata 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// NewTask 创建新任务
func NewTask(taskType, input, requesterID string) *Task {
	return &Task{
		ID:          uuid.New().String(),
		Type:        taskType,
		Input:       input,
		Status:      TaskStatusPending,
		RequesterID: requesterID,
		CreatedAt:   time.Now(),
		Metadata:    make(map[string]interface{}),
	}
}

// Complete 完成任务
func (t *Task) Complete(result string) {
	t.Status = TaskStatusCompleted
	t.Result = result
	now := time.Now()
	t.CompletedAt = &now
}

// Fail 任务失败
func (t *Task) Fail(err string) {
	t.Status = TaskStatusFailed
	t.Error = err
	now := time.Now()
	t.CompletedAt = &now
}

// Message A2A 消息
type Message struct {
	// ID 消息唯一标识
	ID string `json:"id"`
	// Type 消息类型
	Type MessageType `json:"type"`
	// From 发送者 ID
	From string `json:"from"`
	// To 接收者 ID
	To string `json:"to"`
	// TaskID 关联的任务 ID
	TaskID string `json:"task_id,omitempty"`
	// Content 消息内容
	Content string `json:"content"`
	// Timestamp 时间戳
	Timestamp time.Time `json:"timestamp"`
}

// MessageType 消息类型
type MessageType string

const (
	MessageTypeRequest  MessageType = "request"
	MessageTypeResponse MessageType = "response"
	MessageTypeNotify   MessageType = "notify"
	MessageTypeError    MessageType = "error"
)

// NewMessage 创建新消息
func NewMessage(msgType MessageType, from, to, content string) *Message {
	return &Message{
		ID:        uuid.New().String(),
		Type:      msgType,
		From:      from,
		To:        to,
		Content:   content,
		Timestamp: time.Now(),
	}
}

// ToJSON 转换为 JSON
func (m *Message) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// MessageFromJSON 从 JSON 解析消息
func MessageFromJSON(data []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// ProcessTask 处理任务
func (a *A2AAgent) ProcessTask(ctx context.Context, task *Task) error {
	task.Status = TaskStatusRunning
	task.ExecutorID = a.id

	result, err := a.Agent.Run(ctx, task.Input)
	if err != nil {
		task.Fail(err.Error())
		return err
	}

	task.Complete(result)
	return nil
}
