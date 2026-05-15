# memport

🚀 Memory synchronization tool for AI coding assistants (Claude Code ↔ Codex)

## Features

- 🔄 Bidirectional memory sync between Claude Code and Codex
- 📦 Single binary, no runtime dependencies
- 🎯 Simple CLI interface
- 🔒 Local-only, no data leaves your machine

## Installation

```bash
go install github.com/yourusername/memport@latest
```

## Usage

```bash
# Sync from Claude Code to Codex
memport sync claude-to-codex

# Sync from Codex to Claude Code
memport sync codex-to-claude

# Bidirectional sync with conflict resolution
memport sync bidirectional

# Export memory to JSON
memport export --from claude --output memory.json

# Import memory from JSON
memport import --to codex --input memory.json
```

## How it works

memport reads and writes memory files used by Claude Code and Codex:

**Claude Code:**
- `.claude/CLAUDE.md` - Project memory
- `~/.claude/projects/{project}/memory/` - Auto memory

**Codex:**
- `AGENTS.md` - Project documentation
- `MEMORY.md` - Project history

## License

MIT
