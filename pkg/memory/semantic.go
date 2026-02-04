package memory

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync"
)

// Concept 概念
type Concept struct {
	// ID 唯一标识
	ID string `json:"id"`
	// Name 概念名称
	Name string `json:"name"`
	// Definition 定义
	Definition string `json:"definition"`
	// Category 类别
	Category string `json:"category,omitempty"`
	// Attributes 属性
	Attributes map[string]interface{} `json:"attributes,omitempty"`
	// RelatedConcepts 关联概念
	RelatedConcepts []string `json:"related_concepts,omitempty"`
	// Embedding 向量嵌入
	Embedding []float32 `json:"embedding,omitempty"`
}

// SemanticMemory 语义记忆
// 用于存储抽象知识、概念和关系
type SemanticMemory struct {
	items    map[string]*MemoryItem
	concepts map[string]*Concept
	// 简单的倒排索引
	index map[string][]string
	mutex sync.RWMutex
}

// NewSemanticMemory 创建语义记忆
func NewSemanticMemory() *SemanticMemory {
	return &SemanticMemory{
		items:    make(map[string]*MemoryItem),
		concepts: make(map[string]*Concept),
		index:    make(map[string][]string),
	}
}

// Add 添加记忆
func (m *SemanticMemory) Add(ctx context.Context, item *MemoryItem) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	item.Type = MemoryTypeSemantic
	m.items[item.ID] = item

	// 更新索引
	m.indexItem(item)

	return nil
}

// AddConcept 添加概念
func (m *SemanticMemory) AddConcept(ctx context.Context, concept *Concept) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.concepts[concept.ID] = concept

	// 创建对应的记忆条目
	item := NewMemoryItem(MemoryTypeSemantic, concept.Definition)
	item.ID = concept.ID
	item.WithMetadata("concept_name", concept.Name)
	item.WithMetadata("category", concept.Category)
	item.Embedding = concept.Embedding
	m.items[item.ID] = item

	// 更新索引
	m.indexItem(item)

	return nil
}

// indexItem 索引记忆条目
func (m *SemanticMemory) indexItem(item *MemoryItem) {
	// 简单的词分割和索引
	words := strings.Fields(strings.ToLower(item.Content))
	for _, word := range words {
		// 清理标点
		word = strings.Trim(word, ".,!?;:\"'()[]{}")
		if len(word) < 2 {
			continue
		}
		m.index[word] = append(m.index[word], item.ID)
	}
}

// Get 获取记忆
func (m *SemanticMemory) Get(ctx context.Context, id string) (*MemoryItem, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if item, exists := m.items[id]; exists {
		item.Touch()
		return item, nil
	}
	return nil, nil
}

// GetConcept 获取概念
func (m *SemanticMemory) GetConcept(ctx context.Context, id string) (*Concept, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if concept, exists := m.concepts[id]; exists {
		return concept, nil
	}
	return nil, nil
}

// Retrieve 检索记忆
func (m *SemanticMemory) Retrieve(ctx context.Context, query string, limit int) ([]*MemoryItem, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	// 简单的关键词检索
	words := strings.Fields(strings.ToLower(query))
	scores := make(map[string]float64)

	for _, word := range words {
		word = strings.Trim(word, ".,!?;:\"'()[]{}")
		if ids, exists := m.index[word]; exists {
			for _, id := range ids {
				scores[id]++
			}
		}
	}

	// 转换为结果列表
	type scoredItem struct {
		item  *MemoryItem
		score float64
	}
	var results []scoredItem

	for id, score := range scores {
		if item, exists := m.items[id]; exists && !item.IsExpired() {
			results = append(results, scoredItem{item: item, score: score})
		}
	}

	// 按分数排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	items := make([]*MemoryItem, len(results))
	for i, r := range results {
		items[i] = r.item
	}

	return items, nil
}

// RetrieveByEmbedding 通过向量相似度检索
func (m *SemanticMemory) RetrieveByEmbedding(ctx context.Context, embedding []float32, limit int) ([]*MemoryItem, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	type scoredItem struct {
		item  *MemoryItem
		score float64
	}
	var results []scoredItem

	for _, item := range m.items {
		if len(item.Embedding) == 0 || item.IsExpired() {
			continue
		}
		score := cosineSimilarity(embedding, item.Embedding)
		results = append(results, scoredItem{item: item, score: score})
	}

	// 按相似度排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	items := make([]*MemoryItem, len(results))
	for i, r := range results {
		items[i] = r.item
	}

	return items, nil
}

// cosineSimilarity 计算余弦相似度
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i] * b[i])
		normA += float64(a[i] * a[i])
		normB += float64(b[i] * b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// Update 更新记忆
func (m *SemanticMemory) Update(ctx context.Context, item *MemoryItem) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if _, exists := m.items[item.ID]; exists {
		m.items[item.ID] = item
		// 重新索引
		m.indexItem(item)
	}
	return nil
}

// Remove 移除记忆
func (m *SemanticMemory) Remove(ctx context.Context, id string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	delete(m.items, id)
	delete(m.concepts, id)
	return nil
}

// Clear 清空记忆
func (m *SemanticMemory) Clear(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.items = make(map[string]*MemoryItem)
	m.concepts = make(map[string]*Concept)
	m.index = make(map[string][]string)
	return nil
}

// GetStats 获取统计信息
func (m *SemanticMemory) GetStats(ctx context.Context) (*MemoryStats, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	stats := &MemoryStats{
		Type:       MemoryTypeSemantic,
		TotalItems: len(m.items),
	}

	var totalImportance float64
	for _, item := range m.items {
		totalImportance += item.Importance
		stats.TotalSize += int64(len(item.Content))
	}

	if len(m.items) > 0 {
		stats.AverageImportance = totalImportance / float64(len(m.items))
	}

	return stats, nil
}

// GetType 获取记忆类型
func (m *SemanticMemory) GetType() MemoryType {
	return MemoryTypeSemantic
}

// ConceptCount 获取概念数量
func (m *SemanticMemory) ConceptCount() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.concepts)
}

// GetRelatedConcepts 获取相关概念
func (m *SemanticMemory) GetRelatedConcepts(ctx context.Context, conceptID string) ([]*Concept, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	concept, exists := m.concepts[conceptID]
	if !exists {
		return nil, nil
	}

	var related []*Concept
	for _, relatedID := range concept.RelatedConcepts {
		if c, exists := m.concepts[relatedID]; exists {
			related = append(related, c)
		}
	}

	return related, nil
}
