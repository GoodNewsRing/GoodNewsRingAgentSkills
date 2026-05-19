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

	getNotificationTool := mcp.NewTool("get_notification",
		mcp.WithDescription("获取 GoodNewsRing 中单个通知渠道的详细配置"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
	)
	s.AddTool(getNotificationTool, makeGetNotificationHandler(client))

	updateNotificationTool := mcp.NewTool("update_notification",
		mcp.WithDescription("修改 GoodNewsRing 中已有通知渠道的配置"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
		mcp.WithString("name", mcp.Description("通知配置名称")),
		mcp.WithString("channel_type", mcp.Description("通知渠道类型")),
		mcp.WithString("config", mcp.Description("渠道配置 JSON")),
		mcp.WithString("title_template", mcp.Description("通知标题模板")),
		mcp.WithString("content_template", mcp.Description("通知内容模板")),
		mcp.WithBoolean("enabled", mcp.Description("是否启用")),
	)
	s.AddTool(updateNotificationTool, makeUpdateNotificationHandler(client))

	deleteNotificationTool := mcp.NewTool("delete_notification",
		mcp.WithDescription("删除 GoodNewsRing 中的通知渠道配置"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
	)
	s.AddTool(deleteNotificationTool, makeDeleteNotificationHandler(client))

	testNotificationConfigTool := mcp.NewTool("test_notification_config",
		mcp.WithDescription("测试通知渠道配置但不保存。用于验证配置是否正确后再创建"),
		mcp.WithString("channel_type", mcp.Required(), mcp.Description("通知渠道类型")),
		mcp.WithString("config", mcp.Required(), mcp.Description("渠道配置 JSON")),
	)
	s.AddTool(testNotificationConfigTool, makeTestNotificationConfigHandler(client))

	previewTemplateTool := mcp.NewTool("preview_notification_template",
		mcp.WithDescription("预览渲染后的通知模板内容，可传入变量值查看最终效果"),
		mcp.WithString("title_template", mcp.Description("标题模板")),
		mcp.WithString("content_template", mcp.Description("内容模板")),
		mcp.WithString("product_name", mcp.Description("产品名称变量")),
		mcp.WithString("metric_name", mcp.Description("指标名称变量")),
		mcp.WithString("old_value", mcp.Description("旧值变量")),
		mcp.WithString("new_value", mcp.Description("新值变量")),
		mcp.WithString("unit", mcp.Description("单位变量")),
	)
	s.AddTool(previewTemplateTool, makePreviewTemplateHandler(client))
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

func makeGetNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notifications/%s", notificationID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeUpdateNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload := map[string]any{}
		if v := request.GetString("name", ""); v != "" {
			payload["name"] = v
		}
		if v := request.GetString("channel_type", ""); v != "" {
			payload["type"] = v
		}
		if v := request.GetString("config", ""); v != "" {
			payload["config"] = v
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
		path := fmt.Sprintf("/api/notifications/%s", notificationID)
		body, status, err := client.Put(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("更新通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeDeleteNotificationHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notifications/%s", notificationID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("删除通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeTestNotificationConfigHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		channelType, err := request.RequireString("channel_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		config, err := request.RequireString("config")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload := map[string]any{"type": channelType, "config": config}
		body, status, err := client.Post("/api/notifications/test-config", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("测试通知配置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makePreviewTemplateHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		payload := map[string]any{}
		if v := request.GetString("title_template", ""); v != "" {
			payload["title_template"] = v
		}
		if v := request.GetString("content_template", ""); v != "" {
			payload["content_template"] = v
		}
		if v := request.GetString("product_name", ""); v != "" {
			payload["product_name"] = v
		}
		if v := request.GetString("metric_name", ""); v != "" {
			payload["metric_name"] = v
		}
		if v := request.GetString("old_value", ""); v != "" {
			payload["old_value"] = v
		}
		if v := request.GetString("new_value", ""); v != "" {
			payload["new_value"] = v
		}
		if v := request.GetString("unit", ""); v != "" {
			payload["unit"] = v
		}
		body, status, err := client.Post("/api/notifications/test-template", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("预览模板失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
