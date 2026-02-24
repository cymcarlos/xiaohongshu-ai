package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/configs"
)

const (
	siliconFlowAPI   = "https://api.siliconflow.cn/v1/images/generations"
	siliconFlowModel = "black-forest-labs/FLUX.1-schnell"
)

// SiliconFlowClient SiliconFlow 图片生成客户端
type SiliconFlowClient struct {
	apiKey     string
	httpClient *http.Client
}

// NewSiliconFlowClient 创建 SiliconFlow 客户端
func NewSiliconFlowClient(apiKey string) *SiliconFlowClient {
	return &SiliconFlowClient{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

// siliconFlowRequest 请求体
type siliconFlowRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

// siliconFlowResponse 响应体
type siliconFlowResponse struct {
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
}

// GenerateImages 并发生成多张图片并下载到本地
func (c *SiliconFlowClient) GenerateImages(ctx context.Context, prompts []string) ([]string, error) {
	// 确保图片目录存在
	imgDir := configs.GetImagesPath()
	if err := os.MkdirAll(imgDir, 0755); err != nil {
		return nil, fmt.Errorf("创建图片目录失败: %w", err)
	}

	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		paths = make([]string, len(prompts))
		errCh = make(chan error, len(prompts))
	)

	for i, prompt := range prompts {
		wg.Add(1)
		go func(idx int, p string) {
			defer wg.Done()

			path, err := c.generateOne(ctx, p, imgDir, idx)
			if err != nil {
				errCh <- fmt.Errorf("图片%d生成失败: %w", idx+1, err)
				return
			}

			mu.Lock()
			paths[idx] = path
			mu.Unlock()
		}(i, prompt)
	}

	wg.Wait()
	close(errCh)

	// 返回第一个错误
	if err, ok := <-errCh; ok {
		return nil, err
	}

	return paths, nil
}

// generateOne 生成单张图片并下载
func (c *SiliconFlowClient) generateOne(ctx context.Context, prompt, imgDir string, idx int) (string, error) {
	logrus.Infof("SiliconFlow: 生成图片 %d - %s", idx+1, prompt)

	body, _ := json.Marshal(siliconFlowRequest{
		Model:  siliconFlowModel,
		Prompt: prompt,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, siliconFlowAPI, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API返回 %d: %s", resp.StatusCode, string(respBody))
	}

	var result siliconFlowResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Images) == 0 {
		return "", fmt.Errorf("API未返回图片")
	}

	// 下载图片到本地
	return c.downloadImage(ctx, result.Images[0].URL, imgDir, idx)
}

// downloadImage 下载图片到本地
func (c *SiliconFlowClient) downloadImage(ctx context.Context, url, imgDir string, idx int) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	filename := fmt.Sprintf("ai_generated_%d.png", idx)
	filePath := filepath.Join(imgDir, filename)

	f, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return "", err
	}

	logrus.Infof("SiliconFlow: 图片已保存 - %s", filePath)
	return filePath, nil
}
