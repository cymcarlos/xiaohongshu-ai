package ai

// ContentStyle 内容风格
type ContentStyle string

const (
	StyleSeedGrass ContentStyle = "种草"
	StyleReview    ContentStyle = "测评"
	StyleTutorial  ContentStyle = "教程"
	StyleDaily     ContentStyle = "日常"
	StyleGuide     ContentStyle = "攻略"
)

// Reference 参考笔记
type Reference struct {
	Title string `json:"title"`
}

// GenerateContentRequest 生成文案请求
type GenerateContentRequest struct {
	Topic      string       `json:"topic"`
	Style      ContentStyle `json:"style"`
	References []Reference  `json:"references,omitempty"`
}

// GenerateContentResponse 生成文案响应
type GenerateContentResponse struct {
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	Tags         []string `json:"tags"`
	ImagePrompts []string `json:"image_prompts"`
}

// GenerateImagesRequest 生成配图请求
type GenerateImagesRequest struct {
	Prompts []string `json:"prompts"`
}

// GenerateImagesResponse 生成配图响应
type GenerateImagesResponse struct {
	ImagePaths []string `json:"image_paths"`
}

// AutoPublishRequest 自动发布请求
type AutoPublishRequest struct {
	Topic      string       `json:"topic"`
	Style      ContentStyle `json:"style"`
	ImageCount int          `json:"image_count"`
	ScheduleAt string       `json:"schedule_at,omitempty"`
}

// AutoPublishResponse 自动发布响应
type AutoPublishResponse struct {
	GeneratedContent *GenerateContentResponse `json:"generated_content"`
	ImagePaths       []string                 `json:"image_paths"`
	PublishResult    any                      `json:"publish_result"`
}
