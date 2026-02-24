package configs

var (
	anthropicAPIKey   string
	siliconFlowAPIKey string
)

// SetAnthropicAPIKey 设置 Anthropic API Key
func SetAnthropicAPIKey(key string) { anthropicAPIKey = key }

// GetAnthropicAPIKey 获取 Anthropic API Key
func GetAnthropicAPIKey() string { return anthropicAPIKey }

// SetSiliconFlowAPIKey 设置 SiliconFlow API Key
func SetSiliconFlowAPIKey(key string) { siliconFlowAPIKey = key }

// GetSiliconFlowAPIKey 获取 SiliconFlow API Key
func GetSiliconFlowAPIKey() string { return siliconFlowAPIKey }
