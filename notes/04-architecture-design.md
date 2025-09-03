# Procman Architecture Design

## System Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        Frontend (React + TypeScript)              │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────────┐  │
│  │   Service   │  │   Terminal   │  │      Log Viewer        │  │
│  │   Manager   │  │   Component  │  │      Component         │  │
│  └─────────────┘  └──────────────┘  └─────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
                                │
                                │ WebSocket / REST
                                │
┌─────────────────────────────────────────────────────────────────┐
│                          Backend (Go)                            │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────────┐  │
│  │   Process   │  │   Terminal   │  │      Log Manager        │  │
│  │  Manager    │  │   Manager    │  │      Component          │  │
│  └─────────────┘  └──────────────┘  └─────────────────────────┘  │
│                                │                                  │
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────────┐  │
│  │   HTTP      │  │   WebSocket  │  │      Storage            │  │
│  │   Server    │  │   Hub        │  │      Layer              │  │
│  └─────────────┘  └──────────────┘  └─────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
                                │
                                │
┌─────────────────────────────────────────────────────────────────┐
│                        System Layer                              │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────────┐  │
│  │   Process   │  │   File       │  │      Authentication      │  │
│  │   Execution │  │   System     │  │      & Authorization     │  │
│  └─────────────┘  └──────────────┘  └─────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

## Core Components

### 1. Process Manager (Backend)

```go
// pkg/manager/manager.go
type ProcessManager struct {
    processes     map[string]*Process
    procfile      *Procfile
    eventBus      *EventBus
    logManager    *LogManager
    config        *Config
    mutex         sync.RWMutex
}

type Process struct {
    ID          string
    Name        string
    Command     string
    Cmd         *exec.Cmd
    Pty         *os.File
    Status      ProcessStatus
    ExitCode    *int
    Pid         int
    CreatedAt   time.Time
    StartedAt   *time.Time
    StoppedAt   *time.Time
    Restarts    int
    Env         map[string]string
    WorkingDir  string
    Dependencies []string
}
```

**Responsibilities**:
- Parse and manage Procfile entries
- Start, stop, and monitor processes
- Handle process dependencies
- Manage process lifecycle events
- Collect process metrics

### 2. Terminal Manager (Backend)

```go
// pkg/terminal/manager.go
type TerminalManager struct {
    sessions    map[string]*TerminalSession
    users       map[string][]string // user -> session IDs
    config      *TerminalConfig
    mutex       sync.RWMutex
}

type TerminalSession struct {
    ID             string
    UserID         string
    Pty            *os.File
    WSConn         *websocket.Conn
    CreatedAt      time.Time
    LastActivity   time.Time
    Size           TerminalSize
    WorkingDir     string
    Environment    map[string]string
    IsAttached     bool
}
```

**Responsibilities**:
- Create and manage terminal sessions
- Bridge PTY to WebSocket connections
- Handle terminal resizing
- Manage session lifecycle
- Enforce session limits

### 3. Log Manager (Backend)

```go
// pkg/log/manager.go
type LogManager struct {
    storage     LogStorage
    index       LogIndex
    subscribers map[string][]LogSubscriber
    buffer      chan *LogEntry
    config      *LogConfig
}

type LogEntry struct {
    ID           string    `json:"id"`
    ServiceID    string    `json:"service_id"`
    SessionID    string    `json:"session_id"`
    Timestamp    time.Time `json:"timestamp"`
    Stream       string    `json:"stream"` // stdout, stderr
    Content      string    `json:"content"`
    Level        LogLevel  `json:"level"`
    Tags         map[string]string `json:"tags"`
}
```

**Responsibilities**:
- Collect logs from all processes
- Store logs efficiently
- Provide real-time log streaming
- Support log queries and filtering
- Handle log rotation and retention

### 4. API Server (Backend)

```go
// pkg/api/server.go
type APIServer struct {
    router         *mux.Router
    processMgr     *ProcessManager
    terminalMgr    *TerminalManager
    logMgr         *LogManager
    auth           *Authenticator
    wsHub          *WebSocketHub
    metrics        *MetricsCollector
}

// REST Endpoints
GET    /api/v1/services
POST   /api/v1/services/:name/start
POST   /api/v1/services/:name/stop
GET    /api/v1/services/:name/logs
GET    /api/v1/terminals
POST   /api/v1/terminals
DELETE /api/v1/terminals/:id
GET    /api/v1/logs/query
```

**Responsibilities**:
- Handle HTTP requests
- Authenticate and authorize requests
- Provide RESTful API
- Serve static files
- Handle WebSocket upgrades

### 5. Frontend Components

```typescript
// src/types/index.ts
interface Service {
  id: string;
  name: string;
  command: string;
  status: ServiceStatus;
  port?: number;
  cpu: number;
  memory: number;
  uptime: number;
  restarts: number;
  logSize: number;
}

interface TerminalSession {
  id: string;
  created: Date;
  lastActivity: Date;
  workingDirectory: string;
  processCount: number;
}

interface LogEntry {
  id: string;
  serviceId: string;
  timestamp: Date;
  stream: 'stdout' | 'stderr';
  content: string;
  level: LogLevel;
}
```

## Data Flow

### 1. Process Lifecycle

```
Procfile → Parser → Process Manager → Process Execution
                                              ↓
                                        Log Collection
                                              ↓
                                      Log Storage & Streaming
```

### 2. Terminal Session

```
User Request → Terminal Manager → PTY Creation → WebSocket Bridge
                                            ↓
                                  Command Execution & Output
                                            ↓
                                    Real-time Display
```

### 3. Log Streaming

```
Process Output → Log Manager → WebSocket Hub → Frontend Display
                    ↓
              Log Storage (Disk/DB)
```

## Communication Protocols

### 1. REST API
- Standard HTTP methods
- JSON request/response
- JWT authentication
- Rate limiting

### 2. WebSocket
- Binary protocol for efficiency
- Message types:
  ```typescript
  type WebSocketMessage = 
    | { type: 'input', data: string }
    | { type: 'output', data: string }
    | { type: 'resize', cols: number, rows: number }
    | { type: 'pong' }
  ```

### 3. Process Events
- Internal event bus for process state changes
- Event types:
  ```go
  type EventType string
  const (
      EventProcessStarted EventType = "process.started"
      EventProcessStopped EventType = "process.stopped"
      EventProcessCrashed EventType = "process.crashed"
      EventProcessRestarted EventType = "process.restarted"
      EventLogEntry EventType = "log.entry"
  )
  ```

## Storage Architecture

### 1. File System Layout
```
~/.procman/
├── config/
│   ├── procman.yaml      # Main configuration
│   └── procfile.yaml     # Extended Procfile
├── logs/
│   ├── services/         # Process logs
│   │   ├── web_20240101_123456.log
│   │   └── worker_20240101_123456.log
│   └── terminal/         # Terminal session logs
│       └── session_abc123.log
├── data/
│   ├── index.db          # Log index (SQLite)
│   └── sessions.json     # Active sessions
└── run/
    ├── procman.pid       # PID file
    └── socket            # Unix socket for IPC
```

### 2. Log Storage Format
```json
{"id":"uuid","service":"web","session":"uuid","timestamp":"2024-01-01T12:34:56Z","stream":"stdout","content":"Server started on port 3000"}
{"id":"uuid","service":"web","session":"uuid","timestamp":"2024-01-01T12:34:57Z","stream":"stdout","content":"Database connected"}
```

## Security Architecture

### 1. Authentication
- JWT tokens with short expiration
- Refresh token rotation
- Password hashing (bcrypt)
- Session management

### 2. Authorization
- Role-based access control (RBAC)
- Service-level permissions
- Terminal access restrictions
- API rate limiting

### 3. Process Isolation
- Run processes as unprivileged user
- Linux namespaces (optional)
- Resource limits (cgroups)
- Chroot jails (optional)

## Scalability Considerations

### 1. Horizontal Scaling
- Stateless design for API servers
- Shared storage (NFS, S3)
- Load balancer with session affinity
- Database clustering

### 2. Performance Optimizations
- Connection pooling
- Log compression
- Index caching
- WebSocket multiplexing

## Monitoring and Observability

### 1. Metrics Collection
- Process metrics (CPU, memory, FDs)
- API response times
- WebSocket connections
- Error rates

### 2. Health Checks
- Process health monitoring
- API endpoint checks
- Database connectivity
- Storage health

### 3. Logging
- Structured logging
- Log aggregation
- Error tracking
- Audit trails