package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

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

	// ---------- 首页看板（用户级自定义卡片） ----------

	listWidgetsTool := mcp.NewTool("list_dashboard_widgets",
		mcp.WithDescription("列出当前用户首页看板的全部卡片（含类型、指标、尺寸、顺序）"),
	)
	s.AddTool(listWidgetsTool, makeListWidgetsHandler(client))

	addWidgetTool := mcp.NewTool("add_dashboard_widget",
		mcp.WithDescription("在首页看板新增一张图表卡片。类型可选 line/area/bar/pie/gauge/stat/heatmap/events"),
		mcp.WithString("type", mcp.Required(), mcp.Description("图表类型：line / area / bar / pie / gauge / stat / heatmap / events")),
		mcp.WithString("metric_ids", mcp.Description("指标 ID，多个用逗号分隔（events 类型不需要）")),
		mcp.WithString("title", mcp.Description("卡片标题，留空则用指标名")),
		mcp.WithNumber("span", mcp.Description("宽度，占 12 列中的几列（默认 6）")),
		mcp.WithNumber("height", mcp.Description("高度像素（默认 240）")),
		mcp.WithNumber("time_range", mcp.Description("历史天数（line/area/heatmap 用，默认 30）")),
		mcp.WithString("color", mcp.Description("主题色，#rrggbb，留空按类型自动配色")),
		mcp.WithNumber("threshold_value", mcp.Description("阈值，配合 threshold_direction（只在 stat/gauge 生效）")),
		mcp.WithString("threshold_direction", mcp.Description("阈值方向：above（高于时报警）/ below（低于时报警）")),
		mcp.WithString("threshold_color", mcp.Description("越界时的警示色，#rrggbb")),
	)
	s.AddTool(addWidgetTool, makeAddWidgetHandler(client))

	updateWidgetTool := mcp.NewTool("update_dashboard_widget",
		mcp.WithDescription("修改一张已存在的看板卡片"),
		mcp.WithString("widget_id", mcp.Required(), mcp.Description("卡片 ID")),
		mcp.WithString("type", mcp.Required(), mcp.Description("图表类型：line / area / bar / pie / gauge / stat / heatmap / events")),
		mcp.WithString("metric_ids", mcp.Description("指标 ID，多个用逗号分隔（events 类型不需要）")),
		mcp.WithString("title", mcp.Description("卡片标题")),
		mcp.WithNumber("span", mcp.Description("宽度，占 12 列中的几列")),
		mcp.WithNumber("height", mcp.Description("高度像素")),
		mcp.WithNumber("time_range", mcp.Description("历史天数")),
		mcp.WithString("color", mcp.Description("主题色，#rrggbb")),
		mcp.WithNumber("order", mcp.Description("排序值，越小越靠前")),
		mcp.WithNumber("threshold_value", mcp.Description("阈值（只在 stat/gauge 生效）")),
		mcp.WithString("threshold_direction", mcp.Description("阈值方向：above / below")),
		mcp.WithString("threshold_color", mcp.Description("越界时的警示色，#rrggbb")),
	)
	s.AddTool(updateWidgetTool, makeUpdateWidgetHandler(client))

	deleteWidgetTool := mcp.NewTool("delete_dashboard_widget",
		mcp.WithDescription("删除一张看板卡片"),
		mcp.WithString("widget_id", mcp.Required(), mcp.Description("卡片 ID")),
	)
	s.AddTool(deleteWidgetTool, makeDeleteWidgetHandler(client))

	configureDashboardTool := mcp.NewTool("configure_dashboard",
		mcp.WithDescription(
			"一次性配置整套首页看板（推荐 AI 用这个）：传 widgets 数组，可先 clear 清空再重建。"+
				"每项字段：type(必填)、metric_ids(数字数组)、title、span、height、time_range、color、"+
				"threshold_value/threshold_direction(above|below)/threshold_color（仅 stat/gauge）。",
		),
		mcp.WithString("widgets", mcp.Required(), mcp.Description("卡片数组的 JSON，例如 [{\"type\":\"stat\",\"metric_ids\":[12],\"title\":\"今日调用量\",\"span\":3}]")),
		mcp.WithBoolean("clear", mcp.Description("是否先清空现有卡片再建（默认 false，追加）")),
	)
	s.AddTool(configureDashboardTool, makeConfigureDashboardHandler(client))

	getCatalogTool := mcp.NewTool("get_dashboard_catalog",
		mcp.WithDescription("获取看板可用的图表类型说明与当前用户可选的指标清单（配置看板前先读这个）"),
	)
	s.AddTool(getCatalogTool, makeGetCatalogHandler(client))

	validateWidgetsTool := mcp.NewTool("validate_dashboard_widgets",
		mcp.WithDescription("校验一批看板卡片配置（不落库），返回 error/warn 清单。批量配置前先跑一遍"),
		mcp.WithString("widgets", mcp.Required(), mcp.Description("卡片数组的 JSON，与 configure_dashboard 的 widgets 格式相同")),
	)
	s.AddTool(validateWidgetsTool, makeValidateWidgetsHandler(client))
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

// ---------- 看板卡片 handler ----------

func makeListWidgetsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/dashboard/widgets")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取看板卡片失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

// buildWidgetPayload 把工具的扁平参数组装成后端需要的 JSON。
// metric_ids 用逗号分隔的字符串接收，是因为 mcp-go 的数组参数在
// 部分客户端里传得不够稳，字符串最通用。
func buildWidgetPayload(request mcp.CallToolRequest, requireType bool) (map[string]any, error) {
	payload := map[string]any{}

	typ, err := request.RequireString("type")
	if requireType {
		if err != nil {
			return nil, fmt.Errorf("缺少 type")
		}
		payload["type"] = typ
	} else if err == nil && typ != "" {
		payload["type"] = typ
	}

	if ids, err := request.RequireString("metric_ids"); err == nil && ids != "" {
		parts := strings.Split(ids, ",")
		nums := make([]uint, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			n, convErr := strconv.ParseUint(p, 10, 32)
			if convErr != nil {
				return nil, fmt.Errorf("metric_ids 里有非数字值: %q", p)
			}
			nums = append(nums, uint(n))
		}
		payload["metric_ids"] = nums
	} else {
		payload["metric_ids"] = []uint{}
	}

	// 可选字段：只有调用方传了才带上，避免把默认值覆盖成 0
	if title, err := request.RequireString("title"); err == nil {
		payload["title"] = title
	}
	// MCP 客户端把数字参数传成 float64 或字符串两种都有，统一转 int，
	// 否则字符串 "3" 会被静默忽略、落成后端默认值（实测踩到）。
	for _, key := range []string{"span", "height", "time_range", "order"} {
		if v, ok := request.GetArguments()[key]; ok {
			if n, ok := toInt(v); ok {
				payload[key] = n
			}
		}
	}
	if color, err := request.RequireString("color"); err == nil {
		payload["color"] = color
	}
	// 阈值：数值字段走 GetArguments，方向与颜色是字符串
	if v, ok := request.GetArguments()["threshold_value"]; ok {
		if num, ok := toFloat(v); ok {
			payload["threshold_value"] = num
		}
	}
	if dir, err := request.RequireString("threshold_direction"); err == nil {
		payload["threshold_direction"] = dir
	}
	if tc, err := request.RequireString("threshold_color"); err == nil {
		payload["threshold_color"] = tc
	}
	return payload, nil
}

func makeAddWidgetHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		payload, err := buildWidgetPayload(request, true)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		body, status, err := client.Post("/api/dashboard/widgets", payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("新增卡片失败: %v", err)), nil
		}
		if status != 201 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeUpdateWidgetHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		widgetID, err := request.RequireString("widget_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		payload, err := buildWidgetPayload(request, true)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		body, status, err := client.Put(fmt.Sprintf("/api/dashboard/widgets/%s", widgetID), payload)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("修改卡片失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeDeleteWidgetHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		widgetID, err := request.RequireString("widget_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		body, status, err := client.Delete(fmt.Sprintf("/api/dashboard/widgets/%s", widgetID))
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("删除卡片失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeConfigureDashboardHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := request.RequireString("widgets")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		var widgets []map[string]any
		if err := json.Unmarshal([]byte(raw), &widgets); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("解析 widgets JSON 失败: %v", err)), nil
		}
		if len(widgets) == 0 {
			return mcp.NewToolResultError("widgets 不能为空"), nil
		}
		// order 缺省时按数组顺序补上，保证建出来的看板顺序与描述一致
		for i, w := range widgets {
			if _, ok := w["order"]; !ok {
				w["order"] = i
			}
		}

		clear := false
		if v, ok := request.GetArguments()["clear"]; ok {
			if b, ok := v.(bool); ok {
				clear = b
			}
		}

		if clear {
			if body, status, err := client.Get("/api/dashboard/widgets"); err == nil && status == 200 {
				var existing struct {
					Widgets []struct {
						ID uint `json:"id"`
					} `json:"widgets"`
				}
				if json.Unmarshal(body, &existing) == nil {
					for _, w := range existing.Widgets {
						client.Delete(fmt.Sprintf("/api/dashboard/widgets/%d", w.ID))
					}
				}
			}
		}

		var created []json.RawMessage
		for _, w := range widgets {
			body, status, err := client.Post("/api/dashboard/widgets", w)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("新增卡片失败: %v", err)), nil
			}
			if status != 201 {
				return mcp.NewToolResultError(fmt.Sprintf("新增卡片返回错误 (status %d): %s", status, string(body))), nil
			}
			var resp struct {
				Widget json.RawMessage `json:"widget"`
			}
			if err := json.Unmarshal(body, &resp); err == nil && len(resp.Widget) > 0 {
				created = append(created, resp.Widget)
			}
		}
		out, _ := json.Marshal(map[string]any{"created": created, "count": len(created)})
		return mcp.NewToolResultText(string(out)), nil
	}
}

func makeGetCatalogHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		body, status, err := client.Get("/api/dashboard/widgets/catalog")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("获取看板目录失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

func makeValidateWidgetsHandler(client *APIClient) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, err := request.RequireString("widgets")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		var widgets []map[string]any
		if err := json.Unmarshal([]byte(raw), &widgets); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("解析 widgets JSON 失败: %v", err)), nil
		}
		body, status, err := client.Post("/api/dashboard/widgets/validate", map[string]any{"widgets": widgets})
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("校验看板失败: %v", err)), nil
		}
		if status != 200 {
			return mcp.NewToolResultError(fmt.Sprintf("API 返回错误 (status %d): %s", status, string(body))), nil
		}
		return mcp.NewToolResultText(string(body)), nil
	}
}

// toInt 兼容 MCP 客户端把数字传成 float64 / json.Number（字符串形式）的情况。
func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	case json.Number:
		i, err := n.Int64()
		return int(i), err == nil
	case string:
		i, err := strconv.Atoi(strings.TrimSpace(n))
		return i, err == nil
	}
	return 0, false
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f, err == nil
	}
	return 0, false
}
