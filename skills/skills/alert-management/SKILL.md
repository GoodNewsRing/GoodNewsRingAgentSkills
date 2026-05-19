---
name: alert-management
description: 管理指标告警规则
triggers:
  - 告警
  - 预警
  - 报警
  - alert
  - 语音播报
  - 音频
---

# 告警管理

管理指标告警规则的创建、配置和测试。

## 可用工具

| 工具 | 用途 |
|------|------|
| `list_alerts` | 查看指标的所有告警规则 |
| `create_alert` | 创建告警规则（语音播报/音频播放） |
| `manage_alert` | 管理告警（更新/启停/删除/测试） |

## 支持的告警类型

- speech：语音播报（需配置 speech_text）
- audio：音频播放（需配置 audio_file）

## 执行步骤

1. 使用 `list_alerts` 查看指标已有的告警规则
2. 使用 `create_alert` 创建新告警规则
3. 使用 `manage_alert`（action=test）测试告警
4. 使用 `manage_alert`（action=toggle）启停告警
