# GoodNewsRing Agent Skills MCP Server

将 GoodNewsRing 平台全部能力暴露为 MCP Tools，让 AI Agent 可以直接操作 GoodNewsRing 的指标、通知、告警、产品、团队等功能。

## 快速开始

### 安装

```bash
git clone https://github.com/GoodNewsRing/GoodNewsRingAgentSkills.git
cd GoodNewsRingAgentSkills
make build
```

或直接：

```bash
go build -o mcp-server ./cmd/mcp-server
```

### 配置

创建 `.env` 文件或设置环境变量：

```bash
# 必填：GoodNewsRing API 地址
export GOODNEWSRING_API_URL="http://localhost:8080"

# 认证方式 1：API Token（推荐）
export GOODNEWSRING_AUTH_MODE="api_token"
export GOODNEWSRING_API_TOKEN="your-api-token"

# 认证方式 2：GitHub Personal Access Token
export GOODNEWSRING_AUTH_MODE="github"
export GITHUB_PERSONAL_ACCESS_TOKEN="ghp_xxxxx"
```

### 启动

```bash
./mcp-server
```

MCP Server 通过 stdio 协议运行，直接接入支持 MCP 的 AI 客户端。

### 接入 Claude Code

在 `~/.claude/settings.json` 中添加：

```json
{
  "mcpServers": {
    "goodnewsring": {
      "command": "/path/to/mcp-server",
      "env": {
        "GOODNEWSRING_API_URL": "https://your-goodnewsring-server.com",
        "GOODNEWSRING_AUTH_MODE": "api_token",
        "GOODNEWSRING_API_TOKEN": "your-token"
      }
    }
  }
}
```

## 工具总览（53 个）

### 指标管理（9）
| 工具 | 用途 |
|------|------|
| `query_metrics` | 查询指标数据和趋势 |
| `create_metric` | 创建新指标 |
| `update_metric` | 修改指标配置 |
| `delete_metric` | 删除指标 |
| `toggle_metric_status` | 启停指标 |
| `report_metric` | 上报指标数据 |
| `trigger_pull` | 触发 HTTP Pull |
| `sync_github_metric` | 同步 GitHub 数据 |
| `get_product_metrics_history` | 产品指标历史 |

### 告警管理（3）
| 工具 | 用途 |
|------|------|
| `list_alerts` | 查看告警规则 |
| `create_alert` | 创建告警 |
| `manage_alert` | 更新/启停/删除/测试 |

### 通知管理（8）
| 工具 | 用途 |
|------|------|
| `create_notification` | 创建通知渠道 |
| `list_notifications` | 查看渠道列表 |
| `get_notification` | 获取渠道详情 |
| `update_notification` | 修改渠道配置 |
| `delete_notification` | 删除渠道 |
| `test_notification` | 测试已保存渠道 |
| `test_notification_config` | 不保存直接测试 |
| `preview_notification_template` | 预览模板 |

### 通知记录（3）
| 工具 | 用途 |
|------|------|
| `list_notification_records` | 发送记录 |
| `get_notification_stats` | 发送统计 |
| `get_notification_record` | 单条记录 |

### 产品管理（7）
| 工具 | 用途 |
|------|------|
| `list_products` | 产品列表 |
| `get_product` | 产品详情 |
| `create_product` | 创建产品 |
| `update_product` | 修改产品 |
| `delete_product` | 删除产品 |
| `get_current_user` | 用户信息 |
| `renew_user_token` | 重生 Token |

### 团队管理（5）
| 工具 | 用途 |
|------|------|
| `list_product_members` | 成员列表 |
| `add_product_member` | 添加成员 |
| `remove_product_member` | 移除成员 |
| `manage_invitation` | 邀请管理 |
| `get_product_webhook_url` | Webhook URL |

### API Token（3）
| 工具 | 用途 |
|------|------|
| `list_api_tokens` | Token 列表 |
| `create_api_token` | 创建 Token |
| `manage_api_token` | 续期/停用/删除 |

### 消息（3）
| 工具 | 用途 |
|------|------|
| `list_messages` | 消息列表 |
| `get_unread_message_count` | 未读数 |
| `manage_message` | 已读/删除 |

### 仪表盘（6）
| 工具 | 用途 |
|------|------|
| `get_dashboard_stats` | 统计概览 |
| `get_dashboard_settings` | 大屏设置 |
| `update_dashboard_settings` | 修改设置 |
| `reset_dashboard_settings` | 重置设置 |
| `delete_dashboard_background` | 删除背景 |
| `manage_pinned_product` | 固定产品 |

### GitHub（2）
| 工具 | 用途 |
|------|------|
| `fetch_github_repo` | 仓库指标 |
| `list_github_tokens` | GitHub Token |

### 大屏事件（2）
| 工具 | 用途 |
|------|------|
| `list_screen_events` | 事件列表 |
| `get_event_stats` | 事件统计 |

### Scraper & 安全（2）
| 工具 | 用途 |
|------|------|
| `debug_scraper` | 抓取调试 |
| `validate_url_security` | URL 安校验 |

## Skills 声明式定义

`skills/skills/` 目录包含 12 个 Skill 定义文件，每个 SKILL.md 使用 frontmatter 格式：

```yaml
---
name: metric-monitoring
description: 当用户需要查询、上报或监控指标数据时触发的 Skill
triggers:
  - 指标
  - metric
  - 监控
---
```

AI 客户端通过匹配 triggers 中的关键词来选择合适的 Skill。

## 项目结构

```
GoodNewsRingAgentSkills/
├── cmd/mcp-server/main.go     # MCP Server 入口
├── internal/
│   ├── config/config.go       # 环境变量配置
│   └── tools/
│       ├── api_client.go      # HTTP 客户端（双认证）
│       ├── register.go        # 工具注册入口
│       ├── metric_tools.go    # 9 个指标工具
│       ├── notification_tools.go  # 8 个通知工具
│       ├── notification_record_tools.go  # 3 个记录工具
│       ├── alert_tools.go     # 3 个告警工具
│       ├── product_tools.go   # 7 个产品/用户工具
│       ├── team_tools.go      # 5 个团队/邀请工具
│       ├── api_token_tools.go # 3 个 Token 工具
│       ├── message_tools.go   # 3 个消息工具
│       ├── dashboard_tools.go # 6 个仪表盘工具
│       ├── github_tools.go    # 2 个 GitHub 工具
│       ├── screen_event_tools.go  # 2 个大屏事件工具
│       └── scraper_tools.go   # 2 个抓取/安全工具
├── skills/skills/             # 12 个 Skill 定义
└── Makefile                   # 构建脚本
```

## 认证方式

### API Token（推荐）

1. 在 GoodNewsRing 中创建 API Token（scope=user 即可）
2. 设置 `GOODNEWSRING_AUTH_MODE=api_token` 和 `GOODNEWSRING_API_TOKEN`

### GitHub PAT

1. 创建 GitHub Personal Access Token
2. 设置 `GOODNEWSRING_AUTH_MODE=github` 和 `GITHUB_PERSONAL_ACCESS_TOKEN`
3. Server 自动用 PAT 换取 JWT，23 小时自动续期

## 开发

```bash
make build    # 编译
make run      # 运行（需要环境变量）
make clean    # 清理
```