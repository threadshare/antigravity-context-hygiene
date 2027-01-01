<div align="center">

<img src="./assets/logo.png" width="84" alt="Context Hygiene Logo" />

# Context Hygiene（Google Antigravity 新对话上下文体检与无损瘦身雷达）

**告别隐形系统提示词膨胀 —— 看清每次新开对话后台带了什么，一键智能分流瘦身，休眠技能对话中随时单次按需唤醒**

[![Version](https://img.shields.io/badge/version-1.1.0-2563eb.svg)](https://github.com/threadshare/antigravity-context-hygiene/releases)
[![Antigravity Plugin](https://img.shields.io/badge/Google_Antigravity-Strict_官方严格校验通过-38bdf8.svg)](./plugin.json)
[![Zero Leak](https://img.shields.io/badge/进程零泄漏-0_os%2Fexec_子进程-10b981.svg)](#3-底层架构高性能三级缓存与四层无损安全隔离)
[![Platform](https://img.shields.io/badge/平台-macOS_%7C_Linux_%7C_Windows-475569.svg)](./install.sh)
[![License](https://img.shields.io/badge/license-MIT-059669.svg)](./LICENSE)

[English](./README.md) · **简体中文**

</div>

---

## 1. 为什么用久了之后，每次新开对话都会悄悄「变重、变慢、注意力分散」？

在日常使用 **Google Antigravity** 时，我们经常会为了某一次临时任务装一整套飞书办公 Skill（5 个）、连一个带 20 个接口的测试数据库 MCP 服务，或者往全局 `GEMINI.md` 里顺手加几段项目规则——用完一次就忘了关。

由于全局启用项会在**每一次新开对话的第 1 轮**就把简介目录、规则全文和工具列表统统塞进后台上下文，哪怕你今天只是写个简单脚本，AI 也在被迫背着几千字的历史包袱上阵：

<p align="center">
  <img src="./assets/concept-hygiene.jpg" width="880" alt="临时 Skill、重型 MCP 与冗余规则如何在后台拖累每次新开对话 vs. Context Hygiene 雷达分流" />
</p>

| 隐形上下文包袱来源 | 平时在后台悄悄发生了什么 | Context Hygiene 怎么彻底解决 |
| :--- | :--- | :--- |
| **随手装完就忘的成套 / 临时 Skill** | 装了十几个低频技能后，每轮对话都会在 `<skills>` 里固定拼入几千字说明，挤占核心指令注意力。 | **合并休眠 + 对话内零开关单次唤醒**：将同系列技能合成一个休眠总开关（存于私有仓 `~/.gemini/config/archive/bundles`），平时 **0 占用**；某天聊天突然要用到时，AI 可通过 `use_sleeping_skill` **仅在当前回合按需借调**，无需手动来回开关！ |
| **只在单个项目里才用的专属工具** | 某个桌面自动化或特定仓库脚本 100% 只在一个项目用，却跟着你进了所有其他日常聊天。 | **项目亲和度自动限定**：基于本机日志识别 `>=80%` 单一项目使用占比，一键写入 `<项目>/.agents/skills.json`（`include_only`）——进该项目照常自动生效，**其他对话 0 负担**。 |
| **挂载大量接口的闲置外部 MCP 服务** | 临时连过的数据库/云服务一直挂在全局 `mcp_config.json`；手动删又怕弄丢配好的 API 密钥和启动参数。 | **`0600` 权限无损密钥暂存库**：将闲置 MCP 原样暂存至 `state.db`（支持外部改密 SHA-256 双向对账），并通过 `RefreshMcpServers` 热刷新——**随时一键恢复，绝不丢密钥**。 |
| **黑盒 System Prompt 与规则截断隐患** | 看不见后台到底给 AI 发了哪些原文、不知道哪句冲突习惯来自哪个文件，也看不出 `GEMINI.md` 快触及 `20,000 tok` 截断线。 | **白盒原文透视 + 关键词秒查来源**：分类展开每轮真实注入文字与规则容量百分比，输入任意关键词直接定位到具体文件与行号。 |
| **今天清完、下周装两个新工具又复胖** | 纯靠手动管理很快就会再次堆积膨胀。 | **长期防复胖自动休眠守护**：支持**「每次新开对话即收起临时项（0 天严格模式）」**或 **`7 / 14 / 30 天`**闲置自动休眠，全程支持严格逆序无损**一键撤回**。 |

> **Watchdog 生态姊妹篇**：Context Hygiene 可与 **[Model Watchdog](https://github.com/threadshare/antigravity-model-watchdog)**（负责监控会话中 AI 思考预算骤降、后台静默换 `-s` 缩水模型与长对话 `/compact` 疲劳）无缝互补，同时保持完全独立分发、零外部依赖。

---

## 2. 两阶段动态雷达面板（第一眼智能体检一键瘦身，高阶细项随时深挖）

Context Hygiene 基于官方 `@modelcontextprotocol/ext-apps` 原生嵌入 Antigravity 右侧边栏，自动跟随宿主 **深色 / 浅色主题** 与 **界面语言（简体中文 / English）**。

- **第一阶段 —— 打开即雷达扫描 & 四路智能分流瘦身**：默认界面完全去除了晦涩的 `Token` 术语与密密麻麻的表格。5 信号动态雷达自动定位膨胀源，点击**「一键瘦身并开启防复胖」**即可智能完成四路分流（绝不一刀切误伤）：
  1. **自动保护近期高频工具**：近 14 天跨项目活跃使用过的技能自动标星归入「日常常用」，绝不断流；
  2. **自动限定单项目专用技能**：`>=80%` 使用集中在同一工作区的技能自动绑定至该项目 `.agents/skills.json`；
  3. **自动合并闲置同系列套件**：如 5 个 `lark-*` 飞书技能自动打包为一个休眠套件开关；
  4. **自动休眠其余闲置项并开启防复胖**——全部折叠进**同一笔原子事务，支持 1 次点击完整撤回**。
- **第二阶段 —— 零打扰按需借调 & 高阶玩家白盒细调**：休眠后的技能平时不占新对话一分一毫，但当你在聊天里直接贴出飞书链接或要求画架构图时，AI 可自动调用 `use_sleeping_skill` 单次读取指令完成任务，下次新开对话依然干干净净；进阶用户也可随时切入 **扩展瘦身**、**AI 看到的内容**、**高级细项（含 `</>` 技术原理开关与自定义规则构建器）** 与 **记录**：

<p align="center">
  <img src="./assets/demo-zh.gif" width="880" alt="Context Hygiene 动态雷达演示（5 信号扫描、一键四路智能瘦身、私有休眠仓、原文反查与防复胖守护）" />
</p>

### 如何打开 Context Hygiene

- **右侧边栏直接打开**：点击 Antigravity 右侧栏图标中的 **Context Hygiene** 面板。
- **对话中一句话唤起**：直接对 AI 说 *“打开 Context Hygiene 帮我体检一下当前上下文占用”*。
- **命令行极速巡检（CLI）**：
  ```bash
  ~/.gemini/config/plugins/context-hygiene/bin/hygiene status
  ~/.gemini/config/plugins/context-hygiene/bin/hygiene advise
  ~/.gemini/config/plugins/context-hygiene/bin/hygiene reset --dry-run
  ~/.gemini/config/plugins/context-hygiene/bin/hygiene undo
  ```

---

## 3. 底层架构：高性能三级缓存与四层无损安全隔离

做上下文治理插件的第一铁律是：**治理工具本身绝不能成为新的性能累赘，绝不能污染其他 AI 工具共享目录，也绝不能残留后台僵尸进程**。

<p align="center">
  <img src="./assets/architecture-zh.svg" width="880" alt="Context Hygiene 四路智能分流、单次按需唤醒与 L0-L2 三级缓存架构图" />
</p>

1. **聊天推理热路径 0 延迟**：全插件**仅挂载 `SessionStart` 钩子**（在用户发消息、工具调用前后的高频热路径上 **0 Hook**）。`L0` 目录与子清单 `os.Stat` 指纹在配置未变动时 **`~2.5 ms`** 直接短路放行，连 SQLite 都无需打开。
2. **极低模型视野占用（`<10 tokens`）**：面板内部全部 11 个管理与查询接口均声明 `_meta.ui.visibility: ["app"]`，对大模型**100% 隐藏**；仅保留 `open_context_hygiene` 与 `use_sleeping_skill` 两个只读懒加载入口列于 `<mcp_servers> Lazy:`。
3. **0-Token 仅用户可见通知**：新对话温和提醒与自动休眠播报采用 `systemMessage: ""` + `metadata.user_markdown` 通道——仅在你的界面清晰展示，**向大模型上下文注入 0 Token**。
4. **四层目录隔离、跨端软链保护与进程零泄漏防线**：

<p align="center">
  <img src="./assets/anti-leak-zh.svg" width="880" alt="Context Hygiene 四层无损隔离与零进程泄漏架构图" />
</p>

- **Antigravity 专属私有休眠仓（`~/.gemini/config/archive/{skills,bundles}`）**：收起的技能与合并套件统一存放在 Antigravity 自身的配置目录下，**绝不在跨工具共享的 `~/.agents/` 下制造非标目录**（旧版路径会自动平滑迁移）；同时在 `skill_origins` 表中记录每个技能的原始安装目录（`~/.agents/skills` 或 `~/.gemini/config/skills`），恢复或拆回时精准归位。
- **跨端 AI 工具软链自动保护**：由于 `npx skills` 经常让 `~/.claude/skills`、`~/.cursor/skills`、`~/.codex/skills` 软链指向 `~/.agents/skills/<name>`，Context Hygiene 在移走共享技能前会自动扫描兄弟客户端目录——一旦发现外部软链引用，会**先为该客户端自动实体化一份独立副本**，保证你在 Antigravity 里瘦身绝不弄坏 Claude Code 或 Cursor！
- **零触碰宿主 `config.json` & `0600` 权限无损 MCP 仓库**：已装插件启用态通过官方 `GetAllPlugins` Connect RPC 只读查询，绝不读写宿主私有 `~/.gemini/config/config.json`；收起全局 MCP 时，完整命令与环境变量密钥保存在 `0600` 权限的 `state.db` 中，支持外部改密 SHA-256 自动同步与严格 LIFO 逐项无损回滚。
- **AST 静态单测强制约束 `0 os/exec`**：纯 Go `CGO_ENABLED=0` 静态单二进制（`modernc.org/sqlite`），单元测试直接扫描全部生产源码 AST，从根源杜绝子进程泄漏。

### 双轨可扩展建议规则引擎

| 扩展方式 | 适用场景与用法 | 是否需要重新编译 |
| :--- | :--- | :---: |
| **1. 声明式自定义规则（面板构建器 / `rules.d/*.json`）** | 直接在 **高级细项 → 扩展自定义清理规则** 中按关键词与闲置条件创建（保存前支持一键试算当前本机命中项），或将 `.json` 放入 `~/.gemini/antigravity/plugin_data/context-hygiene/rules.d/`。 | **无需编译** |
| **2. Go 编译型启发式规则（`internal/hygiene/rules_builtin.go`）** | 新增一个 `AdvisorRuleDef` 并注册到 `BuiltinAdvisorRules`（`rules_registry.go`），状态持久化、阈值下拉框、命中徽标与操作卡片自动渲染。 | 仅编译后端（前端 0 改动） |

---

## 4. 安装指南（macOS / Linux / Windows）

### 方式一：通过 Antigravity 插件中心或 `agy` CLI 安装（推荐）

上架官方插件列表后可直接在 Antigravity 扩展面板搜索 **"Context Hygiene"** 一键安装，或通过命令行从 GitHub 安装：

```bash
agy plugin install https://github.com/threadshare/antigravity-context-hygiene
```

*（首次在无预置二进制环境下启动时，`scripts/run-hygiene.sh` / `run-hygiene.ps1` 会自动拉取对应平台的 GitHub Release 预编译包并校验 `SHA256SUMS`，缓存至 `${PLUGIN_DATA}/bin/` 后通过 `exec` 原地替换进程，0 包装进程残留。）*

### 方式二：一行命令安装预编译版（无需安装 Go 或 Node）

**macOS & Linux：**

```bash
curl -fsSL https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.sh | bash -s -- --prebuilt
```

**Windows (PowerShell)：**

```powershell
irm https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.ps1 | iex
```

### 方式三：从源码构建与官方严格规范校验

需要 Go `1.23+`（仅在修改 `ui/` 前端代码时才需要 Bun 或 Node）：

```bash
git clone https://github.com/threadshare/antigravity-context-hygiene.git
cd antigravity-context-hygiene
bash ./install.sh --from-source

# 运行全套单元测试（含 AST 0-exec 门禁、0-emoji 门禁、跨端软链保护、四路智能分流与无损 LIFO 撤回）
CGO_ENABLED=0 go test -v ./...

# 运行 Google Antigravity 官方插件严格校验（0 警告、0 错误）
rm -rf bin && agy plugin validate . --strict
```

### 卸载

```bash
curl -fsSL https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.sh | bash -s -- --uninstall
```

*（如需连同 `${PLUGIN_DATA}` 下的历史记录与备份一并清除，可追加 `--purge-data`。）*

---

## 开源协议

基于 [MIT License](./LICENSE) 开源发布。
