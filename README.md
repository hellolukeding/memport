# memport

[![CI](https://github.com/hellolukeding/memport/actions/workflows/ci.yml/badge.svg)](https://github.com/hellolukeding/memport/actions/workflows/ci.yml)
[![Release](https://github.com/hellolukeding/memport/actions/workflows/release.yml/badge.svg)](https://github.com/hellolukeding/memport/actions/workflows/release.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/hellolukeding/memport)](https://go.dev/)
[![Latest Release](https://img.shields.io/github/v/release/hellolukeding/memport)](https://github.com/hellolukeding/memport/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/hellolukeding/memport)](https://goreportcard.com/report/github.com/hellolukeding/memport)

Memory synchronization tool for AI coding assistants (Claude Code ↔ Codex)

[中文文档](docs/zh-CN.md)

## Why memport?

Claude Code and Codex each maintain their own project memory files. When you switch between tools, you lose context. memport bridges this gap by syncing memory in both directions.

## Features

- Bidirectional memory sync between Claude Code and Codex
- Single binary, no runtime dependencies
- Simple CLI interface
- Local-only, no data leaves your machine
- Smart merge with conflict resolution

## Installation

```bash
go install github.com/hellolukeding/memport@latest
```

Or download a prebuilt binary from [releases](https://github.com/hellolukeding/memport/releases).

## Usage

```bash
# Sync from Claude Code to Codex
memport sync claude-to-codex

# Sync from Codex to Claude Code
memport sync codex-to-claude

# Bidirectional sync (smart merge)
memport sync bidirectional

# Bidirectional sync with explicit strategy
memport sync bidirectional --strategy merge      # smart merge (default)
memport sync bidirectional --strategy overwrite  # Claude Code wins
memport sync bidirectional --strategy keep-both  # combine everything

# Export memory to JSON
memport export --from claude --output memory.json
memport export --from codex  --output memory.json

# Import memory from JSON
memport import --to codex  --input memory.json
memport import --to claude --input memory.json

# Specify a project directory (default: current directory)
memport sync claude-to-codex --project /path/to/project
```

## How it works

memport reads and writes the native memory files used by each tool:

**Claude Code**
| File | Purpose |
|---|---|
| `.claude/CLAUDE.md` | Project memory (preferred) |
| `CLAUDE.md` | Project memory (fallback) |
| `~/.claude/projects/{name}/memory/` | Auto memory |

**Codex**
| File | Purpose |
|---|---|
| `AGENTS.md` | Project instructions |
| `MEMORY.md` | Project history |
| `MEM.md` | Session state |

## Merge Strategies

| Strategy | Behavior |
|---|---|
| `merge` | Smart merge — picks the newer version, combines history |
| `overwrite` | Claude Code memory takes priority |
| `keep-both` | Combines all content from both sources |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

MIT — see [LICENSE](LICENSE)
