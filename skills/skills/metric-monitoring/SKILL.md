---
name: metric-monitoring
description: 当用户需要查询、上报或监控指标数据时触发的 Skill
triggers:
  - 指标
  - metric
  - 监控
  - 数据上报
  - 历史趋势
---

# 指标监控

本 Skill 引导 Agent 使用 GoodNewsRing 指标相关工具。

## 可用工具

| 工具 | 用途 |
|------|------|
| `query_metrics` | 查询指标数据和历史趋势 |
| `create_metric` | 在产品下创建新指标 |
| `update_metric` | 修改指标配置 |
| `delete_metric` | 删除指标及历史数据 |
| `toggle_metric_status` | 启用/停用指标 |
| `report_metric` | 上报指标数据，上报后自动触发通知 |
| `trigger_pull` | 触发 HTTP Pull 操作，从外部 API 拉取最新指标数据 |
| `sync_github_metric` | 手动同步 GitHub 类型指标的 GitHub 数据 |
| `get_product_metrics_history` | 查询产品所有指标的历史数据 |

## 使用步骤

1. 使用 `query_metrics` 查询产品下所有指标或单个指标详情
2. 使用 `report_metric` 上报新的指标数据
3. 使用 `trigger_pull` 从外部 API 拉取最新数据
