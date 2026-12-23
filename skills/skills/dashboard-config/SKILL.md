---
name: dashboard-config
description: 配置首页自定义看板（Grafana 式）与产品大屏，可用 API / MCP 工具让 AI 直接搭建看板
triggers:
  - 看板
  - 仪表盘
  - dashboard
  - 图表
  - 报表
  - grafana
  - 大屏
  - 背景
  - 固定
  - pin
  - 主题
  - 语音
---

# 看板配置

两套不同的东西，别混：

| 目标 | 位置 | 粒度 |
|------|------|------|
| **首页看板**（用户级，可自定义图表） | `/dashboard` 的「我的看板」 | 每个用户自己的卡片 |
| 产品大屏（主题/背景/语音） | `/products/:id/dashboard` | 每个用户对每个产品 |

本文重点是前者：**让 AI / Claude Code 直接搭出一套看板**。

## 一、最快路径（推荐）

1. `get_dashboard_catalog` → 拿到 8 种图表类型与可选指标（metric_id、名称、单位、所属产品）
2. 按需要的卡片写 `widgets` JSON
3. `validate_dashboard_widgets` → 先校验，确认 `ok: true`
4. `configure_dashboard`（`clear: true` 会先清空再建）→ 一次建完整套

不要一卡一卡地 `add_dashboard_widget`：批量接口会补齐 `order`，顺序与你的数组一致。

## 二、卡片格式

```json
[
  {"type": "stat",   "metric_ids": [12],         "title": "今日调用量", "span": 3, "height": 170, "color": "#1677ff"},
  {"type": "stat",   "metric_ids": [15],         "title": "日活用户",   "span": 3, "height": 170, "color": "#13c2c2"},
  {"type": "gauge",  "metric_ids": [13],         "title": "成功率",     "span": 3, "height": 170},
  {"type": "area",   "metric_ids": [12],         "title": "调用量趋势", "span": 8, "height": 250, "time_range": 30},
  {"type": "pie",    "metric_ids": [12, 15, 18], "title": "核心指标占比", "span": 4, "height": 250},
  {"type": "heatmap","metric_ids": [12, 15, 18], "title": "指标活跃度",  "span": 6, "height": 230},
  {"type": "line",   "metric_ids": [14],         "title": "客单价走势", "span": 6, "height": 230, "time_range": 30},
  {"type": "events", "title": "实时事件",        "span": 12, "height": 190}
]
```

### 字段

| 字段 | 必填 | 说明 |
|------|------|------|
| `type` | 是 | `line` / `area` / `bar` / `pie` / `gauge` / `stat` / `heatmap` / `events` |
| `metric_ids` | 除 events 外必填 | 数字数组 |
| `title` | 否 | 留空自动用指标名；多指标时显示「第一个 等 N 项」 |
| `span` | 否，默认 6 | 占 12 列中的几列，1–12 |
| `height` | 否，默认 220 | 像素，140–600 |
| `time_range` | 否，默认 30 | 历史天数，1–365，只对 line/area/heatmap 有效 |
| `color` | 否 | `#RGB` 或 `#RRGGBB`，非法值会被忽略 |
| `threshold_value` | 否 | 阈值；配合方向使用，**只在 stat / gauge 生效** |
| `threshold_direction` | 否 | `above`（高于阈值报警）/ `below`（低于阈值报警） |
| `threshold_color` | 否 | 越界时的警示色，非法值回落默认警示色 |
| `order` | 否 | 越小越靠前；`configure_dashboard` 会按数组顺序自动补 |

### 选型参考

- `stat`：最窄（span 3–4），一行放 4 张做关键指标概览
- `gauge`：适合「有目标值」的指标，会按 `target_value` 画刻度
- `line` / `area`：单指标时间序列；面积图视觉更重，放主图
- `bar`：多指标**横向对比**（同一时间点的值），不是趋势
- `pie`：多指标份额对比，指标量纲最好一致
- `heatmap`：多指标 × 时间的活跃度，数据稀疏时格子偏空
- `events`：最近事件流，不需要指标

### 用阈值表达「好坏」

`stat` / `gauge` 可以带阈值：值越界就变色。这让 AI 能表达业务语义，用户不用自己判断。

```json
{"type": "stat",  "metric_ids": [18], "title": "退款率",  "span": 3,
 "color": "#52c41a", "threshold_value": 5, "threshold_direction": "above", "threshold_color": "#cf1322"}
{"type": "stat",  "metric_ids": [13], "title": "成功率",  "span": 3,
 "color": "#52c41a", "threshold_value": 99, "threshold_direction": "below", "threshold_color": "#fa541c"}
{"type": "gauge", "metric_ids": [13], "title": "成功率",  "span": 3,
 "threshold_value": 99, "threshold_direction": "below", "threshold_color": "#fa541c"}
```

- 「越低越坏」用 `above`（超过 X 就出问题），如退款率、错误率
- 「越高越好」用 `below`（跌破 X 就出问题），如成功率、可用率
- 其它图表类型设了阈值不生效，`validate` 会提示

### 布局惯例

- 顶部一排 4 张 `stat`（span 3）：概览
- 中间主图（span 8）+ 侧图（span 4）
- 底部 `events` 满行（span 12）

## 三、工具一览

| 工具 | 用途 |
|------|------|
| `get_dashboard_catalog` | 图表类型 + 可选指标 |
| `list_dashboard_widgets` | 当前看板全部卡片 |
| `validate_dashboard_widgets` | 校验，不落库 |
| `configure_dashboard` | **批量建（推荐）** |
| `add_dashboard_widget` | 单张新增 |
| `update_dashboard_widget` | 修改单张 |
| `delete_dashboard_widget` | 删除单张 |
| `get_dashboard_stats` | 概览统计数字 |
| `get_dashboard_settings` / `update_dashboard_settings` / `reset_dashboard_settings` | 产品大屏设置 |
| `delete_dashboard_background` | 删除大屏背景图 |
| `manage_pinned_product` | 顶栏固定（pin/unpin/status/list/reorder） |

## 四、直接用 HTTP（不走 MCP）

Claude Code / 脚本可直接调 API，用 user 级 API Token（`X-API-Token`）或 JWT（`Authorization: Bearer`）。

```
GET  /api/dashboard/widgets/catalog      # 类型 + 指标
GET  /api/dashboard/widgets              # 当前卡片
POST /api/dashboard/widgets/validate     # {"widgets": [...]}
POST /api/dashboard/widgets              # 单张，201
PUT  /api/dashboard/widgets/:id
DELETE /api/dashboard/widgets/:id
PUT  /api/dashboard/widgets/order        # {"orders":[{"id":1,"order":0}]}
```

限制：**user 级凭证**（product/metric 级 token 会被 403）、单用户最多 30 张卡片。

## 五、注意

- 看板是**用户级**的：你配置的只是当前登录/当前 token 所属用户的看板，改不到别人的。
- 指标必须属于该用户能访问的产品，`validate` 会拦下别人的 metric_id。
- `clear: true` 会删掉现有全部卡片再重建，属于破坏性操作：先 `list_dashboard_widgets` 看一眼，或先备份成 JSON。
- 不要传 `events` 类型配 `metric_ids`，会被忽略并有 warn。
