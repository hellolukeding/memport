# memport 项目总结

## 项目信息

- **项目名称**: memport
- **GitHub**: https://github.com/hellolukeding/memport
- **语言**: Go 1.23.2
- **许可证**: MIT

## 项目目标

创建一个轻量级 CLI 工具，用于在 Claude Code 和 Codex 之间同步项目记忆，实现无缝的上下文共享。

## 核心功能

### 已实现的基础架构

1. **同步命令** (`memport sync`)
   - `claude-to-codex`: 从 Claude Code 同步到 Codex
   - `codex-to-claude`: 从 Codex 同步到 Claude Code
   - `bidirectional`: 双向同步（带冲突解决）

2. **导出命令** (`memport export`)
   - 从 Claude Code 或 Codex 导出记忆到 JSON 文件

3. **导入命令** (`memport import`)
   - 从 JSON 文件导入记忆到 Claude Code 或 Codex

## 项目结构

```
memport/
├── cmd/                    # CLI 命令
│   ├── root.go            # 根命令
│   ├── sync.go            # 同步命令
│   ├── export.go          # 导出命令
│   └── import.go          # 导入命令
├── pkg/
│   ├── claude/            # Claude Code 记忆处理
│   │   ├── reader.go      # 读取 Claude 记忆
│   │   └── writer.go      # 写入 Claude 记忆
│   ├── codex/             # Codex 记忆处理
│   │   ├── reader.go      # 读取 Codex 记忆
│   │   └── writer.go      # 写入 Codex 记忆
│   └── sync/              # 同步逻辑
│       └── syncer.go      # 核心同步器
├── main.go                # 程序入口
├── go.mod                 # Go 模块定义
├── README.md              # 项目说明
├── LICENSE                # MIT 许可证
├── CONTRIBUTING.md        # 贡献指南
└── .gitignore            # Git 忽略文件
```

## 技术实现

### Claude Code 记忆文件
- `.claude/CLAUDE.md` - 项目记忆
- `CLAUDE.md` - 根级别记忆
- `~/.claude/projects/{project}/memory/` - 自动记忆（待实现）

### Codex 记忆文件
- `AGENTS.md` - 项目文档
- `MEMORY.md` - 项目历史
- `MEM.md` - 会话状态

### 依赖
- `github.com/spf13/cobra` - CLI 框架

## 下一步开发计划

### 高优先级
1. **完善记忆转换逻辑**
   - 实现智能的格式转换（Claude ↔ Codex）
   - 处理不同记忆文件的语义映射

2. **实现双向合并策略**
   - 冲突检测
   - 智能合并算法
   - 用户交互式冲突解决

3. **支持 Auto Memory**
   - 读取 `~/.claude/projects/{project}/memory/` 目录
   - 解析自动记忆文件格式

### 中优先级
4. **添加测试**
   - 单元测试
   - 集成测试
   - 测试用例覆盖

5. **改进用户体验**
   - 进度显示
   - 详细的错误信息
   - 干运行模式（--dry-run）

6. **配置文件支持**
   - `.memportrc` 配置文件
   - 自定义映射规则

### 低优先级
7. **扩展功能**
   - 支持更多 AI 编程工具
   - 记忆版本控制
   - 团队共享功能

## 使用示例

```bash
# 安装
go install github.com/hellolukeding/memport@latest

# 从 Claude Code 同步到 Codex
memport sync claude-to-codex

# 从 Codex 同步到 Claude Code
memport sync codex-to-claude

# 双向同步
memport sync bidirectional --strategy merge

# 导出 Claude Code 记忆
memport export --from claude --output my-memory.json

# 导入到 Codex
memport import --to codex --input my-memory.json
```

## 贡献

欢迎贡献！请查看 [CONTRIBUTING.md](CONTRIBUTING.md) 了解详情。

## 许可证

MIT License - 详见 [LICENSE](LICENSE)
