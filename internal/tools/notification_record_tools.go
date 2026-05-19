package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerNotificationRecordTools(s *server.MCPServer, client *APIClient) {
	listRecordsTool := mcp.NewTool("list_notification_records",
		mcp.WithDescription("查询指定通知渠道的发送记录，支持分页和状态过滤"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
		mcp.WithNumber("page", mcp.Description("页码，默认 1")),
		mcp.WithNumber("page_size", mcp.Description("每页数量，默认 20")),
		mcp.WithString("status", mcp.Description("状态过滤：success / failed")),
		mcp.WithString("start_time", mcp.Description("开始时间（RFC3339）")),
		mcp.WithString("end_time", mcp.Description("结束时间（RFC3339）")),
	)
	s.AddTool(listRecordsTool, makeListNotificationRecordsHandler(client))

	getRecordStatsTool := mcp.NewTool("get_notification_stats",
		mcp.WithDescription("查询指定通知渠道的发送统计（成功率、失败率等）"),
		mcp.WithString("notification_id", mcp.Required(), mcp.Description("通知配置 ID")),
	)
	s.AddTool(getRecordStatsTool, makeGetNotificationStatsHandler(client))

	getRecordTool := mcp.NewTool("get_notification_record",
		mcp.WithDescription("获取单条通知发送记录的详情"),
		mcp.WithString("record_id", mcp.Required(), mcp.Description("记录 ID")),
	)
	s.AddTool(getRecordTool, makeGetNotificationRecordHandler(client))
}

func makeListNotificationRecordsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notifications/%s/records", notificationID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询通知记录失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetNotificationStatsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		notificationID, err := request.RequireString("notification_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notifications/%s/stats", notificationID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询通知统计失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetNotificationRecordHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		recordID, err := request.RequireString("record_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/notification-records/%s", recordID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取通知记录详情失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
