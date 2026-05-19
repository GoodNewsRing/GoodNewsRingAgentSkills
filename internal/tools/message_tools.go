package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerMessageTools(s *server.MCPServer, client *APIClient) {
	listMessagesTool := mcp.NewTool("list_messages",
		mcp.WithDescription("查询当前用户在 GoodNewsRing 中的消息列表"),
		mcp.WithString("page", mcp.Description("页码")),
		mcp.WithString("page_size", mcp.Description("每页数量")),
		mcp.WithString("status", mcp.Description("消息状态过滤：read / unread")),
	)
	s.AddTool(listMessagesTool, makeListMessagesHandler(client))

	getUnreadCountTool := mcp.NewTool("get_unread_message_count",
		mcp.WithDescription("获取当前用户在 GoodNewsRing 中的未读消息数量"),
	)
	s.AddTool(getUnreadCountTool, makeGetUnreadMessageCountHandler(client))

	manageMessageTool := mcp.NewTool("manage_message",
		mcp.WithDescription("管理消息：标记已读（read）、全部标记已读（read-all）、删除（delete）"),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作：read / read-all / delete")),
		mcp.WithString("message_id", mcp.Description("消息 ID（read 和 delete 时必填）")),
	)
	s.AddTool(manageMessageTool, makeManageMessageHandler(client))
}

func makeListMessagesHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		path := "/api/messages"
		params := []string{}
		if v := request.GetString("page", ""); v != "" {
			params = append(params, fmt.Sprintf("page=%s", v))
		}
		if v := request.GetString("page_size", ""); v != "" {
			params = append(params, fmt.Sprintf("page_size=%s", v))
		}
		if v := request.GetString("status", ""); v != "" {
			params = append(params, fmt.Sprintf("status=%s", v))
		}
		if len(params) > 0 {
			path = path + "?"
			for i, p := range params {
				if i > 0 {
					path = path + "&"
				}
				path = path + p
			}
		}

		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询消息列表失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetUnreadMessageCountHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/messages/unread-count")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取未读消息数量失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManageMessageHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "read":
			messageID, err := request.RequireString("message_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/messages/%s/read", messageID)
			body, status, err = client.Put(path, nil)
		case "read-all":
			body, status, err = client.Put("/api/messages/read-all", nil)
		case "delete":
			messageID, err := request.RequireString("message_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/messages/%s", messageID)
			body, status, err = client.Delete(path)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 read/read-all/delete", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理消息失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
