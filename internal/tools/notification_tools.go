package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerNotificationTools(s *server.MCPServer, client *APIClient) {
	createNotificationTool := mcp.NewTool("create_notification",
		mcp.WithDescription("在 GoodNewsRing 中为指定产品创建通知渠道配置。支持 9 种渠道：dingtalk, wecom, feishu, email, telegram, slack, discord, serverchan, webhook"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("channel_type", mcp.Required(), mcp.Description("通知渠道类型（dingtalk/wecom/feishu/email/telegram/slack/discord/serverchan/webhook）")),
		mcp.WithString("name", mcp.Required(), mcp.Description("通知配置名称")),
		mcp.WithString("config", mcp.Required(), mcp.Description("渠道配置 JSON，如 webhook_url、dingtalk_token 等")),
		mcp.WithString("title_template", mcp.Description("通知标题模板")),
		mcp.WithString("content_template", mcp.Description("通知内容模板（支持 Markdown）")),
		mcp.WithBoolean("enabled", mcp.Description("是否启用（默认 true）")),
	)
	s.AddTool(createNotificationTool, makeCreateNotificationHandler(client))

	listNotificationsTool := mcp.NewTool("list_notifications",
		mcp.WithDescription("查询 GoodNewsRing 中指定产品的通知渠道列表"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(listNotificationsTool, makeListNotificationsHandler(client))

	testNotificationTool := mcp.NewTool("test_notification",
		mcp.WithDescription("测试 GoodNewsRing 中指定通知渠道的连通性"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
	)
	s.AddTool(testNotificationTool, makeTestNotificationHandler(client))
}

func makeCreateNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		channelType, err := request.RequireString("channel_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		config, err := request.RequireString("config")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{
			"channel_type": channelType,
			"name":         name,
			"config":       config,
		}
		if v := request.GetString("title_template", ""); v != "" {
			payload["title_template"] = v
		}
		if v := request.GetString("content_template", ""); v != "" {
			payload["content_template"] = v
		}
		if v := request.GetBool("enabled", false); v {
			payload["enabled"] = v
		}

		path := fmt.Sprintf("/api/products/%s/notifications", productID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建通知配置失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeListNotificationsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/products/%s/notifications", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询通知列表失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeTestNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/notifications/%s/test", notificationID)
		body, status, err := client.Post(path, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("测试通知失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
