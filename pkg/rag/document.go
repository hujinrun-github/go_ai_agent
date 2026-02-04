// Package rag 提供检索增强生成(RAG)相关组件
package rag

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Document 表示一个文档
type Document struct {
	// ID 文档唯一标识
	ID string `json:"id"`
	// Content 文档内容
	Content string `json:"content"`
	// Metadata 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	// Embedding 向量嵌入
	Embedding []float32 `json:"embedding,omitempty"`
	// Source 来源
	Source string `json:"source,omitempty"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
}

// NewDocument 创建新文档
func NewDocument(content string) *Document {
	return &Document{
		ID:        uuid.New().String(),
		Content:   content,
		Metadata:  make(map[string]interface{}),
		CreatedAt: time.Now(),
	}
}

// WithMetadata 添加元数据
func (d *Document) WithMetadata(key string, value interface{}) *Document {
	d.Metadata[key] = value
	return d
}

// WithSource 设置来源
func (d *Document) WithSource(source string) *Document {
	d.Source = source
	return d
}

// WithEmbedding 设置嵌入向量
func (d *Document) WithEmbedding(embedding []float32) *Document {
	d.Embedding = embedding
	return d
}

// Chunk 文档块
type Chunk struct {
	// ID 块唯一标识
	ID string `json:"id"`
	// DocumentID 所属文档 ID
	DocumentID string `json:"document_id"`
	// Content 块内容
	Content string `json:"content"`
	// Index 块在文档中的索引
	Index int `json:"index"`
	// Embedding 向量嵌入
	Embedding []float32 `json:"embedding,omitempty"`
	// Metadata 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ChunkerConfig 分块器配置
type ChunkerConfig struct {
	// ChunkSize 块大小（字符数）
	ChunkSize int `json:"chunk_size"`
	// ChunkOverlap 块重叠大小
	ChunkOverlap int `json:"chunk_overlap"`
	// Separator 分隔符
	Separator string `json:"separator"`
}

// DefaultChunkerConfig 默认分块器配置
func DefaultChunkerConfig() *ChunkerConfig {
	return &ChunkerConfig{
		ChunkSize:    1000,
		ChunkOverlap: 200,
		Separator:    "\n\n",
	}
}

// Chunker 文档分块器
type Chunker struct {
	config *ChunkerConfig
}

// NewChunker 创建分块器
func NewChunker(config *ChunkerConfig) *Chunker {
	if config == nil {
		config = DefaultChunkerConfig()
	}
	return &Chunker{config: config}
}

// Split 分割文档为块
func (c *Chunker) Split(doc *Document) []*Chunk {
	content := doc.Content
	var chunks []*Chunk

	// 首先按分隔符分割
	var segments []string
	if c.config.Separator != "" {
		segments = strings.Split(content, c.config.Separator)
	} else {
		segments = []string{content}
	}

	// 合并小段落，分割大段落
	var currentChunk strings.Builder
	chunkIndex := 0

	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}

		// 如果当前块加上新段落不超过限制
		if currentChunk.Len()+len(segment)+len(c.config.Separator) <= c.config.ChunkSize {
			if currentChunk.Len() > 0 {
				currentChunk.WriteString(c.config.Separator)
			}
			currentChunk.WriteString(segment)
		} else {
			// 保存当前块
			if currentChunk.Len() > 0 {
				chunk := &Chunk{
					ID:         uuid.New().String(),
					DocumentID: doc.ID,
					Content:    currentChunk.String(),
					Index:      chunkIndex,
					Metadata:   make(map[string]interface{}),
				}
				chunks = append(chunks, chunk)
				chunkIndex++

				// 处理重叠
				overlapContent := c.getOverlap(currentChunk.String())
				currentChunk.Reset()
				if overlapContent != "" {
					currentChunk.WriteString(overlapContent)
					currentChunk.WriteString(c.config.Separator)
				}
			}

			// 如果段落本身就超过限制，进行字符级分割
			if len(segment) > c.config.ChunkSize {
				subChunks := c.splitLargeSegment(doc.ID, segment, &chunkIndex)
				chunks = append(chunks, subChunks...)
			} else {
				currentChunk.WriteString(segment)
			}
		}
	}

	// 保存最后一个块
	if currentChunk.Len() > 0 {
		chunk := &Chunk{
			ID:         uuid.New().String(),
			DocumentID: doc.ID,
			Content:    currentChunk.String(),
			Index:      chunkIndex,
			Metadata:   make(map[string]interface{}),
		}
		chunks = append(chunks, chunk)
	}

	return chunks
}

// getOverlap 获取重叠内容
func (c *Chunker) getOverlap(content string) string {
	if c.config.ChunkOverlap <= 0 || len(content) <= c.config.ChunkOverlap {
		return ""
	}
	return content[len(content)-c.config.ChunkOverlap:]
}

// splitLargeSegment 分割大段落
func (c *Chunker) splitLargeSegment(docID, segment string, chunkIndex *int) []*Chunk {
	var chunks []*Chunk

	for i := 0; i < len(segment); i += c.config.ChunkSize - c.config.ChunkOverlap {
		end := i + c.config.ChunkSize
		if end > len(segment) {
			end = len(segment)
		}

		chunk := &Chunk{
			ID:         uuid.New().String(),
			DocumentID: docID,
			Content:    segment[i:end],
			Index:      *chunkIndex,
			Metadata:   make(map[string]interface{}),
		}
		chunks = append(chunks, chunk)
		*chunkIndex++

		if end == len(segment) {
			break
		}
	}

	return chunks
}

// Embedder 嵌入器接口
type Embedder interface {
	// Embed 生成文本的向量嵌入
	Embed(ctx context.Context, text string) ([]float32, error)
	// EmbedBatch 批量生成向量嵌入
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
}

// SimpleEmbedder 简单的嵌入器实现（用于演示）
type SimpleEmbedder struct {
	dimension int
}

// NewSimpleEmbedder 创建简单嵌入器
func NewSimpleEmbedder(dimension int) *SimpleEmbedder {
	if dimension <= 0 {
		dimension = 384
	}
	return &SimpleEmbedder{dimension: dimension}
}

// Embed 生成嵌入（简单的哈希实现，仅用于演示）
func (e *SimpleEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	embedding := make([]float32, e.dimension)
	
	// 简单的字符哈希
	for i, char := range text {
		idx := i % e.dimension
		embedding[idx] += float32(char) / 1000.0
	}

	// 归一化
	var sum float32
	for _, v := range embedding {
		sum += v * v
	}
	if sum > 0 {
		factor := float32(1.0) / float32(len(text))
		for i := range embedding {
			embedding[i] *= factor
		}
	}

	return embedding, nil
}

// EmbedBatch 批量生成嵌入
func (e *SimpleEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	embeddings := make([][]float32, len(texts))
	for i, text := range texts {
		emb, err := e.Embed(ctx, text)
		if err != nil {
			return nil, err
		}
		embeddings[i] = emb
	}
	return embeddings, nil
}
