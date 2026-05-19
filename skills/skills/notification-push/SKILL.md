---
name: notification-push
description: 当用户想要在 GoodNewsRing 中创建、查看或测试通知渠道配置时触发
triggers:
  - 创建通知
  - 配置通知
  - 通知渠道
  - 钉钉通知
  - 飞书通知
  - 企业微信通知
  - webhook 通知
  - notification
  - alert channel
---

# 通知推送

管理 GoodNewsRing 产品的通知渠道配置。

## 可用工具

| 工具 | 用途 |
|------|------|
| `create_notification` | 为产品创建通知渠道配置 |
| `list_notifications` | 查看产品的通知渠道列表 |
| `test_notification` | 测试通知渠道连通性 |

## 支持的渠道类型

- dingtalk (钉钉)
- wecom (企业微信)
- feishu (飞书)
- email (邮件)
- telegram
- slack
- discord
- serverchan (Server酱)
- webhook

## 执行步骤

1. 使用 `list_notifications` 查看产品已有的通知渠道
2. 使用 `create_notification` 创建新的通知渠道配置
3. 使用 `test_notification` 测试新创建的通知渠道

## 示例

创建一个 Webhook 通知渠道：

1. 调用 `create_notification`，参数：product_id="1", channel_type="webhook", name="部署通知", config='{"webhook_url":"https://example.com/hook"}'
2. 调用 `test_notification`，参数：notification_id="返回的 ID"
