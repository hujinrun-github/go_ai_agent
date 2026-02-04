// Package memory 提供记忆系统实现
package memory

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// MemoryType 记忆类型
type MemoryType string

const (
	// MemoryTypeWorking 工作记忆（短期）
	MemoryTypeWorking MemoryType = "working"
	// MemoryTypeEpisodic 情景记忆（事件/交互）
	MemoryTypeEpisodic MemoryType = "episodic"
	// MemoryTypeSemantic 语义记忆（知识/概念）
	MemoryTypeSemantic MemoryType = "semantic"
	// MemoryTypePerceptual 感知记忆（多模态数据）
	MemoryTypePerceptual MemoryType = "perceptual"
)

// MemoryItem 记忆条目
type MemoryItem struct {
	// ID 唯一标识
	ID string `json:"id"`
	// Type 记忆类型
	Type MemoryType `json:"type"`
	// Content 记忆内容
	Content string `json:"content"`
	// Metadata 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	// Embedding 向量嵌入（用于语义检索）
	Embedding []float32 `json:"embedding,omitempty"`
	// Importance 重要性评分 (0-1)
	Importance float64 `json:"importance"`
	// AccessCount 访问次数
	AccessCount int `json:"access_count"`
	// LastAccessed 最后访问时间
	LastAccessed time.Time `json:"last_accessed"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
	// ExpiresAt 过期时间（可选）
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// NewMemoryItem 创建新的记忆条目
func NewMemoryItem(memType MemoryType, content string) *MemoryItem {
	now := time.Now()
	return &MemoryItem{
		ID:           uuid.New().String(),
		Type:         memType,
		Content:      content,
		Metadata:     make(map[string]interface{}),
		Importance:   0.5,
		AccessCount:  0,
		LastAccessed: now,
		CreatedAt:    now,
	}
}

// WithMetadata 添加元数据
func (m *MemoryItem) WithMetadata(key string, value interface{}) *MemoryItem {
	m.Metadata[key] = value
	return m
}

// WithImportance 设置重要性
func (m *MemoryItem) WithImportance(importance float64) *MemoryItem {
	m.Importance = importance
	return m
}

// WithExpiry 设置过期时间
func (m *MemoryItem) WithExpiry(duration time.Duration) *MemoryItem {
	expiry := time.Now().Add(duration)
	m.ExpiresAt = &expiry
	return m
}

// IsExpired 检查是否过期
func (m *MemoryItem) IsExpired() bool {
	if m.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*m.ExpiresAt)
}

// Touch 更新访问信息
func (m *MemoryItem) Touch() {
	m.AccessCount++
	m.LastAccessed = time.Now()
}

// Memory 记忆接口
type Memory interface {
	// Add 添加记忆
	Add(ctx context.Context, item *MemoryItem) error
	// Get 获取记忆
	Get(ctx context.Context, id string) (*MemoryItem, error)
	// Retrieve 检索记忆
	Retrieve(ctx context.Context, query string, limit int) ([]*MemoryItem, error)
	// Update 更新记忆
	Update(ctx context.Context, item *MemoryItem) error
	// Remove 移除记忆
	Remove(ctx context.Context, id string) error
	// Clear 清空记忆
	Clear(ctx context.Context) error
	// GetStats 获取统计信息
	GetStats(ctx context.Context) (*MemoryStats, error)
	// GetType 获取记忆类型
	GetType() MemoryType
}

// MemoryStats 记忆统计信息
type MemoryStats struct {
	// Type 记忆类型
	Type MemoryType `json:"type"`
	// TotalItems 总条目数
	TotalItems int `json:"total_items"`
	// TotalSize 总大小（字节）
	TotalSize int64 `json:"total_size"`
	// OldestItem 最旧条目时间
	OldestItem *time.Time `json:"oldest_item,omitempty"`
	// NewestItem 最新条目时间
	NewestItem *time.Time `json:"newest_item,omitempty"`
	// AverageImportance 平均重要性
	AverageImportance float64 `json:"average_importance"`
}

// RetrieveOptions 检索选项
type RetrieveOptions struct {
	// Limit 返回数量限制
	Limit int
	// MinImportance 最小重要性
	MinImportance float64
	// TimeRange 时间范围
	TimeRange *TimeRange
	// IncludeExpired 是否包含过期记忆
	IncludeExpired bool
	// SortBy 排序字段
	SortBy string
	// SortOrder 排序顺序
	SortOrder string
}

// TimeRange 时间范围
type TimeRange struct {
	Start time.Time
	End   time.Time
}

// DefaultRetrieveOptions 默认检索选项
func DefaultRetrieveOptions() *RetrieveOptions {
	return &RetrieveOptions{
		Limit:          10,
		MinImportance:  0,
		IncludeExpired: false,
		SortBy:         "created_at",
		SortOrder:      "desc",
	}
}
