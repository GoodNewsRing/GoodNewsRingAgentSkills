---
name: notification-push
description: 管理通知渠道配置和模板预览
triggers:
  - 创建通知
  - 配置通知
  - 通知渠道
  - 钉钉通知
  - 飞书通知
  - 企业微信通知
  - webhook 通知
  - 通知模板
  - notification
---

# 通知推送

管理 GoodNewsRing 产品的通知渠道配置。

## 可用工具

| 工具 | 用途 |
|------|------|
| `create_notification` | 创建通知渠道配置 |
| `list_notifications` | 查看通知渠道列表 |
| `get_notification` | 获取单个通知渠道详情 |
| `update_notification` | 修改通知渠道配置 |
| `delete_notification` | 删除通知渠道配置 |
| `test_notification` | 测试已保存的通知渠道 |
| `test_notification_config` | 不保存直接测试配置 |
| `preview_notification_template` | 预览通知模板渲染效果 |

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
2. 使用 `test_notification_config` 先验证配置是否正确（不保存）
3. 使用 `create_notification` 创建通知渠道配置
4. 使用 `preview_notification_template` 预览模板效果
5. 使用 `test_notification` 测试已保存的渠道连通性
