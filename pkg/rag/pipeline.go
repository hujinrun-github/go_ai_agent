package rag

import (
	"context"
	"fmt"
	"strings"
)

// Pipeline RAG 流水线
type Pipeline struct {
	// 组件
	store    DocumentStore
	chunker  *Chunker
	embedder Embedder
	// 配置
	config *PipelineConfig
}

// PipelineConfig 流水线配置
type PipelineConfig struct {
	// TopK 检索返回的最大数量
	TopK int `json:"top_k"`
	// MinScore 最小相似度阈值
	MinScore float64 `json:"min_score"`
	// UseHybridSearch 是否使用混合搜索
	UseHybridSearch bool `json:"use_hybrid_search"`
	// KeywordWeight 关键词搜索权重
	KeywordWeight float64 `json:"keyword_weight"`
	// VectorWeight 向量搜索权重
	VectorWeight float64 `json:"vector_weight"`
}

// DefaultPipelineConfig 默认流水线配置
func DefaultPipelineConfig() *PipelineConfig {
	return &PipelineConfig{
		TopK:            5,
		MinScore:        0.5,
		UseHybridSearch: false,
		KeywordWeight:   0.3,
		VectorWeight:    0.7,
	}
}

// NewPipeline 创建 RAG 流水线
func NewPipeline(store DocumentStore, embedder Embedder, config *PipelineConfig) *Pipeline {
	if config == nil {
		config = DefaultPipelineConfig()
	}
	return &Pipeline{
		store:    store,
		chunker:  NewChunker(nil),
		embedder: embedder,
		config:   config,
	}
}

// SetChunker 设置分块器
func (p *Pipeline) SetChunker(chunker *Chunker) {
	p.chunker = chunker
}

// Ingest 导入文档
func (p *Pipeline) Ingest(ctx context.Context, doc *Document) error {
	// 生成文档嵌入
	if p.embedder != nil {
		embedding, err := p.embedder.Embed(ctx, doc.Content)
		if err != nil {
			return fmt.Errorf("failed to embed document: %w", err)
		}
		doc.Embedding = embedding
	}

	// 存储文档
	if err := p.store.Add(ctx, doc); err != nil {
		return fmt.Errorf("failed to store document: %w", err)
	}

	// 分块并存储
	chunks := p.chunker.Split(doc)
	for _, chunk := range chunks {
		// 生成块嵌入
		if p.embedder != nil {
			embedding, err := p.embedder.Embed(ctx, chunk.Content)
			if err != nil {
				return fmt.Errorf("failed to embed chunk: %w", err)
			}
			chunk.Embedding = embedding
		}

		if err := p.store.AddChunk(ctx, chunk); err != nil {
			return fmt.Errorf("failed to store chunk: %w", err)
		}
	}

	return nil
}

// IngestBatch 批量导入文档
func (p *Pipeline) IngestBatch(ctx context.Context, docs []*Document) error {
	for _, doc := range docs {
		if err := p.Ingest(ctx, doc); err != nil {
			return err
		}
	}
	return nil
}

// RetrievalResult 检索结果
type RetrievalResult struct {
	// Content 内容
	Content string `json:"content"`
	// Score 相关性分数
	Score float64 `json:"score"`
	// Source 来源
	Source string `json:"source,omitempty"`
	// Metadata 元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Retrieve 检索相关内容
func (p *Pipeline) Retrieve(ctx context.Context, query string) ([]*RetrievalResult, error) {
	var results []*RetrievalResult

	if p.config.UseHybridSearch {
		// 混合搜索
		keywordResults, err := p.keywordSearch(ctx, query)
		if err != nil {
			return nil, err
		}

		vectorResults, err := p.vectorSearch(ctx, query)
		if err != nil {
			return nil, err
		}

		// 合并结果
		results = p.mergeResults(keywordResults, vectorResults)
	} else {
		// 仅向量搜索
		vectorResults, err := p.vectorSearch(ctx, query)
		if err != nil {
			return nil, err
		}
		results = vectorResults
	}

	// 过滤低分结果
	filtered := make([]*RetrievalResult, 0)
	for _, r := range results {
		if r.Score >= p.config.MinScore {
			filtered = append(filtered, r)
		}
	}

	// 限制数量
	if len(filtered) > p.config.TopK {
		filtered = filtered[:p.config.TopK]
	}

	return filtered, nil
}

// keywordSearch 关键词搜索
func (p *Pipeline) keywordSearch(ctx context.Context, query string) ([]*RetrievalResult, error) {
	docs, err := p.store.Search(ctx, query, p.config.TopK*2)
	if err != nil {
		return nil, err
	}

	results := make([]*RetrievalResult, len(docs))
	for i, doc := range docs {
		results[i] = &RetrievalResult{
			Content:  doc.Content,
			Score:    1.0, // 关键词匹配简单处理
			Source:   doc.Source,
			Metadata: doc.Metadata,
		}
	}

	return results, nil
}

// vectorSearch 向量搜索
func (p *Pipeline) vectorSearch(ctx context.Context, query string) ([]*RetrievalResult, error) {
	if p.embedder == nil {
		return nil, fmt.Errorf("embedder not configured")
	}

	// 生成查询嵌入
	embedding, err := p.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// 搜索相似块
	chunks, err := p.store.SearchByVector(ctx, embedding, p.config.TopK*2)
	if err != nil {
		return nil, err
	}

	results := make([]*RetrievalResult, len(chunks))
	for i, chunk := range chunks {
		score := cosineSimilarity(embedding, chunk.Embedding)
		results[i] = &RetrievalResult{
			Content:  chunk.Content,
			Score:    score,
			Metadata: chunk.Metadata,
		}
	}

	return results, nil
}

// mergeResults 合并关键词和向量搜索结果
func (p *Pipeline) mergeResults(keyword, vector []*RetrievalResult) []*RetrievalResult {
	// 使用内容作为去重键
	seen := make(map[string]bool)
	merged := make([]*RetrievalResult, 0)

	// 合并并计算加权分数
	for _, r := range keyword {
		r.Score *= p.config.KeywordWeight
		if !seen[r.Content] {
			seen[r.Content] = true
			merged = append(merged, r)
		}
	}

	for _, r := range vector {
		r.Score *= p.config.VectorWeight
		if !seen[r.Content] {
			seen[r.Content] = true
			merged = append(merged, r)
		} else {
			// 如果已存在，累加分数
			for _, existing := range merged {
				if existing.Content == r.Content {
					existing.Score += r.Score
					break
				}
			}
		}
	}

	return merged
}

// Query RAG 查询，返回格式化的上下文
func (p *Pipeline) Query(ctx context.Context, query string) (string, error) {
	results, err := p.Retrieve(ctx, query)
	if err != nil {
		return "", err
	}

	if len(results) == 0 {
		return "", nil
	}

	// 构建上下文
	var builder strings.Builder
	builder.WriteString("Based on the following relevant information:\n\n")

	for i, r := range results {
		builder.WriteString(fmt.Sprintf("--- Context %d (relevance: %.2f) ---\n", i+1, r.Score))
		builder.WriteString(r.Content)
		builder.WriteString("\n\n")
	}

	return builder.String(), nil
}

// Delete 删除文档
func (p *Pipeline) Delete(ctx context.Context, docID string) error {
	return p.store.Delete(ctx, docID)
}

// Clear 清空所有文档
func (p *Pipeline) Clear(ctx context.Context) error {
	return p.store.Clear(ctx)
}
