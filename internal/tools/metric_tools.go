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