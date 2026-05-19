---
name: using-goodnewsring
description: 当用户需要与 GoodNewsRing 平台交互时触发的引导 Skill
triggers:
  - GoodNewsRing
  - 指标监控
  - 产品管理
  - 通知推送
  - goodnewsring
---

# GoodNewsRing 引导

本 Skill 引导 Agent 使用 GoodNewsRing MCP 工具。

## 可用工具（53 个）

### 指标管理
| 工具 | 用途 |
|------|------|
| `query_metrics` | 查询指标数据和历史趋势 |
| `create_metric` | 在产品下创建新指标 |
| `update_metric` | 修改指标配置 |
| `delete_metric` | 删除指标及历史数据 |
| `toggle_metric_status` | 启用/停用指标 |
| `report_metric` | 上报指标数据 |
| `trigger_pull` | 触发 HTTP Pull 拉取数据 |
| `sync_github_metric` | 手动同步 GitHub 数据 |
| `get_product_metrics_history` | 查询产品所有指标历史 |

### 告警管理
| 工具 | 用途 |
|------|------|
| `list_alerts` | 查看指标的告警规则 |
| `create_alert` | 创建告警规则 |
| `manage_alert` | 更新/启停/删除/测试告警 |

### 通知管理
| 工具 | 用途 |
|------|------|
| `create_notification` | 创建通知渠道配置 |
| `list_notifications` | 查看通知渠道列表 |
| `get_notification` | 获取单个通知渠道详情 |
| `update_notification` | 修改通知渠道配置 |
| `delete_notification` | 删除通知渠道配置 |
| `test_notification` | 测试通知渠道连通性 |
| `test_notification_config` | 不保存直接测试配置 |
| `preview_notification_template` | 预览通知模板渲染效果 |

### 通知记录
| 工具 | 用途 |
|------|------|
| `list_notification_records` | 查询发送记录 |
| `get_notification_stats` | 查询发送统计 |
| `get_notification_record` | 获取单条记录详情 |

### 产品管理
| 工具 | 用途 |
|------|------|
| `list_products` | 查看产品列表 |
| `get_product` | 查看产品详情 |
| `create_product` | 创建新产品 |
| `update_product` | 修改产品配置 |
| `delete_product` | 删除产品 |

### 团队管理
| 工具 | 用途 |
|------|------|
| `list_product_members` | 查看产品成员 |
| `add_product_member` | 添加成员 |
| `remove_product_member` | 移除成员 |
| `manage_invitation` | 管理邀请（创建/列表/查看/接受/拒绝/取消） |
| `get_product_webhook_url` | 获取 GitHub Webhook URL |

### API Token 管理
| 工具 | 用途 |
|------|------|
| `list_api_tokens` | 查看 Token 列表 |
| `create_api_token` | 创建 scoped Token |
| `manage_api_token` | 续期/停用/删除 Token |
| `renew_user_token` | 重新生成用户 Token |

### 消息系统
| 工具 | 用途 |
|------|------|
| `list_messages` | 查询消息列表 |
| `get_unread_message_count` | 查询未读数量 |
| `manage_message` | 标记已读/全部已读/删除 |

### 仪表盘
| 工具 | 用途 |
|------|------|
| `get_dashboard_stats` | 获取统计概览 |
| `get_dashboard_settings` | 获取大屏设置 |
| `update_dashboard_settings` | 修改大屏设置 |
| `reset_dashboard_settings` | 重置为默认设置 |
| `delete_dashboard_background` | 删除背景图 |
| `manage_pinned_product` | 管理固定产品（pin/unpin/status/list/reorder） |

### GitHub 集成
| 工具 | 用途 |
|------|------|
| `fetch_github_repo` | 获取 GitHub 仓库指标 |
| `list_github_tokens` | 查看 GitHub Token |

### 大屏事件
| 工具 | 用途 |
|------|------|
| `list_screen_events` | 查看大屏事件 |
| `get_event_stats` | 查看事件统计 |

### Scraper & 安全
| 工具 | 用途 |
|------|------|
| `debug_scraper` | 调试 HTML 抓取器 |
| `validate_url_security` | 校验 URL 安全性 |

### 用户信息
| 工具 | 用途 |
|------|------|
| `get_current_user` | 获取当前用户身份 |
