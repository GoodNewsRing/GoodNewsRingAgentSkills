---
name: notification-push
description: 当用户需要发送通知或管理通知渠道时触发的 Skill
triggers:
  - 通知
  - 推送
  - notification
  - 钉钉
  - 飞书
  - 企业微信
  - Telegram
  - Slack
  - Discord
  - Server酱
---

# 通知推送

本 Skill 引导 Agent 使用 GoodNewsRing 通知相关工具。

## 可用工具

| 工具 | 用途 |
|------|------|
| `send_notification` | 发送通知到指定渠道 |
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

## 使用步骤

1. 使用 `list_notifications` 查看产品已配置的通知渠道
2. 使用 `send_notification` 发送通知到指定渠道
3. 使用 `test_notification` 测试渠道连通性
