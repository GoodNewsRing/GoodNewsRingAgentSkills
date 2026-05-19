package tools

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingAgentSkills/internal/config"
)

type APIClient struct {
	baseURL     string
	httpClient  *http.Client
	cfg         *config.Config
	jwtToken    string
	tokenExpiry time.Time
}

func NewAPIClient(cfg *config.Config) *APIClient {
	return &APIClient{
		baseURL: cfg.APIServerURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		cfg: cfg,
	}
}

func (c *APIClient) ensureToken() error {
	if c.cfg.AuthMode == "api_token" {
		return nil
	}
	if c.jwtToken != "" && time.Now().Before(c.tokenExpiry) {
		return nil
	}
	return c.loginWithGitHub()
}

func (c *APIClient) loginWithGitHub() error {
	payload := map[string]string{"access_token": c.cfg.GitHubPersonalAccessToken}
	body, status, err := c.DoRequest("POST", "/api/auth/github/token", payload)
	if err != nil {
		return fmt.Errorf("GitHub 登录失败: %w", err)
	}
	if status != 200 {
		return fmt.Errorf("GitHub 登录失败 (status %d): %s", status, string(body))
	}
	var result struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("解析登录响应失败: %w", err)
	}
	c.jwtToken = result.Token
	c.tokenExpiry = time.Now().Add(23 * time.Hour)
	return nil
}

func (c *APIClient) DoRequest(method, path string, payload any) ([]byte, int, error) {
	if err := c.ensureToken(); err != nil {
		return nil, 0, err
	}

	var bodyReader io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, 0, fmt.Errorf("序列化请求体失败: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("创建请求失败: %w", err)
	}

	if c.cfg.AuthMode == "api_token" {
		req.Header.Set("X-API-Token", c.cfg.APIToken)
	} else {
		req.Header.Set("Authorization", "Bearer "+c.jwtToken)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("读取响应失败: %w", err)
	}
	return respBody, resp.StatusCode, nil
}

func (c *APIClient) Get(path string) ([]byte, int, error) {
	return c.DoRequest("GET", path, nil)
}

func (c *APIClient) Post(path string, payload any) ([]byte, int, error) {
	return c.DoRequest("POST", path, payload)
}

func (c *APIClient) Put(path string, payload any) ([]byte, int, error) {
	return c.DoRequest("PUT", path, payload)
}

func (c *APIClient) Delete(path string) ([]byte, int, error) {
	return c.DoRequest("DELETE", path, nil)
}

func (c *APIClient) Patch(path string, payload any) ([]byte, int, error) {
	return c.DoRequest("PATCH", path, payload)
}