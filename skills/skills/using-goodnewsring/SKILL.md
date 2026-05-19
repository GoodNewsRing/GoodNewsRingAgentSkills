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

## 可用工具（24 个）

### 指标管理
| 工具 | 用途 |
|------|------|
| `query_metrics` | 查询指标数据和历史趋势 |
| `create_metric` | 在产品下创建新指标 |
| `update_metric` | 修改指标配置 |
| `toggle_metric_status` | 启用/停用指标 |
| `report_metric` | 上报指标数据 |
| `trigger_pull` | 触发 HTTP Pull 拉取数据 |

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
| `test_notification` | 测试通知渠道连通性 |

### 产品管理
| 工具 | 用途 |
|------|------|
| `list_products` | 查看用户的产品列表 |
| `get_product` | 查看产品详情 |
| `create_product` | 创建新产品 |
| `update_product` | 修改产品配置 |
| `delete_product` | 删除产品 |

### API Token 管理
| 工具 | 用途 |
|------|------|
| `list_api_tokens` | 查看当前用户的 API Token |
| `create_api_token` | 创建 scoped API Token |
| `manage_api_token` | 续期/停用/删除 Token |

### GitHub 集成
| 工具 | 用途 |
|------|------|
| `fetch_github_repo` | 获取 GitHub 仓库指标 |
| `list_github_tokens` | 查看 GitHub API Token |

### 大屏事件
| 工具 | 用途 |
|------|------|
| `list_screen_events` | 查看产品大屏事件 |
| `get_event_stats` | 查看事件统计 |

### 用户信息
| 工具 | 用途 |
|------|------|
| `get_current_user` | 获取当前用户身份和权限 |
