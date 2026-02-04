// 示例：记忆系统和 RAG
package main

import (
	"context"
	"fmt"

	"github.com/go-ai-agent/helloagents"
	"github.com/go-ai-agent/helloagents/pkg/core"
)

func main() {
	ctx := context.Background()

	// ==================== 记忆系统示例 ====================
	fmt.Println("=== 记忆系统示例 ===\n")

	// 创建记忆管理器
	memoryConfig := core.NewMemoryConfig()
	memoryConfig.WorkingMemorySize = 10
	memoryConfig.EpisodicMemoryEnabled = true
	memoryConfig.SemanticMemoryEnabled = true

	memManager := helloagents.NewMemoryManager(memoryConfig)

	// 添加工作记忆
	item1, _ := memManager.AddMemory(ctx, helloagents.MemoryTypeWorking, "用户喜欢编程和技术")
	fmt.Printf("Added working memory: %s\n", item1.ID)

	item2, _ := memManager.AddMemory(ctx, helloagents.MemoryTypeWorking, "用户正在学习 Go 语言")
	fmt.Printf("Added working memory: %s\n", item2.ID)

	// 检索记忆
	memories, _ := memManager.RetrieveMemories(ctx, helloagents.MemoryTypeWorking, "Go", 5)
	fmt.Printf("\nRetrieved %d memories matching 'Go':\n", len(memories))
	for _, m := range memories {
		fmt.Printf("  - %s\n", m.Content)
	}

	// 获取统计信息
	stats, _ := memManager.GetAllStats(ctx)
	fmt.Printf("\nMemory Stats:\n")
	for memType, stat := range stats {
		fmt.Printf("  %s: %d items\n", memType, stat.TotalItems)
	}

	// ==================== RAG 示例 ====================
	fmt.Println("\n=== RAG 示例 ===\n")

	// 创建 RAG 组件
	store := helloagents.NewInMemoryStore()
	embedder := helloagents.NewSimpleEmbedder(384)
	pipeline := helloagents.NewRAGPipeline(store, embedder, nil)

	// 导入文档
	docs := []*helloagents.RAGDocument{
		helloagents.NewRAGDocument("Go 语言是 Google 开发的一种静态类型、编译型编程语言。它具有简洁的语法、高效的并发支持和强大的标准库。").
			WithSource("go-intro").
			WithMetadata("topic", "Go basics"),
		helloagents.NewRAGDocument("Goroutine 是 Go 语言中实现并发的核心机制。它是一种轻量级线程，由 Go 运行时管理。启动一个 goroutine 只需要使用 go 关键字。").
			WithSource("go-concurrency").
			WithMetadata("topic", "concurrency"),
		helloagents.NewRAGDocument("Channel 是 Go 语言中用于 goroutine 之间通信的机制。它可以用来在不同的 goroutine 之间安全地传递数据。").
			WithSource("go-channel").
			WithMetadata("topic", "concurrency"),
	}

	for _, doc := range docs {
		if err := pipeline.Ingest(ctx, doc); err != nil {
			fmt.Printf("Failed to ingest document: %v\n", err)
		}
	}
	fmt.Printf("Ingested %d documents\n", len(docs))

	// 检索相关内容
	query := "Go 语言的并发特性"
	fmt.Printf("\nQuery: %s\n", query)

	results, _ := pipeline.Retrieve(ctx, query)
	fmt.Printf("Retrieved %d relevant chunks:\n", len(results))
	for i, r := range results {
		fmt.Printf("\n%d. (score: %.2f)\n", i+1, r.Score)
		fmt.Printf("   %s\n", truncate(r.Content, 100))
	}

	// 获取格式化的上下文
	ragContext, _ := pipeline.Query(ctx, query)
	fmt.Printf("\n=== RAG Context ===\n%s", truncate(ragContext, 500))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
