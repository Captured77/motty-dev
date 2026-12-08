# Motty-dev 实施计划

> 目标：以学习 Go 为主线，复刻并优化 `motty`（SSH 客户端）的核心能力。
> 参考仓库：`/home/poweruser/huoshangbing/c/oliver/tosding/github/motty`（**只读参考，不复制代码**）。
> 工作目录：`/home/poweruser/huoshangbing/c/oliver/tosding/golang/motty-dev`。

---

## 0. 目标与约束

### 已确认的前提

| 项目             | 决定                                                                 |
| ---------------- | -------------------------------------------------------------------- |
| 首要目标         | 学 Go（以做代练），同时逐步做出 motty 的优化版                       |
| 起手方式         | 先读懂 motty，再闭卷重写                                             |
| v0.1 功能边界    | SSH + 终端 + 主机配置、SFTP、端口转发                                |
| 明确不做（v0.1） | AI 助手、Mosh、RDP、VNC、多机同步                                    |
| 前端形态         | TUI、Web、Go GUI、Viva 四者都要，但**串行交付**                |
| 投入节奏         | 每周 10h+                                                            |
| 代码来源纪律     | 闭卷：读 45 分钟 → 写笔记 → 关文件 → 自己设计 → 实现 → 对照差异 |

### 两个已确认的事实（影响路线）

1. `motty` 的 GUI 依赖 `github.com/vivaui/viva`，通过 `replace ... => ../viva` 指向仓库外目录。
   本机 `github/` 下只有 `motty`，**没有 `viva` 源码**。因此「原样对齐 Viva」是有前置风险的阶段。
2. `motty/go.mod` 声明 `go 1.27.0`，本机不一定具备该工具链。
   本项目**不对齐该版本**，`go.mod` 只声明实际需要的下限（以本机可安装的最新稳定版为准）。

---

## 1. 总体策略：内核优先、UI 可替换

```raw
                    ┌──────────────────────────────────────────┐
                    │  frontend 契约                            │
                    │  Snapshot(单元格/属性/光标) + Event(键鼠/尺寸) │
                    └───────────────┬──────────────────────────┘
                                    │
   ┌────────────┬──────────────┬────┴─────┬──────────────┐
   │ TUI(tcell) │ Web(ws+xterm)│ Fyne/Gio │ Viva(可选)   │
   └────────────┴──────────────┴──────────┴──────────────┘
                                    │
                    ┌───────────────┴──────────────────────────┐
                    │  core（零 UI 依赖）                        │
                    │  sshconn · vt · sftp · portforward · store │
                    └──────────────────────────────────────────┘
```

#### 三条硬规则：

1. `internal/vt`、`internal/sshconn`、`internal/sftp`、`internal/forward` 不允许 import 任何 UI 包。
2. 前端只通过 `frontend.Snapshot` 读取状态，通过 `frontend.Event` 发送输入；不得直接调用内核内部结构。
3. M1 之前不碰 Web/GUI，避免内核被 UI 需求带偏。

---

## 2. 阶段路线

### 里程碑总览

| 里程碑 | 内容                                             | 预计周数（10h/周） |
| ------ | ------------------------------------------------ | ------------------ |
| M1     | TUI 版 v0.1：SSH + 终端 + 配置 + SFTP + 端口转发 | 约 10 周           |
| M2     | 前端抽象 + Web 版                                | +2 周              |
| M3     | Go GUI 版                                        | +3 周              |
| M4     | Viva 对齐（可选）                                | +2~4 周            |
| M5     | 性能对标与优化                                   | 持续               |

---

### 阶段 0：工程基线（0.5 周）

#### 任务

- `go mod init mottydev`
- 建立目录骨架：`cmd/`、`internal/`、`docs/adr/`、`notes/motty/`、`testdata/`
- `Makefile` 目标：`fmt`、`vet`、`test`、`test-race`、`bench`、`fuzz`、`check`（`fmt` + `vet` + `test-race`）
- GitHub Actions：`go vet ./...` + `go test -race ./...`
- 写第一份 ADR：`docs/adr/0001-layout.md`（模块划分与依赖方向）

#### 阅读

- `motty/README.md`
- `motty/docs/development.md`
- `motty/Makefile`（注意它对 race 测试做的包切片）
- `motty/go.mod`

#### Go 学习点

- module / package 组织、内部包可见性、构建标签
- CI 与 `-race` 的意义

#### 验收

- `make check` 全绿（即使只有空包）

#### 日期

2026-12-08

---

### 阶段 1：SSH 连接与认证内核（2 周）

#### 任务

- `Dial(ctx) (Conn, error)` 状态机：
  `Connecting → HostKeyPrompt → Authenticating → Connected / Failed / Closed`
- 自有 `known_hosts` 解析与校验（指纹比对、`@cert-authority` 可选）
- 认证方式：SSH agent、私钥文件（含加密私钥口令）、密码、keyboard-interactive（多问题合并成一个对话框模型）
- ProxyJump 多跳、ProxyCommand、keepalive（`ServerAliveInterval`）
- 连接对象以「快照 + 方法」暴露状态，**不把 `*ssh.Client` 泄给 UI**

#### 阅读

- `motty/internal/sshconn/conn.go`（状态机与 Prompt 模型）
- `motty/internal/sshconn/hostkey.go`
- `motty/internal/sshconn/auth.go`
- `motty/internal/sshconn/algorithms.go`
- `motty/internal/sshconn/proxy.go`、`proxycommand.go`
- `motty/internal/knownhosts/knownhosts.go`
- `motty/internal/keyidentity/keyidentity.go`
- `motty/internal/ppk/ppk.go`（可选，先只做 OpenSSH 私钥）

#### Go 学习点

- `context` 取消传播与超时
- goroutine 生命周期（谁启动、谁关闭、如何避免泄漏）
- `atomic` / channel 做状态快照
- `errors.Is/As` 与哨兵错误（`ErrHostKeyChanged`、`ErrAuthFailed` 等）

#### 验收

- 对 docker 起的真实 sshd 完成连接与命令执行
- 主机密钥变更必须被拒绝
- 认证失败、取消、超时各有用例
- `go test -race` 通过

---

### 阶段 2：终端内核（2.5 周，学习价值最高）

#### 任务

- VT 解析状态机（ground / escape / csi / osc / dcs）
- 屏幕模型：主屏 + 备用屏、光标、属性、滚动回看（环形缓冲）
- SGR：16 / 256 / truecolor
- 宽字符与组合字符（CJK、emoji 的宽度与占位）
- resize reflow（改变宽度时按逻辑行重排，而不是直接截断）
- 选区与复制、可见文本搜索
- 单元格快照与增量 diff（为后续多前端准备）

#### 刻意优化（相对 motty）

motty 的 `internal/term/keys.go` 中 `EncodeKey` 直接接收 UI 框架的 `gfx.Key` / `gfx.Modifiers`，
导致终端内核与 GUI 框架耦合。本项目定义自有 `input.Key` / `input.Modifiers`，
终端内核保持零 UI 依赖。

#### 阅读

- `motty/internal/term/parser.go`
- `motty/internal/term/terminal.go`
- `motty/internal/term/cell.go`
- `motty/internal/term/csi.go`
- `motty/internal/term/resize.go`
- `motty/internal/term/screen_diff.go`
- `motty/internal/term/width.go`
- `motty/internal/term/selection.go`

#### Go 学习点

- `[]byte` 流式解析与零拷贝
- 环形缓冲、索引与内存复用
- `testing.B` + `-benchmem` 建立基线
- `go test -fuzz` 找解析器的边界崩溃

#### 验收

- vttest 常见序列（光标移动、SGR、备用屏、区域滚动、折行）的黄金用例
- CJK 与 emoji 宽度用例（这条必须在本阶段过，别留到 GUI）
- `FuzzParser` 跑 30s 无 panic
- 基准测试有可比较的 `allocs/op`

---

### 阶段 3：TUI 前端 v0.1（1.5 周）

#### 任务

- 选型：**tcell**（单元格栅格 + 事件循环），不用 bubbletea 的字符串模型
- 主机列表、连接对话框、标签页、分屏、终端视图、状态栏
- 输入编码走阶段 2 的 `input` 包；粘贴多行需二次确认

#### Go 学习点

- 事件循环与状态机
- 接口抽象（把 tcell 的 Screen 包一层，方便测试）
- 终端尺寸变化（SIGWINCH / resize 事件）

#### 验收

- 人工清单：连接、输入、粘贴、折行、resize、断线重连、退出清理
- 无 goroutine 泄漏（`go test -race` + 退出后 goroutine dump 检查）

---

### 阶段 4：配置与凭据存储（1 周）

#### 任务

- SQLite（`modernc.org/sqlite`，纯 Go 无 cgo）
- schema 版本号（epoch）与迁移；未知字段保留，冲突编辑报错而不是覆盖
- 凭据 vault：AES-256-GCM；密钥优先放系统钥匙串，无钥匙串时回退到旁路 key 文件
- 配置写入做「与上次保存内容比对」，避免写同样的字节

#### 阅读

- `motty/internal/configstore/store.go`
- `motty/internal/configstore/patch.go`
- `motty/internal/configstore/stamp.go`
- `motty/internal/vault/`
- `motty/internal/datadir/`

#### Go 学习点

- `database/sql`、事务、迁移
- `crypto/aes` + `cipher.GCM` 的正确用法（nonce、AAD）
- 接口 + fake 做存储测试
- `os.UserConfigDir` 与跨平台路径

#### 验收

- 旧 schema 自动升级用例
- 错误密码 / vault 损坏 / key 文件缺失各有明确错误
- 数据库文件权限正确（0600）

---

### 阶段 5：SFTP（1.5 周）

#### 任务

- 先基于 `pkg/sftp` 实现 `Remote` 接口（`Getwd/ReadDir/Open/Create/Rename/Remove/Chmod/Lstat`）
- 浏览、多选、递归上传下载
- 有界并发传输队列（可配置并发上限）、进度、取消、重试、断点续传
- 替换文件时：写临时文件 → 校验 → 原子 rename

#### 阅读

- `motty/internal/sftpclient/client.go`（`Remote` 接口设计）
- `motty/internal/sftpclient/worker.go`（调度器与并发控制）
- `motty/internal/sftpclient/transfer_files.go`
- `motty/internal/sftpclient/walk.go`
- `motty/internal/scpclient/`（可选，先不做 SCP 回退）

#### Go 学习点

- 接口隔离（本地 FS 与远端 FS 同一接口）
- worker pool / 信号量 / `errgroup`
- `io.CopyBuffer`、`io.ReaderAt` / `io.WriterAt`
- 取消传播：取消一个任务不影响其他任务

#### 验收

- 大文件中途断开后续传字节数正确
- 并发上限可观测（测试断言同时运行数）
- 取消后无泄漏 goroutine、无残留临时文件

---

### 阶段 6：端口转发（1 周）

#### 任务

- local（-L）、remote（-R）、dynamic SOCKS5（-D）
- 规则持久化；生命周期绑定所属 session，session 关闭即停止
- 默认只监听 loopback

#### 阅读

- `motty/internal/portforward/forward.go`
- `motty/internal/sshconn/listen.go`

#### Go 学习点

- `net.Listener` / `net.Conn` 与双工 `io.Copy`
- 超时与半关闭（`CloseWrite`）
- 优雅关闭与 `context`

#### 验收

- 本地起 HTTP 服务，-L 与 -D 均可访问
- -R 回连用例（容器内访问宿主端口）
- 关闭 session 后监听端口确实释放

---

### 阶段 7：v0.1 收口（1 周）→ **M1**

#### 任务

- `docker-compose` 端到端环境：sshd + sftp + 目标 web 服务
- 覆盖率报告（`go tool cover`），核心包目标 ≥ 70%
- `goreleaser` 出 linux/darwin/windows 快照构建
- 补 README、ADR、`docs/PLAN.md` 勾选进度
- 打 tag `v0.1.0`

#### 验收

- `make check` + e2e 全绿
- 三平台 `goreleaser --snapshot` 成功
- 手动全流程走查通过（连接 → 操作 → 传输 → 转发 → 退出）

---

### 阶段 8：前端抽象 + Web 版（2 周）→ **M2**

#### 任务

- 抽出 `internal/frontend`：
  - `Snapshot`：单元格网格 + 属性 + 光标 + 尺寸
  - `Delta`：基于阶段 2 的 `ScreenDiff` 的增量帧
  - `Event`：按键、鼠标、粘贴、resize
- `cmd/mottydev-web`：Go 后端 + websocket；浏览器侧用 xterm.js 只做「哑渲染」，
  终端语义仍由 Go 内核负责（这样四个前端渲染结果一致）
- 帧协议：优先自定义二进制（长度前缀 + 变长字段），JSON 仅用于调试

#### Go 学习点

- 自定义二进制编解码、缓冲复用
- websocket 并发写（单写者 + 发送队列）
- 背压：慢客户端不能拖垮内核

#### 验收

- 同一份 VT 输入序列，TUI 与 Web 渲染出的单元格网格完全一致（一致性用例）
- 慢客户端（人为限速）不会导致内核阻塞

---

### 阶段 9：Go GUI（3 周）→ **M3**

#### 任务

- 首选 **Fyne**（进度优先）；想贴近 Viva 的立即模式模型再考虑 **Gio**
- 关键难点：把单元格网格画到 `image.RGBA`，字体用 `go-text/typesetting` 或 `golang.org/x/image/font` 自行排版
- 输入法与 CJK 渲染是本阶段最大隐藏成本

#### Go 学习点

- `runtime.LockOSThread` 与 UI 线程亲和
- 帧调度（只在脏区域重绘）
- 纯 Go 图形栈、内存分配与 GC 压力

#### 验收

- 窗口版跑通 M1 全部功能
- 单帧耗时与大输出（`yes` 刷屏）下的内存有基线数据

---

### 阶段 10：Viva 对齐（2~4 周，可选）→ **M4**

#### 前置条件

- 能获取 `github.com/vivaui/viva` 源码，并确认许可证允许
- 本机目前没有 `../viva`，需先单独解决

#### 任务

- 阅读 Viva 的 tree / paint / 事件模型
- 实现 `cmd/mottydev-viva`，复用同一套 `frontend` 契约
- 与 motty 同场景截图对比

#### 如果拿不到 Viva

- 降级方案：按 Viva 的「声明式树 + 立即模式 paint」模型，自写一个迷你框架，
  目标改为「理解这套模型」，不追求与原项目二进制可比。

#### 验收

- 同一内核在 Viva 前端跑通
- 关键界面与 motty 的差异清单（有意差异要写理由）

---

### 阶段 11：优化与对标（持续）→ **M5**

#### 对标指标

- 启动时间
- 空闲内存（RSS）
- paint 单帧耗时（大输出、分屏、resize 三种场景）
- 大输出吞吐（MB/s）
- 二进制体积

#### 优化清单

1. 内核去 UI 耦合（阶段 2 已完成一部分）
2. 拆分巨型状态对象：按域拆成 `hostStore` / `sessionStore` / `uiState`，依赖显式注入
   （motty 的 `workbench.State` 有上百字段，是明确的改进空间）
3. 零拷贝 diff：复用 buffer，避免每帧分配
4. 结构化日志（`log/slog`）+ 关键路径 trace
5. `benchstat` 回归门禁：性能回归超过阈值则 CI 失败

#### 验收

- `benchstat old.txt new.txt` 前后对比表
- pprof CPU / heap 火焰图存档到 `docs/bench/`

---

## 3. 闭卷重写纪律（贯穿全程）

每进入一个新主题，按以下 5 步走：

1. **读**：45 分钟，只读 motty 对应包，允许看接口签名和注释，不做笔记摘抄
2. **记**：写 `notes/motty/NN-主题.md`，只写自己的理解、接口草图、疑问
3. **关**：关闭参考文件
4. **写**：先写 10 行设计说明，再实现
5. **对照**：实现完回看 motty，把差异写进同一条笔记的「差异与教训」小节

每阶段结束时写 **3 条教训**，作为下一阶段的输入。

---

## 4. Go 学习点映射

| Go 主题                                      | 对应阶段 |
| -------------------------------------------- | -------- |
| 包组织与依赖方向                             | 0        |
| 接口与组合                                   | 1、5、8  |
| goroutine / channel / context                | 1、5、6  |
| 测试金字塔（fake / 黄金用例 / fuzz / bench） | 2、3、7  |
| `database/sql` 与事务                      | 4        |
| crypto 正确用法                              | 4        |
| 网络编程（TCP / 双工 / 半关闭）              | 1、5、6  |
| 二进制协议与背压                             | 8        |
| 图形与线程亲和                               | 9、10    |
| 性能分析（pprof / benchstat / escape）       | 2、11    |

---

## 5. 目录规划

```raw
motty-dev/
├── cmd/
│   ├── mottydev-tui/        # 阶段 3
│   ├── mottydev-web/        # 阶段 8
│   ├── mottydev-gui/        # 阶段 9
│   └── mottydev-viva/       # 阶段 10（可选）
├── internal/
│   ├── sshconn/             # 阶段 1
│   ├── knownhosts/          # 阶段 1
│   ├── input/               # 阶段 2（自有键鼠类型）
│   ├── vt/                  # 阶段 2
│   ├── sftp/                # 阶段 5
│   ├── forward/             # 阶段 6
│   ├── store/               # 阶段 4
│   ├── vault/               # 阶段 4
│   └── frontend/            # 阶段 8
├── docs/
│   ├── PLAN.md              # 本文件
│   ├── adr/                 # 架构决策记录
│   └── bench/               # 性能基线存档
├── notes/motty/             # 闭卷笔记
├── testdata/                # VT 序列黄金用例等
├── Makefile
└── README.md
```

---

## 6. 每周节奏与验收门禁

- 每周至少一次 `make check` 全绿后提交
- 每个阶段结束：打 tag `v0.x.0`、更新本文件的进度表、写 3 条教训
- 每个阶段开始前：先写 `notes/motty/NN-主题.md`，再动手
- 提交信息格式：`阶段N: 具体改动`

### 进度表

| 阶段         | 状态   | 完成日期 | 备注 |
| ------------ | ------ | -------- | ---- |
| 0 工程基线   | 未开始 |          |      |
| 1 SSH 内核   | 未开始 |          |      |
| 2 终端内核   | 未开始 |          |      |
| 3 TUI v0.1   | 未开始 |          |      |
| 4 配置与凭据 | 未开始 |          |      |
| 5 SFTP       | 未开始 |          |      |
| 6 端口转发   | 未开始 |          |      |
| 7 v0.1 收口  | 未开始 |          |      |
| 8 Web 版     | 未开始 |          |      |
| 9 Go GUI     | 未开始 |          |      |
| 10 Viva 对齐 | 未开始 |          |      |
| 11 优化对标  | 未开始 |          |      |

---

## 7. 风险与备案

| 风险                          | 影响               | 备案                                             |
| ----------------------------- | ------------------ | ------------------------------------------------ |
| 四个前端导致范围翻倍          | 内核迟迟不完成     | M1 之前不碰 Web/GUI                              |
| 拿不到 Viva 源码              | 阶段 10 无法进行   | 降级为自写迷你框架，或跳过                       |
| motty 要求 go 1.27            | 本地无法编译原项目 | 本项目只声明实际需要的版本下限                   |
| GUI 的 CJK / 输入法成本被低估 | 阶段 9 返工        | 阶段 2 就纳入 CJK 黄金用例；阶段 9 前做 IME 预研 |
| 闭卷变成抄写                  | 学不到东西         | 强制「笔记 → 关文件 → 设计说明」三步           |

---

## 8. 相关参考文件（只读）

| 用途                 | 路径                                                            |
| -------------------- | --------------------------------------------------------------- |
| SSH 状态机与认证     | `motty/internal/sshconn/conn.go`、`hostkey.go`、`auth.go` |
| VT 解析与屏幕模型    | `motty/internal/term/parser.go`、`terminal.go`、`cell.go` |
| 增量 diff            | `motty/internal/term/screen_diff.go`                          |
| reflow               | `motty/internal/term/resize.go`                               |
| 内核耦合的反面教材   | `motty/internal/term/keys.go`                                 |
| SFTP 接口与调度      | `motty/internal/sftpclient/client.go`、`worker.go`          |
| 端口转发             | `motty/internal/portforward/forward.go`                       |
| 配置存储             | `motty/internal/configstore/store.go`、`patch.go`           |
| 纯逻辑内核的边界写法 | `motty/internal/workspace/doc.go`                             |
| 工程基线             | `motty/Makefile`、`motty/docs/development.md`               |
