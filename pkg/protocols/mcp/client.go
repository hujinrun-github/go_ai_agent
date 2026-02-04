// Package mcp 提供 MCP (Model Context Protocol) 协议实现
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// Client MCP 客户端
// 用于连接和调用外部 MCP 服务器提供的工具
type Client struct {
	// serverURL 服务器地址
	serverURL string
	// tools 可用工具列表
	tools map[string]*MCPTool
	// connected 是否已连接
	connected bool
	// mutex 保护并发访问
	mutex sync.RWMutex
}

// MCPTool MCP 工具
type MCPTool struct {
	*core.BaseTool
	client *Client
}

// NewClient 创建 MCP 客户端
func NewClient(serverURL string) *Client {
	return &Client{
		serverURL: serverURL,
		tools:     make(map[string]*MCPTool),
	}
}

// Connect 连接到 MCP 服务器
func (c *Client) Connect(ctx context.Context) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// TODO: 实现实际的 MCP 协议连接
	// 这里是简化实现，实际需要：
	// 1. 建立 stdio 或 HTTP 连接
	// 2. 发送 initialize 请求
	// 3. 获取服务器能力
	// 4. 获取可用工具列表

	c.connected = true
	return nil
}

// Disconnect 断开连接
func (c *Client) Disconnect() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.connected = false
	c.tools = make(map[string]*MCPTool)
	return nil
}

// IsConnected 检查是否已连接
func (c *Client) IsConnected() bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.connected
}

// ListTools 获取可用工具列表
func (c *Client) ListTools() []core.Tool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	tools := make([]core.Tool, 0, len(c.tools))
	for _, tool := range c.tools {
		tools = append(tools, tool)
	}
	return tools
}

// GetTool 获取指定工具
func (c *Client) GetTool(name string) (core.Tool, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	tool, exists := c.tools[name]
	return tool, exists
}

// CallTool 调用工具
func (c *Client) CallTool(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	if !c.IsConnected() {
		return "", fmt.Errorf("not connected to MCP server")
	}

	tool, exists := c.GetTool(name)
	if !exists {
		return "", core.NewToolError(name, core.ErrToolNotFound)
	}

	return tool.Execute(ctx, args)
}

// RegisterTool 注册工具（用于测试或模拟）
func (c *Client) RegisterTool(name, description string, params core.ToolParameters, executor func(ctx context.Context, args map[string]interface{}) (string, error)) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	tool := &MCPTool{
		BaseTool: &core.BaseTool{
			Name:        name,
			Description: description,
			Parameters:  params,
			ExecuteFunc: executor,
		},
		client: c,
	}
	c.tools[name] = tool
}

// MCPRequest MCP 请求
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// MCPResponse MCP 响应
type MCPResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *MCPError       `json:"error,omitempty"`
}

// MCPError MCP 错误
type MCPError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ToolInfo 工具信息
type ToolInfo struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// ServerCapabilities 服务器能力
type ServerCapabilities struct {
	Tools     bool `json:"tools,omitempty"`
	Resources bool `json:"resources,omitempty"`
	Prompts   bool `json:"prompts,omitempty"`
}
