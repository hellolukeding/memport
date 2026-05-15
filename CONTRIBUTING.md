# Contributing to memport

Thank you for your interest in contributing to memport! 

## Development Setup

1. Clone the repository:
```bash
git clone git@github.com:hellolukeding/memport.git
cd memport
```

2. Install dependencies:
```bash
go mod download
```

3. Build the project:
```bash
go build -o memport
```

4. Run tests:
```bash
go test ./...
```

## Project Structure

```
memport/
├── cmd/           # CLI commands
├── pkg/
│   ├── claude/    # Claude Code memory reader/writer
│   ├── codex/     # Codex memory reader/writer
│   └── sync/      # Sync logic
├── main.go        # Entry point
└── README.md
```

## Adding New Features

1. Create a new branch for your feature
2. Implement your changes
3. Add tests
4. Update documentation
5. Submit a pull request

## Code Style

- Follow standard Go conventions
- Run `go fmt` before committing
- Add comments for exported functions
- Keep functions focused and small

## Testing

- Write unit tests for new functionality
- Ensure all tests pass before submitting PR
- Test with both Claude Code and Codex projects

## Questions?

Open an issue on GitHub if you have questions or need help.
