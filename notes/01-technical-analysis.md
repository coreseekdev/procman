# Procman Project Analysis

## Overview
This document analyzes the reference projects (refer/ and refer_terminal/) to identify key technical components and patterns for building a process management system with web shell capabilities.

## Key Reference Projects Analysis

### 1. Process Management (refer/)

#### Goreman (Go)
- **File**: refer/goreman/main.go:139-177
- **Key Features**:
  - Procfile parsing with environment variable support
  - RPC server for remote control (port 8555)
  - Colored logging with process identification
  - Process supervision with automatic restart
- **Architecture**: Single binary with CLI interface

#### Exo (Go + Svelte)
- **Files**: refer/exo/gui/, refer/exo/pkg/
- **Key Features**:
  - Web-based GUI with GraphQL API
  - Comprehensive process monitoring
  - Docker integration
  - Advanced configuration management
- **Architecture**: Backend API + Frontend SPA

#### Hivemind (Go)
- **File**: refer/hivemind/procfile.go
- **Key Features**:
  - Simple Procfile parsing
  - Process lifecycle management
  - Basic logging system
- **Architecture**: Minimalist design

### 2. Web Terminal (refer_terminal/)

#### GoTTY (Go)
- **Files**: refer_terminal/gotty/server/, refer_terminal/gotty/backend/
- **Key Features**:
  - PTY bridge to WebSocket
  - xterm.js integration
  - Authentication support
  - Terminal sharing capabilities
- **Communication Protocol**:
  ```
  msgInput = '1'  // User input
  msgOutput = '1' // Server output
  msgResize = '3' // Terminal resize
  ```

#### WaveTerm (Electron + React)
- **Files**: refer_terminal/waveterm/src/
- **Key Features**:
  - AI-native terminal
  - Graphical capabilities
  - Multi-session support
  - Advanced UI with drag & drop

#### Super Terminal (Electron + TS)
- **Files**: refer_terminal/super-terminal/src/
- **Key Features**:
  - Project-based organization
  - Environment variable management
  - Terminal restoration
  - Multi-shell support

## Technical Architecture Patterns

### Process Management Core Components
1. **Procfile Parser**: Parse `name: command` format with env vars
2. **Process Supervisor**: Start/stop/restart with lifecycle management
3. **Logging System**: Colored, timestamped output with process identification
4. **RPC/API Layer**: Remote control capabilities
5. **Configuration Manager**: Handle multiple config sources

### Web Terminal Core Components
1. **PTY Bridge**: Connect terminal emulation to real PTY
2. **WebSocket Handler**: Real-time bidirectional communication
3. **Terminal Emulation**: xterm.js for VT100/VT220 compatibility
4. **Session Manager**: Handle multiple terminal sessions
5. **Authentication**: Secure access control

## Integration Points

### Process Management + Web Terminal
1. **Process Logs**: Stream process output to web interface
2. **Command Execution**: Allow ad-hoc commands via web shell
3. **Process Control**: Start/stop processes from web interface
4. **Log Aggregation**: Collect and display logs from all processes
5. **Hotkey Activation**: Global shortcuts for quick access

## Key Technical Decisions

### Backend (Go)
- Use `os/exec` for process management
- Implement PTY handling with `github.com/creack/pty`
- WebSocket server with `github.com/gorilla/websocket`
- RPC server with `net/rpc` or GraphQL with `99designs/gqlgen`

### Frontend (React + TypeScript)
- Terminal emulation with `xterm.js` and `xterm-addon-fit`
- Real-time updates with WebSocket or GraphQL subscriptions
- UI components with `Ant Design` or `Material-UI`
- State management with `Redux Toolkit` or `Zustand`

### Communication Protocols
1. **WebSocket**: For terminal real-time communication
2. **REST/GraphQL**: For process management API
3. **RPC**: For internal service communication

## Security Considerations
- JWT authentication for web interface
- TLS encryption for all communications
- Process isolation and sandboxing
- Command execution with limited privileges
- CORS and CSRF protection