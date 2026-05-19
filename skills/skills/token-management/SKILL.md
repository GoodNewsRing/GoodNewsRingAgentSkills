---
name: token-management
description: 管理 API Token 和用户认证
triggers:
  - token
  - API密钥
  - 密钥
  - 续期
  - 认证
  - API key
---

# Token 管理

管理 API Token 的创建、续期和权限控制。

## 可用工具

| 工具 | 用途 |
|------|------|
| `list_api_tokens` | 查看当前用户的所有 Token |
| `create_api_token` | 创建 scoped Token（user/product/metric） |
| `manage_api_token` | 管理 Token 生命周期（续期/停用/删除） |
| `renew_user_token` | 重新生成当前用户的 API Token |

## Token 作用域

- user：用户级，访问用户所有资源
- product：产品级，限定特定产品
- metric：指标级，限定特定指标

## 执行步骤

1. 使用 `list_api_tokens` 查看已有 Token
2. 使用 `create_api_token` 创建最小权限 Token
3. 使用 `manage_api_token`（action=renew）续期即将过期的 Token
4. 使用 `manage_api_token`（action=deactivate）停用不再需要的 Token
