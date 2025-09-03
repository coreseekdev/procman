# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Procman is a cross-platform process manager with HTTP server capabilities written in Go. It provides daemon/service functionality with an HTTP API for managing processes, currently serving as a foundation for a more comprehensive process management system.

## Build Commands

### Basic Build
```bash
# Build for current platform
go build -o procman ./cmd/procman

# Build with version info (use build.sh for full build)
./build.sh
```

### Cross-Platform Builds
```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o procman-linux ./cmd/procman

# Windows
GOOS=windows GOARCH=amd64 go build -o procman.exe ./cmd/procman

# macOS
GOOS=darwin GOARCH=amd64 go build -o procman-macos ./cmd/procman
```

### Testing
```bash
# Run comprehensive tests
./test.sh

# Manual testing
./procman --help
./procman run  # foreground mode for debugging
```

## Architecture

### Current Implementation
The current implementation is a simplified version focused on the daemon foundation:

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   CLI (main)    │───▶│    Daemon       │───▶│   HTTP Server   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                              │
                              ▼
                       ┌─────────────────┐
                       │ Configuration    │
                       │ Management      │
                       └─────────────────┘
```

### Package Structure
- `cmd/procman/` - CLI entry point with command parsing
- `pkg/config/` - Configuration management (CLI flags, env vars, JSON config)
- `pkg/daemon/` - Cross-platform daemon implementation
- `pkg/server/` - HTTP server using fasthttp

### Configuration Hierarchy
Configuration is applied in this order (later overrides earlier):
1. Default values
2. JSON config file (`~/.procman/config.json`)
3. Environment variables (`PROCMAN_*`)
4. Command line flags

## Key Features

### Daemon Commands
- `start` - Start as daemon/background service
- `stop` - Stop running daemon
- `status` - Check daemon status
- `run` - Run in foreground (for debugging)

### HTTP Endpoints
- `GET /` - Returns "Hello World"
- `GET /health` - Returns `{"status": "healthy"}`

### Cross-Platform Support
- Linux: Uses fork/exec and PID files
- Windows: Uses Windows service APIs
- Signal handling for graceful shutdown

## Development Notes

### Go Version Requirements
- Requires Go 1.23 or later
- If system Go version is incompatible, use: `export GOTOOLCHAIN=go1.23.12`
- GVM (Go Version Manager) script available: `./gvm_i.sh`

### Current State
The codebase is a minimal viable daemon foundation. The architecture design in `notes/04-architecture-design.md` outlines a much more comprehensive system including:
- Process management with Procfile support
- Terminal session management
- Log collection and streaming
- WebSocket API
- Frontend interface

### Future Development
The current daemon is intended to evolve into the full-featured process manager described in the architecture documents. All code should be written with extensibility in mind.

## Environment Variables
- `PROCMAN_PORT` - HTTP server port (default: 8080)
- `PROCMAN_PID_FILE` - PID file path
- `PROCMAN_LOG_FILE` - Log file path
- `PROCMAN_DATA_DIR` - Data directory path
- 方案调整
1. 需要添加对各阶段/子阶段的 e2e 测试方案和规划
2. 项目的用户认证部分，改用简单的文件存储机制（一行对应一个用户名），如果需要 用户名 密码，则仅对比用户名
3. 项目的其他存储机制，尽量使用 文件系统 或 sqlite 数据，避免复杂的外部依赖

方案调整完毕后，按 spec 中规划的内容执行