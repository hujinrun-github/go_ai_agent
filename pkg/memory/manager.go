package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// Manager 记忆管理器
// 统一管理所有类型的记忆
type Manager struct {
	// 各类型记忆
	working   *WorkingMemory
	episodic  *EpisodicMemory
	semantic  *SemanticMemory
	// 自定义记忆
	custom    map[string]Memory
	mutex     sync.RWMutex
	// 配置
	config    *core.MemoryConfig
}

// NewManager 创建记忆管理器
func NewManager(config *core.MemoryConfig) *Manager {
	if config == nil {
		config = core.NewMemoryConfig()
	}

	m := &Manager{
		working: NewWorkingMemory(config.WorkingMemorySize),
		custom:  make(map[string]Memory),
		config:  config,
	}

	// 根据配置初始化其他记忆类型
	if config.EpisodicMemoryEnabled {
		m.episodic = NewEpisodicMemory()
	}

	if config.SemanticMemoryEnabled {
		m.semantic = NewSemanticMemory()
	}

	return m
}

// AddMemory 添加记忆
func (m *Manager) AddMemory(ctx context.Context, memType MemoryType, content string) (*MemoryItem, error) {
	item := NewMemoryItem(memType, content)
	return item, m.AddItem(ctx, item)
}

// AddItem 添加记忆条目
func (m *Manager) AddItem(ctx context.Context, item *MemoryItem) error {
	switch item.Type {
	case MemoryTypeWorking:
		return m.working.Add(ctx, item)
	case MemoryTypeEpisodic:
		if m.episodic == nil {
			return fmt.Errorf("episodic memory not enabled")
		}
		return m.episodic.Add(ctx, item)
	case MemoryTypeSemantic:
		if m.semantic == nil {
			return fmt.Errorf("semantic memory not enabled")
		}
		return m.semantic.Add(ctx, item)
	default:
		return fmt.Errorf("unknown memory type: %s", item.Type)
	}
}

// RetrieveMemories 检索记忆
func (m *Manager) RetrieveMemories(ctx context.Context, memType MemoryType, query string, limit int) ([]*MemoryItem, error) {
	switch memType {
	case MemoryTypeWorking:
		return m.working.Retrieve(ctx, query, limit)
	case MemoryTypeEpisodic:
		if m.episodic == nil {
			return nil, fmt.Errorf("episodic memory not enabled")
		}
		return m.episodic.Retrieve(ctx, query, limit)
	case MemoryTypeSemantic:
		if m.semantic == nil {
			return nil, fmt.Errorf("semantic memory not enabled")
		}
		return m.semantic.Retrieve(ctx, query, limit)
	default:
		return nil, fmt.Errorf("unknown memory type: %s", memType)
	}
}

// RetrieveAll 从所有记忆类型中检索
func (m *Manager) RetrieveAll(ctx context.Context, query string, limit int) ([]*MemoryItem, error) {
	var results []*MemoryItem

	// 从工作记忆检索
	workingItems, _ := m.working.Retrieve(ctx, query, limit)
	results = append(results, workingItems...)

	// 从情景记忆检索
	if m.episodic != nil {
		episodicItems, _ := m.episodic.Retrieve(ctx, query, limit)
		results = append(results, episodicItems...)
	}

	// 从语义记忆检索
	if m.semantic != nil {
		semanticItems, _ := m.semantic.Retrieve(ctx, query, limit)
		results = append(results, semanticItems...)
	}

	// 限制总数
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// UpdateMemory 更新记忆
func (m *Manager) UpdateMemory(ctx context.Context, item *MemoryItem) error {
	switch item.Type {
	case MemoryTypeWorking:
		return m.working.Update(ctx, item)
	case MemoryTypeEpisodic:
		if m.episodic == nil {
			return fmt.Errorf("episodic memory not enabled")
		}
		return m.episodic.Update(ctx, item)
	case MemoryTypeSemantic:
		if m.semantic == nil {
			return fmt.Errorf("semantic memory not enabled")
		}
		return m.semantic.Update(ctx, item)
	default:
		return fmt.Errorf("unknown memory type: %s", item.Type)
	}
}

// ForgetMemories 遗忘记忆
func (m *Manager) ForgetMemories(ctx context.Context, memType MemoryType, ids ...string) error {
	var memory Memory

	switch memType {
	case MemoryTypeWorking:
		memory = m.working
	case MemoryTypeEpisodic:
		if m.episodic == nil {
			return fmt.Errorf("episodic memory not enabled")
		}
		memory = m.episodic
	case MemoryTypeSemantic:
		if m.semantic == nil {
			return fmt.Errorf("semantic memory not enabled")
		}
		memory = m.semantic
	default:
		return fmt.Errorf("unknown memory type: %s", memType)
	}

	for _, id := range ids {
		if err := memory.Remove(ctx, id); err != nil {
			return err
		}
	}

	return nil
}

// ConsolidateMemories 记忆巩固
// 将短期记忆转移到长期记忆
func (m *Manager) ConsolidateMemories(ctx context.Context) error {
	if m.episodic == nil {
		return nil
	}

	// 获取工作记忆中的重要记忆
	workingItems := m.working.GetAll()

	for _, item := range workingItems {
		// 只转移重要性高的记忆
		if item.Importance >= 0.7 {
			// 创建新的情景记忆条目
			newItem := NewMemoryItem(MemoryTypeEpisodic, item.Content)
			newItem.Importance = item.Importance
			newItem.Metadata = item.Metadata
			newItem.Embedding = item.Embedding

			if err := m.episodic.Add(ctx, newItem); err != nil {
				return err
			}
		}
	}

	return nil
}

// GetWorkingMemory 获取工作记忆
func (m *Manager) GetWorkingMemory() *WorkingMemory {
	return m.working
}

// GetEpisodicMemory 获取情景记忆
func (m *Manager) GetEpisodicMemory() *EpisodicMemory {
	return m.episodic
}

// GetSemanticMemory 获取语义记忆
func (m *Manager) GetSemanticMemory() *SemanticMemory {
	return m.semantic
}

// RegisterCustomMemory 注册自定义记忆
func (m *Manager) RegisterCustomMemory(name string, memory Memory) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.custom[name] = memory
}

// GetCustomMemory 获取自定义记忆
func (m *Manager) GetCustomMemory(name string) (Memory, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	memory, exists := m.custom[name]
	return memory, exists
}

// GetAllStats 获取所有记忆的统计信息
func (m *Manager) GetAllStats(ctx context.Context) (map[MemoryType]*MemoryStats, error) {
	stats := make(map[MemoryType]*MemoryStats)

	workingStats, _ := m.working.GetStats(ctx)
	stats[MemoryTypeWorking] = workingStats

	if m.episodic != nil {
		episodicStats, _ := m.episodic.GetStats(ctx)
		stats[MemoryTypeEpisodic] = episodicStats
	}

	if m.semantic != nil {
		semanticStats, _ := m.semantic.GetStats(ctx)
		stats[MemoryTypeSemantic] = semanticStats
	}

	return stats, nil
}

// ClearAll 清空所有记忆
func (m *Manager) ClearAll(ctx context.Context) error {
	if err := m.working.Clear(ctx); err != nil {
		return err
	}

	if m.episodic != nil {
		if err := m.episodic.Clear(ctx); err != nil {
			return err
		}
	}

	if m.semantic != nil {
		if err := m.semantic.Clear(ctx); err != nil {
			return err
		}
	}

	return nil
}
