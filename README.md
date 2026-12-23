# pgtd

轻量、单二进制 Go 的个人化 Agent 研发编排工作台——受 [multica-ai/multica](https://github.com/multica-ai/multica) 启发，但砍掉团队协作重包袱，100% 为一条犀利、可落地的工程闭环定制。

---

## 为什么做 pgtd（与 Multica 的对比）

| 维度 | [Multica](https://github.com/multica-ai/multica) | pgtd |
|---|---|---|
| 定位 | 可自托管的团队工作台：把 Antigravity、Claude Code、Codex、OpenCode 等异构 CLI 接到共享看板，管理 issues、squads、workflows 与 review gates | 面向个人 / Power User 的轻量工程编排器，聚焦单人掌控的一条强约束研发闭环 |
| 形态与成本 | 多组件协作系统，适合多人协同，但个人日常使用偏重 | 单二进制 Go 后端 + NSGo 桌面/移动 App（libp2p P2P 远程访问），启动即用、易于改造 |
| 流程定制性 | 围绕通用团队看板抽象，难以完全贴合个人特定工作流 | 原生固化「讨论初案 → 应用内批注 → Grill 定案 → 外置规划 + TDD 执行 → CI 验收」闭环 |

一句话总结：保留 Multica **统一纳管异构 Coding CLI + 可视化审查门禁** 的核心精神，做成 **更轻、更快、完全贴合个人工作流** 的 `pgtd`。

---

## 核心工作流

```mermaid
flowchart LR
    A["1. 任务起点<br/>feat / bug / opt / update"] --> B["2. 讨论与初案<br/>Prompt → Agent 初稿"]
    B --> C["3. Plan Review<br/>Plannotator + crit 批注"]
    C -- "批注回流修订" --> B
    C --> D["4. Grill 完善定案<br/>grill-me 追问并冻结"]
    D --> E["5. 开发执行<br/>PWF 外置目录 + tdd/implement"]
    E --> F["6. CI 与验收<br/>自动校验 → 合并"]
```

1. **任务起点**：按 `feat`（新功能）、`bug`（缺陷修复）、`opt`（优化）、`update`（升级变更）分类创建任务。
2. **讨论与初案**：用户给出 Prompt → 指定 Agent 先与用户沟通讨论，澄清目标与约束，产出开发/实施方案初稿。
3. **Plan Review（应用内审查）**：在 NSGo App 中审阅方案与 diff，融合 [Plannotator](https://github.com/backnotprop/plannotator) 与 [crit](https://github.com/tomasz-tomczyk/crit) 的批注与 diff 审查体验，批注直接回流给 Agent 迭代。
4. **Grill 完善定案**：使用 **Matt Pocock `grill-me`** 追问设计树与边界条件，敲定所有关键决策后**冻结定案**，避免实现阶段反复返工。
5. **开发执行**：基于 **Planning with Files（PWF）**（外置伴生目录 + MCP 注入，不污染业务仓库），结合 **Matt Pocock `tdd` / `implement` skills** 推进实现，支持契约优先并发与异构 Agent 协同。
6. **CI 与验收**：自动跑过 CI 并完成最终验收合并。

---

## 技术栈与架构概览

| 层级 | 选型 | 说明 | 状态 |
|---|---|---|---|
| 后端 / 编排核心 | **Golang** + **Pi-in-Go / PiG** | 通过 `--mode rpc --listen <unix-socket>` 驱动本地 Agent 进程 | 规划中（Go 骨架另见 `feat/scaffold-init`） |
| RPC 通信层 | **ConnectRPC v2** (`connectrpc.com/connect/v2`) | 支持显式配置 `connecthttp.WithWebSocket()`（App 双向流），强制显式 headers 与 origin allowlist | 规划中（配置契约开发中） |
| 客户端 | **[NSGo](https://github.com/nsgo-dev/nsgo)** | 桌面端 + 移动端 App，承载任务流转与审查门禁 | 规划中 |
| Server | Go + libp2p Go | 协调中心：任务状态机、调度与 protodb 持久化 | 规划中 |
| Runner | Go + `acp/` / `profile/` / PWF | 执行节点：驱动本地 Agent 完成任务；内置于 PC Desktop，也可独立部署到 VPS | 规划中 |
| P2P 通信 | **libp2p Go** (`github.com/libp2p/go-libp2p`) | Server、Runner、PC Desktop、Mobile App 全部通过 libp2p 连接 Server，支持远程查看与操作，无需公网 IP 或自建中转服务器 | 规划中 |
| 数据库 | **PostgreSQL** + **`ygrpc/protodb`** | `protodb` v1 可与 ConnectRPC v2 平稳共存 | 规划中 |
| 异构执行层 | `acp/` + `profile/` | 自研 ACP Client（接入 Devin、Antigravity、Claude Code、Codex CLI、Gemini CLI、OpenCode）；每次调用动态组装 prompt / tools / skills / MCP | 规划中 |
| 人工审查门禁 | `gate/` | 融合 Plannotator + crit 的应用内审查：包含快照校验（拒绝针对过期文件快照的批注）与 rebase 安全的行范围批注 | 规划中（快照契约开发中） |

---

## 部署拓扑

pgtd 由三个核心角色组成：**Server**（协调中心）、**Runner**（执行节点）和**客户端**（PC Desktop App / Mobile App）。所有角色均通过 **libp2p Go** 连接 Server。

```mermaid
flowchart TB
    S["Server<br/>任务状态机 / 调度 / protodb"]
    D["PC Desktop App<br/>NSGo + 内置 Runner"]
    M["Mobile App<br/>NSGo"]
    R["独立 Runner<br/>VPS / 远程主机"]

    D <-->|"libp2p"| S
    M <-->|"libp2p"| S
    R <-->|"libp2p"| S
```

| 角色 | 部署位置 | 说明 |
|---|---|---|
| **Server** | 个人本机 / VPS | 统一协调中心，维护任务状态机、调度与持久化 |
| **Runner** | 内置于 PC Desktop，或独立部署到 VPS | 真正执行 Agent 任务的节点，支持本机与远程灵活分布 |
| **PC Desktop App** | 个人电脑（NSGo） | 桌面客户端，通常自带 Runner，可直接在本机执行任务 |
| **Mobile App** | 手机（NSGo） | 移动客户端，通过 libp2p 连接 Server 远程查看与操作 |

---

## 当前状态

- **已实现（`main`）**：初始仓库脚手架（`55853f9`）。
- **规划与推进中**：
  - Go 初始工程骨架：`rpc/`（ConnectRPC v2 WebSocket 显式配置）、`gate/`（快照校验契约与单元测试）、`cmd/pgtd` 入口桩。
  - `profile/`、`acp/`、`pmmcp/`（外置 PWF 目录与 MCP 注入）。
  - PostgreSQL + `ygrpc/protodb` 持久化与任务状态机。
  - NSGo 桌面/移动 App 与完整 Plan/Diff Review 闭环。
  - Server、Runner 进程拆分与 libp2p 组网，支持 Runner 内置 PC Desktop 或独立部署到 VPS。

---

## 参考项目

- [multica-ai/multica](https://github.com/multica-ai/multica)
- [backnotprop/plannotator](https://github.com/backnotprop/plannotator)
- [tomasz-tomczyk/crit](https://github.com/tomasz-tomczyk/crit)
- [nsgo-dev/nsgo](https://github.com/nsgo-dev/nsgo)
