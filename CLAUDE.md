# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`omm` ("on my mind") is a keyboard-driven task manager CLI built with Go and Bubble Tea TUI framework. It uses SQLite for persistence and provides a priority-based task management system.

## Architecture

- **Main Entry**: `main.go` -> `cmd/root.go` (Cobra CLI structure)
- **TUI Framework**: Bubble Tea (`github.com/charmbracelet/bubbletea`)
- **Database**: SQLite with migrations in `internal/persistence/`
- **UI Components**: `internal/ui/` contains all TUI models and views
- **Types**: `internal/types/` for data structures and styling
- **Utilities**: `internal/utils/` for markdown processing and URL extraction

## Key Commands

### Development
```bash
# Build the project
go build -o omm .

# Run tests
go test -v ./...

# Run specific test file
go test -v ./internal/persistence/queries_test.go

# Lint with golangci-lint
golangci-lint run

# Format code
go fmt ./...
```

### Common Tasks
```bash
# Run the application
./omm

# Add a single task
./omm "Task description"

# Import multiple tasks
echo "task1
task2" | ./omm import

# List tasks
./omm tasks

# Start guided tour
./omm guide

# Check updates
./omm updates
```

## Database Schema

- Tasks stored in SQLite with priority sequencing
- Supports active/archived tasks with context
- Database migrations handled in `internal/persistence/migrations.go`

## Configuration

- Config file: TOML format at `~/.config/omm/omm.toml` (XDG compliant)
- Database: `~/.local/share/omm/omm.db` (XDG compliant)
- Environment variables: `OMM_*` prefix for all config options

## Testing

- Unit tests use standard Go testing framework
- Test coverage includes database operations, UI utilities, and type validation
- Run all tests: `go test ./...`
- Test files follow `*_test.go` naming convention

## Build & Release

- Uses GoReleaser for multi-platform builds
- GitHub Actions for CI/CD (see `.github/workflows/`)
- Cross-compilation for Linux and macOS (amd64/arm64)
- Homebrew formula automation

## Key Dependencies

- Bubble Tea: TUI framework
- Cobra: CLI framework
- Viper: Configuration management
- SQLite: Database
- Glamour: Markdown rendering

## Code Style

- Follows standard Go conventions
- Uses golangci-lint for linting (see `.golangci.yml`)
- Error handling with explicit error returns
- Structured logging (when needed)

## File Structure Conventions

- `cmd/`: CLI command implementations
- `internal/`: Private application code
- `*.go`: Main application files
- `*_test.go`: Test files
- Config: TOML format
- Assets: Embedded in binary

## Common Development Patterns

1. Database operations go through `internal/persistence`
2. UI state management via Bubble Tea models
3. Configuration loaded via Viper with CLI flag overrides
4. Error handling with custom error types
5. SQLite migrations with version tracking