# pgtd

**GTD for Project** —— 纯 Go 全生命周期 AI 编程工作流与多智能体 SDLC 编排平台，从 [fastimpl](https://github.com/yangjuncode/fastimpl)（Go CLI + NSGo GUI 并行 worktree 执行工具）演进而来。

> **仓库当前状态：** 早期脚手架阶段（架构设计与技术选型已确认，代码尚未提交）。当前提交 `55853f9` 仅包含标准 Go `.gitignore` 与初始两行 `README.md`，尚无 `go.mod`、`LICENSE` 及任何 Go 业务包。

## 项目定位

`pgtd` 旨在以单二进制 Go 程序统一编排多智能体、多 `git worktree` 的并发软件开发流程：

- **仓库保持干净**：将需求规格、任务计划、调研发现、执行日志、ADR 与术语表从源代码仓库外置到独立的伴生 PM 目录（1:1 映射每个 `git worktree`），并通过 MCP 按角色按需暴露。
- **动态最小权限装配**：每次启动任意角色智能体时，按任务类型与阶段动态组合分层 System Prompt、最小权限 Toolset、阶段 Skills 与受限 MCP 服务。
- **异构智能体统一调度**：自研 `internal/acp` **ACP Client** 驱动外部/闭源编码智能体，以 1:N Leader-Sidekick 并发调度打破 Devin Fusion 的 1:1 配对限制，并支持多订阅配额/账号隔离。
- **契约先行与人工对齐门禁**：由前沿模型先冻结 `.proto` / ConnectRPC v2 服务契约、Go 接口与不变量，再派发高性价比模型在只读契约约束下并行实现，最后由异构模型家族编写黑盒契约测试并完成交叉审查，关键节点由 Web 评审门禁把关。

## 已确认技术选型（规划中）

| 层级 | 技术选型 | 职责与选型说明 |
| :--- | :--- | :--- |
| **后端与核心编排** | **Golang** + **[Pi-in-Go/PiG](https://github.com/Pi-in-Go/PiG)** | 单二进制原生运行；自持会话通过 `pig --mode rpc --listen <unix-socket>` 直接驱动（Socket 置于 `$XDG_RUNTIME_DIR`，权限 `0600`），并支持按需组合 Piglets |
| **RPC 通信层** | **[ConnectRPC v2](https://github.com/connectrpc/connect-go)**（`connectrpc.com/connect/v2`） | 传输无关核心（不强依赖 `net/http`），按需搭配 `connecthttp`（Connect / gRPC / gRPC-Web）、`connectproto`（Protobuf / JSON）与 `connectinprocess`（进程内零拷贝直调）；统一后端与 NSGo UI、CLI 及 Web 评审门禁之间的类型安全契约 |
| **客户端 UI** | **[NSGo](https://github.com/nsgo-dev/nsgo)** | Go 后端驱动的跨平台原生 UI 引擎（Signal 响应式图与布局 + 各平台原生控件），覆盖桌面与 Web 等端，自带 `nsgotest` 测试框架 |
| **持久化数据库** | **PostgreSQL** | 与外置 worktree 伴生文件配合，持久化保存 PM 状态、任务 DAG、执行历史、评审记录与审计元数据 |
| **Go 数据访问层** | **[ygrpc/protodb](https://github.com/ygrpc/protodb)** | 以 `.proto` 为单一事实来源（Single Source of Truth），通过 `(protodb.pdbm)` / `(protodb.pdb)` 注解自动生成建表 DDL 与 CRUD，提供 `TableQuery` / `Query` 流式查询与细粒度权限 Hook（注：`protodb` 当前使用 `connect-go` v1，因 v2 独立主模块路径 `connectrpc.com/connect/v2`，两者可在同一 `go.mod` 中安全共存） |
| **人工评审门禁** | 参考 **[Plannotator](https://github.com/backnotprop/plannotator)** + **[crit](https://github.com/tomasz-tomczyk/crit)** | 融合规格对齐/导读式 diff 审查与自适应 Web 内联批注：支持单行与区间评论、轮次间（round-to-round）split/unified diff 对比、大型变更章节化导读（story mode）及结构化意见直连回传 Agent 循环 |

## 总体架构与数据流

```mermaid
flowchart TB
    subgraph Clients["交互与评审入口"]
        UI["NSGo UI (桌面 / Web)"]
        CLI["pgtd CLI"]
        GateWeb["Web 评审门禁 (参考 Plannotator + crit)"]
    end

    subgraph Core["pgtd Go 核心服务 (单二进制)"]
        RPC["ConnectRPC v2 (connecthttp / connectinprocess)"]
        Profile["internal/profile (动态角色/工具/Skills/MCP 装配)"]
        Sched["internal/scheduler (1:N Leader-Sidekick 调度)"]
        Gate["internal/gate (契约校验与人工门禁)"]
        PMMCP["internal/pmmcp (伴生 PM 目录 MCP 服务)"]
        Store["internal/store (PostgreSQL + ygrpc/protodb)"]
    end

    subgraph State["状态与持久化"]
        PG[("PostgreSQL")]
        PMDir["外置伴生 PM 目录 (1:1 映射 worktree)"]
    end

    subgraph Agents["执行层 (隔离 git worktree)"]
        PiG["Pi-in-Go/PiG (--mode rpc --listen unix-socket, 0600)"]
        ACP["internal/acp Client (Devin / Antigravity / Claude Code / Codex / Gemini / OpenCode)"]
    end

    UI <-->|"ConnectRPC v2"| RPC
    CLI <-->|"ConnectRPC v2"| RPC
    GateWeb <-->|"ConnectRPC v2"| RPC
    RPC --> Sched
    RPC --> Gate
    RPC --> Store
    Sched --> Profile
    Sched --> PiG
    Sched --> ACP
    PMMCP <--> PMDir
    Store <--> PG
    PiG -.->|"MCP"| PMMCP
    ACP -.->|"session/new 注入 MCP + 钩子代理"| PMMCP
```

## 核心架构支柱

### 1. 动态单次装配 (`internal/profile`)

每个被拉起的智能体实例均在调用前动态生成受控运行画像，避免共享臃肿提示词或越权工具集：

| 角色 | 职责范围 | 装配策略 |
| :--- | :--- | :--- |
| **Main Leader** | 需求澄清、规格维护、worktree 调度 | 规划与 PM MCP 工具、架构 Skills、仓库只读检查 |
| **Task Leader** | 子任务拆解、契约冻结、Worker 派发 | 受限 PM 写入权限、契约 Skills、并发调度能力 |
| **Researcher** | 代码探索、依赖排查、文档归纳 | 只读仓库检索与读取工具，禁止写入与变更类命令 |
| **Worker（Coder / Tester）** | 在隔离 worktree 中并行实现或编写契约测试 | 写入范围锁定到分配文件；Coder 对契约文件只读 |
| **Reviewer** | 异构模型家族交叉 diff 审查与不变量验证 | 只读 diff/仓库检查、测试执行、结构化问题输出 |

自持 `PiG`/Piglet 会话原生执行上述装配约束；外部智能体通过 ACP 协议钩子实施等效边界控制。

### 2. 外置化 PM 控制面 (`internal/pmmcp`)

规划与决策状态脱离目标代码仓库，采用**伴生 PM 目录（1:1 映射 `git worktree`）+ PostgreSQL（经 `protodb` 访问）**的双层设计，确保源代码仓库的 `git status` 与提交历史不被临时文档污染：

- **外置伴生文件**：`spec.md`、`task_plan.md`、`findings.md`、`progress.md`、`adr/` 与 `glossary.md`。
- **结构化持久化**：通过 `ygrpc/protodb` 在 `.proto` 中统一定义 PM、DAG、任务状态、审查意见与审计表结构，并提供类型安全的查询与权限 Hook。
- **MCP 暴露**：`internal/pmmcp` 按角色与阶段向智能体提供最小权限的读取、更新与查询工具。

### 3. 异构 ACP 编排 (`internal/acp`)

`pgtd` 内建自研 **ACP Client**，在自持 `PiG` 会话之外统一编排外部与闭源编码智能体：

- **目标智能体**：Devin、Google Antigravity、Claude Code、Codex CLI、Gemini CLI、OpenCode。
- **会话注入**：完成能力协商（兼容 v1/v2 预览差异），通过 `session/new` 注入作用域受限的 `mcpServers` 与 `append` 模式 `systemPrompt`。
- **协议代理钩子**：拦截并代理 `session/request_permission`、`fs/*`、`terminal/*` 与 `session/update`，强制执行文件边界、只读契约保护与状态流式汇总。
- **1:N Leader-Sidekick 调度**：单个 Leader 可同时调度多个异构 Worker 与 Reviewer 并发推进不同 worktree，突破 Devin Fusion 的 1:1 限制。
- **运行时边界**：自持 `PiG` 会话直接走原生 `--mode rpc --listen <unix-socket>`，不绕行包裹 `pig-acp`（其定位为 ACP Server）。

### 4. 契约先行与人工对齐门禁 (`internal/gate`)

采用三层分工流水线，将高阶架构决策与并行实现、独立测试解耦：

1. **契约冻结（前沿模型）**：完成需求澄清，冻结 `.proto`、**ConnectRPC v2** 服务契约、Go 接口签名、类型定义与行为不变量。
2. **规格评审门禁**：通过 Web 评审界面完成人工确认后再放行并行开发。
3. **并行实现（高性价比模型）**：派发 SWE、DeepSeek v4.1 Flash 等模型在各自隔离的 `git worktree` 中并行编码，契约文件设为只读。
4. **异构验证（交叉模型家族）**：由不同模型家族基于冻结的 `.proto` / ConnectRPC v2 契约编写黑盒测试并执行代码审查，降低同源模型盲区。
5. **Diff 评审门禁**：将结构化 diff、测试结果与变更章节导读推送至人工确认后方可合并。

`internal/gate` 的 Web 评审体验综合借鉴两个开源项目的最佳实践：

- **Plannotator**：专注规格/计划对齐与引导式 diff 审查流程。
- **crit**：提供单二进制本地评审 UI、单行/区间内联批注、轮次间 split/unified diff 对比、大型变更的 **story mode** 导读、可编程批注接口（类似 `crit comment --json`）以及阻塞等待评审结论后直连回传 Agent 循环的机制。

## 实现状态

| 模块 | 状态 | 说明 |
| :--- | :--- | :--- |
| 仓库脚手架（`.gitignore`、`README.md`） | **已实现** | 当前提交 `55853f9`，标准 Go `.gitignore` |
| `go.mod` 与入口 `cmd/pgtd` | 规划中 | 尚未创建 |
| `LICENSE` | 规划中 | 尚未选定并提交 |
| `proto/` 与 ConnectRPC v2 服务层 | 规划中 | 选型为 `connectrpc.com/connect/v2`，尚未创建 `.proto` |
| `internal/profile` — 动态角色装配 | 规划中 | 架构设计完成，尚无代码 |
| `internal/pmmcp` — 外置 PM 目录与 MCP 服务 | 规划中 | 架构设计完成，尚无代码 |
| `internal/store` — PostgreSQL + `ygrpc/protodb` 持久层 | 规划中 | 技术选型已确认，尚无 `.proto` 与代码 |
| `internal/pig` — 原生 `PiG` Unix Socket RPC 客户端 | 规划中 | 目标对接 `Pi-in-Go/PiG` `--mode rpc --listen <path>` |
| `internal/acp` — ACP Client 与 1:N 并发调度 | 规划中 | 架构设计完成，尚无代码 |
| `internal/gate` — 契约先行与 Web 评审门禁 | 规划中 | 融合 Plannotator + crit 设计思路，尚无代码 |
| `ui/` — NSGo 跨平台客户端界面 | 规划中 | 技术选型已确认，尚无代码 |

## 规划中的目录结构

```text
pgtd/
├── cmd/pgtd/           # CLI 与编排守护进程入口
├── proto/              # .proto 契约（ConnectRPC v2 服务与 protodb 数据模型）
├── gen/                # protoc-gen-go / protoc-gen-connect-go (v2) 生成代码
├── internal/
│   ├── acp/            # 自研 ACP Client、能力协商与协议代理钩子
│   ├── gate/           # 契约先行门禁与 Web 评审流（参考 Plannotator + crit）
│   ├── pig/            # 原生 PiG RPC 客户端（$XDG_RUNTIME_DIR Unix socket, 0600）
│   ├── pmmcp/          # 伴生 PM 目录映射与 MCP 服务
│   ├── profile/        # 按角色/阶段动态装配 System Prompt、Tools、Skills、MCP
│   ├── rpc/            # ConnectRPC v2 Handler、Interceptor 与传输挂载
│   ├── scheduler/      # 1:N Leader-Sidekick 多 worktree 并发调度器
│   └── store/          # 基于 PostgreSQL 与 ygrpc/protodb 的持久化层
├── ui/                 # 基于 NSGo 的原生桌面/Web 控制台
├── go.mod
├── LICENSE
└── README.md
```

## 安全与运行约定

- **Unix Socket 隔离**：`PiG` RPC Socket 统一创建于 `$XDG_RUNTIME_DIR`，权限强制 `0600`（单连接单会话，默认不监听 TCP）。
- **最小权限代理**：外部智能体的文件读写、终端命令与权限申请均经由 `internal/acp` 钩子审计，防止越权修改已冻结契约。
- **代码仓库零污染**：所有 PM 状态文件存放在仓库外部伴生目录，避免 Agent 临时文件误提交进业务分支。
- **传输层解耦**：对外接口通过 `connectrpc.com/connect/v2` 的 `connecthttp` 暴露，进程内调用与测试优先走 `connectinprocess`。

## 演进路线图

1. **Phase 0 — 工程初始化**：创建 `go.mod`、`LICENSE`、`cmd/pgtd` 基础骨架与 `connectrpc.com/connect/v2` 代码生成链路（`protoc-gen-connect-go` v2）。
2. **Phase 1 — `PiG` RPC 与数据底座**：实现 Unix Socket RPC 传输（`$XDG_RUNTIME_DIR`，`0600`），定义基于 `ygrpc/protodb` 的 PostgreSQL `.proto` 模型，完成 1:1 worktree 伴生目录与 `internal/pmmcp` 基础工具。
3. **Phase 2 — 动态装配与调度**：实现 `internal/profile` 动态画像装配与 `internal/scheduler` 多 worktree 状态机。
4. **Phase 3 — 异构 ACP 编排**：实现 `internal/acp`（`session/new` 注入、代理钩子、v1/v2 兼容）与 1:N Leader-Sidekick 并发派发。
5. **Phase 4 — 人工门禁与 NSGo 界面**：落地只读契约校验、异构测试审查路由、参考 Plannotator + crit 的 Web 评审门禁，以及基于 NSGo 通过 ConnectRPC v2 驱动的跨平台控制台。

## 相关与参考项目

- [fastimpl](https://github.com/yangjuncode/fastimpl) —— 前序 Go CLI + NSGo GUI 并行 worktree 执行工具
- [Pi-in-Go/PiG](https://github.com/Pi-in-Go/PiG) —— 纯 Go 实现的 Pi 编码智能体，提供原生 RPC Unix Socket 模式与 Piglets
- [connectrpc/connect-go](https://github.com/connectrpc/connect-go) —— ConnectRPC v2 Go 运行时（`connectrpc.com/connect/v2`）
- [NSGo](https://github.com/nsgo-dev/nsgo) —— Go 后端驱动的跨平台原生 UI 引擎
- [ygrpc/protodb](https://github.com/ygrpc/protodb) —— 基于 Protocol Buffers 的 Go 数据库持久层
- [Plannotator](https://github.com/backnotprop/plannotator) —— 面向 AI 编码的规格对齐与引导式 diff 评审工具
- [crit](https://github.com/tomasz-tomczyk/crit) —— 支持多产物自适应 UI、内联批注、story mode 与结构化回传 Agent 循环的本地 Web 评审工具
