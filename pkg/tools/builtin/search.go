package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/go-ai-agent/helloagents/pkg/core"
)

// SearchTool 搜索工具
type SearchTool struct {
	*core.BaseTool
	apiKey     string
	searchType string
	client     *http.Client
}

// SearchOption 搜索工具选项
type SearchOption func(*SearchTool)

// WithSearchAPIKey 设置 API Key
func WithSearchAPIKey(key string) SearchOption {
	return func(t *SearchTool) {
		t.apiKey = key
	}
}

// WithSearchType 设置搜索类型
func WithSearchType(searchType string) SearchOption {
	return func(t *SearchTool) {
		t.searchType = searchType
	}
}

// NewSearchTool 创建搜索工具
func NewSearchTool(opts ...SearchOption) *SearchTool {
	tool := &SearchTool{
		BaseTool: &core.BaseTool{
			Name:        "web_search",
			Description: "在互联网上搜索信息。适用于查找实时信息、新闻、事实等。",
			Parameters: core.ToolParameters{
				Type: "object",
				Properties: map[string]core.ParameterProperty{
					"query": {
						Type:        "string",
						Description: "搜索查询词",
					},
					"num_results": {
						Type:        "integer",
						Description: "返回结果数量，默认 5",
						Default:     5,
					},
				},
				Required: []string{"query"},
			},
		},
		searchType: "duckduckgo", // 默认使用 DuckDuckGo
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	for _, opt := range opts {
		opt(tool)
	}

	tool.ExecuteFunc = tool.search
	return tool
}

// search 执行搜索
func (t *SearchTool) search(ctx context.Context, args map[string]interface{}) (string, error) {
	query, ok := args["query"].(string)
	if !ok {
		return "", fmt.Errorf("query must be a string")
	}

	numResults := 5
	if n, ok := args["num_results"].(float64); ok {
		numResults = int(n)
	}

	switch t.searchType {
	case "tavily":
		return t.searchTavily(ctx, query, numResults)
	case "duckduckgo":
		return t.searchDuckDuckGo(ctx, query, numResults)
	default:
		return t.searchDuckDuckGo(ctx, query, numResults)
	}
}

// searchDuckDuckGo 使用 DuckDuckGo 搜索
func (t *SearchTool) searchDuckDuckGo(ctx context.Context, query string, numResults int) (string, error) {
	// DuckDuckGo Instant Answer API
	apiURL := fmt.Sprintf("https://api.duckduckgo.com/?q=%s&format=json&no_html=1&skip_disambig=1",
		url.QueryEscape(query))

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Abstract     string `json:"Abstract"`
		AbstractText string `json:"AbstractText"`
		RelatedTopics []struct {
			Text string `json:"Text"`
			URL  string `json:"FirstURL"`
		} `json:"RelatedTopics"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	// 构建搜索结果
	var searchResults []map[string]string

	if result.AbstractText != "" {
		searchResults = append(searchResults, map[string]string{
			"title":   "Summary",
			"content": result.AbstractText,
		})
	}

	for i, topic := range result.RelatedTopics {
		if i >= numResults {
			break
		}
		if topic.Text != "" {
			searchResults = append(searchResults, map[string]string{
				"title":   fmt.Sprintf("Related %d", i+1),
				"content": topic.Text,
				"url":     topic.URL,
			})
		}
	}

	if len(searchResults) == 0 {
		return fmt.Sprintf("No results found for query: %s", query), nil
	}

	output, _ := json.MarshalIndent(searchResults, "", "  ")
	return string(output), nil
}

// searchTavily 使用 Tavily 搜索
func (t *SearchTool) searchTavily(ctx context.Context, query string, numResults int) (string, error) {
	if t.apiKey == "" {
		return "", fmt.Errorf("Tavily API key not configured")
	}

	apiURL := "https://api.tavily.com/search"

	requestBody := map[string]interface{}{
		"api_key":            t.apiKey,
		"query":              query,
		"max_results":        numResults,
		"include_answer":     true,
		"include_raw_content": false,
	}

	bodyBytes, _ := json.Marshal(requestBody)

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, 
		http.NoBody)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 重新创建带 body 的请求
	req, _ = http.NewRequestWithContext(ctx, "POST", apiURL, 
		nil)
	req.Header.Set("Content-Type", "application/json")
	req.Body = http.NoBody
	
	// 使用 bytes.Reader 作为 body
	req, err = http.NewRequestWithContext(ctx, "POST", apiURL, 
		newBytesReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Answer  string `json:"answer"`
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	output, _ := json.MarshalIndent(result, "", "  ")
	return string(output), nil
}

// bytesReader 简单的 bytes reader
type bytesReader struct {
	data []byte
	pos  int
}

func newBytesReader(data []byte) *bytesReader {
	return &bytesReader{data: data}
}

func (r *bytesReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, fmt.Errorf("EOF")
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

func (r *bytesReader) Close() error {
	return nil
}
