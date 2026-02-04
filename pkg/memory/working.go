package memory

import (
	"context"
	"sync"
	"time"
)

// WorkingMemory 工作记忆
// 用于存储短期、当前会话的上下文信息
type WorkingMemory struct {
	items    []*MemoryItem
	capacity int
	mutex    sync.RWMutex
}

// NewWorkingMemory 创建工作记忆
func NewWorkingMemory(capacity int) *WorkingMemory {
	if capacity <= 0 {
		capacity = 10
	}
	return &WorkingMemory{
		items:    make([]*MemoryItem, 0, capacity),
		capacity: capacity,
	}
}

// Add 添加记忆
func (m *WorkingMemory) Add(ctx context.Context, item *MemoryItem) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	item.Type = MemoryTypeWorking

	// 如果达到容量上限，移除最旧的
	if len(m.items) >= m.capacity {
		m.items = m.items[1:]
	}

	m.items = append(m.items, item)
	return nil
}

// Get 获取记忆
func (m *WorkingMemory) Get(ctx context.Context, id string) (*MemoryItem, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, item := range m.items {
		if item.ID == id {
			item.Touch()
			return item, nil
		}
	}
	return nil, nil
}

// Retrieve 检索记忆（返回最近的 N 条）
func (m *WorkingMemory) Retrieve(ctx context.Context, query string, limit int) ([]*MemoryItem, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if limit <= 0 || limit > len(m.items) {
		limit = len(m.items)
	}

	// 返回最近的记忆
	start := len(m.items) - limit
	if start < 0 {
		start = 0
	}

	result := make([]*MemoryItem, limit)
	copy(result, m.items[start:])
	return result, nil
}

// Update 更新记忆
func (m *WorkingMemory) Update(ctx context.Context, item *MemoryItem) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for i, existing := range m.items {
		if existing.ID == item.ID {
			m.items[i] = item
			return nil
		}
	}
	return nil
}

// Remove 移除记忆
func (m *WorkingMemory) Remove(ctx context.Context, id string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for i, item := range m.items {
		if item.ID == id {
			m.items = append(m.items[:i], m.items[i+1:]...)
			return nil
		}
	}
	return nil
}

// Clear 清空记忆
func (m *WorkingMemory) Clear(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.items = make([]*MemoryItem, 0, m.capacity)
	return nil
}

// GetStats 获取统计信息
func (m *WorkingMemory) GetStats(ctx context.Context) (*MemoryStats, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stats := &MemoryStats{
		Type:       MemoryTypeWorking,
		TotalItems: len(m.items),
	}

	if len(m.items) > 0 {
		oldest := m.items[0].CreatedAt
		newest := m.items[len(m.items)-1].CreatedAt
		stats.OldestItem = &oldest
		stats.NewestItem = &newest

		var totalImportance float64
		for _, item := range m.items {
			totalImportance += item.Importance
			stats.TotalSize += int64(len(item.Content))
		}
		stats.AverageImportance = totalImportance / float64(len(m.items))
	}

	return stats, nil
}

// GetType 获取记忆类型
func (m *WorkingMemory) GetType() MemoryType {
	return MemoryTypeWorking
}

// GetAll 获取所有记忆
func (m *WorkingMemory) GetAll() []*MemoryItem {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make([]*MemoryItem, len(m.items))
	copy(result, m.items)
	return result
}

// SetCapacity 设置容量
func (m *WorkingMemory) SetCapacity(capacity int) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.capacity = capacity
	if len(m.items) > capacity {
		m.items = m.items[len(m.items)-capacity:]
	}
}

// GetCapacity 获取容量
func (m *WorkingMemory) GetCapacity() int {
	return m.capacity
}

// Size 获取当前大小
func (m *WorkingMemory) Size() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.items)
}

// IsFull 检查是否已满
func (m *WorkingMemory) IsFull() bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.items) >= m.capacity
}

// RemoveExpired 移除过期记忆
func (m *WorkingMemory) RemoveExpired() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	count := 0
	now := time.Now()
	filtered := make([]*MemoryItem, 0, len(m.items))

	for _, item := range m.items {
		if item.ExpiresAt == nil || item.ExpiresAt.After(now) {
			filtered = append(filtered, item)
		} else {
			count++
		}
	}

	m.items = filtered
	return count
}
