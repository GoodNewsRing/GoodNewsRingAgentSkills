package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerNotificationTools(s *server.MCPServer, client *APIClient) {
	sendNotificationTool := mcp.NewTool("send_notification",
		mcp.WithDescription("在 GoodNewsRing 中为指定产品发送通知。支持 9 种渠道：dingtalk, wecom, feishu, email, telegram, slack, discord, serverchan, webhook"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("channel_type", mcp.Required(), mcp.Description("通知渠道类型")),
		mcp.WithString("title", mcp.Required(), mcp.Description("通知标题")),
		mcp.WithString("content", mcp.Required(), mcp.Description("通知内容（支持 Markdown）")),
	)
	s.AddTool(sendNotificationTool, makeSendNotificationHandler(client))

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

func makeSendNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		channelType, err := request.RequireString("channel_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		title, err := request.RequireString("title")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		content, err := request.RequireString("content")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{
			"channel_type":     channelType,
			"title_template":   title,
			"content_template": content,
		}
		path := fmt.Sprintf("/api/products/%s/notifications", productID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("发送通知失败: %v", err)), nil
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