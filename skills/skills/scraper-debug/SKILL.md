---
name: scraper-debug
description: 调试 HTML 抓取器和校验 URL 安全性
triggers:
  - 抓取
  - 爬虫
  - scraper
  - xpath
  - css selector
  - URL安全
  - SSRF
---

# Scraper 调试

调试 HTML 抓取器配置和校验 URL 安全性。

## 可用工具

| 工具 | 用途 |
|------|------|
| `debug_scraper` | 测试 XPath/CSS 选择器能否从指定 URL 提取数据 |
| `validate_url_security` | 校验 URL 安全性（SSRF 防护、私有 IP 检测） |

## 执行步骤

1. 使用 `validate_url_security` 先确认目标 URL 安全
2. 使用 `debug_scraper` 测试选择器配置
3. 根据返回结果调整选择器或正则表达式
