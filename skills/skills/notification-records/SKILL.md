---
name: notification-records
description: 查询通知发送记录和发送统计
triggers:
  - 通知记录
  - 发送记录
  - 通知统计
  - notification record
  - delivery status
---

# 通知记录

查询通知渠道的发送历史和统计信息。

## 可用工具

| 工具 | 用途 |
|------|------|
| `list_notification_records` | 查询通知渠道的发送记录（分页+状态过滤） |
| `get_notification_stats` | 查询通知渠道的发送统计（成功率、失败率） |
| `get_notification_record` | 获取单条发送记录详情 |

## 执行步骤

1. 使用 `get_notification_stats` 查看发送统计概况
2. 使用 `list_notification_records` 查看具体发送记录
3. 使用 `get_notification_record` 查看失败记录的详情
