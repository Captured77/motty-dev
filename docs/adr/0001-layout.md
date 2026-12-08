# 0001 模块划分与依赖方向

- 状态：已采纳
- 日期：2026-12-07

## 背景

本项目以学习 Go 为目的，复刻并优化 SSH 客户端 motty。
motty 的 GUI 依赖外部框架 Viva，且其内核（internal/term）存在对 UI 框架类型的耦合。

## 决策

1. 单模块 `mottydev`，所有内部包放在 `internal/`，可执行入口放在 `cmd/`。
2. 内核包（sshconn、vt、sftp、forward、store、input）**禁止 import 任何 UI 依赖**。
3. 前端只通过 `internal/frontend` 定义的 `Snapshot` 与 `Event` 与内核交互。
4. 每个包必须携带 `_test.go`，核心包使用「fake + 黄金用例 + fuzz + benchmark」四层测试。
5. 提交前必须通过 `make check`（gofmt + go vet + go test -race）。
6. 只读参考 motty，不复制其代码；所有设计决策以 ADR 记录。

## 后果

- 正面：内核可独立测试、可被 TUI/Web/GUI 等多个前端复用。
- 正面：`go test -race` 作为常设门禁，早期暴露数据竞争。
- 负面：相比一次性写死 UI，需要额外维护 frontend 契约层。
- 后续处理：阶段 8 正式定义 `internal/frontend` 的契约接口。
