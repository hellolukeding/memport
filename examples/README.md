# memport Examples

This directory contains example projects demonstrating memport usage.

## Example 1: Basic Sync

### Setup

1. Create a project with Claude Code memory:

```bash
mkdir my-project
cd my-project
mkdir .claude
cat > .claude/CLAUDE.md << 'EOF'
# My Project

## Project Context
This is a web application built with Go and React.

## Development Guidelines
- Use Go 1.23+ for backend
- Follow RESTful API design
- Write tests for all new features
- Use semantic commit messages

## Preferences
- Code style: gofmt
- Testing framework: testify
- API documentation: OpenAPI 3.0
EOF
```

2. Sync to Codex:

```bash
memport sync claude-to-codex
```

3. Verify AGENTS.md was created:

```bash
cat AGENTS.md
```

## Example 2: Bidirectional Sync

### Scenario
You've been working in both Claude Code and Codex, and want to merge the memories.

```bash
# Merge with smart strategy (default)
memport sync bidirectional

# Or use overwrite strategy (Claude Code wins)
memport sync bidirectional --strategy overwrite

# Or keep both (combines all content)
memport sync bidirectional --strategy keep-both
```

## Example 3: Export and Import

### Export from Claude Code

```bash
memport export --from claude --output my-memory.json
```

### Import to another project

```bash
cd ../another-project
memport import --to codex --input ../my-project/my-memory.json
```

## Example 4: Team Sharing

### Share memory with team

```bash
# Export memory
memport export --from claude --output team-memory.json

# Commit to git
git add team-memory.json
git commit -m "Add team memory configuration"
git push

# Team members can import
git pull
memport import --to claude --input team-memory.json
```
