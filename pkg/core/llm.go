package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	openai "github.com/sashabaranov/go-openai"
)

// LLM 定义大语言模型接口
type LLM interface {
	// Invoke 非流式调用
	Invoke(ctx context.Context, messages []*Message) (*Message, error)
	// InvokeWithTools 带工具调用的非流式调用
	InvokeWithTools(ctx context.Context, messages []*Message, tools []Tool) (*Message, error)
	// Stream 流式调用
	Stream(ctx context.Context, messages []*Message) (<-chan string, <-chan error)
	// GetConfig 获取配置
	GetConfig() *LLMConfig
}

// HelloAgentsLLM 实现 LLM 接口的统一客户端
type HelloAgentsLLM struct {
	config *LLMConfig
	client *openai.Client
}

// NewLLM 创建新的 LLM 实例
func NewLLM(config *LLMConfig) (*HelloAgentsLLM, error) {
	if config == nil {
		config = NewLLMConfig()
	}

	// 自动检测提供商
	if config.Provider == "" {
		config.Provider = DetectProvider(config.Model)
	}

	// 从环境变量获取 API Key
	if config.APIKey == "" {
		config.APIKey = os.Getenv("OPENAI_API_KEY")
	}

	// 获取 BaseURL
	if config.BaseURL == "" {
		config.BaseURL = os.Getenv("OPENAI_BASE_URL")
		if config.BaseURL == "" {
			config.BaseURL = GetProviderBaseURL(config.Provider)
		}
	}

	if config.APIKey == "" {
		return nil, ErrLLMNotConfigured
	}

	// 创建 OpenAI 客户端配置
	clientConfig := openai.DefaultConfig(config.APIKey)
	clientConfig.BaseURL = config.BaseURL

	return &HelloAgentsLLM{
		config: config,
		client: openai.NewClientWithConfig(clientConfig),
	}, nil
}

// NewLLMWithModel 使用模型名称创建 LLM
func NewLLMWithModel(model string) (*HelloAgentsLLM, error) {
	config := NewLLMConfig().WithModel(model)
	return NewLLM(config)
}

// Invoke 非流式调用 LLM
func (l *HelloAgentsLLM) Invoke(ctx context.Context, messages []*Message) (*Message, error) {
	return l.InvokeWithTools(ctx, messages, nil)
}

// InvokeWithTools 带工具调用的非流式调用
func (l *HelloAgentsLLM) InvokeWithTools(ctx context.Context, messages []*Message, tools []Tool) (*Message, error) {
	req := l.buildRequest(messages, tools)

	resp, err := l.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, NewLLMError(string(l.config.Provider), l.config.Model, err)
	}

	if len(resp.Choices) == 0 {
		return nil, NewLLMError(string(l.config.Provider), l.config.Model, errors.New("no response choices"))
	}

	return l.parseResponse(&resp.Choices[0].Message), nil
}

// Stream 流式调用 LLM
func (l *HelloAgentsLLM) Stream(ctx context.Context, messages []*Message) (<-chan string, <-chan error) {
	contentChan := make(chan string)
	errChan := make(chan error, 1)

	go func() {
		defer close(contentChan)
		defer close(errChan)

		req := l.buildRequest(messages, nil)
		req.Stream = true

		stream, err := l.client.CreateChatCompletionStream(ctx, req)
		if err != nil {
			errChan <- NewLLMError(string(l.config.Provider), l.config.Model, err)
			return
		}
		defer stream.Close()

		for {
			response, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				errChan <- NewLLMError(string(l.config.Provider), l.config.Model, err)
				return
			}

			if len(response.Choices) > 0 {
				delta := response.Choices[0].Delta.Content
				if delta != "" {
					contentChan <- delta
				}
			}
		}
	}()

	return contentChan, errChan
}

// GetConfig 获取配置
func (l *HelloAgentsLLM) GetConfig() *LLMConfig {
	return l.config
}

// buildRequest 构建请求
func (l *HelloAgentsLLM) buildRequest(messages []*Message, tools []Tool) openai.ChatCompletionRequest {
	// 转换消息格式
	openaiMessages := make([]openai.ChatCompletionMessage, len(messages))
	for i, msg := range messages {
		openaiMessages[i] = l.convertMessage(msg)
	}

	req := openai.ChatCompletionRequest{
		Model:       l.config.Model,
		Messages:    openaiMessages,
		Temperature: l.config.Temperature,
		MaxTokens:   l.config.MaxTokens,
		TopP:        l.config.TopP,
	}

	// 添加工具
	if len(tools) > 0 {
		req.Tools = make([]openai.Tool, len(tools))
		for i, tool := range tools {
			req.Tools[i] = openai.Tool{
				Type:     openai.ToolTypeFunction,
				Function: tool.ToOpenAIFunction(),
			}
		}
	}

	return req
}

// convertMessage 转换消息格式
func (l *HelloAgentsLLM) convertMessage(msg *Message) openai.ChatCompletionMessage {
	openaiMsg := openai.ChatCompletionMessage{
		Role:    string(msg.Role),
		Content: msg.Content,
	}

	if msg.Name != "" {
		openaiMsg.Name = msg.Name
	}

	if msg.ToolCallID != "" {
		openaiMsg.ToolCallID = msg.ToolCallID
	}

	// 转换工具调用
	if len(msg.ToolCalls) > 0 {
		openaiMsg.ToolCalls = make([]openai.ToolCall, len(msg.ToolCalls))
		for i, tc := range msg.ToolCalls {
			openaiMsg.ToolCalls[i] = openai.ToolCall{
				ID:   tc.ID,
				Type: openai.ToolType(tc.Type),
				Function: openai.FunctionCall{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			}
		}
	}

	return openaiMsg
}

// parseResponse 解析响应
func (l *HelloAgentsLLM) parseResponse(resp *openai.ChatCompletionMessage) *Message {
	msg := NewAssistantMessage(resp.Content)

	// 解析工具调用
	if len(resp.ToolCalls) > 0 {
		toolCalls := make([]ToolCall, len(resp.ToolCalls))
		for i, tc := range resp.ToolCalls {
			toolCalls[i] = ToolCall{
				ID:   tc.ID,
				Type: string(tc.Type),
				Function: FunctionCall{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			}
		}
		msg.ToolCalls = toolCalls
	}

	return msg
}

// Think 流式思考（返回迭代器风格）
func (l *HelloAgentsLLM) Think(ctx context.Context, messages []*Message) *ThinkIterator {
	contentChan, errChan := l.Stream(ctx, messages)
	return &ThinkIterator{
		contentChan: contentChan,
		errChan:     errChan,
	}
}

// ThinkIterator 思考迭代器
type ThinkIterator struct {
	contentChan <-chan string
	errChan     <-chan error
	content     string
	err         error
	done        bool
}

// Next 获取下一个内容片段
func (it *ThinkIterator) Next() bool {
	if it.done {
		return false
	}

	select {
	case content, ok := <-it.contentChan:
		if !ok {
			it.done = true
			return false
		}
		it.content = content
		return true
	case err, ok := <-it.errChan:
		if ok && err != nil {
			it.err = err
		}
		it.done = true
		return false
	}
}

// Content 获取当前内容
func (it *ThinkIterator) Content() string {
	return it.content
}

// Error 获取错误
func (it *ThinkIterator) Error() error {
	return it.err
}

// Collect 收集所有内容
func (it *ThinkIterator) Collect() (string, error) {
	var result string
	for it.Next() {
		result += it.Content()
	}
	if it.err != nil {
		return result, it.err
	}
	return result, nil
}

// String 实现 Stringer 接口
func (l *HelloAgentsLLM) String() string {
	return fmt.Sprintf("HelloAgentsLLM(provider=%s, model=%s)", l.config.Provider, l.config.Model)
}
