package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerApiTokenTools(s *server.MCPServer, client *APIClient) {
	listTokensTool := mcp.NewTool("list_api_tokens",
		mcp.WithDescription("查询当前用户在 GoodNewsRing 中的所有 API Token 列表"),
	)
	s.AddTool(listTokensTool, makeListApiTokensHandler(client))

	createTokenTool := mcp.NewTool("create_api_token",
		mcp.WithDescription("在 GoodNewsRing 中创建新的 API Token。支持三种 scope：user（用户级）、product（产品级）、metric（指标级）"),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Token 作用域：user / product / metric")),
		mcp.WithString("name", mcp.Required(), mcp.Description("Token 名称")),
		mcp.WithString("resource_id", mcp.Description("资源 ID（scope 为 product 时填 product_id，scope 为 metric 时填 metric_id）")),
		mcp.WithString("permissions", mcp.Description("权限配置 JSON")),
		mcp.WithString("expires_at", mcp.Description("过期时间（RFC3339 格式），不填则永不过期")),
	)
	s.AddTool(createTokenTool, makeCreateApiTokenHandler(client))

	manageTokenTool := mcp.NewTool("manage_api_token",
		mcp.WithDescription("管理 API Token 生命周期：续期（renew）、停用（deactivate）、删除（delete）"),
		mcp.WithString("token_id", mcp.Required(), mcp.Description("Token ID")),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作：renew / deactivate / delete")),
	)
	s.AddTool(manageTokenTool, makeManageApiTokenHandler(client))
}

func makeListApiTokensHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/api-tokens")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询 API Token 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeCreateApiTokenHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		scope, err := request.RequireString("scope")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{"name": name}
		if v := request.GetString("permissions", ""); v != "" {
			payload["permissions"] = v
		}
		if v := request.GetString("expires_at", ""); v != "" {
			payload["expires_at"] = v
		}

		var path string
		resourceID := request.GetString("resource_id", "")
		switch scope {
		case "user":
			path = "/api/api-tokens/user"
		case "product":
			if resourceID == "" {
				return mcp.NewToolResultError("scope 为 product 时必须提供 resource_id"), nil
			}
			path = fmt.Sprintf("/api/api-tokens/product/%s", resourceID)
		case "metric":
			if resourceID == "" {
				return mcp.NewToolResultError("scope 为 metric 时必须提供 resource_id"), nil
			}
			path = fmt.Sprintf("/api/api-tokens/metric/%s", resourceID)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 scope: %s，必须是 user/product/metric", scope)), nil
		}

		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建 API Token 失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManageApiTokenHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tokenID, err := request.RequireString("token_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "renew":
			path := fmt.Sprintf("/api/api-tokens/%s/renew", tokenID)
			body, status, err = client.Post(path, nil)
		case "deactivate":
			path := fmt.Sprintf("/api/api-tokens/%s/deactivate", tokenID)
			body, status, err = client.Post(path, nil)
		case "delete":
			path := fmt.Sprintf("/api/api-tokens/%s", tokenID)
			body, status, err = client.Delete(path)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 renew/deactivate/delete", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理 API Token 失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}