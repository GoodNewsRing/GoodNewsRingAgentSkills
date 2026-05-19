package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerAlertTools(s *server.MCPServer, client *APIClient) {
	listAlertsTool := mcp.NewTool("list_alerts",
		mcp.WithDescription("查询 GoodNewsRing 中指定指标的所有告警规则"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
	)
	s.AddTool(listAlertsTool, makeListAlertsHandler(client))

	createAlertTool := mcp.NewTool("create_alert",
		mcp.WithDescription("在 GoodNewsRing 中为指定指标创建告警规则。指标值满足触发条件时自动发送通知"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
		mcp.WithString("name", mcp.Required(), mcp.Description("告警规则名称")),
		mcp.WithString("alert_type", mcp.Required(), mcp.Description("告警类型：speech（语音播报）或 audio（音频播放）")),
		mcp.WithString("trigger_condition", mcp.Required(), mcp.Description("触发条件 JSON，如 {\"type\":\"absolute\",\"threshold\":100}")),
		mcp.WithString("speech_text", mcp.Description("语音播报文本（alert_type 为 speech 时必填）")),
		mcp.WithString("audio_file", mcp.Description("音频文件名（alert_type 为 audio 时必填）")),
		mcp.WithString("audio_type", mcp.Description("音频类型：builtin / custom")),
		mcp.WithString("voice_type", mcp.Description("语音类型 ID")),
		mcp.WithBoolean("enabled", mcp.Description("是否启用（默认 true）")),
	)
	s.AddTool(createAlertTool, makeCreateAlertHandler(client))

	manageAlertTool := mcp.NewTool("manage_alert",
		mcp.WithDescription("管理告警规则：更新配置、启停、删除、测试"),
		mcp.WithString("alert_id", mcp.Required(), mcp.Description("告警规则 ID")),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作：update / toggle / delete / test")),
		mcp.WithString("name", mcp.Description("更新时：新的告警名称")),
		mcp.WithString("trigger_condition", mcp.Description("更新时：新的触发条件 JSON")),
		mcp.WithString("speech_text", mcp.Description("更新时：新的语音播报文本")),
		mcp.WithBoolean("enabled", mcp.Description("toggle 时：true 启用 / false 停用")),
	)
	s.AddTool(manageAlertTool, makeManageAlertHandler(client))
}

func makeListAlertsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/metrics/%s/alerts", metricID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询告警规则失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeCreateAlertHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		alertType, err := request.RequireString("alert_type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		triggerCondition, err := request.RequireString("trigger_condition")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{
			"name":              name,
			"alert_type":        alertType,
			"trigger_condition": triggerCondition,
		}
		if v := request.GetString("speech_text", ""); v != "" {
			payload["speech_text"] = v
		}
		if v := request.GetString("audio_file", ""); v != "" {
			payload["audio_file"] = v
		}
		if v := request.GetString("audio_type", ""); v != "" {
			payload["audio_type"] = v
		}
		if v := request.GetString("voice_type", ""); v != "" {
			payload["voice_type"] = v
		}
		if v := request.GetBool("enabled", false); v {
			payload["enabled"] = v
		}

		path := fmt.Sprintf("/api/metrics/%s/alerts", metricID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建告警规则失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManageAlertHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		alertID, err := request.RequireString("alert_id")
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
		case "update":
			payload := map[string]any{}
			if v := request.GetString("name", ""); v != "" {
				payload["name"] = v
			}
			if v := request.GetString("trigger_condition", ""); v != "" {
				payload["trigger_condition"] = v
			}
			if v := request.GetString("speech_text", ""); v != "" {
				payload["speech_text"] = v
			}
			path := fmt.Sprintf("/api/alerts/%s", alertID)
			body, status, err = client.Put(path, payload)
		case "toggle":
			enabled := request.GetBool("enabled", false)
			path := fmt.Sprintf("/api/alerts/%s/status", alertID)
			body, status, err = client.Patch(path, map[string]any{"enabled": enabled})
		case "delete":
			path := fmt.Sprintf("/api/alerts/%s", alertID)
			body, status, err = client.Delete(path)
		case "test":
			path := fmt.Sprintf("/api/alerts/%s/test", alertID)
			body, status, err = client.Post(path, nil)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 update/toggle/delete/test", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理告警规则失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}