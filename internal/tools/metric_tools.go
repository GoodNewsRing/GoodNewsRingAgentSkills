package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerMetricTools(s *server.MCPServer, client *APIClient) {
	queryMetricsTool := mcp.NewTool("query_metrics",
		mcp.WithDescription("查询 GoodNewsRing 中的指标数据和历史趋势"),
		mcp.WithString("product_id", mcp.Description("产品 ID（查询产品下所有指标时使用）")),
		mcp.WithString("metric_id", mcp.Description("指标 ID（查询单个指标详情时使用）")),
		mcp.WithBoolean("include_history", mcp.Description("是否包含历史数据")),
		mcp.WithNumber("history_days", mcp.Description("历史数据天数，默认 30")),
	)
	s.AddTool(queryMetricsTool, makeQueryMetricsHandler(client))

	reportMetricTool := mcp.NewTool("report_metric",
		mcp.WithDescription("上报指标数据到 GoodNewsRing，上报后自动触发通知"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
		mcp.WithNumber("value", mcp.Required(), mcp.Description("当前值")),
		mcp.WithString("timestamp", mcp.Description("时间戳（ISO 8601），默认当前时间")),
	)
	s.AddTool(reportMetricTool, makeReportMetricHandler(client))

	triggerPullTool := mcp.NewTool("trigger_pull",
		mcp.WithDescription("触发 HTTP Pull 操作，从外部 API 拉取最新指标数据"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID（http_api pull 模式的指标）")),
	)
	s.AddTool(triggerPullTool, makeTriggerPullHandler(client))

	createMetricTool := mcp.NewTool("create_metric",
		mcp.WithDescription("在 GoodNewsRing 指定产品下创建新指标。指标类型包括：github_star, github_fork, github_watch, github_issue, github_pr, custom, http_api"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("name", mcp.Required(), mcp.Description("指标名称")),
		mcp.WithString("type", mcp.Required(), mcp.Description("指标类型（github_star/github_fork/github_watch/github_issue/github_pr/custom/http_api）")),
		mcp.WithString("description", mcp.Description("指标描述")),
		mcp.WithString("unit", mcp.Description("指标单位（如 '个'、'次'）")),
		mcp.WithString("config", mcp.Description("指标配置 JSON（如 GitHub 仓库 URL、HTTP API 地址等）")),
		mcp.WithBoolean("enabled", mcp.Description("是否启用（默认 true）")),
	)
	s.AddTool(createMetricTool, makeCreateMetricHandler(client))

	updateMetricTool := mcp.NewTool("update_metric",
		mcp.WithDescription("修改 GoodNewsRing 中已有指标的配置"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
		mcp.WithString("name", mcp.Description("指标名称")),
		mcp.WithString("description", mcp.Description("指标描述")),
		mcp.WithString("type", mcp.Description("指标类型")),
		mcp.WithString("unit", mcp.Description("指标单位")),
		mcp.WithString("config", mcp.Description("指标配置 JSON")),
	)
	s.AddTool(updateMetricTool, makeUpdateMetricHandler(client))

	toggleMetricStatusTool := mcp.NewTool("toggle_metric_status",
		mcp.WithDescription("启用或停用 GoodNewsRing 中的指标"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
		mcp.WithBoolean("enabled", mcp.Required(), mcp.Description("true 启用 / false 停用")),
	)
	s.AddTool(toggleMetricStatusTool, makeToggleMetricStatusHandler(client))

	deleteMetricTool := mcp.NewTool("delete_metric",
		mcp.WithDescription("删除 GoodNewsRing 中的指标及其所有历史数据"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("指标 ID")),
	)
	s.AddTool(deleteMetricTool, makeDeleteMetricHandler(client))

	syncGithubTool := mcp.NewTool("sync_github_metric",
		mcp.WithDescription("手动触发 GitHub 类型指标的 GitHub 数据同步"),
		mcp.WithString("metric_id", mcp.Required(), mcp.Description("GitHub 类型的指标 ID")),
	)
	s.AddTool(syncGithubTool, makeSyncGithubHandler(client))

	getProductMetricsHistoryTool := mcp.NewTool("get_product_metrics_history",
		mcp.WithDescription("查询 GoodNewsRing 中指定产品所有指标的历史数据"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithNumber("days", mcp.Description("历史数据天数，默认 30")),
	)
	s.AddTool(getProductMetricsHistoryTool, makeGetProductMetricsHistoryHandler(client))
}

func makeQueryMetricsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID := request.GetString("metric_id", "")
		productID := request.GetString("product_id", "")
		includeHistory := request.GetBool("include_history", false)
		historyDays := request.GetInt("history_days", 30)

		var path string
		if metricID != "" {
			path = fmt.Sprintf("/api/metrics/%s", metricID)
			body, status, err := client.Get(path)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("查询指标失败: %v", err)), nil
			}
			if status != 200 {
				return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
			}
			result := string(body)
			if includeHistory {
				historyPath := fmt.Sprintf("/api/metrics/%s/history?days=%d", metricID, historyDays)
				hBody, hStatus, hErr := client.Get(historyPath)
				if hErr == nil && hStatus == 200 {
					result = fmt.Sprintf("{\"metric\": %s, \"history\": %s}", result, string(hBody))
				}
			}
			return mcp.NewToolResultText(result), nil
		}

		if productID != "" {
			path = fmt.Sprintf("/api/products/%s/metrics", productID)
			body, status, err := client.Get(path)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("查询产品指标失败: %v", err)), nil
			}
			if status != 200 {
				return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
			}
			return mcp.NewToolResultText(string(body)), nil
		}

		return mcp.NewToolResultError("必须提供 metric_id 或 product_id"), nil
	}
}

func makeReportMetricHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		value, err := request.RequireFloat("value")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		timestamp := request.GetString("timestamp", "")

		payload := map[string]any{"value": value}
		if timestamp != "" {
			payload["timestamp"] = timestamp
		}

		path := fmt.Sprintf("/api/metrics/%s/report", metricID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("上报指标失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeTriggerPullHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/metrics/%s/trigger-pull", metricID)
		body, status, err := client.Post(path, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("触发 Pull 失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
func makeCreateMetricHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		metricType, err := request.RequireString("type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{"name": name, "type": metricType}
		if v := request.GetString("description", ""); v != "" {
			payload["description"] = v
		}
		if v := request.GetString("unit", ""); v != "" {
			payload["unit"] = v
		}
		if v := request.GetString("config", ""); v != "" {
			payload["config"] = v
		}
		if v := request.GetBool("enabled", false); v {
			payload["enabled"] = v
		}

		path := fmt.Sprintf("/api/products/%s/metrics", productID)
		body, status, err := client.Post(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建指标失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeUpdateMetricHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		payload := map[string]any{}
		if v := request.GetString("name", ""); v != "" {
			payload["name"] = v
		}
		if v := request.GetString("description", ""); v != "" {
			payload["description"] = v
		}
		if v := request.GetString("type", ""); v != "" {
			payload["type"] = v
		}
		if v := request.GetString("unit", ""); v != "" {
			payload["unit"] = v
		}
		if v := request.GetString("config", ""); v != "" {
			payload["config"] = v
		}

		path := fmt.Sprintf("/api/metrics/%s", metricID)
		body, status, err := client.Put(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("更新指标失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeToggleMetricStatusHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		enabled := request.GetBool("enabled", false)

		payload := map[string]any{"enabled": enabled}
		path := fmt.Sprintf("/api/metrics/%s/status", metricID)
		body, status, err := client.Patch(path, payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("切换指标状态失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeDeleteMetricHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/metrics/%s", metricID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("删除指标失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeSyncGithubHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metricID, err := request.RequireString("metric_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path := fmt.Sprintf("/api/metrics/%s/sync-github", metricID)
		body, status, err := client.Post(path, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("同步 GitHub 数据失败: %v", err)), nil
		}
		if status != 200 && status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetProductMetricsHistoryHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		days := request.GetInt("days", 30)
		path := fmt.Sprintf("/api/products/%s/metrics/history?days=%d", productID, days)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("查询产品指标历史失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
