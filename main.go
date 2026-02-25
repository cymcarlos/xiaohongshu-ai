package main

import (
	"flag"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/ai"
	"github.com/xpzouying/xiaohongshu-mcp/configs"
)

func main() {
	var (
		headless       bool
		binPath        string // 浏览器二进制文件路径
		port           string
		anthropicKey   string
		anthropicURL   string
		siliconFlowKey string
	)
	flag.BoolVar(&headless, "headless", true, "是否无头模式")
	flag.StringVar(&binPath, "bin", "", "浏览器二进制文件路径")
	flag.StringVar(&port, "port", ":18060", "端口")
	flag.StringVar(&anthropicKey, "anthropic-key", "", "Anthropic API Key")
	flag.StringVar(&anthropicURL, "anthropic-url", "", "Anthropic API Base URL")
	flag.StringVar(&siliconFlowKey, "siliconflow-key", "", "SiliconFlow API Key")
	flag.Parse()

	if len(binPath) == 0 {
		binPath = os.Getenv("ROD_BROWSER_BIN")
	}
	if anthropicKey == "" {
		anthropicKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if anthropicKey == "" {
		anthropicKey = os.Getenv("ANTHROPIC_AUTH_TOKEN")
	}
	if anthropicURL == "" {
		anthropicURL = os.Getenv("ANTHROPIC_BASE_URL")
	}
	if siliconFlowKey == "" {
		siliconFlowKey = os.Getenv("SILICONFLOW_API_KEY")
	}

	configs.InitHeadless(headless)
	configs.SetBinPath(binPath)
	configs.SetAnthropicAPIKey(anthropicKey)
	configs.SetSiliconFlowAPIKey(siliconFlowKey)

	// 初始化服务
	xiaohongshuService := NewXiaohongshuService()

	// 注入 AI 客户端
	if anthropicKey != "" {
		xiaohongshuService.claudeClient = ai.NewClaudeClient(anthropicKey, anthropicURL)
		logrus.Info("Claude AI 客户端已初始化")
	}
	if siliconFlowKey != "" {
		xiaohongshuService.siliconFlowClient = ai.NewSiliconFlowClient(siliconFlowKey)
		logrus.Info("SiliconFlow 客户端已初始化")
	}

	// 创建并启动应用服务器
	appServer := NewAppServer(xiaohongshuService)
	if err := appServer.Start(port); err != nil {
		logrus.Fatalf("failed to run server: %v", err)
	}
}
