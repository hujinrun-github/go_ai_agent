# HelloAgents Go

一个专为学习和教学设计的 Go 语言多智能体框架，基于 OpenAI 原生 API 构建。

## 核心设计理念

> **"除了核心的 Agent 类，一切皆为 Tools"**
> 
> Memory、RAG、MCP 等模块都被统一抽象为工具，简化了整体架构并提高了可扩展性。

## 特性

- 🤖 **多种 Agent 范式** - 支持 Simple、ReAct、Reflection、PlanAndSolve 等多种 Agent 模式
- 🔧 **统一工具系统** - 工具接口标准化，支持工具链和并行执行
- 🧠 **多层记忆系统** - 工作记忆、情景记忆、语义记忆
- 📚 **RAG 支持** - 内置文档分块、嵌入和检索能力
- 🌐 **多协议支持** - MCP (Model Context Protocol)、A2A (Agent-to-Agent)
- 🔌 **多 LLM 支持** - 兼容 OpenAI、DeepSeek、通义千问、Kimi、智谱AI 等

## 安装

```bash
go get github.com/go-ai-agent/helloagents
```

## 快速开始

### 简单对话

```go
package main

import (
    "context"
    "fmt"
    
    "github.com/go-ai-agent/helloagents"
)

func main() {
    // 创建 LLM（自动从环境变量读取配置）
    llm, _ := helloagents.NewLLM(nil)

    // 创建简单 Agent
    agent := helloagents.NewSimpleAgent(
        "assistant",
        llm,
        helloagents.WithSystemPrompt("你是一个有用的AI助手"),
    )

    // 对话
    response, _ := agent.Run(context.Background(), "你好！")
    fmt.Println(response)
}
```

### 使用工具

```go
// 创建工具
calculator := helloagents.NewCalculatorTool()
searchTool := helloagents.NewSearchTool()

// 创建 ReAct Agent（带工具）
agent := helloagents.NewReActAgent(
    "react-assistant",
    llm,
    helloagents.WithTools(calculator, searchTool),
    helloagents.WithVerbose(true),
)

response, _ := agent.Run(ctx, "计算 15 * 8 + 42 的结果")
```

### 自定义工具

```go
// 使用构建器创建工具
tool := helloagents.NewToolBuilder("my_tool").
    WithDescription("我的自定义工具").
    WithParameter("input", "string", "输入参数", true).
    WithExecutor(func(ctx context.Context, args map[string]interface{}) (string, error) {
        input := args["input"].(string)
        return "处理结果: " + input, nil
    }).
    Build()

// 或使用函数快捷方式
tool := helloagents.FunctionTool("echo", "回显输入", 
    func(ctx context.Context, args map[string]interface{}) (string, error) {
        return fmt.Sprintf("%v", args), nil
    })
```

### 记忆系统

```go
// 创建记忆管理器
memManager := helloagents.NewMemoryManager(nil)

// 添加记忆
memManager.AddMemory(ctx, helloagents.MemoryTypeWorking, "用户喜欢编程")

// 检索记忆
memories, _ := memManager.RetrieveAll(ctx, "编程", 5)
```

### RAG 检索增强

```go
// 创建 RAG 流水线
store := helloagents.NewInMemoryStore()
embedder := helloagents.NewSimpleEmbedder(384)
pipeline := helloagents.NewRAGPipeline(store, embedder, nil)

// 导入文档
doc := helloagents.NewRAGDocument("Go 语言是一种高效的编程语言...")
pipeline.Ingest(ctx, doc)

// 检索相关内容
results, _ := pipeline.Retrieve(ctx, "Go 语言特点")
```

## 架构概览

```
┌─────────────────────────────────────────────────────────────────────┐
│                        HelloAgents Framework                         │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                      Application Layer                       │    │
│  │              examples/simple_chat, react_agent, ...          │    │
│  └─────────────────────────────────────────────────────────────┘    │
│                                  │                                   │
│                                  ▼                                   │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                       Agent Layer                            │    │
│  │    SimpleAgent │ ReActAgent │ ReflectionAgent │ PlanSolve   │    │
│  └─────────────────────────────────────────────────────────────┘    │
│                                  │                                   │
│       ┌──────────────────────────┼──────────────────────────┐       │
│       │                          │                          │       │
│       ▼                          ▼                          ▼       │
│  ┌──────────┐            ┌──────────┐            ┌──────────┐       │
│  │  Core    │            │  Tools   │            │  Memory  │       │
│  │  LLM     │◄──────────►│ Registry │◄──────────►│ Manager  │       │
│  │  Config  │            │ Chain    │            │ Working  │       │
│  │  Message │            │ Builtin  │            │ Semantic │       │
│  └──────────┘            └──────────┘            └──────────┘       │
│       │                          │                      │           │
│       └──────────────────────────┼──────────────────────┘           │
│                                  │                                   │
│       ┌──────────────────────────┼──────────────────────────┐       │
│       │                          │                          │       │
│       ▼                          ▼                          ▼       │
│  ┌──────────┐            ┌──────────┐            ┌──────────┐       │
│  │Protocols │            │ Context  │            │   RAG    │       │
│  │ MCP/A2A  │            │ Builder  │            │ Pipeline │       │
│  └──────────┘            └──────────┘            └──────────┘       │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

## 目录结构

```
helloagents/
├── helloagents.go           # 包入口，导出主要组件
├── pkg/
│   ├── core/                # 核心组件
│   │   ├── agent.go         # Agent 接口和基类
│   │   ├── llm.go           # LLM 统一接口
│   │   ├── config.go        # 配置管理
│   │   ├── message.go       # 消息数据结构
│   │   ├── tool.go          # 工具接口
│   │   └── errors.go        # 错误定义
│   │
│   ├── agents/              # Agent 实现
│   │   ├── simple_agent.go  # 简单 Agent
│   │   ├── react_agent.go   # ReAct Agent
│   │   ├── reflection_agent.go
│   │   ├── plan_solve_agent.go
│   │   └── function_call_agent.go
│   │
│   ├── tools/               # 工具系统
│   │   ├── registry.go      # 工具注册中心
│   │   ├── chain.go         # 工具链
│   │   └── builtin/         # 内置工具
│   │
│   ├── memory/              # 记忆系统
│   │   ├── base.go          # 记忆接口
│   │   ├── manager.go       # 记忆管理器
│   │   ├── working.go       # 工作记忆
│   │   ├── episodic.go      # 情景记忆
│   │   └── semantic.go      # 语义记忆
│   │
│   ├── context/             # 上下文工程
│   │   └── builder.go       # 上下文构建器
│   │
│   ├── rag/                 # RAG 检索增强
│   │   ├── document.go      # 文档处理
│   │   ├── store.go         # 文档存储
│   │   └── pipeline.go      # RAG 流水线
│   │
│   └── protocols/           # 通信协议
│       ├── mcp/             # MCP 协议
│       └── a2a/             # A2A 协议
│
└── examples/                # 示例代码
    ├── simple_chat/
    ├── react_agent/
    ├── memory_rag/
    └── multi_agent/
```

## Agent 类型

| Agent | 描述 | 适用场景 |
|-------|------|----------|
| SimpleAgent | 基础对话 Agent | 简单问答、对话 |
| ReActAgent | 推理+行动 Agent | 需要工具调用的复杂任务 |
| ReflectionAgent | 自我反思 Agent | 需要高质量输出的任务 |
| PlanAndSolveAgent | 规划执行 Agent | 多步骤复杂任务 |
| FunctionCallAgent | 原生函数调用 Agent | OpenAI 工具调用 |

## 配置

### 环境变量

```bash
# OpenAI 配置
export OPENAI_API_KEY="your-api-key"
export OPENAI_BASE_URL="https://api.openai.com/v1"  # 可选

# 其他 Provider
export OPENAI_BASE_URL="https://api.deepseek.com/v1"  # DeepSeek
export OPENAI_BASE_URL="https://dashscope.aliyuncs.com/compatible-mode/v1"  # 通义千问
```

### 代码配置

```go
config := helloagents.NewLLMConfig().
    WithProvider(helloagents.ProviderDeepSeek).
    WithModel("deepseek-chat").
    WithAPIKey("your-api-key").
    WithTemperature(0.7)

llm, _ := helloagents.NewLLM(config)
```

## 示例

查看 `examples/` 目录获取更多示例：

- `simple_chat/` - 简单对话
- `react_agent/` - ReAct Agent 与工具使用
- `memory_rag/` - 记忆系统和 RAG
- `multi_agent/` - 多 Agent 协作

## 许可证

CC-BY-NC-SA-4.0

## 贡献

欢迎提交 Issue 和 Pull Request！
