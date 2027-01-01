<p align="center">
  <img src="./assets/logo.png" alt="Context Hygiene Logo" width="92" height="92" />
</p>

<h1 align="center">Context Hygiene</h1>

<p align="center">
  <b>专治 Google Antigravity「Skill 与 MCP 越装越多、新对话默认上下文越来越臃肿」的本地透视与瘦身面板——把黑盒系统提示词变成白盒雷达，一键收起闲置扩展、绑定单项目专用，不删原文件且随时可撤回。</b>
</p>

<p align="center">
  <a href="./README.md">English</a> · <b>简体中文</b>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Antigravity-新对话负重雷达%20%2B%20原生面板-2563EB" alt="Antigravity Native Plugin"/>
  <img src="https://img.shields.io/badge/对话延迟-0.00%20ms%20(零推理拦截)-0EA5E9" alt="零对话延迟"/>
  <img src="https://img.shields.io/badge/安全保障-无损收起%20%26%20一键撤回-16A34A" alt="无损可逆"/>
  <img src="https://img.shields.io/badge/多语言-自动跟随客户端%20(中文%20%2F%20EN)-6366F1" alt="中英双语自动切换"/>
  <img src="https://img.shields.io/badge/License-MIT-F59E0B" alt="MIT License"/>
  <a href="https://www.tensorblock.co/mcp/servers/github-threadshare-antigravity-context-hygiene-734daa58"><img src="https://mcp-index.tensorblock.co/v1/servers/github-threadshare-antigravity-context-hygiene-734daa58/badge.svg" alt="Indexed on TensorBlock MCP Index" /></a>
</p>

---

## 一、为什么用久了之后，每次新开对话都会“背着一堆累赘”？

随着日常使用 Google Antigravity，我们很容易随手装进各种临时尝鲜的 Skill、成套的办公文档扩展（比如一整套飞书组件）或外部 MCP 服务。哪怕那个临时任务早就做完了，**这些全局扩展的说明摘要和接口列表依然会在你每次新开对话的第 1 轮自动塞进后台上下文里**——不仅白占空间、分散 AI 注意力，而且由于默认是黑盒，你很难看清后台到底给 AI 喂了多少多余文字。

<p align="center">
  <img src="./assets/concept-context-bloat.svg" alt="从每次新对话隐形背负冗余扩展到日常精简基线与按需开启" width="96%" />
</p>

**Context Hygiene** 把黑盒上下文变成了直观的**雷达体检台**——默认全部用零门槛的日常语言呈现体检结论与一键操作（底层目录与 Token 计算细节则收纳在按需展开的 **`</> 显示技术原理`** 开关后）：

| 日常使用中积累的典型问题 | 为什么会拖累新对话？（人话原因） | Context Hygiene 怎么帮你解决？ | *(底层技术原理，可按需展开)* |
| :--- | :--- | :--- | :--- |
| **1. 成套同系列扩展（如 5 个飞书组件）天天跟着写代码对话跑** | 平时写普通代码根本用不到它们，但 5 份功能说明每次新聊都会自动塞进后台 | **合并为一个总开关**：一键合成平时默认收起的开关组，要用时在本面板点 **`整组开启`**，也可随时 **`拆回单条`** | *自动打包同前缀扩展至本地可逆套件目录* |
| **2. 只在某一个项目里才用的技能，全局所有聊天都跟着加载** | 某个仓库专用的脚手架或部署技能被装在了全局目录，导致其他日常聊天也一直带它 | **只给某项目用（项目专用）**：限定后**只有打开该项目文件夹时才自动开启**，其他对话零打扰 | *移入 `skills-archive` 并写入项目 `.agents/skills.json` `include_only`* |
| **3. 临时装来试玩的工具与大型外部服务长期闲置忘关** | 两周甚至一个月没用过的临时工具一直开着，每次聊天都白带一堆接口说明 | **一键暂时收起 + 长期自动防复胖**：保留常用标星项，一键收起闲置项，并支持连续 14 天未用自动休眠 | *`0600` `state.db` `mcp_registry` 无损保存密钥 + SHA-256 改密对账* |
| **4. AI 老按某句旧习惯行事，或个人规则写太满被静默截断** | 忘了哪条规则或扩展简介里塞了旧指令；或者全局规则快写满上限导致后面的规则失效 | **AI 看到的内容 + 规则容量预警**：输入任意关键词直接反查是哪个文件第几行塞进去的，一键在侧栏打开修改 | *监控 `20,000 tok` / 单文件 `24 KB` 规则预算与 `SKILL.md` 简介长度* |
| **5. 以前卸载掉的外部工具在本地留下了旧缓存文件夹** | 删掉了配置但本地缓存目录还留着几十上百个旧工具定义文件 | **旧卸载残留清理**：一键清理已卸载工具遗留的旧文件夹（同样备份支持撤回） | *比对 `~/.gemini/antigravity/mcp/*` 与当前有效配置* |

---

## 二、30 秒上手教程（雷达扫描 + 一键瘦身防复胖）

<p align="center">
  <img src="./assets/demo-zh.gif" alt="Context Hygiene 雷达体检与一键瘦身防复胖动态演示" width="96%" />
</p>

### 第 1 步：一行命令安装（无需本地安装 Go 环境）

**macOS & Linux：**
```bash
curl -fsSL https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.sh | bash
```

**Windows PowerShell：**
```powershell
irm https://raw.githubusercontent.com/threadshare/antigravity-context-hygiene/main/install.ps1 | iex
```

*(macOS / Linux 也可直接通过 Antigravity CLI 安装：`agy plugin install https://github.com/threadshare/antigravity-context-hygiene`；原生 Windows 请使用上方 PowerShell 命令)*

### 第 2 步：打开即「雷达体检」—— 一眼看清比例，一键瘦身防复胖

安装后在 Google Antigravity 客户端中有两个入口可随时打开 **Context Hygiene**：
- **左侧全局导航栏**：点击 **Context Hygiene**，雷达立即扫描本机所有技能、MCP 服务、插件与个人规则，5 颗状态胶囊依次点亮；
- **聊天右侧分栏**：点击聊天右上角 **`+` → Context Hygiene**；
- **一键瘦身并开启防复胖**：普通用户无需逐条翻列表，直接点击蓝色主按钮 **`一键瘦身并开启防复胖`**，即可自动把同系列散装扩展合并收起、关掉近期未用的闲置扩展（你标为 **`常用`** 的核心工具永久保留），同时开启 **14 天闲置自动休眠**，确保以后随手装的临时工具也不会越积越多。**全程不删除任何原文件或密钥，随时点右上角「撤回」即可一键恢复原状。**
- **自动跟随软件语言与主题**：通过官方 `hostContext.locale` 与 `theme` 自动同步中文/英文及深浅色主题，右上角也可手动切换。

### 第 3 步：懂行的用户按需下钻 —— 精细分组、项目绑定、查原文、扩规则

- **`扩展瘦身`**：把每天都用的核心工具点 **`设为常用`**；把特定项目才用的点 **`只给某项目用`**；还可以把当前开启组合 **`+ 存为新工作模式`**（如「日常精简模式」与「飞书办公模式」一键切换）。
- **`AI 看到的内容`**：直接展开查看每次后台发给 AI 的个人规则、扩展目录清单、外部工具接口和系统段落顺序，支持按关键词反查来源文件并一键在侧栏打开编辑。
- **`高级细项`**：独立调整自动休眠天数（`7 / 14 / 30 天`）与 7 条内置诊断规则的灵敏度，点击 **`</> 显示技术原理`** 查看底层依据，或通过 **扩展自定义清理规则**（及 `rules.d/*.json`）按关键词/篇幅自建规则并实时预览命中项。
- **`记录`**：所有操作均写入本地事务日志（`tx_journal`），支持按顺序无损撤回。

---

## 三、隐私安全与高性能架构（给开发者的底层说明）

<p align="center">
  <img src="./assets/architecture-zh.svg" alt="Context Hygiene 七大规则引擎与零延迟纯 Go 架构" width="96%" />
</p>

1. **对话过程 0.00 ms 零延迟 & 0 Token 上下文污染**：
   - **推理与工具热路径 0 Hook**：完全不挂载 `PreInvocation`、`PostInvocation` 或 `PreToolUse`，绝不给日常打字回复和工具调用增加哪怕 0.1 毫秒延迟。
   - **L0 目录指纹短路（`~2.5 ms`）**：仅挂载 `SessionStart`，目录未变动时纯 `stat` 2.5 毫秒返回；新对话温和提醒卡采用 `metadata.user_markdown` + 空 `systemMessage`（**消耗 0 大模型 Token**），且面板内部 12 个管理接口全部声明 `visibility: ["app"]`。
2. **无损归档、`0600` 密钥安全与零进程泄露**：
   - **绝不删文件**：收起的技能原子移动至 `~/.agents/skills-archive`（软链接原样保持为软链接）；收起的合并套件存放在 `~/.agents/plugins-archive`。
   - **MCP 密钥无损对账**：全局 `mcp_config.json` 中的服务配置与 `env` 密钥保存在本机 `0600` 权限的 `${PLUGIN_DATA}/state.db` 中，带 SHA-256 外部修改同步（你在外部改过密钥绝不会被旧备份覆盖），切换后自动通知 `RefreshMcpServers` 即时生效。
   - **纯 Go 静态单二进制（`CGO_ENABLED=0`）**：内置 `modernc.org/sqlite`，单测静态扫描 AST 严禁引入 `os/exec`，配合 POSIX `exec` 与跨平台父进程退出看门狗，杜绝任何僵尸进程残留。

```bash
# 命令行查看当前上下文开销摘要、优化建议、试算基线重置与一键撤回
~/.gemini/config/plugins/context-hygiene/bin/hygiene status
~/.gemini/config/plugins/context-hygiene/bin/hygiene advise
~/.gemini/config/plugins/context-hygiene/bin/hygiene reset --dry-run
~/.gemini/config/plugins/context-hygiene/bin/hygiene undo

# 官方插件市场严格标准校验（0 Error, 0 Warning）
agy plugin validate --strict .
```

---

## 开源协议

[MIT](./LICENSE)
