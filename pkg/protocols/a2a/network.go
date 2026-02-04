package a2a

import (
	"context"
	"fmt"
	"sync"
)

// Network Agent 网络
// 管理多个 Agent 之间的通信和任务分发
type Network struct {
	// agents 注册的 Agent
	agents map[string]*A2AAgent
	// tasks 任务队列
	tasks map[string]*Task
	// taskQueue 待处理任务队列
	taskQueue chan *Task
	// mutex 保护并发访问
	mutex sync.RWMutex
	// running 是否运行中
	running bool
}

// NewNetwork 创建 Agent 网络
func NewNetwork() *Network {
	return &Network{
		agents:    make(map[string]*A2AAgent),
		tasks:     make(map[string]*Task),
		taskQueue: make(chan *Task, 100),
	}
}

// Register 注册 Agent
func (n *Network) Register(agent *A2AAgent) error {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	if _, exists := n.agents[agent.GetID()]; exists {
		return fmt.Errorf("agent %s already registered", agent.GetID())
	}

	n.agents[agent.GetID()] = agent
	return nil
}

// Unregister 注销 Agent
func (n *Network) Unregister(agentID string) error {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	if _, exists := n.agents[agentID]; !exists {
		return fmt.Errorf("agent %s not found", agentID)
	}

	delete(n.agents, agentID)
	return nil
}

// GetAgent 获取 Agent
func (n *Network) GetAgent(agentID string) (*A2AAgent, bool) {
	n.mutex.RLock()
	defer n.mutex.RUnlock()

	agent, exists := n.agents[agentID]
	return agent, exists
}

// ListAgents 列出所有 Agent
func (n *Network) ListAgents() []*AgentCard {
	n.mutex.RLock()
	defer n.mutex.RUnlock()

	cards := make([]*AgentCard, 0, len(n.agents))
	for _, agent := range n.agents {
		cards = append(cards, agent.ToAgentCard())
	}
	return cards
}

// FindAgentsByCapability 根据能力查找 Agent
func (n *Network) FindAgentsByCapability(capability string) []*A2AAgent {
	n.mutex.RLock()
	defer n.mutex.RUnlock()

	var result []*A2AAgent
	for _, agent := range n.agents {
		if agent.HasCapability(capability) {
			result = append(result, agent)
		}
	}
	return result
}

// SubmitTask 提交任务
func (n *Network) SubmitTask(task *Task) error {
	n.mutex.Lock()
	n.tasks[task.ID] = task
	n.mutex.Unlock()

	// 放入队列
	select {
	case n.taskQueue <- task:
		return nil
	default:
		return fmt.Errorf("task queue is full")
	}
}

// GetTask 获取任务
func (n *Network) GetTask(taskID string) (*Task, bool) {
	n.mutex.RLock()
	defer n.mutex.RUnlock()

	task, exists := n.tasks[taskID]
	return task, exists
}

// Start 启动网络
func (n *Network) Start(ctx context.Context) {
	n.running = true

	go func() {
		for {
			select {
			case <-ctx.Done():
				n.running = false
				return
			case task := <-n.taskQueue:
				go n.processTask(ctx, task)
			}
		}
	}()
}

// processTask 处理任务
func (n *Network) processTask(ctx context.Context, task *Task) {
	// 查找合适的 Agent
	agents := n.FindAgentsByCapability(task.Type)
	if len(agents) == 0 {
		task.Fail(fmt.Sprintf("no agent found for capability: %s", task.Type))
		return
	}

	// 选择第一个可用的 Agent
	agent := agents[0]

	// 执行任务
	if err := agent.ProcessTask(ctx, task); err != nil {
		// 任务已在 ProcessTask 中标记为失败
		return
	}
}

// Stop 停止网络
func (n *Network) Stop() {
	n.running = false
}

// IsRunning 检查是否运行中
func (n *Network) IsRunning() bool {
	return n.running
}

// AgentCount 获取 Agent 数量
func (n *Network) AgentCount() int {
	n.mutex.RLock()
	defer n.mutex.RUnlock()
	return len(n.agents)
}

// TaskCount 获取任务数量
func (n *Network) TaskCount() int {
	n.mutex.RLock()
	defer n.mutex.RUnlock()
	return len(n.tasks)
}

// Broadcast 广播消息给所有 Agent
func (n *Network) Broadcast(from string, content string) []*Message {
	n.mutex.RLock()
	defer n.mutex.RUnlock()

	messages := make([]*Message, 0, len(n.agents))
	for agentID := range n.agents {
		if agentID != from {
			msg := NewMessage(MessageTypeNotify, from, agentID, content)
			messages = append(messages, msg)
		}
	}
	return messages
}

// SendMessage 发送消息
func (n *Network) SendMessage(msg *Message) error {
	_, exists := n.GetAgent(msg.To)
	if !exists {
		return fmt.Errorf("target agent %s not found", msg.To)
	}

	// TODO: 实现实际的消息传递
	// 这里只是简单的验证

	return nil
}
