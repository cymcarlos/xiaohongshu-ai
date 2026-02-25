package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/sirupsen/logrus"
)

// ClaudeClient Claude API 客户端
type ClaudeClient struct {
	client *anthropic.Client
}

// NewClaudeClient 创建 Claude 客户端，支持自定义 base URL
func NewClaudeClient(apiKey string, baseURL string) *ClaudeClient {
	opts := []option.RequestOption{option.WithAPIKey(apiKey)}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}
	client := anthropic.NewClient(opts...)
	return &ClaudeClient{client: &client}
}

// GenerateContent 调用 Claude 生成小红书文案
func (c *ClaudeClient) GenerateContent(ctx context.Context, req *GenerateContentRequest) (*GenerateContentResponse, error) {
	userPrompt := buildUserPrompt(req.Topic, req.Style, req.References)

	logrus.Infof("Claude: 生成文案 - 主题: %s, 风格: %s", req.Topic, req.Style)

	resp, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_0,
		MaxTokens: 2048,
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt)),
		},
	})
	if err != nil {
		logrus.Errorf("Claude: API调用失败: %v", err)
		return nil, err
	}

	logrus.Infof("Claude: 响应 StopReason=%s, ContentBlocks=%d", resp.StopReason, len(resp.Content))

	// 提取文本内容
	var text string
	for i, block := range resp.Content {
		logrus.Infof("Claude: Block[%d] Type=%s, Text长度=%d", i, block.Type, len(block.Text))
		if block.Type == "text" {
			text = block.Text
			break
		}
	}

	if text == "" {
		return nil, fmt.Errorf("Claude 未返回文本内容")
	}

	// 从响应中提取 JSON（Claude 可能返回额外文本）
	jsonStr := extractJSON(text)
	if jsonStr == "" {
		logrus.Errorf("Claude: 无法提取JSON, 原始响应: %s", text)
		return nil, fmt.Errorf("Claude 响应中未找到有效 JSON")
	}

	// 解析 JSON 响应
	var result GenerateContentResponse
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		logrus.Errorf("Claude: JSON解析失败, 提取内容: %s", jsonStr)
		return nil, err
	}

	return &result, nil
}

// extractJSON 从文本中提取第一个完整的 JSON 对象
func extractJSON(text string) string {
	start := strings.Index(text, "{")
	if start == -1 {
		return ""
	}
	depth := 0
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return text[start : i+1]
			}
		}
	}
	return ""
}
