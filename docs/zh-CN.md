# memport 中文使用文档

memport 是一个命令行工具，用于在 Claude Code 和 Codex 之间双向同步项目记忆。

## 目录

- [为什么需要 memport](#为什么需要-memport)
- [安装](#安装)
- [快速上手](#快速上手)
- [命令说明](#命令说明)
  - [sync — 同步记忆](#sync--同步记忆)
  - [export — 导出记忆](#export--导出记忆)
  - [import — 导入记忆](#import--导入记忆)
- [合并策略](#合并策略)
- [文件映射关系](#文件映射关系)
- [常见使用场景](#常见使用场景)
- [常见问题](#常见问题)

---

## 为什么需要 memport

Claude Code 使用 `.claude/CLAUDE.md` 存储项目记忆，Codex 使用 `AGENTS.md` / `MEMORY.md` / `MEM.md`。两者格式不同、互不兼容。当你在两个工具之间切换时，之前积累的上下文会全部丢失。

memport 解决这个问题：把两边的记忆统一读取、转换格式、写回另一侧，让你无论用哪个工具都能延续上下文。

---

## 安装

**方式一：go install（推荐，需要 Go 1.21+）**

```bash
go install github.com/hellolukeding/memport@latest
```

**方式二：下载预编译二进制**

前往 [Releases 页面](https://github.com/hellolukeding/memport/releases) 下载对应平台的二进制文件，解压后放入 `PATH` 即可。

**验证安装**

```bash
memport --version
```

---

## 快速上手

在项目根目录下运行以下命令，memport 会自动识别当前目录。

```bash
# 从 Claude Code 同步到 Codex
memport sync claude-to-codex

# 从 Codex 同步到 Claude Code
memport sync codex-to-claude

# 双向同步（智能合并）
memport sync bidirectional
```

---

## 命令说明

### sync — 同步记忆

```
memport sync <方向> [选项]
```

**方向**

| 方向 | 说明 |
|---|---|
| `claude-to-codex` | 读取 Claude Code 记忆，写入 Codex 文件 |
| `codex-to-claude` | 读取 Codex 记忆，写入 Claude Code 文件 |
| `bidirectional` | 读取双方记忆，按合并策略写回两侧 |

**选项**

| 选项 | 默认值 | 说明 |
|---|---|---|
| `--project`, `-p` | 当前目录 | 项目路径 |
| `--strategy`, `-s` | `merge` | 合并策略（见下文） |
| `--dry-run` | — | 预览变更，不写入文件 |

**示例**

```bash
# 同步指定项目
memport sync claude-to-codex --project /path/to/project

# 双向同步，Claude Code 内容优先
memport sync bidirectional --strategy overwrite

# 预览双向同步结果，不实际写入
memport sync bidirectional --dry-run
```

---

### export — 导出记忆

将项目记忆导出为 JSON 文件，便于备份或在工具之间中转。

```
memport export --from <来源> [选项]
```

**选项**

| 选项 | 默认值 | 说明 |
|---|---|---|
| `--from`, `-f` | — | 来源（`claude` 或 `codex`），**必填** |
| `--output`, `-o` | `memory.json` | 输出文件路径 |
| `--project`, `-p` | 当前目录 | 项目路径 |

**示例**

```bash
# 导出 Claude Code 记忆
memport export --from claude --output claude-memory.json

# 导出 Codex 记忆到指定路径
memport export --from codex --output /tmp/codex-backup.json
```

---

### import — 导入记忆

将 JSON 文件中的记忆导入到指定工具。

```
memport import --to <目标> [选项]
```

**选项**

| 选项 | 默认值 | 说明 |
|---|---|---|
| `--to`, `-t` | — | 目标（`claude` 或 `codex`），**必填** |
| `--input`, `-i` | `memory.json` | 输入文件路径 |
| `--project`, `-p` | 当前目录 | 项目路径 |

**示例**

```bash
# 将 JSON 记忆导入到 Codex
memport import --to codex --input memory.json

# 将 JSON 记忆导入到 Claude Code
memport import --to claude --input memory.json
```

---

## 合并策略

双向同步时，`--strategy` 控制冲突处理方式：

| 策略 | 说明 |
|---|---|
| `merge`（默认） | 智能合并：取较新的版本，历史记录合并保留 |
| `overwrite` | Claude Code 内容优先，覆盖 Codex 内容 |
| `keep-both` | 合并全部内容，两侧均不丢失 |

**如何选择？**

- 日常使用推荐 `merge`，自动处理大多数情况。
- 想以 Claude Code 为主记忆来源时用 `overwrite`。
- 两侧都有重要内容不想丢失时用 `keep-both`，后续手动整理。

---

## 文件映射关系

memport 读写各工具的原生文件，不引入任何中间格式（除 `export`/`import` 的 JSON）。

**Claude Code**

| 文件 | 作用 |
|---|---|
| `.claude/CLAUDE.md` | 项目记忆（优先读取） |
| `CLAUDE.md` | 项目记忆（回退路径） |

**Codex**

| 文件 | 作用 |
|---|---|
| `AGENTS.md` | 项目指令与上下文 |
| `MEMORY.md` | 项目历史记录 |
| `MEM.md` | 当前会话状态 |

**字段映射**

| 统一字段 | Claude Code 位置 | Codex 位置 |
|---|---|---|
| 项目名称 | `# 标题` | `# 标题` |
| 指令 | `## Instructions` | `## Instructions` |
| 上下文 | `## Context` | `## Project Overview` |
| 偏好设置 | `## Preferences` | `## Preferences` |
| 历史记录 | — | `MEMORY.md` 整体内容 |
| 会话状态 | — | `MEM.md` 整体内容 |

---

## 常见使用场景

**场景一：从 Claude Code 迁移到 Codex**

```bash
cd /your/project
memport sync claude-to-codex
```

执行后，Claude Code 的 `.claude/CLAUDE.md` 内容会被转换并写入 `AGENTS.md`。

**场景二：团队共享记忆基线**

```bash
# 导出为 JSON，提交到代码库
memport export --from claude --output .memport/baseline.json
git add .memport/baseline.json && git commit -m "chore: update memory baseline"

# 团队成员同步
memport import --to codex --input .memport/baseline.json
```

**场景三：切换工具前备份**

```bash
# 先备份
memport export --from claude --output memory-backup-$(date +%Y%m%d).json

# 再同步
memport sync claude-to-codex
```

**场景四：先预览再同步**

```bash
memport sync bidirectional --dry-run
# 确认无误后
memport sync bidirectional
```

---

## 常见问题

**Q: memport 会把我的数据发送到云端吗？**

不会。memport 只读写本地文件，没有任何网络请求。

**Q: 同步后原文件会被备份吗？**

当前版本直接覆盖写入，不自动备份。建议在同步前手动备份，或使用 git 管理记忆文件。

**Q: 支持 Windows 吗？**

支持。memport 使用纯 Go 编写，GitHub Actions 会自动构建 Windows / macOS / Linux 的预编译二进制。

**Q: `CLAUDE.md` 和 `.claude/CLAUDE.md` 都存在时读哪个？**

优先读取 `.claude/CLAUDE.md`，不存在时回退到项目根目录的 `CLAUDE.md`。写入时始终写到 `.claude/CLAUDE.md`。

**Q: 如何只同步部分内容？**

当前版本同步全部字段。如需精细控制，可先 `export` 成 JSON，手动编辑后再 `import`。
