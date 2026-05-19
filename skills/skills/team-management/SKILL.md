---
name: team-management
description: 管理产品团队成员和邀请
triggers:
  - 团队
  - 成员
  - 邀请
  - team
  - member
  - invitation
  - invite
  - webhook url
---

# 团队管理

管理产品团队成员和邀请流程。

## 可用工具

| 工具 | 用途 |
|------|------|
| `list_product_members` | 查看产品成员列表 |
| `add_product_member` | 添加成员到产品 |
| `remove_product_member` | 从产品中移除成员 |
| `manage_invitation` | 管理邀请（创建/列表/查看/接受/拒绝/取消） |
| `get_product_webhook_url` | 获取产品的 GitHub Webhook URL |

## 执行步骤

1. 使用 `list_product_members` 查看当前成员
2. 使用 `manage_invitation` 创建邀请（action=create）
3. 使用 `get_product_webhook_url` 获取 Webhook URL 配置到 GitHub 仓库
