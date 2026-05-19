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

## 可用工具

### 指标管理
| 工具 | 用途 |
|------|------|
| `query_metrics` | 查询指标数据和历史趋势 |
| `report_metric` | 上报指标数据 |
| `trigger_pull` | 触发 HTTP Pull 拉取数据 |

### 通知管理
| 工具 | 用途 |
|------|------|
| `send_notification` | 发送通知 |
| `list_notifications` | 查看通知渠道列表 |
| `test_notification` | 测试通知渠道连通性 |

### GitHub 集成
| 工具 | 用途 |
|------|------|
| `fetch_github_repo` | 获取 GitHub 仓库指标 |
| `list_github_tokens` | 查看 GitHub API Token |

### 产品管理
| 工具 | 用途 |
|------|------|
| `list_products` | 查看用户的产品列表 |
| `get_product` | 查看产品详情 |
| `create_product` | 创建新产品 |

### 大屏事件
| 工具 | 用途 |
|------|------|
| `list_screen_events` | 查看产品大屏事件 |
| `get_event_stats` | 查看事件统计 |
