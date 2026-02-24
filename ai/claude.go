package ai

import (
	"context"
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/sirupsen/logrus"
)

// ClaudeClient Claude API 客户端
type ClaudeClient struct {
	client *anthropic.Client
}

// NewClaudeClient 创建 Claude 客户端
func NewClaudeClient(apiKey string) *ClaudeClient {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))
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
		return nil, err
	}

	// 提取文本内容
	var text string
	for _, block := range resp.Content {
		if block.Type == "text" {
			text = block.Text
			break
		}
	}

	// 解析 JSON 响应
	var result GenerateContentResponse
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		logrus.Errorf("Claude: JSON解析失败, 原始响应: %s", text)
		return nil, err
	}

	return &result, nil
}
