package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// Episode 情景/事件
type Episode struct {
	// ID 唯一标识
	ID string `json:"id"`
	// Title 标题
	Title string `json:"title"`
	// Description 描述
	Description string `json:"description"`
	// Participants 参与者
	Participants []string `json:"participants,omitempty"`
	// Location 位置
	Location string `json:"location,omitempty"`
	// StartTime 开始时间
	StartTime time.Time `json:"start_time"`
	// EndTime 结束时间
	EndTime *time.Time `json:"end_time,omitempty"`
	// Items 相关记忆条目
	Items []*MemoryItem `json:"items"`
	// Tags 标签
	Tags []string `json:"tags,omitempty"`
	// Outcome 结果
	Outcome string `json:"outcome,omitempty"`
}

// EpisodicMemory 情景记忆
// 用于存储事件、交互和经历的记忆
type EpisodicMemory struct {
	items    map[string]*MemoryItem
	episodes map[string]*Episode
	mutex    sync.RWMutex
}

// NewEpisodicMemory 创建情景记忆
func NewEpisodicMemory() *EpisodicMemory {
	return &EpisodicMemory{
		items:    make(map[string]*MemoryItem),
		episodes: make(map[string]*Episode),
	}
}

// Add 添加记忆
func (m *EpisodicMemory) Add(ctx context.Context, item *MemoryItem) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	item.Type = MemoryTypeEpisodic
	m.items[item.ID] = item
	return nil
}

// AddEpisode 添加情景
func (m *EpisodicMemory) AddEpisode(ctx context.Context, episode *Episode) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.episodes[episode.ID] = episode

	// 同时将情景中的记忆条目添加到 items
	for _, item := range episode.Items {
		item.Type = MemoryTypeEpisodic
		item.WithMetadata("episode_id", episode.ID)
		m.items[item.ID] = item
	}

	return nil
}

// Get 获取记忆
func (m *EpisodicMemory) Get(ctx context.Context, id string) (*MemoryItem, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if item, exists := m.items[id]; exists {
		item.Touch()
		return item, nil
	}
	return nil, nil
}

// GetEpisode 获取情景
func (m *EpisodicMemory) GetEpisode(ctx context.Context, id string) (*Episode, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if episode, exists := m.episodes[id]; exists {
		return episode, nil
	}
	return nil, nil
}

// Retrieve 检索记忆
func (m *EpisodicMemory) Retrieve(ctx context.Context, query string, limit int) ([]*MemoryItem, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	query = strings.ToLower(query)
	var results []*MemoryItem

	for _, item := range m.items {
		if item.IsExpired() {
			continue
		}
		// 简单的关键词匹配
		if strings.Contains(strings.ToLower(item.Content), query) {
			results = append(results, item)
		}
	}

	// 按时间排序（最新优先）
	sort.Slice(results, func(i, j int) bool {
		return results[i].CreatedAt.After(results[j].CreatedAt)
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// RetrieveByTimeRange 按时间范围检索
func (m *EpisodicMemory) RetrieveByTimeRange(ctx context.Context, start, end time.Time, limit int) ([]*MemoryItem, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	var results []*MemoryItem

	for _, item := range m.items {
		if item.CreatedAt.After(start) && item.CreatedAt.Before(end) {
			results = append(results, item)
		}
	}

	// 按时间排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].CreatedAt.After(results[j].CreatedAt)
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// RetrieveEpisodes 检索情景
func (m *EpisodicMemory) RetrieveEpisodes(ctx context.Context, query string, limit int) ([]*Episode, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	query = strings.ToLower(query)
	var results []*Episode

	for _, episode := range m.episodes {
		// 匹配标题、描述或标签
		if strings.Contains(strings.ToLower(episode.Title), query) ||
			strings.Contains(strings.ToLower(episode.Description), query) {
			results = append(results, episode)
			continue
		}

		// 匹配标签
		for _, tag := range episode.Tags {
			if strings.Contains(strings.ToLower(tag), query) {
				results = append(results, episode)
				break
			}
		}
	}

	// 按开始时间排序（最新优先）
	sort.Slice(results, func(i, j int) bool {
		return results[i].StartTime.After(results[j].StartTime)
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// Update 更新记忆
func (m *EpisodicMemory) Update(ctx context.Context, item *MemoryItem) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if _, exists := m.items[item.ID]; exists {
		m.items[item.ID] = item
	}
	return nil
}

// Remove 移除记忆
func (m *EpisodicMemory) Remove(ctx context.Context, id string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	delete(m.items, id)
	return nil
}

// RemoveEpisode 移除情景
func (m *EpisodicMemory) RemoveEpisode(ctx context.Context, id string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if episode, exists := m.episodes[id]; exists {
		// 同时移除关联的记忆条目
		for _, item := range episode.Items {
			delete(m.items, item.ID)
		}
		delete(m.episodes, id)
	}
	return nil
}

// Clear 清空记忆
func (m *EpisodicMemory) Clear(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.items = make(map[string]*MemoryItem)
	m.episodes = make(map[string]*Episode)
	return nil
}

// GetStats 获取统计信息
func (m *EpisodicMemory) GetStats(ctx context.Context) (*MemoryStats, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stats := &MemoryStats{
		Type:       MemoryTypeEpisodic,
		TotalItems: len(m.items),
	}

	var totalImportance float64
	var oldest, newest time.Time

	for _, item := range m.items {
		totalImportance += item.Importance
		stats.TotalSize += int64(len(item.Content))

		if oldest.IsZero() || item.CreatedAt.Before(oldest) {
			oldest = item.CreatedAt
		}
		if newest.IsZero() || item.CreatedAt.After(newest) {
			newest = item.CreatedAt
		}
	}

	if len(m.items) > 0 {
		stats.OldestItem = &oldest
		stats.NewestItem = &newest
		stats.AverageImportance = totalImportance / float64(len(m.items))
	}

	return stats, nil
}

// GetType 获取记忆类型
func (m *EpisodicMemory) GetType() MemoryType {
	return MemoryTypeEpisodic
}

// EpisodeCount 获取情景数量
func (m *EpisodicMemory) EpisodeCount() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.episodes)
}
