---
name: messaging
description: 查看和管理用户消息
triggers:
  - 消息
  - 未读
  - message
  - inbox
  - unread
---

# 消息系统

查看和管理 GoodNewsRing 中的系统消息。

## 可用工具

| 工具 | 用途 |
|------|------|
| `list_messages` | 查询消息列表（分页+状态过滤） |
| `get_unread_message_count` | 查询未读消息数量 |
| `manage_message` | 管理消息（标记已读/全部已读/删除） |

## 执行步骤

1. 使用 `get_unread_message_count` 查看是否有未读消息
2. 使用 `list_messages` 查看消息列表
3. 使用 `manage_message`（action=read）标记已读
