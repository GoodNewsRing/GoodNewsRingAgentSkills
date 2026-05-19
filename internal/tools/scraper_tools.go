package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerScraperTools(s *server.MCPServer, client *APIClient) {
	debugScraperTool := mcp.NewTool("debug_scraper",
		mcp.WithDescription("调试爬虫：对指定 URL 执行选择器提取，返回匹配结果"),
		mcp.WithString("url", mcp.Required(), mcp.Description("目标网页 URL")),
		mcp.WithString("selector_type", mcp.Required(), mcp.Description("选择器类型：css / xpath")),
		mcp.WithString("selector", mcp.Required(), mcp.Description("选择器表达式")),
		mcp.WithString("text_processing", mcp.Description("文本处理方式：none / trim / normalize")),
		mcp.WithString("regex_pattern", mcp.Description("正则表达式，用于进一步提取匹配内容")),
	)
	s.AddTool(debugScraperTool, makeDebugScraperHandler(client))

	validateUrlSecurityTool := mcp.NewTool("validate_url_security",
		mcp.WithDescription("验证 URL 安全性：检查 URL 是否安全可访问"),
		mcp.WithString("url", mcp.Required(), mcp.Description("需要验证的 URL")),
	)
	s.AddTool(validateUrlSecurityTool, makeValidateUrlSecurityHandler(client))
}

func makeDebugScraperHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url, err := request.RequireString("url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		selectorType, err := request.RequireString("selector_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		selector, err := request.RequireString("selector")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{
			"url":           url,
			"selector_type": selectorType,
			"selector":      selector,
		}
		if v := request.GetString("text_processing", ""); v != "" {
			payload["text_processing"] = v
		}
		if v := request.GetString("regex_pattern", ""); v != "" {
			payload["regex_pattern"] = v
		}

		body, status, err := client.Post("/api/scraper/debug", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("调试爬虫失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeValidateUrlSecurityHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url, err := request.RequireString("url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{"url": url}
		body, status, err := client.Post("/api/security/validate-url", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("验证 URL 安全性失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}