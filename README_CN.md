# sunsetknit

> **零依赖代码库 LLM 模型 ID 下线预警、未锁版本别名与降本迁移扫描器（`SN001`–`SN006`）— 自动定位已退役 404 模型、弃用快照、滚动别名、高价旧模型与混用向量模型，支持 SARIF 2.1.0。**

生产代码库往往在 Python / TypeScript / Go / YAML / JSON 中散落大量硬编码模型名。`sunsetknit` 离线毫秒级递归扫描全仓 40+ OpenAI / Anthropic / Google 模型 ID（最长匹配避免误报已锁日期快照），给出直接替代方案与成本降幅，并拦截混用 `ada-002` 与 `embedding-3-small` 导致的向量空间错位事故。

## 核心特性

- **6 项生命周期与成本规则（`SN001`–`SN006`）**：覆盖已退役 404 模型、即将下线弃用模型、未锁日期滚动别名、高价旧模型（附降本幅度）、跨多文件分散硬编码与多向量模型混用。
- **内置 40+ 模型目录**：运行 `sunsetknit catalog` 即可查看全部内置模型状态与替代建议。
- **CI / 安全平台集成**：原生支持 Table / JSON / PR Markdown / **SARIF 2.1.0**。
- **零外部依赖**：纯 Go 1.22+ 标准库实现，自带 `sunsetknit demo` 离线对比演示。

## 快速开始

```bash
go install github.com/zhaizhoux/sunsetknit/cmd/sunsetknit@latest

# 运行内置离线演示（老旧分散代码库 vs 集中锁版本代码库）
sunsetknit demo

# 扫描当前仓库并导出 SARIF 2.1.0
sunsetknit scan . --format sarif
sunsetknit catalog
```

## 开源协议

MIT License，详见 [LICENSE](LICENSE)。
