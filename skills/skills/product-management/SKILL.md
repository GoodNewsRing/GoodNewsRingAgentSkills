---
name: product-management
description: 当用户需要管理 GoodNewsRing 产品时触发的 Skill
triggers:
  - 产品
  - product
  - 创建产品
  - 产品列表
  - 产品详情
---

# 产品管理

本 Skill 引导 Agent 使用 GoodNewsRing 产品管理工具。

## 可用工具

| 工具 | 用途 |
|------|------|
| `list_products` | 查看当前用户的所有产品列表 |
| `get_product` | 查看单个产品的详细信息 |
| `create_product` | 创建新产品 |
| `update_product` | 修改产品配置 |
| `delete_product` | 删除产品 |
| `get_current_user` | 获取当前用户身份 |
| `renew_user_token` | 重新生成用户 API Token |

## 使用步骤

1. 使用 `list_products` 查看所有产品
2. 使用 `get_product` 查看某个产品的详细信息
3. 使用 `create_product` 创建新产品
