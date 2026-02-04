package rag

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync"
)

// DocumentStore 文档存储接口
type DocumentStore interface {
	// Add 添加文档
	Add(ctx context.Context, doc *Document) error
	// AddChunk 添加文档块
	AddChunk(ctx context.Context, chunk *Chunk) error
	// Get 获取文档
	Get(ctx context.Context, id string) (*Document, error)
	// Search 搜索文档
	Search(ctx context.Context, query string, limit int) ([]*Document, error)
	// SearchByVector 向量搜索
	SearchByVector(ctx context.Context, embedding []float32, limit int) ([]*Chunk, error)
	// Delete 删除文档
	Delete(ctx context.Context, id string) error
	// Clear 清空存储
	Clear(ctx context.Context) error
}

// InMemoryStore 内存文档存储
type InMemoryStore struct {
	documents map[string]*Document
	chunks    map[string]*Chunk
	// 倒排索引
	index     map[string][]string
	mutex     sync.RWMutex
}

// NewInMemoryStore 创建内存存储
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		documents: make(map[string]*Document),
		chunks:    make(map[string]*Chunk),
		index:     make(map[string][]string),
	}
}

// Add 添加文档
func (s *InMemoryStore) Add(ctx context.Context, doc *Document) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.documents[doc.ID] = doc
	s.indexDocument(doc)
	return nil
}

// AddChunk 添加文档块
func (s *InMemoryStore) AddChunk(ctx context.Context, chunk *Chunk) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.chunks[chunk.ID] = chunk
	s.indexChunk(chunk)
	return nil
}

// indexDocument 索引文档
func (s *InMemoryStore) indexDocument(doc *Document) {
	words := tokenize(doc.Content)
	for _, word := range words {
		s.index[word] = append(s.index[word], doc.ID)
	}
}

// indexChunk 索引块
func (s *InMemoryStore) indexChunk(chunk *Chunk) {
	words := tokenize(chunk.Content)
	for _, word := range words {
		s.index[word] = append(s.index[word], "chunk:"+chunk.ID)
	}
}

// tokenize 简单的分词
func tokenize(text string) []string {
	text = strings.ToLower(text)
	words := strings.Fields(text)
	result := make([]string, 0, len(words))
	for _, word := range words {
		word = strings.Trim(word, ".,!?;:\"'()[]{}")
		if len(word) >= 2 {
			result = append(result, word)
		}
	}
	return result
}

// Get 获取文档
func (s *InMemoryStore) Get(ctx context.Context, id string) (*Document, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if doc, exists := s.documents[id]; exists {
		return doc, nil
	}
	return nil, nil
}

// Search 搜索文档
func (s *InMemoryStore) Search(ctx context.Context, query string, limit int) ([]*Document, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	words := tokenize(query)
	scores := make(map[string]float64)

	for _, word := range words {
		if ids, exists := s.index[word]; exists {
			for _, id := range ids {
				// 只计算文档（非块）
				if !strings.HasPrefix(id, "chunk:") {
					scores[id]++
				}
			}
		}
	}

	// 转换并排序
	type scoredDoc struct {
		doc   *Document
		score float64
	}
	var results []scoredDoc

	for id, score := range scores {
		if doc, exists := s.documents[id]; exists {
			results = append(results, scoredDoc{doc: doc, score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	docs := make([]*Document, len(results))
	for i, r := range results {
		docs[i] = r.doc
	}

	return docs, nil
}

// SearchByVector 向量搜索
func (s *InMemoryStore) SearchByVector(ctx context.Context, embedding []float32, limit int) ([]*Chunk, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	type scoredChunk struct {
		chunk *Chunk
		score float64
	}
	var results []scoredChunk

	for _, chunk := range s.chunks {
		if len(chunk.Embedding) == 0 {
			continue
		}
		score := cosineSimilarity(embedding, chunk.Embedding)
		results = append(results, scoredChunk{chunk: chunk, score: score})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	chunks := make([]*Chunk, len(results))
	for i, r := range results {
		chunks[i] = r.chunk
	}

	return chunks, nil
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

// Delete 删除文档
func (s *InMemoryStore) Delete(ctx context.Context, id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.documents, id)

	// 删除关联的块
	for chunkID, chunk := range s.chunks {
		if chunk.DocumentID == id {
			delete(s.chunks, chunkID)
		}
	}

	return nil
}

// Clear 清空存储
func (s *InMemoryStore) Clear(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.documents = make(map[string]*Document)
	s.chunks = make(map[string]*Chunk)
	s.index = make(map[string][]string)
	return nil
}

// Count 获取文档数量
func (s *InMemoryStore) Count() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return len(s.documents)
}

// ChunkCount 获取块数量
func (s *InMemoryStore) ChunkCount() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return len(s.chunks)
}
