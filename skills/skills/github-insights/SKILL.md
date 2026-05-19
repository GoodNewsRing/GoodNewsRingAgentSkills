---
name: github-insights
description: 当用户需要查看 GitHub 仓库指标或管理 GitHub Token 时触发的 Skill
triggers:
  - GitHub
  - Stars
  - Forks
  - 仓库指标
  - github
  - 开源项目
---

# GitHub 洞察

本 Skill 引导 Agent 使用 GoodNewsRing GitHub 相关工具。

## 可用工具

| 工具 | 用途 |
|------|------|
| `fetch_github_repo` | 获取 GitHub 仓库的指标数据（Stars、Forks、Issues、PRs 数量） |
| `list_github_tokens` | 查看配置的 GitHub API Token 列表和 Rate Limit 状态 |

## 使用步骤

1. 使用 `fetch_github_repo` 获取仓库最新指标，可指定 `include_history` 查看历史趋势
2. 使用 `list_github_tokens` 查看 Token 的 Rate Limit 状态，确认 API 配额
