// Package tools 提供工具管理和内置工具实现
package tools

import (
	"context"
	"fmt"
	"sync"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// Registry 工具注册中心
// 管理所有工具的注册、获取和执行
type Registry struct {
	tools   map[string]core.Tool
	mutex   sync.RWMutex
	verbose bool
}

// NewRegistry 创建新的工具注册中心
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]core.Tool),
	}
}

// Register 注册工具
func (r *Registry) Register(tool core.Tool) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	name := tool.GetName()
	if _, exists := r.tools[name]; exists {
		return fmt.Errorf("tool %s already registered", name)
	}

	r.tools[name] = tool

	// 如果工具可展开，注册展开后的工具
	if tool.IsExpandable() {
		for _, expandedTool := range tool.GetExpandedTools() {
			expandedName := expandedTool.GetName()
			r.tools[expandedName] = expandedTool
		}
	}

	return nil
}

// RegisterAll 批量注册工具
func (r *Registry) RegisterAll(tools ...core.Tool) error {
	for _, tool := range tools {
		if err := r.Register(tool); err != nil {
			return err
		}
	}
	return nil
}

// Unregister 注销工具
func (r *Registry) Unregister(name string) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.tools[name]; !exists {
		return false
	}
	delete(r.tools, name)
	return true
}

// Get 获取工具
func (r *Registry) Get(name string) (core.Tool, bool) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	tool, exists := r.tools[name]
	return tool, exists
}

// Has 检查工具是否存在
func (r *Registry) Has(name string) bool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	_, exists := r.tools[name]
	return exists
}

// Execute 执行指定工具
func (r *Registry) Execute(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	tool, exists := r.Get(name)
	if !exists {
		return "", core.NewToolError(name, core.ErrToolNotFound)
	}

	result, err := tool.Execute(ctx, args)
	if err != nil {
		return "", core.NewToolError(name, err)
	}

	return result, nil
}

// List 列出所有工具
func (r *Registry) List() []core.Tool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	tools := make([]core.Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// Names 获取所有工具名称
func (r *Registry) Names() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

// Count 获取工具数量
func (r *Registry) Count() int {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return len(r.tools)
}

// Clear 清空所有工具
func (r *Registry) Clear() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.tools = make(map[string]core.Tool)
}

// ToOpenAITools 转换为 OpenAI Tools 格式
func (r *Registry) ToOpenAITools() []core.Tool {
	return r.List()
}

// SetVerbose 设置详细日志模式
func (r *Registry) SetVerbose(verbose bool) {
	r.verbose = verbose
}

// GlobalRegistry 全局工具注册中心
var GlobalRegistry = NewRegistry()

// Register 注册工具到全局注册中心
func Register(tool core.Tool) error {
	return GlobalRegistry.Register(tool)
}

// Get 从全局注册中心获取工具
func Get(name string) (core.Tool, bool) {
	return GlobalRegistry.Get(name)
}

// Execute 使用全局注册中心执行工具
func Execute(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	return GlobalRegistry.Execute(ctx, name, args)
}
