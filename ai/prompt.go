package ai

import (
	"fmt"
	"strings"
)

const systemPrompt = `你是一位专业的小红书内容创作者。请根据用户提供的主题和风格，生成一篇小红书笔记。

要求：
1. 标题：使用emoji开头，控制在20字以内，吸引眼球
2. 正文：200-500字，口语化、有感染力，适当使用emoji
3. 标签：生成3-5个相关话题标签，不带#号
4. 图片提示词：生成1-3个英文图片生成提示词(image prompt)，用于AI生图，要求描述具体场景、风格、色调

请严格按照以下JSON格式返回，不要包含任何其他内容：
{
  "title": "标题",
  "content": "正文内容",
  "tags": ["标签1", "标签2", "标签3"],
  "image_prompts": ["english prompt 1", "english prompt 2"]
}`

// buildUserPrompt 拼接用户提示词
func buildUserPrompt(topic string, style ContentStyle, refs []Reference) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("主题：%s\n", topic))
	sb.WriteString(fmt.Sprintf("风格：%s\n", string(style)))

	if len(refs) > 0 {
		sb.WriteString("\n参考笔记标题：\n")
		for i, ref := range refs {
			sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, ref.Title))
		}
	}

	return sb.String()
}
