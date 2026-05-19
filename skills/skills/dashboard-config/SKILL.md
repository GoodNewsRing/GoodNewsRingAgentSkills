---
name: dashboard-config
description: 配置产品大屏显示和固定产品导航
triggers:
  - 大屏
  - 仪表盘
  - dashboard
  - 背景
  - 固定
  - pin
  - 主题
  - 语音
---

# 仪表盘配置

管理产品大屏显示设置和导航固定。

## 可用工具

| 工具 | 用途 |
|------|------|
| `get_dashboard_stats` | 获取仪表盘统计概览 |
| `get_dashboard_settings` | 获取产品大屏设置 |
| `update_dashboard_settings` | 修改大屏设置 |
| `reset_dashboard_settings` | 重置大屏设置为默认值 |
| `delete_dashboard_background` | 删除自定义背景图 |
| `manage_pinned_product` | 管理产品固定（pin/unpin/status/list/reorder） |

## 执行步骤

1. 使用 `get_dashboard_stats` 查看统计概览
2. 使用 `get_dashboard_settings` 查看当前大屏配置
3. 使用 `update_dashboard_settings` 修改配置
4. 使用 `manage_pinned_product`（action=pin）固定常用产品
