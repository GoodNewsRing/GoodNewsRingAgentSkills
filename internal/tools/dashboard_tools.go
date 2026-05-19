package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerDashboardTools(s *server.MCPServer, client *APIClient) {
	getDashboardStatsTool := mcp.NewTool("get_dashboard_stats",
		mcp.WithDescription("获取 GoodNewsRing 仪表盘统计数据"),
	)
	s.AddTool(getDashboardStatsTool, makeGetDashboardStatsHandler(client))

	getDashboardSettingsTool := mcp.NewTool("get_dashboard_settings",
		mcp.WithDescription("获取指定产品的仪表盘设置"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(getDashboardSettingsTool, makeGetDashboardSettingsHandler(client))

	updateDashboardSettingsTool := mcp.NewTool("update_dashboard_settings",
		mcp.WithDescription("更新指定产品的仪表盘设置"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
		mcp.WithString("settings", mcp.Required(), mcp.Description("仪表盘设置 JSON 字符串")),
	)
	s.AddTool(updateDashboardSettingsTool, makeUpdateDashboardSettingsHandler(client))

	resetDashboardSettingsTool := mcp.NewTool("reset_dashboard_settings",
		mcp.WithDescription("重置指定产品的仪表盘设置为默认值"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(resetDashboardSettingsTool, makeResetDashboardSettingsHandler(client))

	deleteDashboardBackgroundTool := mcp.NewTool("delete_dashboard_background",
		mcp.WithDescription("删除指定产品的仪表盘背景图片"),
		mcp.WithString("product_id", mcp.Required(), mcp.Description("产品 ID")),
	)
	s.AddTool(deleteDashboardBackgroundTool, makeDeleteDashboardBackgroundHandler(client))

	managePinnedProductTool := mcp.NewTool("manage_pinned_product",
		mcp.WithDescription("管理置顶产品：置顶（pin）、取消置顶（unpin）、查询置顶状态（status）、列出所有置顶产品（list）、调整置顶顺序（reorder）"),
		mcp.WithString("action", mcp.Required(), mcp.Description("操作：pin / unpin / status / list / reorder")),
		mcp.WithString("product_id", mcp.Description("产品 ID（pin/unpin/status 时必填）")),
		mcp.WithString("product_orders", mcp.Description("置顶顺序 JSON 字符串（reorder 时必填，如 [{\"product_id\":\"id1\",\"order\":1}]）")),
	)
	s.AddTool(managePinnedProductTool, makeManagePinnedProductHandler(client))
}

func makeGetDashboardStatsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/dashboard/stats")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取仪表盘统计失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeGetDashboardSettingsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/products/%s/dashboard/settings", productID)
		body, status, err := client.Get(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取仪表盘设置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeUpdateDashboardSettingsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		settingsStr, err := request.RequireString("settings")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var settings any
		if err := json.Unmarshal([]byte(settingsStr), &settings); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("解析 settings JSON 失败: %v", err)), nil
		}

		path := fmt.Sprintf("/api/products/%s/dashboard/settings", productID)
		body, status, err := client.Put(path, settings)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("更新仪表盘设置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeResetDashboardSettingsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/products/%s/dashboard/settings/reset", productID)
		body, status, err := client.Post(path, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("重置仪表盘设置失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeDeleteDashboardBackgroundHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		productID, err := request.RequireString("product_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		path := fmt.Sprintf("/api/products/%s/dashboard/background-image", productID)
		body, status, err := client.Delete(path)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("删除仪表盘背景图片失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeManagePinnedProductHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action, err := request.RequireString("action")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var body []byte
		var status int

		switch action {
		case "pin":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/products/%s/pin", productID)
			body, status, err = client.Post(path, nil)
		case "unpin":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/products/%s/pin", productID)
			body, status, err = client.Delete(path)
		case "status":
			productID, err := request.RequireString("product_id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			path := fmt.Sprintf("/api/products/%s/pin-status", productID)
			body, status, err = client.Get(path)
		case "list":
			body, status, err = client.Get("/api/pinned-products")
		case "reorder":
			productOrdersStr, err := request.RequireString("product_orders")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			var productOrders any
			if err := json.Unmarshal([]byte(productOrdersStr), &productOrders); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("解析 product_orders JSON 失败: %v", err)), nil
			}
			body, status, err = client.Put("/api/pinned-products/order", productOrders)
		default:
			return mcp.NewToolResultError(fmt.Sprintf("无效的 action: %s，必须是 pin/unpin/status/list/reorder", action)), nil
		}

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("管理置顶产品失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}
